package lambda_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/lambda"
)

// stubSQSSender implements lambda.SQSSenderAPI for tests.
type stubSQSSender struct {
	sentBody string
	err      error
}

func (s *stubSQSSender) SendMessage(_ context.Context, params *awssqs.SendMessageInput, _ ...func(*awssqs.Options)) (*awssqs.SendMessageOutput, error) {
	if s.err != nil {
		return nil, s.err
	}
	if params.MessageBody != nil {
		s.sentBody = *params.MessageBody
	}
	return &awssqs.SendMessageOutput{}, nil
}

func TestEnqueue_validRequest_sendsSQSMessage(t *testing.T) {
	sender := &stubSQSSender{}
	enqueuer := lambda.NewSQSTranscriberEnqueuer(sender, "https://sqs.us-east-1.amazonaws.com/123/test-queue")

	req := domain.TranscribeRequest{
		TranscriptionID: "txn_abc123",
		SchemaVersion:   "1.0",
		ImageURL:        "s3://bucket/uploads/test.jpg",
		Problem: domain.TranscribeProblem{
			ID: "prob_power_rule_01",
		},
		Options:      domain.TranscribeOptions{ExtractSteps: true},
		SubmissionID: "sub_def456",
		UserID:       "user_test",
	}

	if err := enqueuer.Enqueue(context.Background(), req); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if sender.sentBody == "" {
		t.Fatal("expected SQS message to be sent, but body is empty")
	}

	var decoded domain.TranscribeRequest
	if err := json.Unmarshal([]byte(sender.sentBody), &decoded); err != nil {
		t.Fatalf("failed to decode sent message body: %v", err)
	}
	if decoded.TranscriptionID != "txn_abc123" {
		t.Errorf("expected transcriptionId 'txn_abc123', got %q", decoded.TranscriptionID)
	}
	if decoded.SubmissionID != "sub_def456" {
		t.Errorf("expected submissionId 'sub_def456', got %q", decoded.SubmissionID)
	}
	if decoded.UserID != "user_test" {
		t.Errorf("expected userId 'user_test', got %q", decoded.UserID)
	}
	if decoded.ImageURL != "s3://bucket/uploads/test.jpg" {
		t.Errorf("expected imageUrl 's3://bucket/uploads/test.jpg', got %q", decoded.ImageURL)
	}
	if !decoded.Options.ExtractSteps {
		t.Error("expected extractSteps to be true")
	}
}

func TestEnqueue_sqsError_propagatesError(t *testing.T) {
	sqsErr := errors.New("sqs: connection refused")
	sender := &stubSQSSender{err: sqsErr}
	enqueuer := lambda.NewSQSTranscriberEnqueuer(sender, "https://sqs.example.com/queue")

	req := domain.TranscribeRequest{
		TranscriptionID: "txn_err",
		SubmissionID:    "sub_err",
		UserID:          "user1",
	}

	err := enqueuer.Enqueue(context.Background(), req)
	if err == nil {
		t.Fatal("expected error from SQS, got nil")
	}
	if !errors.Is(err, sqsErr) {
		t.Errorf("expected errors.Is to find sqsErr in chain, got: %v", err)
	}
}
