//go:build integration

// RM2-07C Multi-ECU Target Binding — HTTP end-to-end over a real database.
// Boots a minimal chi router with the actual production handlers + auth
// middleware (the same routes wired in internal/http/router.go for the
// /ota/ecus/* surface) and drives the live MySQL:
//
//   - admin JWT -> POST /api/v1/ota/ecus              -> 200 (register an ECU in the vehicle inventory)
//   - POST /api/v1/ota/ecus/bind-target (coherent binding) -> 200 BOUND + server-computed compatibility digest
//   - POST /api/v1/ota/ecus/execute-sim (SIMULATED provider) -> 200 SIMULATED_EXECUTED
//   - second execute-sim (already EXECUTED)     -> 403 TARGET_ECU_UNKNOWN
//   - hardward mismatch binding                 -> 403 HARDWARE_MISMATCH
//   - replay binding                            -> 403 REPLAY_DETECTED
//
// This verifies the handler + router + gate + provider + migrations wiring
// through the real HTTP surface against real MySQL.
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -p 1 -tags=integration -run TestECUTargetHTTP ./internal/http/handlers/
package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/http/middleware"
)

func ecuHTTPDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("AEGIS_TEST_MYSQL_DSN")
	if dsn == "" {
		dsn = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// buildECURouter mounts the production ECU handlers + auth middleware the same
// way internal/http/router.go does.
//
// BACKEND-BUGFIX-WAVE-A A02 (OTA-F02): bind-target is now JWT+RBAC protected
// (ota:manage) exactly like the production router; execute-sim is NOT
// registered in the production router (SIMULATED capability with no product
// caller) — its handler remains available for direct invocation in this test.
func buildECURouter(t *testing.T, db *sql.DB) (http.Handler, *Handlers) {
	t.Helper()
	h := &Handlers{
		DB:     db,
		Config: &config.Config{JWTSecret: testJWTSecret},
	}
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(h.Config.JWTSecret))
			r.Use(middleware.RequirePermission("ota:manage"))
			r.Post("/ota/ecus/bind-target", h.BindTargetECU)
			r.Post("/ota/ecus", h.RegisterVehicleECU)
		})
	})
	return r, h
}

func TestECUTargetHTTP(t *testing.T) {
	db := ecuHTTPDB(t)
	router, h := buildECURouter(t, db)
	adminTok := mintAdminJWT()
	suffix := time.Now().UTC().Format("150405000")

	vehicle := "VEH-HTTP-" + suffix
	gateway := "GW-HTTP-" + suffix
	releaseID := "REL-HTTP-" + suffix
	digest := "aabbccddeeff00112233445566778899aabbccddeeff00112233445566778899"
	hw := "hw-http-" + suffix

	// Seed the vehicle bound to the gateway (authoritative vehicle table).
	if _, err := db.Exec(
		`INSERT INTO vehicles (vehicle_id, vin, model, status, gateway_id) VALUES (?, ?, ?, 'ACTIVE', ?)
		 ON DUPLICATE KEY UPDATE gateway_id = VALUES(gateway_id)`,
		vehicle, "VIN-HTTP-"+suffix, "model", gateway); err != nil {
		t.Fatalf("seed vehicle: %v", err)
	}

	// ---- register an ECU in the vehicle inventory (admin) ----
	code, res := doReq(t, router, "POST", "/api/v1/ota/ecus",
		map[string]interface{}{"vehicle_id": vehicle, "gateway_id": gateway, "ecu_id": "ecu-adas",
			"ecu_role": "ecu-adas", "hardware_profile": hw, "current_version": "1.0.0", "status": "ACTIVE"},
		adminTok)
	if code != 200 {
		t.Fatalf("register ECU: want 200 got %d res=%v", code, res)
	}

	// ---- register a second ECU (ecu-body) with matching hardware so the
	// hardware-mismatch path (case3) is reachable (a non-inventory ECU would
	// deny with TARGET_ECU_UNKNOWN before hardware is ever compared). ----
	code, _ = doReq(t, router, "POST", "/api/v1/ota/ecus",
		map[string]interface{}{"vehicle_id": vehicle, "gateway_id": gateway, "ecu_id": "ecu-body",
			"ecu_role": "ecu-body", "hardware_profile": hw, "current_version": "1.0.0", "status": "ACTIVE"},
		adminTok)
	if code != 200 {
		t.Fatalf("register ECU body: want 200 got %d", code)
	}

	// ---- case1: coherent binding -> BOUND with server-computed digest ----
	code, res = doReq(t, router, "POST", "/api/v1/ota/ecus/bind-target",
		map[string]interface{}{"target_id": "THTTP-1" + suffix, "release_id": releaseID,
			"release_digest": digest, "supplier_id": "SUP-HTTP", "target_vehicle": vehicle,
			"target_ecu": "ecu-adas", "hardware_profile": hw, "from_version": "1.0.0", "to_version": "1.1.0"}, adminTok)
	if code != 200 {
		t.Fatalf("case1: coherent binding must 200, code=%d res=%v", code, res)
	}
	d := res["data"].(map[string]interface{})
	if d["allowed"] != true || d["reason_code"] != "BOUND" {
		t.Fatalf("case1: allowed must be true/BOUND, got %v", res)
	}
	compat, _ := d["compatibility_digest"].(string)
	if len(compat) != 64 {
		t.Fatalf("case1: compatibility_digest must be 64-char sha256 hex, got %q", compat)
	}

	// ---- case2: replay (same binding) -> 403 REPLAY_DETECTED ----
	code, res = doReq(t, router, "POST", "/api/v1/ota/ecus/bind-target",
		map[string]interface{}{"target_id": "THTTP-2" + suffix, "release_id": releaseID,
			"release_digest": digest, "supplier_id": "SUP-HTTP", "target_vehicle": vehicle,
			"target_ecu": "ecu-adas", "hardware_profile": hw, "from_version": "1.0.0", "to_version": "1.1.0"}, adminTok)
	if code != 403 || !strings.Contains(resReason(res), "REPLAY_DETECTED") {
		t.Fatalf("case2: replay must DENY REPLAY_DETECTED, code=%d res=%v", code, res)
	}

	// ---- case3: hardware mismatch -> 403 HARDWARE_MISMATCH ----
	code, res = doReq(t, router, "POST", "/api/v1/ota/ecus/bind-target",
		map[string]interface{}{"target_id": "THTTP-3" + suffix, "release_id": releaseID,
			"release_digest": digest, "supplier_id": "SUP-HTTP", "target_vehicle": vehicle,
			"target_ecu": "ecu-body", "hardware_profile": "WRONG-HW", "from_version": "1.0.0", "to_version": "1.1.0"}, adminTok)
	if code != 403 || !strings.Contains(resReason(res), "HARDWARE_MISMATCH") {
		t.Fatalf("case3: hardware mismatch must DENY HARDWARE_MISMATCH, code=%d res=%v", code, res)
	}

	// ---- case4: SIMULATED_ECU_PROVIDER executes the BOUND target -> SIMULATED_EXECUTED ----
	// BACKEND-BUGFIX-WAVE-A A02: execute-sim is no longer registered in the
	// production router (SIMULATED capability); the handler remains for tests
	// and is invoked directly here.
	execRec := httptest.NewRecorder()
	execReq := httptest.NewRequest("POST", "/api/v1/ota/ecus/execute-sim",
		strings.NewReader(mustJSON(t, map[string]interface{}{"target_id": "THTTP-1" + suffix, "result_id": "R-HTTP-1",
			"release_id": releaseID, "release_digest": digest,
			"target_vehicle": vehicle, "target_ecu": "ecu-adas"})))
	h.ExecuteSimulatedInstall(execRec, execReq)
	code = execRec.Code
	_ = json.Unmarshal(execRec.Body.Bytes(), &res)
	if code != 200 {
		t.Fatalf("case4: execute-sim must 200, code=%d res=%v", code, res)
	}
	d = res["data"].(map[string]interface{})
	if d["status"] != "SIMULATED_EXECUTED" {
		t.Fatalf("case4: status must be SIMULATED_EXECUTED, got %v", res)
	}
	var st string
	if err := db.QueryRow(`SELECT status FROM ota_target_ecus WHERE target_id=?`, "THTTP-1"+suffix).Scan(&st); err != nil {
		t.Fatalf("case4 read binding status: %v", err)
	}
	if st != "EXECUTED" {
		t.Fatalf("case4: binding must be EXECUTED, got %s", st)
	}

	// ---- case5: execution on an already-EXECUTED target -> 403 TARGET_ECU_UNKNOWN ----
	execRec2 := httptest.NewRecorder()
	execReq2 := httptest.NewRequest("POST", "/api/v1/ota/ecus/execute-sim",
		strings.NewReader(mustJSON(t, map[string]interface{}{"target_id": "THTTP-1" + suffix, "result_id": "R-HTTP-2",
			"release_id": releaseID, "release_digest": digest,
			"target_vehicle": vehicle, "target_ecu": "ecu-adas"})))
	h.ExecuteSimulatedInstall(execRec2, execReq2)
	if execRec2.Code != 403 || !strings.Contains(resReasonFromRec(execRec2), "TARGET_ECU_UNKNOWN") {
		t.Fatalf("case5: executing an already-EXECUTED target must DENY TARGET_ECU_UNKNOWN, code=%d body=%s", execRec2.Code, execRec2.Body.String())
	}

	// ---- A02 negative auth: bind-target without a JWT -> 401 ----
	code, res = doReq(t, router, "POST", "/api/v1/ota/ecus/bind-target",
		map[string]interface{}{"target_id": "THTTP-NA" + suffix, "release_id": releaseID,
			"release_digest": digest, "supplier_id": "SUP-HTTP", "target_vehicle": vehicle,
			"target_ecu": "ecu-adas", "hardware_profile": hw, "from_version": "1.0.0", "to_version": "1.1.0"}, "")
	if code != 401 {
		t.Fatalf("A02: anonymous bind-target must 401, got %d res=%v", code, res)
	}
}

func mustJSON(t *testing.T, v interface{}) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal json: %v", err)
	}
	return string(b)
}

func resReasonFromRec(rec *httptest.ResponseRecorder) string {
	var out map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out == nil {
		return ""
	}
	if r, ok := out["reason"].(string); ok {
		return r
	}
	if r, ok := out["code"].(string); ok {
		return r
	}
	return ""
}
