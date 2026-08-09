//go:build integration

// up82 real-DB migration verification (RM2-03A Eligibility production port,
// RM2-D2 §15-§16 + RM2-00B AUTHORITY_MODEL §3.3; migration plan RM2-00B MIG
// v1 M3=82).
//
// Resets the schema, runs the full chain up1..up82 against a fresh database,
// then asserts:
//
//   - eligibility_profiles exists with the §16 versioned columns and the ##3.3
//     status CHECK constraint (ACTIVE/RESTRICTED/PROBATION/SUSPENDED/REVOKED/
//     EXPIRED) rejecting an out-of-set status;
//
//   - the UNIQUE(subject_id, subject_type, domain, version) guard rejects a
//     duplicate profile version for the same (subject, domain);
//
//   - a second RunMigrations is a no-op (no duplicated objects/indexes).
//
//     $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//     go test -tags=integration -run TestUp82RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp82RealDB(t *testing.T) {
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

	// 1. eligibility_profiles exists with the RM2-D2 §16 versioned columns.
	assertUp84Columns(t, db, "eligibility_profiles",
		"profile_id", "subject_id", "subject_type", "domain", "status",
		"valid_from", "valid_until", "restriction_set_json", "reason_codes_json",
		"policy_version", "source_evidence_root", "version", "previous_digest",
		"profile_digest", "created_at", "updated_at")

	// 2. The status CHECK rejects an out-of-set status (§3.3 frozen set).
	if _, err := db.Exec(
		`INSERT INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status, valid_from, profile_digest)
		 VALUES ('elig-bad-status', 'gw-1', 'GATEWAY', 'ota', 'INVALID_STATUS', NOW(), '0x00')`); err == nil {
		t.Fatalf("eligibility_profiles status CHECK must reject 'INVALID_STATUS'")
	}
	// A valid status inserts fine (also proves CHECK range is inclusive).
	if _, err := db.Exec(
		`INSERT INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status, valid_from, profile_digest)
		 VALUES ('elig-ok-status', 'gw-1', 'GATEWAY', 'ota', 'ACTIVE', NOW(), '0x00')`); err != nil {
		t.Fatalf("eligibility_profiles status CHECK must accept ACTIVE: %v", err)
	}

	// 3. UNIQUE(subject_id, subject_type, domain, version) guard: two rows for
	// the same (subject, domain, version) are rejected.
	if _, err := db.Exec(
		`INSERT INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status, valid_from, version, profile_digest)
		 VALUES ('elig-p1', 'gw-2', 'GATEWAY', 'ota', 'ACTIVE', NOW(), 1, '0x01')`); err != nil {
		t.Fatalf("insert first eligibility profile: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status, valid_from, version, profile_digest)
		 VALUES ('elig-p2', 'gw-2', 'GATEWAY', 'ota', 'ACTIVE', NOW(), 1, '0x02')`); err == nil {
		t.Fatalf("duplicate (subject, domain, version) must be rejected")
	}
	assertUniqueIndex(t, db, "eligibility_profiles", "uq_elig_profile_subject_domain")

	// 4. Re-run migrations — idempotent no-op (objects/indexes must not duplicate).
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	assertUniqueIndex(t, db, "eligibility_profiles", "uq_elig_profile_subject_domain")
}
