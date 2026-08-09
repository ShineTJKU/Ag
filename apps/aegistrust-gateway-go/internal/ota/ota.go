package ota

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"aegisdrive/aegistrust-gateway/internal/vehicle"
	protocol "aegisdrive/authorityprotocol"
)

var (
	ErrGateA       = errors.New("ota: gate A permit rejected")
	ErrGateB       = errors.New("ota: gate B accept recheck rejected")
	ErrGateC       = errors.New("ota: gate C irreversible recheck rejected")
	ErrManifest    = errors.New("ota: manifest invalid")
	ErrChunk       = errors.New("ota: chunk invalid")
	ErrAttestation = errors.New("ota: attestation invalid")
)

type Chunk struct {
	Index      int    `json:"index"`
	Nonce      []byte `json:"nonce"`
	Ciphertext []byte `json:"ciphertext"`
	PlainHash  string `json:"plain_hash"`
}

type Manifest struct {
	ReleaseID    string  `json:"release_id"`
	Version      string  `json:"version"`
	ChunkSize    int     `json:"chunk_size"`
	ChunkCount   int     `json:"chunk_count"`
	PayloadHash  string  `json:"payload_hash"`
	ManifestHash string  `json:"manifest_hash"`
	Chunks       []Chunk `json:"chunks"`
}

type Stage string

const (
	StageReceived  Stage = "RECEIVED"
	StageAccepted  Stage = "ACCEPTED"
	StageWriting   Stage = "WRITING"
	StageActivated Stage = "ACTIVATED"
	StageComplete  Stage = "COMPLETE"
)

type State struct {
	OperationID       string       `json:"operation_id"`
	ReleaseID         string       `json:"release_id"`
	Stage             Stage        `json:"stage"`
	TargetSlot        vehicle.Slot `json:"target_slot"`
	Written           []int        `json:"written"`
	FirstIrreversible bool         `json:"first_irreversible"`
	PayloadHash       string       `json:"payload_hash"`
	UpdatedAt         int64        `json:"updated_at"`
}

type PermitConsumer interface {
	VerifyAndConsume(context.Context, protocol.SignedOperationEnvelope, protocol.AuthorityPermit) error
}

type RecheckPhase string

const (
	PhaseAccept RecheckPhase = "ACCEPT"
	PhaseCommit RecheckPhase = "COMMIT"
)

type Rechecker interface {
	Recheck(context.Context, protocol.AuthorityPermit, RecheckPhase) error
}

type Store interface {
	Load(context.Context, string) (State, error)
	Save(context.Context, State) error
}

type Engine struct {
	Permit  PermitConsumer
	Recheck Rechecker
	Vehicle vehicle.Adapter
	Store   Store
	Now     func() time.Time
	mu      sync.Mutex
}

func (e *Engine) Install(ctx context.Context, env protocol.SignedOperationEnvelope, permit protocol.AuthorityPermit, manifest Manifest, cek []byte, chunks []Chunk) (State, error) {
	if e == nil || e.Permit == nil || e.Recheck == nil || e.Vehicle == nil || e.Store == nil {
		return State{}, errors.New("ota: permit, rechecker, vehicle and durable store are required")
	}
	if err := validateManifest(manifest, chunks); err != nil {
		return State{}, err
	}
	if len(cek) != 16 && len(cek) != 24 && len(cek) != 32 {
		return State{}, errors.New("ota: AES-CEK must be 128, 192 or 256 bits")
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	state, err := e.Store.Load(ctx, env.OperationID)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return State{}, fmt.Errorf("ota: load state: %w", err)
	}
	if state.Stage == StageComplete {
		return state, nil
	}
	if state.OperationID == "" {
		if err := e.Permit.VerifyAndConsume(ctx, env, permit); err != nil {
			return State{}, fmt.Errorf("%w: %v", ErrGateA, err)
		}
		target, err := e.Vehicle.CurrentSlot(ctx)
		if err != nil {
			return State{}, fmt.Errorf("ota: current slot: %w", err)
		}
		state = State{OperationID: env.OperationID, ReleaseID: manifest.ReleaseID, Stage: StageReceived, TargetSlot: target.Other(), PayloadHash: manifest.PayloadHash}
		if err := e.Store.Save(ctx, e.stamp(state)); err != nil {
			return State{}, fmt.Errorf("ota: persist gate A: %w", err)
		}
	}
	if state.ReleaseID != manifest.ReleaseID || state.PayloadHash != manifest.PayloadHash {
		return State{}, errors.New("ota: resume binding mismatch")
	}
	if state.Stage == StageReceived {
		if err := e.Recheck.Recheck(ctx, permit, PhaseAccept); err != nil {
			return State{}, fmt.Errorf("%w: %v", ErrGateB, err)
		}
		if err := e.Vehicle.Prepare(ctx, state.TargetSlot, manifest.ReleaseID); err != nil {
			return State{}, fmt.Errorf("ota: prepare slot: %w", err)
		}
		state.Stage = StageAccepted
		if err := e.Store.Save(ctx, e.stamp(state)); err != nil {
			return State{}, fmt.Errorf("ota: persist gate B: %w", err)
		}
	}
	// Validate every authenticated chunk and the aggregate payload before any
	// irreversible slot write. A bad later chunk must not leave a half-installed
	// image in the inactive partition.
	if err := verifyPayload(manifest, chunks, cek); err != nil {
		return State{}, err
	}
	gcm, err := newGCM(cek)
	if err != nil {
		return State{}, err
	}
	written := make(map[int]bool, len(state.Written))
	for _, idx := range state.Written {
		written[idx] = true
	}
	for _, chunk := range chunks {
		if written[chunk.Index] {
			continue
		}
		// Gate C is immediately before the first irreversible write and is
		// repeated for every resumed write after a crash.
		if err := e.Recheck.Recheck(ctx, permit, PhaseCommit); err != nil {
			return State{}, fmt.Errorf("%w: %v", ErrGateC, err)
		}
		state.FirstIrreversible = true
		state.Stage = StageWriting
		if err := e.Store.Save(ctx, e.stamp(state)); err != nil {
			return State{}, fmt.Errorf("ota: persist gate C: %w", err)
		}
		plain, err := gcm.Open(nil, chunk.Nonce, chunk.Ciphertext, []byte(fmt.Sprintf("%s:%d", manifest.ReleaseID, chunk.Index)))
		if err != nil {
			return State{}, fmt.Errorf("%w: AES-GCM chunk %d: %v", ErrChunk, chunk.Index, err)
		}
		if digestBytes(plain) != chunk.PlainHash {
			return State{}, fmt.Errorf("%w: hash mismatch for chunk %d", ErrChunk, chunk.Index)
		}
		if err := e.Vehicle.WriteChunk(ctx, state.TargetSlot, chunk.Index, plain); err != nil {
			return State{}, fmt.Errorf("ota: write chunk %d: %w", chunk.Index, err)
		}
		state.Written = append(state.Written, chunk.Index)
		sort.Ints(state.Written)
		if err := e.Store.Save(ctx, e.stamp(state)); err != nil {
			return State{}, fmt.Errorf("ota: persist chunk %d: %w", chunk.Index, err)
		}
		written[chunk.Index] = true
	}
	if err := e.Vehicle.Activate(ctx, state.TargetSlot, manifest.PayloadHash); err != nil {
		return State{}, fmt.Errorf("ota: activate slot: %w", err)
	}
	state.Stage = StageActivated
	if err := e.Store.Save(ctx, e.stamp(state)); err != nil {
		return State{}, fmt.Errorf("ota: persist activation: %w", err)
	}
	att, err := e.Vehicle.Attest(ctx, state.TargetSlot, manifest.PayloadHash)
	if err != nil {
		return State{}, fmt.Errorf("%w: %v", ErrAttestation, err)
	}
	if !att.Verified || att.Slot != state.TargetSlot || att.PayloadHash != manifest.PayloadHash {
		return State{}, fmt.Errorf("%w: device=%s slot=%s hash=%s", ErrAttestation, att.DeviceID, att.Slot, att.PayloadHash)
	}
	state.Stage = StageComplete
	if err := e.Store.Save(ctx, e.stamp(state)); err != nil {
		return State{}, fmt.Errorf("ota: persist completion: %w", err)
	}
	return state, nil
}

func newGCM(cek []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, fmt.Errorf("ota: AES-CEK: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("ota: AES-GCM: %w", err)
	}
	return gcm, nil
}

func validateManifest(m Manifest, chunks []Chunk) error {
	if m.ReleaseID == "" || m.Version == "" || m.ChunkSize <= 0 || m.ChunkCount <= 0 || m.PayloadHash == "" || m.ManifestHash == "" {
		return ErrManifest
	}
	if len(chunks) != m.ChunkCount || len(m.Chunks) != m.ChunkCount {
		return fmt.Errorf("%w: chunk count", ErrManifest)
	}
	if manifestDigest(m) != m.ManifestHash {
		return fmt.Errorf("%w: manifest hash", ErrManifest)
	}
	seen := make(map[int]bool, m.ChunkCount)
	expected := make(map[int]Chunk, len(m.Chunks))
	for _, c := range m.Chunks {
		expected[c.Index] = c
	}
	for _, c := range chunks {
		if c.Index < 0 || c.Index >= m.ChunkCount || seen[c.Index] || len(c.Nonce) != 12 || c.PlainHash == "" {
			return fmt.Errorf("%w: chunk metadata", ErrChunk)
		}
		want, ok := expected[c.Index]
		if !ok || !bytes.Equal(want.Nonce, c.Nonce) || !bytes.Equal(want.Ciphertext, c.Ciphertext) || want.PlainHash != c.PlainHash {
			return fmt.Errorf("%w: manifest/source chunk mismatch", ErrChunk)
		}
		seen[c.Index] = true
	}
	return nil
}

func verifyPayload(m Manifest, chunks []Chunk, cek []byte) error {
	gcm, err := newGCM(cek)
	if err != nil {
		return err
	}
	ordered := append([]Chunk(nil), chunks...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Index < ordered[j].Index })
	h := sha256.New()
	for _, c := range ordered {
		plain, err := gcm.Open(nil, c.Nonce, c.Ciphertext, []byte(fmt.Sprintf("%s:%d", m.ReleaseID, c.Index)))
		if err != nil {
			return fmt.Errorf("%w: final AES-GCM: %v", ErrChunk, err)
		}
		h.Write(plain)
	}
	if "0x"+hex.EncodeToString(h.Sum(nil)) != m.PayloadHash {
		return fmt.Errorf("%w: payload hash", ErrChunk)
	}
	return nil
}

func digestBytes(value []byte) string {
	h := sha256.Sum256(value)
	return "0x" + hex.EncodeToString(h[:])
}

func manifestDigest(m Manifest) string {
	clone := m
	clone.ManifestHash = ""
	clone.Chunks = append([]Chunk(nil), m.Chunks...)
	b, _ := json.Marshal(clone)
	return digestBytes(b)
}

func (e *Engine) stamp(s State) State {
	now := time.Now().UTC()
	if e.Now != nil {
		now = e.Now().UTC()
	}
	s.UpdatedAt = now.Unix()
	return s
}

type MemoryStore struct {
	mu    sync.Mutex
	state map[string]State
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{state: make(map[string]State)} }
func (s *MemoryStore) Load(_ context.Context, id string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.state[id]
	if !ok {
		return State{}, os.ErrNotExist
	}
	return v, nil
}
func (s *MemoryStore) Save(_ context.Context, value State) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == nil {
		s.state = make(map[string]State)
	}
	s.state[value.OperationID] = value
	return nil
}

// FileStore uses a temp-file + rename commit so a power loss cannot produce a
// partially written progress record.
type FileStore struct{ Dir string }

func (s FileStore) path(id string) string { return filepath.Join(s.Dir, id+".json") }
func (s FileStore) Load(_ context.Context, id string) (State, error) {
	b, err := os.ReadFile(s.path(id))
	if err != nil {
		return State{}, err
	}
	var state State
	if err := json.Unmarshal(b, &state); err != nil {
		return State{}, err
	}
	return state, nil
}
func (s FileStore) Save(_ context.Context, state State) error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(state)
	if err != nil {
		return err
	}
	tmp := s.path(state.OperationID) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path(state.OperationID))
}
