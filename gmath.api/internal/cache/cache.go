package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/grontis/gmath-api/internal/domain"
)

// GradeCache is a read/write cache for GradeResult values.
type GradeCache interface {
	Get(key string) (*domain.GradeResult, bool)
	Set(key string, result *domain.GradeResult)
}

// MakeCacheKey returns the sha256 hex of answerJSON + "|" + submissionJSON.
// Both inputs are the raw JSON bytes as they exist in the system —
// answer is the problem.Answer (json.RawMessage) and submission is the
// marshaled SubmissionInput — so the key is deterministic without re-encoding.
func MakeCacheKey(answerJSON []byte, submissionJSON []byte) string {
	h := sha256.New()
	h.Write(answerJSON)
	h.Write([]byte("|"))
	h.Write(submissionJSON)
	return hex.EncodeToString(h.Sum(nil))
}

// LRUCache is an in-memory LRU implementation of GradeCache.
type LRUCache struct {
	inner *lru.Cache[string, *domain.GradeResult]
}

// NewLRUCache creates an LRUCache with the given capacity.
// A capacity of 512 is recommended for Phase B.
func NewLRUCache(capacity int) (*LRUCache, error) {
	inner, err := lru.New[string, *domain.GradeResult](capacity)
	if err != nil {
		return nil, fmt.Errorf("cache: %w", err)
	}
	return &LRUCache{inner: inner}, nil
}

// Get retrieves a cached GradeResult by key. Returns false if not found.
func (c *LRUCache) Get(key string) (*domain.GradeResult, bool) {
	return c.inner.Get(key)
}

// Set stores a GradeResult in the cache under the given key.
func (c *LRUCache) Set(key string, result *domain.GradeResult) {
	c.inner.Add(key, result)
}
