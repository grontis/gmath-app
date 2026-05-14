package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/handler"
	"github.com/grontis/gmath-api/internal/middleware"
	"github.com/grontis/gmath-api/internal/service"
	"github.com/grontis/gmath-api/internal/testutil"
)

// newProgressHandler builds a ProgressHandler with a stub ProgressRepo.
func newProgressHandler(progressRepo *testutil.StubProgressRepo) *handler.ProgressHandler {
	svc := service.NewProgressService(progressRepo)
	return handler.NewProgressHandler(svc)
}

// newProgressRouter builds a chi router with Auth middleware and progress routes wired.
// Using a real router ensures middleware.Auth injects the user ID into context.
func newProgressRouter(h *handler.ProgressHandler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Auth)
	r.Get("/progress/{lessonId}", h.GetProgress)
	r.Put("/progress/{lessonId}", h.UpdateProgress)
	return r
}

// --- GetProgress tests ---

func TestGetProgress_found_returns200(t *testing.T) {
	repo := testutil.NewStubProgressRepo()
	repo.Seed(domain.Progress{
		UserID:    "user1",
		LessonID:  "lesson_derivatives_intro",
		Status:    "in_progress",
		LastScore: 0.7,
	})
	h := newProgressHandler(repo)
	router := newProgressRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/progress/lesson_derivatives_intro", nil)
	req.Header.Set("X-User-Id", "user1")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}
	var body domain.Progress
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.Status != "in_progress" {
		t.Errorf("expected status 'in_progress', got %q", body.Status)
	}
	if body.LessonID != "lesson_derivatives_intro" {
		t.Errorf("expected lessonId 'lesson_derivatives_intro', got %q", body.LessonID)
	}
	if body.UserID != "user1" {
		t.Errorf("expected userId 'user1', got %q", body.UserID)
	}
}

func TestGetProgress_notFound_returns404(t *testing.T) {
	repo := testutil.NewStubProgressRepo() // empty — no progress seeded
	h := newProgressHandler(repo)
	router := newProgressRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/progress/lesson_derivatives_intro", nil)
	req.Header.Set("X-User-Id", "user1")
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

// --- UpdateProgress tests ---

func TestUpdateProgress_valid_returns200(t *testing.T) {
	repo := testutil.NewStubProgressRepo()
	h := newProgressHandler(repo)
	router := newProgressRouter(h)

	body, _ := json.Marshal(map[string]any{
		"status":    "in_progress",
		"lastScore": 0.9,
	})
	req := httptest.NewRequest(http.MethodPut, "/progress/lesson_derivatives_intro",
		bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user1")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body: %s", w.Code, w.Body.String())
	}
	var resp domain.Progress
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Status != "in_progress" {
		t.Errorf("expected status 'in_progress', got %q", resp.Status)
	}
	if resp.LastScore != 0.9 {
		t.Errorf("expected lastScore 0.9, got %f", resp.LastScore)
	}
}

func TestUpdateProgress_completed_autoSetsCompletedAt(t *testing.T) {
	repo := testutil.NewStubProgressRepo()
	h := newProgressHandler(repo)
	router := newProgressRouter(h)

	body, _ := json.Marshal(map[string]any{
		"status":    "completed",
		"lastScore": 1.0,
	})
	req := httptest.NewRequest(http.MethodPut, "/progress/lesson_derivatives_intro",
		bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user1")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp domain.Progress
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.CompletedAt == "" {
		t.Error("expected CompletedAt to be auto-set when status is 'completed', got empty string")
	}
}

func TestUpdateProgress_completedWithProvidedAt_usesProvided(t *testing.T) {
	repo := testutil.NewStubProgressRepo()
	h := newProgressHandler(repo)
	router := newProgressRouter(h)

	providedAt := "2026-01-01T00:00:00Z"
	body, _ := json.Marshal(map[string]any{
		"status":      "completed",
		"lastScore":   1.0,
		"completedAt": providedAt,
	})
	req := httptest.NewRequest(http.MethodPut, "/progress/lesson_derivatives_intro",
		bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user1")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp domain.Progress
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.CompletedAt != providedAt {
		t.Errorf("expected CompletedAt %q (caller-provided), got %q", providedAt, resp.CompletedAt)
	}
}

func TestUpdateProgress_badBody_returns400(t *testing.T) {
	repo := testutil.NewStubProgressRepo()
	h := newProgressHandler(repo)
	router := newProgressRouter(h)

	req := httptest.NewRequest(http.MethodPut, "/progress/lesson_derivatives_intro",
		strings.NewReader("not json{{"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user1")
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

func TestUpdateProgress_notCompletedStatus_noCompletedAt(t *testing.T) {
	repo := testutil.NewStubProgressRepo()
	h := newProgressHandler(repo)
	router := newProgressRouter(h)

	body, _ := json.Marshal(map[string]any{
		"status":    "in_progress",
		"lastScore": 0.5,
	})
	req := httptest.NewRequest(http.MethodPut, "/progress/lesson_derivatives_intro",
		bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "user1")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp domain.Progress
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.CompletedAt != "" {
		t.Errorf("expected CompletedAt to be empty for non-completed status, got %q", resp.CompletedAt)
	}
}
