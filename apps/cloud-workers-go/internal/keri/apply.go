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
		Keys:       append([]string(nil), ev.Keys...),
		KT:         kt,
		Next:       next,
		NT:         nt,
		Witnesses:  append([]string(nil), wc.Witnesses...),
		Toad:       wc.Toad,
		Receipts:   nil,
		Status:     StatusActive,
	}
	if conflict := s.Commit(ev.AID, 0, ev.Digest, st); conflict != "" {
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
	if conflict := s.Commit(ev.AID, ev.Seq, ev.Digest, cand); conflict != "" {
		return nil, &ErrFork{AID: ev.AID, Seq: ev.Seq, Conflict: conflict, Incoming: ev.Digest}
	}
	return cand, nil
}
