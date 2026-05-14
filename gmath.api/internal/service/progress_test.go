package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/service"
	"github.com/grontis/gmath-api/internal/testutil"
)

func TestGetProgress_found_returnsProgress(t *testing.T) {
	progressRepo := testutil.NewStubProgressRepo()
	progressRepo.Seed(domain.Progress{
		UserID:    "user1",
		LessonID:  "lesson_derivatives_intro",
		Status:    "in_progress",
		LastScore: 0.5,
	})

	svc := service.NewProgressService(progressRepo)
	p, err := svc.GetProgress(context.Background(), "user1", "lesson_derivatives_intro")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if p.Status != "in_progress" {
		t.Errorf("expected status 'in_progress', got %q", p.Status)
	}
	if p.LessonID != "lesson_derivatives_intro" {
		t.Errorf("expected lessonId 'lesson_derivatives_intro', got %q", p.LessonID)
	}
}

func TestGetProgress_notFound_returnsErrNotFound(t *testing.T) {
	progressRepo := testutil.NewStubProgressRepo()
	svc := service.NewProgressService(progressRepo)

	_, err := svc.GetProgress(context.Background(), "user1", "lesson_does_not_exist")
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("expected service.ErrNotFound, got %v", err)
	}
}

func TestUpsertProgress_writesAndReadsBack(t *testing.T) {
	progressRepo := testutil.NewStubProgressRepo()
	svc := service.NewProgressService(progressRepo)

	p := domain.Progress{
		UserID:    "user1",
		LessonID:  "lesson_derivatives_intro",
		Status:    "completed",
		LastScore: 1.0,
	}
	if err := svc.UpsertProgress(context.Background(), p); err != nil {
		t.Fatalf("expected no error on upsert, got %v", err)
	}

	got, err := svc.GetProgress(context.Background(), "user1", "lesson_derivatives_intro")
	if err != nil {
		t.Fatalf("expected no error on get after upsert, got %v", err)
	}
	if got.Status != "completed" {
		t.Errorf("expected status 'completed', got %q", got.Status)
	}
	if got.LastScore != 1.0 {
		t.Errorf("expected lastScore 1.0, got %f", got.LastScore)
	}
}
