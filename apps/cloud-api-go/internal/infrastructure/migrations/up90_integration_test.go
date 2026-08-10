//go:build integration

// up90 real-DB migration verification (RM2-08A Offline DK data model).
// Resets the schema, runs the full chain up1..up90 against a fresh database,
// then asserts:
//
//   - offline_dk_leases exists with the lease columns, the status CHECK
//     (ACTIVE/CONSUMED/EXPIRED/REVOKED/EXHAUSTED), the bounded validity /
//     budget constraints (validity_end > validity_start, max_use_count > 0,
//     remaining_use_count <= max_use_count);
//
//   - offline_dk_use_slots exists with the slot columns, UNIQUE(lease_id,
//     sequence_no) (double-consume denied) and UNIQUE(lease_id, counter_value)
//     (rollback denied), plus CHECK(counter_value > 0) and the status CHECK;
//
//   - a second RunMigrations is a no-op.
//
//     $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//     go test -tags=integration -run TestUp90RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp90RealDB(t *testing.T) {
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

	// 1. offline_dk_leases exists with the lease columns.
	assertUp90Columns(t, db, "offline_dk_leases",
		"lease_id", "device_id", "vehicle_id", "gateway_id", "binding_digest",
		"authority_checkpoint_id", "allowed_actions", "validity_start", "validity_end",
		"remaining_use_count", "max_use_count", "use_slot_counter",
		"capability_epoch_at_issue", "trust_epoch_at_issue", "status", "created_at", "updated_at")

	// 2. offline_dk_leases status CHECK rejects an out-of-set status.
	if _, err := db.Exec(
		`INSERT INTO offline_dk_leases
		 (lease_id, device_id, vehicle_id, gateway_id, binding_digest,
		  authority_checkpoint_id, allowed_actions, validity_start, validity_end,
		  remaining_use_count, max_use_count, capability_epoch_at_issue,
		  trust_epoch_at_issue, status)
		 VALUES (?, ?, ?, ?, ?, ? , ? , NOW(), DATE_ADD(NOW(), INTERVAL 10 MINUTE),
		  2, 2, 3, 5, 'BOGUS')`,
		"L90", "D90", "V90", "G90", "0xbinding", checkpoint90(), "[\"UNLOCK\"]"); err == nil {
		t.Fatalf("offline_dk_leases status CHECK must reject an out-of-set status")
	}

	// 3. valid ACTIVE lease insert.
	if _, err := db.Exec(leaseInsert90(),
		"L90", "D90", "V90", "G90", "0xbinding", checkpoint90(),
		"[\"UNLOCK\"]", 2, 2, 3, 5, "ACTIVE"); err != nil {
		t.Fatalf("valid ACTIVE lease insert: %v", err)
	}

	// 4. validity check rejects validity_end <= validity_start.
	if _, err := db.Exec(
		`INSERT INTO offline_dk_leases
		 (lease_id, device_id, vehicle_id, gateway_id, binding_digest,
		  authority_checkpoint_id, allowed_actions, validity_start, validity_end,
		  remaining_use_count, max_use_count, capability_epoch_at_issue,
		  trust_epoch_at_issue, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, NOW(), NOW(), 1, 1, 3, 5, 'ACTIVE')`,
		"L90-BADVAL", "D90", "V90", "G90", "0xbinding", checkpoint90(), "[\"UNLOCK\"]"); err == nil {
		t.Fatalf("offline_dk_leases validity CHECK must reject validity_end <= validity_start")
	}

	// 5. budget constraint rejects max_use_count == 0.
	if _, err := db.Exec(
		`INSERT INTO offline_dk_leases
		 (lease_id, device_id, vehicle_id, gateway_id, binding_digest,
		  authority_checkpoint_id, allowed_actions, validity_start, validity_end,
		  remaining_use_count, max_use_count, capability_epoch_at_issue,
		  trust_epoch_at_issue, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, NOW(), DATE_ADD(NOW(), INTERVAL 10 MINUTE),
		  0, 0, 3, 5, 'ACTIVE')`,
		"L90-BADBUD", "D90", "V90", "G90", "0xbinding", checkpoint90(), "[\"UNLOCK\"]"); err == nil {
		t.Fatalf("offline_dk_leases max_use_count CHECK must reject max_use_count == 0")
	}

	// 6. offline_dk_use_slots exists with the slot columns + status CHECK.
	assertUp90Columns(t, db, "offline_dk_use_slots",
		"slot_id", "lease_id", "sequence_no", "counter_value", "device_nonce",
		"requested_action", "payload_digest", "used_at", "device_receipt",
		"gateway_receipt", "status")

	// 7. counter CHECK rejects counter_value <= 0.
	if _, err := db.Exec(
		`INSERT INTO offline_dk_use_slots (slot_id, lease_id, sequence_no, counter_value, requested_action, status)
		 VALUES (?, ?, ?, ?, ?, 'CONSUMED')`,
		"S90-ZERO", "L90", 1, 0, "UNLOCK"); err == nil {
		t.Fatalf("offline_dk_use_slots counter CHECK must reject counter_value == 0")
	}

	// 8. status CHECK rejects an out-of-set status.
	if _, err := db.Exec(
		`INSERT INTO offline_dk_use_slots (slot_id, lease_id, sequence_no, counter_value, requested_action, status)
		 VALUES (?, ?, ?, ?, ?, 'BOGUS')`,
		"S90-BAD", "L90", 2, 100, "UNLOCK"); err == nil {
		t.Fatalf("offline_dk_use_slots status CHECK must reject an out-of-set status")
	}

	// 9. valid slot insert.
	if _, err := db.Exec(
		`INSERT INTO offline_dk_use_slots (slot_id, lease_id, sequence_no, counter_value, requested_action, status)
		 VALUES (?, ?, ?, ?, ?, 'CONSUMED')`,
		"S90-1", "L90", 1, 100, "UNLOCK"); err != nil {
		t.Fatalf("valid slot insert: %v", err)
	}

	// 10. UNIQUE(lease_id, sequence_no): second slot with same sequence_no rejected.
	if _, err := db.Exec(
		`INSERT INTO offline_dk_use_slots (slot_id, lease_id, sequence_no, counter_value, requested_action, status)
		 VALUES (?, ?, ?, ?, ?, 'CONSUMED')`,
		"S90-1B", "L90", 1, 200, "UNLOCK"); err == nil {
		t.Fatalf("uq_odkus_lease_sequence must reject a duplicate (lease_id, sequence_no)")
	}

	// 11. UNIQUE(lease_id, counter_value): second slot with same counter_value rejected.
	if _, err := db.Exec(
		`INSERT INTO offline_dk_use_slots (slot_id, lease_id, sequence_no, counter_value, requested_action, status)
		 VALUES (?, ?, ?, ?, ?, 'CONSUMED')`,
		"S90-1C", "L90", 2, 100, "UNLOCK"); err == nil {
		t.Fatalf("uq_odkus_lease_counter must reject a duplicate (lease_id, counter_value)")
	}

	// 12. Idempotent re-run is a no-op.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	assertUp90Columns(t, db, "offline_dk_leases", "lease_id")
}

func leaseInsert90() string {
	return `INSERT INTO offline_dk_leases
		(lease_id, device_id, vehicle_id, gateway_id, binding_digest,
		 authority_checkpoint_id, allowed_actions, validity_start, validity_end,
		 remaining_use_count, max_use_count, capability_epoch_at_issue,
		 trust_epoch_at_issue, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, NOW(), DATE_ADD(NOW(), INTERVAL 10 MINUTE), ?, ?, ?, ?, ?)`
}

// checkpoint90 returns a fixed 32-byte BINARY(32) checkpoint id for up90 tests.
func checkpoint90() []byte {
	return []byte("ckpt90" + "" + string(make([]byte, 26)))
}

func assertUp90Columns(t *testing.T, db *sql.DB, table string, want ...string) {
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
