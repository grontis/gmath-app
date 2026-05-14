package dynamo

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/repo"
)

// DynamoSubmissionsRepo implements repo.SubmissionsRepo against a DynamoDB table.
//
// DynamoDB item structure:
//
//	PK "userId":     S = <userId>
//	SK "sk":         S = "<createdAt>#<submissionId>"
//	"submissionId":  S = <submissionId>   (for filtering in GetSubmission)
//	"problemId":     S = <problemId>
//	"verdict":       S = <verdict>
//	"score":         N = <score>
//	"document":      S = <full JSON of domain.Submission>  (avoids json.RawMessage issues with attributevalue)
type DynamoSubmissionsRepo struct {
	db        DynamoDBAPI
	tableName string
}

// NewDynamoSubmissionsRepo creates a new DynamoSubmissionsRepo targeting the given table.
func NewDynamoSubmissionsRepo(db DynamoDBAPI, tableName string) *DynamoSubmissionsRepo {
	return &DynamoSubmissionsRepo{db: db, tableName: tableName}
}

// CreateSubmission persists a new Submission record to DynamoDB.
// The full submission is stored as a JSON-encoded "document" attribute to avoid
// json.RawMessage serialization issues with the attributevalue package.
func (r *DynamoSubmissionsRepo) CreateSubmission(ctx context.Context, sub domain.Submission) error {
	docJSON, err := json.Marshal(sub)
	if err != nil {
		return fmt.Errorf("dynamo submissions: marshal submission: %w", err)
	}

	sk := sub.CreatedAt + "#" + sub.ID
	scoreStr := fmt.Sprintf("%g", sub.Score)

	item := map[string]types.AttributeValue{
		"userId":       &types.AttributeValueMemberS{Value: sub.UserID},
		"sk":           &types.AttributeValueMemberS{Value: sk},
		"submissionId": &types.AttributeValueMemberS{Value: sub.ID},
		"problemId":    &types.AttributeValueMemberS{Value: sub.ProblemID},
		"verdict":      &types.AttributeValueMemberS{Value: sub.Verdict},
		"score":        &types.AttributeValueMemberN{Value: scoreStr},
		"document":     &types.AttributeValueMemberS{Value: string(docJSON)},
	}

	_, err = r.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("dynamo submissions: put item: %w", err)
	}
	return nil
}

// UpdateSubmission fetches the current submission row, applies fn, and writes it back.
// This is a read-modify-write without optimistic locking — safe for Phase C because
// the transcription callback fires exactly once per submission.
// TODO: add condition expression for optimistic locking if needed.
func (r *DynamoSubmissionsRepo) UpdateSubmission(ctx context.Context, userID, submissionID string, fn func(*domain.Submission)) error {
	// 1. Load the current document.
	sub, err := r.GetSubmission(ctx, userID, submissionID)
	if err != nil {
		return fmt.Errorf("dynamo submissions: update: get current: %w", err)
	}

	// 2. Apply the mutator function.
	fn(sub)

	// 3. Re-marshal the full document.
	docJSON, err := json.Marshal(sub)
	if err != nil {
		return fmt.Errorf("dynamo submissions: update: marshal: %w", err)
	}

	// 4. UpdateItem to replace the document attribute.
	// The SK is reconstructed from the loaded sub (which has CreatedAt set).
	sk := sub.CreatedAt + "#" + sub.ID
	_, err = r.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"userId": &types.AttributeValueMemberS{Value: userID},
			"sk":     &types.AttributeValueMemberS{Value: sk},
		},
		UpdateExpression: aws.String("SET #doc = :doc"),
		ExpressionAttributeNames: map[string]string{
			"#doc": "document",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":doc": &types.AttributeValueMemberS{Value: string(docJSON)},
		},
	})
	if err != nil {
		return fmt.Errorf("dynamo submissions: update item: %w", err)
	}
	return nil
}

// GetSubmission retrieves a Submission by userID and submissionID.
// It queries on PK (userId) and filters by submissionId attribute.
// Returns repo.ErrNotFound if no matching item is found.
func (r *DynamoSubmissionsRepo) GetSubmission(ctx context.Context, userID, submissionID string) (*domain.Submission, error) {
	out, err := r.db.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("userId = :uid"),
		FilterExpression:       aws.String("submissionId = :sid"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":uid": &types.AttributeValueMemberS{Value: userID},
			":sid": &types.AttributeValueMemberS{Value: submissionID},
		},
		Limit: aws.Int32(1),
	})
	if err != nil {
		return nil, fmt.Errorf("dynamo submissions: query: %w", err)
	}
	if len(out.Items) == 0 {
		return nil, fmt.Errorf("submission %q: %w", submissionID, repo.ErrNotFound)
	}

	// The full submission is stored as a JSON string in the "document" attribute.
	docAttr, ok := out.Items[0]["document"]
	if !ok {
		return nil, fmt.Errorf("dynamo submissions: missing 'document' attribute for submission %q", submissionID)
	}
	docStr, ok := docAttr.(*types.AttributeValueMemberS)
	if !ok {
		return nil, fmt.Errorf("dynamo submissions: 'document' attribute is not a string for submission %q", submissionID)
	}

	var sub domain.Submission
	if err := json.Unmarshal([]byte(docStr.Value), &sub); err != nil {
		return nil, fmt.Errorf("dynamo submissions: unmarshal submission %q: %w", submissionID, err)
	}
	return &sub, nil
}
