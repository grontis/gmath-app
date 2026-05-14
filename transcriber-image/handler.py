"""transcriber-image Lambda handler.

Triggered by SQS events.  For each record the handler:
1. Fetches the handwritten math image from S3.
2. Calls the Anthropic vision API to transcribe it.
3. POSTs the structured result to the Go API callback endpoint.

Returns ``None``.  Raises on transient failures so SQS can retry.
"""

import base64
import json
import logging
import os
import time

import anthropic
import boto3

from transcriber.callback import post_callback
from transcriber.image import PermanentImageError, fetch_image
from transcriber.prompt import SYSTEM_PROMPT, build_user_message, render_prompt_blocks
from transcriber.tool import REPORT_TRANSCRIPTION_TOOL, _estimate_cost, parse_tool_response

logger = logging.getLogger(__name__)

# ---------------------------------------------------------------------------
# Module-level warm-start initialisation — executed once per cold start.
# ---------------------------------------------------------------------------
_s3 = boto3.client("s3")
_anthropic = anthropic.Anthropic()


# ---------------------------------------------------------------------------
# Helpers
# ---------------------------------------------------------------------------


def _build_payload(
    transcription_id: str,
    submission_id: str,
    user_id: str,
    *,
    final_answer: dict,
    steps: list,
    diagnostics: dict,
    error,
) -> dict:
    """Build a ``TranscriptionResult`` payload dict.

    Args:
        transcription_id: Echo of the original request field.
        submission_id: Echo of the original request field.
        user_id: Echo of the original request field.
        final_answer: Dict with ``latex`` and ``confidence`` keys.
        steps: List of ``{"latex": str}`` dicts.
        diagnostics: Dict with ``model``, ``processingMs``, and ``costUsd``.
        error: Error string or ``None`` on success.

    Returns:
        A dict matching the ``TranscriptionResult`` contract from the spec.
    """
    return {
        "transcriptionId": transcription_id,
        "submissionId": submission_id,
        "userId": user_id,
        "finalAnswer": final_answer,
        "steps": steps,
        "diagnostics": diagnostics,
        "error": error,
    }


# ---------------------------------------------------------------------------
# Entry point
# ---------------------------------------------------------------------------


def handler(event: dict, context) -> None:
    """SQS event handler — processes each record independently.

    Permanent failures (bad image URL, unsupported format, size limit, missing
    tool-use block) are delivered via HTTP callback and the message is consumed.
    Transient failures (S3 errors, Anthropic API errors, callback exhaustion)
    raise an exception so SQS retries the entire batch.
    """
    base_url = os.environ["CALLBACK_BASE_URL"]
    secret = os.environ["INTERNAL_SECRET"]
    s3_bucket = os.environ["S3_BUCKET"]
    model = os.environ.get("TRANSCRIBER_MODEL", "claude-sonnet-4-6")
    max_image_bytes = int(os.environ.get("MAX_IMAGE_BYTES", "3932160"))

    for record in event["Records"]:
        req = json.loads(record["body"])

        transcription_id = req["transcriptionId"]
        submission_id = req["submissionId"]
        user_id = req["userId"]
        image_url = req["imageUrl"]
        problem = req["problem"]
        options = req.get("options") or {}

        start = time.time()

        def _permanent_callback(error_msg: str) -> None:
            elapsed = int((time.time() - start) * 1000)
            payload = _build_payload(
                transcription_id,
                submission_id,
                user_id,
                final_answer={"latex": "", "confidence": 0.0},
                steps=[],
                diagnostics={"model": model, "processingMs": elapsed, "costUsd": 0.0},
                error=error_msg,
            )
            post_callback(transcription_id, payload, base_url, secret)

        # --- Fetch image from S3 ---
        try:
            raw_bytes, media_type = fetch_image(_s3, image_url, s3_bucket, max_image_bytes)
        except PermanentImageError as exc:
            _permanent_callback(str(exc))
            continue
        # S3 transient errors (ClientError, BotoCoreError) propagate — Lambda
        # raises, SQS retries.

        # --- Build prompt ---
        rendered = render_prompt_blocks(problem["prompt"])
        extract_steps = options.get("extractSteps", False)
        user_msg = build_user_message(rendered, extract_steps)
        b64_data = base64.b64encode(raw_bytes).decode("utf-8")

        # --- Call Anthropic vision API ---
        response = _anthropic.messages.create(
            model=model,
            max_tokens=1024,
            system=[
                {
                    "type": "text",
                    "text": SYSTEM_PROMPT,
                    "cache_control": {"type": "ephemeral"},
                }
            ],
            messages=[
                {
                    "role": "user",
                    "content": [
                        {"type": "text", "text": user_msg},
                        {
                            "type": "image",
                            "source": {
                                "type": "base64",
                                "media_type": media_type,
                                "data": b64_data,
                            },
                        },
                    ],
                }
            ],
            tools=[REPORT_TRANSCRIPTION_TOOL],
            tool_choice={"type": "tool", "name": "report_transcription"},
        )
        # Anthropic transient errors propagate — Lambda raises, SQS retries.

        # --- Parse tool response ---
        try:
            tool_args = parse_tool_response(response)
        except ValueError as exc:
            _permanent_callback(f"transcription failed: {exc}")
            continue

        # --- Build success payload ---
        elapsed = int((time.time() - start) * 1000)
        cost = _estimate_cost(
            response.usage.input_tokens,
            response.usage.output_tokens,
            model,
            getattr(response.usage, "cache_read_input_tokens", 0),
            getattr(response.usage, "cache_creation_input_tokens", 0),
        )
        payload = _build_payload(
            transcription_id,
            submission_id,
            user_id,
            final_answer={
                "latex": tool_args["final_answer_latex"],
                "confidence": tool_args["confidence"],
            },
            steps=[{"latex": s} for s in tool_args["steps"]],
            diagnostics={"model": model, "processingMs": elapsed, "costUsd": cost},
            error=None,
        )
        post_callback(transcription_id, payload, base_url, secret)
        # Callback transient errors propagate — Lambda raises, SQS retries.
