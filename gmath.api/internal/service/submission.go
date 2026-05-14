package service

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/grontis/gmath-api/internal/cache"
	"github.com/grontis/gmath-api/internal/domain"
	lambdaiface "github.com/grontis/gmath-api/internal/lambda"
	"github.com/grontis/gmath-api/internal/registry"
	"github.com/grontis/gmath-api/internal/repo"
	"github.com/grontis/gmath-api/internal/s3presign"
)

// ErrTranscriptionNotPending is returned by GetSubmissionTranscriptionID when the
// submission exists but is not in the "awaiting_transcription" state. The SSE handler
// maps this to 409 Conflict.
var ErrTranscriptionNotPending = errors.New("service: submission is not awaiting transcription")

// SubmissionService orchestrates the grading flow for student submissions.
type SubmissionService struct {
	content   repo.ContentRepo
	subs      repo.SubmissionsRepo
	grader    lambdaiface.GraderClient
	enqueuer  lambdaiface.TranscriberEnqueuer
	presigner s3presign.S3Presigner
	registry  registry.ConnectionRegistry
	cache     cache.GradeCache
	s3Bucket  string // for building the s3:// URL passed to the Lambda
}

// NewSubmissionService creates a new SubmissionService with the given dependencies.
func NewSubmissionService(
	content repo.ContentRepo,
	subs repo.SubmissionsRepo,
	grader lambdaiface.GraderClient,
	enqueuer lambdaiface.TranscriberEnqueuer,
	presigner s3presign.S3Presigner,
	reg registry.ConnectionRegistry,
	c cache.GradeCache,
	s3Bucket string,
) *SubmissionService {
	return &SubmissionService{
		content:   content,
		subs:      subs,
		grader:    grader,
		enqueuer:  enqueuer,
		presigner: presigner,
		registry:  reg,
		cache:     c,
		s3Bucket:  s3Bucket,
	}
}

// Grade processes a submission: fetches the problem, checks the grade cache,
// invokes the grader Lambda if needed, persists the result, and returns GradeResult.
// Returns ErrNotFound if the problem does not exist.
func (s *SubmissionService) Grade(ctx context.Context, userID, problemID string, input domain.SubmissionInput) (*domain.GradeResult, error) {
	submissionID, err := newSubmissionID()
	if err != nil {
		return nil, fmt.Errorf("submission: generate id: %w", err)
	}
	createdAt := time.Now().UTC().Format(time.RFC3339)

	problem, err := s.content.GetProblem(ctx, problemID)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("submission: fetch problem: %w", err)
	}

	inputJSON, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("submission: marshal input: %w", err)
	}
	cacheKey := cache.MakeCacheKey([]byte(problem.Answer), inputJSON)

	if cached, ok := s.cache.Get(cacheKey); ok {
		// Cache hit: copy the result and assign a new submission ID so every
		// attempt is individually recorded. The cache never stores a submissionID.
		result := *cached
		result.SubmissionID = submissionID
		sub := toSubmission(submissionID, userID, problemID, createdAt, input, &result)
		if err := s.subs.CreateSubmission(ctx, sub); err != nil {
			slog.Warn("cache hit: failed to persist submission row", "submissionId", submissionID, "err", err)
		}
		return &result, nil
	}

	// Cache miss: invoke the grader Lambda.
	req := domain.GradeRequest{
		SubmissionID:  submissionID,
		SchemaVersion: "1.0",
		Problem: domain.GradeProblem{
			ID:     problemID,
			Answer: problem.Answer,
		},
		Submission: input,
		Options: domain.GradeOptions{
			PartialCredit: true,
			FeedbackLevel: "detailed",
		},
	}

	result, err := s.grader.Grade(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("submission: grader: %w", err)
	}
	result.SubmissionID = submissionID

	// Persist regardless of verdict. On failure, propagate — the submission must
	// be recorded before we report success to the client.
	sub := toSubmission(submissionID, userID, problemID, createdAt, input, result)
	if err := s.subs.CreateSubmission(ctx, sub); err != nil {
		return nil, fmt.Errorf("submission: persist result: %w", err)
	}
	s.cache.Set(cacheKey, result)

	return result, nil
}

// GenerateUploadURL validates the problem exists and returns a pre-signed S3 PUT URL
// that the client can use to upload an image directly to S3.
// Returns ErrNotFound if the problem does not exist.
func (s *SubmissionService) GenerateUploadURL(ctx context.Context, problemID string) (*domain.UploadURLResponse, error) {
	// Validate the problem exists before generating the URL.
	// This prevents clients from uploading images for non-existent problems.
	if _, err := s.content.GetProblem(ctx, problemID); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("upload url: fetch problem: %w", err)
	}

	objectKey, err := newObjectKey()
	if err != nil {
		return nil, fmt.Errorf("upload url: generate object key: %w", err)
	}

	url, err := s.presigner.PresignPutObject(ctx, objectKey, 5*time.Minute)
	if err != nil {
		return nil, fmt.Errorf("upload url: presign: %w", err)
	}

	return &domain.UploadURLResponse{
		UploadURL: url,
		ObjectKey: objectKey,
	}, nil
}

// SubmitImage creates an image submission row with status "awaiting_transcription"
// and enqueues a TranscribeRequest on SQS.
//
// If Enqueue fails after CreateSubmission succeeds, the submission row exists in
// DynamoDB with status "awaiting_transcription" but the SQS message was never sent.
// The caller receives the Enqueue error (handler returns 500). This is a known gap —
// the submission will never be transcribed unless retried by the client. A future
// improvement would be a DynamoDB Streams-based retry or an idempotent requeue endpoint.
//
// Returns ErrNotFound if the problem does not exist.
func (s *SubmissionService) SubmitImage(ctx context.Context, userID, problemID string, input domain.ImageSubmissionInput) (*domain.ImageSubmissionResponse, error) {
	submissionID, err := newSubmissionID()
	if err != nil {
		return nil, fmt.Errorf("image submission: generate id: %w", err)
	}
	transcriptionID, err := newTranscriptionID()
	if err != nil {
		return nil, fmt.Errorf("image submission: generate transcription id: %w", err)
	}
	createdAt := time.Now().UTC().Format(time.RFC3339)

	problem, err := s.content.GetProblem(ctx, problemID)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("image submission: fetch problem: %w", err)
	}

	imageURL := "s3://" + s.s3Bucket + "/" + input.ObjectKey

	sub := domain.Submission{
		ID:              submissionID,
		UserID:          userID,
		ProblemID:       problemID,
		CreatedAt:       createdAt,
		Input:           domain.SubmissionInput{Type: "image", ObjectKey: input.ObjectKey},
		Status:          "awaiting_transcription",
		TranscriptionID: transcriptionID,
		ObjectKey:       input.ObjectKey,
	}
	if err := s.subs.CreateSubmission(ctx, sub); err != nil {
		return nil, fmt.Errorf("image submission: persist: %w", err)
	}

	req := domain.TranscribeRequest{
		TranscriptionID: transcriptionID,
		SchemaVersion:   "1.0",
		ImageURL:        imageURL,
		Problem: domain.TranscribeProblem{
			ID:     problemID,
			Prompt: problem.Prompt,
		},
		Options:      domain.TranscribeOptions{ExtractSteps: true},
		SubmissionID: submissionID, // echoed back by Lambda in TranscriptionResult
		UserID:       userID,       // echoed back by Lambda in TranscriptionResult
	}
	if err := s.enqueuer.Enqueue(ctx, req); err != nil {
		// Submission row exists but SQS message was not sent. Return error so
		// the handler responds with 500, giving the client a chance to retry.
		return nil, fmt.Errorf("image submission: enqueue: %w", err)
	}

	return &domain.ImageSubmissionResponse{
		SubmissionID:    submissionID,
		TranscriptionID: transcriptionID,
		Status:          "awaiting_transcription",
	}, nil
}

// GetSubmissionTranscriptionID returns the transcriptionID for a submission that is
// currently awaiting transcription. The SSE handler uses this to register in the registry.
// Returns ErrNotFound if the submission does not exist.
// Returns ErrTranscriptionNotPending if the submission is not in "awaiting_transcription" state.
func (s *SubmissionService) GetSubmissionTranscriptionID(ctx context.Context, userID, submissionID string) (string, error) {
	sub, err := s.subs.GetSubmission(ctx, userID, submissionID)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("submission: get transcription id: %w", err)
	}
	if sub.Status != "awaiting_transcription" {
		return "", ErrTranscriptionNotPending
	}
	if sub.TranscriptionID == "" {
		return "", fmt.Errorf("submission: transcriptionId not set for submission %q", submissionID)
	}
	return sub.TranscriptionID, nil
}

// HandleTranscriptionResult persists the transcription result to DynamoDB and
// notifies the waiting SSE client (if still connected) via the registry.
//
// If UpdateSubmission fails, the error is logged and returned (so the callback
// handler returns 500 — telling Lambda to retry). However, the SSE notification
// is still attempted so the client is informed even if the DB write failed.
func (s *SubmissionService) HandleTranscriptionResult(ctx context.Context, result domain.TranscriptionResult) error {
	updateErr := s.subs.UpdateSubmission(ctx, result.UserID, result.SubmissionID, func(sub *domain.Submission) {
		sub.Transcription = &result
		sub.Status = "transcription_complete"
	})
	if updateErr != nil {
		slog.Error("transcription callback: failed to update submission",
			"transcriptionId", result.TranscriptionID,
			"submissionId", result.SubmissionID,
			"err", updateErr)
		// Fall through — still attempt SSE notification so client is informed.
	}

	ch, ok := s.registry.Lookup(result.TranscriptionID)
	if !ok {
		slog.Info("transcription callback: SSE client not connected",
			"transcriptionId", result.TranscriptionID)
		return updateErr
	}

	var ev registry.SSEEvent
	if result.Error != nil {
		errJSON, _ := json.Marshal(map[string]string{"message": *result.Error})
		ev = registry.SSEEvent{Name: "error", Data: string(errJSON)}
	} else {
		data, _ := json.Marshal(result)
		ev = registry.SSEEvent{Name: "transcription_ready", Data: string(data)}
	}

	// Non-blocking send: if the channel is full or the SSE handler has already
	// exited, the event is dropped. The result is already persisted in DynamoDB.
	select {
	case ch <- ev:
	default:
	}

	return updateErr
}

// newSubmissionID generates a "sub_" + 16 hex-random-bytes ID using crypto/rand.
// Returns an error if the OS random source fails (extremely rare).
func newSubmissionID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("crypto/rand: %w", err)
	}
	return fmt.Sprintf("sub_%x", b), nil
}

// newTranscriptionID generates a "txn_" + 16 hex-random-bytes ID using crypto/rand.
func newTranscriptionID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("crypto/rand: %w", err)
	}
	return fmt.Sprintf("txn_%x", b), nil
}

// newObjectKey generates a random "uploads/" + 16 hex-random-bytes + ".jpg" S3 object key.
func newObjectKey() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("crypto/rand: %w", err)
	}
	return fmt.Sprintf("uploads/%x.jpg", b), nil
}

// toSubmission assembles a domain.Submission from the grading inputs and result.
func toSubmission(id, userID, problemID, createdAt string, input domain.SubmissionInput, result *domain.GradeResult) domain.Submission {
	return domain.Submission{
		ID:          id,
		UserID:      userID,
		ProblemID:   problemID,
		CreatedAt:   createdAt,
		Input:       input,
		Verdict:     result.Verdict,
		Score:       result.Score,
		Feedback:    result.Feedback,
		Diagnostics: result.Diagnostics,
	}
}
