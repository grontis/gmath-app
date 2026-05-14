// Package registry provides a thread-safe in-process connection registry for
// SSE (Server-Sent Events) connections waiting on transcription results.
package registry

import "sync"

// SSEEvent is a single server-sent event to deliver to a waiting SSE client.
type SSEEvent struct {
	Name string // "transcription_ready" | "error"
	Data string // JSON-encoded event data
}

// ConnectionRegistry maps a transcriptionID to a channel receiving SSEEvents.
// The SSE handler goroutine owns the channel; the callback handler looks it up
// and sends one event without blocking.
type ConnectionRegistry interface {
	Register(transcriptionID string, ch chan SSEEvent)
	Lookup(transcriptionID string) (chan SSEEvent, bool)
	Unregister(transcriptionID string)
}

// InMemRegistry is a mutex-protected in-memory ConnectionRegistry.
// Safe for concurrent use by the SSE handler goroutine and the callback handler goroutine.
type InMemRegistry struct {
	mu    sync.Mutex
	conns map[string]chan SSEEvent
}

// NewInMemRegistry creates a new empty InMemRegistry.
func NewInMemRegistry() *InMemRegistry {
	return &InMemRegistry{conns: make(map[string]chan SSEEvent)}
}

// Register associates a transcriptionID with the given channel.
// The caller (SSE handler) creates the channel and is responsible for draining it.
func (r *InMemRegistry) Register(transcriptionID string, ch chan SSEEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.conns[transcriptionID] = ch
}

// Lookup returns the channel associated with the given transcriptionID, if any.
func (r *InMemRegistry) Lookup(transcriptionID string) (chan SSEEvent, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ch, ok := r.conns[transcriptionID]
	return ch, ok
}

// Unregister removes the entry for the given transcriptionID.
// Safe to call after the channel has already been consumed or the client disconnected.
func (r *InMemRegistry) Unregister(transcriptionID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.conns, transcriptionID)
}
