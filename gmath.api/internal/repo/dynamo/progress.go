package dynamo

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/repo"
)

// DynamoProgressRepo implements repo.ProgressRepo against a DynamoDB table.
//
// DynamoDB item structure:
//
//	PK "userId":      S = <userId>
//	SK "lessonId":    S = <lessonId>
//	"status":         S = <status>
//	"lastScore":      N = <lastScore>
//	"completedAt":    S = <completedAt>  (omitted if empty)
type DynamoProgressRepo struct {
	db        DynamoDBAPI
	tableName string
}

// NewDynamoProgressRepo creates a new DynamoProgressRepo targeting the given table.
func NewDynamoProgressRepo(db DynamoDBAPI, tableName string) *DynamoProgressRepo {
	return &DynamoProgressRepo{db: db, tableName: tableName}
}

// GetProgress retrieves progress for a user/lesson pair.
// Returns repo.ErrNotFound if no record exists (first visit to a lesson).
func (r *DynamoProgressRepo) GetProgress(ctx context.Context, userID, lessonID string) (*domain.Progress, error) {
	out, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"userId":   &types.AttributeValueMemberS{Value: userID},
			"lessonId": &types.AttributeValueMemberS{Value: lessonID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("dynamo progress: get %q/%q: %w", userID, lessonID, err)
	}
	if len(out.Item) == 0 {
		return nil, fmt.Errorf("progress %q/%q: %w", userID, lessonID, repo.ErrNotFound)
	}

	var p domain.Progress
	if err := attributevalue.UnmarshalMap(out.Item, &p); err != nil {
		return nil, fmt.Errorf("dynamo progress: unmarshal %q/%q: %w", userID, lessonID, err)
	}
	return &p, nil
}

// UpsertProgress writes (or overwrites) a Progress record to DynamoDB.
func (r *DynamoProgressRepo) UpsertProgress(ctx context.Context, p domain.Progress) error {
	item, err := attributevalue.MarshalMap(p)
	if err != nil {
		return fmt.Errorf("dynamo progress: marshal %q/%q: %w", p.UserID, p.LessonID, err)
	}

	_, err = r.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("dynamo progress: put %q/%q: %w", p.UserID, p.LessonID, err)
	}
	return nil
}
