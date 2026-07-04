package bus

import (
	"context"
	"sync"
)

type Message map[string]string

type MessageBus interface {
	Publish(ctx context.Context, stream string, message Message) (string, error)
	Ping(ctx context.Context) error
	Close() error
}

type MemoryBus struct {
	mu      sync.Mutex
	streams map[string][]Message
}

func NewMemoryBus() *MemoryBus {
	return &MemoryBus{streams: make(map[string][]Message)}
}

func (m *MemoryBus) Publish(_ context.Context, stream string, message Message) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.streams[stream] = append(m.streams[stream], message)
	return stream + "-memory-id", nil
}

func (m *MemoryBus) Ping(context.Context) error {
	return nil
}

func (m *MemoryBus) Close() error {
	return nil
}

func (m *MemoryBus) StreamLen(stream string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.streams[stream])
}
