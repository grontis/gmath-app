"""Multiple-choice answer grading."""


def grade_multiple_choice(selected_ids: list, correct_ids: list) -> bool:
    """Return True if selected_ids exactly matches correct_ids (order-independent)."""
    return set(selected_ids) == set(correct_ids)
