"""Unit tests for transcriber.tool."""

import pytest
from types import SimpleNamespace

from transcriber.tool import _estimate_cost, parse_tool_response


# ---------------------------------------------------------------------------
# Helpers to construct fake Anthropic response objects
# ---------------------------------------------------------------------------


def _make_tool_use_block(input_dict: dict):
    return SimpleNamespace(type="tool_use", input=input_dict)


def _make_text_block(text: str = "Hello"):
    return SimpleNamespace(type="text", text=text)


def _make_response(content: list):
    return SimpleNamespace(content=content)


# ---------------------------------------------------------------------------
# parse_tool_response
# ---------------------------------------------------------------------------


class TestParseToolResponse:
    def test_happy_path_returns_tool_input(self):
        tool_input = {
            "final_answer_latex": "3x^2 + 2",
            "confidence": 0.92,
            "steps": ["f(x) = x^3 + 2x", "f'(x) = 3x^2 + 2"],
        }
        response = _make_response([_make_tool_use_block(tool_input)])
        result = parse_tool_response(response)
        assert result == tool_input

    def test_tool_use_block_mixed_with_text_block(self):
        tool_input = {"final_answer_latex": "42", "confidence": 1.0, "steps": []}
        response = _make_response([
            _make_text_block("Some preceding text"),
            _make_tool_use_block(tool_input),
        ])
        result = parse_tool_response(response)
        assert result == tool_input

    def test_no_tool_use_block_raises_value_error(self):
        response = _make_response([_make_text_block("Only text, no tool call")])
        with pytest.raises(ValueError, match="no tool call in response"):
            parse_tool_response(response)

    def test_empty_content_raises_value_error(self):
        response = _make_response([])
        with pytest.raises(ValueError, match="no tool call in response"):
            parse_tool_response(response)

    def test_returns_first_tool_use_block_when_multiple(self):
        first_input = {"final_answer_latex": "first", "confidence": 0.9, "steps": []}
        second_input = {"final_answer_latex": "second", "confidence": 0.5, "steps": []}
        response = _make_response([
            _make_tool_use_block(first_input),
            _make_tool_use_block(second_input),
        ])
        result = parse_tool_response(response)
        assert result == first_input


# ---------------------------------------------------------------------------
# _estimate_cost
# ---------------------------------------------------------------------------


class TestEstimateCost:
    def test_known_model_arithmetic(self):
        # claude-sonnet-4-6: input $3/MTok, output $15/MTok
        # 1_000_000 input tokens + 1_000_000 output tokens = $3 + $15 = $18
        cost = _estimate_cost(
            input_tokens=1_000_000,
            output_tokens=1_000_000,
            model="claude-sonnet-4-6",
        )
        assert abs(cost - 18.0) < 1e-9

    def test_known_model_small_token_counts(self):
        # 1000 input ($3/MTok = $0.003 per 1000) + 500 output ($15/MTok = $0.0075 per 1000)
        # = 0.003 + 0.0075 = 0.0105
        cost = _estimate_cost(
            input_tokens=1_000,
            output_tokens=500,
            model="claude-sonnet-4-6",
        )
        expected = 1_000 * 3.00 / 1_000_000 + 500 * 15.00 / 1_000_000
        assert abs(cost - expected) < 1e-9

    def test_cache_read_tokens_billed_at_lower_rate(self):
        # cache_read $0.30/MTok vs input $3.00/MTok
        cost_no_cache = _estimate_cost(
            input_tokens=1_000_000,
            output_tokens=0,
            model="claude-sonnet-4-6",
        )
        cost_with_cache_read = _estimate_cost(
            input_tokens=0,
            output_tokens=0,
            model="claude-sonnet-4-6",
            cache_read_tokens=1_000_000,
        )
        # cache read should be $0.30 vs regular input $3.00
        assert abs(cost_with_cache_read - 0.30) < 1e-9
        assert cost_no_cache > cost_with_cache_read

    def test_cache_creation_tokens_billed_at_correct_rate(self):
        # cache_creation $3.75/MTok
        cost = _estimate_cost(
            input_tokens=0,
            output_tokens=0,
            model="claude-sonnet-4-6",
            cache_creation_tokens=1_000_000,
        )
        assert abs(cost - 3.75) < 1e-9

    def test_cache_tokens_combined_arithmetic(self):
        # 500k input ($3/MTok) + 200k cache read ($0.30/MTok) + 100k cache creation ($3.75/MTok)
        # + 50k output ($15/MTok)
        cost = _estimate_cost(
            input_tokens=500_000,
            output_tokens=50_000,
            model="claude-sonnet-4-6",
            cache_read_tokens=200_000,
            cache_creation_tokens=100_000,
        )
        expected = (
            500_000 * 3.00 / 1_000_000
            + 50_000 * 15.00 / 1_000_000
            + 200_000 * 0.30 / 1_000_000
            + 100_000 * 3.75 / 1_000_000
        )
        assert abs(cost - expected) < 1e-9

    def test_unknown_model_does_not_raise(self):
        cost = _estimate_cost(
            input_tokens=1000,
            output_tokens=500,
            model="gpt-99-ultra",
        )
        assert isinstance(cost, float)
        assert cost >= 0.0

    def test_zero_tokens_returns_zero(self):
        cost = _estimate_cost(
            input_tokens=0,
            output_tokens=0,
            model="claude-sonnet-4-6",
        )
        assert cost == 0.0
