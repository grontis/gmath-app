package lambda

import (
	"context"
	"encoding/json"
	"fmt"

	awslambda "github.com/aws/aws-sdk-go-v2/service/lambda"
	awslambdatypes "github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"github.com/grontis/gmath-api/internal/domain"
)

// LambdaInvoker is the subset of the AWS Lambda client used by LambdaGraderClient.
// Declared as an interface so tests can inject a stub without the full AWS SDK.
type LambdaInvoker interface {
	Invoke(ctx context.Context, params *awslambda.InvokeInput, optFns ...func(*awslambda.Options)) (*awslambda.InvokeOutput, error)
}

// LambdaGraderClient is the AWS SDK implementation of GraderClient.
type LambdaGraderClient struct {
	client     LambdaInvoker
	lambdaName string
}

// NewLambdaGraderClient creates a new LambdaGraderClient backed by the given invoker.
func NewLambdaGraderClient(client LambdaInvoker, lambdaName string) *LambdaGraderClient {
	return &LambdaGraderClient{client: client, lambdaName: lambdaName}
}

// Grade invokes the grader-fast Lambda synchronously and returns the GradeResult.
// Returns an error if the Lambda fails to respond, returns a FunctionError,
// or if the GradeResult itself contains an error field.
func (c *LambdaGraderClient) Grade(ctx context.Context, req domain.GradeRequest) (*domain.GradeResult, error) {
	payload, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("grader: marshal request: %w", err)
	}

	resp, err := c.client.Invoke(ctx, &awslambda.InvokeInput{
		FunctionName:   &c.lambdaName,
		InvocationType: awslambdatypes.InvocationTypeRequestResponse,
		Payload:        payload,
	})
	if err != nil {
		return nil, fmt.Errorf("grader: lambda invoke: %w", err)
	}
	if resp.FunctionError != nil {
		return nil, fmt.Errorf("grader: function error: %s", *resp.FunctionError)
	}

	var result domain.GradeResult
	if err := json.Unmarshal(resp.Payload, &result); err != nil {
		return nil, fmt.Errorf("grader: decode response: %w", err)
	}
	if result.Error != nil {
		return nil, fmt.Errorf("grader: grader error: %s", *result.Error)
	}
	return &result, nil
}
