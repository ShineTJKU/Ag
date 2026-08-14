//go:build integration

package operationssvc

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/canonical/operationstate"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

const defaultTestDSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"

func testDSN() string {
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return defaultTestDSN
}

// TestOperationsServiceRealDB proves the operations ledger (Create -> legal
// transitions -> GetByID with stage refs) works against a real MySQL.
func TestOperationsServiceRealDB(t *testing.T) {
	db, err := sql.Open("mysql", testDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}

	// Reset schema + run the full migration chain so operations exists.
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatalf("disable fk checks: %v", err)
	}
	rows, err := db.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE()")
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	var tables []string
	for rows.Next() {
		var tn string
		if err := rows.Scan(&tn); err != nil {
			t.Fatalf("scan table: %v", err)
		}
		tables = append(tables, tn)
	}
	rows.Close()
	for _, tn := range tables {
		if _, err := db.Exec("DROP TABLE IF EXISTS " + tn); err != nil {
			t.Fatalf("drop %s: %v", tn, err)
		}
	}
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=1"); err != nil {
		t.Fatalf("re-enable fk checks: %v", err)
	}
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	svc := NewService()
	ctx := context.Background()
	opID := "0000000000000000000000000000000000000000000000000000000000000021"

	if err := svc.Create(ctx, db, opID, "OTA", "vehicle-v1"); err != nil {
		t.Fatalf("create: %v", err)
	}
	op, _, err := svc.GetByID(ctx, db, opID)
	if err != nil {
		t.Fatalf("get after create: %v", err)
	}
	if op.Status != operationstate.Received {
		t.Fatalf("expected RECEIVED (canonical entry), got %s", op.Status)
	}

	for _, s := range []string{StatusExecuting, StatusEvidenced, StatusCompleted} {
		if err := svc.Transition(ctx, db, opID, s); err != nil {
			t.Fatalf("transition to %s: %v", s, err)
		}
	}
	op, _, err = svc.GetByID(ctx, db, opID)
	if err != nil {
		t.Fatalf("get after transitions: %v", err)
	}
	if op.Status != StatusCompleted {
		t.Fatalf("expected COMPLETED, got %s", op.Status)
	}
	if op.TerminalAt == nil {
		t.Fatal("terminal operation must have terminal_at set")
	}

	if err := svc.Transition(ctx, db, opID, operationstate.Received); err == nil {
		t.Fatal("backward transition from terminal must be rejected fail-closed")
	}

	if _, _, err := svc.GetByID(ctx, db, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err == nil {
		t.Fatal("expected ErrNotFound for unknown operation_id")
	}
}

// TestOperationsRebuildFullOTAP11 proves the P0-11 GET /operations/{id} rebuild
// path: with each stage row (evidence / settlement / transition / audit bundle)
// written keyed by the SAME canonical operation_id, operationssvc.GetByID returns
// the full chain refs. This is the read side of OTA-OPID-THREAD (t_19fe20dcb164c)
// and requires the schema already migrated (real DB).
func TestOperationsRebuildFullOTAP11(t *testing.T) {
	db, err := sql.Open("mysql", testDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}

	svc := NewService()
	ctx := context.Background()
	opID := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa01"
	// Clean any residue from a prior run (deterministic opID).
	for _, tbl := range []string{"audit_reconstruction_bundle", "state_transition_requirement",
		"settlement_record", "evidence_events", "operations"} {
		if _, err := db.Exec("DELETE FROM "+tbl+" WHERE operation_id = ?", opID); err != nil {
			t.Fatalf("cleanup %s: %v", tbl, err)
		}
	}

	if err := svc.Create(ctx, db, opID, "OTA", "vehicle-v1"); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.Transition(ctx, db, opID, StatusCompleted); err != nil {
		t.Fatalf("transition completed: %v", err)
	}

	// Compact 64-char identifiers so they fit the VARCHAR(64) PK/index columns.
	settleID := "aa" + opID[:62] // 64 chars
	evID := "80" + opID[:62]     // 64 chars
	bundleID := "9a" + opID[:62] // 64 chars
	reqID := "bb" + opID[:62]    // 64 chars

	// Fake evidence row keyed by the operation.
	if _, err := db.Exec(
		"INSERT INTO evidence_events (evidence_id, event_type, event_hash, payload_json, gateway_id, vehicle_id, status, operation_id) VALUES (?, 'OTA_EVENT', ?, '{}', 'gw', 'veh', 'CREATED', ?)",
		evID, "h"+opID[:62], opID); err != nil {
		t.Fatalf("seed evidence: %v", err)
	}
	// Fake settlement_record row keyed by the operation. up79's anchor hard
	// rule (trg_settlement_require_anchor_insert) requires a genuinely
	// ANCHORED evidence_batches row first (D2; SETTLED over a synthetic anchor
	// is refused) — seed the batch the settlement anchors to.
	if _, err := db.Exec(
		"INSERT INTO evidence_batches (batch_id, event_count, status, tx_hash, block_number, created_at, anchored_at, updated_at) VALUES (?, 1, 'ANCHORED', '0xREAL', 12345, NOW(), NOW(), NOW())",
		"anch"); err != nil {
		t.Fatalf("seed ANCHORED evidence_batches for settlement: %v", err)
	}
	if _, err := db.Exec(
		"INSERT INTO settlement_record (settlement_id, settlement_type, operation_id, evidence_root, evidence_set_id, anchor_id, state, result, policy_version, anchor_block_number, submitter_id, conflict_ref, created_at, finalized_at, chain_tx_hash, subject_id, decision, reason_code, previous_state_digest, resulting_transition_type, authority_version) VALUES (?, 'UPGRADE', ?, ?, 'set', 'anch', 'SETTLED_TRUSTED', 'SETTLED_TRUSTED', 1, 0, 'sub', '', 1, 1, 'tx', ?,'', '', 'SETTLED_TRUSTED', 'NONE', 1)",
		settleID, opID, "0"+opID[:63], opID); err != nil {
		t.Fatalf("seed settlement_record: %v", err)
	}
	// Fake transition requirement (adverse path) keyed by the operation.
	if _, err := db.Exec(
		"INSERT INTO state_transition_requirement (requirement_id, source_settlement_id, affected_domain_id, affected_object_id, requirement_type, severity, required_authority, evidence_root, deadline, status, created_at, policy_version, chain_tx_hash, operation_id) VALUES (?, ?, 'UPGRADE', ?, 'SUSPEND_CAPABILITY', 8, 'GOVERNANCE_APPROVAL', '0x', 0, 'SATISFIED', 1, 1, '', ?)",
		reqID, settleID, opID[:64], opID); err != nil {
		t.Fatalf("seed transition: %v", err)
	}
	// Fake audit bundle keyed by the operation.
	if _, err := db.Exec(
		"INSERT INTO audit_reconstruction_bundle (bundle_id, operation_id, operation_type, subject_id, vehicle_id, target_scope_hash, root_control_epoch, keri_state_ref_hash, governance_projection_root, binding_id, binding_epoch, capability_epoch_id, policy_epoch, restriction_root, authorization_object_id, authorization_payload_hash, approval_root, operation_state_id, pre_state_hash, execution_result, post_state_hash, evidence_set_root, evidence_object_digest, anchor_tx_hash, anchor_block_number, anchor_block_hash, on_chain_root, settlement_id, settlement_result, transition_requirement_root, trust_event_root, created_at, policy_version, chain_tx_hash) VALUES (?, ?, 'OTA_UPGRADE', ?, ?, ?, 0, '0x', '0x', '0x', 0, '0x', 0, '0x', '0x', '0x', '0x', '0x', '0x', 'TRUSTED', '0x', '0x', '0x', '0x', 1, '0x', '0x', ?, 'SETTLED_TRUSTED', '0x', '0x', 1, 1, '0x')",
		bundleID, opID, opID[0:64], opID[0:64], opID[0:64], settleID); err != nil {
		t.Fatalf("seed audit bundle: %v", err)
	}

	op, stageRefs, err := svc.GetByID(ctx, db, opID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if op == nil || op.Status != StatusCompleted {
		t.Fatalf("expected COMPLETED operation, got %+v", op)
	}
	if len(stageRefs) == 0 {
		t.Fatalf("expected stage refs, got none")
	}
	// Concatenate all stage refs and assert each stage is present.
	var evidence, settlement, transition, audit int
	for _, ref := range stageRefs {
		evidence += len(ref.EvidenceIDs)
		settlement += len(ref.SettlementRefs)
		transition += len(ref.TransitionRefs)
		audit += len(ref.AuditBundleRefs)
	}
	if evidence < 1 {
		t.Fatalf("P0-11 rebuild: evidence stage not reconstructed from operation_id")
	}
	if settlement < 1 {
		t.Fatalf("P0-11 rebuild: settlement stage not reconstructed from operation_id")
	}
	if transition < 1 {
		t.Fatalf("P0-11 rebuild: transition stage (adverse path) not reconstructed from operation_id")
	}
	if audit < 1 {
		t.Fatalf("P0-11 rebuild: audit-bundle stage not reconstructed from operation_id")
	}
	t.Logf("P0-11 rebuild ok: op=%s evidence=%d settlement=%d transition=%d audit=%d", opID, evidence, settlement, transition, audit)
}

// TestAuditChainFullOTAP11 proves the P0-11 full responsibility-chain rebuild:
// GET /operations/{operation_id} (.chain) resolves AuthorizationDecision ->
// Execution -> Evidence -> Anchor -> Settlement -> Transition -> new-state from
// one canonical operation_id. The central assertion is the Envelope rule: every
// stage's OperationID must equal the same operation_id — "authorize A / execute
// B / evidence on C" is structurally impossible when the whole chain is keyed by
// one id. Real MySQL (aegisdrive-rm2-mysql), full migration chain required.
func TestAuditChainFullOTAP11(t *testing.T) {
	db, err := sql.Open("mysql", testDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}

	// Reset schema + run the full migration chain (same canonical reset as
	// TestOperationsServiceRealDB) so operations (up77), the operation_id
	// columns on evidence_events / state_transition_requirement, and the
	// settlement / audit-bundle tables all exist for the P0-11 chain rebuild.
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatalf("disable fk checks: %v", err)
	}
	rows, err := db.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE()")
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	var tables []string
	for rows.Next() {
		var tn string
		if err := rows.Scan(&tn); err != nil {
			t.Fatalf("scan table: %v", err)
		}
		tables = append(tables, tn)
	}
	rows.Close()
	for _, tn := range tables {
		if _, err := db.Exec("DROP TABLE IF EXISTS " + tn); err != nil {
			t.Fatalf("drop %s: %v", tn, err)
		}
	}
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=1"); err != nil {
		t.Fatalf("re-enable fk checks: %v", err)
	}
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	svc := NewService()
	ctx := context.Background()
	opID := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa11"

	// Clean residue from a prior run.
	// evidence_anchors has no operation_id column; delete it by the seeded
	// evidence id (resolved via the evidence_events row below).
	evID := "81" + opID[:62] // 64 chars
	if _, err := db.Exec("DELETE FROM evidence_anchors WHERE evidence_id = ?", evID); err != nil {
		t.Fatalf("cleanup evidence_anchors: %v", err)
	}
	for _, tbl := range []string{"audit_reconstruction_bundle", "state_transition_requirement",
		"settlement_record", "evidence_events", "operations"} {
		if _, err := db.Exec("DELETE FROM "+tbl+" WHERE operation_id = ?", opID); err != nil {
			t.Fatalf("cleanup %s: %v", tbl, err)
		}
	}

	if err := svc.Create(ctx, db, opID, "OTA", "vehicle-v1"); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.Transition(ctx, db, opID, StatusCompleted); err != nil {
		t.Fatalf("transition completed: %v", err)
	}

	settleID := "11" + opID[:62]  // 64 chars
	bundleID := "91" + opID[:62]  // 64 chars
	reqID := "b1" + opID[:62]     // 64 chars

	// Evidence event keyed by operation (prev_event_hash set to prove hash chain).
	if _, err := db.Exec(
		"INSERT INTO evidence_events (evidence_id, event_type, event_hash, prev_event_hash, payload_json, gateway_id, vehicle_id, status, operation_id) VALUES (?, 'OTA_EVENT', ?, ?, '{}', 'gw', 'veh', 'ANCHORED', ?)",
		evID, "h"+opID[:62], "prev-hash", opID); err != nil {
		t.Fatalf("seed evidence: %v", err)
	}
	// Anchor receipt for that evidence (real chain receipt shape).
	if _, err := db.Exec(
		"INSERT INTO evidence_anchors (evidence_id, tx_hash, block_number, chain_mode, chain_id) VALUES (?, '0xabc12345', 1234, 'QBFT', '1337')",
		evID); err != nil {
		t.Fatalf("seed anchor: %v", err)
	}
	// Settlement record keyed by operation.
	if _, err := db.Exec(
		"INSERT INTO settlement_record (settlement_id, settlement_type, operation_id, evidence_root, evidence_set_id, anchor_id, state, result, policy_version, anchor_block_number, submitter_id, conflict_ref, created_at, finalized_at, chain_tx_hash, subject_id, decision, reason_code, previous_state_digest, resulting_transition_type, authority_version) VALUES (?, 'UPGRADE', ?, ?, 'set', 'anch', 'SETTLED_TRUSTED', 'SETTLED_TRUSTED', 1, 1234, 'sub', '', 1, 1, '0xabc12345', ?,'', '', 'SETTLED_TRUSTED', 'NONE', 1)",
		settleID, opID, "0"+opID[:63], opID); err != nil {
		t.Fatalf("seed settlement: %v", err)
	}
	// Transition requirement (feedback) keyed by operation.
	if _, err := db.Exec(
		"INSERT INTO state_transition_requirement (requirement_id, source_settlement_id, affected_domain_id, affected_object_id, requirement_type, severity, required_authority, evidence_root, deadline, status, created_at, policy_version, chain_tx_hash, operation_id) VALUES (?, ?, 'UPGRADE', ?, 'SUSPEND_CAPABILITY', 8, 'GOVERNANCE_APPROVAL', '0x', 0, 'SATISFIED', 1, 1, '', ?)",
		reqID, settleID, opID[:64], opID); err != nil {
		t.Fatalf("seed transition: %v", err)
	}
	// Audit bundle carrying authorization + execution + anchor + settlement refs.
	if _, err := db.Exec(
		"INSERT INTO audit_reconstruction_bundle (bundle_id, operation_id, operation_type, subject_id, vehicle_id, target_scope_hash, root_control_epoch, keri_state_ref_hash, governance_projection_root, binding_id, binding_epoch, capability_epoch_id, policy_epoch, restriction_root, authorization_object_id, authorization_payload_hash, approval_root, operation_state_id, pre_state_hash, execution_result, post_state_hash, evidence_set_root, evidence_object_digest, anchor_tx_hash, anchor_block_number, anchor_block_hash, on_chain_root, settlement_id, settlement_result, transition_requirement_root, trust_event_root, created_at, policy_version, chain_tx_hash) VALUES (?, ?, 'OTA_UPGRADE', ?, ?, ?, 7, 'keri', 'gov', 'bind', 3, 'cap', 2, 'restrict', 'authobj', 'authhash', 'approval', 'opstate', 'prehash', 'TRUSTED', 'posthash', '0xevroot', '0xobj', '0xabc12345', 1234, '0xblock', '0xonchain', ?, 'SETTLED_TRUSTED', 'txroot', 'trustroot', 1, 1, '0x')",
		bundleID, opID, opID[0:64], opID[0:64], opID[0:64], settleID); err != nil {
		t.Fatalf("seed audit bundle: %v", err)
	}

	chain, err := svc.GetAuditChain(ctx, db, opID)
	if err != nil {
		t.Fatalf("GetAuditChain: %v", err)
	}
	if chain == nil {
		t.Fatal("expected non-nil chain")
	}
	if chain.OperationID != opID {
		t.Fatalf("chain.OperationID mismatch: %s != %s", chain.OperationID, opID)
	}

	// Envelope rule: each present stage must carry the SAME operation_id.
	if chain.Authorization == nil {
		t.Fatal("P0-11 chain: authorization stage missing")
	}
	if chain.Authorization.OperationID != opID {
		t.Fatalf("authorization.operation_id=%s != %s (Envelope rule violated)", chain.Authorization.OperationID, opID)
	}
	if chain.Authorization.BindingID == "" || chain.Authorization.AuthorizationPayloadHash == "" {
		t.Fatalf("authorization refs not resolved: %+v", chain.Authorization)
	}
	if chain.Execution == nil || chain.Execution.OperationID != opID {
		t.Fatalf("execution stage missing / wrong op: %+v", chain.Execution)
	}
	if chain.Execution.PreStateHash == "" || chain.Execution.PostStateHash == "" {
		t.Fatalf("execution pre/post state not resolved: %+v", chain.Execution)
	}
	if len(chain.Evidence) < 1 {
		t.Fatal("P0-11 chain: evidence stage missing")
	}
	if chain.Evidence[0].OperationID != opID {
		t.Fatalf("evidence[0].operation_id=%s != %s", chain.Evidence[0].OperationID, opID)
	}
	if chain.Anchor == nil || chain.Anchor.TxHash == "" {
		t.Fatalf("P0-11 chain: anchor receipt missing: %+v", chain.Anchor)
	}
	if chain.Anchor.OperationID != opID {
		t.Fatalf("anchor.operation_id=%s != %s", chain.Anchor.OperationID, opID)
	}
	if len(chain.Settlement) < 1 {
		t.Fatal("P0-11 chain: settlement stage missing")
	}
	if chain.Settlement[0].OperationID != opID || chain.Settlement[0].SettlementID != settleID {
		t.Fatalf("settlement not resolved for op: %+v", chain.Settlement[0])
	}
	if len(chain.Transition) < 1 {
		t.Fatal("P0-11 chain: transition stage missing")
	}
	if chain.Transition[0].OperationID != opID || chain.Transition[0].RequirementID != reqID {
		t.Fatalf("transition not resolved for op: %+v", chain.Transition[0])
	}
	if chain.NewState == nil || chain.NewState.OperationStatus != StatusCompleted {
		t.Fatalf("P0-11 chain: new-state digest not resolved: %+v", chain.NewState)
	}
	if chain.NewState.PostStateHash == "" {
		t.Fatalf("new-state post-state hash missing: %+v", chain.NewState)
	}
	t.Logf("P0-11 audit chain ok: operation=%s stages=[auth exec evidence anchor settlement transition new-state] all bound to %s",
		opID, opID)
}

// ---------------------------------------------------------------------------
// PRE-CPDL TASK-05 acceptance: canonical Operation Lifecycle on the real DB.
// Proves the state x state semantics against production storage:
//   - canonical entry RECEIVED, forward edges legal (incl. production jumps)
//   - duplicate feedback IDEMPOTENT (same-state no-op, no error)
//   - out-of-order / reverse / unknown / terminal-escape FAIL closed
//   - restart (fresh connection) preserves the persisted status
//   - settlement-worker path EVIDENCED->SETTLED->TRANSITIONED->COMPLETED
//   - DB CHECK vocabulary matches the canonical 16-state set
// ---------------------------------------------------------------------------
func TestOperationsCanonicalLifecycleRealDB(t *testing.T) {
	db, err := sql.Open("mysql", testDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	// DB CHECK vocabulary must equal the canonical 16-state set (TASK-05).
	var checkSQL string
	if err := db.QueryRow(
		"SELECT check_clause FROM information_schema.check_constraints WHERE constraint_schema = DATABASE() AND constraint_name = 'chk_operations_status_16'",
	).Scan(&checkSQL); err != nil {
		t.Fatalf("read chk_operations_status_16: %v", err)
	}
	for _, s := range operationstate.AllStates() {
		// MySQL renders the clause as _utf8mb4\'RECEIVED\' — match the bare
		// canonical state name inside it.
		if !strings.Contains(checkSQL, s) {
			t.Fatalf("DB CHECK missing canonical state %s: %s", s, checkSQL)
		}
	}
	if strings.Contains(checkSQL, "REQUESTED") {
		t.Fatalf("DB CHECK still admits legacy REQUESTED: %s", checkSQL)
	}

	svc := NewService()
	ctx := context.Background()
	opID := "00000000000000000000000000000000000000000000000000000000000000aa"

	// create -> RECEIVED
	if err := svc.Create(ctx, db, opID, "TASK05", "veh-05"); err != nil {
		t.Fatalf("create: %v", err)
	}
	op, _, err := svc.GetByID(ctx, db, opID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if op.Status != operationstate.Received {
		t.Fatalf("entry must be RECEIVED, got %s", op.Status)
	}

	// duplicate feedback on entry: same-state is an idempotent no-op
	if err := svc.Transition(ctx, db, opID, operationstate.Received); err != nil {
		t.Fatalf("same-state duplicate feedback must be idempotent no-op: %v", err)
	}

	// production jump (evidence handler): RECEIVED -> EVIDENCED
	if err := svc.Transition(ctx, db, opID, operationstate.Evidenced); err != nil {
		t.Fatalf("RECEIVED->EVIDENCED (production evidence jump) must be legal: %v", err)
	}

	// out-of-order / reverse fail-closed
	if err := svc.Transition(ctx, db, opID, operationstate.Received); err == nil {
		t.Fatal("reverse EVIDENCED->RECEIVED must fail closed")
	}
	if err := svc.Transition(ctx, db, opID, operationstate.Authorizing); err == nil {
		t.Fatal("backward EVIDENCED->AUTHORIZING must fail closed")
	}
	if err := svc.Transition(ctx, db, opID, "BOGUS"); err == nil {
		t.Fatal("unknown state must fail closed")
	}

	// settlement-worker path
	for _, s := range []string{operationstate.Settled, operationstate.Transitioned, operationstate.Completed} {
		if err := svc.Transition(ctx, db, opID, s); err != nil {
			t.Fatalf("worker transition to %s: %v", s, err)
		}
	}
	// terminal escape fail-closed
	for _, s := range []string{operationstate.Executing, operationstate.Blocked, operationstate.Failed} {
		if err := svc.Transition(ctx, db, opID, s); err == nil {
			t.Fatalf("terminal COMPLETED->%s must fail closed", s)
		}
	}

	// restart: fresh connection pool reads back the same persisted status
	db2, err := sql.Open("mysql", testDSN())
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer db2.Close()
	op2, _, err := svc.GetByID(ctx, db2, opID)
	if err != nil {
		t.Fatalf("get after restart: %v", err)
	}
	if op2.Status != operationstate.Completed {
		t.Fatalf("restart must preserve COMPLETED, got %s", op2.Status)
	}
	if op2.TerminalAt == nil {
		t.Fatal("terminal operation must have terminal_at set")
	}
}


