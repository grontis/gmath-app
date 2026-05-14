package dynamo

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/repo"
)

// DynamoContentRepo implements repo.ContentRepo against a DynamoDB table.
type DynamoContentRepo struct {
	db        DynamoDBAPI
	tableName string
	gsiName   string // "byKindTopic"
}

// NewDynamoContentRepo creates a new DynamoContentRepo targeting the given table.
func NewDynamoContentRepo(db DynamoDBAPI, tableName string) *DynamoContentRepo {
	return &DynamoContentRepo{db: db, tableName: tableName, gsiName: "byKindTopic"}
}

// GetLesson retrieves a lesson by ID. Returns repo.ErrNotFound if absent.
func (r *DynamoContentRepo) GetLesson(ctx context.Context, id string) (*domain.Lesson, error) {
	item, err := r.getByID(ctx, id)
	if err != nil {
		return nil, err
	}
	var lesson domain.Lesson
	if err := unmarshalDocument(item, &lesson); err != nil {
		return nil, fmt.Errorf("dynamo content: decode lesson %q: %w", id, err)
	}
	return &lesson, nil
}

// GetProblem retrieves a problem by ID. Returns repo.ErrNotFound if absent.
func (r *DynamoContentRepo) GetProblem(ctx context.Context, id string) (*domain.Problem, error) {
	item, err := r.getByID(ctx, id)
	if err != nil {
		return nil, err
	}
	var problem domain.Problem
	if err := unmarshalDocument(item, &problem); err != nil {
		return nil, fmt.Errorf("dynamo content: decode problem %q: %w", id, err)
	}
	return &problem, nil
}

// ListLessons queries the byKindTopic GSI for all items with kind = "lesson".
// TODO Phase D: paginate — currently returns only the first page (up to 1 MB).
func (r *DynamoContentRepo) ListLessons(ctx context.Context) ([]domain.Lesson, error) {
	out, err := r.db.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String(r.gsiName),
		KeyConditionExpression: aws.String("#k = :kind"),
		ExpressionAttributeNames: map[string]string{
			"#k": "kind",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":kind": &types.AttributeValueMemberS{Value: "lesson"},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("dynamo content: list lessons: %w", err)
	}

	lessons := make([]domain.Lesson, 0, len(out.Items))
	for _, item := range out.Items {
		var l domain.Lesson
		if err := unmarshalDocument(item, &l); err != nil {
			return nil, fmt.Errorf("dynamo content: decode lesson in list: %w", err)
		}
		lessons = append(lessons, l)
	}
	return lessons, nil
}

// getByID performs a GetItem call and returns the raw attribute map.
// Returns repo.ErrNotFound if the item is absent.
func (r *DynamoContentRepo) getByID(ctx context.Context, id string) (map[string]types.AttributeValue, error) {
	out, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("dynamo content: get %q: %w", id, err)
	}
	if len(out.Item) == 0 {
		return nil, fmt.Errorf("content %q: %w", id, repo.ErrNotFound)
	}
	return out.Item, nil
}

// unmarshalDocument extracts the "document" attribute from a DynamoDB item,
// converts it to JSON, and unmarshals into dst.
func unmarshalDocument(item map[string]types.AttributeValue, dst any) error {
	var raw map[string]any
	if err := attributevalue.UnmarshalMap(item, &raw); err != nil {
		return fmt.Errorf("unmarshal item: %w", err)
	}
	doc, ok := raw["document"]
	if !ok {
		return fmt.Errorf("missing 'document' key")
	}
	b, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("marshal document: %w", err)
	}
	return json.Unmarshal(b, dst)
}
