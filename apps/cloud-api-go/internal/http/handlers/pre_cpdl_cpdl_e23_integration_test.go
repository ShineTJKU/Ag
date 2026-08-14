//go:build integration

// CPDL E2/E3 acceptance (console.go):
//   - GET /console/vehicles returns DETERMINISTIC cursor pagination
//     (no duplication, no omission across pages)
//   - GET /console/vehicles/{id} returns Vehicle360 blocks with
//     authority / freshness annotations (UNKNOWN identity when no mapping)
//   - GET /console/vehicles/{id}/activity returns the operation_id mainline
//
// Real MySQL (aegisdrive_rm2_test). SERIAL (-p 1).
package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func tE23DSN() string {
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func TestCPDLVehicles_Pagination_And_Vehicle360_RealDB(t *testing.T) {
	db, err := sql.Open("mysql", tE23DSN())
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

	// deterministic synthetic fleet
	for _, vid := range []string{"veh-e2-01", "veh-e2-02", "veh-e2-03", "veh-e2-04", "veh-e2-05"} {
		_, _ = db.Exec("DELETE FROM vehicles WHERE vehicle_id = ?", vid)
		if _, err := db.Exec("INSERT INTO vehicles (vehicle_id, vin, model, status) VALUES (?, ?, 'M', 'ACTIVE')", vid, "VIN-"+vid); err != nil {
			t.Fatalf("seed %s: %v", vid, err)
		}
	}
	_, _ = db.Exec("DELETE FROM operations WHERE subject_id = 'veh-e2-02'")
	if _, err := db.Exec("INSERT INTO operations (operation_id, business_type, subject_id, status, created_at, terminal_at) VALUES ('op-e2-0001', 'DK_ONLINE_AUTH', 'veh-e2-02', 'EXECUTED', NOW(), NULL)"); err != nil {
		t.Fatalf("seed op: %v", err)
	}

	h := &Handlers{DB: db}
	r := chi.NewRouter()
	r.Get("/console/vehicles", h.ConsoleListVehicles)
	r.Get("/console/vehicles/{id}", h.ConsoleGetVehicle)
	r.Get("/console/vehicles/{id}/activity", h.ConsoleVehicleActivity)

	// ---- page 1: limit=2 -> first two vehicles + next_cursor -------
	code, body := tE23Get(r, "/console/vehicles?limit=2")
	if code != http.StatusOK {
		t.Fatalf("list page1 = %d %s", code, body)
	}
	var page1 struct {
		Data struct {
			Items      []map[string]interface{} `json:"items"`
			NextCursor string                   `json:"next_cursor"`
			HasMore    bool                     `json:"has_more"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &page1); err != nil {
		t.Fatalf("unmarshal page1: %v", err)
	}
	if len(page1.Data.Items) != 2 || !page1.Data.HasMore || page1.Data.NextCursor == "" {
		t.Fatalf("page1: items=%d has_more=%v next=%q", len(page1.Data.Items), page1.Data.HasMore, page1.Data.NextCursor)
	}

	// ---- page 2: cursor -> next two, no duplication ----------------
	code, body = tE23Get(r, "/console/vehicles?limit=2&cursor="+page1.Data.NextCursor)
	if code != http.StatusOK {
		t.Fatalf("list page2 = %d %s", code, body)
	}
	var page2 struct{ Data struct{ Items []map[string]interface{} `json:"items"`; NextCursor string `json:"next_cursor"`; HasMore bool `json:"has_more"` } `json:"data"` }
	if err := json.Unmarshal([]byte(body), &page2); err != nil {
		t.Fatalf("unmarshal page2: %v", err)
	}
	if len(page2.Data.Items) != 2 || !page2.Data.HasMore {
		t.Fatalf("page2: items=%d has_more=%v", len(page2.Data.Items), page2.Data.HasMore)
	}
	seen := map[string]bool{}
	for _, it := range append(append([]map[string]interface{}{}, page1.Data.Items...), page2.Data.Items...) {
		vid, _ := it["vehicle_id"].(string)
		if seen[vid] {
			t.Fatalf("duplicate vehicle across pages: %s", vid)
		}
		seen[vid] = true
	}

	// ---- Vehicle360: blocks + authority annotations ----------------
	code, body = tE23Get(r, "/console/vehicles/veh-e2-02")
	if code != http.StatusOK {
		t.Fatalf("vehicle360 = %d %s", code, body)
	}
	if !strings.Contains(body, "\"authority\":\"AUTHORITATIVE\"") || !strings.Contains(body, "\"vehicle_id\":\"veh-e2-02\"") {
		t.Fatalf("vehicle360 missing authority annotations or vehicle_id: %s", body)
	}
	// no real subject mapping -> identity block must be UNKNOWN/UNAVAILABLE (honest)
	if !strings.Contains(body, "UNAVAILABLE") {
		t.Fatalf("vehicle360 must express UNKNOWN identity honestly: %s", body)
	}

	// ---- Activity: operation_id mainline ---------------------------
	code, body = tE23Get(r, "/console/vehicles/veh-e2-02/activity")
	if code != http.StatusOK {
		t.Fatalf("activity = %d %s", code, body)
	}
	if !strings.Contains(body, "op-e2-0001") || !strings.Contains(body, "\"mainline\":\"operation_id\"") {
		t.Fatalf("activity must surface the operation_id mainline: %s", body)
	}
}

func tE23Get(r http.Handler, path string) (int, string) {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}