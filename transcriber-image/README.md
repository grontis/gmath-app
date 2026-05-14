# transcriber-image Lambda

AWS Lambda that transcribes handwritten math solution images using the Anthropic vision API and posts the result back to the Go API via HTTP callback.

---

## Overview

- **Trigger:** SQS event source mapping
- **Input:** `TranscribeRequest` JSON in each SQS record body
- **Output:** HTTP callback `POST /internal/transcriptions/{id}/result` to the Go API
- **Return value:** `None` (raises on transient failure for SQS retry)

---

## Environment Variables

| Variable | Required | Default | Description |
|---|---|---|---|
| `CALLBACK_BASE_URL` | Yes | — | Go API base URL (e.g. `https://api.gmath.io`) |
| `INTERNAL_SECRET` | Yes | — | Shared secret sent as `X-Internal-Secret` header on callback POST |
| `S3_BUCKET` | Yes | — | Expected S3 bucket name; `imageUrl` bucket is validated against this |
| `TRANSCRIBER_MODEL` | No | `claude-sonnet-4-6` | Anthropic model ID used for transcription |
| `MAX_IMAGE_BYTES` | No | `3932160` | Max raw image size in bytes (default 3.75 MB — Anthropic API limit after base64 encoding) |

`ANTHROPIC_API_KEY` must be set in the Lambda environment (or retrieved from Secrets Manager and set before the module is imported). It is read by the Anthropic SDK at module-level initialisation.

---

## Local Development

### Install dependencies

```bash
cd transcriber-image
pip install -r requirements.txt
```

### Run unit tests (no AWS or Anthropic credentials required)

```bash
cd transcriber-image
pytest -v --tb=short
```

### Run all tests including integration (requires `ANTHROPIC_API_KEY`)

```bash
cd transcriber-image
ANTHROPIC_API_KEY=sk-... pytest -v --tb=short
```

### Exclude integration tests explicitly

```bash
cd transcriber-image
pytest -v --tb=short -m "not integration"
```

---

## Directory Layout

```
transcriber-image/
  handler.py               ← Lambda entry point (SQS event → callback POST)
  transcriber/
    __init__.py
    prompt.py              ← SYSTEM_PROMPT, render_prompt_blocks(), build_user_message()
    tool.py                ← REPORT_TRANSCRIPTION_TOOL, parse_tool_response(), _estimate_cost()
    image.py               ← fetch_image() — S3 fetch, size/format validation
    callback.py            ← post_callback() — HTTP POST with 3-attempt retry and backoff
  tests/
    __init__.py
    test_prompt.py
    test_tool.py
    test_image.py
    test_callback.py
    test_handler.py
    test_integration.py    ← auto-skipped without ANTHROPIC_API_KEY
  requirements.txt
  README.md
```

---

## Packaging for Deployment

```bash
cd transcriber-image
pip install -r requirements.txt -t ./package
cp -r handler.py transcriber/ ./package/
cd package && zip -r ../transcriber-image.zip .
```

The resulting `transcriber-image.zip` contains `handler.py` and the `transcriber/` package at the root level, ready for Lambda deployment.

Lambda handler: `handler.handler`

---

## Error Handling Summary

| Situation | Lambda action | SQS behaviour |
|---|---|---|
| S3 `head_object` / `get_object` network error | Raise exception | Message retried |
| Image bucket mismatch | Callback `error: "invalid image url"` | Message consumed |
| Image exceeds `MAX_IMAGE_BYTES` | Callback `error: "image too large"` | Message consumed |
| Unsupported image format | Callback `error: "unsupported image format"` | Message consumed |
| Anthropic API timeout / 5xx | Raise exception | Message retried |
| Response contains no `tool_use` block | Callback `error: "transcription failed: ..."` | Message consumed |
| Callback POST fails after 3 retries | Raise exception | Message retried |
| All SQS retries exhausted | Message goes to DLQ | — |
