//go:build integration

// up92 real-DB migration verification (RM2-09 V2X Pseudonym / AllocationEpoch
// domain model; 决策 J/K). Resets the schema, runs the full chain up1..up92
// against the REAL RM2 test MySQL, then asserts:
//
//   - v2x_allocations exists with the allocation columns;
//   - status CHECK rejects an out-of-set status;
//   - UNIQUE(pseudonym_id) rejects a duplicate pseudonym allocation;
//   - counter CHECK rejects counter_ceiling <= counter_floor;
//   - validity CHECK rejects valid_until < valid_from;
//   - a valid ACTIVE allocation insert succeeds;
//   - lifecycle statuses EXHAUSTED / EXPIRED / REVOKED are individually lawful;
//   - a second RunMigrations is a no-op (idempotent).
package migrations

import (
	"database/sql"
	"fmt"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp92RealDB(t *testing.T) {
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

	// 1. v2x_allocations exists with the allocation columns.
	assertUp92Columns(t, db, "v2x_allocations",
		"allocation_id", "pseudonym_id", "vehicle_id", "epoch_id", "valid_from",
		"valid_until", "counter_floor", "counter_ceiling", "quota_remaining",
		"trust_epoch_at_issue", "status", "created_at")

	// 2. status CHECK rejects an out-of-set status.
	if _, err := db.Exec(allocInsert92("A-BADSTATUS"), "BADSTATUS"); err == nil {
		t.Fatalf("v2x_allocations status CHECK must reject an out-of-set status")
	}

	// 3. counter CHECK rejects counter_ceiling == counter_floor.
	if _, err := db.Exec(allocInsert92WithCounter("A-BADCOUNTER", 100, 100), "ACTIVE"); err == nil {
		t.Fatalf("v2x_allocations counter CHECK must reject counter_ceiling == counter_floor")
	}
	// counter CHECK rejects counter_ceiling < counter_floor.
	if _, err := db.Exec(allocInsert92WithCounter("A-BADCOUNTER2", 100, 50), "ACTIVE"); err == nil {
		t.Fatalf("v2x_allocations counter CHECK must reject counter_ceiling < counter_floor")
	}

	// 4. validity CHECK rejects valid_until < valid_from.
	if _, err := db.Exec(
		`INSERT INTO v2x_allocations
		  (allocation_id, pseudonym_id, vehicle_id, epoch_id, valid_from, valid_until,
		   counter_floor, counter_ceiling, quota_remaining, trust_epoch_at_issue, status)
		 VALUES (?, ?, ?, ?, NOW(), DATE_SUB(NOW(), INTERVAL 1 MINUTE), 0, 100, 100, 5, 'ACTIVE')`,
		"A-BADVAL", "P-BADVAL", "V92", "E92"); err == nil {
		t.Fatalf("v2x_allocations validity CHECK must reject valid_until < valid_from")
	}

	// 5. valid ACTIVE allocation insert succeeds.
	if _, err := db.Exec(allocInsert92("A-OK"), "ACTIVE"); err != nil {
		t.Fatalf("valid ACTIVE allocation insert: %v", err)
	}
	// 6. UNIQUE(pseudonym_id): a second allocation reusing the pseudonym of A-OK
	//    (P-A-OK) is rejected.
	if _, err := db.Exec(
		`INSERT INTO v2x_allocations
		  (allocation_id, pseudonym_id, vehicle_id, epoch_id, valid_from, valid_until,
		   counter_floor, counter_ceiling, quota_remaining, trust_epoch_at_issue, status)
		 VALUES (?, ?, ?, ?, NOW(), DATE_ADD(NOW(), INTERVAL 10 MINUTE), 0, 100, 100, 5, 'ACTIVE')`,
		"A-DUP", "P-A-OK", "V92", "E92"); err == nil {
		t.Fatalf("uq_v2x_alloc_pseudonym must reject a duplicate pseudonym_id")
	}

	// 7. lifecycle statuses are individually lawful.
	for _, st := range []string{"EXHAUSTED", "EXPIRED", "REVOKED"} {
		if _, err := db.Exec(allocInsert92("A-LIFE-"+st), st); err != nil {
			t.Fatalf("status %q must be lawful: %v", st, err)
		}
	}

	// 8. Idempotent re-run is a no-op.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	assertUp92Columns(t, db, "v2x_allocations", "allocation_id")
}

func allocInsert92(allocID string) string {
	return fmt.Sprintf(`INSERT INTO v2x_allocations
		(allocation_id, pseudonym_id, vehicle_id, epoch_id, valid_from, valid_until,
		 counter_floor, counter_ceiling, quota_remaining, trust_epoch_at_issue, status)
		VALUES ('%s', 'P-%s', 'V92', 'E92', NOW(), DATE_ADD(NOW(), INTERVAL 10 MINUTE),
		 0, 100, 100, 5, ?)`, allocID, allocID)
}

func allocInsert92WithCounter(allocID string, floor, ceiling int) string {
	return fmt.Sprintf(`INSERT INTO v2x_allocations
		(allocation_id, pseudonym_id, vehicle_id, epoch_id, valid_from, valid_until,
		 counter_floor, counter_ceiling, quota_remaining, trust_epoch_at_issue, status)
		VALUES ('%s', 'P-%s', 'V92', 'E92', NOW(), DATE_ADD(NOW(), INTERVAL 10 MINUTE),
		 %d, %d, 100, 5, ?)`, allocID, allocID, floor, ceiling)
}

func assertUp92Columns(t *testing.T, db *sql.DB, table string, want ...string) {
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
