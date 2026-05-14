"""Tool definition and response parsing for the transcriber-image Lambda."""

import logging

logger = logging.getLogger(__name__)

# ---------------------------------------------------------------------------
# Pricing constants for claude-sonnet-4-6 (per million tokens)
# Update these when Anthropic changes pricing.
# ---------------------------------------------------------------------------
_PRICING = {
    "claude-sonnet-4-6": {
        "input": 3.00,
        "output": 15.00,
        "cache_read": 0.30,
        "cache_creation": 3.75,
    },
}

REPORT_TRANSCRIPTION_TOOL = {
    "name": "report_transcription",
    "description": (
        "Report the transcribed final answer and intermediate steps from the student's handwritten work."
    ),
    "input_schema": {
        "type": "object",
        "properties": {
            "final_answer_latex": {
                "type": "string",
                "description": "The student's final answer in MathLive-compatible LaTeX.",
            },
            "confidence": {
                "type": "number",
                "description": "Confidence in the transcription accuracy, 0.0 (unreadable) to 1.0 (certain).",
            },
            "steps": {
                "type": "array",
                "items": {"type": "string"},
                "description": (
                    "Intermediate steps in MathLive-compatible LaTeX, in order. "
                    "Empty list if steps not requested."
                ),
            },
        },
        "required": ["final_answer_latex", "confidence", "steps"],
    },
}


def parse_tool_response(response) -> dict:
    """Extract the tool_use input dict from an Anthropic messages response.

    Args:
        response: An Anthropic ``Message`` object with a ``content`` list.

    Returns:
        The ``input`` dict from the first ``tool_use`` content block, e.g.::

            {"final_answer_latex": "3x^2 + 2", "confidence": 0.92, "steps": [...]}

    Raises:
        ValueError: If no ``tool_use`` block is present in the response.
    """
    for block in response.content:
        if block.type == "tool_use":
            return block.input
    raise ValueError("no tool call in response")


def _estimate_cost(
    input_tokens: int,
    output_tokens: int,
    model: str,
    cache_read_tokens: int = 0,
    cache_creation_tokens: int = 0,
) -> float:
    """Estimate the USD cost of an Anthropic API call.

    Args:
        input_tokens: Number of non-cached input tokens.
        output_tokens: Number of output tokens.
        model: Anthropic model ID.
        cache_read_tokens: Tokens read from the prompt cache (cheaper rate).
        cache_creation_tokens: Tokens written to the prompt cache.

    Returns:
        Estimated cost in USD as a float.
    """
    pricing = _PRICING.get(model)
    if pricing is None:
        logger.warning("Unknown model %r — falling back to input price for cost estimate.", model)
        # Use a zero-priced fallback that won't crash; cost will be understated.
        pricing = {
            "input": 0.0,
            "output": 0.0,
            "cache_read": 0.0,
            "cache_creation": 0.0,
        }

    cost = (
        input_tokens * pricing["input"] / 1_000_000
        + output_tokens * pricing["output"] / 1_000_000
        + cache_read_tokens * pricing["cache_read"] / 1_000_000
        + cache_creation_tokens * pricing["cache_creation"] / 1_000_000
    )
    return cost
