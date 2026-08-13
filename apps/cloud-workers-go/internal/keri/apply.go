package keri

import (
	"fmt"
)

// KEL transition application (ADR-011 G3-B/C/E).
//
// ApplyInception  — create a new AID state from a verified icp (seq 0).
// ApplyRotation   — advance state from a verified rot (seq = prior+1) with
//                   prior-digest continuity + next-commitment exposure +
//                   prior ntholder satisfaction. The flow is FIXED (owner
//                   decision, G3-ORACLE-CORRECTION):
//
//	Parse + G2 Verify
//	load prior state
//	same (aid,seq,d)?        → idempotent replay
//	same (aid,seq) occupied? → CONTROL_FORKED
//	seq == prior.seq + 1
//	rot.p == prior.lastDigest
//	current valid signatures use rot.k / rot.kt
//	for each accepted Siger (ondex == index in restricted profile):
//	    prior.ndigers[ondex]
//	    Digest(newVerifier.qb64b, code=prior.ndigers[ondex].code) matches
//	    collect exposed ondices
//	prior.ntholder.satisfy(ondices)
//	construct candidate state
//	atomic commit
//
// NOT reproduced: rot.kt >= prior.nt (wrong); Digest(concat(rot.k)) (wrong —
// Python kel_engine legacy divergence, G3-ORACLE-CORRECTION O4).

// ErrSequenceGap indicates a non-contiguous sequence (keripy/CONTROL_STALE).
type ErrSequenceGap struct{ Got, Want int64 }

func (e *ErrSequenceGap) Error() string {
	return fmt.Sprintf("keri: CONTROL_STALE: got seq %d want %d", e.Got, e.Want)
}

// ErrPriorDigestMismatch indicates rot.p does not match the prior digest.
type ErrPriorDigestMismatch struct{ Got, Want string }

func (e *ErrPriorDigestMismatch) Error() string {
	return fmt.Sprintf("keri: CONTROL_FORKED: prior digest %s != %s", e.Got, e.Want)
}

// ErrFork indicates the (aid,seq) slot is already occupied by a different digest.
type ErrFork struct {
	AID      string
	Seq      int64
	Conflict string
	Incoming string
}

func (e *ErrFork) Error() string {
	return fmt.Sprintf("keri: CONTROL_FORKED: (aid=%s, seq=%d) already claimed by digest %s (incoming %s)",
		e.AID, e.Seq, e.Conflict, e.Incoming)
}

// ErrNextCommitment indicates the rotation's exposed keys do not satisfy prior
// next-commitment commitments / threshold.
type ErrNextCommitment struct{ Reason string }

func (e *ErrNextCommitment) Error() string {
	return fmt.Sprintf("keri: CONTROL_FORKED: next-commitment: %s", e.Reason)
}

// ApplyInception creates a new AID state from a verified icp event.
// The event must already be G2-verified (valid SAID + signatures + threshold).
func (s *KELStore) ApplyInception(ev *Event) (*KELState, error) {
	if ev.Ilk != IlkInception {
		return nil, fmt.Errorf("keri: ApplyInception requires icp, got %s", ev.Ilk)
	}
	if ev.Seq != 0 {
		return nil, &ErrSequenceGap{Got: ev.Seq, Want: 0}
	}
	// existing state with same digest → idempotent replay
	if st := s.Get(ev.AID); st != nil {
		if st.LastDigest == ev.Digest && st.Seq == 0 {
			return st, nil
		}
		// conflicting inception for existing AID → fork
		return nil, &ErrFork{AID: ev.AID, Seq: 0, Conflict: st.LastDigest, Incoming: ev.Digest}
	}
	// (aid,0) slot already occupied by a different event? (shouldn't happen if no state)
	if conflict := s.EventDigestAt(ev.AID, 0); conflict != "" && conflict != ev.Digest {
		return nil, &ErrFork{AID: ev.AID, Seq: 0, Conflict: conflict, Incoming: ev.Digest}
	}

	kt, err := ParseThreshold(ev.KT)
	if err != nil {
		return nil, err
	}
	next, err := ParseNextCommitments(ev.Next)
	if err != nil {
		return nil, err
	}
	nt := Threshold{Sith: "1", Value: 1}
	if ev.KED["nt"] != nil {
		nt, err = ParseNextThreshold(ev.KED["nt"])
		if err != nil {
			return nil, err
		}
	}
	wc, err := ParseWitnessConfig(ev)
	if err != nil {
		return nil, err
	}

	st := &KELState{
		AID:        ev.AID,
		Seq:        0,
		LastDigest: ev.Digest,
		Ilk:        ev.Ilk,
		LastEstSN:  0,
		LastEstD:   ev.Digest,
		Keys:       append([]string(nil), ev.Keys...),
		KT:         kt,
		Next:       next,
		NT:         nt,
		Witnesses:  append([]string(nil), wc.Witnesses...),
		Toad:       wc.Toad,
		Receipts:   nil,
		Status:     StatusActive,
	}
	if conflict := s.Commit(ev.AID, 0, ev.Digest, st, ev.Raw, ev.Ilk); conflict != "" {
		return nil, &ErrFork{AID: ev.AID, Seq: 0, Conflict: conflict, Incoming: ev.Digest}
	}
	return st, nil
}

// ApplyRotation advances an AID state from a verified rot event.
// The event must already be G2-verified (valid SAID + signatures + threshold
// against rot.k/rot.kt — the NEW current keys).
func (s *KELStore) ApplyRotation(ev *Event, validIndices []int) (*KELState, error) {
	if ev.Ilk != IlkRotation {
		return nil, fmt.Errorf("keri: ApplyRotation requires rot, got %s", ev.Ilk)
	}
	prior, err := s.MustGet(ev.AID)
	if err != nil {
		return nil, err
	}

	// exact replay: same (aid,seq,d) → idempotent
	if ev.Seq == prior.Seq && ev.Digest == prior.LastDigest {
		return prior, nil
	}

	// fork: same (aid,seq) already occupied by a different digest
	if ev.Seq == prior.Seq {
		return nil, &ErrFork{AID: ev.AID, Seq: ev.Seq, Conflict: prior.LastDigest, Incoming: ev.Digest}
	}

	// sequence continuity
	if ev.Seq != prior.Seq+1 {
		return nil, &ErrSequenceGap{Got: ev.Seq, Want: prior.Seq + 1}
	}

	// prior digest continuity
	if ev.Prior != prior.LastDigest {
		return nil, &ErrPriorDigestMismatch{Got: ev.Prior, Want: prior.LastDigest}
	}

	// The G2 Verify already checked rot.k/rot.kt for the signatures
	// (VerifyEvent returns validIndices over the NEW key set). Now expose prior
	// next-commitments per ondex (== index in restricted profile) and satisfy
	// the prior ntholder.

	// validate every accepted signature index against prior.ndigers (ondex).
	exposed := []int{}
	exposedSeen := map[int]bool{}
	for _, idx := range validIndices {
		if idx < 0 || idx >= len(prior.Next) {
			return nil, &ErrNextCommitment{Reason: fmt.Sprintf("ondex %d out of prior ndigers range %d", idx, len(prior.Next))}
		}
		ndiger := prior.Next[idx]
		key := ev.Keys[idx] // restricted profile: ondex == index
		ok, err := CommitmentMatches(ndiger, key)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, &ErrNextCommitment{Reason: fmt.Sprintf("ondex %d key %s does not match prior commitment %s", idx, key, ndiger.QB64)}
		}
		if !exposedSeen[idx] {
			exposed = append(exposed, idx)
			exposedSeen[idx] = true
		}
	}

	holder := NextHolder{Threshold: prior.NT}
	if !holder.Satisfy(exposed) {
		return nil, &ErrNextCommitment{Reason: fmt.Sprintf("exposed ondices %v do not satisfy prior nt=%d", exposed, prior.NT.Value)}
	}

	// construct candidate state
	kt, err := ParseThreshold(ev.KT)
	if err != nil {
		return nil, err
	}
	next, err := ParseNextCommitments(ev.Next)
	if err != nil {
		return nil, err
	}
	nt := Threshold{Sith: "1", Value: 1}
	if ev.KED["nt"] != nil {
		nt, err = ParseNextThreshold(ev.KED["nt"])
		if err != nil {
			return nil, err
		}
	}
	wc, err := ParseWitnessConfig(ev)
	if err != nil {
		return nil, err
	}
	// KERI witness semantics: rot without b (or with empty b) inherits the
	// prior establishment's witness set (cuts/adds empty = no change).
	// (G4 golden evidence: W5-2key-rot has no b field, keripy still uses
	// prior wits; witness config is only updated when b is present.)
	if len(wc.Witnesses) == 0 {
		wc.Witnesses = append([]string(nil), prior.Witnesses...)
		wc.Toad = prior.Toad
	}
	cand := &KELState{
		AID:        ev.AID,
		Seq:        ev.Seq,
		LastDigest: ev.Digest,
		Ilk:        ev.Ilk,
		LastEstSN:  ev.Seq,
		LastEstD:   ev.Digest,
		Keys:       append([]string(nil), ev.Keys...),
		KT:         kt,
		Next:       next,
		NT:         nt,
		Witnesses:  append([]string(nil), wc.Witnesses...),
		Toad:       wc.Toad,
		Receipts:   nil,
		Status:     StatusActive,
	}

	// atomic commit: only after ALL validations pass
	if conflict := s.Commit(ev.AID, ev.Seq, ev.Digest, cand, ev.Raw, ev.Ilk); conflict != "" {
		return nil, &ErrFork{AID: ev.AID, Seq: ev.Seq, Conflict: conflict, Incoming: ev.Digest}
	}
	return cand, nil
}

// ---------------------------------------------------------------------------
// G5: ApplyIxn (interaction event — no key material change)
// ---------------------------------------------------------------------------

// ApplyIxn advances an AID state from a verified ixn event.
// Interaction events do NOT change keys/next-commitments/witness config;
// they only advance the sequence and prior digest (keripy interact()).
func (s *KELStore) ApplyIxn(ev *Event, validIndices []int) (*KELState, error) {
	if ev.Ilk != IlkInteraction {
		return nil, fmt.Errorf("keri: ApplyIxn requires ixn, got %s", ev.Ilk)
	}
	prior, err := s.MustGet(ev.AID)
	if err != nil {
		return nil, err
	}
	// exact replay
	if ev.Seq == prior.Seq && ev.Digest == prior.LastDigest {
		return prior, nil
	}
	// fork at same seq
	if ev.Seq == prior.Seq {
		return nil, &ErrFork{AID: ev.AID, Seq: ev.Seq, Conflict: prior.LastDigest, Incoming: ev.Digest}
	}
	// sequence continuity
	if ev.Seq != prior.Seq+1 {
		return nil, &ErrSequenceGap{Got: ev.Seq, Want: prior.Seq + 1}
	}
	// prior digest continuity
	if ev.Prior != prior.LastDigest {
		return nil, &ErrPriorDigestMismatch{Got: ev.Prior, Want: prior.LastDigest}
	}
	cand := CloneState(prior)
	cand.Seq = ev.Seq
	cand.LastDigest = ev.Digest
	cand.Ilk = ev.Ilk
	// ixn does NOT change LastEstSN/LastEstD (interaction is not establishment)
	if conflict := s.Commit(ev.AID, ev.Seq, ev.Digest, cand, ev.Raw, ev.Ilk); conflict != "" {
		return nil, &ErrFork{AID: ev.AID, Seq: ev.Seq, Conflict: conflict, Incoming: ev.Digest}
	}
	return cand, nil
}

// ---------------------------------------------------------------------------
// G5: ApplyRecoveryRotation (non-delegated recovery / superseding)
// ---------------------------------------------------------------------------

// ErrIllegalRecovery indicates a recovery attempt that violates the
// non-delegated recovery eligibility rules (G5-ORACLE-CORRECTION C1).
type ErrIllegalRecovery struct{ Reason string }

func (e *ErrIllegalRecovery) Error() string {
	return fmt.Sprintf("keri: ILLEGAL_RECOVERY: %s", e.Reason)
}

// ErrRecoveryPriorMismatch indicates recovery.p does not match the sn-1
// historical prior event digest.
type ErrRecoveryPriorMismatch struct{ Got, Want string }

func (e *ErrRecoveryPriorMismatch) Error() string {
	return fmt.Sprintf("keri: RECOVERY_PRIOR_MISMATCH: p=%s want %s", e.Got, e.Want)
}

// ApplyRecoveryRotation processes a non-delegated recovery rotation
// (candidate.sn <= current.sn, superseding the current ixn state).
//
// FROZEN flow (owner decision, G5 authorization):
//
//	candidate = verified ROT (G2 already verified rot.k/rot.kt signatures)
//
//	if candidate.sn == current.sn + 1 → normal rotation path (NOT recovery)
//	if candidate.sn >  current.sn + 1 → out-of-order reject
//	if candidate.sn <= current.sn     → recovery candidate
//
//	recovery eligibility:
//	  current.ilk must == ixn
//	  candidate.sn > lastEst.sn
//
//	historical prior = slot (candidate.sn - 1) last accepted version
//	candidate.p == historical_prior.d
//
//	pre-rotation authority = current ndigers / ntholder
//	  candidate new keys → ondex exposure → prior next commitments satisfied
//
//	witness config = PRESERVE current witness state (NOT candidate cuts/adds)
//
//	all validations PASS:
//	  append immutable recovery event
//	  append digest to slot versions
//	  assign new firstSeen fn
//	  replace CurrentState / CurrentTip
//	  atomic commit
//
// Historical events (including superseded branches at the same or higher sn)
// are NEVER deleted; they remain queryable via HistoryHas/SlotVersions but do
// not constitute the current authoritative continuation (R5/R6, C4/C5/C6).
func (s *KELStore) ApplyRecoveryRotation(ev *Event, validIndices []int) (*KELState, error) {
	if ev.Ilk != IlkRotation {
		return nil, fmt.Errorf("keri: ApplyRecoveryRotation requires rot, got %s", ev.Ilk)
	}
	cur, err := s.MustGet(ev.AID)
	if err != nil {
		return nil, err
	}

	// exact replay of the current tip
	if ev.Seq == cur.Seq && ev.Digest == cur.LastDigest {
		return cur, nil
	}

	// NORMAL rotation path: candidate.sn == current.sn + 1 (NOT recovery)
	if ev.Seq == cur.Seq+1 {
		return s.ApplyRotation(ev, validIndices)
	}

	// out-of-order: candidate.sn > current.sn + 1
	if ev.Seq > cur.Seq+1 {
		return nil, &ErrSequenceGap{Got: ev.Seq, Want: cur.Seq + 1}
	}

	// ---- recovery candidate: ev.Seq <= cur.Seq ----
	// R1/C1: recovery only supersedes ixn state
	if cur.Ilk != "ixn" {
		return nil, &ErrIllegalRecovery{Reason: fmt.Sprintf("current ilk=%s, recovery only allowed when current ilk==ixn", cur.Ilk)}
	}
	// R1/C1: recovery.sn must be > lastEst.sn (stale otherwise)
	if ev.Seq <= cur.LastEstSN {
		return nil, &ErrIllegalRecovery{Reason: fmt.Sprintf("recovery sn=%d <= lastEst.sn=%d", ev.Seq, cur.LastEstSN)}
	}

	// R2/C2: historical prior = slot (sn-1) last accepted version
	psn := ev.Seq - 1
	priorDigest := s.SlotLast(ev.AID, psn)
	if priorDigest == "" {
		return nil, &ErrRecoveryPriorMismatch{Got: ev.Prior, Want: "(missing prior slot)"}
	}
	if ev.Prior != priorDigest {
		return nil, &ErrRecoveryPriorMismatch{Got: ev.Prior, Want: priorDigest}
	}

	// R3/C3: pre-rotation authority = CURRENT ndigers / ntholder
	// (current ilk is ixn, which does not change establishment key material;
	// ndigers/ntholder still reflect the last establishment event.)
	exposed := []int{}
	exposedSeen := map[int]bool{}
	for _, idx := range validIndices {
		if idx < 0 || idx >= len(cur.Next) {
			return nil, &ErrNextCommitment{Reason: fmt.Sprintf("ondex %d out of current ndigers range %d", idx, len(cur.Next))}
		}
		ndiger := cur.Next[idx]
		key := ev.Keys[idx] // restricted profile: ondex == index
		ok, err := CommitmentMatches(ndiger, key)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, &ErrNextCommitment{Reason: fmt.Sprintf("ondex %d key %s does not match current commitment %s", idx, key, ndiger.QB64)}
		}
		if !exposedSeen[idx] {
			exposed = append(exposed, idx)
			exposedSeen[idx] = true
		}
	}
	holder := NextHolder{Threshold: cur.NT}
	if !holder.Satisfy(exposed) {
		return nil, &ErrNextCommitment{Reason: fmt.Sprintf("recovery exposed ondices %v do not satisfy current nt=%d", exposed, cur.NT.Value)}
	}

	// C3/R4: recovery PRESERVES current witness configuration — candidate's
	// own cuts/adds do NOT mutate witness state (deriveBacks: current.sn >=
	// recovery.sn → return current.wits/cuts/adds).
	wc := WitnessConfig{Witnesses: append([]string(nil), cur.Witnesses...), Toad: cur.Toad}

	// construct candidate state (rot is an establishment event)
	kt, err := ParseThreshold(ev.KT)
	if err != nil {
		return nil, err
	}
	next, err := ParseNextCommitments(ev.Next)
	if err != nil {
		return nil, err
	}
	nt := Threshold{Sith: "1", Value: 1}
	if ev.KED["nt"] != nil {
		nt, err = ParseNextThreshold(ev.KED["nt"])
		if err != nil {
			return nil, err
		}
	}
	cand := &KELState{
		AID:        ev.AID,
		Seq:        ev.Seq,
		LastDigest: ev.Digest,
		Ilk:        ev.Ilk,
		LastEstSN:  ev.Seq,
		LastEstD:   ev.Digest,
		Keys:       append([]string(nil), ev.Keys...),
		KT:         kt,
		Next:       next,
		NT:         nt,
		Witnesses:  append([]string(nil), wc.Witnesses...),
		Toad:       wc.Toad,
		Receipts:   nil,
		Status:     StatusActive,
	}

	// atomic commit: append immutable event + slot version + fn + replace state
	// (Commit allows same-sn different-digest here — recovery superseding)
	if conflict := s.Commit(ev.AID, ev.Seq, ev.Digest, cand, ev.Raw, ev.Ilk); conflict != "" {
		// conflict only returned for exact-replay mismatch; recovery superseding
		// is allowed, so a conflict here means the digest was already recorded
		// (should have been caught by replay check) — fail closed.
		return nil, &ErrFork{AID: ev.AID, Seq: ev.Seq, Conflict: conflict, Incoming: ev.Digest}
	}
	return cand, nil
}
