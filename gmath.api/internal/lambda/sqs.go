package lambda

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/grontis/gmath-api/internal/domain"
)

// SQSSenderAPI is the narrow interface over the AWS SQS client used by SQSTranscriberEnqueuer.
// Declared as an interface so tests can inject a stub without the full AWS SDK.
type SQSSenderAPI interface {
	SendMessage(ctx context.Context, params *awssqs.SendMessageInput, optFns ...func(*awssqs.Options)) (*awssqs.SendMessageOutput, error)
}

// SQSTranscriberEnqueuer implements TranscriberEnqueuer via SQS.SendMessage.
type SQSTranscriberEnqueuer struct {
	client   SQSSenderAPI
	queueURL string
}

// NewSQSTranscriberEnqueuer creates a new SQSTranscriberEnqueuer that sends messages
// to the given SQS queue URL.
func NewSQSTranscriberEnqueuer(client SQSSenderAPI, queueURL string) *SQSTranscriberEnqueuer {
	return &SQSTranscriberEnqueuer{client: client, queueURL: queueURL}
}

// Enqueue marshals the TranscribeRequest to JSON and sends it as an SQS message.
// TODO: validate payload size < 256 KB before send if problem prompts grow large.
func (e *SQSTranscriberEnqueuer) Enqueue(ctx context.Context, req domain.TranscribeRequest) error {
	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("sqs enqueuer: marshal request: %w", err)
	}
	_, err = e.client.SendMessage(ctx, &awssqs.SendMessageInput{
		QueueUrl:    aws.String(e.queueURL),
		MessageBody: aws.String(string(body)),
	})
	if err != nil {
		return fmt.Errorf("sqs enqueuer: send message: %w", err)
	}
	return nil
}
