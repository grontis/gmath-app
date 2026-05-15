package jsonfile

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/repo"
)

// ContentRepo is a file-backed implementation of repo.ContentRepo.
// It loads all lesson and problem JSON files from a directory tree at startup
// and serves them from in-memory maps. No file I/O occurs after New() returns.
type ContentRepo struct {
	lessons  map[string]domain.Lesson
	problems map[string]domain.Problem
}

// kindProbe is used to peek at the "kind" field of a JSON file before full unmarshal.
type kindProbe struct {
	Kind string `json:"kind"`
}

// New walks contentDir recursively, reads every .json file, and loads it into
// the appropriate map based on the "kind" field. Returns an error immediately
// if any file cannot be read or parsed, or if an unknown kind is encountered.
func New(contentDir string) (*ContentRepo, error) {
	r := &ContentRepo{
		lessons:  make(map[string]domain.Lesson),
		problems: make(map[string]domain.Problem),
	}

	err := filepath.WalkDir(contentDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(path) != ".json" {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading file %s: %w", path, err)
		}

		var probe kindProbe
		if err := json.Unmarshal(data, &probe); err != nil {
			return fmt.Errorf("parsing kind from %s: %w", path, err)
		}

		switch probe.Kind {
		case "lesson":
			var lesson domain.Lesson
			if err := json.Unmarshal(data, &lesson); err != nil {
				return fmt.Errorf("parsing lesson from %s: %w", path, err)
			}
			r.lessons[lesson.ID] = lesson

		case "problem":
			var problem domain.Problem
			if err := json.Unmarshal(data, &problem); err != nil {
				return fmt.Errorf("parsing problem from %s: %w", path, err)
			}
			r.problems[problem.ID] = problem

		default:
			return fmt.Errorf("unsupported kind %q in file %s", probe.Kind, path)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("loading content from %s: %w", contentDir, err)
	}

	slog.Info("loaded content", "lessons", len(r.lessons), "problems", len(r.problems))
	return r, nil
}

// GetLesson returns the lesson with the given ID, or a wrapped repo.ErrNotFound if absent.
func (r *ContentRepo) GetLesson(ctx context.Context, id string) (*domain.Lesson, error) {
	l, ok := r.lessons[id]
	if !ok {
		return nil, fmt.Errorf("lesson %q: %w", id, repo.ErrNotFound)
	}
	return &l, nil
}

// ListLessons returns all loaded lessons as a slice.
func (r *ContentRepo) ListLessons(ctx context.Context) ([]domain.Lesson, error) {
	out := make([]domain.Lesson, 0, len(r.lessons))
	for _, l := range r.lessons {
		out = append(out, l)
	}
	return out, nil
}

// GetProblem returns the problem with the given ID, or a wrapped repo.ErrNotFound if absent.
func (r *ContentRepo) GetProblem(ctx context.Context, id string) (*domain.Problem, error) {
	p, ok := r.problems[id]
	if !ok {
		return nil, fmt.Errorf("problem %q: %w", id, repo.ErrNotFound)
	}
	return &p, nil
}
