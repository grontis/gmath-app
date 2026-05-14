package repo

import (
	"context"
	"errors"

	"github.com/grontis/gmath-api/internal/domain"
)

// ErrNotFound is returned by any repo implementation when a requested item does not exist.
// All repo implementations must return (or wrap) this sentinel so callers can use errors.Is.
var ErrNotFound = errors.New("repo: not found")

type ContentRepo interface {
	GetLesson(ctx context.Context, id string) (*domain.Lesson, error)
	ListLessons(ctx context.Context) ([]domain.Lesson, error)
	GetProblem(ctx context.Context, id string) (*domain.Problem, error)
}

type SubmissionsRepo interface {
	CreateSubmission(ctx context.Context, sub domain.Submission) error
	GetSubmission(ctx context.Context, userID, submissionID string) (*domain.Submission, error)
	// UpdateSubmission fetches the current submission row, applies fn to mutate it,
	// and writes it back. Returns ErrNotFound if the submission does not exist.
	UpdateSubmission(ctx context.Context, userID, submissionID string, fn func(*domain.Submission)) error
}

type ProgressRepo interface {
	GetProgress(ctx context.Context, userID, lessonID string) (*domain.Progress, error)
	UpsertProgress(ctx context.Context, p domain.Progress) error
}
