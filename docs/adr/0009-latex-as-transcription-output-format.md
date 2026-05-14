# ADR 0009 — LaTeX as Transcription Output Format (MathLive-Compatible Subset)

**Status:** Accepted  
**Date:** 2026-05-10

## Context

The Image Transcriber returns a `finalAnswer` for the student to verify before grading. ADR 0005 established AsciiMath as the **Submission Value** format the Fast Grader parses. This raises a question: should the transcriber return LaTeX (Claude's natural math dialect, right for display) or AsciiMath (what the grader eventually needs)?

## Decision

The transcriber returns LaTeX in `finalAnswer.latex`. The Angular UI loads this into MathLive for the Transcription Verification step, then calls `getValue('ascii-math')` when the student confirms to produce the AsciiMath Submission Value sent to the Fast Grader.

## Rationale

LaTeX is the right format for display: KaTeX renders it, MathLive edits it, and it's what Claude naturally emits. Asking Claude to emit AsciiMath instead risks poorer output quality (AsciiMath is less common in Claude's training data) and creates a display problem (the UI renders LaTeX, not AsciiMath).

The LaTeX → MathLive → AsciiMath round-trip is reliable only when Claude emits MathLive-compatible LaTeX. The transcriber system prompt therefore explicitly restricts output to a safe subset: `\frac` (not `\dfrac`), no `\left`/`\right`, no `\text{}`, standard function names only. This constraint is enforced via the system prompt, not post-processing.

## Trade-offs accepted

- If Claude emits a LaTeX construct outside the allowed subset, MathLive may fail to parse it silently. The student would see a broken render in the verification field and need to re-enter manually. This is recoverable (Transcription Verification exists precisely to catch transcription errors) but poor UX.
- The allowed LaTeX subset must be kept in sync between this ADR, the transcriber system prompt, and any future documentation.
