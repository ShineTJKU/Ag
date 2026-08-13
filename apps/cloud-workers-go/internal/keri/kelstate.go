package keri

import (
	"fmt"
	"sort"
)

// G3 KEL state machine (ADR-011 G3). This file defines the KEL state and the
// in-memory KELStore.
//
// Authorized scope (owner decision): KELStore, ApplyInception, ApplyRotation,
// sequence continuity, prior digest continuity, prior next-commitment
// exposure, prior ntholder satisfaction, exact replay idempotency, fork
// detection, failed-transition atomicity.
// NOT authorized: recovery, witness receipts, HTTP cutover, Python removal.
//
// Protocol oracle: keripy 1.3.6. KNOWN LEGACY DIVERGENCE: Python kel_engine
// multi-key next-commitment concatenation behavior is NOT normative and MUST
// NOT be reproduced in Go (G3-ORACLE-CORRECTION O4).

// KELState is the verified continuous-control state for one AID.
// Mirrors keripy Kever's authoritative attributes for the profile subset.
type KELState struct {
	AID        string             // i
	Seq        int64              // latest sequence number
	LastDigest string             // d of latest event
	Keys       []string           // current controller key set (k)
	KT         Threshold          // current signing threshold (kt)
	Next       []DigestCommitment // pre-committed next-key digests (n)
	NT         Threshold          // next threshold (nt) — threshold over exposed ondices
	Witnesses  []string           // witness set (b)
	Toad       Threshold          // witness threshold (bt) — toad
	Receipts   []WitnessReceipt   // accumulated valid witness receipts
	Status     KELStatus
}

// WitnessReceipt is one validated witness receipt (rct) for the current event.
type WitnessReceipt struct {
	WitnessIndex int    // index into the witness set (wits offset)
	WitnessQB64  string // witness identifier (b[i])
	EventDigest  string // rct.d — must equal the receipted event's digest
}

// DigestCommitment is one prior next-commitment entry.
type DigestCommitment struct {
	QB64 string // the digest string (e.g. "E...")
	Code string // derivation code (e.g. "E") — crypto agility (Q2)
}

// KELStatus mirrors control_state.status.
type KELStatus string

const (
	StatusActive   KELStatus = "ACTIVE"
	StatusForked   KELStatus = "FORKED"
	StatusDisputed KELStatus = "DISPUTED"
)

// ErrUnknownAID is returned when resolving an AID with no KEL state.
type ErrUnknownAID struct{ AID string }

func (e *ErrUnknownAID) Error() string { return fmt.Sprintf("keri: AID_UNKNOWN: %s", e.AID) }

// KELStore is an in-memory, per-AID KEL event store with chain access.
// It is intentionally minimal (G3-A); persistence is a later concern (D-9).
type KELStore struct {
	byAID map[string]*KELState
	// events[aid] = ordered list of event digests seen (for fork/replay checks)
	events map[string][]string
	// digests[aid][seq] = event digest (fork detection index)
	digests map[string]map[int64]string
}

// NewKELStore returns an empty in-memory KEL store.
func NewKELStore() *KELStore {
	return &KELStore{
		byAID:   map[string]*KELState{},
		events:  map[string][]string{},
		digests: map[string]map[int64]string{},
	}
}

// Get returns the current state for an AID (nil if unknown).
func (s *KELStore) Get(aid string) *KELState {
	st, ok := s.byAID[aid]
	if !ok {
		return nil
	}
	return st
}

// MustGet returns the state or ErrUnknownAID.
func (s *KELStore) MustGet(aid string) (*KELState, error) {
	st := s.Get(aid)
	if st == nil {
		return nil, &ErrUnknownAID{AID: aid}
	}
	return st, nil
}

// EventDigestAt returns the digest recorded for (aid, seq), or "" if none.
func (s *KELStore) EventDigestAt(aid string, seq int64) string {
	m, ok := s.digests[aid]
	if !ok {
		return ""
	}
	return m[seq]
}

// Commit atomically records an event and updates the AID state.
// If seq is already occupied by a different digest, it returns the conflict
// digest (fork detected) and does NOT modify state (atomicity).
func (s *KELStore) Commit(aid string, seq int64, digest string, st *KELState) (conflict string) {
	m, ok := s.digests[aid]
	if !ok {
		m = map[int64]string{}
		s.digests[aid] = m
	}
	if existing, ok := m[seq]; ok {
		if existing != digest {
			return existing // fork
		}
		// exact replay: same (aid,seq,digest) — idempotent, return no conflict
		return ""
	}
	m[seq] = digest
	s.events[aid] = append(s.events[aid], digest)
	s.byAID[aid] = st
	return ""
}

// Chain returns the ordered event digests for an AID (empty if unknown).
func (s *KELStore) Chain(aid string) []string {
	return s.events[aid]
}

// SortedAIDs returns AIDs with state, sorted for deterministic iteration.
func (s *KELStore) SortedAIDs() []string {
	keys := make([]string, 0, len(s.byAID))
	for aid := range s.byAID {
		keys = append(keys, aid)
	}
	sort.Strings(keys)
	return keys
}

// Clone returns a deep copy of a KELState (for candidate-state building).
func CloneState(st *KELState) *KELState {
	if st == nil {
		return nil
	}
	out := &KELState{
		AID:        st.AID,
		Seq:        st.Seq,
		LastDigest: st.LastDigest,
		KT:         st.KT,
		NT:         st.NT,
		Toad:       st.Toad,
		Status:     st.Status,
	}
	out.Keys = append([]string(nil), st.Keys...)
	out.Next = append([]DigestCommitment(nil), st.Next...)
	out.Witnesses = append([]string(nil), st.Witnesses...)
	out.Receipts = append([]WitnessReceipt(nil), st.Receipts...)
	return out
}
