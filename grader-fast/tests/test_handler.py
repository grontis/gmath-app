"""End-to-end tests for handler.py — exercises the full dispatch path."""

import pytest
from handler import handler


# ---------------------------------------------------------------------------
# Helpers
# ---------------------------------------------------------------------------

def symbolic_event(student_value: str, expected: str = "3x^2 + 2", variables=None) -> dict:
    if variables is None:
        variables = ["x"]
    return {
        "submissionId": "sub_test_sym",
        "schemaVersion": "1.0",
        "problem": {
            "id": "prob_power_rule_01",
            "answer": {
                "type": "symbolic",
                "expected": expected,
                "variables": variables,
                "tolerance": {"kind": "symbolic_equivalence"},
            },
        },
        "submission": {"type": "symbolic", "value": student_value},
        "options": {"partialCredit": False, "feedbackLevel": "detailed"},
    }


def numeric_event(student_value: float, expected: float = 9.81, tol=None) -> dict:
    if tol is None:
        tol = {"kind": "absolute", "value": 0.01}
    return {
        "submissionId": "sub_test_num",
        "schemaVersion": "1.0",
        "problem": {
            "id": "prob_numeric_01",
            "answer": {
                "type": "numeric",
                "expected": expected,
                "tolerance": tol,
            },
        },
        "submission": {"type": "numeric", "value": student_value},
        "options": {"partialCredit": False, "feedbackLevel": "detailed"},
    }


def mc_event(selected_ids: list, correct_ids=None) -> dict:
    if correct_ids is None:
        correct_ids = ["b"]
    return {
        "submissionId": "sub_test_mc",
        "schemaVersion": "1.0",
        "problem": {
            "id": "prob_mc_01",
            "answer": {
                "type": "multipleChoice",
                "correctIds": correct_ids,
            },
        },
        "submission": {"type": "multipleChoice", "selectedIds": selected_ids},
        "options": {"partialCredit": False, "feedbackLevel": "detailed"},
    }


# ---------------------------------------------------------------------------
# Symbolic tests
# ---------------------------------------------------------------------------

def test_symbolic_correct_full_response():
    result = handler(symbolic_event("3x^2 + 2"), None)
    assert result["verdict"] == "correct"
    assert result["score"] == 1.0
    assert result["error"] is None
    assert result["feedback"]["summary"] == "Correct."
    assert len(result["feedback"]["blocks"]) == 1
    assert result["diagnostics"]["graderUsed"] == "symbolic_v1"
    assert result["diagnostics"]["model"] is None
    assert result["diagnostics"]["costUsd"] == 0
    assert isinstance(result["diagnostics"]["processingMs"], int)


def test_symbolic_correct_commutative():
    result = handler(symbolic_event("2 + 3x^2"), None)
    assert result["verdict"] == "correct"
    assert result["score"] == 1.0


def test_symbolic_incorrect():
    result = handler(symbolic_event("2x + 3"), None)
    assert result["verdict"] == "incorrect"
    assert result["score"] == 0.0
    assert result["error"] is None
    assert result["feedback"]["summary"] == "Incorrect."


def test_symbolic_parse_failure():
    """Parse failure → verdict incorrect, error null."""
    result = handler(symbolic_event("???"), None)
    assert result["verdict"] == "incorrect"
    assert result["score"] == 0.0
    assert result["error"] is None
    assert "Could not parse" in result["feedback"]["blocks"][0]["markdown"]


# ---------------------------------------------------------------------------
# Numeric tests
# ---------------------------------------------------------------------------

def test_numeric_correct():
    result = handler(numeric_event(9.81), None)
    assert result["verdict"] == "correct"
    assert result["score"] == 1.0
    assert result["error"] is None
    assert result["diagnostics"]["graderUsed"] == "numeric_v1"


def test_numeric_incorrect():
    result = handler(numeric_event(9.70), None)
    assert result["verdict"] == "incorrect"
    assert result["score"] == 0.0
    assert result["error"] is None


# ---------------------------------------------------------------------------
# Multiple choice tests
# ---------------------------------------------------------------------------

def test_multiple_choice_correct():
    result = handler(mc_event(["b"]), None)
    assert result["verdict"] == "correct"
    assert result["score"] == 1.0
    assert result["error"] is None
    assert result["diagnostics"]["graderUsed"] == "multiple_choice_v1"


def test_multiple_choice_incorrect():
    result = handler(mc_event(["a"]), None)
    assert result["verdict"] == "incorrect"
    assert result["score"] == 0.0
    assert result["error"] is None


# ---------------------------------------------------------------------------
# Unknown answer type
# ---------------------------------------------------------------------------

def test_unknown_answer_type_returns_error():
    event = {
        "submissionId": "sub_test_unknown",
        "schemaVersion": "1.0",
        "problem": {
            "id": "prob_unknown",
            "answer": {
                "type": "freeform",
                "expected": "some answer",
            },
        },
        "submission": {"type": "freeform", "value": "student answer"},
        "options": {"partialCredit": False, "feedbackLevel": "detailed"},
    }
    result = handler(event, None)
    assert result["verdict"] is None
    assert result["score"] == 0.0
    assert result["error"] is not None
    assert len(result["error"]) > 0
