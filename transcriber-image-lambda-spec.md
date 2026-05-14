# `transcriber-image` Lambda — Design Spec

**Status:** Specified, not yet implemented  
**Companion docs:** `math-learning-platform-architecture.md`, `go-api-design-spec.md`, `grader-fast-lambda-spec.md`  
**Stack:** AWS Lambda · Python · Anthropic SDK · boto3

---

## 1. Overview

`transcriber-image` is a stateless pure function triggered by SQS. It receives a handwritten solution image and problem context, calls the Anthropic vision API to extract the student's final answer and intermediate steps, then POSTs the structured **Transcription** result to the Go API's **Callback Endpoint**.

**Single entry point:**

```python
def handler(event: dict, context) -> None:
    # event is an SQS event dict; each record body is a TranscribeRequest JSON object
    # returns None — result is delivered via HTTP callback to the Go API
    # raises an exception to signal SQS to retry (transient failures only)
```

No state, no DynamoDB, no grading logic. Same input → same output. The Go API owns submission persistence, idempotency, and SSE delivery to the client.

---

## 2. Scope

| Capability | Implemented | Notes |
|---|---|---|
| Image transcription (JPEG, PNG, WebP) | Yes | Via Anthropic vision API |
| Claude self-reported confidence score | Yes | 0.0–1.0 scale described in system prompt |
| Step extraction | Yes | Conditional on `extractSteps`; empty list when false |
| HEIC/HEIF support | No | Rejected at upload-URL generation; see §12 |
| Per-step correctness feedback | No | Future post-grading analysis Lambda |
| Multi-image (multi-page) submissions | No | Future work |

---

## 3. Request / Response Contract

### Input — SQS event

The Lambda is triggered by SQS event source mapping. Each record's `body` is a JSON-encoded `TranscribeRequest` matching the Go `domain.TranscribeRequest` type in `gmath.api/internal/domain/types.go`.

```json
{
  "transcriptionId": "txn_abc123",
  "schemaVersion": "1.0",
  "imageUrl": "s3://bucket/uploads/sub_abc123.jpg",
  "problem": {
    "id": "prob_power_rule_01",
    "prompt": [
      { "type": "prose", "markdown": "Find the derivative of" },
      { "type": "math", "latex": "f(x) = x^3 + 2x" }
    ]
  },
  "options": {
    "extractSteps": true
  },
  "submissionId": "sub_abc123",
  "userId": "user_xyz"
}
```

`submissionId` and `userId` are echoed from the request back in the callback payload so the Go API can locate the DynamoDB row without a GSI on `transcriptionId`.

### Output — HTTP callback

On completion (success or permanent failure), the Lambda POSTs a `TranscriptionResult` to:

```
POST {CALLBACK_BASE_URL}/internal/transcriptions/{transcriptionId}/result
X-Internal-Secret: {INTERNAL_SECRET}
```

**Success response body:**

```json
{
  "transcriptionId": "txn_abc123",
  "submissionId": "sub_abc123",
  "userId": "user_xyz",
  "finalAnswer": {
    "latex": "3x^2 + 2",
    "confidence": 0.92
  },
  "steps": [
    { "latex": "f(x) = x^3 + 2x" },
    { "latex": "f'(x) = 3x^2 + 2" }
  ],
  "diagnostics": {
    "model": "claude-sonnet-4-6",
    "processingMs": 4820,
    "costUsd": 0.018
  },
  "error": null
}
```

**Permanent failure response body:**

```json
{
  "transcriptionId": "txn_abc123",
  "submissionId": "sub_abc123",
  "userId": "user_xyz",
  "finalAnswer": { "latex": "", "confidence": 0.0 },
  "steps": [],
  "diagnostics": { "model": "claude-sonnet-4-6", "processingMs": 210, "costUsd": 0.0 },
  "error": "image too large"
}
```

---

## 4. Environment Variables

| Variable | Required | Default | Description |
|---|---|---|---|
| `CALLBACK_BASE_URL` | Yes | — | Go API base URL, e.g. `https://api.gmath.io` |
| `INTERNAL_SECRET` | Yes | — | Shared secret for `X-Internal-Secret` header on callback POST |
| `TRANSCRIBER_MODEL` | No | `claude-sonnet-4-6` | Anthropic model ID to use for transcription |
| `S3_BUCKET` | Yes | — | Expected S3 bucket name; `imageUrl` bucket is validated against this |
| `MAX_IMAGE_BYTES` | No | `3932160` | Max raw image size in bytes (default 3.75 MB — Anthropic API limit after base64 encoding) |

---

## 5. Image Fetching

The `imageUrl` field is an `s3://bucket/key` URI. The Lambda fetches and prepares the image as follows:

1. Parse the URI to extract bucket and key.
2. Validate the bucket matches `S3_BUCKET` — reject cross-bucket URLs as a permanent error.
3. Call `s3.head_object` to read `ContentLength` without downloading the body.
4. If `ContentLength > MAX_IMAGE_BYTES`, callback with `error: "image too large"` and return. Do not download.
5. Call `s3.get_object` and read the body bytes.
6. Read `ContentType` from the S3 object metadata. Accepted types: `image/jpeg`, `image/png`, `image/webp`. Any other type → callback with `error: "unsupported image format"` and return.
7. Base64-encode the bytes for the Anthropic API content block.

The Lambda uses boto3 with the IAM role attached to the Lambda execution environment — no credentials in code or environment variables.

---

## 6. Prompt Construction

### Block renderer

`problem.prompt` is an array of typed blocks. The Lambda renders these into a readable string for inclusion in the user message:

```python
def render_prompt_blocks(blocks: list[dict]) -> str:
    parts = []
    for block in blocks:
        t = block.get("type")
        if t == "prose":
            parts.append(block.get("markdown", ""))
        elif t == "math":
            parts.append(f"${block.get('latex', '')}$")
        # example, callout, image, exerciseRef are not expected in problem prompts; skipped silently
    return " ".join(parts)
```

### System prompt (prompt-cached)

```
You are a math transcription assistant. A student has photographed their handwritten solution
to a math problem. Your job is to read the handwriting and extract:
1. The student's final answer.
2. (Optionally) the intermediate steps shown in their work.

LaTeX output rules — use only MathLive-compatible LaTeX:
- Use \frac{a}{b}, not \dfrac or \tfrac
- Use ^{} and _{} for superscripts and subscripts
- Do not use \left, \right, \bigl, \bigr, or any size modifiers
- Do not use \text{} or \mathrm{} — write plain variable names
- Use \sqrt{x}, \sin, \cos, \tan, \log, \ln, \pi, \infty as needed

Confidence scale:
1.0   — completely certain; handwriting is clear and unambiguous
0.7–0.9 — mostly clear; minor ambiguity resolved by context
0.4–0.6 — ambiguous; could reasonably be read two ways
0.0–0.3 — largely unreadable; result is a best guess

Always call the report_transcription tool exactly once.
```

The system prompt is passed with `cache_control: {"type": "ephemeral"}` so it is cached across invocations (5-minute TTL). Repeated calls on the same problem hit the cache for the system prompt, paying only for the per-call input tokens (problem context + image).

### User message

```python
def build_user_message(rendered_problem: str, extract_steps: bool) -> str:
    step_instruction = (
        "Extract the final answer and all visible intermediate steps."
        if extract_steps
        else "Extract only the final answer. Set steps to an empty list."
    )
    return f"Problem: {rendered_problem}\n\n{step_instruction}\n\nTranscribe the student's handwritten solution from the attached image."
```

---

## 7. Tool Use

A single tool is defined. `tool_choice` forces Claude to call it exactly once — no text parsing needed.

```python
REPORT_TRANSCRIPTION_TOOL = {
    "name": "report_transcription",
    "description": "Report the transcribed final answer and intermediate steps from the student's handwritten work.",
    "input_schema": {
        "type": "object",
        "properties": {
            "final_answer_latex": {
                "type": "string",
                "description": "The student's final answer in MathLive-compatible LaTeX."
            },
            "confidence": {
                "type": "number",
                "description": "Confidence in the transcription accuracy, 0.0 (unreadable) to 1.0 (certain)."
            },
            "steps": {
                "type": "array",
                "items": {"type": "string"},
                "description": "Intermediate steps in MathLive-compatible LaTeX, in order. Empty list if steps not requested."
            }
        },
        "required": ["final_answer_latex", "confidence", "steps"]
    }
}
```

**Invocation pattern:**

```python
response = client.messages.create(
    model=model,
    max_tokens=1024,
    system=[{
        "type": "text",
        "text": SYSTEM_PROMPT,
        "cache_control": {"type": "ephemeral"}
    }],
    messages=[{
        "role": "user",
        "content": [
            {"type": "text", "text": user_message},
            {
                "type": "image",
                "source": {
                    "type": "base64",
                    "media_type": media_type,  # "image/jpeg" | "image/png" | "image/webp"
                    "data": base64_image_data
                }
            }
        ]
    }],
    tools=[REPORT_TRANSCRIPTION_TOOL],
    tool_choice={"type": "tool", "name": "report_transcription"}
)

tool_block = next(b for b in response.content if b.type == "tool_use")
args = tool_block.input  # {"final_answer_latex": "...", "confidence": 0.92, "steps": ["..."]}
```

If no `tool_use` block is present in the response (unexpected), the Lambda treats it as a permanent failure and calls the callback with `error: "transcription failed: no tool call in response"`.

**Extracting cost from usage:**

```python
usage = response.usage
cost_usd = _estimate_cost(usage.input_tokens, usage.output_tokens, model)
```

---

## 8. Callback

The Lambda POSTs the result to the Go API after transcription completes. The callback POST is retried up to 3 times with exponential backoff before the Lambda raises an exception (triggering SQS retry for the full job).

```python
import time
import requests

def post_callback(transcription_id: str, payload: dict, base_url: str, secret: str) -> None:
    url = f"{base_url}/internal/transcriptions/{transcription_id}/result"
    for attempt in range(3):
        try:
            resp = requests.post(
                url,
                json=payload,
                headers={"X-Internal-Secret": secret},
                timeout=10,
            )
            resp.raise_for_status()
            return
        except requests.RequestException:
            if attempt == 2:
                raise  # exhausted retries — re-raise to trigger SQS retry
            time.sleep(2 ** attempt)
```

The Go **Callback Endpoint** is idempotent by `transcriptionId` — if SQS delivers the message twice and both Lambda invocations post a callback, the second callback is a no-op (the submission row already has `status: "transcription_complete"`).

---

## 9. Error Handling

Two distinct error paths — raise exception vs. callback with `error` — drive different SQS behaviour:

| Situation | Lambda action | SQS behaviour |
|---|---|---|
| S3 `head_object` / `get_object` fails (network, permissions) | Raise exception | Message retried via visibility timeout |
| Image exceeds `MAX_IMAGE_BYTES` | Callback with `error: "image too large"` | Message consumed (permanent) |
| Unsupported image format | Callback with `error: "unsupported image format"` | Message consumed (permanent) |
| `imageUrl` bucket mismatch | Callback with `error: "invalid image url"` | Message consumed (permanent) |
| Anthropic API timeout / 5xx | Raise exception | Message retried |
| Response contains no `tool_use` block | Callback with `error: "transcription failed: no tool call in response"` | Message consumed (permanent) |
| Callback POST fails after 3 retries | Raise exception | Message retried |
| All SQS retries exhausted | Message goes to DLQ | — |

**Rule:** raise exception = transient, let SQS retry. Callback with `error` set = permanent, consume the message and let the student see the error.

---

## 10. Local Development

The Lambda is a pure Python function — test it with pytest, no AWS or Anthropic account required for unit tests.

```
transcriber-image/
  handler.py               ← Lambda entry point (SQS event → callback POST)
  transcriber/
    __init__.py
    prompt.py              ← SYSTEM_PROMPT, build_user_message(), render_prompt_blocks()
    tool.py                ← REPORT_TRANSCRIPTION_TOOL definition, response parsing
    image.py               ← S3 fetch, size check, format validation, base64 encoding
    callback.py            ← post_callback() with retry logic
  tests/
    __init__.py
    test_prompt.py         ← block rendering, user message construction
    test_tool.py           ← tool definition, response parsing, missing tool_use handling
    test_image.py          ← size guard, format validation, base64 encoding
    test_callback.py       ← retry logic, backoff, exception escalation
    test_handler.py        ← end-to-end with mocked S3 client + mocked Anthropic client
    test_integration.py    ← real Anthropic API call; skipped without ANTHROPIC_API_KEY
  requirements.txt
  README.md
```

Unit tests inject a fake `AnthropicClient` that returns a canned `ToolUseBlock` with preset `input`, and a fake boto3 S3 client that returns fixture JPEG bytes. The `test_integration.py` file is skipped automatically when `ANTHROPIC_API_KEY` is absent and is excluded from CI.

---

## 11. Packaging

Single self-contained zip, parallel to `grader-fast/`:

```bash
pip install -r requirements.txt -t ./package
cp -r handler.py transcriber/ ./package/
cd package && zip -r ../transcriber-image.zip .
```

**`requirements.txt`:**
```
anthropic>=0.40.0
boto3>=1.34.0
requests>=2.32.0
```

Anthropic SDK and boto3 are imported at module level (outside the handler function) so the Lambda execution environment reuses the import on warm invocations.

---

## 12. Open Questions / Future Work

- **HEIC/HEIF conversion.** iPhone photos default to HEIC, which the Anthropic API does not support. Currently rejected at upload-URL generation with a clear error. Future options: client-side conversion before upload (preferred — no Lambda dependency on `libheif`), or a pre-processing step in the Lambda. Decision deferred to a later design session.
- **Confidence threshold in the UI.** The `confidence` field is available to the Angular client but the UI spec does not yet define what low-confidence UX looks like (e.g., show a warning banner at `< 0.6`). To be designed in the UI spec.
- **Step-level correctness feedback.** The current flow produces a Transcription (final answer + steps) but no commentary on where the student went wrong. A future post-grading analysis Lambda could take verified steps + verdict and return per-step feedback Blocks.
- **Multi-image / multi-page submissions.** Currently one image per submission.
- **Cost ceiling per user.** No per-user or per-day LLM spend cap is implemented. See architecture §8.
