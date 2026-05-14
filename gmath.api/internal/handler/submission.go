package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/middleware"
	"github.com/grontis/gmath-api/internal/service"
)

// SubmissionHandler handles POST /problems/{id}/submissions.
type SubmissionHandler struct {
	svc *service.SubmissionService
}

// NewSubmissionHandler creates a new SubmissionHandler backed by the given service.
func NewSubmissionHandler(svc *service.SubmissionService) *SubmissionHandler {
	return &SubmissionHandler{svc: svc}
}

// validSubmissionTypes are all valid submission types for Phase B+C.
// "image" routes to the async transcription path (Phase C); all others go through
// the synchronous grader Lambda (Phase B).
var validSubmissionTypes = map[string]bool{
	"symbolic":       true,
	"numeric":        true,
	"multipleChoice": true,
	"freeform":       true,
	"image":          true,
}

// CreateSubmission handles POST /problems/{id}/submissions.
// It validates the submission type, invokes the grading service, and returns the GradeResult.
//
// HTTP status mapping:
//   - 400: invalid body or unsupported submission type
//   - 404: problem not found
//   - 202: image submission accepted for async transcription
//   - 502: grader Lambda or infrastructure failure
//   - 200: any verdict (correct, incorrect, partiallyCorrect, ungradeable)
func (h *SubmissionHandler) CreateSubmission(w http.ResponseWriter, r *http.Request) {
	problemID := chi.URLParam(r, "id")
	userID := middleware.UserIDFromContext(r.Context())

	var input domain.SubmissionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
		return
	}
	if !validSubmissionTypes[input.Type] {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "unsupported submission type: "+input.Type)
		return
	}

	// Phase C: image type routes to the async transcription path.
	if input.Type == "image" {
		if input.ObjectKey == "" {
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", "image submission requires objectKey")
			return
		}
		resp, err := h.svc.SubmitImage(r.Context(), userID, problemID, domain.ImageSubmissionInput{
			Type:      "image",
			ObjectKey: input.ObjectKey,
		})
		if errors.Is(err, service.ErrNotFound) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "problem not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to submit image")
			return
		}
		writeJSON(w, http.StatusAccepted, resp) // 202 Accepted for async path
		return
	}

	result, err := h.svc.Grade(r.Context(), userID, problemID, input)
	if errors.Is(err, service.ErrNotFound) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "problem not found")
		return
	}
	if err != nil {
		// Grader failure, DynamoDB failure, etc.
		writeError(w, http.StatusBadGateway, "GRADER_ERROR", "grader unavailable")
		return
	}

	writeJSON(w, http.StatusOK, result)
}
