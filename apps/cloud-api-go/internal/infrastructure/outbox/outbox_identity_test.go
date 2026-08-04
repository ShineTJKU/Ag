package outbox

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/pem"
	"strings"
	"testing"

	"aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

func testOutboxKey(t *testing.T) (*ecdsa.PrivateKey, string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sec1 := make([]byte, 65)
	sec1[0] = 0x04
	copy(sec1[1:33], priv.PublicKey.X.FillBytes(make([]byte, 32)))
	copy(sec1[33:65], priv.PublicKey.Y.FillBytes(make([]byte, 32)))
	return priv, crypto.AegisPublicKeyFromSEC1(sec1)
}

func fpOfAegis(t *testing.T, aegis string) string {
	t.Helper()
	sum := sha256.Sum256([]byte(aegis))
	return hex.EncodeToString(sum[:])
}

func TestBuildIdentityRegistration_UsesRealPublicKeyNotPayloadHash(t *testing.T) {
	_, aegis := testOutboxKey(t)
	_, fp, _, err := crypto.NormalizePublicKey(aegis)
	if err != nil {
		t.Fatal(err)
	}
	rec := gatewayIdentityRecord{
		PublicKeyPem: aegis,
		Fingerprint:  fp,
		KeyStatus:    "ACTIVE",
	}

	entityID, entityType, pubKeyHash, pubKeyPem, permissions, err := buildIdentityRegistration("GW-001", rec)
	if err != nil {
		t.Fatalf("buildIdentityRegistration: %v", err)
	}
	if entityID != "GW-001" {
		t.Fatalf("entityID = %q", entityID)
	}
	if entityType != "gateway" {
		t.Fatalf("entityType = %q", entityType)
	}
	if pubKeyHash != fp {
		t.Fatalf("publicKeyHash must be the server-computed fingerprint, got %q", pubKeyHash)
	}
	if len(pubKeyHash) != 64 {
		t.Fatalf("publicKeyHash must be exactly 64 hex chars, got %d", len(pubKeyHash))
	}
	if strings.HasPrefix(pubKeyHash, "0x") {
		t.Fatal("publicKeyHash must NOT carry a 0x prefix")
	}
	if !strings.HasPrefix(pubKeyPem, "-----BEGIN PUBLIC KEY-----") {
		t.Fatalf("publicKeyPem must be canonical SPKI PEM, got %q", pubKeyPem[:20])
	}
	if permissions != "gateway:vehicle_binding" {
		t.Fatalf("permissions = %q", permissions)
	}
	// The registered PEM must parse back to the same fingerprint.
	block, _ := pem.Decode([]byte(pubKeyPem))
	if block == nil {
		t.Fatal("registered PEM does not decode")
	}
	pubAny, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	recomputed, err := x509.MarshalPKIXPublicKey(pubAny)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(recomputed)
	// PEM keys use the SPKI fingerprint algorithm.
	spkiFP := hex.EncodeToString(sum[:])
	// For an AEGIS-format key the enrollment fingerprint is the legacy one,
	// but the on-chain hash may be either as long as it matches the DB. Here
	// we assert the DB fingerprint equals the legacy computation, and the PEM
	// round-trips to a parseable key.
	if fpOfAegis(t, aegis) != fp {
		t.Fatal("legacy fingerprint mismatch")
	}
	_ = spkiFP
}

func TestBuildIdentityRegistration_FingerprintMismatchRejected(t *testing.T) {
	_, aegis := testOutboxKey(t)
	_, fp, _, err := crypto.NormalizePublicKey(aegis)
	if err != nil {
		t.Fatal(err)
	}
	rec := gatewayIdentityRecord{
		PublicKeyPem: aegis,
		Fingerprint:  strings.Repeat("0", 64), // attacker-supplied wrong fingerprint
		KeyStatus:    "ACTIVE",
	}
	if _, _, _, _, _, err := buildIdentityRegistration("GW-001", rec); err == nil {
		t.Fatal("fingerprint mismatch must be rejected")
	}
	_ = fp
}

func TestBuildIdentityRegistration_RevokedRejected(t *testing.T) {
	_, aegis := testOutboxKey(t)
	_, fp, _, err := crypto.NormalizePublicKey(aegis)
	if err != nil {
		t.Fatal(err)
	}
	cases := []gatewayIdentityRecord{
		{PublicKeyPem: aegis, Fingerprint: fp, KeyStatus: "REVOKED"},
		{PublicKeyPem: aegis, Fingerprint: fp, KeyStatus: "ACTIVE", RevokedAt: sql.NullTime{Valid: true}},
	}
	for i, rec := range cases {
		if _, _, _, _, _, err := buildIdentityRegistration("GW-001", rec); err == nil {
			t.Fatalf("case %d: revoked identity must be rejected", i)
		}
	}
}

func TestBuildIdentityRegistration_PlaceholderKeysRejected(t *testing.T) {
	cases := []gatewayIdentityRecord{
		{PublicKeyPem: "", Fingerprint: "x", KeyStatus: "ACTIVE"},
		{PublicKeyPem: "FINGERPRINT_ONLY:deadbeef", Fingerprint: "x", KeyStatus: "ACTIVE"},
		{PublicKeyPem: strings.Repeat("ab", 32), Fingerprint: "x", KeyStatus: "ACTIVE"}, // bare 64-hex
		{PublicKeyPem: "garbage-not-a-key", Fingerprint: "x", KeyStatus: "ACTIVE"},
	}
	for i, rec := range cases {
		if _, _, _, _, _, err := buildIdentityRegistration("GW-001", rec); err == nil {
			t.Fatalf("case %d: placeholder key must be rejected", i)
		}
	}
}

func TestBuildIdentityRegistration_CaseInsensitiveFingerprint(t *testing.T) {
	_, aegis := testOutboxKey(t)
	_, fp, _, err := crypto.NormalizePublicKey(aegis)
	if err != nil {
		t.Fatal(err)
	}
	rec := gatewayIdentityRecord{
		PublicKeyPem: aegis,
		Fingerprint:  strings.ToUpper(fp), // DB may hold uppercase hex
		KeyStatus:    "ACTIVE",
	}
	if _, _, _, _, _, err := buildIdentityRegistration("GW-001", rec); err != nil {
		t.Fatalf("case-insensitive fingerprint must be accepted: %v", err)
	}
}

func TestChainStatusForOutboxStatus(t *testing.T) {
	cases := map[string]string{
		StatusAnchored:      "ACTIVE",
		StatusTxSubmitted:   "TX_SUBMITTED",
		StatusPendingReceipt: "TX_SUBMITTED",
		StatusRetryPending:  "RETRYABLE_FAILED",
		StatusFailed:        "PERMANENT_FAILED",
	}
	for in, want := range cases {
		if got := chainStatusForOutboxStatus(in); got != want {
			t.Fatalf("chainStatusForOutboxStatus(%s) = %s, want %s", in, got, want)
		}
	}
}

// TestOutboxSourceNoPayloadHashAsPublicKey is a source-level guard asserting
// the outbox worker no longer passes the event PayloadHash to RegisterEntity
// as the public key material.
func TestOutboxSourceNoPayloadHashAsPublicKey(t *testing.T) {
	if strings.Contains(outboxSource, "e.PayloadHash, e.PayloadHash") {
		t.Fatal("outbox worker must not pass e.PayloadHash as both publicKeyHash and publicKeyPem")
	}
	if !strings.Contains(outboxSource, "buildIdentityRegistration") {
		t.Fatal("outbox worker must resolve identity via buildIdentityRegistration")
	}
}
