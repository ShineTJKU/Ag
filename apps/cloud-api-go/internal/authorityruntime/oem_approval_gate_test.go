package authorityruntime

import (
	"crypto/ecdsa"
	"testing"

	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

// RM2-07B OEM Approval signature — strict low-S ES256 verification, same
// discipline as the RM2-07A proposal signature (low-S mandatory, wrong key /
// tampered binding / missing material rejected).

type unitApprovalEnv struct {
	oemApproverID string
	identityID    string
	releaseID     string
	releaseDigest string
	supplierID    string
	policyVersion string
}

func newUnitApprovalEnv() unitApprovalEnv {
	return unitApprovalEnv{
		oemApproverID: "OA-UNIT-1",
		identityID:    "OEM_APPROVER_UNIT_1",
		releaseID:     "REL-UNIT-OEM-1",
		releaseDigest: "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
		supplierID:    "SUP-UNIT-OEM-1",
		policyVersion: "3",
	}
}

func envApprovalBase(e unitApprovalEnv) string {
	return oemApprovalBindingBase(e.oemApproverID, e.identityID, e.releaseID,
		e.releaseDigest, e.supplierID, e.policyVersion)
}

func sigApproval(e unitApprovalEnv, priv *ecdsa.PrivateKey) string {
	sig, err := appcrypto.SignGatewaySignature(priv, envApprovalBase(e))
	if err != nil {
		panic("sign approval: " + err.Error())
	}
	return sig
}

func TestVerifyOEMApprovalSignature_ValidLowS(t *testing.T) {
	priv, pubPEM := testOEMP256(t)
	e := newUnitApprovalEnv()
	if err := VerifyOEMApprovalSignature(e.oemApproverID, e.identityID, e.releaseID,
		e.releaseDigest, e.supplierID, e.policyVersion, pubPEM, sigApproval(e, priv)); err != nil {
		t.Fatalf("valid low-S approval signature must verify, got: %v", err)
	}
}

func TestVerifyOEMApprovalSignature_TamperedBindingDenied(t *testing.T) {
	priv, pubPEM := testOEMP256(t)
	e := newUnitApprovalEnv()
	// Tamper the release digest (wrong release) -> the signature over the
	// original base no longer matches the re-derived base.
	if err := VerifyOEMApprovalSignature(e.oemApproverID, e.identityID, e.releaseID,
		e.releaseDigest+"ff", e.supplierID, e.policyVersion, pubPEM, sigApproval(e, priv)); err == nil {
		t.Fatalf("tampered release digest (wrong release) must be denied")
	}
	// Tamper the policy version (binding change) -> denied.
	if err := VerifyOEMApprovalSignature(e.oemApproverID, e.identityID, e.releaseID,
		e.releaseDigest, e.supplierID, "4", pubPEM, sigApproval(e, priv)); err == nil {
		t.Fatalf("tampered policy_version (binding) must be denied")
	}
}

func TestVerifyOEMApprovalSignature_WrongKeyDenied(t *testing.T) {
	privA, _ := testOEMP256(t)
	_, pubB := testOEMP256(t)
	e := newUnitApprovalEnv()
	if err := VerifyOEMApprovalSignature(e.oemApproverID, e.identityID, e.releaseID,
		e.releaseDigest, e.supplierID, e.policyVersion, pubB, sigApproval(e, privA)); err == nil {
		t.Fatalf("signature from key A must NOT verify with key B")
	}
}

func TestVerifyOEMApprovalSignature_MissingMaterialDenied(t *testing.T) {
	priv, pubPEM := testOEMP256(t)
	e := newUnitApprovalEnv()
	if err := VerifyOEMApprovalSignature(e.oemApproverID, e.identityID, e.releaseID,
		e.releaseDigest, e.supplierID, e.policyVersion, "", sigApproval(e, priv)); err == nil {
		t.Fatalf("missing public key must be denied")
	}
	if err := VerifyOEMApprovalSignature(e.oemApproverID, e.identityID, e.releaseID,
		e.releaseDigest, e.supplierID, e.policyVersion, pubPEM, ""); err == nil {
		t.Fatalf("missing signature must be denied")
	}
}

// testOEMP256 returns a fresh P-256 private key + its SPKI PEM public key
// (mirrors the supplier gate's testSupplierP256 helper).
func testOEMP256(t *testing.T) (*ecdsa.PrivateKey, string) {
	t.Helper()
	return testSupplierP256(t)
}
