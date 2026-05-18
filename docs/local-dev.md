# Local Development Guide

## Prerequisites

- Go 1.24+
- Node.js 20+ and npm
- Python 3.10+
- Angular CLI: `npm install -g @angular/cli`

---

## Modes at a glance

| What you want to test | Recommended mode |
|---|---|
| UI layout, navigation, lesson/problem browsing | Mode A (stub grader) |
| Grading verdicts (correct vs. incorrect) | Mode A + grader-fast in isolation |
| End-to-end image transcription | Requires real AWS — not available locally |

---

## Mode A — Full stack, no AWS (recommended)

### 1. Start the API

```bash
cd gmath.api
USE_INMEM=true go run ./cmd/api/
```

`USE_INMEM=true` runs with no AWS credentials:
- In-memory repos seeded with 7 fixture problems across all graded types.
- Stub grader always returns `verdict: "correct"`, `score: 1.0`.
- Stub S3 presigner returns a fake upload URL (image upload will fail at the S3 PUT step).
- Stub SQS enqueuer is a no-op (SSE stream hangs indefinitely if you attempt an image submission).

Expected startup output:
```
{"level":"INFO","msg":"USE_INMEM=true: using in-memory repos and stub clients (local dev mode)"}
{"level":"INFO","msg":"starting server","port":"8080"}
```

### 2. Start the UI

In a second terminal:

```bash
cd gmath.ui
npm install        # first time only
ng serve
```

Open `http://localhost:4200`. The Angular dev server proxies `/api/*` to `http://localhost:8080` (see `gmath.ui/proxy.conf.json`), so the browser only ever talks to port 4200. This also means VS Code Remote SSH only needs to forward 4200 — 8080 stays inside the remote.

### 3. UI walkthrough

**Lessons list** (`/lessons`)
- Loads one seeded lesson: *Introduction to Derivatives*.
- Click the lesson to see the lesson detail page.

**Lesson detail** (`/lessons/lesson_derivatives_intro`)
- Renders the full block sequence: prose, block math (KaTeX), callout boxes, an image block, and an embedded exercise reference.
- Clicking the exercise reference navigates to the problem.

**Problem** (`/problems/prob_power_rule_01?lessonId=lesson_derivatives_intro`)
- Renders the problem prompt (prose + math blocks).
- The answer input auto-selects the right input type based on `answer.type`:
  - `symbolic` → MathLive math input
  - `numeric` → plain number field
  - `multipleChoice` → checkbox/radio list
  - `freeform` → text area
- Submit any answer — the stub grader returns `verdict: "correct"` every time.
- After grading, the feedback block renders below the verdict.
- Click **Try again** to reset the submission state.
- Progress for the lesson is updated on each graded submission.

**Image upload (stub mode)**
- The file input appears on any problem page.
- Clicking "upload" calls `POST /problems/{id}/upload-url` → returns a fake `https://stub.s3.example.com/...` URL.
- The browser PUT to that URL will fail (it's not a real endpoint).
- The SSE stream (`/problems/{id}/submissions/{sid}/events`) opens but never receives an event because the SQS enqueuer is a no-op.
- To test the full image flow, real AWS is required.

---

## API smoke tests

With the API running (`USE_INMEM=true`), open a third terminal.

### Content routes

```bash
# List lessons
curl -s -H "X-User-Id: dev" http://localhost:8080/lessons | python3 -m json.tool

# Get a lesson
curl -s -H "X-User-Id: dev" http://localhost:8080/lessons/lesson_derivatives_intro | python3 -m json.tool

# Lesson not found
curl -s -H "X-User-Id: dev" http://localhost:8080/lessons/does_not_exist
# → {"error":{"code":"NOT_FOUND","message":"lesson not found"}}

# Get a problem
curl -s -H "X-User-Id: dev" http://localhost:8080/problems/prob_power_rule_01 | python3 -m json.tool

# Auth — missing header
curl -s http://localhost:8080/lessons
# → {"error":{"code":"UNAUTHORIZED","message":"missing X-User-Id"}}

# CORS preflight (no auth required)
curl -s -X OPTIONS -o /dev/null -w "%{http_code}" http://localhost:8080/lessons
# → 204
```

### Grading (stub — all return correct)

```bash
# Symbolic
curl -s -X POST \
  -H "X-User-Id: dev" -H "Content-Type: application/json" \
  -d '{"type":"symbolic","value":"3x^2+2"}' \
  http://localhost:8080/problems/prob_power_rule_01/submissions | python3 -m json.tool

# Numeric
curl -s -X POST \
  -H "X-User-Id: dev" -H "Content-Type: application/json" \
  -d '{"type":"numeric","value":6}' \
  http://localhost:8080/problems/prob_numeric_example_01/submissions | python3 -m json.tool

# Multiple choice
curl -s -X POST \
  -H "X-User-Id: dev" -H "Content-Type: application/json" \
  -d '{"type":"multipleChoice","selectedIds":["choice_power_rule"]}' \
  http://localhost:8080/problems/prob_mc_single_01/submissions | python3 -m json.tool

# Problem not found
curl -s -X POST \
  -H "X-User-Id: dev" -H "Content-Type: application/json" \
  -d '{"type":"symbolic","value":"0"}' \
  http://localhost:8080/problems/does_not_exist/submissions
# → {"error":{"code":"NOT_FOUND","message":"problem not found"}}
```

### Progress

```bash
# First visit — no record (404 is correct)
curl -s -H "X-User-Id: dev" http://localhost:8080/progress/lesson_derivatives_intro
# → {"error":{"code":"NOT_FOUND","message":"progress not found"}}

# Update progress
curl -s -X PUT \
  -H "X-User-Id: dev" -H "Content-Type: application/json" \
  -d '{"status":"in_progress","lastScore":0.5}' \
  http://localhost:8080/progress/lesson_derivatives_intro | python3 -m json.tool

# Retrieve updated progress
curl -s -H "X-User-Id: dev" http://localhost:8080/progress/lesson_derivatives_intro | python3 -m json.tool
# → {"userId":"dev","lessonId":"lesson_derivatives_intro","status":"in_progress","lastScore":0.5}
```

---

## Run tests

**API:**
```bash
cd gmath.api
go test ./...
```

All tests are hermetic — no AWS or network required.

**UI:**
```bash
cd gmath.ui
npx ng test --watch=false --browsers=ChromeHeadless
```

**grader-fast:**
```bash
cd grader-fast
pip install -r requirements.txt
python3 -m pytest tests/ -v
```

**transcriber-image (unit tests only, no API key needed):**
```bash
cd transcriber-image
pip install -r requirements.txt
pytest -v -m "not integration"
```

---

## Testing real grading (grader-fast in isolation)

The stub grader always returns `correct`, so it won't catch grading bugs. To test actual verdict logic without AWS, invoke the Lambda handler directly as a Python function.

**Correct answer:**
```bash
cd grader-fast
python3 - <<'EOF'
import json, sys
sys.path.insert(0, '.')
from handler import handler

event = {
    "submissionId": "local_01",
    "schemaVersion": "1.0",
    "problem": {
        "id": "prob_power_rule_01",
        "answer": {
            "type": "symbolic",
            "expected": "3x^2 + 2",
            "variables": ["x"],
            "tolerance": {"kind": "symbolic_equivalence"},
        },
    },
    "submission": {"type": "symbolic", "value": "2 + 3x^2"},
    "options": {},
}
print(json.dumps(handler(event, None), indent=2))
EOF
```
Expected: `"verdict": "correct"`, `"score": 1.0`

**Wrong answer:**
```bash
cd grader-fast
python3 - <<'EOF'
import json, sys
sys.path.insert(0, '.')
from handler import handler

event = {
    "submissionId": "local_02",
    "schemaVersion": "1.0",
    "problem": {
        "id": "prob_power_rule_01",
        "answer": {
            "type": "symbolic",
            "expected": "3x^2 + 2",
            "variables": ["x"],
            "tolerance": {"kind": "symbolic_equivalence"},
        },
    },
    "submission": {"type": "symbolic", "value": "2x + 3"},
    "options": {},
}
print(json.dumps(handler(event, None), indent=2))
EOF
```
Expected: `"verdict": "incorrect"`, `"score": 0.0`

See `grader-fast/README.md` for numeric and multiple-choice examples.

---

## Seeded content

The in-memory repo contains these problems:

| ID | Type | Topic |
|---|---|---|
| `prob_power_rule_01` | symbolic | Power rule derivative |
| `prob_constant_rule_01` | symbolic | Constant rule |
| `prob_numeric_example_01` | numeric | Evaluate f'(3) |
| `prob_numeric_pi_01` | numeric (absolute tolerance) | Approximate π |
| `prob_numeric_relative_01` | numeric (relative tolerance) | Estimation within 5% |
| `prob_mc_single_01` | multipleChoice (single) | Identify the power rule |
| `prob_mc_multi_01` | multipleChoice (multi) | Identify even functions |

All problems are referenced by the single seeded lesson: `lesson_derivatives_intro`.

---

## Notes

- **`GET /progress/{lessonId}` returns 404 on first visit** — correct behaviour. No record exists until a submission is graded. The UI treats 404 as "not started" and creates the record on first submission.
- **Image upload and SSE** require real AWS. In stub mode the upload URL is fake, the PUT will fail, and the SSE stream hangs. This is expected.
- **`INTERNAL_SECRET` is not set in `USE_INMEM` mode** — the server logs a warning and the `/internal/` callback route is unprotected. This is fine locally.
- **Production env vars** are documented in `gmath.api/README.md`.
