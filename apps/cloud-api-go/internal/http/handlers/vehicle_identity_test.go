package handlers

import (
	_ "embed"
	"strings"
	"testing"
)

//go:embed vehicle.go
var vehicleSourceIdentity string

//go:embed governance.go
var governanceSourceIdentity string

// These are SOURCE-LEVEL regression guards for CLOUD-CHAIN-R2-IDENTITY-
// REMEDIATION. Behavior of the normalization itself is covered by the real
// crypto tests (internal/infrastructure/crypto/public_key_test.go) and the
// outbox buildIdentityRegistration tests; the enrollment handler requires a
// live MySQL + GatewaySignature middleware for a full behavioral test, which
// is BLOCKED in this environment (see evidence/09_live_environment_status.md).

func enrollGatewayBody(t *testing.T) string {
	t.Helper()
	idx := strings.Index(vehicleSourceIdentity, "func (h *Handlers) EnrollGateway")
	if idx < 0 {
		t.Fatal("EnrollGateway not found")
	}
	body := vehicleSourceIdentity[idx:]
	if next := strings.Index(body[1:], "\nfunc "); next >= 0 {
		body = body[:next+1]
	}
	return body
}

// TestEnrollmentRejectsFingerprintOnly verifies the FINGERPRINT_ONLY fallback
// (hashing an identity instead of a real key) has been removed.
func TestEnrollmentRejectsFingerprintOnly(t *testing.T) {
	body := enrollGatewayBody(t)
	if strings.Contains(body, "identityAlgorithm = \"FINGERPRINT_ONLY\"") {
		t.Fatal("FINGERPRINT_ONLY fallback must be removed from enrollment")
	}
	if !strings.Contains(body, "PUBLIC_KEY_REQUIRED") {
		t.Fatal("enrollment must require a real public key")
	}
}

// TestEnrollmentVerifiesDeclaredFingerprint verifies the server recomputes the
// fingerprint and rejects mismatches instead of trusting the declared value.
func TestEnrollmentVerifiesDeclaredFingerprint(t *testing.T) {
	body := enrollGatewayBody(t)
	if !strings.Contains(body, "FINGERPRINT_MISMATCH") {
		t.Fatal("enrollment must reject declared-fingerprint mismatches")
	}
	if !strings.Contains(body, "NormalizePublicKey") {
		t.Fatal("enrollment must normalize the public key server-side")
	}
	if !strings.Contains(body, "FingerprintMatches") {
		t.Fatal("enrollment must compare declared vs recomputed fingerprint")
	}
}

// TestEnrollmentNoFabricatedTxHash verifies the fake local tx hash branch is
// gone and ACTIVE cannot be set by enrollment alone.
func TestEnrollmentNoFabricatedTxHash(t *testing.T) {
	body := enrollGatewayBody(t)
	for _, forbidden := range []string{
		"deterministic local tx marker",
		"bindingStatus = \"ACTIVE\"", // only the outbox writeback may set ACTIVE
	} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("enrollment must not contain %q", forbidden)
		}
	}
	if !strings.Contains(body, "EnqueueWithPayloadTx") {
		t.Fatal("enrollment must enqueue the outbox event inside the transaction")
	}
}

// TestEnrollmentPersistsExplicitLifecycleState verifies the up50 lifecycle
// columns are explicitly written (not left at their ACTIVE defaults).
func TestEnrollmentPersistsExplicitLifecycleState(t *testing.T) {
	body := enrollGatewayBody(t)
	for _, field := range []string{"binding_status", "trust_status", "chain_registration_status"} {
		if !strings.Contains(body, field) {
			t.Fatalf("enrollment INSERT must persist %s explicitly", field)
		}
	}
}

// TestGovernanceNo0xPrefix verifies the governance manual registration no
// longer sends a 0x-prefixed publicKeyHash (66 chars -> contract revert).
func TestGovernanceNo0xPrefix(t *testing.T) {
	if strings.Contains(governanceSourceIdentity, "\"0x\" + hex.EncodeToString(pubKeyHash[:])") {
		t.Fatal("governance must not 0x-prefix the publicKeyHash")
	}
	if !strings.Contains(governanceSourceIdentity, "NormalizePublicKey") {
		t.Fatal("governance registration must normalize the public key")
	}
	if !strings.Contains(governanceSourceIdentity, "onChainStatus = \"skipped\"") {
		t.Fatal("governance registration must skip on-chain registration when no public key is supplied")
	}
}
