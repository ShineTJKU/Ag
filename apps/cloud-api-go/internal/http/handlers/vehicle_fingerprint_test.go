package handlers

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"strings"
	"testing"

	"aegisdrive/cloud-api-go/internal/protocol"
)

// TestFingerprintFromIdentityValue_LegacyHexPassthrough verifies that a 64-char
// hex string stored in public_key_pem (pre-v1 rows that stored a fingerprint
// instead of a key) is surfaced verbatim so the profile read path does not
// break existing gateways. New enrollments MUST NOT rely on this path.
func TestFingerprintFromIdentityValue_LegacyHexPassthrough(t *testing.T) {
	legacy := "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"
	if got := fingerprintFromIdentityValue(legacy); got != legacy {
		t.Fatalf("legacy 64-char hex fingerprint must pass through, got %q", got)
	}
}

// TestFingerprintFromIdentityValue_Empty ensures an empty identity value yields
// an empty fingerprint rather than hashing the empty string.
func TestFingerprintFromIdentityValue_Empty(t *testing.T) {
	if got := fingerprintFromIdentityValue(""); got != "" {
		t.Fatalf("empty value must yield empty fingerprint, got %q", got)
	}
}

// TestFingerprintFromIdentityValue_AegisLegacyMatchesProtocol confirms the
// AEGIS-ECDH-P256:<base64 SEC1> shape routes through protocol.FingerprintFromAegisString
// and matches the C++ Gateway's sha256_hex(public_key) computation.
func TestFingerprintFromIdentityValue_AegisLegacyMatchesProtocol(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate P-256 key: %v", err)
	}
	sec1 := elliptic.Marshal(elliptic.P256(), priv.X, priv.Y)
	aegis := protocol.GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString(sec1)

	got := fingerprintFromIdentityValue(aegis)
	want := protocol.FingerprintFromAegisString(aegis)
	if got != want {
		t.Fatalf("AEGIS shape fingerprint mismatch: got %q want %q", got, want)
	}
	// Sanity: confirm it equals sha256_hex(aegis) which is the C++ parity.
	sum := sha256.Sum256([]byte(aegis))
	if got != hex.EncodeToString(sum[:]) {
		t.Fatalf("AEGIS fingerprint %q does not match sha256_hex(aegis)", got)
	}
}

// TestFingerprintFromIdentityValue_AlgMismatchRejected confirms that the same
// public key produces DIFFERENT fingerprints under SHA256_SPKI_DER vs
// SHA256_AEGIS_ECDH_P256_SEC1, so callers cannot compare fingerprints across
// algorithms. This enforces Protocol Contract v1 §3.3.
func TestFingerprintFromIdentityValue_AlgMismatchRejected(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate P-256 key: %v", err)
	}
	special, err := protocol.FingerprintSPKIDER(priv.Public())
	if err != nil {
		t.Fatalf("SPKI DER fingerprint: %v", err)
	}
	sec1 := elliptic.Marshal(elliptic.P256(), priv.X, priv.Y)
	aegis := protocol.GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString(sec1)
	legacy := fingerprintFromIdentityValue(aegis)

	if special == legacy {
		t.Fatalf("SPKI DER and AEGIS legacy fingerprints MUST differ for the same key (got %q)", special)
	}
}

// TestFingerprintFromIdentityValue_LegacyDoesNotAffectCanonicalKey confirms
// that a legacy hex pass-through value is NOT equal to the canonical
// fingerprint of any real key. This guards against the legacy path silently
// colliding with a real public_key_fingerprint comparison.
func TestFingerprintFromIdentityValue_LegacyDoesNotAffectCanonicalKey(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate P-256 key: %v", err)
	}
	special, err := protocol.FingerprintSPKIDER(priv.Public())
	if err != nil {
		t.Fatalf("SPKI DER fingerprint: %v", err)
	}
	// Pad legacy to 64 chars so it goes through the pass-through path.
	legacy := strings.Repeat("a", 64)
	if legacy == special {
		t.Fatalf("legacy pass-through must not accidentally equal canonical SPKI fingerprint")
	}
	got := fingerprintFromIdentityValue(legacy)
	if got != legacy {
		t.Fatalf("legacy pass-through broken: got %q want %q", got, legacy)
	}
}

// TestFingerprintFromIdentityValue_PEMRoutesToSPKIDER confirms that a PEM
// PUBLIC KEY block is hashed via the canonical v1 algorithm SHA256_SPKI_DER
// (i.e. sha256 of the DER bytes inside the PEM block), NOT sha256 of the PEM
// text. This is the v1 canonical path.
func TestFingerprintFromIdentityValue_PEMRoutesToSPKIDER(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate P-256 key: %v", err)
	}
	derBytes, err := x509.MarshalPKIXPublicKey(priv.Public())
	if err != nil {
		t.Fatalf("marshal SPKI DER: %v", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: derBytes})

	got := fingerprintFromIdentityValue(string(pemBytes))
	want, err := protocol.FingerprintSPKIDER(priv.Public())
	if err != nil {
		t.Fatalf("SPKI DER fingerprint: %v", err)
	}
	if got != want {
		t.Fatalf("PEM shape did not route to SHA256_SPKI_DER: got %q want %q", got, want)
	}
	// And it must NOT equal sha256(pem text).
	rawSum := sha256.Sum256(pemBytes)
	if got == hex.EncodeToString(rawSum[:]) {
		t.Fatalf("PEM fingerprint must not equal sha256(pem text); must use SPKI DER")
	}
}
