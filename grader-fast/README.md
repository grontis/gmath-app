# grader-fast

Stateless Python Lambda that grades symbolic, numeric, and multiple-choice submissions using SymPy. Invoked synchronously by the Go API.

## Setup

```bash
cd grader-fast
pip install -r requirements.txt
```

Requires Python 3.10+ and SymPy 1.12+. No AWS credentials needed for local use.

## Run tests

```bash
python3 -m pytest tests/ -v
```

31 tests, ~0.4s. No network, no AWS.

## Invoke directly

The handler is a plain Python function — pass a dict, get a dict back:

```bash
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

The `context` argument is always `None` locally — the handler ignores it.

### Numeric

```bash
python3 - <<'EOF'
import json, sys
sys.path.insert(0, '.')
from handler import handler

event = {
    "submissionId": "local_02",
    "schemaVersion": "1.0",
    "problem": {
        "id": "prob_numeric_pi_01",
        "answer": {
            "type": "numeric",
            "expected": 3.14159,
            "tolerance": {"kind": "absolute", "value": 0.001},
        },
    },
    "submission": {"type": "numeric", "value": 3.14},
    "options": {},
}
print(json.dumps(handler(event, None), indent=2))
EOF
```

### Multiple choice

```bash
python3 - <<'EOF'
import json, sys
sys.path.insert(0, '.')
from handler import handler

event = {
    "submissionId": "local_03",
    "schemaVersion": "1.0",
    "problem": {
        "id": "prob_mc_single_01",
        "answer": {
            "type": "multipleChoice",
            "correctIds": ["choice_power_rule"],
        },
    },
    "submission": {"type": "multipleChoice", "selectedIds": ["choice_power_rule"]},
    "options": {},
}
print(json.dumps(handler(event, None), indent=2))
EOF
```

## Wiring to the Go API

### Local dev (stub grader)

```bash
cd gmath.api
USE_INMEM=true go run ./cmd/api/
```

`USE_INMEM=true` uses a stub that always returns `verdict: "correct"`. The Lambda is not invoked. This is the default local dev mode.

### Against a deployed Lambda

Set `GRADER_LAMBDA_NAME` to the deployed function name and provide AWS credentials:

```bash
GRADER_LAMBDA_NAME=grader-fast go run ./cmd/api/
```

The Go client in `internal/lambda/grader.go` invokes the Lambda synchronously via `RequestResponse`. Sub-200ms warm target.

### Smoke test a deployed Lambda directly

```bash
aws lambda invoke \
  --function-name grader-fast \
  --payload '{"submissionId":"smoke_01","schemaVersion":"1.0","problem":{"id":"p","answer":{"type":"multipleChoice","correctIds":["a"]}},"submission":{"type":"multipleChoice","selectedIds":["a"]},"options":{}}' \
  --cli-binary-format raw-in-base64-out \
  /tmp/grader_out.json && cat /tmp/grader_out.json
```

Expected: `verdict: "correct"`, `score: 1.0`, `error: null`.

## Deployment notes

- SymPy adds ~50MB unzipped — use a Lambda layer or include it in the zip.
- Handler entry point for AWS: `handler.handler`
- Cold start is acceptable; provisioned concurrency = 1 in production for the sub-200ms target.
- The Lambda has no network calls, no DB access, and no environment variables — it is purely stateless.
