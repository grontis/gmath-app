package cache_test

import (
	"testing"

	"github.com/grontis/gmath-api/internal/cache"
	"github.com/grontis/gmath-api/internal/domain"
)

// --- MakeCacheKey tests ---

func TestMakeCacheKey_deterministicForSameInputs(t *testing.T) {
	answer := []byte(`{"type":"symbolic","expected":"3*x**2+2"}`)
	submission := []byte(`{"type":"symbolic","value":"3*x**2+2"}`)

	k1 := cache.MakeCacheKey(answer, submission)
	k2 := cache.MakeCacheKey(answer, submission)

	if k1 != k2 {
		t.Errorf("MakeCacheKey is not deterministic: %q != %q", k1, k2)
	}
}

func TestMakeCacheKey_differentForDifferentInputs(t *testing.T) {
	answer := []byte(`{"type":"symbolic","expected":"3*x**2+2"}`)
	submission1 := []byte(`{"type":"symbolic","value":"3*x**2+2"}`)
	submission2 := []byte(`{"type":"symbolic","value":"x**3+2*x"}`)

	k1 := cache.MakeCacheKey(answer, submission1)
	k2 := cache.MakeCacheKey(answer, submission2)

	if k1 == k2 {
		t.Errorf("MakeCacheKey returned same key for different submissions: %q", k1)
	}
}

func TestMakeCacheKey_differentAnswersDifferentKeys(t *testing.T) {
	answer1 := []byte(`{"type":"symbolic","expected":"3*x**2+2"}`)
	answer2 := []byte(`{"type":"numeric","expected":6}`)
	submission := []byte(`{"type":"symbolic","value":"3*x**2+2"}`)

	k1 := cache.MakeCacheKey(answer1, submission)
	k2 := cache.MakeCacheKey(answer2, submission)

	if k1 == k2 {
		t.Errorf("MakeCacheKey returned same key for different answers: %q", k1)
	}
}

func TestMakeCacheKey_returnsHexString(t *testing.T) {
	answer := []byte(`{"type":"symbolic"}`)
	submission := []byte(`{"type":"numeric"}`)

	key := cache.MakeCacheKey(answer, submission)
	if len(key) == 0 {
		t.Error("MakeCacheKey returned empty string")
	}
	// SHA256 hex is 64 chars
	if len(key) != 64 {
		t.Errorf("expected 64-char hex string, got %d chars: %q", len(key), key)
	}
	for _, c := range key {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Errorf("MakeCacheKey returned non-hex char %q in key %q", string(c), key)
			break
		}
	}
}

// --- LRUCache Get/Set tests ---

func TestLRUCache_setAndGet_returnsValue(t *testing.T) {
	c, err := cache.NewLRUCache(10)
	if err != nil {
		t.Fatalf("failed to create cache: %v", err)
	}

	result := &domain.GradeResult{Verdict: "correct", Score: 1.0}
	c.Set("key1", result)

	got, ok := c.Get("key1")
	if !ok {
		t.Fatal("expected cache hit, got miss")
	}
	if got.Verdict != "correct" {
		t.Errorf("expected verdict 'correct', got %q", got.Verdict)
	}
}

func TestLRUCache_getMissing_returnsFalse(t *testing.T) {
	c, err := cache.NewLRUCache(10)
	if err != nil {
		t.Fatalf("failed to create cache: %v", err)
	}

	_, ok := c.Get("nonexistent_key")
	if ok {
		t.Error("expected cache miss, got hit")
	}
}

func TestLRUCache_lruEviction_evictsOldestEntry(t *testing.T) {
	c, err := cache.NewLRUCache(2) // capacity of 2
	if err != nil {
		t.Fatalf("failed to create cache: %v", err)
	}

	r1 := &domain.GradeResult{Verdict: "correct", Score: 1.0}
	r2 := &domain.GradeResult{Verdict: "incorrect", Score: 0.0}
	r3 := &domain.GradeResult{Verdict: "partiallyCorrect", Score: 0.5}

	c.Set("key1", r1)
	c.Set("key2", r2)
	c.Set("key3", r3) // evicts key1 (LRU)

	_, ok := c.Get("key1")
	if ok {
		t.Error("expected key1 to be evicted, but it was still in cache")
	}

	_, ok = c.Get("key2")
	if !ok {
		t.Error("expected key2 to still be in cache")
	}
	_, ok = c.Get("key3")
	if !ok {
		t.Error("expected key3 to be in cache")
	}
}

func TestLRUCache_overwrite_updatesValue(t *testing.T) {
	c, err := cache.NewLRUCache(10)
	if err != nil {
		t.Fatalf("failed to create cache: %v", err)
	}

	r1 := &domain.GradeResult{Verdict: "incorrect", Score: 0.0}
	r2 := &domain.GradeResult{Verdict: "correct", Score: 1.0}

	c.Set("key1", r1)
	c.Set("key1", r2) // overwrite

	got, ok := c.Get("key1")
	if !ok {
		t.Fatal("expected cache hit after overwrite")
	}
	if got.Verdict != "correct" {
		t.Errorf("expected overwritten verdict 'correct', got %q", got.Verdict)
	}
}

func TestNewLRUCache_zeroCapacity_returnsError(t *testing.T) {
	_, err := cache.NewLRUCache(0)
	if err == nil {
		t.Error("expected error for zero capacity, got nil")
	}
}
