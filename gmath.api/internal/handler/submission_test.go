package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/handler"
	"github.com/grontis/gmath-api/internal/middleware"
	"github.com/grontis/gmath-api/internal/repo/inmem"
	"github.com/grontis/gmath-api/internal/service"
	"github.com/grontis/gmath-api/internal/testutil"
)

// newSubmissionHandler builds a SubmissionHandler with stub deps (Option B: real service + stub repos).
func newSubmissionHandler(grader *testutil.StubGraderClient, subsRepo *testutil.StubSubmissionsRepo) *handler.SubmissionHandler {
	contentRepo := inmem.NewMemContentRepo()
	gradeCache := testutil.NewStubGradeCache()
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}
	reg := testutil.NewStubRegistry()
	svc := service.NewSubmissionService(contentRepo, subsRepo, grader, enqueuer, presigner, reg, gradeCache, "test-bucket")
	return handler.NewSubmissionHandler(svc)
}

// newSubmissionRouter builds a chi router with Auth middleware and the submission route wired.
// Using a real router ensures middleware.Auth injects the user ID into context.
func newSubmissionRouter(h *handler.SubmissionHandler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Auth)
	r.Post("/problems/{id}/submissions", h.CreateSubmission)
	return r
}

// makeSubmissionBody marshals a body value to JSON bytes for requests.
func makeSubmissionBody(t *testing.T, body any) *bytes.Reader {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to marshal body: %v", err)
	}
	return bytes.NewReader(b)
}

// --- CreateSubmission tests ---

func TestCreateSubmission_symbolic_returns200(t *testing.T) {
	grader := &testutil.StubGraderClient{
		Result: &domain.GradeResult{Verdict: "correct", Score: 1.0},
	}
	subs := &testutil.StubSubmissionsRepo{}
	router := newSubmissionRouter(newSubmissionHandler(grader, subs))

	req := httptest.NewRequest(http.MethodPost, "/problems/prob_power_rule_01/submissions",
		makeSubmissionBody(t, map[string]any{"type": "symbolic", "value": "3*x**2+2"}))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}
	var body struct {
		Verdict string  `json:"verdict"`
		Score   float64 `json:"score"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.Verdict != "correct" {
		t.Errorf("expected verdict 'correct', got %q", body.Verdict)
	}
}

func TestCreateSubmission_badBody_returns400(t *testing.T) {
	grader := &testutil.StubGraderClient{}
	subs := &testutil.StubSubmissionsRepo{}
	router := newSubmissionRouter(newSubmissionHandler(grader, subs))

	req := httptest.NewRequest(http.MethodPost, "/problems/prob_power_rule_01/submissions",
		bytes.NewBufferString("not valid json{{{"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	var body struct {
		Error struct{ Code string } `json:"error"`
	}
	json.Unmarshal(w.Body.Bytes(), &body)
	if body.Error.Code != "BAD_REQUEST" {
		t.Errorf("expected error.code 'BAD_REQUEST', got %q", body.Error.Code)
	}
}

func TestCreateSubmission_imageType_returns202(t *testing.T) {
	grader := &testutil.StubGraderClient{}
	subs := &testutil.StubSubmissionsRepo{}
	router := newSubmissionRouter(newSubmissionHandler(grader, subs))

	req := httptest.NewRequest(http.MethodPost, "/problems/prob_power_rule_01/submissions",
		makeSubmissionBody(t, map[string]any{"type": "image", "objectKey": "uploads/test.jpg"}))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusAccepted {
		t.Fatalf("expected 202 for image type, got %d; body: %s", w.Code, w.Body.String())
	}
	var body struct {
		SubmissionID    string `json:"submissionId"`
		TranscriptionID string `json:"transcriptionId"`
		Status          string `json:"status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.Status != "awaiting_transcription" {
		t.Errorf("expected status 'awaiting_transcription', got %q", body.Status)
	}
}

func TestCreateSubmission_imageMissingObjectKey_returns400(t *testing.T) {
	grader := &testutil.StubGraderClient{}
	subs := &testutil.StubSubmissionsRepo{}
	router := newSubmissionRouter(newSubmissionHandler(grader, subs))

	req := httptest.NewRequest(http.MethodPost, "/problems/prob_power_rule_01/submissions",
		makeSubmissionBody(t, map[string]any{"type": "image"}))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for image without objectKey, got %d", w.Code)
	}
	var body struct {
		Error struct{ Code string } `json:"error"`
	}
	json.Unmarshal(w.Body.Bytes(), &body)
	if body.Error.Code != "BAD_REQUEST" {
		t.Errorf("expected error.code 'BAD_REQUEST', got %q", body.Error.Code)
	}
}

func TestCreateSubmission_problemNotFound_returns404(t *testing.T) {
	grader := &testutil.StubGraderClient{}
	subs := &testutil.StubSubmissionsRepo{}
	router := newSubmissionRouter(newSubmissionHandler(grader, subs))

	req := httptest.NewRequest(http.MethodPost, "/problems/problem_that_does_not_exist/submissions",
		makeSubmissionBody(t, map[string]any{"type": "symbolic"}))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
	var body struct {
		Error struct{ Code string } `json:"error"`
	}
	json.Unmarshal(w.Body.Bytes(), &body)
	if body.Error.Code != "NOT_FOUND" {
		t.Errorf("expected error.code 'NOT_FOUND', got %q", body.Error.Code)
	}
}

func TestCreateSubmission_graderError_returns502(t *testing.T) {
	grader := &testutil.StubGraderClient{Err: errors.New("lambda timeout")}
	subs := &testutil.StubSubmissionsRepo{}
	router := newSubmissionRouter(newSubmissionHandler(grader, subs))

	req := httptest.NewRequest(http.MethodPost, "/problems/prob_power_rule_01/submissions",
		makeSubmissionBody(t, map[string]any{"type": "numeric"}))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", w.Code)
	}
	var body struct {
		Error struct{ Code string } `json:"error"`
	}
	json.Unmarshal(w.Body.Bytes(), &body)
	if body.Error.Code != "GRADER_ERROR" {
		t.Errorf("expected error.code 'GRADER_ERROR', got %q", body.Error.Code)
	}
}

func TestCreateSubmission_incorrectVerdict_returns200(t *testing.T) {
	grader := &testutil.StubGraderClient{
		Result: &domain.GradeResult{Verdict: "incorrect", Score: 0.0},
	}
	subs := &testutil.StubSubmissionsRepo{}
	router := newSubmissionRouter(newSubmissionHandler(grader, subs))

	req := httptest.NewRequest(http.MethodPost, "/problems/prob_power_rule_01/submissions",
		makeSubmissionBody(t, map[string]any{"type": "numeric"}))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for incorrect verdict, got %d", w.Code)
	}
	var body struct {
		Verdict string `json:"verdict"`
	}
	json.Unmarshal(w.Body.Bytes(), &body)
	if body.Verdict != "incorrect" {
		t.Errorf("expected verdict 'incorrect', got %q", body.Verdict)
	}
}

func TestCreateSubmission_multipleChoiceType_returns200(t *testing.T) {
	grader := &testutil.StubGraderClient{
		Result: &domain.GradeResult{Verdict: "correct", Score: 1.0},
	}
	subs := &testutil.StubSubmissionsRepo{}
	router := newSubmissionRouter(newSubmissionHandler(grader, subs))

	req := httptest.NewRequest(http.MethodPost, "/problems/prob_power_rule_01/submissions",
		makeSubmissionBody(t, map[string]any{"type": "multipleChoice", "selectedIds": []string{"a", "b"}}))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for multipleChoice, got %d", w.Code)
	}
}

func TestCreateSubmission_freeformType_returns200(t *testing.T) {
	grader := &testutil.StubGraderClient{
		Result: &domain.GradeResult{Verdict: "correct", Score: 1.0},
	}
	subs := &testutil.StubSubmissionsRepo{}
	router := newSubmissionRouter(newSubmissionHandler(grader, subs))

	req := httptest.NewRequest(http.MethodPost, "/problems/prob_power_rule_01/submissions",
		makeSubmissionBody(t, map[string]any{"type": "freeform", "text": "The answer is 3x^2 + 2"}))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for freeform, got %d", w.Code)
	}
}
