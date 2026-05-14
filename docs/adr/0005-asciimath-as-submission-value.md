# ADR 0005 — AsciiMath as the Submission Value Format for Symbolic Answers

**Status:** Accepted

## Context

MathLive (the symbolic input editor) emits LaTeX by default via its `.value` property. LaTeX is the natural display format for math, but SymPy cannot parse it directly — `\frac{x}{2}` is not valid SymPy input.

Two options were considered for bridging student input to the Fast Grader Lambda:

1. **Convert LaTeX → SymPy in the Lambda** using `sympy.parsing.latex`. This keeps the Angular layer simple but puts a fragile, poorly-maintained parser in the hot path.
2. **Normalize at input time in Angular** using MathLive's `getValue('ascii-math')`, which produces SymPy-compatible notation (`x^2`, `2x`, `sqrt(x)`). The Lambda uses `parse_expr()` with `transformations='all'`.

## Decision

Normalize at input time. `SymbolicInputComponent` calls `getValue('ascii-math')` and emits both:
- `value` (AsciiMath) — sent in the submission, parsed by SymPy
- `displayValue` (LaTeX from `.value`) — retained for rendering feedback only, never sent to the grader

## Consequences

- The Lambda stays simple: pure SymPy parsing, no LaTeX conversion dependency.
- `problem.answer.expected` must also be authored in AsciiMath/SymPy-compatible format (not LaTeX). LaTeX fractions (`\frac`) and special notation are not valid in problem documents.
- A student bypassing the UI and POSTing raw LaTeX to the API will get a parse failure, which the Lambda returns as `verdict: "incorrect"` with a "could not parse" feedback message.
