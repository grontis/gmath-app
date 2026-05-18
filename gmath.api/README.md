# gmath.api

Go API for gmath — the math learning platform. Provides HTTP routes for lesson content, problem retrieval, submission grading (via AWS Lambda), and lesson progress tracking.

Built with chi (router), AWS SDK v2 (DynamoDB + Lambda), and an in-memory LRU grade cache.

---

## Building

Build outputs go in `bin/` (gitignored):

```bash
go build -o bin/api ./cmd/api/
./bin/api
```

`bin/` and stray top-level binaries (`api`, `gmath-api`) are gitignored. Avoid `go build ./cmd/api/` without `-o`, which drops the binary at the package root.

---

## Running Locally

### With in-memory repos and stub grader (no AWS required)

Set `USE_INMEM=true` to run the full server without any AWS credentials. The server uses in-memory repos (seeded with fixture content) and a stub grader that always returns `correct`:

```bash
USE_INMEM=true go run ./cmd/api/
```

Expected startup log:
```json
{"level":"INFO","msg":"USE_INMEM=true: using in-memory repos and stub grader (local dev mode)"}
{"level":"INFO","msg":"starting server","port":"8080"}
```

All Phase A and Phase B routes work immediately. The stub grader returns `{"verdict":"correct","score":1.0,...}` for every submission.

### Against real AWS (production mode)

Set the following environment variables before running:

| Variable | Required | Default | Description |
|---|---|---|---|
| `DYNAMODB_REGION` | Yes | — | AWS region (e.g. `us-east-1`) |
| `CONTENT_TABLE` | No | `Content` | DynamoDB content table name |
| `SUBMISSIONS_TABLE` | No | `Submissions` | DynamoDB submissions table name |
| `PROGRESS_TABLE` | No | `Progress` | DynamoDB progress table name |
| `GRADER_LAMBDA_NAME` | Yes | — | ARN or name of the grader-fast Lambda |
| `INTERNAL_SECRET` | Yes | — | Shared secret for internal callbacks (Phase C) |
| `ALLOWED_ORIGIN` | No | `http://localhost:4200` | CORS allowed origin |
| `PORT` | No | `8080` | HTTP listen port |

AWS credentials are read from the default credential chain (`AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY` env vars, `~/.aws/credentials`, EC2 instance metadata, etc.).

```bash
DYNAMODB_REGION=us-east-1 \
CONTENT_TABLE=Content \
SUBMISSIONS_TABLE=Submissions \
PROGRESS_TABLE=Progress \
GRADER_LAMBDA_NAME=grader-fast \
go run ./cmd/api/
```

---

## Running Tests

```bash
go test ./...
```

All tests are hermetic — no AWS credentials or network access required. The test suite covers Phase A (content routes, auth, CORS) and Phase B (submission grading, grade cache, progress).

To run with verbose output:

```bash
go test -v ./...
```

---

## Smoke Tests

Start the server in one terminal (local dev mode):

```bash
USE_INMEM=true go run ./cmd/api/
```

Run smoke tests in another terminal:

### Phase A — Content Routes

```bash
# List lessons (200)
curl -s -H "X-User-Id: test" http://localhost:8080/lessons | python3 -m json.tool

# Get a specific lesson (200)
curl -s -H "X-User-Id: test" http://localhost:8080/lessons/lesson_derivatives_intro | python3 -m json.tool

# Get a lesson — not found (404)
curl -s -H "X-User-Id: test" http://localhost:8080/lessons/does_not_exist
# Expected: {"error":{"code":"NOT_FOUND","message":"lesson not found"}}

# Get a problem (200)
curl -s -H "X-User-Id: test" http://localhost:8080/problems/prob_power_rule_01 | python3 -m json.tool

# Get a problem — not found (404)
curl -s -H "X-User-Id: test" http://localhost:8080/problems/does_not_exist

# Auth — missing header (401)
curl -s http://localhost:8080/lessons
# Expected: {"error":{"code":"UNAUTHORIZED","message":"missing X-User-Id"}}

# CORS preflight (204 — no auth required)
curl -s -X OPTIONS -o /dev/null -w "%{http_code}" http://localhost:8080/lessons
# Expected: 204
```

### Phase B — Submission Grading

```bash
# Submit a symbolic answer (200 — stub grader always returns correct)
curl -s -X POST \
  -H "X-User-Id: user1" \
  -H "Content-Type: application/json" \
  -d '{"type":"symbolic","value":"3*x**2+2"}' \
  http://localhost:8080/problems/prob_power_rule_01/submissions | python3 -m json.tool
# Expected: {"submissionId":"sub_...","verdict":"correct","score":1.0,...}

# Submit a numeric answer (200)
curl -s -X POST \
  -H "X-User-Id: user1" \
  -H "Content-Type: application/json" \
  -d '{"type":"numeric","value":6}' \
  http://localhost:8080/problems/prob_numeric_example_01/submissions | python3 -m json.tool

# Submit an image (rejected — 400)
curl -s -X POST \
  -H "X-User-Id: user1" \
  -H "Content-Type: application/json" \
  -d '{"type":"image","objectKey":"s3://bucket/img.png"}' \
  http://localhost:8080/problems/prob_power_rule_01/submissions
# Expected: {"error":{"code":"BAD_REQUEST","message":"unsupported submission type: image"}}

# Submit to missing problem (404)
curl -s -X POST \
  -H "X-User-Id: user1" \
  -H "Content-Type: application/json" \
  -d '{"type":"symbolic"}' \
  http://localhost:8080/problems/does_not_exist/submissions
# Expected: {"error":{"code":"NOT_FOUND","message":"problem not found"}}
```

### Phase B — Progress Routes

```bash
# Get progress — first visit, no record (404)
curl -s -H "X-User-Id: user1" \
  http://localhost:8080/progress/lesson_derivatives_intro
# Expected: {"error":{"code":"NOT_FOUND","message":"progress not found"}}

# Update progress (200)
curl -s -X PUT \
  -H "X-User-Id: user1" \
  -H "Content-Type: application/json" \
  -d '{"status":"in_progress","lastScore":0.5}' \
  http://localhost:8080/progress/lesson_derivatives_intro | python3 -m json.tool
# Expected: {"userId":"user1","lessonId":"lesson_derivatives_intro","status":"in_progress","lastScore":0.5}

# Update progress as completed — completedAt auto-set (200)
curl -s -X PUT \
  -H "X-User-Id: user1" \
  -H "Content-Type: application/json" \
  -d '{"status":"completed","lastScore":1.0}' \
  http://localhost:8080/progress/lesson_derivatives_intro | python3 -m json.tool
# Expected: completedAt field is non-empty (auto-set to current UTC time)

# Get progress — after update (200)
curl -s -H "X-User-Id: user1" \
  http://localhost:8080/progress/lesson_derivatives_intro | python3 -m json.tool
# Expected: {"userId":"user1","lessonId":"lesson_derivatives_intro","status":"completed",...}
```

---

## Architecture

```
cmd/api/main.go         — dependency wiring, HTTP server
internal/
  config/               — env-var config loading
  domain/types.go       — shared types (Lesson, Problem, Submission, Progress, GradeResult, ...)
  handler/              — HTTP handlers (content, submission, progress)
  httputil/             — WriteJSON / WriteError helpers
  middleware/           — Auth, CORS, Logger middleware
  service/              — business logic (ContentService, SubmissionService, ProgressService)
  repo/
    interfaces.go       — ContentRepo, SubmissionsRepo, ProgressRepo interfaces + ErrNotFound
    inmem/              — in-memory repos (used in tests and USE_INMEM mode)
    dynamo/             — DynamoDB repo implementations
  lambda/               — GraderClient interface + AWS Lambda implementation
  cache/                — GradeCache interface + LRU implementation
  testutil/             — shared test stubs
```
