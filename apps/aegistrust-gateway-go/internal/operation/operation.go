package operation

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"

	"aegisdrive/aegistrust-gateway/internal/evidence"
)

var (
	ErrReceiptState   = errors.New("operation: receipt state transition invalid")
	ErrWrongOperation = errors.New("operation: receipt operation mismatch")
)

type State string

const (
	StateReceived     State = "RECEIVED"
	StateAnchored     State = "ANCHORED"
	StateSettled      State = "SETTLED"
	StateTransitioned State = "TRANSITIONED"
)

type Record struct {
	OperationID       string `json:"operation_id"`
	Domain            string `json:"domain"`
	State             State  `json:"state"`
	ChainRoot         string `json:"chain_root"`
	LastEventID       string `json:"last_event_id"`
	SettlementID      string `json:"settlement_id,omitempty"`
	NextAuthorization int64  `json:"next_authorization"`
}
type Store interface {
	Load(context.Context, string) (Record, error)
	Save(context.Context, Record) error
}

type Manager struct {
	Store Store
	mu    sync.Mutex
}

func (m *Manager) Ensure(ctx context.Context, operationID, domain string) (Record, error) {
	if m == nil || m.Store == nil {
		return Record{}, errors.New("operation: store is required")
	}
	if operationID == "" || domain == "" {
		return Record{}, errors.New("operation: id/domain required")
	}
	r, err := m.Store.Load(ctx, operationID)
	if err == nil {
		return r, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return Record{}, err
	}
	r = Record{OperationID: operationID, Domain: domain, State: StateReceived}
	if err := m.Store.Save(ctx, r); err != nil {
		return Record{}, err
	}
	return r, nil
}

func (m *Manager) ApplyReceipt(ctx context.Context, event evidence.Event, ack evidence.Ack) (Record, error) {
	if m == nil || m.Store == nil {
		return Record{}, errors.New("operation: store is required")
	}
	if event.OperationID == "" {
		return Record{}, ErrWrongOperation
	}
	if err := evidence.VerifyAck(event, ack); err != nil {
		return Record{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	r, err := m.Store.Load(ctx, event.OperationID)
	if err != nil {
		return Record{}, err
	}
	if r.OperationID != event.OperationID {
		return Record{}, ErrWrongOperation
	}
	if r.LastEventID == event.EventID {
		return r, nil
	}
	next := r.State
	switch ack.Status {
	case "ANCHORED":
		if r.State != StateReceived && r.State != StateAnchored {
			return Record{}, ErrReceiptState
		}
		next = StateAnchored
	case "SETTLED":
		if r.State != StateAnchored && r.State != StateSettled {
			return Record{}, ErrReceiptState
		}
		next = StateSettled
		r.SettlementID = ack.ReceiptID
	case "TRANSITIONED":
		if r.State != StateSettled && r.State != StateTransitioned {
			return Record{}, ErrReceiptState
		}
		next = StateTransitioned
		r.NextAuthorization++
	default:
		return Record{}, ErrReceiptState
	}
	r.State = next
	r.ChainRoot = ack.ChainRoot
	r.LastEventID = event.EventID
	if err := m.Store.Save(ctx, r); err != nil {
		return Record{}, err
	}
	return r, nil
}

type MemoryStore struct {
	mu      sync.Mutex
	Records map[string]Record
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{Records: map[string]Record{}} }
func (s *MemoryStore) Load(_ context.Context, id string) (Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.Records[id]
	if !ok {
		return Record{}, os.ErrNotExist
	}
	return v, nil
}
func (s *MemoryStore) Save(_ context.Context, v Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Records == nil {
		s.Records = map[string]Record{}
	}
	s.Records[v.OperationID] = v
	return nil
}

func (r Record) Validate() error {
	if r.OperationID == "" || r.Domain == "" || r.State == "" {
		return fmt.Errorf("operation: invalid record")
	}
	return nil
}
