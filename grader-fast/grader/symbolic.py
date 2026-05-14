"""Symbolic expression grading using SymPy."""

from sympy import (
    Symbol, expand, simplify, trigsimp,
    sin, cos, tan, asin, acos, atan, sqrt, exp, log,
    pi, E, I, Abs, factorial, ceiling, floor,
    Integer, Float, Rational,
)
from sympy.parsing.sympy_parser import parse_expr
from sympy.core.sympify import SympifyError

# Explicit allowlist of SymPy names available to student input.
# __builtins__ is set to {} to prevent access to Python builtins via eval().
# Without this, parse_expr's internal eval() leaves __builtins__ accessible,
# enabling arbitrary code execution (e.g. __import__('os').system('id')).
_SAFE_GLOBALS: dict = {
    "__builtins__": {},
    "sin": sin, "cos": cos, "tan": tan,
    "asin": asin, "acos": acos, "atan": atan,
    "sqrt": sqrt, "exp": exp, "log": log,
    "pi": pi, "E": E, "I": I,
    "Abs": Abs, "factorial": factorial,
    "ceiling": ceiling, "floor": floor,
    "Integer": Integer, "Float": Float, "Rational": Rational,
}


def parse_student_input(value: str, variables: list):
    """Parse a student-submitted expression string using a restricted local dict.

    Never uses sympify() directly — always uses parse_expr with an explicit
    local_dict so only declared variable names are in scope, and a global_dict
    that removes all Python builtins while allowlisting safe SymPy functions.

    Raises ValueError if the input contains double underscores (dunder names),
    which indicates a class-escape attack attempt. No legitimate math expression
    uses dunder names, so this guard has no false positives.

    Raises SympifyError or TypeError on invalid input.
    """
    if '__' in value:
        raise ValueError("Expression contains disallowed characters")
    local_dict = {v: Symbol(v) for v in variables}
    return parse_expr(
        value,
        local_dict=local_dict,
        global_dict=_SAFE_GLOBALS,
        transformations="all",
    )


def grade_symbolic(student_expr, expected_expr) -> bool:
    """Return True if student_expr is symbolically equivalent to expected_expr."""
    return expand(simplify(student_expr - expected_expr)) == 0


def grade_trig(student_expr, expected_expr) -> bool:
    """Return True if student_expr is trigonometrically equivalent to expected_expr."""
    return expand(trigsimp(student_expr - expected_expr)) == 0
