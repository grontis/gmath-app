package dynamo_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	repodynamo "github.com/grontis/gmath-api/internal/repo/dynamo"
	"github.com/grontis/gmath-api/internal/repo"
)

// stubDynamoDBAPI is a minimal stub of DynamoDBAPI for content repo tests.
// Only GetItem is exercised here; other methods are no-ops.
type stubDynamoDBAPI struct {
	getItemOutput *dynamodb.GetItemOutput
	getItemErr    error
}

func (s *stubDynamoDBAPI) GetItem(_ context.Context, _ *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
	return s.getItemOutput, s.getItemErr
}

func (s *stubDynamoDBAPI) PutItem(_ context.Context, _ *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
	return &dynamodb.PutItemOutput{}, nil
}

func (s *stubDynamoDBAPI) Query(_ context.Context, _ *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
	return &dynamodb.QueryOutput{}, nil
}

func (s *stubDynamoDBAPI) UpdateItem(_ context.Context, _ *dynamodb.UpdateItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error) {
	return &dynamodb.UpdateItemOutput{}, nil
}

// TestDynamoContentRepo_getByID_absentItem_returnsErrNotFound validates acceptance criterion 10:
// DynamoContentRepo.getByID (exercised via GetLesson) must return repo.ErrNotFound when
// the DynamoDB GetItem response contains an empty Item map (item not found in table).
func TestDynamoContentRepo_getByID_absentItem_returnsErrNotFound(t *testing.T) {
	stub := &stubDynamoDBAPI{
		// DynamoDB returns an empty Item when the key is not found.
		getItemOutput: &dynamodb.GetItemOutput{Item: map[string]types.AttributeValue{}},
	}
	r := repodynamo.NewDynamoContentRepo(stub, "Content")

	_, err := r.GetLesson(context.Background(), "lesson_does_not_exist")
	if err == nil {
		t.Fatal("expected error for absent item, got nil")
	}
	if !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("expected repo.ErrNotFound, got: %v", err)
	}
}

// TestDynamoContentRepo_getByID_nilItem_returnsErrNotFound validates that a nil Item
// (also returned by DynamoDB when an item is absent) is treated as not found.
func TestDynamoContentRepo_getByID_nilItem_returnsErrNotFound(t *testing.T) {
	stub := &stubDynamoDBAPI{
		getItemOutput: &dynamodb.GetItemOutput{Item: nil},
	}
	r := repodynamo.NewDynamoContentRepo(stub, "Content")

	_, err := r.GetProblem(context.Background(), "prob_does_not_exist")
	if err == nil {
		t.Fatal("expected error for nil item, got nil")
	}
	if !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("expected repo.ErrNotFound, got: %v", err)
	}
}

// TestDynamoContentRepo_getByID_dynamoError_propagatesError verifies that a DynamoDB
// SDK error (network failure, throttling, etc.) is surfaced as a wrapped error,
// not silently dropped or mapped to ErrNotFound.
func TestDynamoContentRepo_getByID_dynamoError_propagatesError(t *testing.T) {
	dynamoErr := errors.New("dynamodb: connection refused")
	stub := &stubDynamoDBAPI{
		getItemOutput: nil,
		getItemErr:    dynamoErr,
	}
	r := repodynamo.NewDynamoContentRepo(stub, "Content")

	_, err := r.GetLesson(context.Background(), "lesson_derivatives_intro")
	if err == nil {
		t.Fatal("expected error from DynamoDB failure, got nil")
	}
	if errors.Is(err, repo.ErrNotFound) {
		t.Error("DynamoDB network error should not be mapped to repo.ErrNotFound")
	}
}
