"""Unit tests for grader/numeric.py."""

import pytest
from grader.numeric import grade_numeric


# ---------------------------------------------------------------------------
# Absolute tolerance
# ---------------------------------------------------------------------------

def test_absolute_exact_match():
    assert grade_numeric(9.81, 9.81, {"kind": "absolute", "value": 0.01}) is True


def test_absolute_within_tolerance():
    assert grade_numeric(9.80, 9.81, {"kind": "absolute", "value": 0.01}) is True


def test_absolute_outside_tolerance():
    assert grade_numeric(9.70, 9.81, {"kind": "absolute", "value": 0.01}) is False


def test_absolute_pi_exact():
    assert grade_numeric(3.14159, 3.14159, {"kind": "absolute", "value": 0.001}) is True


def test_absolute_pi_too_far():
    assert grade_numeric(3.0, 3.14159, {"kind": "absolute", "value": 0.001}) is False


# ---------------------------------------------------------------------------
# Relative tolerance
# ---------------------------------------------------------------------------

def test_relative_within_tolerance():
    """100.5 vs 100.0, 0.5% deviation, tol 1% → correct."""
    assert grade_numeric(100.5, 100.0, {"kind": "relative", "value": 0.01}) is True


def test_relative_outside_tolerance():
    """110.0 vs 100.0, 10% deviation, tol 1% → incorrect."""
    assert grade_numeric(110.0, 100.0, {"kind": "relative", "value": 0.01}) is False


# ---------------------------------------------------------------------------
# Default tolerance (no tolerance key)
# ---------------------------------------------------------------------------

def test_default_tolerance_exact():
    """Exact match with no tolerance specified → correct."""
    assert grade_numeric(9.81, 9.81) is True
