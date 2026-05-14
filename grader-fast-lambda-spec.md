# `grader-fast` Lambda — Design Spec

**Status:** Specified, not yet implemented  
**Companion docs:** `math-learning-platform-architecture.md`, `go-api-design-spec.md`  
**Stack:** AWS Lambda · Python · SymPy

---

## 1. Overview

`grader-fast` is a stateless pure function invoked synchronously by the Go API. It grades symbolic, numeric, and multiple-choice submissions using SymPy and returns a structured verdict with feedback. Sub-200ms target (warm).

**Single entry point:**

```python
def handler(event: dict, context) -> dict:
    # event is a GradeRequest JSON object
    # returns a GradeResult JSON object
```

No state, no DB, no LLM calls. Same input → same output. The Go API owns submission persistence, caching, and retries.

---

## 2. Scope

| Answer type | Implemented | Notes |
|---|---|---|
| `symbolic` | Yes | SymPy equivalence |
| `numeric` | Yes | Absolute or relative tolerance |
| `multipleChoice` | Yes | Set equality |
| `set` | Future | Easy add alongside symbolic |
| `interval` | Future | Easy add alongside numeric |
| `freeform` | Out of scope | Requires LLM — separate Lambda |

Scores are binary: `1.0` (correct) or `0.0` (incorrect). Partial credit is not implemented.

---

## 3. Request / Response Contract

Matches the Go `GradeRequest` / `GradeResult` types in `gmath.api/internal/domain/types.go`.

**Request:**

```json
{
  "submissionId": "sub_abc123",
  "schemaVersion": "1.0",
  "problem": {
    "id": "prob_power_rule_01",
    "answer": {
      "type": "symbolic",
      "expected": "3x^2 + 2",
      "variables": ["x"],
      "tolerance": { "kind": "symbolic_equivalence" }
    }
  },
  "submission": {
    "type": "symbolic",
    "value": "2 + 3x^2"
  },
  "options": {
    "partialCredit": false,
    "feedbackLevel": "detailed"
  }
}
```

**Response:**

```json
{
  "submissionId": "sub_abc123",
  "verdict": "correct",
  "score": 1.0,
  "feedback": {
    "summary": "Correct.",
    "blocks": [
      { "type": "prose", "markdown": "Your answer `3x² + 2` is equivalent to the expected answer." }
    ]
  },
  "diagnostics": {
    "graderUsed": "symbolic_v1",
    "processingMs": 42,
    "model": null,
    "costUsd": 0
  },
  "error": null
}
```

---

## 4. Input Parsing (Security)

**Never use `sympify()` on student input.** It calls Python `eval()` and allows arbitrary code execution.

Use `parse_expr()` with a restricted `local_dict` **and** an explicit `global_dict`:

```python
from sympy import (
    sin, cos, tan, asin, acos, atan, sqrt, exp, log,
    pi, E, I, Abs, factorial, ceiling, floor,
    Integer, Float, Rational, Symbol,
)
from sympy.parsing.sympy_parser import parse_expr

_SAFE_GLOBALS = {
    "__builtins__": {},
    "sin": sin, "cos": cos, "tan": tan,
    "asin": asin, "acos": acos, "atan": atan,
    "sqrt": sqrt, "exp": exp, "log": log,
    "pi": pi, "E": E, "I": I,
    "Abs": Abs, "factorial": factorial,
    "ceiling": ceiling, "floor": floor,
    "Integer": Integer, "Float": Float, "Rational": Rational,
}

def parse_student_input(value: str, variables: list[str]):
    if '__' in value:
        raise ValueError("Expression contains disallowed characters")
    local_dict = {v: Symbol(v) for v in variables}
    return parse_expr(value, local_dict=local_dict, global_dict=_SAFE_GLOBALS, transformations="all")
```

> **Note:** `local_dict` alone does not sandbox `parse_expr` — it only restricts symbol resolution. Without an explicit `global_dict`, Python's `__builtins__` remain accessible via `eval()`, enabling arbitrary code execution. Always pass `global_dict` with `__builtins__: {}` and an explicit allowlist of safe SymPy names.

- `local_dict` contains only the variables declared in `problem.answer.variables`. No builtins. No SymPy namespace beyond the explicit allowlist.
- `transformations="all"` handles AsciiMath-compatible notation: implicit multiplication (`2x` → `2*x`), `^` as exponentiation, standard function names (`sin`, `cos`, `sqrt`).
- Input containing `__` (double underscores) is rejected before parsing — no legitimate math expression uses dunder names, and their presence indicates a class-escape attempt.
- A `SympifyError` or `TypeError` means the student's input was unparseable. Return `verdict: "incorrect"` with feedback "Could not parse your answer." Do **not** return a grader `error` — the function itself did not fail.

The same `parse_student_input()` function is used for both `submission.value` and `problem.answer.expected`.

---

## 5. Grading Logic by Answer Type

### 5.1 Symbolic (`tolerance.kind: "symbolic_equivalence"`)

```python
from sympy import expand, simplify

def grade_symbolic(student_expr, expected_expr) -> bool:
    return expand(simplify(student_expr - expected_expr)) == 0
```

Covers polynomial and rational function equivalence. Handles commutativity, expansion, and factoring.

**Does not cover** trigonometric identities. Those require `tolerance.kind: "trig_equivalence"`:

```python
from sympy import trigsimp

def grade_trig(student_expr, expected_expr) -> bool:
    return expand(trigsimp(student_expr - expected_expr)) == 0
```

`trig_equivalence` is only used when explicitly set in the problem document — never the default.

### 5.2 Numeric

```json
{
  "type": "numeric",
  "expected": 9.81,
  "unit": "m/s²",
  "tolerance": { "kind": "absolute", "value": 0.01 }
}
```

```python
def grade_numeric(student_val: float, expected: float, tolerance: dict) -> bool:
    delta = abs(student_val - expected)
    if tolerance["kind"] == "absolute":
        return delta <= tolerance["value"]
    elif tolerance["kind"] == "relative":
        return delta / abs(expected) <= tolerance["value"]
```

- `unit` is display-only — the grader ignores it and compares raw numbers.
- Default tolerance when unspecified: `{ "kind": "absolute", "value": 1e-9 }`.

### 5.3 Multiple Choice

```python
def grade_multiple_choice(selected_ids: list[str], correct_ids: list[str]) -> bool:
    return set(selected_ids) == set(correct_ids)
```

Order-independent. No partial credit.

---

## 6. Feedback Content

Always return the maximum useful feedback regardless of `feedbackLevel`. The `feedbackLevel` option is reserved for future step-level commentary and does not gate basic feedback today.

| Answer type | Correct feedback | Incorrect feedback |
|---|---|---|
| `symbolic` | "Your answer `{student simplified}` is equivalent to the expected answer." | "Your answer simplifies to `{student simplified}`. Expected `{expected}`." |
| `numeric` | "Correct. `{student}` is within tolerance of `{expected}`." | "Your answer `{student}` is outside the accepted range `{expected} ± {ε}`." |
| `multipleChoice` | "Correct." | "Your selection did not match the correct choice(s)." |
| parse failure | — | "Could not parse your answer. Check your input and try again." |

Feedback is returned as `feedback.blocks` using the standard Block schema — `{ "type": "prose", "markdown": "..." }`. The same `BlockRendererComponent` in Angular renders it.

---

## 7. Error vs. Verdict

These are distinct and drive different behaviour in the Go API:

| Field | Meaning | Go response |
|---|---|---|
| `verdict: "incorrect"` | Valid grading outcome — student got it wrong | Write to DB, return to client, do not retry |
| `error: "..."` | Lambda itself failed (crash, timeout, bad problem config) | Go retries; do not write a verdict |

Unparseable student input is `verdict: "incorrect"`, not an `error`.

---

## 8. Problem Document Authoring Constraint

`problem.answer.expected` must be in **AsciiMath-compatible format** — the same format MathLive emits via `getValue('ascii-math')`. It is parsed by the same `parse_student_input()` function as student submissions.

Valid:

```json
"expected": "3x^2 + 2"
"expected": "sqrt(x) + 1"
"expected": "x/2 + 3"
```

Invalid (LaTeX — will fail to parse):

```json
"expected": "3x^{2} + 2"
"expected": "\\sqrt{x} + 1"
"expected": "\\frac{x}{2} + 3"
```

See ADR 0005 for the rationale.

> **Known gap:** The existing `inmem/content.go` fixture for `prob_power_rule_01` uses `"expected": "3*x**2 + 2"` (Python/SymPy `**` notation) rather than AsciiMath `"3x^2 + 2"`. Both parse correctly via `parse_expr(transformations="all")`, so grading is unaffected. When adding the §10 seed problems, normalize all `expected` values to AsciiMath (`^`, implicit multiplication) to stay consistent with this authoring constraint.

---

## 9. Local Development

The Lambda is a pure Python function — test it directly with pytest, no AWS required.

```
grader-fast/
  handler.py         ← Lambda entry point
  grader/
    symbolic.py
    numeric.py
    multiple_choice.py
    feedback.py
  tests/
    test_symbolic.py
    test_numeric.py
    test_multiple_choice.py
```

The Go API's `USE_INMEM=true` mode uses a stub grader client that returns `verdict: "correct"` for all submissions. To test against the real Lambda locally, run the Lambda with a local HTTP wrapper and point `GRADER_LAMBDA_NAME` at it, or invoke `handler.py` directly in tests.

---

## 10. Seed Problems

Before deploying, hand-craft 5–10 problem documents covering each answer type with at least one known-correct and one known-incorrect submission. These serve as regression fixtures for the grader and as initial content for user testing.

Minimum set:

| Problem | Type | Tests |
|---|---|---|
| Power rule derivative | `symbolic` | `3x^2 + 2` correct; `2x + 3` incorrect |
| Constant rule | `symbolic` | `0` correct; `1` incorrect |
| Numeric approximation (π) | `numeric` (absolute) | `3.14159` correct; `3.0` incorrect |
| Numeric percentage | `numeric` (relative) | within 1% correct; 10% off incorrect |
| Multiple choice (single) | `multipleChoice` | correct id; wrong id |
| Multiple choice (multi) | `multipleChoice` | all correct ids; partial selection incorrect |
