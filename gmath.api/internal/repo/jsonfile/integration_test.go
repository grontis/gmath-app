//go:build integration

package jsonfile_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/grontis/gmath-api/internal/repo"
	"github.com/grontis/gmath-api/internal/repo/jsonfile"
)

// contentDir returns the absolute path to gmath.api/content, resolved relative
// to this test file so the test works regardless of where `go test` is invoked from.
func contentDir(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller(0) failed")
	}
	// thisFile is .../gmath.api/internal/repo/jsonfile/integration_test.go
	// filepath.Dir gives .../gmath.api/internal/repo/jsonfile
	// Three ".." hops: jsonfile -> repo -> internal -> gmath.api
	// Then join "content" to reach .../gmath.api/content
	dir := filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "content")
	return filepath.Clean(dir)
}

func TestIntegration_LoadsCorrectCounts(t *testing.T) {
	dir := contentDir(t)
	t.Logf("Loading content from: %s", dir)

	r, err := jsonfile.New(dir)
	if err != nil {
		t.Fatalf("jsonfile.New(%q) returned error: %v", dir, err)
	}

	ctx := context.Background()

	lessons, err := r.ListLessons(ctx)
	if err != nil {
		t.Fatalf("ListLessons() error: %v", err)
	}
	if len(lessons) != 1 {
		t.Errorf("ListLessons() count = %d, want 1", len(lessons))
	}

	// Verify problem count by checking we can load all 10 expected problems.
	expectedProblems := []string{
		"prob_trig_mc_sine_def",
		"prob_trig_mc_cos_def",
		"prob_trig_mc_tan_def",
		"prob_trig_num_sin30",
		"prob_trig_num_cos60",
		"prob_trig_num_tan45",
		"prob_trig_num_sin45",
		"prob_trig_sym_identity",
		"prob_trig_sym_pythag",
		"prob_trig_sym_hyp",
	}
	for _, id := range expectedProblems {
		if _, err := r.GetProblem(ctx, id); err != nil {
			t.Errorf("GetProblem(%q) error: %v", id, err)
		}
	}
}

func TestIntegration_GetLesson_CorrectTitle(t *testing.T) {
	dir := contentDir(t)
	r, err := jsonfile.New(dir)
	if err != nil {
		t.Fatalf("jsonfile.New() error: %v", err)
	}

	ctx := context.Background()
	lesson, err := r.GetLesson(ctx, "lesson_trig_intro")
	if err != nil {
		t.Fatalf("GetLesson(lesson_trig_intro) error: %v", err)
	}
	if lesson.Metadata.Title != "Introduction to Trigonometry" {
		t.Errorf("lesson title = %q, want %q", lesson.Metadata.Title, "Introduction to Trigonometry")
	}
	if len(lesson.Blocks) != 22 {
		t.Errorf("lesson block count = %d, want 22", len(lesson.Blocks))
	}
}

func TestIntegration_GetProblem_MCAnswer_NonNil(t *testing.T) {
	dir := contentDir(t)
	r, err := jsonfile.New(dir)
	if err != nil {
		t.Fatalf("jsonfile.New() error: %v", err)
	}

	ctx := context.Background()
	prob, err := r.GetProblem(ctx, "prob_trig_mc_sine_def")
	if err != nil {
		t.Fatalf("GetProblem(prob_trig_mc_sine_def) error: %v", err)
	}
	if prob.Answer == nil {
		t.Fatal("prob_trig_mc_sine_def: Answer is nil")
	}

	// Parse the raw answer and verify choices are present.
	var ans struct {
		Type    string `json:"type"`
		Choices []struct {
			ID   string `json:"id"`
			Text string `json:"text"`
		} `json:"choices"`
		CorrectIDs []string `json:"correctIds"`
	}
	if err := json.Unmarshal(prob.Answer, &ans); err != nil {
		t.Fatalf("unmarshal answer: %v", err)
	}
	if ans.Type != "multipleChoice" {
		t.Errorf("answer type = %q, want %q", ans.Type, "multipleChoice")
	}
	if len(ans.Choices) != 4 {
		t.Errorf("choices count = %d, want 4", len(ans.Choices))
	}
	for _, c := range ans.Choices {
		if c.Text == "" {
			t.Errorf("choice %q has empty text field", c.ID)
		}
	}
	if len(ans.CorrectIDs) != 1 || ans.CorrectIDs[0] != "mc_sin_opp_hyp" {
		t.Errorf("correctIds = %v, want [mc_sin_opp_hyp]", ans.CorrectIDs)
	}
}

func TestIntegration_GetProblem_Numeric_Sin30(t *testing.T) {
	dir := contentDir(t)
	r, err := jsonfile.New(dir)
	if err != nil {
		t.Fatalf("jsonfile.New() error: %v", err)
	}

	ctx := context.Background()
	prob, err := r.GetProblem(ctx, "prob_trig_num_sin30")
	if err != nil {
		t.Fatalf("GetProblem(prob_trig_num_sin30) error: %v", err)
	}
	if prob.Answer == nil {
		t.Fatal("prob_trig_num_sin30: Answer is nil")
	}

	var ans struct {
		Type     string  `json:"type"`
		Expected float64 `json:"expected"`
	}
	if err := json.Unmarshal(prob.Answer, &ans); err != nil {
		t.Fatalf("unmarshal answer: %v", err)
	}
	if ans.Type != "numeric" {
		t.Errorf("answer type = %q, want %q", ans.Type, "numeric")
	}
	if ans.Expected != 0.5 {
		t.Errorf("expected = %v, want 0.5", ans.Expected)
	}
}

func TestIntegration_GetProblem_Symbolic_Identity(t *testing.T) {
	dir := contentDir(t)
	r, err := jsonfile.New(dir)
	if err != nil {
		t.Fatalf("jsonfile.New() error: %v", err)
	}

	ctx := context.Background()
	prob, err := r.GetProblem(ctx, "prob_trig_sym_identity")
	if err != nil {
		t.Fatalf("GetProblem(prob_trig_sym_identity) error: %v", err)
	}
	if prob.Answer == nil {
		t.Fatal("prob_trig_sym_identity: Answer is nil")
	}

	var ans struct {
		Type      string `json:"type"`
		Expected  string `json:"expected"`
		Tolerance struct {
			Kind string `json:"kind"`
		} `json:"tolerance"`
	}
	if err := json.Unmarshal(prob.Answer, &ans); err != nil {
		t.Fatalf("unmarshal answer: %v", err)
	}
	if ans.Type != "symbolic" {
		t.Errorf("answer type = %q, want %q", ans.Type, "symbolic")
	}
	if ans.Expected != "1" {
		t.Errorf("expected = %q, want %q", ans.Expected, "1")
	}
	if ans.Tolerance.Kind != "symbolic_equivalence" {
		t.Errorf("tolerance kind = %q, want %q", ans.Tolerance.Kind, "symbolic_equivalence")
	}
}

func TestIntegration_GetLesson_Nonexistent_ReturnsErrNotFound(t *testing.T) {
	dir := contentDir(t)
	r, err := jsonfile.New(dir)
	if err != nil {
		t.Fatalf("jsonfile.New() error: %v", err)
	}

	ctx := context.Background()
	_, err = r.GetLesson(ctx, "nonexistent")
	if err == nil {
		t.Fatal("GetLesson(nonexistent): expected error, got nil")
	}
	if !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("GetLesson(nonexistent): error = %v; want errors.Is(err, repo.ErrNotFound) = true", err)
	}
}
