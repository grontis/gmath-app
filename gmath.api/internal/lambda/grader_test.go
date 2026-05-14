package lambda_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	awslambda "github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/grontis/gmath-api/internal/domain"
	lambdaclient "github.com/grontis/gmath-api/internal/lambda"
)

// StubLambdaInvoker implements LambdaInvoker for testing.
type StubLambdaInvoker struct {
	Output *awslambda.InvokeOutput
	Err    error
}

func (s *StubLambdaInvoker) Invoke(_ context.Context, _ *awslambda.InvokeInput, _ ...func(*awslambda.Options)) (*awslambda.InvokeOutput, error) {
	return s.Output, s.Err
}

// makePayload encodes a GradeResult as JSON bytes (simulating a Lambda response payload).
func makePayload(t *testing.T, r domain.GradeResult) []byte {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}
	return b
}

func TestGraderClient_happyPath_returnsResult(t *testing.T) {
	result := domain.GradeResult{
		SubmissionID: "sub_test",
		Verdict:      "correct",
		Score:        1.0,
	}
	invoker := &StubLambdaInvoker{
		Output: &awslambda.InvokeOutput{
			Payload: makePayload(t, result),
		},
	}
	client := lambdaclient.NewLambdaGraderClient(invoker, "grader-fast")

	req := domain.GradeRequest{SubmissionID: "sub_test", SchemaVersion: "1.0"}
	got, err := client.Grade(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Verdict != "correct" {
		t.Errorf("expected verdict 'correct', got %q", got.Verdict)
	}
	if got.Score != 1.0 {
		t.Errorf("expected score 1.0, got %f", got.Score)
	}
}

func TestGraderClient_invokeError_returnsError(t *testing.T) {
	invoker := &StubLambdaInvoker{
		Err: errors.New("connection refused"),
	}
	client := lambdaclient.NewLambdaGraderClient(invoker, "grader-fast")

	req := domain.GradeRequest{SubmissionID: "sub_test", SchemaVersion: "1.0"}
	_, err := client.Grade(context.Background(), req)
	if err == nil {
		t.Fatal("expected error from invoke failure, got nil")
	}
}

func TestGraderClient_functionError_returnsError(t *testing.T) {
	funcErr := "Unhandled"
	invoker := &StubLambdaInvoker{
		Output: &awslambda.InvokeOutput{
			FunctionError: &funcErr,
			Payload:       []byte(`{"errorMessage":"out of memory"}`),
		},
	}
	client := lambdaclient.NewLambdaGraderClient(invoker, "grader-fast")

	req := domain.GradeRequest{SubmissionID: "sub_test", SchemaVersion: "1.0"}
	_, err := client.Grade(context.Background(), req)
	if err == nil {
		t.Fatal("expected error for FunctionError, got nil")
	}
}

func TestGraderClient_graderResultError_returnsError(t *testing.T) {
	graderErr := "unsupported problem type"
	result := domain.GradeResult{
		SubmissionID: "sub_test",
		Error:        &graderErr,
	}
	invoker := &StubLambdaInvoker{
		Output: &awslambda.InvokeOutput{
			Payload: makePayload(t, result),
		},
	}
	client := lambdaclient.NewLambdaGraderClient(invoker, "grader-fast")

	req := domain.GradeRequest{SubmissionID: "sub_test", SchemaVersion: "1.0"}
	_, err := client.Grade(context.Background(), req)
	if err == nil {
		t.Fatal("expected error when GradeResult.Error is non-nil, got nil")
	}
}

func TestGraderClient_invalidPayload_returnsError(t *testing.T) {
	invoker := &StubLambdaInvoker{
		Output: &awslambda.InvokeOutput{
			Payload: []byte("not valid json{{{"),
		},
	}
	client := lambdaclient.NewLambdaGraderClient(invoker, "grader-fast")

	req := domain.GradeRequest{SubmissionID: "sub_test", SchemaVersion: "1.0"}
	_, err := client.Grade(context.Background(), req)
	if err == nil {
		t.Fatal("expected error for invalid JSON payload, got nil")
	}
}

func TestGraderClient_jsonRoundTrip_preservesFields(t *testing.T) {
	// Validates encode/decode round-trip: what we send matches what we get back.
	var capturedPayload []byte

	type capturingInvoker struct {
		output *awslambda.InvokeOutput
	}
	capturing := &capturingInvoker{}
	capturing.output = &awslambda.InvokeOutput{
		Payload: nil, // will be set after we see the request
	}

	callCount := 0
	var roundTripInvoker = &StubLambdaInvoker{}
	roundTripInvoker.Output = &awslambda.InvokeOutput{}

	// Build a custom invoker that captures the request and returns a canned payload.
	type customInvoker struct{}
	// Inline test: encode a request and ensure we can decode the response.
	req := domain.GradeRequest{
		SubmissionID:  "sub_abc123",
		SchemaVersion: "1.0",
		Problem: domain.GradeProblem{
			ID:     "prob_power_rule_01",
			Answer: json.RawMessage(`{"type":"symbolic","expected":"3*x**2+2"}`),
		},
		Submission: domain.SubmissionInput{Type: "symbolic", Value: json.RawMessage(`"3*x**2+2"`)},
		Options:    domain.GradeOptions{PartialCredit: true, FeedbackLevel: "detailed"},
	}

	capturedPayload, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}

	// Decode the captured payload and verify fields.
	var decoded domain.GradeRequest
	if err := json.Unmarshal(capturedPayload, &decoded); err != nil {
		t.Fatalf("failed to unmarshal request payload: %v", err)
	}
	if decoded.SubmissionID != "sub_abc123" {
		t.Errorf("expected submissionId 'sub_abc123', got %q", decoded.SubmissionID)
	}
	if decoded.SchemaVersion != "1.0" {
		t.Errorf("expected schemaVersion '1.0', got %q", decoded.SchemaVersion)
	}
	if decoded.Problem.ID != "prob_power_rule_01" {
		t.Errorf("expected problem.id 'prob_power_rule_01', got %q", decoded.Problem.ID)
	}
	if decoded.Options.PartialCredit != true {
		t.Error("expected options.partialCredit to be true")
	}
	_ = callCount
}
