//go:build integration

// up88 real-DB migration verification (RM2-07C Multi-ECU Target Binding, B2).
// Resets the schema, runs the full chain up1..up88 against a fresh database,
// then asserts:
//
//   - ota_vehicle_ecus exists with the vehicle->gateway->ecu inventory columns
//     and the ecu_role CHECK rejects an out-of-set role (B2: ecu-adas/body/ivi);
//
//   - PRs KEY (vehicle_id, ecu_id) rejects a second ECU row for the same
//     vehicle+ecu; the status CHECK rejects an out-of-set status;
//
//   - ota_target_ecus exists with the Release->TargetECU binding columns; the
//     status CHECK and UNIQUE(release_digest, target_vehicle, target_ecu)
//     binding guard reject a REPLAY of the same release->vehicle->ecu binding;
//
//   - a second RunMigrations is a no-op.
//
//     $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//     go test -tags=integration -run TestUp88RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp88RealDB(t *testing.T) {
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

	// 1. ota_vehicle_ecus exists with inventory columns.
	assertUp88Columns(t, db, "ota_vehicle_ecus",
		"vehicle_id", "gateway_id", "ecu_id", "ecu_role",
		"hardware_profile_sha256", "current_version", "status", "created_at", "updated_at")

	// 2. ecu_role CHECK rejects an out-of-set role (B2: no arbitrary target).
	if _, err := db.Exec(
		`INSERT INTO ota_vehicle_ecus (vehicle_id, gateway_id, ecu_id, ecu_role, hardware_profile_sha256, current_version, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		"V88", "G88", "ecu-radio", "ecu-radio", "hw88", "1.0.0", "ACTIVE"); err == nil {
		t.Fatalf("ota_vehicle_ecus ecu_role CHECK must reject a non-B2 role (ecu-radio)")
	}
	if _, err := db.Exec(
		`INSERT INTO ota_vehicle_ecus (vehicle_id, gateway_id, ecu_id, ecu_role, hardware_profile_sha256, current_version, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		"V88", "G88", "ecu-adas", "ecu-adas", "hw88", "1.0.0", "ACTIVE"); err != nil {
		t.Fatalf("valid ecu_role insert: %v", err)
	}

	// 3. PK (vehicle_id, ecu_id): a second row for the same vehicle+ecu rejected.
	if _, err := db.Exec(
		`INSERT INTO ota_vehicle_ecus (vehicle_id, gateway_id, ecu_id, ecu_role, hardware_profile_sha256, current_version, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		"V88", "G88", "ecu-adas", "ecu-adas", "hw88-b", "1.0.1", "ACTIVE"); err == nil {
		t.Fatalf("PK(vehicle_id, ecu_id) must reject a duplicate ECU id for the same vehicle")
	}

	// 4. status CHECK on ota_vehicle_ecus.
	if _, err := db.Exec(
		`INSERT INTO ota_vehicle_ecus (vehicle_id, gateway_id, ecu_id, ecu_role, hardware_profile_sha256, current_version, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		"V88b", "G88", "ecu-ivi", "ecu-ivi", "hw88", "1.0.0", "ADMIN_ROLE"); err == nil {
		t.Fatalf("ota_vehicle_ecus status CHECK must reject an out-of-set status")
	}

	// 5. ota_target_ecus exists + binding UNIQUE guard + status CHECK.
	assertUp88Columns(t, db, "ota_target_ecus",
		"target_id", "release_id", "release_digest", "supplier_id",
		"target_vehicle", "target_ecu", "hardware_profile_sha256", "from_version",
		"to_version", "compatibility_digest", "status", "created_at")

	digest88 := "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
	if _, err := db.Exec(
		`INSERT INTO ota_target_ecus
		 (target_id, release_id, release_digest, supplier_id, target_vehicle, target_ecu,
		  hardware_profile_sha256, from_version, to_version, compatibility_digest, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'BOUND')`,
		"T88-1", "REL-88", digest88, "SUP-88", "V88", "ecu-adas", "hw88", "1.0.0", "1.1.0",
		"dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"); err != nil {
		t.Fatalf("insert target ecu binding: %v", err)
	}
	// Replay with same (release_digest, target_vehicle, target_ecu) -> rejected.
	if _, err := db.Exec(
		`INSERT INTO ota_target_ecus
		 (target_id, release_id, release_digest, supplier_id, target_vehicle, target_ecu,
		  hardware_profile_sha256, from_version, to_version, compatibility_digest, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'BOUND')`,
		"T88-2", "REL-88", digest88, "SUP-88", "V88", "ecu-adas", "hw88", "1.0.0", "1.1.0",
		"dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"); err == nil {
		t.Fatalf("uq_ota_target_ecus_binding must reject a replay of the same release->vehicle->ECU binding")
	}
	if _, err := db.Exec(
		`INSERT INTO ota_target_ecus
		 (target_id, release_id, release_digest, supplier_id, target_vehicle, target_ecu,
		  hardware_profile_sha256, from_version, to_version, compatibility_digest, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'ILLEGAL')`,
		"T88-3", "REL-88", digest88, "SUP-88", "V88", "ecu-ivi", "hw88", "1.0.0", "1.1.0",
		"dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"); err == nil {
		t.Fatalf("ota_target_ecus status CHECK must reject an out-of-set status")
	}

	// 6. Idempotent re-run is a no-op.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	assertUp88Columns(t, db, "ota_vehicle_ecus", "vehicle_id")
}

func assertUp88Columns(t *testing.T, db *sql.DB, table string, want ...string) {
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
