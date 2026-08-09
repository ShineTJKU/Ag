//go:build integration

// e2e_integration_test.go — G7-E2E OTA production closed-loop, real-DB (V2.9.2
// §100.1 P0-4 + §101.1 G7-E2E).
//
// Drives the SAME production orchestrator (internal/ota.E2EOrchestrator) across
// the full §100.1 chain against the isolated test MySQL:
//
//	authorize (IssuePermit) -> §20.2 O13 -> data plane -> §20.3 O24
//	-> Gateway/ECU receipt -> evidencev29 evidence+anchor -> settlement
//	-> TransitionCoordinator feedback -> TrustEvent "next version"
//	-> AuditReconstructionBundle rebuild from operation_id.
//
// Three G7-E2E paths:
//  1. NORMAL  — permit + both gates ALLOW + receipt matches      -> SETTLED_TRUSTED.
//  2. ATTACK  — gateway Binding replaced after permit issuance   -> O24 DENY
//     (check 3/7), fail-closed refusal, SUSPEND_CAPABILITY feedback.
//  3. FAILURE — receipt post-state mismatch after ALLOW gates     -> fail-closed,
//     untrusted settlement + restrictive feedback.
//
// Real-DB: each stage is persisted (evidence_events/evidence_anchors,
// settlement_provenance_verification keyed by operation_id, trust_events) and
// re-read to prove persistence. Chain-finality uses the explicit "明确归档证据"
// path: an archived chain reader (committed archive of finalized on-chain
// state), matching the projection-test precedent. Live-Besu remains BLOCKED.
//
// REQUIRES: real MySQL via $AEGIS_TEST_MYSQL_DSN (default RM2 isolated test DB).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	$env:AEGIS_BOOTSTRAP_ADMIN_PASSWORD = "rm2_test_admin_pw_2026"
//	go test -tags=integration -run TestOTAE2E ./internal/ota/ -v
package ota

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"aegisdrive/evidencev29"
)

func e2eTestDSN() string {
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func openE2EDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", e2eTestDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// bootstrapOTAE2ESchema recreates the minimal tables the E2E trace persists
// into, matching the canonical migration DDL (up14/up15/up42/up75 in
// apps/cloud-api-go). Same precedent as the projection integration test.
func bootstrapOTAE2ESchema(t *testing.T, db *sql.DB) {
	t.Helper()
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS evidence_events (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			evidence_id VARCHAR(128) UNIQUE,
			event_type VARCHAR(64),
			event_hash VARCHAR(128),
			prev_event_hash VARCHAR(128),
			payload_json TEXT,
			gateway_id VARCHAR(128),
			vehicle_id VARCHAR(128),
			status VARCHAR(32) DEFAULT 'CREATED',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS evidence_anchors (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			evidence_id VARCHAR(128),
			tx_hash VARCHAR(128),
			block_number BIGINT,
			chain_mode VARCHAR(32),
			chain_id VARCHAR(32),
			anchored_at DATETIME DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS settlement_provenance_verification (
			verification_id VARCHAR(64) NOT NULL PRIMARY KEY,
			settlement_id VARCHAR(64) NOT NULL,
			anchor_id VARCHAR(64) NOT NULL DEFAULT '',
			operation_id VARCHAR(64) NOT NULL DEFAULT '',
			source_platform VARCHAR(64) NOT NULL DEFAULT '',
			settlement_platform VARCHAR(64) NOT NULL DEFAULT '',
			settlement_role_id VARCHAR(64) NOT NULL DEFAULT '',
			tx_hash VARCHAR(128) NOT NULL DEFAULT '',
			block_number BIGINT UNSIGNED NOT NULL DEFAULT 0,
			on_chain_root VARCHAR(64) NOT NULL DEFAULT '',
			local_root VARCHAR(64) NOT NULL DEFAULT '',
			root_match TINYINT(1) NOT NULL DEFAULT 0,
			platform_independent TINYINT(1) NOT NULL DEFAULT 0,
			tx_found_on_chain TINYINT(1) NOT NULL DEFAULT 0,
			finalized TINYINT(1) NOT NULL DEFAULT 0,
			verified TINYINT(1) NOT NULL DEFAULT 0,
			denied_reason VARCHAR(255) NOT NULL DEFAULT '',
			verdict_at BIGINT NOT NULL DEFAULT 0,
			policy_version INT UNSIGNED NOT NULL DEFAULT 1,
			content_hash VARCHAR(64) NOT NULL DEFAULT '',
			status VARCHAR(24) NOT NULL DEFAULT 'ACTIVE',
			created_at BIGINT NOT NULL,
			effective_block BIGINT UNSIGNED NOT NULL DEFAULT 0,
			chain_tx_hash VARCHAR(128) NOT NULL DEFAULT ''
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS trust_events (
			trust_event_id VARCHAR(128) NOT NULL PRIMARY KEY,
			subject_id VARCHAR(128) NOT NULL,
			vehicle_id VARCHAR(128) NOT NULL DEFAULT '',
			gateway_id VARCHAR(128) NOT NULL DEFAULT '',
			domain VARCHAR(32) NOT NULL,
			event_type VARCHAR(64) NOT NULL,
			reason_code VARCHAR(64) NOT NULL DEFAULT '',
			score_before INT NULL,
			score_after INT NULL,
			service_status_before VARCHAR(32) NOT NULL DEFAULT '',
			service_status_after VARCHAR(32) NOT NULL DEFAULT '',
			evidence_id VARCHAR(128) NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("bootstrap schema: %v\nstmt:\n%s", err, s)
		}
	}
}

// archivedChainReader is the explicit "明确归档证据" chain reader: it returns a
// committed archive of finalized on-chain state for the OTA evidence roots. It
// deliberately returns the SAME confirmation for any evidence id the operation
// produced, so the archive is consistent; a mismatching evidence id would not
// be found (fail-closed).
type archivedChainReader struct {
	knownEvidenceID string
	root            string
	block           uint64
	txHash          string
}

func (r *archivedChainReader) GetTransactionReceipt(_ context.Context, txHash string) evidencev29.ChainReceipt {
	if txHash != r.txHash {
		return evidencev29.ChainReceipt{Found: false}
	}
	return evidencev29.ChainReceipt{
		Found: true, Success: true, BlockNumber: r.block, BlockHash: "0x" + hexID("block", r.txHash), Finalized: true,
	}
}

func (r *archivedChainReader) GetOnChainRoot(_ context.Context, anchorID string) string {
	if anchorID == r.knownEvidenceID {
		return r.root
	}
	return ""
}

// fakeTransitionExecutor mirrors the G6-FEEDBACK Case A executor: it performs
// the typed authority command and re-reads the formed state (SUSPENDED ability
// epoch, old SUPERSEDED, governance root recorded). This is the only place the
// authoritative new capability-epoch state is formed (production-host bound).
type fakeTransitionExecutor struct{}

func (f *fakeTransitionExecutor) SuspendOrRestrictCapability(_ context.Context, plan evidencev29.CapabilityTransitionPlan) (evidencev29.CapabilityTransitionResult, error) {
	return evidencev29.CapabilityTransitionResult{
		CapabilityEpochID: otaIdx(hexID("cap-epoch", plan.AffectedObjectID)),
		NewEpochStatus:    "SUSPENDED",
		OldEpochStatus:    "SUPERSEDED",
		GovernanceRoot:    otaIdx(hexID("gov", plan.AffectedObjectID)),
		ReadBackBlock:     88,
	}, nil
}

func (f *fakeTransitionExecutor) ReplaceBinding(_ context.Context, plan evidencev29.BindingReplacementPlan) (evidencev29.BindingReplacementResult, error) {
	return evidencev29.BindingReplacementResult{
		NewBindingID: otaIdx(hexID("bind", plan.AffectedObjectID)), NewBindingStatus: "ACTIVE",
		OldBindingStatus: "REPLACED", ReadBackBlock: 91,
	}, nil
}

func (f *fakeTransitionExecutor) RotateUseKey(_ context.Context, plan evidencev29.UseKeyRotationPlan) (evidencev29.UseKeyRotationResult, error) {
	return evidencev29.UseKeyRotationResult{
		NewUseKeyEpochID: otaIdx(hexID("key", plan.AffectedObjectID)), NewUseKeyEpochStatus: "ACTIVE",
		OldUseKeyEpochStatus: "RETIRED", ReadBackBlock: 95,
	}, nil
}

// LowerTrust completes the evidencev29.TransitionExecutor interface (added by
// RM2-06E V2X). The OTA orchestrator never requests LOWER_TRUST, so a fail-closed
// no-op is the honest stub for the OTA feedback leg.
func (f *fakeTransitionExecutor) LowerTrust(
	_ context.Context, plan evidencev29.TrustLoweringPlan) (evidencev29.TrustLoweringResult, error) {
	return evidencev29.TrustLoweringResult{
		NewTrustEpochID: otaIdx(hexID("trust-lower", plan.AffectedObjectID)), NewScore: plan.TargetScore,
		NewLevel: "LOW", NewStatus: "LOWERED", OldStatus: "HIGH", ReadBackBlock: 0,
	}, nil
}

// RestoreTrust completes the evidencev29.TransitionExecutor interface.
func (f *fakeTransitionExecutor) RestoreTrust(
	_ context.Context, plan evidencev29.TrustRestorePlan) (evidencev29.TrustRestoreResult, error) {
	return evidencev29.TrustRestoreResult{
		NewTrustEpochID: otaIdx(hexID("trust-restore", plan.AffectedObjectID)), NewScore: plan.RestoreScore,
		NewLevel: "HIGH", NewStatus: "ACTIVE", OldStatus: "LOW", ReadBackBlock: 0,
	}, nil
}

// TestOTAE2E runs the three G7-E2E paths against the real MySQL.
func TestOTAE2E(t *testing.T) {
	db := openE2EDB(t)
	bootstrapOTAE2ESchema(t, db)
	ctx := context.Background()

	// Deterministic operation_ids (hexID of fixed strings) make the test fully
	// repeatable. A prior run leaves COMPLETED operations and stage rows; because
	// operation_id is immutable (D1, never reused), the test resets exactly the
	// rows it owns before each run so a fresh OTA chain rebuild starts from REQUESTED.
	cleanupOTAE2EStageOps(t, db)

	base := E2EConfig{
		ReleaseID:         hexID("release", "ota-e2e"),
		CampaignID:        hexID("campaign", "ota-e2e"),
		VehicleID:         hexID("vehicle", "v1"),
		GatewayBindingID:  hexID("gateway-binding", "gw-1"),
		ManifestHash:      hexID("manifest", "rel-1"),
		PackageSHA256:     hexID("manifest", "rel-1"), // must equal the permit manifest (check 5/7)
		ExpectedPostState: hexID("poststate", "rel-1-ok"),
		IssueTime:         1_900_000_500,
		PolicyVersion:     7,
		ChainMode:         "archived-besu",
	}

	scenarios := []struct {
		name       string
		scenario   E2EScenario
		wantState  evidencev29.SettlementState
		replaced   bool   // binding-replacement attack (O24 must deny)
		wantDenied string // substring the persisted denied_reason MUST contain (empty = any for trusted)
	}{
		{name: "NORMAL", scenario: E2EScenario{}, wantState: evidencev29.StateSettledTrusted, replaced: false, wantDenied: ""},
		{name: "ATTACK_BINDING_REPLACED", scenario: E2EScenario{ReplaceBindingAfterPermit: true}, wantState: evidencev29.StateSettledUntrusted, replaced: true, wantDenied: "binding"},
		{name: "FAILURE_RECEIPT_MISMATCH", scenario: E2EScenario{ReceiptMismatch: true}, wantState: evidencev29.StateSettledUntrusted, replaced: false, wantDenied: "OTA_FLASH_RECEIPT_MISMATCH"},
	}

	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			cfg := base
			cfg.OperationID = hexID("op", sc.name)

			// Precompute the deterministic evidence root so the archived chain
			// reader confirms the exact on-chain root (G4 archived evidence).
			_, evidenceRoot, err := buildE2EEvidence(cfg, sc.scenario)
			if err != nil {
				t.Fatalf("precompute evidence root: %v", err)
			}
			arch := &archivedChainReader{
				knownEvidenceID: hexID("evidence", cfg.OperationID),
				root:            evidenceRoot,
				block:           1_234_567 + cfg.IssueTime%100,
				txHash:          hexID("tx", cfg.OperationID),
			}

			orch := NewE2EOrchestrator(&fakeTransitionExecutor{}, db)
			orch.WithChainReader(arch)
			res, err := orch.Run(ctx, cfg, sc.scenario)
			if err != nil {
				t.Fatalf("Run(%s): %v", sc.name, err)
			}

			// 1) The settlement reached the expected terminal state.
			if res.SettlementState != sc.wantState {
				t.Fatalf("expected settlement %s, got %s (result=%s)", sc.wantState, res.SettlementState, res.SettlementResult)
			}
			// 2) Gateway gates behave correctly for each path.
			if sc.replaced {
				if res.O24Allow {
					t.Fatalf("binding-replacement attack must DENY the O24 gate (got allow)")
				}
				if !contains(res.O24Reason, "binding") && !contains(res.O24Reason, "replaced") {
					t.Fatalf("O24 denial should name the binding-replacement check, got %q", res.O24Reason)
				}
				if res.ReceiptOK {
					t.Fatalf("binding-replacement attack must not produce a successful receipt")
				}
			} else {
				if !res.O24Allow {
					t.Fatalf("clean path should ALLOW O24, got %q", res.O24Reason)
				}
			}
			// 3) The adversarial/ failure paths drive the reverse-governance
			// feedback (SUSPEND_CAPABILITY -> SATISFIED) for untrusted outcomes.
			if res.SettlementState == evidencev29.StateSettledUntrusted {
				if res.TransitionRequirementStatus != "SATISFIED" {
					t.Fatalf("untrusted settlement must drive a SATISFIED feedback transition, got %q", res.TransitionRequirementStatus)
				}
				if res.TransitionResult != "SUSPENDED" {
					t.Fatalf("feedback transition should SUSPEND the capability, got %q", res.TransitionResult)
				}
			} else {
				// A trusted settlement must NOT fabricate a transition requirement.
				if res.TransitionRequirementStatus != "" {
					t.Fatalf("trusted settlement must not fabricate a transition requirement, got %q", res.TransitionRequirementStatus)
				}
			}

			// 4) real-DB persistence is re-readable keyed by operation_id.
			assertSettlementPersisted(t, db, cfg.OperationID, string(res.SettlementState), sc.wantDenied)
			assertTrustPersisted(t, db, hexID("trust", cfg.OperationID), res.SettlementState == evidencev29.StateSettledUntrusted)

			// 5) AuditReconstructionBundle rebuild from operation_id (§97).
			if res.Bundle == nil {
				t.Fatalf("bundle must be rebuilt from operation_id")
			}
			if res.Bundle.OperationID != cfg.OperationID {
				t.Fatalf("bundle operation_id mismatch: %s", res.Bundle.OperationID)
			}
			if res.Bundle.SettlementID != res.SettlementID {
				t.Fatalf("bundle settlement id mismatch: %s vs %s", res.Bundle.SettlementID, res.SettlementID)
			}
			if res.Bundle.SettlementResult != string(res.SettlementState) {
				t.Fatalf("bundle settlement result mismatch: %s vs %s", res.Bundle.SettlementResult, res.SettlementState)
			}
			if res.Bundle.EvidenceSetRoot != res.EvidenceHash {
				t.Fatalf("bundle evidence root must equal the settled evidence hash")
			}
			// 6) OTA-OPID-THREAD (P0-11 prereq): every stage of the OTA chain is
			// persisted keyed by the SAME canonical operation_id, so GET /operations
			// operationssvc can rebuild the whole chain (evidence -> settlement ->
			// transition -> audit bundle).
			assertOperationChainProduced(t, db, cfg.OperationID,
				res.SettlementState == evidencev29.StateSettledUntrusted)

			t.Logf("path=%s operation_id=%s permit=%s o13=%v o24=%v state=%s feedback=%s/%s bundle_anchor=%v",
				sc.name, cfg.OperationID, res.PermitID, res.O13Allow, res.O24Allow,
				res.SettlementState, res.TransitionRequirementStatus, res.TransitionResult,
				res.Bundle.Anchored())
		})
	}
}

// cleanupOTAE2EStageOps deletes the deterministic stage rows owned by this test
// (3 fixed operation_ids) so a re-run rebuilds from a clean ledger. operation_id
// is immutable per D1, so a terminal row must never be re-advanced — reset it.
func cleanupOTAE2EStageOps(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, name := range []string{"NORMAL", "ATTACK_BINDING_REPLACED", "FAILURE_RECEIPT_MISMATCH"} {
		op := hexID("op", name)
		tables := []string{
			"audit_reconstruction_bundle", "state_transition_requirement",
			"settlement_record", "settlement_provenance_verification",
			"evidence_events", "evidence_anchors", "operations",
		}
		for _, tbl := range tables {
			col := "operation_id"
			if tbl == "evidence_anchors" || tbl == "evidence_events" {
				// evidence tables thread the operation through evidence rows; the
				// operation is bound to evidence rows only when written by us.
				if tbl == "evidence_anchors" {
					continue
				}
				col = "operation_id"
			}
			_, _ = db.Exec("DELETE FROM "+tbl+" WHERE "+col+" = ?", op)
		}
	}
}

// assertOperationChainProduced re-reads the stages the OTA E2E orchestrator owns
// after Run (FIX-V292-TOOLS-04 / GAP-AUD-2): the operation reaches EVIDENCED with
// the evidence threaded, the audit bundle is persisted, and - critically - the
// orchestrator does NOT write settlement_record directly (that is the deployed
// settlement-feedback-worker's real-anchor job, up79). The operation is left at
// EVIDENCED for the worker pipeline to drive EXECUTED -> EVIDENCED -> SETTLED ->
// TRANSITIONED -> COMPLETED; a synchronous SETTLED/COMPLETED here is exactly the
// D2-rule-violating path that was removed.
func assertOperationChainProduced(t *testing.T, db *sql.DB, operationID string, untrusted bool) {
	t.Helper()
	// operations ledger reached EVIDENCED (evidence recorded; NOT SETTLED/COMPLETED -
	// the direct-SETTLED path is gone and the terminal state is the worker's).
	var opStatus string
	if err := db.QueryRow("SELECT status FROM operations WHERE operation_id = ?", operationID).Scan(&opStatus); err != nil {
		t.Fatalf("operation ledger row not found for %s: %v", operationID, err)
	}
	if opStatus != "EVIDENCED" {
		t.Fatalf("FIX-V292-TOOLS-04: orchestrator must leave the operation at EVIDENCED (settlement deferred to worker), got %q", opStatus)
	}
	// evidence_events keyed by operation_id.
	var evCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM evidence_events WHERE operation_id = ?", operationID).Scan(&evCount); err != nil || evCount < 1 {
		t.Fatalf("evidence_events.operation_id threading missing (op=%s count=%d err=%v)", operationID, evCount, err)
	}
	// NO settlement_record written directly by the orchestrator (D2/up79). If a
	// settlement row exists for this operation at this point it would be a violation
	// of the anchor hard rule - the orchestrator must not fabricate SETTLED.
	var nSettle int
	if err := db.QueryRow("SELECT COUNT(*) FROM settlement_record WHERE operation_id = ?", operationID).Scan(&nSettle); err != nil {
		t.Fatalf("settlement_record probe failed: %v", err)
	}
	if nSettle != 0 {
		t.Fatalf("FIX-V292-TOOLS-04: orchestrator must NOT persist settlement_record directly (up79/D2); got %d rows for %s", nSettle, operationID)
	}
	// transition requirement keyed by operation_id (only for an untrusted/adverse
	// outcome, which drives the reverse-governance transition via the feedback leg).
	if untrusted {
		var reqID string
		if err := db.QueryRow("SELECT requirement_id FROM state_transition_requirement WHERE operation_id = ?", operationID).Scan(&reqID); err != nil {
			t.Fatalf("state_transition_requirement.operation_id threading missing for adverse path: %v", err)
		}
	}
	// audit_reconstruction_bundle keyed by operation_id.
	var bundleID string
	if err := db.QueryRow("SELECT bundle_id FROM audit_reconstruction_bundle WHERE operation_id = ?", operationID).Scan(&bundleID); err != nil {
		t.Fatalf("audit_reconstruction_bundle.operation_id threading missing: %v", err)
	}
}

func contains(s, sub string) bool { return len(s) >= len(sub) && indexOf(s, sub) >= 0 }

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// assertSettlementPersisted re-reads the G4 oracle-ledger verdict row keyed by
// operation_id and asserts it matches the settled outcome.
func assertSettlementPersisted(t *testing.T, db *sql.DB, operationID, wantStatus, wantDeniedContains string) {
	t.Helper()
	var verified, rootMatch int
	var status, denied string
	err := db.QueryRow(
		"SELECT verified, root_match, status, denied_reason FROM settlement_provenance_verification WHERE operation_id = ?",
		operationID,
	).Scan(&verified, &rootMatch, &status, &denied)
	if err != nil {
		t.Fatalf("re-read settlement_provenance_verification by operation_id %s: %v", operationID, err)
	}
	if wantStatus == string(evidencev29.StateSettledTrusted) {
		if verified != 1 || rootMatch != 1 {
			t.Fatalf("trusted settlement must be persisted verified+root_match, got verified=%d root_match=%d", verified, rootMatch)
		}
	} else {
		if verified != 0 {
			t.Fatalf("untrusted settlement must be persisted verified=0, got %d (denied=%s)", verified, denied)
		}
		// GAP-1 (FIX-OTA-E2E-01): the persisted denied_reason must carry the REAL
		// failure cause, never the O24 all-checks-passed text. Guard both sides.
		if wantDeniedContains != "" {
			if !contains(denied, wantDeniedContains) {
				t.Fatalf("untrusted persisted denied_reason must contain %q, got %q", wantDeniedContains, denied)
			}
			if contains(denied, "all seven checks satisfied") {
				t.Fatalf("untrusted persisted denied_reason must NOT be the O24 all-checks-passed text, got %q", denied)
			}
		}
	}
}

// assertTrustPersisted checks the versioned TrustEvent row ("next version") was
// written with the correct direction (adverse -> RESTRICTED, trusted -> NORMAL).
func assertTrustPersisted(t *testing.T, db *sql.DB, trustEventID string, adverse bool) {
	t.Helper()
	var eventType, serviceAfter string
	err := db.QueryRow(
		"SELECT event_type, service_status_after FROM trust_events WHERE trust_event_id = ?",
		trustEventID,
	).Scan(&eventType, &serviceAfter)
	if err != nil {
		t.Fatalf("re-read trust_events by id %s: %v", trustEventID, err)
	}
	if adverse && serviceAfter != "RESTRICTED" {
		t.Fatalf("adverse trust event must restrict service, got %s (event=%s)", serviceAfter, eventType)
	}
	if !adverse && serviceAfter != "NORMAL" {
		t.Fatalf("trusted trust event must keep service NORMAL, got %s (event=%s)", serviceAfter, eventType)
	}
}
