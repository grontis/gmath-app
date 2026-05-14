package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/middleware"
	"github.com/grontis/gmath-api/internal/service"
)

// ProgressHandler handles GET and PUT /progress/{lessonId}.
type ProgressHandler struct {
	svc *service.ProgressService
}

// NewProgressHandler creates a new ProgressHandler backed by the given service.
func NewProgressHandler(svc *service.ProgressService) *ProgressHandler {
	return &ProgressHandler{svc: svc}
}

// GetProgress handles GET /progress/{lessonId}.
// Returns 404 if no progress record exists for the user/lesson pair (first visit).
func (h *ProgressHandler) GetProgress(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	lessonID := chi.URLParam(r, "lessonId")

	p, err := h.svc.GetProgress(r.Context(), userID, lessonID)
	if errors.Is(err, service.ErrNotFound) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "progress not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to get progress")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// updateProgressRequest is the JSON body accepted by PUT /progress/{lessonId}.
type updateProgressRequest struct {
	Status      string  `json:"status"`
	LastScore   float64 `json:"lastScore"`
	CompletedAt string  `json:"completedAt,omitempty"` // caller may override; auto-set when status == "completed"
}

// UpdateProgress handles PUT /progress/{lessonId}.
// When status == "completed" and completedAt is not provided, sets CompletedAt to now (UTC RFC3339).
// Returns 200 with the upserted progress record.
func (h *ProgressHandler) UpdateProgress(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	lessonID := chi.URLParam(r, "lessonId")

	var req updateProgressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
		return
	}

	// Decision 2: auto-set CompletedAt when status is "completed" and not provided by caller.
	completedAt := req.CompletedAt
	if req.Status == "completed" && completedAt == "" {
		completedAt = time.Now().UTC().Format(time.RFC3339)
	}

	p := domain.Progress{
		UserID:      userID,
		LessonID:    lessonID,
		Status:      req.Status,
		LastScore:   req.LastScore,
		CompletedAt: completedAt,
	}
	if err := h.svc.UpsertProgress(r.Context(), p); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update progress")
		return
	}
	writeJSON(w, http.StatusOK, p)
}
