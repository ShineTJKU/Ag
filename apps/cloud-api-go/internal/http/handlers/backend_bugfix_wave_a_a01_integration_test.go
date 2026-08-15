//go:build integration

// BACKEND-BUGFIX-WAVE-A A01 (DK-F1 + DK-F11): /digital-key/status must
//   - return offline-dk-lease truth from the real up90 columns
//     (validity_start/validity_end — NOT valid_from/valid_until which do not
//     exist on offline_dk_leases and produced a swallowed SQL 1054);
//   - propagate query failures as 5xx instead of a silent 200 with an empty
//     list (the previous queryMaps swallowed every error);
//   - report summary counts that match DB truth (DK-F11: authorized must not
//     count REVOKED/expired grants; revoked must not be double-counted);
//   - report an honest EMPTY state when there are zero rows.
//
// Real MySQL (aegisdrive_rm2_test). SERIAL (-p 1).
package handlers

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func a01DSN() string {
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func a01DB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", a01DSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (aegisdrive-rm2-mysql :33308): %v", err)
	}
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func a01Clean(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, tbl := range []string{"digital_key_grants", "offline_dk_leases", "operator_audit_logs", "vehicle_gateway_bindings"} {
		if _, err := db.Exec("DELETE FROM " + tbl); err != nil {
			t.Fatalf("clean %s: %v", tbl, err)
		}
	}
}

// CASE 1 (non-empty lease returned) + CASE 3 (counts == DB truth) + CASE 4
// (zero rows honest) are covered below. CASE 2 (broken query -> 5xx) is
// covered by TestA01DigitalKeyStatusQueryFailure5xx.

func TestA01DigitalKeyStatusLeaseTruthAndCounts(t *testing.T) {
	db := a01DB(t)
	a01Clean(t, db)

	now := time.Now()
	// CASE 1: seed a REAL offline DK lease (up90 columns validity_start/validity_end).
	leaseID := "L-A01"
	ckptHex := strings.Repeat("ab", 32)
	if _, err := db.Exec(`
		INSERT INTO offline_dk_leases
			(lease_id, device_id, vehicle_id, gateway_id, binding_digest,
			 authority_checkpoint_id, allowed_actions, validity_start, validity_end,
			 remaining_use_count, max_use_count, capability_epoch_at_issue,
			 trust_epoch_at_issue, status)
		VALUES (?, 'DEV-A01', 'VEH-A01', 'GW-A01', '0xbeef',
		        UNHEX(?), '["UNLOCK"]', ?, ?, 3, 5, 1, 1, 'ACTIVE')`, leaseID, ckptHex, now.Add(-time.Hour), now.Add(time.Hour)); err != nil {
		t.Fatalf("seed lease: %v", err)
	}

	// CASE 3: seed grants for DK-F11 counting. Each grant must fall into
	// exactly one bucket: authorized / revoked / expired.
	in7d := now.Add(7 * 24 * time.Hour)
	past1d := now.Add(-24 * time.Hour)
	grants := []struct {
		id, status string
		validUntil *time.Time
		revokedAt  *time.Time
	}{
		{"g-act", "ACTIVE", &in7d, nil},
		{"g-exp", "ACTIVE", &past1d, nil},
		{"g-exp2", "EXPIRED", &past1d, nil},
		{"g-rev", "REVOKED", &in7d, &now},
	}
	for _, g := range grants {
		if _, err := db.Exec(`
			INSERT INTO digital_key_grants
				(grant_id, request_id, vehicle_id, gateway_id, holder_id, device_id, scopes,
				 status, valid_from, valid_until, revoked_at, created_at, updated_at)
			VALUES (?, 'req-a01', 'VEH-A01', 'GW-A01', 'H-A01', 'D-A01', CAST('["UNLOCK"]' AS JSON),
			        ?, NOW(), ?, ?, NOW(), NOW())`, g.id, g.status, g.validUntil, g.revokedAt); err != nil {
			t.Fatalf("seed grant %s: %v", g.id, err)
		}
	}

	h := &Handlers{DB: db, Config: &config.Config{}}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/digital-key/status", nil)
	rec := httptest.NewRecorder()
	h.DigitalKeyStatus(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status code = %d, body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()

	// CASE 1: the real lease must appear (before the fix the leases subquery
	// was a swallowed SQL 1054 and leases was always []).
	if !strings.Contains(body, leaseID) {
		t.Fatalf("response must include the real offline DK lease %s (leases subquery broken?): %s", leaseID, body)
	}

	// CASE 3: summary counts must equal DB truth (authorized=1, revoked=1,
	// expired=2). The REVOKED grant must not be double-counted.
	for _, want := range []string{
		"\"authorized\":1",
		"\"revoked\":1",
		"\"expired\":2",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("summary must contain %s; body=%s", want, body)
		}
	}
}

func TestA01DigitalKeyStatusQueryFailure5xx(t *testing.T) {
	db := a01DB(t)
	a01Clean(t, db)

	// CASE 2: break the leases query by temporarily renaming the table away.
	// The handler must return 5xx (NOT a 200 with an empty list).
	if _, err := db.Exec("RENAME TABLE offline_dk_leases TO offline_dk_leases_a01_backup"); err != nil {
		t.Fatalf("rename away offline_dk_leases: %v", err)
	}
	defer func() {
		if _, err := db.Exec("RENAME TABLE offline_dk_leases_a01_backup TO offline_dk_leases"); err != nil {
			t.Errorf("restore offline_dk_leases: %v", err)
		}
	}()

	h := &Handlers{DB: db, Config: &config.Config{}}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/digital-key/status", nil)
	rec := httptest.NewRecorder()
	h.DigitalKeyStatus(rec, req)
	if rec.Code < 500 {
		t.Fatalf("broken query must surface as 5xx, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "offline_dk_leases") {
		t.Fatalf("5xx error must name the failing table: %s", rec.Body.String())
	}
}

func TestA01DigitalKeyStatusZeroRowsHonestEmpty(t *testing.T) {
	db := a01DB(t)
	a01Clean(t, db)

	// CASE 4: zero rows -> honest EMPTY, not fabricated data.
	h := &Handlers{DB: db, Config: &config.Config{}}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/digital-key/status", nil)
	rec := httptest.NewRecorder()
	h.DigitalKeyStatus(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status code = %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "EMPTY") {
		t.Fatalf("zero rows must report honest EMPTY: %s", body)
	}
	for _, want := range []string{"\"authorized\":0", "\"revoked\":0", "\"expired\":0"} {
		if !strings.Contains(body, want) {
			t.Fatalf("zero rows must report %s; body=%s", want, body)
		}
	}
}
