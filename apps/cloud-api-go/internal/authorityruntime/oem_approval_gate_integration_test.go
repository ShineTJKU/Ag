//go:build integration

// RM2-07B OEM Approval gate — real-DB acceptance matrix (Boundary B1,
// RM2_07_OTA_GOVERNANCE_SPLIT.md 07B). Verifies against the live
// aegisdrive_rm2_test database:
//
//   - OEM ACTIVE + valid low-S signature + ACTIVE OTA-domain profile + matching
//     release proposal -> APPROVED (approval recorded, proposal -> APPROVED);
//   - replay (same release_digest+supplier+policy_version already approved)
//     -> DENY REPLAY_DETECTED (card: "replay DENY");
//   - wrong release (approval release_digest != proposal digest / supplier
//     mismatch) -> DENY RELEASE_MISMATCH;
//   - admin/operator JWT session claiming an OEM -> DENY IDENTITY_TYPE_MISMATCH
//     (B1: no admin(role=oem) impersonation);
//   - REVOKED OEM + VALID signature -> DENY ELIGIBILITY_REVOKED (fail-closed:
//     the cryptographically valid signature does NOT rescue a REVOKED approver).
//
// Requires up87 (ota_approvers / ota_release_proposals / ota_release_approvals)
// + up82 (eligibility_profiles) in the DB.
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestOEMApprovalGateRealDB ./internal/authorityruntime/
package authorityruntime

import (
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func oemDSN() string {
	return supplierGateDSN()
}

func seedOEMApprover(t *testing.T, db *sql.DB, oemApproverID, identityID, status string) {
	t.Helper()
	if _, err := db.Exec(`
INSERT INTO ota_approvers (oem_approver_id, identity_id, status, eligibility_profile_id, organization_digest)
VALUES (?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE status = VALUES(status)`,
		oemApproverID, identityID, status, "ep-"+identityID, "0xorg-"+identityID); err != nil {
		t.Fatalf("seed oem approver %s: %v", oemApproverID, err)
	}
}

func seedOEMEligibility(t *testing.T, db *sql.DB, profileID, subjectID, status string) {
	t.Helper()
	now := time.Now().UTC()
	if _, err := db.Exec(`
INSERT INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status, valid_from, valid_until, version, policy_version, profile_digest)
VALUES (?, ?, 'OEM_APPROVER', 'ota', ?, ?, DATE_ADD(?, INTERVAL 30 DAY), 1, 1, '0xoem')`,
		profileID, subjectID, status, now.Add(-24*time.Hour), now); err != nil {
		t.Fatalf("seed oem eligibility %s: %v", profileID, err)
	}
}

func seedReleaseProposal(t *testing.T, db *sql.DB, proposalID, releaseID, supplierID, identityID, digest, status string) {
	t.Helper()
	if _, err := db.Exec(`
INSERT INTO ota_release_proposals (proposal_id, release_id, supplier_id, identity_id, release_digest, status)
VALUES (?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE status = VALUES(status), release_digest = VALUES(release_digest)`,
		proposalID, releaseID, supplierID, identityID, digest, status); err != nil {
		t.Fatalf("seed release proposal %s: %v", proposalID, err)
	}
}

func oemApprovalParams(oemApproverID, identityID, releaseID, digest, supplierID string, policy int64, pubPEM, sigHex string) OEMApprovalParams {
	return OEMApprovalParams{
		OEMApproverID: oemApproverID, IdentityID: identityID,
		ReleaseID: releaseID, ReleaseDigest: digest, SupplierID: supplierID,
		PolicyVersion: policy, ApprovalID: "AP-" + releaseID + "-" + oemApproverID,
		PublicKeyPEM: pubPEM, SignatureHex: sigHex,
	}
}

func TestOEMApprovalGateRealDB(t *testing.T) {
	db, err := sql.Open("mysql", oemDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	ctx := context.Background()
	gate := &OEMApprovalGate{DB: db}

	suffix := time.Now().UTC().Format("150405")
	oemActive := "OA-GATE-" + suffix
	oemRevoked := "OA-GATE-RVK-" + suffix
	identityActive := "OEM_APPROVER_GATE_A_" + suffix
	identityRevoked := "OEM_APPROVER_GATE_R_" + suffix
	releaseID := "REL-OEM-GATE-" + suffix
	supplierID := "SUP-OEM-GATE-" + suffix
	digest := "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"

	privActive, pubActive := testOEMP256(t)
	privRevoked, pubRevoked := testOEMP256(t)

	sigFor := func(priv *ecdsa.PrivateKey, oid, iid, rel, dig, sup string, pv int64) string {
		// Reuse the low-S signer on the canonical binding base.
		base := oemApprovalBindingBase(oid, iid, rel, dig, sup, itoa(pv))
		return hexEnc(sigLowS(priv, base))
	}

	// ---- case1: OEM ACTIVE + valid sig + ACTIVE eligibility + matching proposal -> APPROVED ----
	seedOEMApprover(t, db, oemActive, identityActive, "ACTIVE")
	seedOEMEligibility(t, db, "ep-"+identityActive, identityActive, "ACTIVE")
	seedReleaseProposal(t, db, "P-" + releaseID, releaseID, supplierID, "SUPPLIER_" + suffix, digest, "OPEN")
	sigA := sigFor(privActive, oemActive, identityActive, releaseID, digest, supplierID, 2)
	res, err := gate.AuthorizeApproval(ctx, false, oemApprovalParams(oemActive, identityActive, releaseID, digest, supplierID, 2, pubActive, sigA))
	if err != nil {
		t.Fatalf("case1: unexpected error: %v", err)
	}
	if !res.Allowed {
		t.Fatalf("case1: OEM ACTIVE + valid sig + ACTIVE eligibility + matching proposal must APPROVE, got %+v", res)
	}
	if res.ApprovalID == "" {
		t.Fatalf("case1: approved approval must record an approval_id")
	}
	// proposal advanced to APPROVED.
	var propStatus string
	if err := db.QueryRow(`SELECT status FROM ota_release_proposals WHERE release_id = ?`, releaseID).Scan(&propStatus); err != nil {
		t.Fatalf("case1: read proposal status: %v", err)
	}
	if propStatus != "APPROVED" {
		t.Fatalf("case1: proposal must be APPROVED after OEM approval, got %s", propStatus)
	}

	// ---- case2: REPLAY (same binding already approved) -> DENY REPLAY_DETECTED ----
	sigA2 := sigFor(privActive, oemActive, identityActive, releaseID, digest, supplierID, 2)
	res, err = gate.AuthorizeApproval(ctx, false, oemApprovalParams(oemActive, identityActive, releaseID, digest, supplierID, 2, pubActive, sigA2))
	if err != nil {
		t.Fatalf("case2: unexpected error: %v", err)
	}
	if res.Allowed || res.Reason != OEMReasonReplayDetected {
		t.Fatalf("case2: replay of the same approval binding must DENY REPLAY_DETECTED, got %+v", res)
	}

	// ---- case3: WRONG RELEASE (approval digest != proposal digest) -> DENY RELEASE_MISMATCH ----
	wrongDigest := "0" + digest[1:]
	res, err = gate.AuthorizeApproval(ctx, false,
		oemApprovalParams(oemActive, identityActive, releaseID, wrongDigest, supplierID, 2, pubActive,
			sigFor(privActive, oemActive, identityActive, releaseID, wrongDigest, supplierID, 2)))
	if err != nil {
		t.Fatalf("case3: unexpected error: %v", err)
	}
	if res.Allowed || res.Reason != OEMReasonReleaseMismatch {
		t.Fatalf("case3: wrong release digest must DENY RELEASE_MISMATCH, got %+v", res)
	}

	// ---- case4: admin JWT session claiming an OEM -> DENY IDENTITY_TYPE_MISMATCH ----
	// Use a fresh binding so the replay guard does not interfere with the
	// identity-type verdict being observed.
	sigAdmin := sigFor(privActive, oemActive, identityActive, releaseID, digest, supplierID, 5)
	res, err = gate.AuthorizeApproval(ctx, true,
		oemApprovalParams(oemActive, identityActive, releaseID, digest, supplierID, 5, pubActive, sigAdmin))
	if err != nil {
		t.Fatalf("case4: unexpected error: %v", err)
	}
	if res.Allowed || res.Reason != OEMReasonIdentityTypeMismatch {
		t.Fatalf("case4: admin impersonation must DENY with IDENTITY_TYPE_MISMATCH, got %+v", res)
	}

	// ---- case5: REVOKED OEM + VALID signature -> DENY ELIGIBILITY_REVOKED (fail-closed) ----
	releaseR := "REL-OEM-GATE-RVK-" + suffix
	sigR := sigFor(privRevoked, oemRevoked, identityRevoked, releaseR, digest, supplierID, 1)
	seedOEMApprover(t, db, oemRevoked, identityRevoked, "REVOKED")
	seedOEMEligibility(t, db, "ep-"+identityRevoked, identityRevoked, "ACTIVE")
	seedReleaseProposal(t, db, "P-" + releaseR, releaseR, supplierID, "SUPPLIER_" + suffix, digest, "OPEN")
	res, err = gate.AuthorizeApproval(ctx, false,
		oemApprovalParams(oemRevoked, identityRevoked, releaseR, digest, supplierID, 1, pubRevoked, sigR))
	if err != nil {
		t.Fatalf("case5: unexpected error: %v", err)
	}
	if res.Allowed {
		t.Fatalf("case5: REVOKED OEM must DENY even with a VALID signature")
	}
	if res.Reason != OEMReasonEligibilityRevoked {
		t.Fatalf("case5: want ELIGIBILITY_REVOKED, got %s", res.Reason)
	}
	if !res.SignatureValid {
		t.Fatalf("case5: deny must record the signature was VALID (fail-closed, not a verify failure)")
	}
}

// ---- helpers (mirror supplier gate test utilities) ----

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		return "-" + string(b)
	}
	return string(b)
}

func hexEnc(b []byte) string {
	return hex.EncodeToString(b)
}

func sigLowS(priv *ecdsa.PrivateKey, base string) []byte {
	d := sha256.Sum256([]byte(base))
	sig, err := signLowSASN1(priv, d[:])
	if err != nil {
		panic("signLowS: " + err.Error())
	}
	return sig
}
