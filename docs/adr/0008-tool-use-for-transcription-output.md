# ADR 0008 — Tool Use for Structured Transcription Output

**Status:** Accepted  
**Date:** 2026-05-10

## Context

The Image Transcriber Lambda must return a structured result: `{ finalAnswer: { latex, confidence }, steps: [{ latex }] }`. Two approaches were considered:

1. **Tool use** — define a `report_transcription` tool and force Claude to call it via `tool_choice`. The Lambda reads the `input` dict off the tool use block; no text parsing.
2. **Instructed JSON** — system prompt says "respond only with JSON matching this schema." Parse the response text.

## Decision

The Lambda uses tool use with `tool_choice={"type": "tool", "name": "report_transcription"}`.

## Rationale

Tool use guarantees the exact output shape regardless of what else Claude emits (prose, chain-of-thought preamble, markdown fences). Instructed JSON is fragile at the edges — Claude may wrap output in triple-backtick fences, add a preamble sentence, or omit fields under ambiguity. With tool use, a missing or malformed response is a catchable exception, not a silent parse failure that produces a bad `TranscriptionResult`.

## Trade-offs accepted

- Slightly more boilerplate in the Lambda (tool definition dict, `tool_use` block extraction vs. `json.loads(response.content[0].text)`).
- If Anthropic changes the tool use API shape, the Lambda needs updating — same risk applies to instructed JSON.
