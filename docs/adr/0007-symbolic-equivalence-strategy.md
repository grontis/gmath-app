# ADR 0007 — expand(simplify()) as the Symbolic Equivalence Strategy

**Status:** Accepted

## Context

The Fast Grader needs a concrete implementation of `symbolic_equivalence` — the default tolerance kind for symbolic answers. The question is how aggressively to simplify before comparing.

Options considered:

1. **Direct equality** (`student == expected`) — fails for `2x + 3` vs `3 + 2x`. Too strict.
2. **`expand()` only** — handles polynomial expansion (`(x+1)(x-1)` vs `x^2-1`) but not rational simplification.
3. **`simplify()` only** — tries many strategies; handles most cases but is slow and can produce unexpected results on complex expressions.
4. **`expand(simplify(student - expected)) == 0`** — simplify first (catches rational/algebraic equivalences), then expand (normalises polynomial form). Fast in practice for the expressions students produce in a calculus/algebra course.

Trigonometric identity equivalence (`sin²x + cos²x = 1`) is explicitly out of scope for `symbolic_equivalence`. It requires `trigsimp()` and is gated behind a separate `tolerance.kind: "trig_equivalence"`.

## Decision

`symbolic_equivalence` is implemented as:

```python
from sympy import expand, simplify, Symbol

def are_equivalent(student_expr, expected_expr) -> bool:
    return expand(simplify(student_expr - expected_expr)) == 0
```

`trig_equivalence` uses `trigsimp()` and is added only when trig identity problems are authored.

## Consequences

- Covers all polynomial and rational function equivalences needed for calculus and algebra content.
- Does not cover trigonometric identities under `symbolic_equivalence` — trig problems must explicitly set `tolerance.kind: "trig_equivalence"`.
- Grading verdicts may change if this strategy is swapped out later (e.g., expressions that `simplify()` handles but a future lightweight check does not). Treat as a stable contract.
