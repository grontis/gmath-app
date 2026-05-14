package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/registry"
	"github.com/grontis/gmath-api/internal/repo/inmem"
	"github.com/grontis/gmath-api/internal/service"
	"github.com/grontis/gmath-api/internal/testutil"
)

// newImageSubmissionService builds a SubmissionService configured for image path tests.
func newImageSubmissionService(
	enqueuer *testutil.StubTranscriberEnqueuer,
	presigner *testutil.StubS3Presigner,
	subs *testutil.StubSubmissionsRepo,
	reg registry.ConnectionRegistry,
) *service.SubmissionService {
	contentRepo := inmem.NewMemContentRepo()
	grader := &testutil.StubGraderClient{}
	cache := testutil.NewStubGradeCache()
	return service.NewSubmissionService(contentRepo, subs, grader, enqueuer, presigner, reg, cache, "test-bucket")
}

// --- SubmitImage tests ---

func TestSubmitImage_createsSubmissionAndEnqueues(t *testing.T) {
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}
	subs := &testutil.StubSubmissionsRepo{}
	reg := testutil.NewStubRegistry()

	svc := newImageSubmissionService(enqueuer, presigner, subs, reg)

	resp, err := svc.SubmitImage(context.Background(), "user1", "prob_power_rule_01", domain.ImageSubmissionInput{
		Type:      "image",
		ObjectKey: "uploads/test.jpg",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Response should have required fields.
	if resp.Status != "awaiting_transcription" {
		t.Errorf("expected status 'awaiting_transcription', got %q", resp.Status)
	}
	if !strings.HasPrefix(resp.SubmissionID, "sub_") {
		t.Errorf("expected submissionId to start with 'sub_', got %q", resp.SubmissionID)
	}
	if !strings.HasPrefix(resp.TranscriptionID, "txn_") {
		t.Errorf("expected transcriptionId to start with 'txn_', got %q", resp.TranscriptionID)
	}

	// One submission should have been persisted.
	if len(subs.Created) != 1 {
		t.Fatalf("expected 1 submission created, got %d", len(subs.Created))
	}
	created := subs.Created[0]
	if created.Status != "awaiting_transcription" {
		t.Errorf("expected persisted submission status 'awaiting_transcription', got %q", created.Status)
	}
	if created.TranscriptionID == "" {
		t.Error("expected persisted submission to have transcriptionId set")
	}
	if created.ObjectKey != "uploads/test.jpg" {
		t.Errorf("expected objectKey 'uploads/test.jpg', got %q", created.ObjectKey)
	}

	// One SQS message should have been enqueued.
	if len(enqueuer.Enqueued) != 1 {
		t.Fatalf("expected 1 message enqueued, got %d", len(enqueuer.Enqueued))
	}
	req := enqueuer.Enqueued[0]
	if req.SubmissionID != resp.SubmissionID {
		t.Errorf("enqueued submissionId %q does not match response %q", req.SubmissionID, resp.SubmissionID)
	}
	if req.TranscriptionID != resp.TranscriptionID {
		t.Errorf("enqueued transcriptionId %q does not match response %q", req.TranscriptionID, resp.TranscriptionID)
	}
	if req.UserID != "user1" {
		t.Errorf("expected enqueued userId 'user1', got %q", req.UserID)
	}
	if req.ImageURL != "s3://test-bucket/uploads/test.jpg" {
		t.Errorf("expected imageUrl 's3://test-bucket/uploads/test.jpg', got %q", req.ImageURL)
	}
}

func TestSubmitImage_problemNotFound_returnsErrNotFound(t *testing.T) {
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}
	subs := &testutil.StubSubmissionsRepo{}
	reg := testutil.NewStubRegistry()

	svc := newImageSubmissionService(enqueuer, presigner, subs, reg)

	_, err := svc.SubmitImage(context.Background(), "user1", "does_not_exist", domain.ImageSubmissionInput{
		Type:      "image",
		ObjectKey: "uploads/test.jpg",
	})
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
	if len(enqueuer.Enqueued) != 0 {
		t.Error("expected no messages enqueued when problem not found")
	}
}

func TestSubmitImage_enqueueError_propagatesError(t *testing.T) {
	enqueueErr := errors.New("sqs: connection refused")
	enqueuer := &testutil.StubTranscriberEnqueuer{Err: enqueueErr}
	presigner := &testutil.StubS3Presigner{}
	subs := &testutil.StubSubmissionsRepo{}
	reg := testutil.NewStubRegistry()

	svc := newImageSubmissionService(enqueuer, presigner, subs, reg)

	_, err := svc.SubmitImage(context.Background(), "user1", "prob_power_rule_01", domain.ImageSubmissionInput{
		Type:      "image",
		ObjectKey: "uploads/test.jpg",
	})
	if err == nil {
		t.Fatal("expected error when enqueue fails, got nil")
	}
	// The submission row was created in DynamoDB (CreateSubmission succeeded) but
	// the SQS message was not sent. This is a known gap documented in SubmitImage.
	if len(subs.Created) != 1 {
		t.Errorf("expected submission to be created even on enqueue failure, got %d", len(subs.Created))
	}
}

// --- GenerateUploadURL tests ---

func TestGenerateUploadURL_returnsURL(t *testing.T) {
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{URL: "https://bucket.s3.amazonaws.com/uploads/abc.jpg?signed=true"}
	subs := &testutil.StubSubmissionsRepo{}
	reg := testutil.NewStubRegistry()

	svc := newImageSubmissionService(enqueuer, presigner, subs, reg)

	resp, err := svc.GenerateUploadURL(context.Background(), "prob_power_rule_01")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.UploadURL != "https://bucket.s3.amazonaws.com/uploads/abc.jpg?signed=true" {
		t.Errorf("unexpected uploadUrl: %q", resp.UploadURL)
	}
	if !strings.HasPrefix(resp.ObjectKey, "uploads/") {
		t.Errorf("expected objectKey to start with 'uploads/', got %q", resp.ObjectKey)
	}
}

func TestGenerateUploadURL_problemNotFound_returnsErrNotFound(t *testing.T) {
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}
	subs := &testutil.StubSubmissionsRepo{}
	reg := testutil.NewStubRegistry()

	svc := newImageSubmissionService(enqueuer, presigner, subs, reg)

	_, err := svc.GenerateUploadURL(context.Background(), "does_not_exist")
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// --- HandleTranscriptionResult tests ---

func TestHandleTranscriptionResult_sendsToChannel(t *testing.T) {
	ch := make(chan registry.SSEEvent, 1)
	reg := testutil.NewStubRegistry()
	reg.Register("txn_test", ch)

	subs := &testutil.StubSubmissionsRepo{
		GetResult: &domain.Submission{
			ID:              "sub_test",
			UserID:          "user1",
			TranscriptionID: "txn_test",
			Status:          "awaiting_transcription",
		},
	}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}
	svc := newImageSubmissionService(enqueuer, presigner, subs, reg)

	result := domain.TranscriptionResult{
		TranscriptionID: "txn_test",
		SubmissionID:    "sub_test",
		UserID:          "user1",
		FinalAnswer:     domain.TranscribedAnswer{Latex: "3x^2+2", Confidence: 0.97},
	}

	if err := svc.HandleTranscriptionResult(context.Background(), result); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Channel should have received the event.
	select {
	case ev := <-ch:
		if ev.Name != "transcription_ready" {
			t.Errorf("expected event name 'transcription_ready', got %q", ev.Name)
		}
		if ev.Data == "" {
			t.Error("expected non-empty event data")
		}
	default:
		t.Fatal("expected SSE event on channel, but none received")
	}
}

func TestHandleTranscriptionResult_noChannel_doesNotBlock(t *testing.T) {
	reg := testutil.NewStubRegistry() // empty registry — no SSE client connected

	subs := &testutil.StubSubmissionsRepo{
		GetResult: &domain.Submission{
			ID:     "sub_noconn",
			UserID: "user1",
		},
	}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}
	svc := newImageSubmissionService(enqueuer, presigner, subs, reg)

	result := domain.TranscriptionResult{
		TranscriptionID: "txn_noconn",
		SubmissionID:    "sub_noconn",
		UserID:          "user1",
	}

	// Should return without blocking.
	if err := svc.HandleTranscriptionResult(context.Background(), result); err != nil {
		t.Fatalf("expected no error when no SSE client connected, got %v", err)
	}
}

func TestHandleTranscriptionResult_errorResult_sendsErrorEvent(t *testing.T) {
	ch := make(chan registry.SSEEvent, 1)
	reg := testutil.NewStubRegistry()
	reg.Register("txn_errev", ch)

	subs := &testutil.StubSubmissionsRepo{
		GetResult: &domain.Submission{
			ID:     "sub_errev",
			UserID: "user1",
		},
	}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}
	svc := newImageSubmissionService(enqueuer, presigner, subs, reg)

	errMsg := "transcription failed: model error"
	result := domain.TranscriptionResult{
		TranscriptionID: "txn_errev",
		SubmissionID:    "sub_errev",
		UserID:          "user1",
		Error:           &errMsg,
	}

	if err := svc.HandleTranscriptionResult(context.Background(), result); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	select {
	case ev := <-ch:
		if ev.Name != "error" {
			t.Errorf("expected event name 'error', got %q", ev.Name)
		}
		if !strings.Contains(ev.Data, "transcription failed") {
			t.Errorf("expected error message in data, got %q", ev.Data)
		}
	default:
		t.Fatal("expected SSE error event on channel, but none received")
	}
}

func TestHandleTranscriptionResult_updateError_returnsError(t *testing.T) {
	ch := make(chan registry.SSEEvent, 1)
	reg := testutil.NewStubRegistry()
	reg.Register("txn_dberr", ch)

	updateErr := errors.New("dynamodb: write failed")
	subs := &testutil.StubSubmissionsRepo{
		GetResult: &domain.Submission{
			ID:     "sub_dberr",
			UserID: "user1",
		},
		UpdateErr: updateErr,
	}
	enqueuer := &testutil.StubTranscriberEnqueuer{}
	presigner := &testutil.StubS3Presigner{}
	svc := newImageSubmissionService(enqueuer, presigner, subs, reg)

	result := domain.TranscriptionResult{
		TranscriptionID: "txn_dberr",
		SubmissionID:    "sub_dberr",
		UserID:          "user1",
	}

	err := svc.HandleTranscriptionResult(context.Background(), result)
	if err == nil {
		t.Fatal("expected error when UpdateSubmission fails, got nil")
	}
	// Even on DB error, SSE notification should have been attempted.
	select {
	case ev := <-ch:
		if ev.Name != "transcription_ready" {
			t.Errorf("expected 'transcription_ready' even on DB error, got %q", ev.Name)
		}
	default:
		t.Fatal("expected SSE event even when DB write fails")
	}
}
