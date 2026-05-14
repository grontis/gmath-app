"""Feedback message construction for grader results."""

import json
from sympy import simplify


def _feedback(summary: str, markdown: str) -> dict:
    return {
        "summary": summary,
        "blocks": [{"type": "prose", "markdown": markdown}],
    }


def symbolic_feedback(correct: bool, student_expr, expected_expr) -> dict:
    student_simplified = str(simplify(student_expr))
    expected_simplified = str(simplify(expected_expr))

    if correct:
        markdown = (
            f"Your answer `{student_simplified}` is equivalent to the expected answer."
        )
        return _feedback("Correct.", markdown)
    else:
        markdown = (
            f"Your answer simplifies to `{student_simplified}`. "
            f"Expected `{expected_simplified}`."
        )
        return _feedback("Incorrect.", markdown)


def numeric_feedback(correct: bool, student_val: float, expected: float, tolerance: dict) -> dict:
    kind = tolerance.get("kind", "absolute")
    tol_value = tolerance.get("value", 1e-9)

    if correct:
        markdown = f"Correct. `{student_val}` is within tolerance of `{expected}`."
        return _feedback("Correct.", markdown)
    else:
        if kind == "relative":
            epsilon_label = f"{tol_value * 100}%"
            markdown = (
                f"Your answer `{student_val}` is outside the accepted range "
                f"`{expected} ± {epsilon_label}`."
            )
        else:
            markdown = (
                f"Your answer `{student_val}` is outside the accepted range "
                f"`{expected} ± {tol_value}`."
            )
        return _feedback("Incorrect.", markdown)


def multiple_choice_feedback(correct: bool) -> dict:
    if correct:
        return _feedback("Correct.", "Correct.")
    else:
        return _feedback("Incorrect.", "Your selection did not match the correct choice(s).")


def parse_failure_feedback() -> dict:
    return _feedback(
        "Incorrect.",
        "Could not parse your answer. Check your input and try again.",
    )
