package lambda

import (
	"context"

	"github.com/grontis/gmath-api/internal/domain"
)

// GraderClient invokes the grader-fast Lambda synchronously.
type GraderClient interface {
	Grade(ctx context.Context, req domain.GradeRequest) (*domain.GradeResult, error)
}

// TranscriberEnqueuer enqueues an image transcription job on SQS.
type TranscriberEnqueuer interface {
	Enqueue(ctx context.Context, req domain.TranscribeRequest) error
}
