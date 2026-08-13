package keri

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
)

// CESR indexed signature / Siger verification (ADR-011 G2-B).
//
// The AegisDrive verifier receives signatures in the WIRE form used by
// controlstate.VerifierClient and the keri-verifier HTTP API:
//
//	{"raw": "<64-byte Ed25519 sig as hex>", "index": <int>}
//
// This mirrors testkit.py `signer.sign(serder.raw, index=0)` →
// {"raw": sig.raw.hex(), "index": 0}. keripy's signing.Siger is constructed
// from the same {raw, index} pair and its CESR code is derived from the raw
// size + index (A = single index with no CESR index byte, 1A = one index byte,
// 2A = two index bytes). The verification message is the event's EXACT
// serialized bytes (serder.raw) — never a re-serialized or re-ordered form.

// ErrMalformedSignature indicates a signature envelope that cannot be parsed.
type ErrMalformedSignature struct{ Reason string }

func (e *ErrMalformedSignature) Error() string { return "keri: malformed signature: " + e.Reason }

// ErrSignatureIndex indicates an index out of the controller key set bounds.
type ErrSignatureIndex struct{ Index, KeyCount int }

func (e *ErrSignatureIndex) Error() string {
	return fmt.Sprintf("keri: signature index %d out of range (key count %d)", e.Index, e.KeyCount)
}

// ErrInvalidSignature indicates Ed25519 verification failed for an in-bounds
// signature (wrong key / tampered bytes / bit flip).
type ErrInvalidSignature struct{ Index int }

func (e *ErrInvalidSignature) Error() string {
	return fmt.Sprintf("keri: Ed25519 signature invalid at index %d", e.Index)
}

// Signature is a decoded indexed signature in wire form.
type Signature struct {
	Raw   []byte // 64-byte Ed25519 signature
	Index int    // controller key index
}

// ParseSignatureWire decodes a wire-form signature {"raw": hex, "index": int}.
func ParseSignatureWire(rawHex string, index int) (Signature, error) {
	if rawHex == "" {
		return Signature{}, &ErrMalformedSignature{Reason: "empty raw"}
	}
	raw, err := hex.DecodeString(rawHex)
	if err != nil {
		return Signature{}, &ErrMalformedSignature{Reason: "raw not hex: " + err.Error()}
	}
	if len(raw) != ed25519.SignatureSize {
		return Signature{}, &ErrMalformedSignature{Reason: fmt.Sprintf("signature raw length %d != %d", len(raw), ed25519.SignatureSize)}
	}
	if index < 0 {
		return Signature{}, &ErrMalformedSignature{Reason: fmt.Sprintf("negative index %d", index)}
	}
	return Signature{Raw: raw, Index: index}, nil
}

// VerifyIndexedSignature verifies one indexed signature over the exact event
// bytes against the controller key at keys[index].
//
// KERI semantics (keripy eventing.validateSigs):
//   - index selects the key from the current controller key set; out-of-range
//     raises (keripy raises IndexError) — fail closed, never fallback to key 0.
//   - the message is the exact event serialization bytes.
//   - Ed25519 math is the standard library (D-4).
func VerifyIndexedSignature(ev *Event, sig Signature) error {
	if sig.Index < 0 || sig.Index >= len(ev.Keys) {
		return &ErrSignatureIndex{Index: sig.Index, KeyCount: len(ev.Keys)}
	}
	vk, err := ParseVerifier(ev.Keys[sig.Index])
	if err != nil {
		return &ErrMalformedSignature{Reason: fmt.Sprintf("controller key %d: %v", sig.Index, err)}
	}
	if !ed25519.Verify(vk.Key[:], ev.Raw, sig.Raw) {
		return &ErrInvalidSignature{Index: sig.Index}
	}
	return nil
}

// ed25519Verify is a small helper for tests that verify a signature against a
// raw 32-byte public key (used for ixn events which carry no k field).
func ed25519Verify(pubKey, msg, sig []byte) bool {
	return ed25519.Verify(ed25519.PublicKey(pubKey), msg, sig)
}
