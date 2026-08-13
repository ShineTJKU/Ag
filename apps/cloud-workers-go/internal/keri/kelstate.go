package keri

import (
	"fmt"
	"sort"
)

// G3-G5 KEL state machine (ADR-011). This file defines the KEL state and the
// in-memory KELStore with the G5 multi-version superseding model.
//
// Authorized scope: KELStore, ApplyInception, ApplyRotation,
// ApplyRecoveryRotation (non-delegated), sequence continuity, prior digest
// continuity, prior next-commitment exposure, prior ntholder satisfaction,
// exact replay idempotency, fork detection, recovery superseding, atomicity.
// NOT authorized: delegated recovery (drt), persistence, HTTP, Python removal.
//
// G5 data model (owner decision, G5-ORACLE-CORRECTION C4/C5/C6):
//
//	getKeLast(aid, sn) ≠ "event is on the current authoritative branch"
//	It is "the last recorded/accepted version of that sequence slot".
//	The AID's current authoritative state is decided SOLELY by
//	AuthoritativeState (byAID). Historical events remain queryable even
//	when they are NOT on the current authoritative continuation.
//
// Four independent concepts:
//
//	Event Records        (aid,digest) -> immutable EventRecord
//	Sequence History     (aid,sn)     -> [digest...] ordered accepted versions
//	First Seen           digest       -> fn (first-seen ordinal)
//	Authoritative State  aid          -> current KELState (tip)
//
// Protocol oracle: keripy 1.3.6. KNOWN LEGACY DIVERGENCE: Python kel_engine
// multi-key next-commitment concatenation behavior is NOT normative and MUST
// NOT be reproduced in Go (G3-ORACLE-CORRECTION O4).

// KELState is the authoritative current state for one AID.
// Mirrors keripy Kever's authoritative attributes for the profile subset.
type KELState struct {
	AID        string             // i
	Seq        int64              // latest sequence number (current tip sn)
	LastDigest string             // d of latest event (current tip digest)
	Ilk        string             // ilk of latest event (icp/rot/ixn)
	LastEstSN  int64              // sequence number of last establishment event
	LastEstD   string             // digest of last establishment event
	Keys       []string           // current controller key set (k)
	KT         Threshold          // current signing threshold (kt)
	Next       []DigestCommitment // pre-committed next-key digests (n)
	NT         Threshold          // next threshold (nt) — threshold over exposed ondices
	Witnesses  []string           // witness set (b)
	Toad       Threshold          // witness threshold (bt) — toad
	Receipts   []WitnessReceipt   // accumulated valid witness receipts
	Status     KELStatus
}

// EventRecord is the immutable record for one accepted event.
type EventRecord struct {
	Digest string
	Ilk    string
	Seq    int64
	Raw    []byte // serialization used for signature verification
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

// KELStore is an in-memory, per-AID KEL event store with the G5 multi-version
// superseding model.
//
//	events     aid -> (digest -> EventRecord)          immutable event records
//	slots      aid -> (sn -> []digest)                 sequence version index
//	firstSeen  digest -> fn                            first-seen ordinal
//	byAID      aid -> KELState                         authoritative current state
type KELStore struct {
	byAID     map[string]*KELState
	events    map[string]map[string]*EventRecord
	slots     map[string]map[int64][]string
	firstSeen map[string]int64
	fnCounter int64
}

// NewKELStore returns an empty in-memory KEL store.
func NewKELStore() *KELStore {
	return &KELStore{
		byAID:     map[string]*KELState{},
		events:    map[string]map[string]*EventRecord{},
		slots:     map[string]map[int64][]string{},
		firstSeen: map[string]int64{},
		fnCounter: 0,
	}
}

// ---------------------------------------------------------------------------
// Authoritative state
// ---------------------------------------------------------------------------

// Get returns the current authoritative state for an AID (nil if unknown).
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

// SortedAIDs returns AIDs with state, sorted for deterministic iteration.
func (s *KELStore) SortedAIDs() []string {
	keys := make([]string, 0, len(s.byAID))
	for aid := range s.byAID {
		keys = append(keys, aid)
	}
	sort.Strings(keys)
	return keys
}

// ---------------------------------------------------------------------------
// Sequence history (multi-version slots)
// ---------------------------------------------------------------------------

// SlotVersions returns the ordered accepted digests for (aid, sn).
// Empty if none.
func (s *KELStore) SlotVersions(aid string, sn int64) []string {
	m, ok := s.slots[aid]
	if !ok {
		return nil
	}
	vers, ok := m[sn]
	if !ok {
		return nil
	}
	out := make([]string, len(vers))
	copy(out, vers)
	return out
}

// SlotLast returns the last recorded/accepted version of a sequence slot
// (getKeLast semantics). This is NOT the authoritative tip — use Get().
func (s *KELStore) SlotLast(aid string, sn int64) string {
	vers := s.SlotVersions(aid, sn)
	if len(vers) == 0 {
		return ""
	}
	return vers[len(vers)-1]
}

// EventDigestAt is the legacy G3 alias of SlotLast (getKeLast semantics).
func (s *KELStore) EventDigestAt(aid string, seq int64) string {
	return s.SlotLast(aid, seq)
}

// HistoryHas reports whether a digest is present as an accepted event for the
// AID, INCLUDING superseded/non-authoritative events (G5 architecture gate).
func (s *KELStore) HistoryHas(aid, digest string) bool {
	m, ok := s.events[aid]
	if !ok {
		return false
	}
	_, ok = m[digest]
	return ok
}

// EventRecord returns the immutable record for a digest, or nil.
func (s *KELStore) EventRecord(aid, digest string) *EventRecord {
	m, ok := s.events[aid]
	if !ok {
		return nil
	}
	rec, ok := m[digest]
	if !ok {
		return nil
	}
	return rec
}

// Chain returns all accepted event digests for an AID in first-seen order
// (empty if unknown). Includes superseded events (history, not authority).
func (s *KELStore) Chain(aid string) []string {
	// first-seen order
	type pair struct {
		fn  int64
		dig string
	}
	pairs := []pair{}
	for dig, fn := range s.firstSeen {
		if s.HistoryHas(aid, dig) {
			pairs = append(pairs, pair{fn: fn, dig: dig})
		}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].fn < pairs[j].fn })
	out := make([]string, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, p.dig)
	}
	return out
}

// FirstSeen returns the first-seen ordinal for a digest (0 if unknown).
func (s *KELStore) FirstSeen(digest string) int64 {
	return s.firstSeen[digest]
}

// ---------------------------------------------------------------------------
// Commit (multi-version aware)
// ---------------------------------------------------------------------------

// Commit records an event as an accepted immutable record, appends it to the
// sequence slot versions, assigns a first-seen ordinal, and updates the
// authoritative state. It is the single atomic write path for
// ApplyInception/ApplyRotation/ApplyRecoveryRotation.
//
// If the digest is already accepted (exact replay) it is idempotent and
// returns conflict="". If the (aid,sn) slot already has a DIFFERENT digest
// AND the incoming is not a recovery (i.e. the caller already decided to
// allow superseding), the caller is responsible for ordering: for normal
// rotation the existing different digest is a fork (conflict returned).
// This method itself does not classify recovery vs fork — it records.
func (s *KELStore) Commit(aid string, sn int64, digest string, st *KELState, raw []byte, ilk string) (conflict string) {
	// exact replay of a fully identical event
	if rec := s.EventRecord(aid, digest); rec != nil {
		return "" // idempotent
	}
	// slot already has versions?
	vers := s.SlotVersions(aid, sn)
	if len(vers) > 0 {
		last := vers[len(vers)-1]
		if last == digest {
			return "" // already last
		}
		// different digest at same slot: superseding is allowed ONLY when the
		// caller is applying recovery; the caller must ensure this. For normal
		// ApplyRotation the pre-check (ApplyRotation) rejects same-sn
		// different-digest before reaching here.
	}

	// append immutable record
	if s.events[aid] == nil {
		s.events[aid] = map[string]*EventRecord{}
	}
	s.events[aid][digest] = &EventRecord{Digest: digest, Ilk: ilk, Seq: sn, Raw: raw}

	// append to slot versions
	if s.slots[aid] == nil {
		s.slots[aid] = map[int64][]string{}
	}
	s.slots[aid][sn] = append(s.slots[aid][sn], digest)

	// first-seen ordinal (monotonic)
	s.fnCounter++
	s.firstSeen[digest] = s.fnCounter

	// authoritative state
	s.byAID[aid] = st
	return ""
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
		Ilk:        st.Ilk,
		LastEstSN:  st.LastEstSN,
		LastEstD:   st.LastEstD,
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
