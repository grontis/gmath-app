# ADR 0003 — Lambda→Go HTTP Callback for Transcription Result Delivery

**Status:** Accepted  
**Date:** 2026-05-09

## Context

The Image Transcriber Lambda runs asynchronously (SQS-triggered, 3–10s). Its result must reach the client that submitted the image. Three delivery mechanisms were considered:

1. **Lambda POSTs to a Go callback endpoint** — Lambda calls `POST /internal/transcriptions/:id/result` on completion. Go updates DynamoDB and pushes to the waiting SSE client via the Connection Registry.
2. **Lambda writes to DynamoDB; Go watches via DynamoDB Streams** — Lambda writes the result row; a Go Streams consumer picks it up and pushes to the client.
3. **Lambda writes to a results SQS queue; Go polls it** — Go polls a second queue and routes results to clients.

## Decision

Lambda POSTs to a Go HTTP callback endpoint, protected by a shared secret header (`X-Internal-Secret`).

## Rationale

- Fewest moving parts: no DynamoDB Streams consumer, no second queue, no polling loop.
- Go is already a public HTTP server reachable from Lambda.
- The shared secret is sufficient protection for this phase (the endpoint returns no data and only accepts calls from within the AWS environment).
- DynamoDB Streams and a results queue add infrastructure that is harder to run and observe locally.

## Trade-offs accepted

- If Go runs as multiple instances, the Connection Registry (in-memory) won't be shared — a callback may reach the wrong instance. Mitigation: externalize the registry (Redis pub/sub) when Go scales horizontally.
- Lambda has a direct HTTP dependency on the Go API. If Go is down during transcription, the callback is lost. Mitigation: Lambda retries on failure (SQS visibility timeout); Go should persist the result to DynamoDB before pushing to SSE.
