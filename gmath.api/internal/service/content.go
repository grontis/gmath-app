package service

import (
	"context"
	"errors"

	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/repo"
)

// ErrNotFound is returned by ContentService when a requested item does not exist.
var ErrNotFound = errors.New("service: not found")

type ContentService struct {
	repo repo.ContentRepo
}

func NewContentService(r repo.ContentRepo) *ContentService {
	return &ContentService{repo: r}
}

func (s *ContentService) ListLessons(ctx context.Context) ([]domain.Lesson, error) {
	return s.repo.ListLessons(ctx)
}

func (s *ContentService) GetLesson(ctx context.Context, id string) (*domain.Lesson, error) {
	l, err := s.repo.GetLesson(ctx, id)
	if errors.Is(err, repo.ErrNotFound) {
		return nil, ErrNotFound
	}
	return l, err
}

func (s *ContentService) GetProblem(ctx context.Context, id string) (*domain.Problem, error) {
	p, err := s.repo.GetProblem(ctx, id)
	if errors.Is(err, repo.ErrNotFound) {
		return nil, ErrNotFound
	}
	return p, err
}
