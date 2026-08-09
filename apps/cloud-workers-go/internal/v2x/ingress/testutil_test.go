package ingress

import (
	"context"
	"errors"
	"sync"
)

var errStub = errors.New("stub error")

// recordingPublisher is a Publisher double that captures every Publish call,
// so tests can assert the exact canonical wire shape without a Redis server.
type recordingPublisher struct {
	mu      sync.Mutex
	calls   []publishCall
	failErr error
}

type publishCall struct {
	stream string
	fields map[string]string
}

func (r *recordingPublisher) Publish(_ context.Context, stream string, fields map[string]string) (string, error) {
	if r.failErr != nil {
		return "", r.failErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, publishCall{stream: stream, fields: fields})
	return "stream-id", nil
}

func (r *recordingPublisher) len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.calls)
}

func (r *recordingPublisher) first() publishCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.calls) == 0 {
		return publishCall{}
	}
	return r.calls[0]
}

func (r *recordingPublisher) all() []publishCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]publishCall, len(r.calls))
	copy(out, r.calls)
	return out
}

// recordingPort is a V2XIngressPort double that captures normalized messages
// handed to it, so adapter tests can assert normalization without relying on
// the publisher path.
type recordingPort struct {
	mu   sync.Mutex
	msgs []*V2XMessage
	err  error
}

func (r *recordingPort) Ingest(_ context.Context, m *V2XMessage) error {
	if r.err != nil {
		return r.err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.msgs = append(r.msgs, m)
	return nil
}

func (r *recordingPort) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.msgs)
}
