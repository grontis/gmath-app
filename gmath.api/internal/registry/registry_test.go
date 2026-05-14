package registry_test

import (
	"sync"
	"testing"

	"github.com/grontis/gmath-api/internal/registry"
)

func TestRegisterLookup_found(t *testing.T) {
	r := registry.NewInMemRegistry()
	ch := make(chan registry.SSEEvent, 1)

	r.Register("txn_001", ch)

	got, ok := r.Lookup("txn_001")
	if !ok {
		t.Fatal("expected Lookup to return true after Register")
	}
	if got != ch {
		t.Error("expected Lookup to return the same channel that was registered")
	}
}

func TestLookup_notFound(t *testing.T) {
	r := registry.NewInMemRegistry()

	_, ok := r.Lookup("txn_missing")
	if ok {
		t.Fatal("expected Lookup to return false for unregistered id")
	}
}

func TestUnregister_removesEntry(t *testing.T) {
	r := registry.NewInMemRegistry()
	ch := make(chan registry.SSEEvent, 1)

	r.Register("txn_002", ch)
	r.Unregister("txn_002")

	_, ok := r.Lookup("txn_002")
	if ok {
		t.Fatal("expected Lookup to return false after Unregister")
	}
}

func TestUnregister_idempotent(t *testing.T) {
	r := registry.NewInMemRegistry()
	// Unregistering an id that was never registered should not panic.
	r.Unregister("txn_never_existed")
}

// TestConcurrentRegisterUnregister verifies that concurrent Register and Unregister
// calls on the same registry do not produce data races.
// Run with: go test -race ./internal/registry/...
func TestConcurrentRegisterUnregister(t *testing.T) {
	r := registry.NewInMemRegistry()
	const goroutines = 100

	var wg sync.WaitGroup
	wg.Add(goroutines * 2)

	for i := 0; i < goroutines; i++ {
		id := "txn_concurrent"
		ch := make(chan registry.SSEEvent, 1)

		go func() {
			defer wg.Done()
			r.Register(id, ch)
		}()

		go func() {
			defer wg.Done()
			r.Unregister(id)
		}()
	}

	wg.Wait()
}

// TestConcurrentRegisterLookup verifies that concurrent Register and Lookup calls
// on different IDs do not produce data races.
func TestConcurrentRegisterLookup(t *testing.T) {
	r := registry.NewInMemRegistry()
	const goroutines = 50

	var wg sync.WaitGroup
	wg.Add(goroutines * 2)

	for i := 0; i < goroutines; i++ {
		ch := make(chan registry.SSEEvent, 1)
		id := "txn_lookup"

		go func() {
			defer wg.Done()
			r.Register(id, ch)
		}()

		go func() {
			defer wg.Done()
			r.Lookup(id)
		}()
	}

	wg.Wait()
}
