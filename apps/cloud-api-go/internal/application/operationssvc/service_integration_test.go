//go:build integration

package operationssvc

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"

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
	if op.Status != StatusRequested {
		t.Fatalf("expected REQUESTED, got %s", op.Status)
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

	if err := svc.Transition(ctx, db, opID, StatusRequested); err == nil {
		t.Fatal("backward transition must be rejected fail-closed")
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
	// Fake settlement_record row keyed by the operation.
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
