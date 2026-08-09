package evidence

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	ErrChainConflict   = errors.New("evidence: chain conflict")
	ErrReceiptInvalid  = errors.New("evidence: receipt invalid")
	ErrOutboxDuplicate = errors.New("evidence: outbox duplicate")
)

type Event struct {
	EventID     string `json:"event_id"`
	OperationID string `json:"operation_id"`
	Domain      string `json:"domain"`
	Kind        string `json:"kind"`
	PayloadHash string `json:"payload_hash"`
	PrevHash    string `json:"prev_hash"`
	EventHash   string `json:"event_hash"`
	CreatedAt   int64  `json:"created_at"`
}

type ChainState struct {
	Events []Event `json:"events"`
	Root   string  `json:"root"`
}
type ChainStore interface {
	Load(context.Context) (ChainState, error)
	Save(context.Context, ChainState) error
}

type Chain struct {
	Store ChainStore
	Now   func() time.Time
	mu    sync.Mutex
}

func (c *Chain) Append(ctx context.Context, operationID, domain, kind, payloadHash string) (Event, error) {
	if c == nil || c.Store == nil || operationID == "" || domain == "" || kind == "" || payloadHash == "" {
		return Event{}, errors.New("evidence: append context is required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.Store.Load(ctx)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Event{}, err
	}
	prev := s.Root
	if prev == "" {
		prev = "0x0"
	}
	now := time.Now().UTC()
	if c.Now != nil {
		now = c.Now().UTC()
	}
	e := Event{EventID: fmt.Sprintf("%s:%d", operationID, len(s.Events)+1), OperationID: operationID, Domain: domain, Kind: kind, PayloadHash: payloadHash, PrevHash: prev, CreatedAt: now.Unix()}
	e.EventHash = hashEvent(e)
	s.Events = append(s.Events, e)
	s.Root = e.EventHash
	if err := c.Store.Save(ctx, s); err != nil {
		return Event{}, err
	}
	return e, nil
}

func hashEvent(e Event) string {
	b, _ := json.Marshal(struct {
		ID, Op, Domain, Kind, Payload, Prev string
		At                                  int64
	}{e.EventID, e.OperationID, e.Domain, e.Kind, e.PayloadHash, e.PrevHash, e.CreatedAt})
	h := sha256.Sum256(append([]byte("AEGIS:EVIDENCE:v1\x00"), b...))
	return "0x" + hex.EncodeToString(h[:])
}
func (c *Chain) Root(ctx context.Context) (string, error) {
	s, err := c.Store.Load(ctx)
	return s.Root, err
}
func VerifyChain(s ChainState) error {
	prev := "0x0"
	for _, e := range s.Events {
		if e.PrevHash != prev || e.EventHash != hashEvent(e) {
			return ErrChainConflict
		}
		prev = e.EventHash
	}
	if s.Root != prev {
		return ErrChainConflict
	}
	return nil
}

type OutboxStatus string

const (
	Pending   OutboxStatus = "PENDING"
	Submitted OutboxStatus = "SUBMITTED"
	Acked     OutboxStatus = "ACKED"
	Failed    OutboxStatus = "FAILED"
)

type OutboxItem struct {
	Event     Event        `json:"event"`
	Status    OutboxStatus `json:"status"`
	Attempts  int          `json:"attempts"`
	LastError string       `json:"last_error,omitempty"`
}
type OutboxState struct {
	Items map[string]OutboxItem `json:"items"`
}
type OutboxStore interface {
	Load(context.Context) (OutboxState, error)
	Save(context.Context, OutboxState) error
}
type Ack struct {
	EventID   string
	ChainRoot string
	Status    string
	ReceiptID string
}
type Submitter interface {
	Submit(context.Context, OutboxItem) (Ack, error)
}

type Outbox struct {
	Chain *Chain
	Store OutboxStore
	mu    sync.Mutex
}

func (o *Outbox) Enqueue(ctx context.Context, e Event) error {
	if o == nil || o.Store == nil {
		return errors.New("evidence: outbox store is required")
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	s, err := o.Store.Load(ctx)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if s.Items == nil {
		s.Items = map[string]OutboxItem{}
	}
	if _, ok := s.Items[e.EventID]; ok {
		return nil
	}
	s.Items[e.EventID] = OutboxItem{Event: e, Status: Pending}
	return o.Store.Save(ctx, s)
}
func (o *Outbox) Flush(ctx context.Context, submit Submitter) error {
	if submit == nil {
		return errors.New("evidence: submitter is required")
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	s, err := o.Store.Load(ctx)
	if err != nil {
		return err
	}
	for id, item := range s.Items {
		if item.Status == Acked {
			continue
		}
		item.Attempts++
		item.Status = Submitted
		ack, err := submit.Submit(ctx, item)
		if err != nil {
			item.Status = Failed
			item.LastError = err.Error()
			s.Items[id] = item
			_ = o.Store.Save(ctx, s)
			return err
		}
		if err := VerifyAck(item.Event, ack); err != nil {
			item.Status = Failed
			item.LastError = err.Error()
			s.Items[id] = item
			_ = o.Store.Save(ctx, s)
			return err
		}
		item.Status = Acked
		s.Items[id] = item
	}
	return o.Store.Save(ctx, s)
}
func VerifyAck(e Event, ack Ack) error {
	if ack.EventID != e.EventID || ack.ChainRoot != e.EventHash || (ack.Status != "ANCHORED" && ack.Status != "SETTLED" && ack.Status != "TRANSITIONED") || ack.ReceiptID == "" {
		return ErrReceiptInvalid
	}
	return nil
}

type MemoryChainStore struct {
	mu    sync.Mutex
	Value ChainState
}

func NewMemoryChainStore() *MemoryChainStore { return &MemoryChainStore{} }
func (s *MemoryChainStore) Load(_ context.Context) (ChainState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Value, nil
}
func (s *MemoryChainStore) Save(_ context.Context, v ChainState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Value = v
	return nil
}

type MemoryOutboxStore struct {
	mu    sync.Mutex
	Value OutboxState
}

func NewMemoryOutboxStore() *MemoryOutboxStore { return &MemoryOutboxStore{} }
func (s *MemoryOutboxStore) Load(_ context.Context) (OutboxState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Value, nil
}
func (s *MemoryOutboxStore) Save(_ context.Context, v OutboxState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Value = v
	return nil
}

type FileChainStore struct{ Path string }

func (s FileChainStore) Load(_ context.Context) (ChainState, error) {
	b, err := os.ReadFile(s.Path)
	if err != nil {
		return ChainState{}, err
	}
	var v ChainState
	if err = json.Unmarshal(b, &v); err != nil {
		return ChainState{}, err
	}
	return v, nil
}
func (s FileChainStore) Save(_ context.Context, v ChainState) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := s.Path + ".tmp"
	if err = os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.Path)
}

type FileOutboxStore struct{ Path string }

func (s FileOutboxStore) Load(_ context.Context) (OutboxState, error) {
	b, err := os.ReadFile(s.Path)
	if err != nil {
		return OutboxState{}, err
	}
	var v OutboxState
	if err = json.Unmarshal(b, &v); err != nil {
		return OutboxState{}, err
	}
	return v, nil
}
func (s FileOutboxStore) Save(_ context.Context, v OutboxState) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := s.Path + ".tmp"
	if err = os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.Path)
}
