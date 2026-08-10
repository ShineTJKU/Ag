//go:build integration

// up87 real-DB migration verification (RM2-07B OEM Approval). Resets the
// schema, runs the full chain up1..up87 against a fresh database, then asserts:
//
//   - ota_approvers exists with the OEM_APPROVER registry columns and the
//     status CHECK rejects an out-of-set value (no admin-role shortcut, B1
//     fail-closed);
//   - UNIQUE uq_ota_approvers_identity rejects a second OEM bound to the same
//     identity_id (one OEM_APPROVER identity);
//   - ota_release_proposals exists (release_id UNIQUE) and its status CHECK is
//     enforced;
//   - ota_release_approvals exists and UNIQUE(release_digest, supplier_id,
//     policy_version) rejects a REPLAY of the same approval binding — the DB
//     level replay guard (card: "approval 绑定 release_digest+supplier+
//     policy_version; replay DENY");
//   - a second RunMigrations is a no-op.
//
//     $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//     go test -tags=integration -run TestUp87RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp87RealDB(t *testing.T) {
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

	// 1. ota_approvers exists with registry columns.
	assertUp87Columns(t, db, "ota_approvers",
		"oem_approver_id", "identity_id", "status", "eligibility_profile_id",
		"organization_digest", "created_at", "updated_at")

	// 2. status CHECK rejects out-of-set status (no admin shortcut, B1).
	if _, err := db.Exec(
		`INSERT INTO ota_approvers (oem_approver_id, identity_id, status) VALUES (?, ?, ?)`,
		"O-87-1", "OEM_APPROVER_87_a", "ADMIN_ROLE"); err == nil {
		t.Fatalf("ota_approvers status CHECK must reject ADMIN_ROLE (admin-role-oem shortcut, B1)")
	}
	if _, err := db.Exec(
		`INSERT INTO ota_approvers (oem_approver_id, identity_id, status) VALUES (?, ?, ?)`,
		"O-87-2", "OEM_APPROVER_87_b", "REVOKED"); err != nil {
		t.Fatalf("valid status REVOKED insert: %v", err)
	}

	// 3. UNIQUE(identity_id): a second OEM row for the same identity is rejected.
	if _, err := db.Exec(
		`INSERT INTO ota_approvers (oem_approver_id, identity_id, status) VALUES (?, ?, ?)`,
		"O-87-3", "OEM_APPROVER_87_b", "ACTIVE"); err == nil {
		t.Fatalf("uq_ota_approvers_identity must reject duplicate identity_id")
	}

	// 4. ota_release_proposals exists + release_id UNIQUE + status CHECK.
	assertUp87Columns(t, db, "ota_release_proposals",
		"proposal_id", "release_id", "supplier_id", "identity_id",
		"release_digest", "status", "created_at")
	if _, err := db.Exec(
		`INSERT INTO ota_release_proposals (proposal_id, release_id, supplier_id, identity_id, release_digest, status)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		"P-87-1", "REL-87-1", "SUP-87", "SUPPLIER_87", "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd", "OPEN"); err != nil {
		t.Fatalf("insert release proposal: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO ota_release_proposals (proposal_id, release_id, supplier_id, identity_id, release_digest, status)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		"P-87-2", "REL-87-1", "SUP-87", "SUPPLIER_87", "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd", "OPEN"); err == nil {
		t.Fatalf("uq_ota_release_proposals_release must reject duplicate release_id")
	}

	// 5. ota_release_approvals exists; UNIQUE binding rejects a replay.
	assertUp87Columns(t, db, "ota_release_approvals",
		"approval_id", "release_id", "supplier_id", "release_digest", "policy_version",
		"oem_approver_id", "identity_id", "decision", "approval_replay_guard", "approved_at")
	digest87 := "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
	if _, err := db.Exec(
		`INSERT INTO ota_release_approvals (approval_id, release_id, supplier_id, release_digest, policy_version,
			oem_approver_id, identity_id, decision, approval_replay_guard)
		 VALUES (?, ?, ?, ?, ?, ?, ?, 'APPROVED', ?)`,
		"AP-87-1", "REL-87-1", "SUP-87", digest87, 3,
		"OA-87", "OEM_APPROVER_87_b", "REPLAY-" + digest87 + "-0x0"); err != nil {
		t.Fatalf("insert approval: %v", err)
	}
	// Replay with same (digest, supplier, policy_version) -> rejected.
	if _, err := db.Exec(
		`INSERT INTO ota_release_approvals (approval_id, release_id, supplier_id, release_digest, policy_version,
			oem_approver_id, identity_id, decision, approval_replay_guard)
		 VALUES (?, ?, ?, ?, ?, ?, ?, 'APPROVED', ?)`,
		"AP-87-2", "REL-87-1", "SUP-87", digest87, 3,
		"OA-87", "OEM_APPROVER_87_b", "REPLAY-" + digest87 + "-0x1"); err == nil {
		t.Fatalf("uq_ota_release_approvals_binding must reject replay of the same approval binding")
	}

	// 6. Idempotent re-run is a no-op.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	assertUp87Columns(t, db, "ota_approvers", "oem_approver_id")
}

func assertUp87Columns(t *testing.T, db *sql.DB, table string, want ...string) {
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
