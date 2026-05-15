"""grader-fast Lambda handler.

Receives a GradeRequest event dict and returns a GradeResult dict.
No HTTP wrapping — raw Lambda invocation only.
"""

import json
import time

from sympy.core.sympify import SympifyError

from grader.symbolic import parse_student_input, grade_symbolic, grade_trig
from grader.numeric import grade_numeric, DEFAULT_TOLERANCE
from grader.multiple_choice import grade_multiple_choice
from grader.feedback import (
    symbolic_feedback,
    numeric_feedback,
    multiple_choice_feedback,
    parse_failure_feedback,
)


def _error_result(submission_id: str, message: str, processing_ms: int) -> dict:
    """Return a grader-failure result (unexpected exception path)."""
    return {
        "submissionId": submission_id,
        "verdict": None,
        "score": 0.0,
        "feedback": None,
        "diagnostics": {
            "graderUsed": None,
            "processingMs": processing_ms,
            "model": None,
            "costUsd": 0,
        },
        "error": message,
    }


def _grade_result(
    submission_id: str,
    correct: bool,
    feedback: dict,
    grader_used: str,
    processing_ms: int,
) -> dict:
    return {
        "submissionId": submission_id,
        "verdict": "correct" if correct else "incorrect",
        "score": 1.0 if correct else 0.0,
        "feedback": feedback,
        "diagnostics": {
            "graderUsed": grader_used,
            "processingMs": processing_ms,
            "model": None,
            "costUsd": 0,
        },
        "error": None,
    }


def handler(event: dict, context) -> dict:
    start = time.time()
    submission_id = event.get("submissionId", "")

    def elapsed_ms() -> int:
        return int((time.time() - start) * 1000)

    try:
        problem = event["problem"]
        answer_config = problem["answer"]
        submission = event["submission"]
        answer_type = answer_config["type"]
        sub_type = submission["type"]

        # --- Symbolic ---
        if answer_type == "symbolic":
            variables = answer_config.get("variables", [])
            expected_str = answer_config["expected"]
            tolerance = answer_config.get("tolerance", {"kind": "symbolic_equivalence"})

            # Parse expected expression (trusted source — use the same safe parser)
            try:
                expected_expr = parse_student_input(expected_str, variables)
            except (SympifyError, TypeError, Exception) as exc:
                return _error_result(
                    submission_id,
                    f"Could not parse expected answer: {exc}",
                    elapsed_ms(),
                )

            # Parse student expression (untrusted)
            student_value = submission.get("value", "")
            if isinstance(student_value, (int, float)):
                student_value = str(student_value)

            try:
                student_expr = parse_student_input(str(student_value), variables)
            except (SympifyError, TypeError, Exception):
                fb = parse_failure_feedback()
                return _grade_result(submission_id, False, fb, "symbolic_v1", elapsed_ms())

            tol_kind = tolerance.get("kind", "symbolic_equivalence")
            if tol_kind == "trig_equivalence":
                correct = grade_trig(student_expr, expected_expr)
            else:
                correct = grade_symbolic(student_expr, expected_expr)

            fb = symbolic_feedback(correct, student_expr, expected_expr)
            return _grade_result(submission_id, correct, fb, "symbolic_v1", elapsed_ms())

        # --- Numeric ---
        elif answer_type == "numeric":
            expected = float(answer_config["expected"])
            tolerance = answer_config.get("tolerance", DEFAULT_TOLERANCE)

            raw_value = submission.get("value")
            try:
                student_val = float(raw_value)
            except (TypeError, ValueError):
                fb = parse_failure_feedback()
                return _grade_result(submission_id, False, fb, "numeric_v1", elapsed_ms())

            correct = grade_numeric(student_val, expected, tolerance)
            fb = numeric_feedback(correct, student_val, expected, tolerance)
            return _grade_result(submission_id, correct, fb, "numeric_v1", elapsed_ms())

        # --- Multiple Choice ---
        elif answer_type == "multipleChoice":
            correct_ids = answer_config.get("correctIds", [])
            selected_ids = submission.get("selectedIds", [])

            correct = grade_multiple_choice(selected_ids, correct_ids)
            fb = multiple_choice_feedback(correct)
            return _grade_result(submission_id, correct, fb, "multiple_choice_v1", elapsed_ms())

        # --- Unknown type ---
        else:
            return _error_result(
                submission_id,
                f"Unknown answer type: {answer_type!r}",
                elapsed_ms(),
            )

    except Exception as exc:
        return _error_result(submission_id, str(exc), elapsed_ms())


if __name__ == '__main__':
    import sys
    event = json.load(sys.stdin)
    result = handler(event, None)
    print(json.dumps(result))
