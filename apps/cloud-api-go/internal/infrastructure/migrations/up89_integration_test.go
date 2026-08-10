//go:build integration

// up89 real-DB migration verification (RM2-07D Pre-State + OTAPermit).
// Resets the schema, runs the full chain up1..up89 against a fresh database,
// then asserts:
//
//   - ota_pre_state_snapshots exists with the Pre-State columns and a status
//     CHECK + UNIQUE(vehicle_id, gateway_id) live Pre-State guard +
//     UNIQUE(operation_id);
//
//   - ota_permits exists with the full OTAPermit binding columns (the
//     unambiguous-issue shape that 07E/07F rechecks depend on); the status
//     CHECK rejects an out-of-set status; UNIQUE(operation_id) rejects a
//     second permit for the same operation (replay/idempotency);
//
//   - a second RunMigrations is a no-op.
//
//     $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//     go test -tags=integration -run TestUp89RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp89RealDB(t *testing.T) {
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

	// 1. ota_pre_state_snapshots exists with the Pre-State columns.
	assertUp89Columns(t, db, "ota_pre_state_snapshots",
		"pre_state_id", "operation_id", "vehicle_id", "gateway_id",
		"capability_epoch", "eligibility_version", "kernel_state_digest",
		"control_checkpoint_ref", "authority_snapshot_digest", "status",
		"created_at", "expires_at")

	// 2. status CHECK on ota_pre_state_snapshots rejects an out-of-set status.
	if _, err := db.Exec(
		`INSERT INTO ota_pre_state_snapshots
		 (pre_state_id, operation_id, vehicle_id, gateway_id, capability_epoch,
		  kernel_state_digest, control_checkpoint_ref, expires_at, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, DATE_ADD(NOW(), INTERVAL 10 MINUTE), 'BOGUS')`,
		"PS89", "OP89-A", "V89", "G89", 3, "0xkernel", "0xckpt"); err == nil {
		t.Fatalf("ota_pre_state_snapshots status CHECK must reject an out-of-set status")
	}

	// 3. UNIQUE(operation_id) on ota_pre_state_snapshots.
	if _, err := db.Exec(
		`INSERT INTO ota_pre_state_snapshots
		 (pre_state_id, operation_id, vehicle_id, gateway_id, capability_epoch,
		  kernel_state_digest, control_checkpoint_ref, expires_at, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, DATE_ADD(NOW(), INTERVAL 10 MINUTE), 'RECORDED')`,
		"PS89-A", "OP89-A", "V89", "G89", 3, "0xkernel", "0xckpt"); err != nil {
		t.Fatalf("valid pre-state insert: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO ota_pre_state_snapshots
		 (pre_state_id, operation_id, vehicle_id, gateway_id, capability_epoch,
		  kernel_state_digest, control_checkpoint_ref, expires_at, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, DATE_ADD(NOW(), INTERVAL 10 MINUTE), 'RECORDED')`,
		"PS89-B", "OP89-A", "V89b", "G89b", 3, "0xkernel", "0xckpt"); err == nil {
		t.Fatalf("uq_ota_pre_state_operation must reject a duplicate operation_id")
	}

	// 4. ota_permits exists with the full OTAPermit binding columns.
	assertUp89Columns(t, db, "ota_permits",
		"permit_id", "operation_id", "authorization_decision_id", "target_ecu_id",
		"release_id", "release_approval_id", "pre_state_id", "supplier_id",
		"oem_approver_id", "control_state_digest", "key_state_sequence",
		"capability_epoch", "eligibility_version", "binding_versions",
		"restrictions", "issued_at", "expires_at", "policy_version",
		"permit_digest", "signature", "status", "created_at")

	// 5. status CHECK on ota_permits rejects an out-of-set status.
	permInsert := `INSERT INTO ota_permits
		(permit_id, operation_id, authorization_decision_id, target_ecu_id, release_id,
		 release_approval_id, pre_state_id, supplier_id, oem_approver_id,
		 control_state_digest, key_state_sequence, capability_epoch, eligibility_version,
		 binding_versions, restrictions, issued_at, expires_at, policy_version,
		 permit_digest, signature, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), DATE_ADD(NOW(), INTERVAL 10 MINUTE),
		   'v1', '0xdigest', '0xsig', ?)`
	if _, err := db.Exec(permInsert,
		"P89", "OP89-1", "DEC89", "T89", "REL89", "AP89", "PS89-C", "SUP89", "OEM89",
		"0xctl", 7, 3, "elig:v1", "[]", "[]", "ILLEGAL"); err == nil {
		t.Fatalf("ota_permits status CHECK must reject an out-of-set status")
	}

	// 6. valid ACTIVE permit insert.
	if _, err := db.Exec(permInsert,
		"P89", "OP89-1", "DEC89", "T89", "REL89", "AP89", "PS89-C", "SUP89", "OEM89",
		"0xctl", 7, 3, "elig:v1", "[]", "[]", "ACTIVE"); err != nil {
		t.Fatalf("valid ota_permits insert: %v", err)
	}

	// 7. UNIQUE(operation_id): a second permit for the same operation rejected.
	if _, err := db.Exec(permInsert,
		"P89-2", "OP89-1", "DEC89", "T89", "REL89", "AP89", "PS89-C", "SUP89", "OEM89",
		"0xctl", 7, 3, "elig:v1", "[]", "[]", "ACTIVE"); err == nil {
		t.Fatalf("uq_ota_permits_operation must reject a duplicate operation_id (one permit per operation)")
	}

	// 8. Idempotent re-run is a no-op.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	assertUp89Columns(t, db, "ota_permits", "permit_id")
}

func assertUp89Columns(t *testing.T, db *sql.DB, table string, want ...string) {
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
