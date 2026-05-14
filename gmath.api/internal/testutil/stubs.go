// Package testutil provides shared test stubs for Phase B+C unit tests.
// Exported so both service and handler test packages can import them.
package testutil

import (
	"context"
	"sync"
	"time"

	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/registry"
	"github.com/grontis/gmath-api/internal/repo"
)

// StubGraderClient implements lambda.GraderClient.
// Configure Result and Err before use.
type StubGraderClient struct {
	Result    *domain.GradeResult
	Err       error
	CallCount int
}

func (s *StubGraderClient) Grade(_ context.Context, _ domain.GradeRequest) (*domain.GradeResult, error) {
	s.CallCount++
	return s.Result, s.Err
}

// StubGradeCache implements cache.GradeCache.
// Always misses unless entries are pre-seeded via Set or Seeds.
type StubGradeCache struct {
	store map[string]*domain.GradeResult
}

func NewStubGradeCache() *StubGradeCache {
	return &StubGradeCache{store: make(map[string]*domain.GradeResult)}
}

func (c *StubGradeCache) Get(key string) (*domain.GradeResult, bool) {
	r, ok := c.store[key]
	return r, ok
}

func (c *StubGradeCache) Set(key string, r *domain.GradeResult) {
	if c.store == nil {
		c.store = make(map[string]*domain.GradeResult)
	}
	c.store[key] = r
}

// Seed pre-populates a cache entry directly (for testing cache-hit paths).
func (c *StubGradeCache) Seed(key string, r *domain.GradeResult) {
	c.Set(key, r)
}

// StubSubmissionsRepo implements repo.SubmissionsRepo.
// Created tracks all submissions written via CreateSubmission.
type StubSubmissionsRepo struct {
	Created   []domain.Submission
	CreateErr error // if non-nil, CreateSubmission returns this error
	GetErr    error
	GetResult *domain.Submission
	UpdateErr error // if non-nil, UpdateSubmission returns this error
}

func (r *StubSubmissionsRepo) CreateSubmission(_ context.Context, s domain.Submission) error {
	if r.CreateErr != nil {
		return r.CreateErr
	}
	r.Created = append(r.Created, s)
	return nil
}

func (r *StubSubmissionsRepo) GetSubmission(_ context.Context, _, _ string) (*domain.Submission, error) {
	if r.GetErr != nil {
		return nil, r.GetErr
	}
	if r.GetResult != nil {
		return r.GetResult, nil
	}
	return nil, repo.ErrNotFound
}

// UpdateSubmission applies fn to GetResult (if set) and returns UpdateErr.
func (r *StubSubmissionsRepo) UpdateSubmission(_ context.Context, _, _ string, fn func(*domain.Submission)) error {
	if r.UpdateErr != nil {
		return r.UpdateErr
	}
	if r.GetResult != nil {
		fn(r.GetResult)
	}
	return nil
}

// StubTranscriberEnqueuer implements lambda.TranscriberEnqueuer.
// Configure Err before use to simulate enqueue failures.
type StubTranscriberEnqueuer struct {
	Enqueued []domain.TranscribeRequest
	Err      error
}

func (s *StubTranscriberEnqueuer) Enqueue(_ context.Context, req domain.TranscribeRequest) error {
	if s.Err != nil {
		return s.Err
	}
	s.Enqueued = append(s.Enqueued, req)
	return nil
}

// StubS3Presigner implements s3presign.S3Presigner.
// Configure URL and Err before use.
type StubS3Presigner struct {
	URL string
	Err error
}

func (s *StubS3Presigner) PresignPutObject(_ context.Context, _ string, _ time.Duration) (string, error) {
	if s.Err != nil {
		return "", s.Err
	}
	if s.URL == "" {
		return "https://stub.s3.example.com/uploads/stub.jpg", nil
	}
	return s.URL, nil
}

// StubRegistry implements registry.ConnectionRegistry for tests.
// Thread-safe: SSE handler tests spawn goroutines that call Lookup concurrently
// with the handler calling Register.
type StubRegistry struct {
	mu       sync.Mutex
	Channels map[string]chan registry.SSEEvent
}

// NewStubRegistry creates a new StubRegistry.
func NewStubRegistry() *StubRegistry {
	return &StubRegistry{Channels: make(map[string]chan registry.SSEEvent)}
}

func (r *StubRegistry) Register(id string, ch chan registry.SSEEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Channels[id] = ch
}

func (r *StubRegistry) Lookup(id string) (chan registry.SSEEvent, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ch, ok := r.Channels[id]
	return ch, ok
}

func (r *StubRegistry) Unregister(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.Channels, id)
}

// StubProgressRepo implements repo.ProgressRepo.
// Pre-seed via store map or use UpsertProgress to write entries.
type StubProgressRepo struct {
	store map[string]*domain.Progress
}

func NewStubProgressRepo() *StubProgressRepo {
	return &StubProgressRepo{store: make(map[string]*domain.Progress)}
}

func (r *StubProgressRepo) GetProgress(_ context.Context, userID, lessonID string) (*domain.Progress, error) {
	key := userID + "/" + lessonID
	p, ok := r.store[key]
	if !ok {
		return nil, repo.ErrNotFound
	}
	return p, nil
}

func (r *StubProgressRepo) UpsertProgress(_ context.Context, p domain.Progress) error {
	key := p.UserID + "/" + p.LessonID
	r.store[key] = &p
	return nil
}

// Seed pre-populates a progress entry for testing GetProgress.
func (r *StubProgressRepo) Seed(p domain.Progress) {
	key := p.UserID + "/" + p.LessonID
	r.store[key] = &p
}
