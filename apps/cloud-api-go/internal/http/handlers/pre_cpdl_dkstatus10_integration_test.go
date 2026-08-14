//go:build integration

// PRE-CPDL-DKSTATUS-10 (TASK-10): /digital-key/status must aggregate the REAL
// DK authority tables (digital_key_grants / offline_dk_leases) and must NOT
// use ota_key_grants as DK truth (OTA rows are OTA truth, not DK status).
//
// Real MySQL (aegisdrive_rm2_test). SERIAL (-p 1).
package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func TestDigitalKeyStatusUsesDKTruth_RealDB(t *testing.T) {
	db, err := sql.Open("mysql", t10DSN())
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
	_, _ = db.Exec("DELETE FROM digital_key_grants")
	_, _ = db.Exec("DELETE FROM offline_dk_leases")
	_, _ = db.Exec("DELETE FROM operator_audit_logs")

	// Seed a REAL DK grant (authoritative DK truth)
	if _, err := db.Exec(
		"INSERT INTO digital_key_grants (grant_id, request_id, vehicle_id, gateway_id, holder_id, device_id, scopes, status, valid_from, valid_until, created_at, updated_at) VALUES (?, ?, 'veh-t10', 'gw-t10', 'sbj-t10', 'dev-t10', CAST(? AS JSON), 'ACTIVE', NOW(), NOW(), NOW(), NOW())",
		"dkg-t10", "req-t10", "[\"UNLOCK\"]"); err != nil {
		t.Fatalf("seed DK grant: %v", err)
	}

	// Seed an OTA grant that MUST NOT appear as DK truth
	if _, err := db.Exec(
		"INSERT IGNORE INTO ota_key_grants (key_grant_id, vehicle_id, gateway_id, status) VALUES ('otakg-t10', 'veh-ota-t10', 'gw-ota-t10', 'active')"); err != nil {
		t.Fatalf("seed OTA grant: %v", err)
	}

	h := &Handlers{DB: db, Config: &config.Config{}}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/digital-key/status", nil)
	rec := httptest.NewRecorder()
	h.DigitalKeyStatus(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "dkg-t10") {
		t.Fatalf("response must include the REAL DK grant (dkg-t10): %s", body)
	}
	if strings.Contains(body, "otakg-t10") {
		t.Fatalf("response must NOT report OTA grants as DK truth: %s", body)
	}
}

func t10DSN() string {
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

var _ = context.Background
var _ = chi.NewRouter