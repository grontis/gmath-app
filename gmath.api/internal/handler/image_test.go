package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/handler"
	"github.com/grontis/gmath-api/internal/middleware"
	"github.com/grontis/gmath-api/internal/registry"
	"github.com/grontis/gmath-api/internal/repo/inmem"
	"github.com/grontis/gmath-api/internal/service"
	"github.com/grontis/gmath-api/internal/testutil"
)

// sseRecorder wraps httptest.ResponseRecorder to implement http.Flusher,
// which is required by the SSE handler. httptest.ResponseRecorder does not
// implement Flush natively.
type sseRecorder struct {
	*httptest.ResponseRecorder
	flushed int
}

func (r *sseRecorder) Flush() { r.flushed++ }

// newImageSubmissionSvc builds a SubmissionService for image handler tests.
func newImageSubmissionSvc(
	enqueuer *testutil.StubTranscriberEnqueuer,
	presigner *testutil.StubS3Presigner,
	subs *testutil.StubSubmissionsRepo,
	reg registry.ConnectionRegistry,
) *service.SubmissionService {
	contentRepo := inmem.NewMemContentRepo()
	grader := &testutil.StubGraderClient{}
	gradeCache := testutil.NewStubGradeCache()
	return service.NewSubmissionService(contentRepo, subs, grader, enqueuer, presigner, reg, gradeCache, "test-bucket")
}

// newImageRouter builds a chi router with Auth middleware for authenticated image routes.
func newImageRouter(h *handler.ImageHandler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Auth)
	r.Post("/problems/{id}/upload-url", h.GetUploadURL)
	return r
}

// newInternalRouter builds a chi router with InternalAuth middleware for callback routes.
func newInternalRouter(h *handler.ImageHandler, secret string) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.InternalAuth(secret))
	r.Post("/internal/transcriptions/{id}/result", h.TranscriptionCallback)
	return r
}

// newSSERouter builds a chi router WITHOUT Auth middleware (SSE uses query param or header).
func newSSERouter(h *handler.ImageHandler) http.Handler {
	r := chi.NewRouter()
	r.Get("/problems/{id}/submissions/{sid}/events", h.SubmissionEvents)
	return r
}

// --- GetUploadURL tests ---

func TestGetUploadURL_returns200(t *testing.T) {
	presigner := &testutil.StubS3Presigner{URL: "https://stub.s3.example.com/uploads/test.jpg?signed=true"}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	subs := &testutil.StubSubmissionsRepo{}
	reg := testutil.NewStubRegistry()

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newImageRouter(h)

	req := httptest.NewRequest(http.MethodPost, "/problems/prob_power_rule_01/upload-url", nil)
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}
	var body domain.UploadURLResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.UploadURL == "" {
		t.Error("expected non-empty uploadUrl")
	}
	if !strings.HasPrefix(body.ObjectKey, "uploads/") {
		t.Errorf("expected objectKey to start with 'uploads/', got %q", body.ObjectKey)
	}
}

func TestGetUploadURL_problemNotFound_returns404(t *testing.T) {
	presigner := &testutil.StubS3Presigner{}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	subs := &testutil.StubSubmissionsRepo{}
	reg := testutil.NewStubRegistry()

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newImageRouter(h)

	req := httptest.NewRequest(http.MethodPost, "/problems/does_not_exist/upload-url", nil)
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestGetUploadURL_presignerError_returns500(t *testing.T) {
	presigner := &testutil.StubS3Presigner{Err: errStub}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	subs := &testutil.StubSubmissionsRepo{}
	reg := testutil.NewStubRegistry()

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newImageRouter(h)

	req := httptest.NewRequest(http.MethodPost, "/problems/prob_power_rule_01/upload-url", nil)
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

// errStub is a reusable stub error value.
var errStub = errorString("stub error")

type errorString string

func (e errorString) Error() string { return string(e) }

// --- SubmissionEvents (SSE) tests ---

// TestSubmissionEvents_receivesTranscriptionReady verifies the SSE handler emits
// "transcription_ready" when the registry channel receives an event.
func TestSubmissionEvents_receivesTranscriptionReady(t *testing.T) {
	reg := testutil.NewStubRegistry()
	subs := &testutil.StubSubmissionsRepo{
		GetResult: &domain.Submission{
			ID:              "sub_test",
			UserID:          "user1",
			TranscriptionID: "txn_test",
			Status:          "awaiting_transcription",
		},
	}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newSSERouter(h)

	rec := &sseRecorder{ResponseRecorder: httptest.NewRecorder()}
	req := httptest.NewRequest(http.MethodGet, "/problems/prob1/submissions/sub_test/events", nil)
	req.Header.Set("X-User-Id", "user1")

	// Send a transcription_ready event into the registry after a brief delay.
	// The SSE handler will have registered "txn_test" by the time we send.
	go func() {
		time.Sleep(20 * time.Millisecond)
		ch, ok := reg.Lookup("txn_test")
		if ok {
			ch <- registry.SSEEvent{
				Name: "transcription_ready",
				Data: `{"finalAnswer":{"latex":"3x^2+2","confidence":0.97}}`,
			}
		}
	}()

	router.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "event: transcription_ready") {
		t.Errorf("expected 'event: transcription_ready' in SSE body, got:\n%s", body)
	}
	if !strings.Contains(body, "data:") {
		t.Errorf("expected 'data:' line in SSE body, got:\n%s", body)
	}
	if !strings.Contains(body, ": connected") {
		t.Errorf("expected initial '': connected' comment in SSE body, got:\n%s", body)
	}
	if rec.flushed < 1 {
		t.Error("expected Flush to be called at least once")
	}
}

// TestSubmissionEvents_queryParamUserId verifies the SSE handler accepts userId
// from the query parameter (for native browser EventSource compatibility).
func TestSubmissionEvents_queryParamUserId(t *testing.T) {
	reg := testutil.NewStubRegistry()
	subs := &testutil.StubSubmissionsRepo{
		GetResult: &domain.Submission{
			ID:              "sub_qp",
			UserID:          "user_qp",
			TranscriptionID: "txn_qp",
			Status:          "awaiting_transcription",
		},
	}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newSSERouter(h)

	rec := &sseRecorder{ResponseRecorder: httptest.NewRecorder()}
	// No X-User-Id header — use ?userId= query param instead.
	req := httptest.NewRequest(http.MethodGet, "/problems/prob1/submissions/sub_qp/events?userId=user_qp", nil)

	go func() {
		time.Sleep(20 * time.Millisecond)
		ch, ok := reg.Lookup("txn_qp")
		if ok {
			ch <- registry.SSEEvent{Name: "transcription_ready", Data: "{}"}
		}
	}()

	router.ServeHTTP(rec, req)

	if !strings.Contains(rec.Body.String(), "event: transcription_ready") {
		t.Errorf("expected transcription_ready via query-param userId, got:\n%s", rec.Body.String())
	}
}

// TestSubmissionEvents_missingUserId_returns401 verifies the SSE handler returns 401
// when neither X-User-Id header nor ?userId= query param is present.
func TestSubmissionEvents_missingUserId_returns401(t *testing.T) {
	reg := testutil.NewStubRegistry()
	subs := &testutil.StubSubmissionsRepo{}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newSSERouter(h)

	rec := &sseRecorder{ResponseRecorder: httptest.NewRecorder()}
	req := httptest.NewRequest(http.MethodGet, "/problems/prob1/submissions/sub_test/events", nil)
	// No userId anywhere.

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

// TestSubmissionEvents_submissionNotFound_returns404 verifies the SSE handler returns
// 404 when the submission does not exist.
func TestSubmissionEvents_submissionNotFound_returns404(t *testing.T) {
	reg := testutil.NewStubRegistry()
	subs := &testutil.StubSubmissionsRepo{} // GetResult is nil → ErrNotFound
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newSSERouter(h)

	rec := &sseRecorder{ResponseRecorder: httptest.NewRecorder()}
	req := httptest.NewRequest(http.MethodGet, "/problems/prob1/submissions/nonexistent/events", nil)
	req.Header.Set("X-User-Id", "user1")

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

// TestSubmissionEvents_notPending_returns409 verifies the SSE handler returns 409
// when the submission is not in the "awaiting_transcription" state.
func TestSubmissionEvents_notPending_returns409(t *testing.T) {
	reg := testutil.NewStubRegistry()
	subs := &testutil.StubSubmissionsRepo{
		GetResult: &domain.Submission{
			ID:              "sub_done",
			UserID:          "user1",
			TranscriptionID: "txn_done",
			Status:          "transcription_complete", // not pending
		},
	}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newSSERouter(h)

	rec := &sseRecorder{ResponseRecorder: httptest.NewRecorder()}
	req := httptest.NewRequest(http.MethodGet, "/problems/prob1/submissions/sub_done/events", nil)
	req.Header.Set("X-User-Id", "user1")

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", rec.Code)
	}
}

// TestSubmissionEvents_clientDisconnect verifies the SSE handler exits cleanly
// when the client disconnects (request context is cancelled).
func TestSubmissionEvents_clientDisconnect(t *testing.T) {
	reg := testutil.NewStubRegistry()
	subs := &testutil.StubSubmissionsRepo{
		GetResult: &domain.Submission{
			ID:              "sub_disc",
			UserID:          "user_disc",
			TranscriptionID: "txn_disc",
			Status:          "awaiting_transcription",
		},
	}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newSSERouter(h)

	rec := &sseRecorder{ResponseRecorder: httptest.NewRecorder()}
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodGet, "/problems/prob1/submissions/sub_disc/events", nil).WithContext(ctx)
	req.Header.Set("X-User-Id", "user_disc")

	// Cancel the context after a short delay to simulate client disconnect.
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()

	router.ServeHTTP(rec, req)

	// After disconnect, the registry should have been cleaned up.
	_, ok := reg.Lookup("txn_disc")
	if ok {
		t.Error("expected registry entry to be removed after client disconnect")
	}
}

// --- TranscriptionCallback tests ---

func TestTranscriptionCallback_validSecret_returns200(t *testing.T) {
	const secret = "test-internal-secret"
	reg := testutil.NewStubRegistry()
	subs := &testutil.StubSubmissionsRepo{
		GetResult: &domain.Submission{
			ID:     "sub_cb",
			UserID: "user_cb",
		},
	}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newInternalRouter(h, secret)

	result := domain.TranscriptionResult{
		TranscriptionID: "txn_cb",
		SubmissionID:    "sub_cb",
		UserID:          "user_cb",
		FinalAnswer:     domain.TranscribedAnswer{Latex: "x^2", Confidence: 0.9},
	}
	body, _ := json.Marshal(result)

	req := httptest.NewRequest(http.MethodPost, "/internal/transcriptions/txn_cb/result", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Secret", secret)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestTranscriptionCallback_invalidSecret_returns401(t *testing.T) {
	const secret = "test-internal-secret"
	reg := testutil.NewStubRegistry()
	subs := &testutil.StubSubmissionsRepo{}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newInternalRouter(h, secret)

	req := httptest.NewRequest(http.MethodPost, "/internal/transcriptions/txn_cb/result", bytes.NewBufferString("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Secret", "wrong-secret")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestTranscriptionCallback_missingSecret_returns401(t *testing.T) {
	const secret = "test-internal-secret"
	reg := testutil.NewStubRegistry()
	subs := &testutil.StubSubmissionsRepo{}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newInternalRouter(h, secret)

	req := httptest.NewRequest(http.MethodPost, "/internal/transcriptions/txn_cb/result", bytes.NewBufferString("{}"))
	req.Header.Set("Content-Type", "application/json")
	// No X-Internal-Secret header.
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestTranscriptionCallback_badBody_returns400(t *testing.T) {
	const secret = "test-internal-secret"
	reg := testutil.NewStubRegistry()
	subs := &testutil.StubSubmissionsRepo{}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newInternalRouter(h, secret)

	req := httptest.NewRequest(http.MethodPost, "/internal/transcriptions/txn_cb/result",
		bytes.NewBufferString("not valid json{{{"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Secret", secret)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// TestTranscriptionCallback_notifiesSSEClient verifies that a valid callback wakes
// up a waiting SSE client via the shared registry.
func TestTranscriptionCallback_notifiesSSEClient(t *testing.T) {
	const secret = "test-internal-secret"

	// Pre-seed the registry with a channel (simulating an open SSE connection).
	ch := make(chan registry.SSEEvent, 1)
	reg := testutil.NewStubRegistry()
	reg.Register("txn_notify", ch)

	subs := &testutil.StubSubmissionsRepo{
		GetResult: &domain.Submission{
			ID:     "sub_notify",
			UserID: "user_notify",
		},
	}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}

	svc := newImageSubmissionSvc(enqueuer, presigner, subs, reg)
	h := handler.NewImageHandler(svc, reg)
	router := newInternalRouter(h, secret)

	result := domain.TranscriptionResult{
		TranscriptionID: "txn_notify",
		SubmissionID:    "sub_notify",
		UserID:          "user_notify",
	}
	body, _ := json.Marshal(result)

	req := httptest.NewRequest(http.MethodPost, "/internal/transcriptions/txn_notify/result", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Secret", secret)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}

	// Registry channel should have received the event.
	select {
	case ev := <-ch:
		if ev.Name != "transcription_ready" {
			t.Errorf("expected 'transcription_ready' event, got %q", ev.Name)
		}
	default:
		t.Fatal("expected SSE event to be sent to registry channel")
	}
}
