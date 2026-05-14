# ADR 0006 — parse_expr() with Restricted Locals Instead of sympify()

**Status:** Accepted

## Context

SymPy's default parsing function, `sympify()`, uses Python's `eval()` under the hood. Passing untrusted student input directly to `sympify()` allows arbitrary Python code execution inside the Lambda.

A student can bypass the Angular UI and POST any string as `submission.value`. Even with AsciiMath normalization at the UI layer, the Lambda must treat all input as untrusted.

## Decision

The Fast Grader Lambda uses `parse_expr()` from `sympy.parsing.sympy_parser` with:
- `local_dict` restricted to only the variable names declared in `problem.answer.variables` (e.g., `{"x": Symbol("x")}`). No builtins, no SymPy namespace.
- `transformations='all'` to handle common math notation (implicit multiplication, `^` as exponentiation, standard function names).

`sympify()` is never used on student-supplied input.

## Consequences

- Malformed or unparseable input raises a `SympifyError`, caught by the Lambda and returned as `verdict: "incorrect"` with a "could not parse your answer" feedback message — not as a grader `error`.
- Variables outside `problem.answer.variables` are not resolvable, so `f(x) = x^2` submitted for a single-variable problem cannot inject unexpected symbols.
- This is a hard constraint: any future grader code that parses student input must follow the same pattern.
