"""Unit tests for grader/multiple_choice.py."""

import pytest
from grader.multiple_choice import grade_multiple_choice


def test_single_correct():
    assert grade_multiple_choice(["b"], ["b"]) is True


def test_single_incorrect():
    assert grade_multiple_choice(["a"], ["b"]) is False


def test_multi_correct_same_order():
    assert grade_multiple_choice(["a", "b"], ["a", "b"]) is True


def test_multi_correct_different_order():
    """Order should not matter."""
    assert grade_multiple_choice(["b", "a"], ["a", "b"]) is True


def test_partial_selection_incorrect():
    """Selecting only a subset of correct IDs should be incorrect."""
    assert grade_multiple_choice(["a"], ["a", "b"]) is False
