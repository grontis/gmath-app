package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/repo/inmem"
	"github.com/grontis/gmath-api/internal/service"
	"github.com/grontis/gmath-api/internal/testutil"
)

// newSubmissionService builds a SubmissionService with stub deps.
func newSubmissionService(grader *testutil.StubGraderClient, cache *testutil.StubGradeCache, subs *testutil.StubSubmissionsRepo) *service.SubmissionService {
	contentRepo := inmem.NewMemContentRepo() // seeded with prob_power_rule_01
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}
	reg := testutil.NewStubRegistry()
	return service.NewSubmissionService(contentRepo, subs, grader, enqueuer, presigner, reg, cache, "test-bucket")
}

var symbolicInput = domain.SubmissionInput{Type: "symbolic"}

func TestGrade_correctVerdict_returnsResult(t *testing.T) {
	grader := &testutil.StubGraderClient{
		Result: &domain.GradeResult{Verdict: "correct", Score: 1.0},
	}
	cache := testutil.NewStubGradeCache()
	subs := &testutil.StubSubmissionsRepo{}

	svc := newSubmissionService(grader, cache, subs)
	result, err := svc.Grade(context.Background(), "user1", "prob_power_rule_01", symbolicInput)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Verdict != "correct" {
		t.Errorf("expected verdict 'correct', got %q", result.Verdict)
	}
	if result.Score != 1.0 {
		t.Errorf("expected score 1.0, got %f", result.Score)
	}
	if grader.CallCount != 1 {
		t.Errorf("expected grader called once, got %d", grader.CallCount)
	}
	if len(subs.Created) != 1 {
		t.Errorf("expected 1 submission persisted, got %d", len(subs.Created))
	}
}

func TestGrade_submissionIDAssigned(t *testing.T) {
	grader := &testutil.StubGraderClient{
		Result: &domain.GradeResult{Verdict: "correct", Score: 1.0},
	}
	cache := testutil.NewStubGradeCache()
	subs := &testutil.StubSubmissionsRepo{}

	svc := newSubmissionService(grader, cache, subs)
	result, err := svc.Grade(context.Background(), "user1", "prob_power_rule_01", symbolicInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.SubmissionID) < 5 {
		t.Errorf("expected non-empty submissionId, got %q", result.SubmissionID)
	}
	// Must start with "sub_"
	if len(result.SubmissionID) < 4 || result.SubmissionID[:4] != "sub_" {
		t.Errorf("expected submissionId to start with 'sub_', got %q", result.SubmissionID)
	}
}

func TestGrade_cacheHit_skipsGrader(t *testing.T) {
	grader := &testutil.StubGraderClient{
		Result: &domain.GradeResult{Verdict: "correct", Score: 1.0},
	}
	cache := testutil.NewStubGradeCache()
	subs := &testutil.StubSubmissionsRepo{}

	svc := newSubmissionService(grader, cache, subs)

	// First call — populates the cache.
	_, err := svc.Grade(context.Background(), "user1", "prob_power_rule_01", symbolicInput)
	if err != nil {
		t.Fatalf("first grade failed: %v", err)
	}
	if grader.CallCount != 1 {
		t.Errorf("expected 1 grader call after first grade, got %d", grader.CallCount)
	}

	// Second call — should hit cache.
	result, err := svc.Grade(context.Background(), "user1", "prob_power_rule_01", symbolicInput)
	if err != nil {
		t.Fatalf("second grade failed: %v", err)
	}
	if grader.CallCount != 1 {
		t.Errorf("expected grader still called once after cache hit, got %d", grader.CallCount)
	}
	if result.Verdict != "correct" {
		t.Errorf("cache hit returned wrong verdict: %q", result.Verdict)
	}
	// Two submissions should have been persisted (one per attempt).
	if len(subs.Created) != 2 {
		t.Errorf("expected 2 submissions persisted (one per attempt), got %d", len(subs.Created))
	}
}

func TestGrade_cacheHit_differentSubmissionIDs(t *testing.T) {
	grader := &testutil.StubGraderClient{
		Result: &domain.GradeResult{Verdict: "correct", Score: 1.0},
	}
	cache := testutil.NewStubGradeCache()
	subs := &testutil.StubSubmissionsRepo{}

	svc := newSubmissionService(grader, cache, subs)

	r1, _ := svc.Grade(context.Background(), "user1", "prob_power_rule_01", symbolicInput)
	r2, _ := svc.Grade(context.Background(), "user1", "prob_power_rule_01", symbolicInput)

	if r1.SubmissionID == r2.SubmissionID {
		t.Errorf("expected different submissionIDs for each attempt, got same: %q", r1.SubmissionID)
	}
}

func TestGrade_problemNotFound_returnsErrNotFound(t *testing.T) {
	grader := &testutil.StubGraderClient{}
	cache := testutil.NewStubGradeCache()
	subs := &testutil.StubSubmissionsRepo{}

	svc := newSubmissionService(grader, cache, subs)
	_, err := svc.Grade(context.Background(), "user1", "does_not_exist", symbolicInput)
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("expected service.ErrNotFound, got %v", err)
	}
	if grader.CallCount != 0 {
		t.Errorf("grader should not be called when problem not found, got %d calls", grader.CallCount)
	}
}

func TestGrade_graderError_propagatesError(t *testing.T) {
	graderErr := errors.New("lambda: timeout")
	grader := &testutil.StubGraderClient{Err: graderErr}
	cache := testutil.NewStubGradeCache()
	subs := &testutil.StubSubmissionsRepo{}

	svc := newSubmissionService(grader, cache, subs)
	_, err := svc.Grade(context.Background(), "user1", "prob_power_rule_01", symbolicInput)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	// Submission should not be persisted on grader error.
	if len(subs.Created) != 0 {
		t.Errorf("expected 0 submissions on grader error, got %d", len(subs.Created))
	}
}

// TestGrade_cacheMissCreateSubmissionFailure_propagatesError verifies acceptance criterion 12:
// when the cache is cold (miss) and CreateSubmission fails, the error must be returned
// to the caller rather than silently swallowed. The client should not receive a 200 if
// the submission was never persisted.
func TestGrade_cacheMissCreateSubmissionFailure_propagatesError(t *testing.T) {
	grader := &testutil.StubGraderClient{
		Result: &domain.GradeResult{Verdict: "correct", Score: 1.0},
	}
	gradeCache := testutil.NewStubGradeCache() // empty — guaranteed cache miss
	subs := &testutil.StubSubmissionsRepo{
		CreateErr: errors.New("dynamodb: ProvisionedThroughputExceededException"),
	}

	svc := newSubmissionService(grader, gradeCache, subs)
	_, err := svc.Grade(context.Background(), "user1", "prob_power_rule_01", symbolicInput)
	if err == nil {
		t.Fatal("expected error when CreateSubmission fails on cache miss, got nil")
	}
}

func TestGrade_incorrectVerdict_notAnError(t *testing.T) {
	grader := &testutil.StubGraderClient{
		Result: &domain.GradeResult{Verdict: "incorrect", Score: 0.0},
	}
	cache := testutil.NewStubGradeCache()
	subs := &testutil.StubSubmissionsRepo{}

	svc := newSubmissionService(grader, cache, subs)
	result, err := svc.Grade(context.Background(), "user1", "prob_power_rule_01", symbolicInput)
	if err != nil {
		t.Fatalf("incorrect verdict should not return error, got %v", err)
	}
	if result.Verdict != "incorrect" {
		t.Errorf("expected verdict 'incorrect', got %q", result.Verdict)
	}
}
