package digitalkey

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"aegisdrive/aegistrust-gateway/internal/vehicle"
	protocol "aegisdrive/authorityprotocol"
)

var (
	ErrLeaseDenied   = errors.New("digitalkey: lease denied")
	ErrLeaseReplay   = errors.New("digitalkey: nonce/counter replay")
	ErrLeaseFrozen   = errors.New("digitalkey: lease frozen")
	ErrLeaseConflict = errors.New("digitalkey: receipt conflict")
)

type LeaseStatus string

const (
	LeaseActive   LeaseStatus = "ACTIVE"
	LeaseFrozen   LeaseStatus = "FROZEN"
	LeaseExpired  LeaseStatus = "EXPIRED"
	LeaseDisputed LeaseStatus = "DISPUTED"
)

type Lease struct {
	LeaseID     string      `json:"lease_id"`
	OperationID string      `json:"operation_id"`
	VehicleID   string      `json:"vehicle_id"`
	KeyID       string      `json:"key_id"`
	CounterFrom uint64      `json:"counter_from"`
	CounterTo   uint64      `json:"counter_to"`
	IssuedAt    int64       `json:"issued_at"`
	ExpiresAt   int64       `json:"expires_at"`
	Status      LeaseStatus `json:"status"`
}

type ReceiptStatus string

const (
	ReceiptLocal    ReceiptStatus = "LOCAL"
	ReceiptAcked    ReceiptStatus = "ACKED"
	ReceiptDisputed ReceiptStatus = "DISPUTED"
)

type Receipt struct {
	ReceiptID string        `json:"receipt_id"`
	LeaseID   string        `json:"lease_id"`
	Nonce     string        `json:"nonce"`
	Counter   uint64        `json:"counter"`
	Outcome   string        `json:"outcome"`
	Status    ReceiptStatus `json:"status"`
}

type UseRequest struct {
	LeaseID string `json:"lease_id"`
	Nonce   string `json:"nonce"`
	Counter uint64 `json:"counter"`
}

type State struct {
	Lease       Lease              `json:"lease"`
	NextCounter uint64             `json:"next_counter"`
	UsedNonces  []string           `json:"used_nonces"`
	Receipts    map[string]Receipt `json:"receipts"`
	UpdatedAt   int64              `json:"updated_at"`
}

type PermitConsumer interface {
	VerifyAndConsume(context.Context, protocol.SignedOperationEnvelope, protocol.AuthorityPermit) error
}

type Store interface {
	Load(context.Context, string) (State, error)
	Save(context.Context, State) error
}

type LeaseRechecker interface {
	Recheck(context.Context, Lease) error
}

type ReceiptSink interface {
	Reconcile(context.Context, Receipt) (ReceiptStatus, error)
}

type Manager struct {
	Authority PermitConsumer
	Recheck   LeaseRechecker
	Store     Store
	Lock      vehicle.LockAdapter
	Sink      ReceiptSink
	Now       func() time.Time
	mu        sync.Mutex
}

func (m *Manager) IssueOnlineLease(ctx context.Context, env protocol.SignedOperationEnvelope, permit protocol.AuthorityPermit, lease Lease) (State, error) {
	if m == nil || m.Authority == nil || m.Store == nil || m.Lock == nil {
		return State{}, errors.New("digitalkey: authority, store and lock adapter are required")
	}
	if err := validateLease(lease, m.now()); err != nil {
		return State{}, err
	}
	if lease.OperationID != env.OperationID || (permit.OperationID != "" && permit.OperationID != lease.OperationID) || (permit.VehicleID != "" && permit.VehicleID != lease.VehicleID) {
		return State{}, fmt.Errorf("%w: lease/permit binding mismatch", ErrLeaseDenied)
	}
	if err := m.Authority.VerifyAndConsume(ctx, env, permit); err != nil {
		return State{}, fmt.Errorf("%w: authority permit: %v", ErrLeaseDenied, err)
	}
	state := State{Lease: lease, NextCounter: lease.CounterFrom, Receipts: make(map[string]Receipt)}
	if err := m.save(ctx, state); err != nil {
		return State{}, err
	}
	return state, nil
}

func (m *Manager) Unlock(ctx context.Context, req UseRequest) (Receipt, error) {
	if m == nil || m.Store == nil || m.Lock == nil {
		return Receipt{}, errors.New("digitalkey: store and lock adapter are required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	state, err := m.Store.Load(ctx, req.LeaseID)
	if err != nil {
		return Receipt{}, fmt.Errorf("%w: lease not found: %v", ErrLeaseDenied, err)
	}
	if state.Lease.Status == LeaseFrozen {
		return Receipt{}, ErrLeaseFrozen
	}
	if state.Lease.Status == LeaseDisputed {
		return Receipt{}, ErrLeaseConflict
	}
	if m.now().Unix() >= state.Lease.ExpiresAt {
		state.Lease.Status = LeaseExpired
		_ = m.save(ctx, state)
		return Receipt{}, ErrLeaseDenied
	}
	if m.Recheck != nil {
		if err := m.Recheck.Recheck(ctx, state.Lease); err != nil {
			return Receipt{}, fmt.Errorf("%w: settlement recheck: %v", ErrLeaseDenied, err)
		}
	}
	if req.Nonce == "" || contains(state.UsedNonces, req.Nonce) || req.Counter != state.NextCounter || req.Counter < state.Lease.CounterFrom || req.Counter > state.Lease.CounterTo {
		return Receipt{}, ErrLeaseReplay
	}
	// Reserve the counter/nonce durably before touching the lock. A crash after
	// this checkpoint cannot reuse a slot on restart.
	state.UsedNonces = append(state.UsedNonces, req.Nonce)
	state.NextCounter++
	receipt := Receipt{ReceiptID: fmt.Sprintf("%s:%d", req.LeaseID, req.Counter), LeaseID: req.LeaseID, Nonce: req.Nonce, Counter: req.Counter, Outcome: "UNLOCK", Status: ReceiptLocal}
	if state.Receipts == nil {
		state.Receipts = make(map[string]Receipt)
	}
	state.Receipts[receipt.ReceiptID] = receipt
	if err := m.save(ctx, state); err != nil {
		return Receipt{}, err
	}
	if err := m.Lock.Unlock(ctx, state.Lease.VehicleID); err != nil {
		return receipt, fmt.Errorf("digitalkey: vehicle unlock: %w", err)
	}
	if m.Sink != nil {
		status, err := m.Sink.Reconcile(ctx, receipt)
		if err != nil {
			return receipt, fmt.Errorf("digitalkey: reconcile: %w", err)
		}
		if status == ReceiptDisputed {
			state.Lease.Status = LeaseDisputed
			receipt.Status = ReceiptDisputed
			state.Receipts[receipt.ReceiptID] = receipt
			_ = m.save(ctx, state)
			return receipt, ErrLeaseConflict
		}
		if status == ReceiptAcked {
			receipt.Status = ReceiptAcked
			state.Receipts[receipt.ReceiptID] = receipt
			if err := m.save(ctx, state); err != nil {
				return receipt, err
			}
		}
	}
	return receipt, nil
}

func (m *Manager) Freeze(ctx context.Context, leaseID string) error {
	if m == nil || m.Store == nil {
		return errors.New("digitalkey: store is required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	state, err := m.Store.Load(ctx, leaseID)
	if err != nil {
		return err
	}
	state.Lease.Status = LeaseFrozen
	return m.save(ctx, state)
}

func validateLease(lease Lease, now time.Time) error {
	if lease.LeaseID == "" || lease.OperationID == "" || lease.VehicleID == "" || lease.KeyID == "" || lease.Status != LeaseActive || lease.CounterTo < lease.CounterFrom || lease.ExpiresAt <= lease.IssuedAt || lease.ExpiresAt <= now.Unix() {
		return ErrLeaseDenied
	}
	if lease.ExpiresAt-lease.IssuedAt > int64((15 * time.Minute).Seconds()) {
		return errors.New("digitalkey: lease TTL exceeds 15m")
	}
	return nil
}

func (m *Manager) now() time.Time {
	if m.Now != nil {
		return m.Now().UTC()
	}
	return time.Now().UTC()
}
func (m *Manager) save(ctx context.Context, state State) error {
	state.UpdatedAt = m.now().Unix()
	return m.Store.Save(ctx, state)
}
func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

type MemoryStore struct {
	mu     sync.Mutex
	states map[string]State
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{states: make(map[string]State)} }
func (s *MemoryStore) Load(_ context.Context, id string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.states[id]
	if !ok {
		return State{}, os.ErrNotExist
	}
	return v, nil
}
func (s *MemoryStore) Save(_ context.Context, v State) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.states == nil {
		s.states = make(map[string]State)
	}
	s.states[v.Lease.LeaseID] = v
	return nil
}

type FileStore struct{ Dir string }

func (s FileStore) path(id string) string { return filepath.Join(s.Dir, id+".json") }
func (s FileStore) Load(_ context.Context, id string) (State, error) {
	b, err := os.ReadFile(s.path(id))
	if err != nil {
		return State{}, err
	}
	var v State
	if err := json.Unmarshal(b, &v); err != nil {
		return State{}, err
	}
	return v, nil
}
func (s FileStore) Save(_ context.Context, v State) error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := s.path(v.Lease.LeaseID) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path(v.Lease.LeaseID))
}
