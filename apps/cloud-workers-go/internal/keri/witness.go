package keri

import (
	"crypto/ed25519"
	"fmt"
)

// G4 witness receipt verification (ADR-011 G4).
//
// Oracle facts (keripy 1.3.6, G4-ORACLE-FACTS W1-W5):
//
//	W1  witness signs the EVENT raw bytes (verifySigs(raw=serder.raw, ...)),
//	    not a separate receipt message; wiger index = wits offset.
//	W2  receipt references the event via rct.d == event digest.
//	W3  toad satisfied when len(unique verified windices) >= toad.
//	W4  duplicate witness receipts count once (unique set).
//	W5  restricted profile: only known (already accepted) events may
//	    accumulate receipts; unknown-event receipts fail closed
//	    (no escrow productization).
//
// NOT authorized: recovery, delegated identifiers, escrow productization,
// persistence, HTTP, Python removal.

// WitnessConfig is the witness set + threshold from an establishment event.
type WitnessConfig struct {
	Witnesses []string  // b — witness identifiers
	Toad      Threshold // bt — witness threshold (toad)
}

// ParseWitnessConfig extracts witness configuration from an event's KED
// (fields b and bt).
func ParseWitnessConfig(ev *Event) (WitnessConfig, error) {
	cfg := WitnessConfig{}
	if ev.KED["b"] != nil {
		bs, ok := ev.KED["b"].([]interface{})
		if !ok {
			return cfg, fmt.Errorf("keri: witness set b must be an array")
		}
		for _, w := range bs {
			ws, ok := w.(string)
			if !ok {
				return cfg, fmt.Errorf("keri: witness entry must be string")
			}
			cfg.Witnesses = append(cfg.Witnesses, ws)
		}
	}
	if ev.KED["bt"] != nil {
		toad, err := ParseNextThreshold(ev.KED["bt"])
		if err != nil {
			return cfg, fmt.Errorf("keri: parse bt: %w", err)
		}
		cfg.Toad = toad
	} else {
		cfg.Toad = Threshold{Sith: "0", Value: 0}
	}
	return cfg, nil
}

// ErrWitnessReceipt is a witness receipt validation failure.
type ErrWitnessReceipt struct{ Reason string }

func (e *ErrWitnessReceipt) Error() string {
	return fmt.Sprintf("keri: WITNESS_RECEIPT: %s", e.Reason)
}

// VerifyWitnessReceipt validates one witness receipt (rct) for an event that
// is already accepted in the KEL. It verifies:
//
//   - receipt references the event (rct.d == event digest)
//   - witness index is in bounds of the witness set
//   - the witness Ed25519 signature over the EVENT raw bytes validates
//     (W1), using the witness key at index (W2)
//   - the witness is an authorized member (b contains it)
//
// The event is NOT modified; the caller accumulates receipts (W5: only known
// events may accumulate).
func VerifyWitnessReceipt(ev *Event, wit WitnessConfig, rec WitnessReceipt, witnessSig Signature, eventRaw []byte) error {
	// W2: receipt must reference this event
	if rec.EventDigest != ev.Digest {
		return &ErrWitnessReceipt{Reason: fmt.Sprintf("receipt digest %s != event digest %s", rec.EventDigest, ev.Digest)}
	}
	// witness index bounds (W3/W1: index = wits offset)
	if rec.WitnessIndex < 0 || rec.WitnessIndex >= len(wit.Witnesses) {
		return &ErrWitnessReceipt{Reason: fmt.Sprintf("witness index %d out of wits range %d", rec.WitnessIndex, len(wit.Witnesses))}
	}
	// authorized witness (the set member at index must equal the receipt's witness)
	if wit.Witnesses[rec.WitnessIndex] != rec.WitnessQB64 {
		return &ErrWitnessReceipt{Reason: fmt.Sprintf("witness %s at index %d != b[%d]=%s",
			rec.WitnessQB64, rec.WitnessIndex, rec.WitnessIndex, wit.Witnesses[rec.WitnessIndex])}
	}
	// W1: verify the witness signature over the event raw bytes
	pub, err := ParseVerifier(rec.WitnessQB64)
	if err != nil {
		return &ErrWitnessReceipt{Reason: fmt.Sprintf("witness key parse: %v", err)}
	}
	pubKey := make(ed25519.PublicKey, 32)
	copy(pubKey, pub.Key[:])
	if !ed25519.Verify(pubKey, eventRaw, witnessSig.Raw) {
		return &ErrWitnessReceipt{Reason: fmt.Sprintf("witness signature invalid for %s", rec.WitnessQB64)}
	}
	return nil
}

// AddWitnessReceipt validates and accumulates a witness receipt for the
// CURRENT event of an AID state. Duplicate witness indices count once (W4).
// Receipts for events other than the current one fail closed (W5 restricted
// profile: only known events accumulate).
func (s *KELStore) AddWitnessReceipt(aid string, rec WitnessReceipt, witnessSig Signature, eventRaw []byte) error {
	st, err := s.MustGet(aid)
	if err != nil {
		return err
	}
	// W5: receipt must reference the current known event
	if rec.EventDigest != st.LastDigest {
		return &ErrWitnessReceipt{Reason: fmt.Sprintf("receipt for digest %s != current event %s", rec.EventDigest, st.LastDigest)}
	}
	cfg := WitnessConfig{Witnesses: st.Witnesses, Toad: st.Toad}
	// build a minimal event view for verification (digest only)
	evView := &Event{Digest: st.LastDigest}
	if err := VerifyWitnessReceipt(evView, cfg, rec, witnessSig, eventRaw); err != nil {
		return err
	}
	// W4: duplicate witness index — idempotent, count once
	for _, r := range st.Receipts {
		if r.WitnessIndex == rec.WitnessIndex {
			return nil // already counted
		}
	}
	// accumulate (in-place mutation of the current state; acceptable because
	// receipts do not change control semantics — toad is checked by caller)
	st.Receipts = append(st.Receipts, rec)
	return nil
}

// WitnessThresholdSatisfied reports whether the accumulated distinct
// witness receipts meet the toad threshold (W3: len(unique) >= toad).
func (s *KELStore) WitnessThresholdSatisfied(aid string) (bool, error) {
	st, err := s.MustGet(aid)
	if err != nil {
		return false, err
	}
	seen := map[int]bool{}
	for _, r := range st.Receipts {
		seen[r.WitnessIndex] = true
	}
	return st.Toad.Satisfied(int64(len(seen))), nil
}
