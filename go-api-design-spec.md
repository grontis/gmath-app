# Go API — Design Spec

**Status:** Initial design, v0.1  
**Companion docs:** `math-learning-platform-architecture.md`, `ui-design-spec.md`  
**Stack:** Go · chi · DynamoDB · S3 · SQS · Lambda (AWS SDK) · SSE

---

## 1. Overview

The Go API is the single orchestration layer between the Angular SPA and all backend services. It owns HTTP routing, auth, submission lifecycle, Lambda invocation, caching, and async result delivery. The Lambda functions stay pure functions; no state, no orchestration logic lives inside them.

---

## 2. Project Structure

```
gmath.api/
  cmd/
    api/
      main.go           ← wires config, router, starts server
  internal/
    handler/            ← HTTP layer: parse request, call service, write response
    service/            ← orchestration: fetch problem, invoke grader, write submission
    repo/               ← DynamoDB access (Content, Submissions, Progress)
    lambda/             ← Lambda client interfaces + AWS SDK implementations
    cache/              ← GradeCache interface + in-memory LRU implementation
    middleware/         ← auth, logging, CORS
    config/             ← env var loading
  go.mod
  go.sum
```

**Layering rule:** `handler` calls `service`; `service` calls `repo` and `lambda`; nothing calls `handler`. HTTP types (`http.Request`, `http.ResponseWriter`) never appear below the `handler` layer.

---

## 3. HTTP Router

**chi** — thin wrapper over `net/http`. All middleware is standard `http.Handler`. Routes are grouped by resource.

```go
r := chi.NewRouter()
r.Use(middleware.Logger)
r.Use(middleware.CORS)
r.Use(middleware.Auth)   // X-User-Id passthrough (Phase A)

r.Get("/lessons", handler.ListLessons)
r.Get("/lessons/{id}", handler.GetLesson)
r.Get("/problems/{id}", handler.GetProblem)

r.Post("/problems/{id}/submissions", handler.CreateSubmission)
r.Post("/problems/{id}/upload-url", handler.GetUploadURL)
r.Get("/problems/{id}/submissions/{sid}/events", handler.SubmissionEvents)

r.Get("/progress/{lessonId}", handler.GetProgress)
r.Put("/progress/{lessonId}", handler.UpdateProgress)

r.Post("/internal/transcriptions/{id}/result", handler.TranscriptionCallback)
```

---

## 4. Middleware Stack

### Auth (`middleware.Auth`)

Phase A implementation: reads `X-User-Id` header, injects into request context.

```go
type contextKey string
const userKey contextKey = "userId"

func Auth(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        userId := r.Header.Get("X-User-Id")
        if userId == "" {
            http.Error(w, "missing X-User-Id", http.StatusUnauthorized)
            return
        }
        ctx := context.WithValue(r.Context(), userKey, userId)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

All handlers read identity via `ctx.Value(userKey)` — never from the request header directly. Swapping in real JWT auth = replace this one middleware; no handler changes.

The `/internal/` routes use a separate middleware that validates a shared secret header (`X-Internal-Secret`) instead of `X-User-Id`.

### Other middleware

- **Logger** — structured request logging (method, path, status, latency)
- **CORS** — allows the Angular origin; configurable via env var

---

## 5. Config

Loaded from environment variables at startup. No config files in source.

```go
type Config struct {
    Port              string // API listen port
    DynamoDBRegion    string
    ContentTable      string
    SubmissionsTable  string
    ProgressTable     string
    S3Bucket          string
    SQSQueueURL       string
    GraderLambdaName  string
    InternalSecret    string // shared secret for /internal/ routes
    AllowedOrigin     string // CORS
}
```

---

## 6. Route Details

### `GET /lessons` — list lessons

Reads from `Content` table, filters `kind = "lesson"` via GSI `byKindTopic`.  
Response: `{ lessons: Lesson[] }`

### `GET /lessons/:id` — get lesson

Reads from `Content` table by PK.  
Response: full `Lesson` document.

### `GET /problems/:id` — get problem

Reads from `Content` table by PK.  
Response: full `Problem` document (prompt, answer config, hints, solution).

> **Note:** The `answer.expected` field is included in the response — it is used by the UI to pre-populate the answer input for certain problem types. The grader never trusts the client's copy of the expected answer; Go re-fetches the problem from DynamoDB on every submission.

### `POST /problems/:id/submissions` — grade a submission

**Request body** (client sends answer value only):
```json
{ "type": "symbolic", "value": "2x + 3" }
```

**Go's sequence:**
1. Extract `userId` from context.
2. Generate `submissionId` (`sub_` + UUID).
3. Fetch problem from DynamoDB by `problemId`.
4. Assemble full Lambda payload (problem answer config + submission + submissionId).
5. Check LRU cache: `hash(problem.answer + submission)` → hit: return cached result.
6. Miss: invoke `grader-fast` Lambda synchronously via AWS SDK.
7. Write result to `Submissions` table.
8. Populate cache.
9. Return `GradeResult`.

**Response:** `GradeResult` as defined in architecture spec §4.

**Why Go re-fetches the problem:** the expected answer must never be client-controlled. A student sending a crafted `expected` value could force a `correct` verdict.

### `POST /problems/:id/upload-url` — get S3 pre-signed URL

Returns a pre-signed S3 `PUT` URL valid for 5 minutes. The client uploads the image directly to S3.

**Response:**
```json
{
  "uploadUrl": "https://s3.amazonaws.com/...",
  "objectKey": "uploads/sub_abc123.jpg"
}
```

After uploading, the client calls `POST /problems/:id/submissions` with `{ "type": "image", "objectKey": "..." }` to register the submission and start the async transcription flow.

> **Note:** `type: "image"` is the only submission type handled differently by `POST /problems/:id/submissions` — it does not invoke the Fast Grader. Instead it writes an `awaiting_transcription` record and enqueues an SQS message.

### `GET /problems/:id/submissions/:sid/events` — SSE stream

Opens a `text/event-stream` response. Go registers the writer in the **Connection Registry** (`submissionId → http.Flusher`). Emits:

```
event: transcription_ready
data: {"transcriptionId":"...","finalAnswer":{"latex":"3x+2","confidence":0.92},"steps":[...]}

event: graded
data: {"verdict":"correct","score":1.0,"feedback":{...},"diagnostics":{...}}

event: error
data: {"message":"transcription failed"}
```

Client closes the connection after receiving a terminal event (`graded` or `error`). Go removes the entry from the registry on connection close.

### `POST /internal/transcriptions/:id/result` — Lambda callback

Protected by `X-Internal-Secret` header (validated by internal middleware, not the user auth middleware).

**Request body:** `TranscriptionResult` as defined in architecture spec §4.

**Go's sequence:**
1. Validate secret header.
2. Write `TranscriptionResult` to the `Submissions` row in DynamoDB.
3. Look up the SSE writer in the Connection Registry by `transcriptionId`.
4. If found: emit `transcription_ready` event and flush.
5. If not found (client disconnected): result is persisted in DynamoDB; client can poll on reconnect (future work).

### `GET /progress/:lessonId` — get lesson progress

Returns progress record for `(userId, lessonId)` from the `Progress` table.  
Response: `{ lessonId, status, lastScore, completedAt }`

### `PUT /progress/:lessonId` — update lesson progress

Upserts a `Progress` row for `(userId, lessonId)`.  
Body: `{ "status": "completed", "lastScore": 0.9 }`

---

## 7. Caching

**Interface** (in `internal/cache`):

```go
type GradeCache interface {
    Get(key string) (*GradeResult, bool)
    Set(key string, result *GradeResult)
}
```

**Phase A–B implementation:** in-memory LRU (`golang-lru` or equivalent). Cache key: `sha256(problem.answer JSON + submission JSON)`.

Cache misses are safe — they result in a Lambda invocation that would have happened anyway. A cache hit on a `correct` submission is safe because problem answer configs are immutable per version (new versions get new IDs per architecture spec §8).

Swap path: replace the in-memory impl with a Redis-backed impl when Go scales to multiple instances. No handler or service code changes.

---

## 8. Lambda Clients

**Interface** (in `internal/lambda`):

```go
type GraderClient interface {
    Grade(ctx context.Context, req GradeRequest) (*GradeResult, error)
}

type TranscriberEnqueuer interface {
    Enqueue(ctx context.Context, req TranscribeRequest) error
}
```

Phase A: stub implementations that return mock data (allows full handler/service testing without AWS).  
Phase B+: AWS SDK implementations — `GraderClient` uses `lambda.Invoke`; `TranscriberEnqueuer` uses `sqs.SendMessage`.

---

## 9. DynamoDB Repo Layer

**Interface** (in `internal/repo`):

```go
type ContentRepo interface {
    GetLesson(ctx context.Context, id string) (*Lesson, error)
    ListLessons(ctx context.Context) ([]Lesson, error)
    GetProblem(ctx context.Context, id string) (*Problem, error)
}

type SubmissionsRepo interface {
    CreateSubmission(ctx context.Context, sub Submission) error
    UpdateSubmission(ctx context.Context, id string, update SubmissionUpdate) error
    GetSubmission(ctx context.Context, userId, submissionId string) (*Submission, error)
}

type ProgressRepo interface {
    GetProgress(ctx context.Context, userId, lessonId string) (*Progress, error)
    UpsertProgress(ctx context.Context, p Progress) error
}
```

Implementations use the AWS SDK v2 DynamoDB client. Table names come from `Config`.

---

## 10. Error Handling

All error responses use a consistent envelope:

```json
{ "error": { "code": "NOT_FOUND", "message": "problem not found" } }
```

**Error vs Verdict:** a grader `error` (Lambda timeout, malformed input) is retried by Go. A `verdict: "incorrect"` is a valid outcome and is never retried. This maps to HTTP: grader errors surface as `502`; verdicts always return `200`.

---

## 11. Implementation Phases

### Phase A — Foundation
- Project scaffold (`go.mod`, `cmd/api/main.go`, `internal/` packages)
- chi router wired with Logger, CORS, Auth middleware
- Config loading from env vars
- DynamoDB repo stubs (interfaces defined, in-memory map implementations for local dev)
- Content routes: `GET /lessons`, `GET /lessons/:id`, `GET /problems/:id`
- Angular can replace mock content services with real API calls after this phase

### Phase B — Fast Grader
- AWS SDK DynamoDB repo implementations (Content, Submissions tables)
- `GraderClient` AWS SDK implementation (Lambda.Invoke)
- In-memory LRU `GradeCache`
- `POST /problems/:id/submissions` (symbolic, numeric, multipleChoice, freeform)
- `GET /progress/:lessonId`, `PUT /progress/:lessonId`

### Phase C — Image Path
- S3 pre-signed URL generation: `POST /problems/:id/upload-url`
- `type: "image"` branch in `POST /problems/:id/submissions` (write `awaiting_transcription`, enqueue SQS)
- `TranscriberEnqueuer` AWS SDK implementation (SQS.SendMessage)
- SSE endpoint + in-process Connection Registry
- `POST /internal/transcriptions/:id/result` callback + internal secret middleware

### Phase D — Authoring (future)
- `POST /lessons`, `PUT /lessons/:id` — content write routes with JSON Schema validation
- `POST /problems`, `PUT /problems/:id`
- LLM-generated content intake path

---

## 12. Key Design Decisions

**chi over stdlib or echo.**  
Stays close to `net/http`; no custom context type. Every middleware is a plain `http.Handler`. Easy to eject.

**`X-User-Id` passthrough auth in Phase A.**  
All handlers read identity from `ctx.Value(userKey)`. Real auth replaces one middleware file; handlers are untouched.

**Go re-fetches the problem on every submission.**  
The expected answer must never be client-controlled. DynamoDB read is cheap; the Lambda invocation is the expensive step and is cached anyway.

**Lambda→Go callback for transcription result delivery.**  
Fewer moving parts than DynamoDB Streams or a results queue. Lambda POSTs to `/internal/transcriptions/:id/result`; Go pushes to the waiting SSE client. Protected by shared secret.

**SSE over WebSocket for realtime push.**  
All realtime traffic is server-to-client (transcription result, then grade result). SSE is unidirectional, simpler to implement in Go and Angular, and HTTP/2 multiplexes it for free.

**In-memory LRU cache with swappable interface.**  
Cache misses are safe (they just cause a Lambda call). No external infrastructure in Phase A–C. Swap to Redis when Go scales horizontally.

**Content write routes deferred.**  
Phase A–C focuses on the student-facing read + submission paths. Authoring (Phase D) adds write routes with JSON Schema validation.
