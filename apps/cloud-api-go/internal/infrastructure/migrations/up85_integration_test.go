//go:build integration

// up85 real-DB migration verification (RM2-06 CapabilityEpoch productionization,
// RM2-ADR-001 DECISION-01 frozen twin-table model + TransitionRequirement §48
// idempotency). Resets the schema, runs the full chain up1..up85 against a fresh
// database, then asserts:
//   - capability_epoch_records / capability_heads / transition_requirements exist
//     with the ADR-001 columns and unique constraints;
//   - the immutable consume-once guard blocks a second transition for one source
//     settlement (duplicate consumption => ALREADY_APPLIED shaping),
//   - the history immutability (UNIQUE on subject,domain,capability,epoch) blocks
//     overwriting an existing epoch,
//   - legacy domain_capability_epochs rows are backfilled idempotently, and
//   - a second RunMigrations is a no-op (no duplicated objects/indexes).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestUp85RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp85RealDB(t *testing.T) {
	db, err := sql.Open("mysql", testMigrationDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}

	resetSchema(t, db)
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	// 1. capability_epoch_records exists with ADR-001 versioned-history columns.
	assertUp85Columns(t, db, "capability_epoch_records",
		"record_id", "subject_id", "domain", "capability_type", "epoch",
		"status", "scope_json", "valid_from", "valid_until",
		"source_settlement_id", "policy_version", "created_at", "updated_at")
	assertUniqueIndex(t, db, "capability_epoch_records", "uq_cap_epoch_hist")
	assertUniqueIndex(t, db, "capability_epoch_records", "uq_cap_epoch_consume_once")

	// 2. capability_heads exists with the current-head pointer columns + unique on
	// (subject_id, domain, capability_type).
	assertUp85Columns(t, db, "capability_heads",
		"subject_id", "domain", "capability_type", "current_epoch",
		"current_status", "current_record_id", "updated_at")
	assertUniqueIndex(t, db, "capability_heads", "uq_cap_head")

	// 3. transition_requirements exists with the §48 idempotency guard.
	assertUp85Columns(t, db, "transition_requirements",
		"requirement_id", "settlement_id", "target_subject", "target_domain",
		"transition_type", "expected_previous_epoch", "payload_json", "status",
		"created_at", "updated_at")
	assertUniqueIndex(t, db, "transition_requirements", "uq_transition_requirement_idem")

	// 4. The immutable consume-once guard shapes duplicate consumption: a single
	// source_settlement_id may only establish ONE epoch for a given capability.
	// First insert succeeds; the duplicate must be rejected.
	if _, err := db.Exec(
		`INSERT INTO capability_epoch_records (record_id,subject_id,domain,capability_type,epoch,status,source_settlement_id)
		 VALUES (?, 'subj-85', 'ota', 'OTA_INSTALL', 17, 'ACTIVE', 'settlement-100')`,
		up85RecordID(1)); err != nil {
		t.Fatalf("insert first consume-once record: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO capability_epoch_records (record_id,subject_id,domain,capability_type,epoch,status,source_settlement_id)
		 VALUES (?, 'subj-85', 'ota', 'OTA_INSTALL', 18, 'SUSPENDED', 'settlement-100')`,
		up85RecordID(2)); err == nil {
		t.Fatalf("duplicate source_settlement_id must be rejected by uq_cap_epoch_consume_once")
	}

	// 5. History immutability: inserting an already-present (subject,domain,
	// capability_type, epoch) pair is rejected.
	if _, err := db.Exec(
		`INSERT INTO capability_epoch_records (record_id,subject_id,domain,capability_type,epoch,status)
		 VALUES (?, 'subj-85', 'ota', 'OTA_INSTALL', 17, 'RESTRICTED')`,
		up85RecordID(3)); err == nil {
		t.Fatalf("overwriting an existing epoch must be rejected by uq_cap_epoch_hist")
	}

	// 6. Legacy-domain_capability_epochs -> records+heads backfill runs idempotently.
	// Seed a legacy capability (epoch 1) so the alignment path has real input.
	if _, err := db.Exec(
		`INSERT INTO domain_capability_epochs
		 (capability_epoch_id, domain_id, subject_id, binding_id, binding_epoch, domain_epoch,
		  capability_type, organization_scope_root, vehicle_scope_root, ecu_scope_root, object_scope_root,
		  action_scope_bitmap, maximum_operations, minimum_trust_tier, minimum_legitimacy_state,
		  governance_projection_root, qualification_root, restriction_root, policy_epoch,
		  valid_from, valid_until, status, chain_tx_hash)
		 VALUES ('earm-cap-1', 'ota', 'legacy-subj-85', 'bind-legacy-85', 1, 2, 'OTA_INSTALL',
		         0x00, 0x00, 0x00, 0x00, 0, 1, 1, 'CLEAN',
		         0x00, 0x00, 0x00, 2, 100, 200, 'ACTIVE',
		         '0x0000000000000000000000000000000000000000000000000000000000000000')`); err != nil {
		t.Fatalf("seed legacy domain_capability_epochs: %v", err)
	}
	// Re-run up85's idempotent backfill so the newly seeded legacy row is aligned
	// into records + heads (up85 itself already ran inside the first RunMigrations;
	// calling it again exercises the alignment path deterministically).
	if err := up85(db); err != nil {
		t.Fatalf("up85 idempotent re-run for backfill: %v", err)
	}
	// The head pointer reflects the latest legacy epoch (domain_epoch=2).
	checkUp85Head(t, db, "legacy-subj-85", "ota", "OTA_INSTALL", 2, "ACTIVE")

	// Re-run migrations — idempotent no-op (objects/indexes must not duplicate).
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	assertUniqueIndex(t, db, "capability_epoch_records", "uq_cap_epoch_hist")
	assertUniqueIndex(t, db, "capability_heads", "uq_cap_head")
	assertUniqueIndex(t, db, "transition_requirements", "uq_transition_requirement_idem")
}

// up85RecordID returns a 66-char hex-like record_id unique per seed.
func up85RecordID(seed int) string {
	return up83OpID(seed)
}

// assertUp85Columns verifies the given table has all wanted columns.
func assertUp85Columns(t *testing.T, db *sql.DB, table string, want ...string) {
	t.Helper()
	rows, err := db.Query(
		`SELECT COLUMN_NAME FROM information_schema.columns
		 WHERE table_schema = DATABASE() AND table_name = ?`, table)
	if err != nil {
		t.Fatalf("list columns of %s: %v", table, err)
	}
	defer rows.Close()
	have := map[string]bool{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			t.Fatalf("scan column of %s: %v", table, err)
		}
		have[c] = true
	}
	for _, c := range want {
		if !have[c] {
			t.Fatalf("table %s missing column %q", table, c)
		}
	}
}

// assertUniqueIndex verifies a named index exists and is unique on the table.
func assertUniqueIndex(t *testing.T, db *sql.DB, table, indexName string) {
	t.Helper()
	var nonUnique int
	var n int
	err := db.QueryRow(
		`SELECT COUNT(*), COALESCE(MAX(NON_UNIQUE), 1)
		 FROM information_schema.statistics
		 WHERE table_schema = DATABASE() AND table_name = ? AND index_name = ?`,
		table, indexName).Scan(&n, &nonUnique)
	if err != nil {
		t.Fatalf("inspect index %s.%s: %v", table, indexName, err)
	}
	if n < 1 || nonUnique != 0 {
		t.Fatalf("table %s must have unique index %s (rows=%d non_unique=%d)", table, indexName, n, nonUnique)
	}
}

// checkUp85Head asserts the capability_head for a subject/domain/type points at
// the given current epoch/status.
func checkUp85Head(t *testing.T, db *sql.DB, subject, domain, capType string, wantEpoch int64, wantStatus string) {
	t.Helper()
	var epoch int64
	var status string
	if err := db.QueryRow(
		`SELECT current_epoch, current_status FROM capability_heads
		 WHERE subject_id = ? AND domain = ? AND capability_type = ?`,
		subject, domain, capType).Scan(&epoch, &status); err != nil {
		t.Fatalf("read capability_head for %s/%s/%s: %v", subject, domain, capType, err)
	}
	if epoch != wantEpoch || status != wantStatus {
		t.Fatalf("capability_head %s/%s/%s -> epoch=%d status=%s; want epoch=%d status=%s",
			subject, domain, capType, epoch, status, wantEpoch, wantStatus)
	}
}

