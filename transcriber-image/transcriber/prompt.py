"""Prompt construction for the transcriber-image Lambda."""

SYSTEM_PROMPT = (
    "You are a math transcription assistant. A student has photographed their handwritten solution\n"
    "to a math problem. Your job is to read the handwriting and extract:\n"
    "1. The student's final answer.\n"
    "2. (Optionally) the intermediate steps shown in their work.\n"
    "\n"
    "LaTeX output rules — use only MathLive-compatible LaTeX:\n"
    r"- Use \frac{a}{b}, not \dfrac or \tfrac" + "\n"
    r"- Use ^{} and _{} for superscripts and subscripts" + "\n"
    r"- Do not use \left, \right, \bigl, \bigr, or any size modifiers" + "\n"
    r"- Do not use \text{} or \mathrm{} — write plain variable names" + "\n"
    r"- Use \sqrt{x}, \sin, \cos, \tan, \log, \ln, \pi, \infty as needed" + "\n"
    "\n"
    "Confidence scale:\n"
    "1.0   — completely certain; handwriting is clear and unambiguous\n"
    "0.7–0.9 — mostly clear; minor ambiguity resolved by context\n"
    "0.4–0.6 — ambiguous; could reasonably be read two ways\n"
    "0.0–0.3 — largely unreadable; result is a best guess\n"
    "\n"
    "Always call the report_transcription tool exactly once."
)


def render_prompt_blocks(blocks: list[dict]) -> str:
    """Render a list of typed prompt blocks into a single string.

    Supported block types:
    - ``prose``: included as-is from the ``markdown`` key.
    - ``math``: included wrapped in dollar signs from the ``latex`` key.

    Unknown block types are silently skipped.
    """
    parts = []
    for block in blocks:
        t = block.get("type")
        if t == "prose":
            parts.append(block.get("markdown", ""))
        elif t == "math":
            parts.append(f"${block.get('latex', '')}$")
        # example, callout, image, exerciseRef are not expected in problem prompts; skipped silently
    return " ".join(parts)


def build_user_message(rendered_problem: str, extract_steps: bool) -> str:
    """Build the user message to send to the Anthropic API.

    Args:
        rendered_problem: The rendered problem string from ``render_prompt_blocks``.
        extract_steps: Whether to ask for intermediate steps.

    Returns:
        The full user message string.
    """
    step_instruction = (
        "Extract the final answer and all visible intermediate steps."
        if extract_steps
        else "Extract only the final answer. Set steps to an empty list."
    )
    return (
        f"Problem: {rendered_problem}\n\n"
        f"{step_instruction}\n\n"
        "Transcribe the student's handwritten solution from the attached image."
    )
