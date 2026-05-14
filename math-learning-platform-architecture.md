# Math Learning Platform — Architecture & Specifications

**Status:** Initial design, v0.2
**Stack:** Angular · Go · AWS (Lambda · DynamoDB · S3 · SQS) · Python (SymPy + vision LLM)

---

## 1. Overview

A web-based math learning platform supporting authored lessons, embedded exercises, and automated grading — including grading of student work submitted as photographs of handwritten solutions.

Core requirements:

- Lessons and problems are defined as JSON, programmatically insertable, and generatable by LLMs (Claude).
- Multiple problem types: symbolic, numeric, multiple choice, free-form, and image-based.
- Image submissions are *transcribed* to math text, shown to the student for verification/correction, then graded — so users can catch transcription errors before they affect their grade.
- Schema is extensible: new content blocks, new problem types, and new graders can be added without breaking existing content.

---

## 2. System Architecture

```
                        ┌─────────────────┐
                        │   Angular SPA   │
                        └────────┬────────┘
                                 │ HTTPS / WebSocket
                                 ▼
                        ┌─────────────────┐
                        │     Go API      │
                        │ (orchestration) │
                        └────────┬────────┘
                                 │
        ┌──────────┬─────────────┼─────────────┬──────────────┐
        ▼          ▼             ▼             ▼              ▼
   ┌─────────┐ ┌────────┐  ┌──────────┐  ┌──────────┐  ┌────────────┐
   │DynamoDB │ │   S3   │  │   SQS    │  │  Lambda: │  │  Lambda:   │
   │(content,│ │(images)│  │ (image   │  │  grader- │  │transcriber-│
   │ users,  │ │        │  │ jobs)    │  │  fast    │  │   image    │
   │ subs)   │ │        │  │          │  │ (SymPy)  │  │ (Vision    │
   │         │ │        │  │          │  │          │  │   LLM)     │
   └─────────┘ └────────┘  └────┬─────┘  └──────────┘  └─────▲──────┘
                                │                            │
                                └────────── triggers ────────┘
```

### Component Responsibilities

**Angular SPA**
- Renders lessons, problems, hints, solutions, and feedback through a single block-renderer component.
- Math display via KaTeX; math input via MathLive or MathQuill.
- Handles the transcription verification step: shows extracted answer in an editable field for the student to confirm or correct.
- Receives async results (transcription complete, grade complete) via WebSocket or SSE.

**Go API**
- All HTTP traffic, auth, content CRUD, user/session state.
- Orchestrates submissions: invokes graders synchronously, queues transcription jobs asynchronously, manages caching, idempotency, and retries.
- Single source of truth for orchestration logic; the Lambdas stay pure functions.

**Lambda: `grader-fast`**
- Stateless. Pure function: `grade(problem, submission, options) → result`.
- Lightweight dependencies (SymPy only, no LLM SDK), small cold start.
- Optionally runs with provisioned concurrency = 1 in production for snappy first response.
- Invoked synchronously by the Go API.

**Lambda: `transcriber-image`**
- Stateless. Pure function: `transcribe(imageUrl, problemContext) → transcription`.
- Heavy dependencies (Anthropic SDK, image fetch); cold start is acceptable because invocation is async.
- Triggered by SQS messages.
- Returns extracted final answer and (optionally) intermediate steps for display.

**DynamoDB**
- Content (lessons, problems), user state, submissions, progress.
- Schema designed around access patterns; see §3.

**S3**
- Solution images uploaded by students via pre-signed URLs.
- Image URLs passed to the transcriber Lambda for processing.

**SQS**
- Decouples transcription from the upload request (3–10s LLM call should not block HTTP).
- Triggers the transcriber Lambda directly via event source mapping.

---

## 3. Content Schema

All lessons and problems are JSON documents conforming to a published JSON Schema. The schema is the contract used for:

- Validation on insert.
- Prompting Claude when generating new content (output is always parseable).
- Generating Go structs and Angular TypeScript types (e.g. via `quicktype`).

### Block-based content

Both lessons and problems are compositions of typed blocks with a `type` discriminator. New block types extend the system without breaking old content.

**Initial block types:**

- `prose` — markdown text
- `math` — LaTeX, inline or block
- `example` — labeled, contains nested blocks
- `exerciseRef` — embedded reference to a problem
- `image` — figure with caption
- `callout` — info / warning / tip box

### Lesson document

```json
{
  "id": "lesson_derivatives_intro",
  "schemaVersion": "1.0",
  "kind": "lesson",
  "metadata": {
    "title": "Introduction to Derivatives",
    "topic": "calculus.derivatives",
    "difficulty": 2,
    "prerequisites": ["lesson_limits"],
    "estimatedMinutes": 30,
    "tags": ["derivatives", "calculus"]
  },
  "blocks": [
    { "type": "prose", "markdown": "A derivative measures..." },
    { "type": "math", "latex": "\\frac{d}{dx}x^2 = 2x", "display": "block" },
    { "type": "example", "title": "Power rule", "blocks": [ /* nested */ ] },
    { "type": "exerciseRef", "problemId": "prob_power_rule_01" }
  ]
}
```

### Problem document

```json
{
  "id": "prob_power_rule_01",
  "schemaVersion": "1.0",
  "kind": "problem",
  "metadata": {
    "topic": "calculus.derivatives",
    "difficulty": 2,
    "tags": ["derivatives"]
  },
  "prompt": [
    { "type": "prose", "markdown": "Find the derivative of" },
    { "type": "math", "latex": "f(x) = x^3 + 2x" }
  ],
  "answer": {
    "type": "symbolic",
    "expected": "3*x^2 + 2",
    "variables": ["x"],
    "tolerance": { "kind": "symbolic_equivalence" }
  },
  "hints": [
    { "level": 1, "blocks": [/* progressive hint blocks */] }
  ],
  "solution": {
    "blocks": [/* full worked solution */]
  }
}
```

### Answer types (discriminator on `answer.type`)

| Type | Expected payload | Validator |
|---|---|---|
| `symbolic` | LaTeX or sympy-parseable string | SymPy equivalence |
| `numeric` | number + optional unit + tolerance | Numeric within tolerance |
| `multipleChoice` | array of choice IDs | Set equality |
| `set` | array of values | Set equality (with symbolic) |
| `interval` | `[a, b]` with open/closed flags | Interval equivalence |
| `freeform` | text | LLM-judged against rubric |

New types are added by extending the discriminator, registering a grader in Lambda, and bumping the minor schema version.

### DynamoDB tables

Multi-table design for clarity. Single-table consolidation can come later if needed.

**`Content`** — lessons and problems
- PK: `id` (e.g., `lesson_derivatives_intro`)
- Attributes: `kind`, `topic`, `difficulty`, `tags`, `schemaVersion`, `document` (map)
- GSI `byKindTopic`: PK `kind`, SK `topic#difficulty` — for browsing by category

**`Users`**
- PK: `userId`
- Profile attributes

**`Submissions`**
- PK: `userId`
- SK: `createdAt#submissionId` — gives "recent submissions for user" for free
- Attributes: `problemId`, `submission` (map), `verdict`, `score`, `feedback`, `transcription`, `diagnostics`
- GSI `byProblem`: PK `problemId`, SK `createdAt` — for problem-level queries / regrades

**`Progress`**
- PK: `userId`
- SK: `lessonId`
- Attributes: `status`, `lastScore`, `completedAt`

**Trade-off note:** ad-hoc analytics ("average score per problem this week", "all problems where difficulty > 3 and any tag contains 'integral'") are awkward in DynamoDB. If instructor dashboards or gradebook reporting become important, plan a streaming path to S3 + Athena early.

---

## 4. Grading & Transcription Contracts

Two stateless Lambda functions, each with a single entry point. Both are pure functions; the Go API handles all orchestration.

### `/grade` — synchronous

Used for symbolic, numeric, multiple choice, and free-form (post-transcription) submissions.

**Request:**

```json
{
  "submissionId": "sub_abc123",
  "schemaVersion": "1.0",
  "problem": {
    "id": "prob_power_rule_01",
    "answer": {
      "type": "symbolic",
      "expected": "2*x + 3",
      "variables": ["x"],
      "tolerance": { "kind": "symbolic_equivalence" }
    }
  },
  "submission": {
    "type": "symbolic",
    "value": "3 + 2x"
  },
  "options": {
    "partialCredit": true,
    "feedbackLevel": "detailed"
  }
}
```

**Submission variants:**

```json
{ "type": "symbolic",       "value": "2x + 3" }
{ "type": "numeric",        "value": 3.14159, "unit": "rad" }
{ "type": "multipleChoice", "selectedIds": ["choice_b"] }
{ "type": "freeform",       "text": "Since f is continuous on [a,b]..." }
```

Note: there is no `image` submission type in `/grade`. Image submissions go through `/transcribe` first, then are submitted as `symbolic` (or another text-based type) once verified by the user.

**Response:**

```json
{
  "submissionId": "sub_abc123",
  "verdict": "correct",
  "score": 1.0,
  "feedback": {
    "summary": "Correct.",
    "blocks": [
      { "type": "prose", "markdown": "Nice — power rule applied cleanly." }
    ]
  },
  "diagnostics": {
    "graderUsed": "symbolic_v1",
    "processingMs": 84,
    "model": null,
    "costUsd": 0
  },
  "error": null
}
```

### `/transcribe` — asynchronous (via SQS)

Used for image submissions. Outputs structured math text for the user to verify before grading.

**Request:**

```json
{
  "transcriptionId": "txn_abc123",
  "schemaVersion": "1.0",
  "imageUrl": "s3://bucket/sub_abc123.png",
  "problem": {
    "id": "prob_power_rule_01",
    "prompt": [ /* problem prompt blocks for context */ ]
  },
  "options": {
    "extractSteps": true
  }
}
```

The problem prompt is passed as context so the LLM can disambiguate symbols and validate that what it's reading is plausible work for that problem.

**Response:**

```json
{
  "transcriptionId": "txn_abc123",
  "finalAnswer": {
    "latex": "3x + 2",
    "confidence": 0.92
  },
  "steps": [
    { "latex": "f(x) = x^3 + 2x" },
    { "latex": "f'(x) = 3x + 2" }
  ],
  "diagnostics": {
    "model": "claude-opus-4-7",
    "processingMs": 4820,
    "costUsd": 0.018
  },
  "error": null
}
```

The student sees `finalAnswer` in an editable field and `steps` as a read-only "here's what we read from your work" panel. After they confirm or correct the final answer, it is submitted to `/grade` as a `symbolic` (or other appropriate type) submission — the grader never sees the image.

### Field reference

- **`verdict`** — coarse enum: `correct` | `incorrect` | `partiallyCorrect` | `ungradeable`. Drives most UI.
- **`score`** — float in `[0.0, 1.0]`, used by gradebook.
- **`feedback.blocks`** — uses the same block schema as lessons; renders with the same Angular component.
- **`diagnostics`** — non-negotiable. Per-call model name, latency, and cost are essential when LLM calls are in the loop.
- **`error`** — non-null only for grader/transcriber failures (LLM timeout, malformed image). **Distinct from `verdict: "incorrect"`** — Go retries errors, never retries verdicts.

---

## 5. Submission Flows

### Fast graders (symbolic, numeric, multiple choice, free-form)

1. Client POSTs submission to Go API.
2. Go checks cache by `hash(problem.answer + submission)`. Hit → return cached result.
3. Miss → Go invokes `grader-fast` Lambda synchronously.
4. Go writes result to DynamoDB `Submissions`, updates cache, returns result to client.

Total latency: under 200ms typical (assuming Lambda is warm).

### Image submissions

1. Client requests pre-signed S3 upload URL from Go.
2. Client uploads image directly to S3.
3. Client POSTs submission record to Go (referencing the S3 object).
4. Go writes a row to `Submissions` with status `awaiting_transcription`, enqueues a message on SQS, returns immediately with a `submissionId`.
5. SQS triggers `transcriber-image` Lambda.
6. Transcriber writes result back via Go API (or directly to DynamoDB, with Go observing via DynamoDB Streams).
7. Go pushes transcription to client over WebSocket / SSE channel keyed by `submissionId`.
8. Client displays transcription in editable form. User confirms or corrects the final answer.
9. User submits → flows through the **fast grader path** above, with `submission.type: "symbolic"` (or other appropriate type).

The `Submissions` row carries both the original transcription and the user's confirmed/edited answer, so there's a full audit trail.

Total latency: 3–10s for the transcription step, then sub-200ms for grading.

---

## 6. Key Design Decisions

**Block-based content schema with discriminated unions.**
Lessons, problem prompts, hints, solutions, and grader feedback all use the same block format. One Angular renderer; one extension point for new block types.

**Lambdas are pure functions; orchestration lives in Go.**
No state, no queue, no DB inside the Lambdas. Same input → same output. Trivial to test, cache, and parallelize. The Go API owns submission lifecycle, caching, retries, and notifications.

**Two Lambdas, not one.**
`grader-fast` stays small and warm (sub-200ms target). `transcriber-image` carries heavy LLM dependencies and is invoked async, so cold start doesn't matter on its critical path.

**Transcribe, verify, then grade — image is never graded directly.**
Vision LLMs make OCR errors. Letting students confirm or correct the transcription before grading prevents OCR mistakes from causing wrong verdicts, and turns a hard problem (image grading) into a well-understood one (text grading) once verification is done.

**Caching lives in Go.**
Key by `hash(problem.answer + submission)`. Saves real money on Lambda invocations and LLM calls during student retry loops.

**Verdicts are not errors.**
`verdict: "incorrect"` is a valid grading outcome; `error` means the function itself failed. Different retry policy.

**JSON Schema is the contract.**
Drives validation, Claude generation prompts, and code generation for both Go and TypeScript.

**DynamoDB chosen for fit with Lambda + serverless ops.**
Trade-off accepted: ad-hoc analytics needs a separate path (S3 + Athena) when needed.

---

## 7. Tech Stack

| Layer | Choice | Notes |
|---|---|---|
| Frontend | Angular | Block renderer, KaTeX (display), MathLive or MathQuill (input) |
| API | Go | `net/http` or chi/echo; AWS SDK for DynamoDB / S3 / SQS / Lambda invoke |
| Fast grader | AWS Lambda (Python) | SymPy only; small zip; provisioned concurrency = 1 in prod |
| Image transcriber | AWS Lambda (Python) | Anthropic SDK + SymPy; SQS-triggered |
| DB | DynamoDB | Multi-table; GSIs for cross-cutting queries |
| Object storage | S3 | Pre-signed URLs for client upload |
| Queue | SQS | Triggers transcriber Lambda directly |
| Realtime | WebSocket or SSE | API Gateway WebSockets is an option for fully-serverless realtime |

---

## 8. Open Questions / Future Work

- **Step-level feedback after image grading.** The verify-before-grade flow loses automatic "you went wrong on line 2" commentary. Could be added later as a separate post-grading analysis Lambda (takes verified work + verdict, returns step commentary blocks). Probably opt-in, aggressively cached.
- **Authoring UX.** How do humans (vs. Claude) author content? A web-based block editor, or markdown-with-extensions compiled to JSON? Deferred until v1 content is in place.
- **Versioning of content.** When a problem's expected answer changes, what happens to past submissions? Likely: content is immutable per version; new versions get new IDs.
- **Adaptive sequencing.** Recommending the next lesson/problem based on student history. Out of scope for v1.
- **Partial credit rubrics for typed symbolic answers.** Step commentary on image submissions handled by the transcriber + future analysis Lambda; for typed symbolic answers, partial credit semantics need a design.
- **Internationalization.** Block schema currently assumes one language per document.
- **Cost ceilings.** Per-user / per-day LLM spend caps; Lambda concurrency limits and reserved concurrency to bound surprise costs.
- **Analytics path.** Postgres-style ad-hoc queries via DynamoDB Streams → S3 → Athena, when reporting needs warrant it.
- **Grader benchmarking.** A held-out set of submissions with known correct grades, run nightly to detect regressions in the LLM or in SymPy behavior.

---
