package protocol

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"testing"
)

// TestCanonicalJSONKeyOrder verifies that CanonicalJSON sorts object keys by
// Unicode codepoint, regardless of input map iteration order (which is random
// in Go). This is the core guarantee of contract §4.
func TestCanonicalJSONKeyOrder(t *testing.T) {
	// Input map with keys in non-sorted order. Go iterates maps randomly,
	// so we run the test multiple times to catch any non-determinism.
	in := map[string]interface{}{
		"vehicle_id": "V1",
		"alpha":      1,
		"Zeta":       "z",
		"beta":       true,
		"gateway_id": "G1",
	}
	want := `{"Zeta":"z","alpha":1,"beta":true,"gateway_id":"G1","vehicle_id":"V1"}`
	for i := 0; i < 20; i++ {
		got, err := CanonicalJSON(in)
		if err != nil {
			t.Fatalf("CanonicalJSON: %v", err)
		}
		if string(got) != want {
			t.Errorf("run %d: got %s, want %s", i, got, want)
		}
	}
}

// TestCanonicalJSONNested verifies nested objects and arrays are canonicalized.
func TestCanonicalJSONNested(t *testing.T) {
	in := map[string]interface{}{
		"outer": map[string]interface{}{
			"z": 1,
			"a": []interface{}{3, 1, 2},
		},
	}
	// Array order is preserved (arrays are ordered); object keys are sorted.
	want := `{"outer":{"a":[3,1,2],"z":1}}`
	got, err := CanonicalJSON(in)
	if err != nil {
		t.Fatalf("CanonicalJSON: %v", err)
	}
	if string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// TestRequestSigningBaseParity verifies the AEGIS-SIGN-V1 signing base format
// matches the C++ Gateway format byte-for-byte (contract §5.1).
func TestRequestSigningBaseParity(t *testing.T) {
	got := RequestSigningBase("POST", "/api/v1/evidence", "abc123", "V1", "G1", "I1", "2026-07-01T00:00:00Z", "nonce1")
	want := "POST|/api/v1/evidence|abc123|V1|G1|I1|2026-07-01T00:00:00Z|nonce1"
	if got != want {
		t.Errorf("signing base mismatch:\n got %q\nwant %q", got, want)
	}
}

// TestProofOfPossessionBaseParity verifies the enrollment PoP signing base
// matches the C++ Gateway format (contract §5.4).
func TestProofOfPossessionBaseParity(t *testing.T) {
	got := ProofOfPossessionSigningBase("V1", "G1", "fp123", "token456", "nonce789")
	want := "V1|G1|fp123|token456|nonce789"
	if got != want {
		t.Errorf("PoP base mismatch:\n got %q\nwant %q", got, want)
	}
}

// TestBodyHashUsesCanonicalJSON verifies BodyHash canonicalizes before hashing.
// Two semantically-equal bodies with different key orders must hash identically.
func TestBodyHashUsesCanonicalJSON(t *testing.T) {
	a := map[string]interface{}{"b": 2, "a": 1}
	b := map[string]interface{}{"a": 1, "b": 2}
	ha, err := BodyHash(a)
	if err != nil {
		t.Fatalf("BodyHash a: %v", err)
	}
	hb, err := BodyHash(b)
	if err != nil {
		t.Fatalf("BodyHash b: %v", err)
	}
	if ha != hb {
		t.Errorf("canonical body hash differs: %s vs %s — keys not sorted", ha, hb)
	}
}

// TestFingerprintLegacyParity verifies the legacy AEGIS-ECDH-P256-SEC1
// fingerprint matches the C++ Gateway's sha256_hex("AEGIS-ECDH-P256:"+base64(SEC1)).
// This is the cross-language parity test required by contract §3.2.
func TestFingerprintLegacyParity(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	// Go-side fingerprint via the shared library.
	fpGo, err := FingerprintAegisECDHP256SEC1(priv.Public().(*ecdsa.PublicKey))
	if err != nil {
		t.Fatalf("FingerprintAegisECDHP256SEC1: %v", err)
	}
	// Manually recompute using the same formula as the C++ side:
	//   public_key = "AEGIS-ECDH-P256:" + base64(0x04 || X || Y)
	//   fingerprint = sha256_hex(public_key)
	sec1 := append([]byte{0x04}, append(padTo(priv.X.Bytes(), 32), padTo(priv.Y.Bytes(), 32)...)...)
	aegis := GatewayPublicKeyPrefix + base64Std(sec1)
	fpManual := FingerprintFromAegisString(aegis)
	if fpGo != fpManual {
		t.Errorf("legacy fingerprint mismatch: lib=%s manual=%s", fpGo, fpManual)
	}
	// FingerprintFromAegisString should be a 64-char lowercase hex.
	if len(fpGo) != 64 || strings.ToLower(fpGo) != fpGo {
		t.Errorf("fingerprint not 64-char lowercase hex: %s", fpGo)
	}
}

// TestFingerprintSharedFixture_GoCppParity is the cross-language fixture test
// required by docs/protocols/gateway_profile_fingerprint.md §5 principle 5.
//
// Both Go (this test) and C++ (test_protocol_contract.cpp::test_fingerprint_shared_fixture)
// use the SAME fixed inputs and assert the SAME pinned SHA256 hex outputs. If
// either side drifts, the test fails. This proves Cloud and Gateway compute
// identical fingerprints for identical public key strings.
//
// The expected values are SHA256 of the input string, computed once and pinned.
// Do NOT recompute at runtime — the whole point is to catch drift.
func TestFingerprintSharedFixture_GoCppParity(t *testing.T) {
	fixtures := []struct {
		name     string
		aegisKey string
		expected string
	}{
		{
			name:     "simple_fixture",
			aegisKey: "AEGIS-ECDH-P256:test",
			expected: "be6e1fb389820160927b81b5241fe32c2a8b65c2a6c5638b800f1dfdaba105be",
		},
		{
			name:     "realistic_key_fixture",
			aegisKey: "AEGIS-ECDH-P256:BLj3GGTeF93P1AOvjt+eLjrS5cwhlQ5N4W/lZSIP5oW5rqZEEgt39fMi0vWkYWJ/ROu9xH8AqvXYZDThwgX0Ksc=",
			expected: "63dc9af5cc3e5bffbed29ed33e15f2fcc1756bc1617d0b5fdf3858c25a5ce72d",
		},
	}
	for _, fx := range fixtures {
		t.Run(fx.name, func(t *testing.T) {
			got := FingerprintFromAegisString(fx.aegisKey)
			if got != fx.expected {
				t.Fatalf("fixture %s: Go fingerprint %q != pinned expected %q — Go/C++ parity broken", fx.name, got, fx.expected)
			}
		})
	}
}

// TestFingerprintSPKIDER verifies the standard v1 fingerprint uses SPKI DER.
func TestFingerprintSPKIDER(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	fp, err := FingerprintSPKIDER(priv.Public())
	if err != nil {
		t.Fatalf("FingerprintSPKIDER: %v", err)
	}
	if len(fp) != 64 {
		t.Errorf("SPKI fingerprint not 64 hex chars: %s", fp)
	}
	// Same key must produce the same fingerprint deterministically.
	fp2, _ := FingerprintSPKIDER(priv.Public())
	if fp != fp2 {
		t.Errorf("SPKI fingerprint not deterministic")
	}
}

// TestFingerprintPairEqual verifies algorithm-aware comparison (contract §3.3).
// Fingerprints across different algorithms must NEVER compare equal even if
// the hex strings happen to match.
func TestFingerprintPairEqual(t *testing.T) {
	a := FingerprintPair{Algorithm: FingerprintAlgorithmSPKIDER, Fingerprint: "abc"}
	b := FingerprintPair{Algorithm: FingerprintAlgorithmAegisECDHP256SEC1, Fingerprint: "abc"}
	if a.Equal(b) {
		t.Error("fingerprints with different algorithms must not be equal")
	}
	c := FingerprintPair{Algorithm: FingerprintAlgorithmSPKIDER, Fingerprint: "abc"}
	if !a.Equal(c) {
		t.Error("identical algorithm+fingerprint pairs must be equal")
	}
}

// TestEventHashDeterminism verifies event_hash is reproducible (contract §8.1).
func TestEventHashDeterminism(t *testing.T) {
	h1 := EventHash(EvidenceVersion, "V1", "G1", "OTA_INSTALL", 1, "-", "ph1")
	h2 := EventHash(EvidenceVersion, "V1", "G1", "OTA_INSTALL", 1, "-", "ph1")
	if h1 != h2 {
		t.Errorf("event_hash not deterministic: %s vs %s", h1, h2)
	}
	// Different sequence number → different hash.
	h3 := EventHash(EvidenceVersion, "V1", "G1", "OTA_INSTALL", 2, "-", "ph1")
	if h1 == h3 {
		t.Error("event_hash must change when sequence_number changes")
	}
}

// TestBatchRootSortsBySequence verifies batch_root sorts entries by sequence
// before hashing (contract §8.1).
func TestBatchRootSortsBySequence(t *testing.T) {
	entries := []EventHashEntry{
		{SequenceNumber: 3, EventHash: "h3"},
		{SequenceNumber: 1, EventHash: "h1"},
		{SequenceNumber: 2, EventHash: "h2"},
	}
	root := BatchRoot(entries)
	// Manually compute the expected root with sorted order.
	// sorted: h1|h2|h3
	joined := "h1|h2|h3"
	want := sha256Hex(joined)
	if root != want {
		t.Errorf("batch_root mismatch: got %s, want %s", root, want)
	}
}

// TestBatchRootEmpty verifies empty input returns empty string.
func TestBatchRootEmpty(t *testing.T) {
	if got := BatchRoot(nil); got != "" {
		t.Errorf("empty batch_root: got %s, want empty", got)
	}
}

// TestMapV2XGatewayReasonCode verifies the C++ → canonical reason_code mapping
// (contract §9.5).
func TestMapV2XGatewayReasonCode(t *testing.T) {
	cases := []struct {
		gateway string
		want    string
	}{
		{"REPLAY_DETECTED", V2XReasonReplayAttackDetected},
		{"SENDER_REVOKED", V2XReasonSubjectRevoked},
		{"SENDER_UNTRUSTED", V2XReasonTrustScoreTooLow},
		{"CANDIDATE_TTL_EXPIRED", V2XReasonCandidateTTLExpired},
		{"THRESHOLD_NOT_MET", V2XReasonThresholdNotMet},
		{"V2X_THRESHOLD_CONFIRMED", V2XReasonThresholdConfirmed},
		{"FRESHNESS_CHECK_FAILED", "FRESHNESS_CHECK_FAILED"}, // vehicle-side-only, unchanged
		{"UNKNOWN_FUTURE_CODE", "UNKNOWN_FUTURE_CODE"},        // unknown, pass-through
	}
	for _, tc := range cases {
		got := MapV2XGatewayReasonCode(tc.gateway)
		if got != tc.want {
			t.Errorf("MapV2XGatewayReasonCode(%q): got %q, want %q", tc.gateway, got, tc.want)
		}
	}
}

// TestV2XReasonCodeCount verifies exactly 13 canonical V2X reason codes exist
// (contract §9.4).
func TestV2XReasonCodeCount(t *testing.T) {
	codes := []string{
		V2XReasonConsensusRejected, V2XReasonDeceptionDetected,
		V2XReasonReplayAttackDetected, V2XReasonSpoofingDetected,
		V2XReasonFalseReport, V2XReasonTrustScoreTooLow,
		V2XReasonSubjectRevoked, V2XReasonSubjectBanned,
		V2XReasonSubjectIsolated, V2XReasonCandidateTTLExpired,
		V2XReasonThresholdNotMet, V2XReasonWeightThresholdNotMet,
		V2XReasonThresholdConfirmed,
	}
	if len(codes) != 13 {
		t.Fatalf("expected 13 V2X reason codes, got %d", len(codes))
	}
	seen := make(map[string]bool)
	for _, c := range codes {
		if c == "" {
			t.Error("empty reason code")
		}
		if seen[c] {
			t.Errorf("duplicate reason code: %s", c)
		}
		seen[c] = true
	}
}

// TestOTAPhaseConstants verifies all OTA phases are defined (contract §7.2).
func TestOTAPhaseConstants(t *testing.T) {
	phases := []string{
		OTAPhaseInit, OTAPhaseProfileFetched, OTAPhaseManifestFetched,
		OTAPhaseManifestVerified, OTAPhaseChunkDownloading, OTAPhaseChunkVerified,
		OTAPhasePackageReassembled, OTAPhaseKeyGranted, OTAPhaseDecrypted,
		OTAPhaseInstalled, OTAPhaseEvidenceCreated, OTAPhaseAnchored, OTAPhaseFailed,
	}
	if len(phases) != 13 {
		t.Fatalf("expected 13 OTA phases, got %d", len(phases))
	}
}

// TestDigitalKeyEventConstants verifies all Digital Key events are defined
// (contract §10.3).
func TestDigitalKeyEventConstants(t *testing.T) {
	events := []string{
		DigitalKeyEventGranted, DigitalKeyEventBound,
		DigitalKeyEventAccessAllowed, DigitalKeyEventAccessDenied,
		DigitalKeyEventExpired, DigitalKeyEventRevoked,
		DigitalKeyEventReplayDetected, DigitalKeyEventEvidenceCreated,
	}
	if len(events) != 8 {
		t.Fatalf("expected 8 Digital Key events, got %d", len(events))
	}
}

// TestCommandStateConstants verifies all Command states (contract §11.2).
func TestCommandStateConstants(t *testing.T) {
	states := []string{
		CommandStatePending, CommandStateDelivering, CommandStateDelivered,
		CommandStateAcked, CommandStateRetryableFailed, CommandStateFailed,
		CommandStateTimeout,
	}
	if len(states) != 7 {
		t.Fatalf("expected 7 Command states, got %d", len(states))
	}
}

// TestErrorCodeConstants verifies all canonical error codes (contract §12).
func TestErrorCodeConstants(t *testing.T) {
	codes := []string{
		ErrProfileNotActive, ErrPublicKeyConflict, ErrGatewayIDConflict,
		ErrGatewayPublicKeyMismatch, ErrProofOfPossessionFailed,
		ErrSignatureInvalid, ErrNonceReplay, ErrVehicleRevoked,
		ErrTrustRestricted, ErrV2XParticipationDenied,
		ErrDigitalKeyExpired, ErrDigitalKeyRevoked,
		ErrOTAManifestInvalid, ErrOTAHashMismatch,
		ErrEvidenceHashChainBroken, ErrAnchorReceiptPending, ErrChainUnavailable,
	}
	if len(codes) != 17 {
		t.Fatalf("expected 17 error codes, got %d", len(codes))
	}
}

// base64Std is a tiny helper to avoid importing encoding/base64 in the test
// (keeps the test file focused on protocol semantics).
func base64Std(b []byte) string {
	const tbl = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var out []byte
	for i := 0; i < len(b); i += 3 {
		switch {
		case i+3 <= len(b):
			out = append(out,
				tbl[b[i]>>2],
				tbl[((b[i]&0x03)<<4)|(b[i+1]>>4)],
				tbl[((b[i+1]&0x0f)<<2)|(b[i+2]>>6)],
				tbl[b[i+2]&0x3f])
		case i+2 == len(b):
			out = append(out,
				tbl[b[i]>>2],
				tbl[((b[i]&0x03)<<4)|(b[i+1]>>4)],
				tbl[(b[i+1]&0x0f)<<2],
				'=')
		case i+1 == len(b):
			out = append(out,
				tbl[b[i]>>2],
				tbl[(b[i]&0x03)<<4],
				'=', '=')
		}
	}
	return string(out)
}

// sha256Hex is duplicated here to keep the test self-contained; it matches
// protocol.SHA256Hex.
func sha256Hex(s string) string {
	// Use the shared function to avoid divergence.
	return SHA256Hex([]byte(s))
}

// silence unused import warnings if hex ends up not used in a sub-test.
var _ = hex.DecodeString
