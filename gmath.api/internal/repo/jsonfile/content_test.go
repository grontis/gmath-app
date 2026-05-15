package jsonfile_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/grontis/gmath-api/internal/repo"
	"github.com/grontis/gmath-api/internal/repo/jsonfile"
)

// writeJSON writes v as a JSON file at dir/filename.
func writeJSON(t *testing.T, dir, filename string, v any) {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal %s: %v", filename, err)
	}
	if err := os.WriteFile(filepath.Join(dir, filename), data, 0o644); err != nil {
		t.Fatalf("write %s: %v", filename, err)
	}
}

func TestNew_LoadsLessonAndProblem(t *testing.T) {
	dir := t.TempDir()

	// Write a minimal valid lesson JSON.
	lessonDoc := map[string]any{
		"id":            "lesson_test_01",
		"schemaVersion": "1.0",
		"kind":          "lesson",
		"metadata": map[string]any{
			"title":            "Test Lesson",
			"topic":            "test.topic",
			"difficulty":       1,
			"prerequisites":    []string{},
			"estimatedMinutes": 10,
			"tags":             []string{"test"},
		},
		"blocks": []map[string]any{
			{"type": "prose", "markdown": "Hello, world."},
		},
	}
	writeJSON(t, dir, "lesson_test_01.json", lessonDoc)

	// Write a minimal valid problem JSON.
	problemDoc := map[string]any{
		"id":            "prob_test_01",
		"schemaVersion": "1.0",
		"kind":          "problem",
		"metadata": map[string]any{
			"topic":      "test.topic",
			"difficulty": 1,
			"tags":       []string{"test"},
		},
		"prompt": []map[string]any{
			{"type": "prose", "markdown": "What is 1+1?"},
		},
		"answer": map[string]any{
			"type":      "numeric",
			"expected":  2.0,
			"tolerance": map[string]any{"kind": "absolute", "value": 0.01},
		},
		"hints": []any{},
		"solution": map[string]any{
			"blocks": []map[string]any{
				{"type": "prose", "markdown": "The answer is 2."},
			},
		},
	}
	writeJSON(t, dir, "prob_test_01.json", problemDoc)

	r, err := jsonfile.New(dir)
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	ctx := context.Background()

	// GetLesson: known ID returns the lesson.
	lesson, err := r.GetLesson(ctx, "lesson_test_01")
	if err != nil {
		t.Fatalf("GetLesson(lesson_test_01) error: %v", err)
	}
	if lesson.ID != "lesson_test_01" {
		t.Errorf("GetLesson ID = %q, want %q", lesson.ID, "lesson_test_01")
	}
	if lesson.Metadata.Title != "Test Lesson" {
		t.Errorf("GetLesson Metadata.Title = %q, want %q", lesson.Metadata.Title, "Test Lesson")
	}

	// GetProblem: known ID returns the problem.
	problem, err := r.GetProblem(ctx, "prob_test_01")
	if err != nil {
		t.Fatalf("GetProblem(prob_test_01) error: %v", err)
	}
	if problem.ID != "prob_test_01" {
		t.Errorf("GetProblem ID = %q, want %q", problem.ID, "prob_test_01")
	}

	// ListLessons: returns at least the one lesson.
	lessons, err := r.ListLessons(ctx)
	if err != nil {
		t.Fatalf("ListLessons() error: %v", err)
	}
	if len(lessons) != 1 {
		t.Errorf("ListLessons() count = %d, want 1", len(lessons))
	}
}

func TestGetLesson_UnknownID_ReturnsErrNotFound(t *testing.T) {
	dir := t.TempDir()

	// Empty directory — no content files.
	r, err := jsonfile.New(dir)
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	ctx := context.Background()
	_, err = r.GetLesson(ctx, "no_such_lesson")
	if err == nil {
		t.Fatal("GetLesson with unknown ID: expected error, got nil")
	}
	if !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("GetLesson with unknown ID: error = %v, want errors.Is(err, repo.ErrNotFound) to be true", err)
	}
}

func TestGetProblem_UnknownID_ReturnsErrNotFound(t *testing.T) {
	dir := t.TempDir()

	r, err := jsonfile.New(dir)
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	ctx := context.Background()
	_, err = r.GetProblem(ctx, "no_such_problem")
	if err == nil {
		t.Fatal("GetProblem with unknown ID: expected error, got nil")
	}
	if !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("GetProblem with unknown ID: error = %v, want errors.Is(err, repo.ErrNotFound) to be true", err)
	}
}

func TestNew_MissingDirectory_ReturnsError(t *testing.T) {
	_, err := jsonfile.New("/nonexistent/path/that/does/not/exist")
	if err == nil {
		t.Fatal("New() with missing directory: expected error, got nil")
	}
}

func TestNew_MalformedJSON_ReturnsError(t *testing.T) {
	dir := t.TempDir()

	// Write a file that is not valid JSON.
	if err := os.WriteFile(filepath.Join(dir, "bad.json"), []byte("{not valid json"), 0o644); err != nil {
		t.Fatalf("write bad.json: %v", err)
	}

	_, err := jsonfile.New(dir)
	if err == nil {
		t.Fatal("New() with malformed JSON: expected error, got nil")
	}
}

func TestNew_UnknownKind_ReturnsError(t *testing.T) {
	dir := t.TempDir()

	// Write a file with an unrecognised kind field.
	unknownDoc := map[string]any{
		"id":   "unknown_01",
		"kind": "quiz",
	}
	writeJSON(t, dir, "unknown.json", unknownDoc)

	_, err := jsonfile.New(dir)
	if err == nil {
		t.Fatal("New() with unknown kind: expected error, got nil")
	}
}

func TestNew_NonJSONFilesIgnored(t *testing.T) {
	dir := t.TempDir()

	// Write a non-JSON file — it should be silently ignored.
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# content"), 0o644); err != nil {
		t.Fatalf("write README.md: %v", err)
	}

	r, err := jsonfile.New(dir)
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	ctx := context.Background()
	lessons, err := r.ListLessons(ctx)
	if err != nil {
		t.Fatalf("ListLessons() error: %v", err)
	}
	if len(lessons) != 0 {
		t.Errorf("ListLessons() count = %d, want 0", len(lessons))
	}
}

func TestNew_SubdirectoryFilesLoaded(t *testing.T) {
	dir := t.TempDir()

	// Create a subdirectory and put the lesson file in it.
	subDir := filepath.Join(dir, "lessons")
	if err := os.Mkdir(subDir, 0o755); err != nil {
		t.Fatalf("mkdir lessons: %v", err)
	}

	lessonDoc := map[string]any{
		"id":            "lesson_subdir_01",
		"schemaVersion": "1.0",
		"kind":          "lesson",
		"metadata": map[string]any{
			"title":            "SubDir Lesson",
			"topic":            "test.subdir",
			"difficulty":       1,
			"prerequisites":    []string{},
			"estimatedMinutes": 5,
			"tags":             []string{},
		},
		"blocks": []any{},
	}
	writeJSON(t, subDir, "lesson_subdir_01.json", lessonDoc)

	r, err := jsonfile.New(dir)
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	ctx := context.Background()
	lesson, err := r.GetLesson(ctx, "lesson_subdir_01")
	if err != nil {
		t.Fatalf("GetLesson(lesson_subdir_01) error: %v", err)
	}
	if lesson.ID != "lesson_subdir_01" {
		t.Errorf("GetLesson ID = %q, want %q", lesson.ID, "lesson_subdir_01")
	}
}
