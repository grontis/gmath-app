"""Numeric answer grading with absolute and relative tolerance."""

DEFAULT_TOLERANCE = {"kind": "absolute", "value": 1e-9}


def grade_numeric(student_val: float, expected: float, tolerance: dict = None) -> bool:
    """Return True if student_val is within tolerance of expected.

    tolerance dict keys:
      kind  - "absolute" or "relative"
      value - the tolerance threshold

    When tolerance is None or missing 'kind', the default absolute tolerance
    of 1e-9 is used.
    """
    if tolerance is None:
        tolerance = DEFAULT_TOLERANCE

    kind = tolerance.get("kind", DEFAULT_TOLERANCE["kind"])
    value = tolerance.get("value", DEFAULT_TOLERANCE["value"])

    delta = abs(student_val - expected)

    if kind == "absolute":
        return delta <= value
    elif kind == "relative":
        if expected == 0:
            # relative tolerance against zero is ill-defined; fall back to absolute
            return delta <= value
        return delta / abs(expected) <= value
    else:
        raise ValueError(f"Unknown tolerance kind: {kind!r}")
