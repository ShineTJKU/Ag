package keri

import (
	"fmt"
)

// VerifyEvent is the G2 single-event verification entry point.
//
// It parses and validates one KERI control event (SerderKERI-compatible,
// profile subset icp/rot/ixn), verifies the CESR indexed Ed25519 signatures
// over the exact event bytes, and checks the integer signing threshold.
//
// Semantics match keripy 1.3.6 eventing.validateSigs for the wire form
// used by the AegisDrive verifier:
//
//   - duplicate index counts ONCE (keripy: same sig twice cannot satisfy kt=2)
//   - a single signature occupying two index slots does not count twice
//   - index out of range fails closed (keripy raises IndexError)
//   - invalid signature at any in-bounds index is an error (keripy raises
//     ValidationError "No verified signatures")
//   - insufficient threshold returns a typed ErrThresholdUnsatisfied
//     (keripy returns False from validateSigs)
//
// It does NOT perform KEL chaining, prior-digest continuity, next-commitment
// enforcement, fork detection, or recovery — those are G3 (D-5 scope).
type VerifyResult struct {
	Event          *Event
	ValidIndices   []int
	SignatureCount int
}

// ErrThresholdUnsatisfied indicates the valid signature count is below the
// signing threshold.
type ErrThresholdUnsatisfied struct {
	Valid    int
	Required int64
}

func (e *ErrThresholdUnsatisfied) Error() string {
	return fmt.Sprintf("keri: threshold unsatisfied: %d valid signatures < %d required", e.Valid, e.Required)
}

// VerifyEvent verifies a single event.
func VerifyEvent(raw []byte, sigs []Signature) (*VerifyResult, error) {
	ev, err := ParseEvent(raw)
	if err != nil {
		return nil, err
	}

	// ixn events carry no k/kt fields (G5); threshold/key verification is
	// the caller's job (they verify against the PRIOR key set). Skip the
	// G2 threshold path for ixn — ApplyIxn validates sequence/prior.
	if ev.Ilk == IlkInteraction {
		return &VerifyResult{Event: ev}, nil
	}

	th, err := ParseThreshold(ev.KT)
	if err != nil {
		return nil, err
	}

	res := &VerifyResult{Event: ev}
	seen := make(map[int]bool, len(sigs))
	for _, sig := range sigs {
		// out-of-range index: fail closed (keripy raises IndexError)
		if sig.Index < 0 || sig.Index >= len(ev.Keys) {
			return nil, &ErrSignatureIndex{Index: sig.Index, KeyCount: len(ev.Keys)}
		}
		// duplicate index: validate first occurrence; do not double count
		if seen[sig.Index] {
			continue
		}
		// invalid signature at an in-bounds index: hard error (keripy raises)
		if err := VerifyIndexedSignature(ev, sig); err != nil {
			return nil, err
		}
		seen[sig.Index] = true
		res.ValidIndices = append(res.ValidIndices, sig.Index)
	}
	res.SignatureCount = len(res.ValidIndices)

	if !th.Satisfied(int64(res.SignatureCount)) {
		return nil, &ErrThresholdUnsatisfied{Valid: res.SignatureCount, Required: th.Value}
	}
	return res, nil
}
