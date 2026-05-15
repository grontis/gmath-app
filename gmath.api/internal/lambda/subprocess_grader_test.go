package lambda_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/grontis/gmath-api/internal/domain"
	lambdaclient "github.com/grontis/gmath-api/internal/lambda"
)

// writeTempPyScript writes content to a temporary .py file and returns its path.
// The file is removed when the test completes.
func writeTempPyScript(t *testing.T, content []byte) (string, error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test_handler.py")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// TestSubprocessGraderClient_happyPath creates a tiny Python script that reads stdin,
// ignores it, and prints a fixed GradeResult JSON. Verifies Grade() returns the correct verdict.
func TestSubprocessGraderClient_happyPath_returnsCorrectVerdict(t *testing.T) {
	script := []byte(`import sys, json
_ = sys.stdin.read()
print(json.dumps({
    "verdict": "correct",
    "score": 1.0,
    "feedback": None,
    "diagnostics": None,
    "error": None,
    "submissionId": "test-sub"
}))
`)

	tmpFile, err := writeTempPyScript(t, script)
	if err != nil {
		t.Fatalf("failed to write temp script: %v", err)
	}

	client := lambdaclient.NewSubprocessGraderClient("python3", tmpFile)
	req := domain.GradeRequest{
		SubmissionID:  "test-sub",
		SchemaVersion: "1.0",
	}

	got, err := client.Grade(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Verdict != "correct" {
		t.Errorf("expected verdict 'correct', got %q", got.Verdict)
	}
	if got.Score != 1.0 {
		t.Errorf("expected score 1.0, got %f", got.Score)
	}
	if got.SubmissionID != "test-sub" {
		t.Errorf("expected submissionId 'test-sub', got %q", got.SubmissionID)
	}
}

// TestSubprocessGraderClient_incorrectVerdict verifies Grade() correctly returns an
// "incorrect" verdict when the Python script outputs one.
func TestSubprocessGraderClient_incorrectVerdict_returnsResult(t *testing.T) {
	script := []byte(`import sys, json
_ = sys.stdin.read()
print(json.dumps({
    "verdict": "incorrect",
    "score": 0.0,
    "feedback": None,
    "diagnostics": None,
    "error": None,
    "submissionId": "test-sub-2"
}))
`)

	tmpFile, err := writeTempPyScript(t, script)
	if err != nil {
		t.Fatalf("failed to write temp script: %v", err)
	}

	client := lambdaclient.NewSubprocessGraderClient("python3", tmpFile)
	req := domain.GradeRequest{SubmissionID: "test-sub-2", SchemaVersion: "1.0"}

	got, err := client.Grade(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Verdict != "incorrect" {
		t.Errorf("expected verdict 'incorrect', got %q", got.Verdict)
	}
	if got.Score != 0.0 {
		t.Errorf("expected score 0.0, got %f", got.Score)
	}
}

// TestSubprocessGraderClient_nonZeroExit_returnsError verifies that a non-zero Python exit
// causes Grade() to return an error.
func TestSubprocessGraderClient_nonZeroExit_returnsError(t *testing.T) {
	script := []byte(`import sys
sys.exit(1)
`)

	tmpFile, err := writeTempPyScript(t, script)
	if err != nil {
		t.Fatalf("failed to write temp script: %v", err)
	}

	client := lambdaclient.NewSubprocessGraderClient("python3", tmpFile)
	req := domain.GradeRequest{SubmissionID: "test-sub", SchemaVersion: "1.0"}

	_, err = client.Grade(context.Background(), req)
	if err == nil {
		t.Fatal("expected error from non-zero exit, got nil")
	}
}

// TestSubprocessGraderClient_invalidJSON_returnsError verifies that malformed JSON output
// from Python causes Grade() to return a decode error.
func TestSubprocessGraderClient_invalidJSON_returnsError(t *testing.T) {
	script := []byte(`import sys
_ = sys.stdin.read()
print("not valid json{{{")
`)

	tmpFile, err := writeTempPyScript(t, script)
	if err != nil {
		t.Fatalf("failed to write temp script: %v", err)
	}

	client := lambdaclient.NewSubprocessGraderClient("python3", tmpFile)
	req := domain.GradeRequest{SubmissionID: "test-sub", SchemaVersion: "1.0"}

	_, err = client.Grade(context.Background(), req)
	if err == nil {
		t.Fatal("expected decode error for invalid JSON output, got nil")
	}
}

// TestSubprocessGraderClient_graderErrorField_returnsError verifies that a non-nil error
// field in the GradeResult causes Grade() to return an error.
func TestSubprocessGraderClient_graderErrorField_returnsError(t *testing.T) {
	script := []byte(`import sys, json
_ = sys.stdin.read()
print(json.dumps({
    "verdict": None,
    "score": 0.0,
    "feedback": None,
    "diagnostics": None,
    "error": "unsupported answer type",
    "submissionId": "test-sub"
}))
`)

	tmpFile, err := writeTempPyScript(t, script)
	if err != nil {
		t.Fatalf("failed to write temp script: %v", err)
	}

	client := lambdaclient.NewSubprocessGraderClient("python3", tmpFile)
	req := domain.GradeRequest{SubmissionID: "test-sub", SchemaVersion: "1.0"}

	_, err = client.Grade(context.Background(), req)
	if err == nil {
		t.Fatal("expected error when GradeResult.error is non-nil, got nil")
	}
}
