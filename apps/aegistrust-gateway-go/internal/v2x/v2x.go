package v2x

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

var (
	ErrAllocationStale   = errors.New("v2x: allocation stale")
	ErrObservationDenied = errors.New("v2x: observation denied")
	ErrCounterReplay     = errors.New("v2x: observation counter replay")
	ErrQuorum            = errors.New("v2x: candidate quorum not reached")
)

type Allocation struct {
	AllocationID   string `json:"allocation_id"`
	PseudonymEpoch int64  `json:"pseudonym_epoch"`
	IssuedAt       int64  `json:"issued_at"`
	ExpiresAt      int64  `json:"expires_at"`
}

type Location struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type Observation struct {
	ObservationID string   `json:"observation_id"`
	SenderID      string   `json:"sender_id"`
	AllocationID  string   `json:"allocation_id"`
	Pseudonym     string   `json:"pseudonym"`
	Epoch         int64    `json:"epoch"`
	Counter       uint64   `json:"counter"`
	ObservedAt    int64    `json:"observed_at"`
	Location      Location `json:"location"`
	RateHz        float64  `json:"rate_hz"`
	CandidateID   string   `json:"candidate_id"`
	SenderTrusted bool     `json:"sender_trusted,omitempty"` // advisory input; never used for weight
	SupportCount  int      `json:"support_count,omitempty"`  // advisory input; never used for quorum
	Signature     []byte   `json:"signature,omitempty"`
}

type TrustBand string

const (
	TrustHigh  TrustBand = "HIGH"
	TrustLower TrustBand = "LOWER_TRUST"
)

type TrustProvider interface {
	Weight(context.Context, string) (float64, error)
}
type SignatureVerifier interface {
	Verify(context.Context, Observation) (bool, error)
}

type Policy struct {
	QuorumWeight                   float64
	MaxAge                         time.Duration
	MaxFutureSkew                  time.Duration
	MaxRateHz                      float64
	MinLat, MaxLat, MinLon, MaxLon float64
}

type Supporter struct {
	SenderID      string  `json:"sender_id"`
	ObservationID string  `json:"observation_id"`
	Weight        float64 `json:"weight"`
}
type Candidate struct {
	AllocationID   string      `json:"allocation_id"`
	CandidateID    string      `json:"candidate_id"`
	Supporters     []Supporter `json:"supporters"`
	WeightSum      float64     `json:"weight_sum"`
	RequiredWeight float64     `json:"required_weight"`
}

type SettlementEvent struct {
	SenderID string
	Outcome  TrustBand
}

type State struct {
	LastCounter map[string]uint64  `json:"last_counter"`
	Seen        map[string]bool    `json:"seen"`
	TrustScale  map[string]float64 `json:"trust_scale"`
}

type Store interface {
	Load(context.Context) (State, error)
	Save(context.Context, State) error
}

type Engine struct {
	Policy Policy
	Verify SignatureVerifier
	Trust  TrustProvider
	Store  Store
	Now    func() time.Time
	mu     sync.Mutex
}

func (e *Engine) Evaluate(ctx context.Context, allocation Allocation, observations []Observation) (Candidate, error) {
	if e == nil || e.Verify == nil || e.Trust == nil || e.Store == nil {
		return Candidate{}, errors.New("v2x: verifier, trust and store are required")
	}
	if e.Policy.QuorumWeight <= 0 || e.Policy.MaxAge <= 0 || e.Policy.MaxRateHz <= 0 {
		return Candidate{}, errors.New("v2x: invalid policy")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	s, err := e.Store.Load(ctx)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Candidate{}, err
	}
	if s.LastCounter == nil {
		s.LastCounter = map[string]uint64{}
	}
	if s.Seen == nil {
		s.Seen = map[string]bool{}
	}
	if s.TrustScale == nil {
		s.TrustScale = map[string]float64{}
	}
	now := e.now()
	if allocation.AllocationID == "" || allocation.PseudonymEpoch < 0 || allocation.ExpiresAt <= now.Unix() || allocation.IssuedAt > now.Unix()+int64(e.Policy.MaxFutureSkew.Seconds()) {
		return Candidate{}, ErrAllocationStale
	}
	byCandidate := make(map[string]Candidate)
	for _, obs := range observations {
		if err := e.validateObservation(allocation, obs, now, s); err != nil {
			return Candidate{}, err
		}
		ok, err := e.Verify.Verify(ctx, obs)
		if err != nil || !ok {
			return Candidate{}, fmt.Errorf("%w: signature %s", ErrObservationDenied, obs.ObservationID)
		}
		weight, err := e.Trust.Weight(ctx, obs.SenderID)
		if err != nil {
			return Candidate{}, fmt.Errorf("%w: trust %s", ErrObservationDenied, obs.SenderID)
		}
		if scale := s.TrustScale[obs.SenderID]; scale > 0 {
			weight *= scale
		}
		if weight <= 0 {
			return Candidate{}, fmt.Errorf("%w: zero trust weight %s", ErrObservationDenied, obs.SenderID)
		}
		candidate := byCandidate[obs.CandidateID]
		candidate.AllocationID = allocation.AllocationID
		candidate.CandidateID = obs.CandidateID
		candidate.RequiredWeight = e.Policy.QuorumWeight
		candidate.Supporters = append(candidate.Supporters, Supporter{SenderID: obs.SenderID, ObservationID: obs.ObservationID, Weight: weight})
		candidate.WeightSum += weight
		byCandidate[obs.CandidateID] = candidate
		s.Seen[obs.ObservationID] = true
		s.LastCounter[obs.SenderID] = obs.Counter
	}
	if err := e.Store.Save(ctx, s); err != nil {
		return Candidate{}, err
	}
	var winner Candidate
	for _, candidate := range byCandidate {
		if candidate.WeightSum >= candidate.RequiredWeight && (winner.CandidateID == "" || candidate.WeightSum > winner.WeightSum) {
			winner = candidate
		}
	}
	if winner.CandidateID == "" {
		return Candidate{}, ErrQuorum
	}
	sort.Slice(winner.Supporters, func(i, j int) bool { return winner.Supporters[i].SenderID < winner.Supporters[j].SenderID })
	return winner, nil
}

func (e *Engine) validateObservation(a Allocation, o Observation, now time.Time, s State) error {
	if o.ObservationID == "" || o.SenderID == "" || o.AllocationID != a.AllocationID || o.Pseudonym == "" || len(o.Pseudonym) > 128 || o.CandidateID == "" || o.Epoch != a.PseudonymEpoch {
		return ErrObservationDenied
	}
	if s.Seen[o.ObservationID] || o.Counter <= s.LastCounter[o.SenderID] {
		return ErrCounterReplay
	}
	if o.ObservedAt > now.Unix()+int64(e.Policy.MaxFutureSkew.Seconds()) || now.Sub(time.Unix(o.ObservedAt, 0)) > e.Policy.MaxAge {
		return ErrObservationDenied
	}
	if o.RateHz <= 0 || o.RateHz > e.Policy.MaxRateHz || math.IsNaN(o.Location.Lat) || math.IsNaN(o.Location.Lon) || o.Location.Lat < e.Policy.MinLat || o.Location.Lat > e.Policy.MaxLat || o.Location.Lon < e.Policy.MinLon || o.Location.Lon > e.Policy.MaxLon {
		return ErrObservationDenied
	}
	return nil
}

// ApplySettlement is authoritative feedback; a LOWER_TRUST transition scales
// the next evaluation and is persisted, rather than trusting sender metadata.
func (e *Engine) ApplySettlement(ctx context.Context, event SettlementEvent) error {
	if e == nil || e.Store == nil || event.SenderID == "" {
		return errors.New("v2x: settlement sender is required")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	s, err := e.Store.Load(ctx)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if s.TrustScale == nil {
		s.TrustScale = map[string]float64{}
	}
	if event.Outcome == TrustLower {
		s.TrustScale[event.SenderID] = 0.5
	} else {
		s.TrustScale[event.SenderID] = 1
	}
	return e.Store.Save(ctx, s)
}

func (e *Engine) now() time.Time {
	if e.Now != nil {
		return e.Now().UTC()
	}
	return time.Now().UTC()
}

type MemoryStore struct {
	mu    sync.Mutex
	value State
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{} }
func (s *MemoryStore) Load(_ context.Context) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.value, nil
}
func (s *MemoryStore) Save(_ context.Context, v State) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.value = v
	return nil
}

type FileStore struct{ Path string }

func (s FileStore) Load(_ context.Context) (State, error) {
	b, err := os.ReadFile(s.Path)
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
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := s.Path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.Path)
}
