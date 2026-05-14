package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awsdynamo "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	awslambda "github.com/aws/aws-sdk-go-v2/service/lambda"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/go-chi/chi/v5"
	"github.com/grontis/gmath-api/internal/cache"
	appconfig "github.com/grontis/gmath-api/internal/config"
	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/handler"
	lambdaclient "github.com/grontis/gmath-api/internal/lambda"
	"github.com/grontis/gmath-api/internal/middleware"
	"github.com/grontis/gmath-api/internal/registry"
	"github.com/grontis/gmath-api/internal/repo"
	"github.com/grontis/gmath-api/internal/repo/dynamo"
	"github.com/grontis/gmath-api/internal/repo/inmem"
	"github.com/grontis/gmath-api/internal/s3presign"
	"github.com/grontis/gmath-api/internal/service"
)

func main() {
	// Structured JSON logging — CloudWatch-ready.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg := appconfig.Load()

	useInMem := os.Getenv("USE_INMEM") == "true"

	var (
		contentRepo    repo.ContentRepo
		subsRepo       repo.SubmissionsRepo
		progressRepo   repo.ProgressRepo
		graderClient   lambdaclient.GraderClient
		enqueuerClient lambdaclient.TranscriberEnqueuer
		s3Presigner    s3presign.S3Presigner
	)

	if useInMem {
		slog.Info("USE_INMEM=true: using in-memory repos and stub clients (local dev mode)")
		contentRepo = inmem.NewMemContentRepo()
		subsRepo = &memSubmissionsRepo{}
		progressRepo = &memProgressRepo{store: make(map[string]*domain.Progress)}
		graderClient = &stubGraderClient{}
		enqueuerClient = &stubTranscriberEnqueuer{}
		s3Presigner = &stubS3Presigner{}
	} else {
		// AWS SDK config — uses the default credential chain (env vars, ~/.aws, EC2 metadata).
		awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(),
			awsconfig.WithRegion(cfg.DynamoDBRegion),
		)
		if err != nil {
			slog.Error("failed to load AWS config", "err", err)
			os.Exit(1)
		}

		// AWS clients
		dynamoClient := awsdynamo.NewFromConfig(awsCfg)
		lambdaClient := awslambda.NewFromConfig(awsCfg)
		s3Client := awss3.NewFromConfig(awsCfg)
		sqsClient := awssqs.NewFromConfig(awsCfg)

		// Repos
		contentRepo = dynamo.NewDynamoContentRepo(dynamoClient, cfg.ContentTable)
		subsRepo = dynamo.NewDynamoSubmissionsRepo(dynamoClient, cfg.SubmissionsTable)
		progressRepo = dynamo.NewDynamoProgressRepo(dynamoClient, cfg.ProgressTable)

		// GraderClient
		if cfg.GraderLambdaName == "" {
			slog.Warn("GRADER_LAMBDA_NAME is not set — Lambda invoke calls will fail")
		}
		graderClient = lambdaclient.NewLambdaGraderClient(lambdaClient, cfg.GraderLambdaName)

		// SQS TranscriberEnqueuer
		if cfg.SQSQueueURL == "" {
			slog.Warn("SQS_QUEUE_URL is not set — image submission enqueuing will fail")
		}
		enqueuerClient = lambdaclient.NewSQSTranscriberEnqueuer(sqsClient, cfg.SQSQueueURL)

		// S3 Presigner
		if cfg.S3Bucket == "" {
			slog.Warn("S3_BUCKET is not set — upload URL generation will fail")
		}
		s3Presigner = s3presign.NewAWSS3Presigner(s3Client, cfg.S3Bucket)
	}

	// Startup warnings for internal secret.
	if cfg.InternalSecret == "" {
		slog.Warn("INTERNAL_SECRET is not set — /internal/ routes are unprotected")
	}

	// Cache (512 entries)
	gradeCache, err := cache.NewLRUCache(512)
	if err != nil {
		slog.Error("failed to create grade cache", "err", err)
		os.Exit(1)
	}

	// Connection registry — shared between SSE handler and callback handler.
	reg := registry.NewInMemRegistry()

	// Services
	contentSvc := service.NewContentService(contentRepo)
	submissionSvc := service.NewSubmissionService(
		contentRepo, subsRepo, graderClient, enqueuerClient,
		s3Presigner, reg, gradeCache, cfg.S3Bucket,
	)
	progressSvc := service.NewProgressService(progressRepo)

	// Handlers
	contentHandler := handler.NewContentHandler(contentSvc)
	submissionHandler := handler.NewSubmissionHandler(submissionSvc)
	progressHandler := handler.NewProgressHandler(progressSvc)
	imageHandler := handler.NewImageHandler(submissionSvc, reg)

	// Router — middleware order: Logger → CORS → (route-specific auth).
	// CORS must run before Auth so OPTIONS preflight returns 204 not 401.
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.CORS(cfg.AllowedOrigin))

	// Routes with user Auth middleware.
	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth)

		// Phase A routes
		r.Get("/lessons", contentHandler.ListLessons)
		r.Head("/lessons", contentHandler.ListLessons)
		r.Get("/lessons/{id}", contentHandler.GetLesson)
		r.Head("/lessons/{id}", contentHandler.GetLesson)
		r.Get("/problems/{id}", contentHandler.GetProblem)
		r.Head("/problems/{id}", contentHandler.GetProblem)

		// Phase B routes
		r.Post("/problems/{id}/submissions", submissionHandler.CreateSubmission)
		r.Get("/progress/{lessonId}", progressHandler.GetProgress)
		r.Put("/progress/{lessonId}", progressHandler.UpdateProgress)

		// Phase C: upload URL (requires authenticated user)
		r.Post("/problems/{id}/upload-url", imageHandler.GetUploadURL)
	})

	// SSE route — no Auth middleware; handler resolves userId from X-User-Id header
	// OR ?userId= query parameter (for native browser EventSource compatibility).
	r.Get("/problems/{id}/submissions/{sid}/events", imageHandler.SubmissionEvents)

	// Internal routes — InternalAuth only (no user Auth).
	r.Group(func(r chi.Router) {
		r.Use(middleware.InternalAuth(cfg.InternalSecret))
		r.Post("/internal/transcriptions/{id}/result", imageHandler.TranscriptionCallback)
	})

	slog.Info("starting server", "port", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		slog.Error("server error", "err", err)
	}
}

// stubGraderClient is the local dev stub grader.
// It always returns a "correct" verdict with score 1.0.
type stubGraderClient struct{}

func (s *stubGraderClient) Grade(_ context.Context, req domain.GradeRequest) (*domain.GradeResult, error) {
	summary := "stub: always correct (local dev mode)"
	graderUsed := "stub"
	return &domain.GradeResult{
		SubmissionID: req.SubmissionID,
		Verdict:      "correct",
		Score:        1.0,
		Feedback:     &domain.Feedback{Summary: summary},
		Diagnostics:  &domain.Diagnostics{GraderUsed: graderUsed},
	}, nil
}

// stubTranscriberEnqueuer is a no-op TranscriberEnqueuer for local dev.
type stubTranscriberEnqueuer struct{}

func (s *stubTranscriberEnqueuer) Enqueue(_ context.Context, req domain.TranscribeRequest) error {
	slog.Info("stub: TranscriberEnqueuer.Enqueue called (no-op in USE_INMEM mode)",
		"transcriptionId", req.TranscriptionID,
		"submissionId", req.SubmissionID)
	return nil
}

// stubS3Presigner returns a fixed fake HTTPS URL for local dev.
type stubS3Presigner struct{}

func (s *stubS3Presigner) PresignPutObject(_ context.Context, key string, _ time.Duration) (string, error) {
	return "https://stub.s3.example.com/" + key, nil
}

// memSubmissionsRepo is a no-op in-memory SubmissionsRepo for local dev mode.
type memSubmissionsRepo struct{}

func (r *memSubmissionsRepo) CreateSubmission(_ context.Context, _ domain.Submission) error {
	return nil
}

func (r *memSubmissionsRepo) GetSubmission(_ context.Context, _, submissionID string) (*domain.Submission, error) {
	return nil, repo.ErrNotFound
}

func (r *memSubmissionsRepo) UpdateSubmission(_ context.Context, _, _ string, _ func(*domain.Submission)) error {
	return nil
}

// memProgressRepo is a simple in-memory ProgressRepo for local dev mode.
type memProgressRepo struct {
	store map[string]*domain.Progress
}

func (r *memProgressRepo) GetProgress(_ context.Context, userID, lessonID string) (*domain.Progress, error) {
	key := userID + "/" + lessonID
	p, ok := r.store[key]
	if !ok {
		return nil, repo.ErrNotFound
	}
	return p, nil
}

func (r *memProgressRepo) UpsertProgress(_ context.Context, p domain.Progress) error {
	key := p.UserID + "/" + p.LessonID
	r.store[key] = &p
	return nil
}
