package authorityruntime

import (
	"testing"
	"time"

	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

// ota_permit_gate_test.go — RM2-07D unit tests for the OTAPermit signer,
// canonical signing base and digest determinism. The unambiguous-issue contract
// is: the exact same fields ALWAYS produce the same signing base + digest, and
// ANY field substitution produces a DIFFERENT digest (tamper-evidence). The
// full DB-backed permit chain is exercised in the integration test.

func TestParseP256KeyHexAcceptsDevKey(t *testing.T) {
	priv, err := ParseP256KeyHex(DevPermitSignerKeyHex)
	if err != nil {
		t.Fatalf("parse dev P-256 key: %v", err)
	}
	if priv.Curve == nil || priv.D == nil || priv.X == nil || priv.Y == nil {
		t.Fatalf("invalid parsed key: %+v", priv)
	}
}

func TestParseP256KeyHexRejectsBad(t *testing.T) {
	for _, bad := range []string{"", "0x", "zz", "0x1234"} {
		if _, err := ParseP256KeyHex(bad); err == nil {
			t.Fatalf("ParseP256KeyHex(%q) must fail closed", bad)
		}
	}
}

func TestMustPermitSignerBuildsWorkingSigner(t *testing.T) {
	signer := MustPermitSigner("")
	if signer.PrivateKey == nil || signer.KeyID == "" || signer.TTL <= 0 {
		t.Fatalf("MustPermitSigner default must build a working signer, got %+v", signer)
	}
	// The default signer must be able to sign + verify (low-S) via the shared
	// gateway-signature infrastructure.
	p := &issuedPermit{PermitID: "p1", OperationID: "op1", AuthorizationDecisionID: "d1",
		TargetECUID: "t1", ReleaseID: "r1", ReleaseApprovalID: "a1", PreStateID: "ps1",
		SupplierID: "s1", OEMApproverID: "o1", ControlStateDigest: "0xctl",
		KeyStateSequence: 7, CapabilityEpoch: 3, EligibilityVersion: "elig:v1",
		BindingVersions: []string{"b1", "b2"}, Restrictions: []string{"restrict:a"},
		IssuedAt: time.Unix(1_700_000_000, 0).UTC(), ExpiresAt: time.Unix(1_700_000_600, 0).UTC(),
		PolicyVersion: "v1", SignerKeyID: signer.KeyID}
	sig, err := appcrypto.SignGatewaySignature(signer.PrivateKey, p.signingBase())
	if err != nil {
		t.Fatalf("sign permit: %v", err)
	}
	if err := appcrypto.VerifyGatewaySignature(&signer.PrivateKey.PublicKey, p.signingBase(), sig); err != nil {
		t.Fatalf("verify permit signature: %v", err)
	}
}

func TestPermitSigningBaseIsDeterministicAndTamperEvident(t *testing.T) {
	mk := func(id string) *issuedPermit {
		return &issuedPermit{PermitID: id, OperationID: "op1", AuthorizationDecisionID: "d1",
			TargetECUID: "t1", ReleaseID: "r1", ReleaseApprovalID: "a1", PreStateID: "ps1",
			SupplierID: "s1", OEMApproverID: "o1", ControlStateDigest: "0xctl",
			KeyStateSequence: 7, CapabilityEpoch: 3, EligibilityVersion: "elig:v1",
			BindingVersions: []string{"b1", "b2"}, Restrictions: []string{"restrict:a"},
			IssuedAt: time.Unix(1_700_000_000, 0).UTC(), ExpiresAt: time.Unix(1_700_000_600, 0).UTC(),
			PolicyVersion: "v1", SignerKeyID: "cloud-authority-permit-p256"}
	}
	baseA := mk("permit-A").signingBase()
	baseA2 := mk("permit-A").signingBase()
	if baseA != baseA2 {
		t.Fatalf("signing base must be deterministic (same fields -> same base)")
	}
	if mk("permit-A").digest() != mk("permit-A").digest() {
		t.Fatalf("digest must be deterministic")
	}
	// Any bound-field substitution must change the digest (unambiguous.
	if mk("permit-A").digest() == mk("permit-B").digest() {
		t.Fatalf("permit_id substitution must change the digest")
	}
	tampered := mk("permit-A")
	tampered.CapabilityEpoch = 99
	if tampered.digest() == mk("permit-A").digest() {
		t.Fatalf("capability_epoch substitution must change the digest (unambiguous)")
	}
	tampered2 := mk("permit-A")
	tampered2.TargetECUID = "t-OTHER"
	if tampered2.digest() == mk("permit-A").digest() {
		t.Fatalf("target_ecu substitution must change the digest (unambiguous)")
	}
	// Binding-version order must not matter (sorted), but a different SET must.
	ordered := mk("permit-A")
	reversed := mk("permit-A")
	reversed.BindingVersions = []string{"b2", "b1"}
	if ordered.signingBase() != reversed.signingBase() {
		t.Fatalf("binding_versions order must be canonicalized (sorted did not)")
	}
	subset := mk("permit-A")
	subset.BindingVersions = []string{"b1"}
	if subset.digest() == mk("permit-A").digest() {
		t.Fatalf("binding_versions set difference must change the digest")
	}
}

func TestOTAPermitReasonLabelsExist(t *testing.T) {
	// Guard that fail-closed reasons are all defined (compile-time contract).
	for _, r := range []OTAPermitReason{
		OTAPermitReasonPreStateInvalid, OTAPermitReasonPreStateExpired,
		OTAPermitReasonDecisionInvalid, OTAPermitReasonDecisionDenied,
		OTAPermitReasonTargetBinding, OTAPermitReasonApprovalInvalid,
		OTAPermitReasonSupplierRevoked, OTAPermitReasonOEMRevoked,
		OTAPermitReasonCheckpointInvalid, OTAPermitReasonContextIncomplete,
		OTAPermitReasonUnavailable,
	} {
		if r == "" {
			t.Fatalf("a fail-closed OTA permit reason constant is empty")
		}
	}
}
