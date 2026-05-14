package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/repo"
)

// ProgressService wraps repo.ProgressRepo and translates repo errors to service errors.
type ProgressService struct {
	repo repo.ProgressRepo
}

// NewProgressService creates a new ProgressService backed by the given repo.
func NewProgressService(r repo.ProgressRepo) *ProgressService {
	return &ProgressService{repo: r}
}

// GetProgress returns a user's progress for a lesson.
// Returns ErrNotFound if no progress record exists (first visit).
func (s *ProgressService) GetProgress(ctx context.Context, userID, lessonID string) (*domain.Progress, error) {
	p, err := s.repo.GetProgress(ctx, userID, lessonID)
	if errors.Is(err, repo.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("progress: get: %w", err)
	}
	return p, nil
}

// UpsertProgress writes or overwrites a progress record.
func (s *ProgressService) UpsertProgress(ctx context.Context, p domain.Progress) error {
	if err := s.repo.UpsertProgress(ctx, p); err != nil {
		return fmt.Errorf("progress: upsert: %w", err)
	}
	return nil
}
