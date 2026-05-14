package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/grontis/gmath-api/internal/handler"
	"github.com/grontis/gmath-api/internal/middleware"
	"github.com/grontis/gmath-api/internal/repo/inmem"
	"github.com/grontis/gmath-api/internal/service"
)

// newTestRouter builds a fully wired router (same middleware stack as main.go)
// using the in-memory repo. Used for Auth and CORS tests.
func newTestRouter() http.Handler {
	contentRepo := inmem.NewMemContentRepo()
	contentSvc := service.NewContentService(contentRepo)
	contentHandler := handler.NewContentHandler(contentSvc)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.CORS("http://localhost:4200"))
	r.Use(middleware.Auth)

	r.Get("/lessons", contentHandler.ListLessons)
	r.Head("/lessons", contentHandler.ListLessons)
	r.Get("/lessons/{id}", contentHandler.GetLesson)
	r.Head("/lessons/{id}", contentHandler.GetLesson)
	r.Get("/problems/{id}", contentHandler.GetProblem)
	r.Head("/problems/{id}", contentHandler.GetProblem)
	return r
}

// newTestHandler builds a ContentHandler wired to the in-memory repo directly,
// without the full middleware stack. Used for handler-level unit tests.
func newTestHandler() *handler.ContentHandler {
	contentRepo := inmem.NewMemContentRepo()
	contentSvc := service.NewContentService(contentRepo)
	return handler.NewContentHandler(contentSvc)
}

// injectChiParam injects a chi URL param into r's context (no real router needed).
func injectChiParam(r *http.Request, key, value string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, value)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

// --- ListLessons ---

func TestListLessons_returns200(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/lessons", nil)
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()

	h.ListLessons(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var body struct {
		Lessons []json.RawMessage `json:"lessons"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(body.Lessons) < 1 {
		t.Errorf("expected at least 1 lesson, got %d", len(body.Lessons))
	}
}

func TestListLessons_returnsArrayNotNull(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/lessons", nil)
	w := httptest.NewRecorder()

	h.ListLessons(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// lessons field must be a JSON array ([), not null.
	var body map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	lessonsRaw, ok := body["lessons"]
	if !ok {
		t.Fatal("response missing 'lessons' key")
	}
	if string(lessonsRaw) == "null" {
		t.Error("lessons must be a JSON array, not null")
	}
	if len(lessonsRaw) == 0 || lessonsRaw[0] != '[' {
		t.Errorf("lessons must be a JSON array, got: %s", lessonsRaw)
	}
}

// --- GetLesson ---

func TestGetLesson_found(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/lessons/lesson_derivatives_intro", nil)
	req = injectChiParam(req, "id", "lesson_derivatives_intro")
	w := httptest.NewRecorder()

	h.GetLesson(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var body struct {
		ID   string `json:"id"`
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.ID != "lesson_derivatives_intro" {
		t.Errorf("expected id='lesson_derivatives_intro', got %q", body.ID)
	}
	if body.Kind != "lesson" {
		t.Errorf("expected kind='lesson', got %q", body.Kind)
	}
}

func TestGetLesson_notFound(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/lessons/does_not_exist", nil)
	req = injectChiParam(req, "id", "does_not_exist")
	w := httptest.NewRecorder()

	h.GetLesson(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}

	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}
	if body.Error.Code != "NOT_FOUND" {
		t.Errorf("expected error.code='NOT_FOUND', got %q", body.Error.Code)
	}
}

// --- GetProblem ---

func TestGetProblem_found(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/problems/prob_power_rule_01", nil)
	req = injectChiParam(req, "id", "prob_power_rule_01")
	w := httptest.NewRecorder()

	h.GetProblem(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var body struct {
		ID       string          `json:"id"`
		Kind     string          `json:"kind"`
		Answer   json.RawMessage `json:"answer"`
		Hints    json.RawMessage `json:"hints"`
		Solution json.RawMessage `json:"solution"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.ID != "prob_power_rule_01" {
		t.Errorf("expected id='prob_power_rule_01', got %q", body.ID)
	}
	if body.Kind != "problem" {
		t.Errorf("expected kind='problem', got %q", body.Kind)
	}
	if len(body.Answer) == 0 || string(body.Answer) == "null" {
		t.Error("answer field must be present and non-null")
	}
	if len(body.Hints) == 0 || string(body.Hints) == "null" {
		t.Error("hints field must be present and non-null")
	}
	if len(body.Solution) == 0 || string(body.Solution) == "null" {
		t.Error("solution field must be present and non-null")
	}
}

func TestGetProblem_notFound(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/problems/does_not_exist", nil)
	req = injectChiParam(req, "id", "does_not_exist")
	w := httptest.NewRecorder()

	h.GetProblem(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}

	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}
	if body.Error.Code != "NOT_FOUND" {
		t.Errorf("expected error.code='NOT_FOUND', got %q", body.Error.Code)
	}
}

// --- Auth middleware ---

func TestAuth_missingHeader_returns401(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/lessons", nil)
	// Intentionally omitting X-User-Id header.
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}

	// 401 must use the JSON error envelope, not plain text.
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("401 body must be JSON, got: %s", w.Body.String())
	}
	if body.Error.Code != "UNAUTHORIZED" {
		t.Errorf("expected error.code='UNAUTHORIZED', got %q", body.Error.Code)
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected Content-Type application/json on 401, got %q", w.Header().Get("Content-Type"))
	}
}

// --- CORS middleware ---

func TestCORS_optionsPreflight_returns204(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodOptions, "/lessons", nil)
	// No X-User-Id — CORS must handle OPTIONS before Auth.
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204 for OPTIONS preflight, got %d", w.Code)
	}
	if origin := w.Header().Get("Access-Control-Allow-Origin"); origin != "http://localhost:4200" {
		t.Errorf("expected CORS origin header 'http://localhost:4200', got %q", origin)
	}
}

func TestCORS_headersPresent_onNormalRequest(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/lessons", nil)
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if origin := w.Header().Get("Access-Control-Allow-Origin"); origin != "http://localhost:4200" {
		t.Errorf("expected CORS origin header 'http://localhost:4200', got %q", origin)
	}
}

// --- Content-Type header ---

func TestContentType_isApplicationJSON(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/lessons", nil)
	w := httptest.NewRecorder()

	h.ListLessons(w, req)

	ct := w.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type 'application/json', got %q", ct)
	}
}

// --- HEAD requests ---

func TestHEAD_lessons_returns200(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodHead, "/lessons", nil)
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for HEAD /lessons, got %d", w.Code)
	}
}

func TestHEAD_lesson_returns200(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodHead, "/lessons/lesson_derivatives_intro", nil)
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for HEAD /lessons/{id}, got %d", w.Code)
	}
}

func TestHEAD_problem_returns200(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodHead, "/problems/prob_power_rule_01", nil)
	req.Header.Set("X-User-Id", "user_test")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for HEAD /problems/{id}, got %d", w.Code)
	}
}

// --- Second seeded problem ---

func TestGetProblem_numericExample_found(t *testing.T) {
	h := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/problems/prob_numeric_example_01", nil)
	req = injectChiParam(req, "id", "prob_numeric_example_01")
	w := httptest.NewRecorder()

	h.GetProblem(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var body struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.ID != "prob_numeric_example_01" {
		t.Errorf("expected id='prob_numeric_example_01', got %q", body.ID)
	}
}
