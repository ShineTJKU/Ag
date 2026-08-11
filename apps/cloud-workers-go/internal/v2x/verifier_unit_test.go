package v2x

// verifier_unit_test.go — pure (no-DB) unit tests for the RM2-09 V2X pseudonym
// verifier helpers: canonical signing input determinism, HMAC round-trip,
// constant-time hex compare, legacy detection, and validity-window logic.

import (
	"bytes"
	"reflect"
	"testing"
	"time"
)

func TestCanonicalSigningInput_DeterministicAndOrdered(t *testing.T) {
	a := CanonicalSigningInput("P-1", "E-1", 7, "2026-08-11T00:00:00Z", "digest-a")
	b := CanonicalSigningInput("P-1", "E-1", 7, "2026-08-11T00:00:00Z", "digest-a")
	if !bytes.Equal(a, b) {
		t.Fatalf("canonical input must be deterministic for identical messages")
	}
	// A different field must change the input (every field is bound).
	variants := map[string][]byte{ // field-tamper -> a different digest
		"counter": CanonicalSigningInput("P-1", "E-1", 8, "2026-08-11T00:00:00Z", "digest-a"),
		"epoch":   CanonicalSigningInput("P-1", "E-2", 7, "2026-08-11T00:00:00Z", "digest-a"),
		"pseudo":  CanonicalSigningInput("P-2", "E-1", 7, "2026-08-11T00:00:00Z", "digest-a"),
		"ts":      CanonicalSigningInput("P-1", "E-1", 7, "2026-08-11T00:00:01Z", "digest-a"),
		"payload": CanonicalSigningInput("P-1", "E-1", 7, "2026-08-11T00:00:00Z", "digest-b"),
	}
	for name, v := range variants {
		if reflect.DeepEqual(a, v) {
			t.Fatalf("tampering %s must change the canonical signing input", name)
		}
	}
}

func TestSignatureFor_And_VerifierAuthentic_Roundtrip(t *testing.T) {
	m := &Message{Profile: ProfilePseudonym, PseudonymID: "P-X", EpochID: "E-X",
		Counter: 5, Timestamp: "2026-08-11T12:00:00Z", PayloadDigest: "a1b2c3"}
	key := []byte("unit-authority-key")
	m.Signature = SignatureFor(key, m)
	if m.Signature == "" {
		t.Fatalf("SignatureFor must produce a non-empty signature")
	}
	v := &Verifier{}
	if !v.authentic(m) {
		// authentic() needs a configured key; supply it via a temp verifier.
		v2 := NewVerifier(nil).WithAuthorityKey(key)
		if !v2.authentic(m) {
			t.Fatalf("a correctly signed message must verify authentic")
		}
	}
	// Tamper a bound field -> authentic must reject.
	m2 := *m
	m2.Counter = 6 // same signature but different counter
	if NewVerifier(nil).WithAuthorityKey(key).authentic(&m2) {
		t.Fatalf("tampered counter must fail authenticity")
	}
}

func TestConstantTimeHexEq(t *testing.T) {
	if !constantTimeHexEq("abcd", "ABCD") {
		t.Fatalf("case-insensitive hex must compare equal")
	}
	if !constantTimeHexEq("00ff10", "00ff10") {
		t.Fatalf("identical hex must compare equal")
	}
	if constantTimeHexEq("00ff10", "00ff11") {
		t.Fatalf("differing hex must compare unequal")
	}
	if constantTimeHexEq("zz", "00") {
		t.Fatalf("invalid hex must fail closed")
	}
}

func TestValidityCovers(t *testing.T) {
	from := time.Date(2026, 8, 11, 0, 0, 0, 0, time.UTC)
	until := time.Date(2026, 8, 11, 23, 59, 59, 0, time.UTC)
	if !validityCovers(from, until, "2026-08-11T12:00:00Z") {
		t.Fatalf("mid-window must be covered")
	}
	if validityCovers(from, until, "2026-08-10T12:00:00Z") {
		t.Fatalf("before the window must NOT be covered")
	}
	if validityCovers(from, until, "2026-08-12T12:00:00Z") {
		t.Fatalf("after the window must NOT be covered")
	}
	if validityCovers(from, until, "not-a-time") {
		t.Fatalf("unparseable now must fail closed (not covered)")
	}
}

func TestIsLegacy(t *testing.T) {
	if !IsLegacy(&Message{Profile: ProfileLegacy, PseudonymID: "V1"}) {
		t.Fatalf("LEGACY profile must be recognized")
	}
	if !IsLegacy(&Message{Profile: ProfilePseudonym, PseudonymID: "", EpochID: "E1"}) {
		t.Fatalf("missing pseudonym must be treated as legacy")
	}
	if !IsLegacy(&Message{Profile: ProfilePseudonym, PseudonymID: "P1", EpochID: ""}) {
		t.Fatalf("missing epoch must be treated as legacy")
	}
	if IsLegacy(&Message{Profile: ProfilePseudonym, PseudonymID: "P1", EpochID: "E1"}) {
		t.Fatalf("a complete pseudonym message must NOT be legacy")
	}
}
