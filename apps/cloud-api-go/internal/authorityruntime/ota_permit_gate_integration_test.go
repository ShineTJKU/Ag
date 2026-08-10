//go:build integration

// RM2-07D Pre-State + OTAPermit gate — real-DB acceptance matrix
// (RM2_07_OTA_GOVERNANCE_SPLIT.md 07D, RM2-D2 §52-54). Verifies against the
// live aegisdrive_rm2_test database (schema must be migrated up to up89):
//
//	  Happy path:
//	    Supplier ACTIVE + OEM approver ACTIVE + release target BOUND + release
//	    approval APPROVED + KERI checkpoint FINALIZED + pre-state RECORDED +
//	    OTA_PERMIT_ISSUE ALLOW decision -> permit ISSUED (P-256 low-S signed,
//	    persisted to ota_permits, digest deterministic, signature re-verifies
//	    from the persisted row).
//
//	  Fail-closed negatives (each must DENY — 不可歧义):
//	    1. KERI checkpoint missing (B3) at pre-state record -> CHECKPOINT_INVALID;
//	    2. KERI checkpoint DISPUTED after a pre-state is recorded -> issue DENY
//	       CHECKPOINT_INVALID (B3);
//	    3. pre-state EXPIRED -> PRE_STATE_EXPIRED;
//	    4. decision DENY -> DECISION_DENIED.
//
//		$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//		go test -tags=integration -run TestOTAPermitGateRealDB ./internal/authorityruntime/
package authorityruntime

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/authorization"
	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

func TestOTAPermitGateRealDB(t *testing.T) {
	db, err := sql.Open("mysql", permitGateDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql up + up89 migrated): %v", err)
	}
	ctx := context.Background()
	now := time.Now().UTC()

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer := OTAPermitSigner{PrivateKey: priv, KeyID: "test-cloud-permit", TTL: 10 * time.Minute}
	gate := &OTAPermitGate{DB: db, Signer: signer, Now: func() time.Time { return now }}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	sup := "SUP-P-" + suffix
	oem := "OEM-P-" + suffix
	checkpoint := hexID("ckpt-" + suffix)
	rel := "REL-P-" + suffix
	target := "TGT-P-" + suffix
	ap := "AP-P-" + suffix
	ps := "PS-P-" + suffix
	op := "OP-P-" + suffix
	decisionID := "DEC-P-" + suffix

	seedKeyStateCheckpoint(t, db, checkpoint, "FINALIZED")
	seedSupplier(t, db, sup, "SUP_PID_"+suffix, "ACTIVE")
	seedOEMApprover(t, db, oem, "OEM_PID_"+suffix, "ACTIVE")
	seedOEMEligibility(t, db, "ep-oem-"+suffix, "OEM_PID_"+suffix, "ACTIVE")
	seedReleaseProposalApproved(t, db, rel, sup, ap)
	seedTargetBound(t, db, target, rel, sup)
	seedDecision(t, db, decisionID, op, string(authorization.ActionOTAPermitIssue), string(authorization.DecisionAllow), "3")

	// Pre-state via the gate (B3: a FINALIZED checkpoint allows record).
	psRes, err := gate.RecordPreState(ctx, PreStateParams{
		PreStateID: ps, OperationID: op + "-ps", VehicleID: "V-P-" + suffix, GatewayID: "G-P-" + suffix,
		CapabilityEpoch: 3, EligibilityVersion: "elig:3", KernelStateDigest: "0xkernel",
		ControlCheckpointRef: checkpoint, ExpiresAt: now.Add(30 * time.Minute),
	})
	if err != nil {
		t.Fatalf("RecordPreState: %v", err)
	}
	if !psRes.Allowed {
		t.Fatalf("RecordPreState must be allowed with FINALIZED checkpoint, got %s", psRes.Reason)
	}

	// Happy path: issue the permit.
	permitID := "permit-" + suffix
	res, err := gate.IssuePermit(ctx, OTAPermitIssuerParams{
		PermitID: permitID, OperationID: op, AuthorizationDecisionID: decisionID,
		TargetECUID: target, ReleaseID: rel, ReleaseApprovalID: ap, PreStateID: ps,
		SupplierID: sup, OEMApproverID: oem, PolicyVersion: "v1",
		BindingVersions: []string{"b:1"}, Restrictions: []string{"r:ota"},
	})
	if err != nil {
		t.Fatalf("IssuePermit happy path: %v", err)
	}
	if !res.Allowed || res.PermitID == "" || res.SignatureHex == "" {
		t.Fatalf("permit should be issued, got allowed=%v reason=%s", res.Allowed, res.Reason)
	}
	assertPermitRow(t, db, permitID, "ACTIVE")
	verifyPermitSignatureFromDB(t, db, permitID, &priv.PublicKey)

	// ---- negative: B3 missing checkpoint at pre-state record ----
	badPs := "PS-BAD-" + suffix
	badRes, err := gate.RecordPreState(ctx, PreStateParams{
		PreStateID: badPs, OperationID: op + "-psbad", VehicleID: "V-P-" + suffix, GatewayID: "G-P-" + suffix,
		CapabilityEpoch: 3, KernelStateDigest: "0xk",
		ControlCheckpointRef: "0x000000000000000000000000deadbeef",
		ExpiresAt:            now.Add(5 * time.Minute)})
	if err != nil {
		t.Fatalf("RecordPreState bad checkpoint: %v", err)
	}
	if badRes.Allowed || badRes.Reason != OTAPermitReasonCheckpointInvalid {
		t.Fatalf("missing checkpoint must DENY CHECKPOINT_INVALID, got allowed=%v reason=%s", badRes.Allowed, badRes.Reason)
	}

	// ---- negative: B3 checkpoint invalidated after record -> issue DENY ----
	ps2 := "PS-2-" + suffix
	if _, err := gate.RecordPreState(ctx, PreStateParams{
		PreStateID: ps2, OperationID: op + "-ps2", VehicleID: "V-P2-" + suffix, GatewayID: "G-P2-" + suffix,
		CapabilityEpoch: 3, KernelStateDigest: "0xk", ControlCheckpointRef: checkpoint,
		ExpiresAt: now.Add(30 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE key_state_checkpoints SET status='DISPUTED' WHERE checkpoint_id = UNHEX(?)`, checkpoint); err != nil {
		t.Fatal(err)
	}
	res2, err := gate.IssuePermit(ctx, OTAPermitIssuerParams{
		PermitID: "permit-badckpt-" + suffix, OperationID: op + "-b", AuthorizationDecisionID: decisionID,
		TargetECUID: target, ReleaseID: rel, ReleaseApprovalID: ap, PreStateID: ps2,
		SupplierID: sup, OEMApproverID: oem, PolicyVersion: "v1"})
	if err != nil {
		t.Fatalf("disputed checkpoint must DENY (not error), got err: %v", err)
	}
	if res2.Allowed || res2.Reason != OTAPermitReasonCheckpointInvalid {
		t.Fatalf("disputed checkpoint must DENY CHECKPOINT_INVALID, got allowed=%v reason=%s", res2.Allowed, res2.Reason)
	}
	if _, err := db.Exec(`UPDATE key_state_checkpoints SET status='FINALIZED' WHERE checkpoint_id = UNHEX(?)`, checkpoint); err != nil {
		t.Fatal(err)
	}

	// ---- negative: expired pre-state ----
	psExp2 := "PS-EXP2-" + suffix
	if _, err := gate.RecordPreState(ctx, PreStateParams{
		PreStateID: psExp2, OperationID: op + "-psexp2", VehicleID: "V-P4-" + suffix, GatewayID: "G-P4-" + suffix,
		CapabilityEpoch: 3, KernelStateDigest: "0xk", ControlCheckpointRef: checkpoint,
		ExpiresAt: now.Add(30 * time.Minute)}); err != nil {
		t.Fatalf("seed then backdate: %v", err)
	}
	if _, err := db.Exec(`UPDATE ota_pre_state_snapshots SET expires_at = ? WHERE pre_state_id = ?`, now.Add(-1*time.Minute).UTC(), psExp2); err != nil {
		t.Fatal(err)
	}
	resExp, err := gate.IssuePermit(ctx, OTAPermitIssuerParams{
		PermitID: "permit-exp-" + suffix, OperationID: op + "-exp", AuthorizationDecisionID: decisionID,
		TargetECUID: target, ReleaseID: rel, ReleaseApprovalID: ap, PreStateID: psExp2,
		SupplierID: sup, OEMApproverID: oem, PolicyVersion: "v1"})
	if err != nil {
		t.Fatalf("expired pre-state must DENY not error: %v", err)
	}
	if resExp.Allowed || resExp.Reason != OTAPermitReasonPreStateExpired {
		t.Fatalf("expired pre-state must DENY PRE_STATE_EXPIRED, got %v", resExp.Reason)
	}

	// ---- negative: decision DENY ----
	deniedOp := op + "-d"
	seedDecision(t, db, "DEC-DENY-"+suffix, deniedOp, string(authorization.ActionOTAPermitIssue),
		string(authorization.DecisionDeny), "1")
	psD := "PS-D-" + suffix
	if _, err := gate.RecordPreState(ctx, PreStateParams{
		PreStateID: psD, OperationID: deniedOp + "-ps", VehicleID: "V-P5-" + suffix, GatewayID: "G-P5-" + suffix,
		CapabilityEpoch: 3, KernelStateDigest: "0xk", ControlCheckpointRef: checkpoint,
		ExpiresAt: now.Add(30 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	resD, err := gate.IssuePermit(ctx, OTAPermitIssuerParams{
		PermitID: "permit-denied-" + suffix, OperationID: deniedOp, AuthorizationDecisionID: "DEC-DENY-" + suffix,
		TargetECUID: target, ReleaseID: rel, ReleaseApprovalID: ap, PreStateID: psD,
		SupplierID: sup, OEMApproverID: oem, PolicyVersion: "v1"})
	if err != nil {
		t.Fatalf("DENY decision must DENY not error: %v", err)
	}
	if resD.Allowed || resD.Reason != OTAPermitReasonDecisionDenied {
		t.Fatalf("DENY decision must yield DECISION_DENIED, got %v", resD.Reason)
	}
}

// ---- helpers ----

func hexID(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func seedKeyStateCheckpoint(t *testing.T, db *sql.DB, idHex, status string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO key_state_checkpoints
		(checkpoint_id, subject_id, aid, sequence_number, event_digest, current_control_key_hash, state_digest, status)
		VALUES (UNHEX(?), 'SUB', 'AID', 1, '0xe', '0xk', '0xs', ?)
		ON DUPLICATE KEY UPDATE status = VALUES(status)`, idHex, status); err != nil {
		t.Fatalf("seed key_state_checkpoints %s: %v", status, err)
	}
}

func seedReleaseProposalApproved(t *testing.T, db *sql.DB, rel, sup, ap string) {
	t.Helper()
	var propCount int
	_ = db.QueryRow(`SELECT COUNT(*) FROM ota_release_proposals WHERE release_id = ?`, rel).Scan(&propCount)
	if propCount == 0 {
		if _, err := db.Exec(`INSERT INTO ota_release_proposals
			(proposal_id, release_id, supplier_id, identity_id, release_digest, status)
			VALUES (?, ?, ?, ?, ?, 'APPROVED')`, "prop-"+rel, rel, sup, "SUP_PID", hexID("rel-"+rel)); err != nil {
			t.Fatalf("seed release proposal: %v", err)
		}
	}
	if _, err := db.Exec(`INSERT INTO ota_release_approvals
		(approval_id, release_id, supplier_id, release_digest, policy_version, oem_approver_id, identity_id, decision, approval_replay_guard)
		VALUES (?, ?, ?, ?, 1, 'OEM', 'OEM_PID', 'APPROVED', CONCAT(?, ',', ?))
		ON DUPLICATE KEY UPDATE decision='APPROVED'`,
		ap, rel, sup, hexID("rel-"+rel), rel, sup); err != nil {
		t.Fatalf("seed release approval: %v", err)
	}
}

func seedTargetBound(t *testing.T, db *sql.DB, target, rel, sup string) {
	t.Helper()
	if _, err := db.Exec(`INSERT IGNORE INTO ota_target_ecus
		(target_id, release_id, release_digest, supplier_id, target_vehicle, target_ecu,
		 hardware_profile_sha256, from_version, to_version, compatibility_digest, status)
		VALUES (?, ?, ?, ?, 'V', 'ecu-adas', 'hw', '1.0.0', '1.1.0', '0xcompat', 'BOUND')`,
		target, rel, hexID("rel-"+rel), sup); err != nil {
		t.Fatalf("seed target bound: %v", err)
	}
}

func seedDecision(t *testing.T, db *sql.DB, decisionID, op, actionType, decision, capRef string) {
	t.Helper()
	now := time.Now().UTC()
	snapID := "snap-" + decisionID
	refs, _ := json.Marshal(map[string]any{
		"control_state_ref": "0xctl", "identity_ref": "0xid", "binding_refs": []string{"b:1"},
		"eligibility_ref": "elig:3", "capability_ref": capRef, "trust_ref": "0xt", "risk_ref": "0xr",
	})
	snapDigest := "0x" + strings.Repeat("c", 64)
	if _, err := db.Exec(`INSERT IGNORE INTO authority_snapshots
		(snapshot_id, operation_id, control_digest, capability_digest, policy_version, decision, reason_root, snapshot_digest)
		VALUES (?, ?, '0xctl', '0xcap', 'v1', ?, '0xreason', ?)`,
		snapID, op, decision, snapDigest); err != nil {
		t.Fatalf("seed authority_snapshots: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO authorization_decisions
		(decision_id, operation_id, action_type, decision, refs_json, authority_snapshot_digest, policy_version, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 'v1', ?)
		ON DUPLICATE KEY UPDATE decision = VALUES(decision)`,
		decisionID, op, actionType, decision, string(refs), snapDigest, now); err != nil {
		t.Fatalf("seed authorization_decisions: %v", err)
	}
}

func assertPermitRow(t *testing.T, db *sql.DB, permitID, status string) {
	t.Helper()
	var s string
	err := db.QueryRow(`SELECT status FROM ota_permits WHERE permit_id = ?`, permitID).Scan(&s)
	if err != nil || s != status {
		t.Fatalf("ota_permits row for %s: want status %s, got %v/%q", permitID, status, err, s)
	}
}

// verifyPermitSignatureFromDB rebuilds the canonical signing base from the
// persisted ota_permits row plus the same binding/restriction arrays the gate
// stored, then checks the stored signature against the Cloud Authority public
// key. Proves the persisted permit is untampered and low-S signed by the key.
func verifyPermitSignatureFromDB(t *testing.T, db *sql.DB, permitID string, pub *ecdsa.PublicKey) {
	t.Helper()
	var opID, decID, tgtID, relID, apID, psID, supID, oemID, ctlDigest, eligV, policy, sig string
	var binds, rest string
	var kss, capEpoch int64
	var issuedAt, expiresAt time.Time
	var storedDigest string
	err := db.QueryRow(`SELECT operation_id, authorization_decision_id, target_ecu_id, release_id,
		release_approval_id, pre_state_id, supplier_id, oem_approver_id, control_state_digest,
		key_state_sequence, capability_epoch, eligibility_version, binding_versions, restrictions,
		issued_at, expires_at, policy_version, permit_digest, signature
		FROM ota_permits WHERE permit_id = ?`, permitID).
		Scan(&opID, &decID, &tgtID, &relID, &apID, &psID, &supID, &oemID, &ctlDigest,
			&kss, &capEpoch, &eligV, &binds, &rest, &issuedAt, &expiresAt, &policy, &storedDigest, &sig)
	if err != nil {
		t.Fatalf("read permit %s for verification: %v", permitID, err)
	}
	var bindsArr, restArr []string
	_ = json.Unmarshal([]byte(binds), &bindsArr)
	_ = json.Unmarshal([]byte(rest), &restArr)
	p := &issuedPermit{
		PermitID: permitID, OperationID: opID, AuthorizationDecisionID: decID,
		TargetECUID: tgtID, ReleaseID: relID, ReleaseApprovalID: apID, PreStateID: psID,
		SupplierID: supID, OEMApproverID: oemID, ControlStateDigest: ctlDigest,
		KeyStateSequence: kss, CapabilityEpoch: capEpoch, EligibilityVersion: eligV,
		BindingVersions: bindsArr, Restrictions: restArr,
		IssuedAt: issuedAt.UTC(), ExpiresAt: expiresAt.UTC(), PolicyVersion: policy,
		SignerKeyID: "test-cloud-permit",
	}
	if p.digest() != storedDigest {
		t.Fatalf("reconstructed permit digest %s != stored %s (signing base mismatch)", p.digest(), storedDigest)
	}
	if err := appcrypto.VerifyGatewaySignature(pub, p.signingBase(), sig); err != nil {
		t.Fatalf("persisted permit %s signature does NOT verify: %v", permitID, err)
	}
}

// permitGateDSN pins loc=UTC so the persisted DATETIME issued_at/expires_at
// (stored as UTC wall-clock by the gate) round-trip to the SAME epoch the
// gate signed — otherwise go-sql-driver's default Local parse shifts the
// reconstructed issued/expires and the signing base no longer matches.
func permitGateDSN() string {
	dsn := supplierGateDSN()
	sep := "?"
	if idx := strings.Index(dsn, "?"); idx >= 0 {
		sep = "&"
	}
	return dsn + sep + "loc=UTC"
}
