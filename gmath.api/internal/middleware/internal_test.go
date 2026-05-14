package middleware_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/grontis/gmath-api/internal/middleware"
)

func TestInternalAuth_validSecret_callsNext(t *testing.T) {
	const secret = "test-secret-xyz"
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	mw := middleware.InternalAuth(secret)(next)

	req := httptest.NewRequest(http.MethodPost, "/internal/test", nil)
	req.Header.Set("X-Internal-Secret", secret)
	w := httptest.NewRecorder()

	mw.ServeHTTP(w, req)

	if !called {
		t.Error("expected next handler to be called with valid secret")
	}
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestInternalAuth_missingHeader_returns401(t *testing.T) {
	const secret = "test-secret-xyz"
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("next handler should not be called when header is missing")
	})

	mw := middleware.InternalAuth(secret)(next)

	req := httptest.NewRequest(http.MethodPost, "/internal/test", nil)
	// No X-Internal-Secret header.
	w := httptest.NewRecorder()

	mw.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.Error.Code != "UNAUTHORIZED" {
		t.Errorf("expected error code 'UNAUTHORIZED', got %q", body.Error.Code)
	}
}

func TestInternalAuth_wrongSecret_returns401(t *testing.T) {
	const secret = "test-secret-xyz"
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("next handler should not be called with wrong secret")
	})

	mw := middleware.InternalAuth(secret)(next)

	req := httptest.NewRequest(http.MethodPost, "/internal/test", nil)
	req.Header.Set("X-Internal-Secret", "wrong-secret")
	w := httptest.NewRecorder()

	mw.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.Error.Code != "UNAUTHORIZED" {
		t.Errorf("expected error code 'UNAUTHORIZED', got %q", body.Error.Code)
	}
}

func TestInternalAuth_emptySecret_allowsEmptyHeader(t *testing.T) {
	// When InternalSecret is not configured, an empty header passes through.
	// This is a documented security gap — main.go logs a startup warning.
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	mw := middleware.InternalAuth("")(next) // empty secret

	req := httptest.NewRequest(http.MethodPost, "/internal/test", nil)
	// Header absent — value is "" which matches the empty configured secret.
	w := httptest.NewRecorder()

	mw.ServeHTTP(w, req)

	if !called {
		t.Error("expected next to be called when both secret and header are empty")
	}
}
