"""Unit tests for grader/symbolic.py."""

import pytest
from sympy import Symbol
from sympy.core.sympify import SympifyError

from grader.symbolic import parse_student_input, grade_symbolic


# ---------------------------------------------------------------------------
# parse_student_input
# ---------------------------------------------------------------------------

def test_parse_returns_sympy_expr():
    expr = parse_student_input("3x^2 + 2", ["x"])
    x = Symbol("x")
    assert expr == 3 * x**2 + 2


def test_parse_raises_on_invalid_input():
    """Invalid input should raise SympifyError or similar."""
    with pytest.raises((SympifyError, TypeError, Exception)):
        parse_student_input("???", ["x"])


def test_parse_blocks_class_escape():
    """Class-escape vector via tuple literal must be rejected before parse_expr runs."""
    with pytest.raises((ValueError, SympifyError, TypeError)):
        parse_student_input("().__class__.__bases__[0].__subclasses__()", ["x"])


def test_parse_blocks_dunder_import():
    """__import__ vector must be rejected by the __ guard (catches it before _SAFE_GLOBALS)."""
    with pytest.raises((ValueError, SympifyError, TypeError)):
        parse_student_input("__import__('os').system('id')", ["x"])


# ---------------------------------------------------------------------------
# grade_symbolic
# ---------------------------------------------------------------------------

def test_grade_symbolic_exact_match():
    x = Symbol("x")
    student = 3 * x**2 + 2
    expected = 3 * x**2 + 2
    assert grade_symbolic(student, expected) is True


def test_grade_symbolic_commutative():
    """2 + 3x^2 should be equivalent to 3x^2 + 2."""
    x = Symbol("x")
    student = 2 + 3 * x**2
    expected = 3 * x**2 + 2
    assert grade_symbolic(student, expected) is True


def test_grade_symbolic_incorrect():
    x = Symbol("x")
    student = 2 * x + 3
    expected = 3 * x**2 + 2
    assert grade_symbolic(student, expected) is False


def test_grade_symbolic_zero_vs_zero():
    from sympy import Integer
    assert grade_symbolic(Integer(0), Integer(0)) is True


def test_grade_symbolic_one_vs_zero():
    from sympy import Integer
    assert grade_symbolic(Integer(1), Integer(0)) is False
