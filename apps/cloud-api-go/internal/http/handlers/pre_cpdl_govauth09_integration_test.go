//go:build integration

// PRE-CPDL-GOVAUTH-09 (TASK-09) acceptance: governance authorization grants
// are PERSISTED (the fabricated GRANT-PUB-/GRANT-VEH- is gone):
//   - POST /governance/publishers/authorize -> real persisted grant_id
//   - GET /governance/authorizations/{grantId} reads the SAME row after
//     restart (fresh connection)
//   - chain unavailable (ChainRegistry nil) -> grant stays PENDING_CHAIN
//     (NEVER ACTIVE without a real anchored receipt)
//
// Real MySQL (aegisdrive_rm2_test). SERIAL (-p 1).
package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/application/operationssvc"
	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func t9DSN() string {
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func TestGovernanceAuthzPersisted_RealDB(t *testing.T) {
	db, err := sql.Open("mysql", t9DSN())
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
	_, _ = db.Exec("DELETE FROM governance_authorization_grants")
	_, _ = db.Exec("DELETE FROM vehicle_gateway_bindings WHERE gateway_id = 'gw-t9'")
	_, _ = db.Exec("DELETE FROM vehicles WHERE vehicle_id = 'veh-t9'")
	_, _ = db.Exec("DELETE FROM operations WHERE business_type = 'GOV_AUTHORIZE_PUBLISHER'")

	// Seed an ACTIVE vehicle with a chain-confirmed gateway binding.
	if _, err := db.Exec("INSERT INTO vehicles (vehicle_id, vin, model, status) VALUES ('veh-t9', 'VIN-T9', 'T9', 'ACTIVE')"); err != nil {
		t.Fatalf("seed vehicle: %v", err)
	}
	if _, err := db.Exec("INSERT INTO vehicle_gateway_bindings (vehicle_id, gateway_id, status, bind_block_number) VALUES ('veh-t9', 'gw-t9', 'ACTIVE', 100)"); err != nil {
		t.Fatalf("seed binding: %v", err)
	}

	// ChainRegistry is nil -> the RPC-down / un-wired case: the grant is
	// persisted PENDING_CHAIN and must NEVER be ACTIVE.
	h := &Handlers{DB: db, Config: &config.Config{}, OperationSvc: operationssvc.NewService()}
	r := chi.NewRouter()
	r.Post("/governance/publishers/authorize", h.AuthorizePublisher)
	r.Get("/governance/authorizations/{grantId}", h.GetAuthorization)

	code, out := t9Post(r, "/governance/publishers/authorize", map[string]interface{}{
		"entity_id": "veh-t9", "domain": "publisher",
	})
	if code != http.StatusOK {
		t.Fatalf("authorize = %d %v", code, out)
	}
	data, _ := out["data"].(map[string]interface{})
	grantID, _ := data["grant_id"].(string)
	if grantID == "" || !strings.HasPrefix(grantID, "GOV-PUB-") {
		t.Fatalf("must return a persisted GOV-PUB- grant_id, got %v", data)
	}

	// Row persisted: PENDING_CHAIN, PENDING, operation_id set.
	var state, chainStatus, opID string
	if err := db.QueryRowContext(context.Background(),
		"SELECT state, chain_status, COALESCE(operation_id,'') FROM governance_authorization_grants WHERE grant_id = ?", grantID).Scan(&state, &chainStatus, &opID); err != nil {
		t.Fatalf("grant row must exist: %v", err)
	}
	if state != "PENDING_CHAIN" || chainStatus != "PENDING" {
		t.Fatalf("grant must be PENDING_CHAIN/PENDING with chain down, got %s/%s", state, chainStatus)
	}
	if opID == "" {
		t.Fatal("grant must carry the operation_id (TASK-06 threading)")
	}

	// RESTART: fresh connection reads the same persisted grant.
	db2, err := sql.Open("mysql", t9DSN())
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer db2.Close()
	var state2 string
	if err := db2.QueryRowContext(context.Background(),
		"SELECT state FROM governance_authorization_grants WHERE grant_id = ?", grantID).Scan(&state2); err != nil {
		t.Fatalf("restart read-back failed: %v", err)
	}
	if state2 != "PENDING_CHAIN" {
		t.Fatalf("restart must preserve the grant, got %s", state2)
	}

	// GET /governance/authorizations/{grantId} reads the same row.
	req := httptest.NewRequest(http.MethodGet, "/governance/authorizations/"+grantID, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), grantID) {
		t.Fatalf("GET grant = %d %s", rec.Code, rec.Body.String())
	}
}

func t9Post(r http.Handler, path string, body map[string]interface{}) (int, map[string]interface{}) {
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(string(raw)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	var out map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}