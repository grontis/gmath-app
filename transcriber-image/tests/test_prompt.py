"""Unit tests for transcriber.prompt."""

from transcriber.prompt import build_user_message, render_prompt_blocks


# ---------------------------------------------------------------------------
# render_prompt_blocks
# ---------------------------------------------------------------------------


class TestRenderPromptBlocks:
    def test_prose_only(self):
        blocks = [{"type": "prose", "markdown": "Find the derivative of"}]
        assert render_prompt_blocks(blocks) == "Find the derivative of"

    def test_math_only(self):
        blocks = [{"type": "math", "latex": "x^2"}]
        assert render_prompt_blocks(blocks) == "$x^2$"

    def test_mixed_prose_and_math(self):
        blocks = [
            {"type": "prose", "markdown": "Find the derivative of"},
            {"type": "math", "latex": "f(x) = x^3 + 2x"},
        ]
        result = render_prompt_blocks(blocks)
        assert result == "Find the derivative of $f(x) = x^3 + 2x$"

    def test_unknown_block_type_silently_skipped(self):
        blocks = [
            {"type": "prose", "markdown": "Hello"},
            {"type": "callout", "text": "This should be ignored"},
            {"type": "math", "latex": "x"},
        ]
        result = render_prompt_blocks(blocks)
        assert result == "Hello $x$"

    def test_empty_list_returns_empty_string(self):
        assert render_prompt_blocks([]) == ""

    def test_prose_missing_markdown_key(self):
        blocks = [{"type": "prose"}]
        assert render_prompt_blocks(blocks) == ""

    def test_math_missing_latex_key(self):
        blocks = [{"type": "math"}]
        assert render_prompt_blocks(blocks) == "$$"

    def test_multiple_prose_blocks_joined_with_space(self):
        blocks = [
            {"type": "prose", "markdown": "First"},
            {"type": "prose", "markdown": "Second"},
        ]
        assert render_prompt_blocks(blocks) == "First Second"


# ---------------------------------------------------------------------------
# build_user_message
# ---------------------------------------------------------------------------


class TestBuildUserMessage:
    def test_extract_steps_true_contains_intermediate_steps_phrase(self):
        msg = build_user_message("$x^2$", extract_steps=True)
        assert "intermediate steps" in msg

    def test_extract_steps_false_contains_empty_list_phrase(self):
        msg = build_user_message("$x^2$", extract_steps=False)
        assert "empty list" in msg

    def test_extract_steps_true_does_not_contain_empty_list_phrase(self):
        msg = build_user_message("$x^2$", extract_steps=True)
        assert "empty list" not in msg

    def test_extract_steps_false_does_not_contain_intermediate_steps_phrase(self):
        msg = build_user_message("$x^2$", extract_steps=False)
        assert "intermediate steps" not in msg

    def test_rendered_problem_is_included(self):
        msg = build_user_message("Find the derivative of $f(x)$", extract_steps=False)
        assert "Find the derivative of $f(x)$" in msg

    def test_transcribe_instruction_always_present(self):
        msg = build_user_message("anything", extract_steps=True)
        assert "Transcribe" in msg
