# ADR 0004 — Go Re-fetches Problem on Every Submission

**Status:** Accepted  
**Date:** 2026-05-09

## Context

The Fast Grader Lambda requires the problem's expected answer config (`expected`, `variables`, `tolerance`) to grade a submission. This config must come from somewhere. Two options:

1. **Client sends the answer config** — the client already has the full Problem document (fetched on page load), so it could include the grading config in the submission request.
2. **Go fetches the problem from DynamoDB** — the client sends only `problemId` + the student's answer; Go looks up the problem and assembles the Lambda payload.

## Decision

Go fetches the problem from DynamoDB on every submission. The client sends `{ "type": "symbolic", "value": "2x + 3" }` only.

## Rationale

- **Security:** if the client sends `expected`, a student could craft a request where `expected` matches their wrong answer and receive a `correct` verdict. The expected answer must never be client-controlled.
- The DynamoDB read is cheap relative to the Lambda invocation, which is cached anyway.

## Trade-offs accepted

- One additional DynamoDB read per submission (uncached). Acceptable — problem documents are small and reads are fast.
- The grading cache key is `hash(problem.answer + submission)`, so the problem must be fetched before the cache can even be checked. This is unavoidable given the security constraint.
