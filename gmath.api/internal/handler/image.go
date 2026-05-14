package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/middleware"
	"github.com/grontis/gmath-api/internal/registry"
	"github.com/grontis/gmath-api/internal/service"
)

// ImageHandler handles image submission routes:
//   - POST /problems/{id}/upload-url
//   - GET  /problems/{id}/submissions/{sid}/events  (SSE)
//   - POST /internal/transcriptions/{id}/result     (internal callback)
//
// The registry is held here for SSE registration/unregistration (channel lifecycle
// is tied to the HTTP response writer). The service also holds the same registry
// pointer for notification in HandleTranscriptionResult.
type ImageHandler struct {
	svc      *service.SubmissionService
	registry registry.ConnectionRegistry
}

// NewImageHandler creates a new ImageHandler.
func NewImageHandler(svc *service.SubmissionService, reg registry.ConnectionRegistry) *ImageHandler {
	return &ImageHandler{svc: svc, registry: reg}
}

// GetUploadURL handles POST /problems/{id}/upload-url.
// Returns a pre-signed S3 PUT URL and the object key the client must use
// in the subsequent image submission request.
//
// HTTP status mapping:
//   - 200: success
//   - 401: missing X-User-Id (handled by Auth middleware upstream)
//   - 404: problem not found
//   - 500: presigner error
func (h *ImageHandler) GetUploadURL(w http.ResponseWriter, r *http.Request) {
	problemID := chi.URLParam(r, "id")
	_ = middleware.UserIDFromContext(r.Context()) // present on auth-gated routes

	resp, err := h.svc.GenerateUploadURL(r.Context(), problemID)
	if errors.Is(err, service.ErrNotFound) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "problem not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to generate upload URL")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// SubmissionEvents handles GET /problems/{id}/submissions/{sid}/events.
// This is a Server-Sent Events (SSE) endpoint that blocks until the transcription
// Lambda fires its callback, then emits one event and closes the connection.
//
// User ID resolution order:
//  1. X-User-Id header (Auth middleware sets this for authenticated requests).
//  2. ?userId= query parameter (for native browser EventSource which cannot set headers).
//
// The SSE route is registered WITHOUT the global Auth middleware so query-param users
// can reach the handler. The handler performs its own userId resolution and returns 401
// if neither source is present.
//
// HTTP status mapping:
//   - 401: userId not present
//   - 404: submission not found
//   - 409: submission not awaiting transcription
//   - 500: Flusher not supported
//   - 200: SSE stream opened (response body contains SSE events)
func (h *ImageHandler) SubmissionEvents(w http.ResponseWriter, r *http.Request) {
	// Resolve userID: context (set by Auth middleware) → X-User-Id header → ?userId= query param.
	// The SSE route is registered without the global Auth middleware so native browser
	// EventSource connections (which cannot set custom headers) can pass userId as a
	// query parameter. This is a Phase C placeholder — Phase D replaces this with
	// a signed URL token or session cookie.
	userID := middleware.UserIDFromContext(r.Context())
	if userID == "" {
		userID = r.Header.Get("X-User-Id")
	}
	if userID == "" {
		userID = r.URL.Query().Get("userId")
	}
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing userId")
		return
	}

	submissionID := chi.URLParam(r, "sid")

	// Verify the submission is awaiting transcription and get the transcriptionID.
	transcriptionID, err := h.svc.GetSubmissionTranscriptionID(r.Context(), userID, submissionID)
	if errors.Is(err, service.ErrNotFound) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "submission not found")
		return
	}
	if errors.Is(err, service.ErrTranscriptionNotPending) {
		writeError(w, http.StatusConflict, "CONFLICT", "submission is not awaiting transcription")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to look up submission")
		return
	}

	// SSE requires the underlying connection to support Flush.
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "streaming not supported")
		return
	}

	// Set SSE headers.
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	// Create a buffered channel (cap 1 so the callback never blocks).
	ch := make(chan registry.SSEEvent, 1)
	h.registry.Register(transcriptionID, ch)
	defer h.registry.Unregister(transcriptionID)

	// Send an initial SSE comment to establish the connection.
	fmt.Fprintf(w, ": connected\n\n")
	flusher.Flush()

	// Block until an event arrives or the client disconnects.
	select {
	case ev := <-ch:
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Name, ev.Data)
		flusher.Flush()
	case <-r.Context().Done():
		// Client disconnected. defer Unregister will clean up the registry entry.
	}
}

// TranscriptionCallback handles POST /internal/transcriptions/{id}/result.
// Called by the transcription Lambda after it finishes processing an image.
// Protected by InternalAuth middleware — no user ID in context.
//
// HTTP status mapping:
//   - 200: result accepted (SSE client notified or not connected)
//   - 400: malformed request body
//   - 401: missing or invalid X-Internal-Secret (handled by InternalAuth middleware)
//   - 500: DynamoDB update failed (Lambda should retry)
func (h *ImageHandler) TranscriptionCallback(w http.ResponseWriter, r *http.Request) {
	var result domain.TranscriptionResult
	if err := json.NewDecoder(r.Body).Decode(&result); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
		return
	}

	if err := h.svc.HandleTranscriptionResult(r.Context(), result); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to process transcription result")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{})
}
