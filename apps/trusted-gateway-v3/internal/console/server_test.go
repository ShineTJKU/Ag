package console

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"aegisdrive/trusted-gateway-v3/internal/gate"
	"aegisdrive/trusted-gateway-v3/internal/truth"
	"aegisdrive/trusted-gateway-v3/internal/vehicle"
)

func testServer() *Server {
	return NewDemoServer(truth.NewDemoState(), vehicle.SimulatorExecutor{}, "gw-01", "vehicle-01")
}

func doDecide(t *testing.T, h http.Handler, body string) (*DecideResponse, int) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/decide", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("decide status %d: %s", rec.Code, rec.Body.String())
	}
	var out DecideResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return &out, rec.Code
}

func TestDecideNormalOTAScenarioAllowsAndExecutes(t *testing.T) {
	srv := testServer()
	h := srv.Handler()
	out, _ := doDecide(t, h, `{"scenario_id":"normal-ota","request":{
		"gateway_id":"gw-01","vehicle_id":"vehicle-01","actor_identity_id":"aid-1",
		"domain":"OTA","action":"install","resource_id":"release-1"}}`)
	if out.Decision != gate.DecisionAllow {
		t.Fatalf("normal-ota expected ALLOW, got %s (%s) gates=%+v", out.Decision, out.Reason, out.Gates)
	}
	if out.Execution == nil || out.Execution.Provider != vehicle.ProviderSimulator {
		t.Fatalf("expected simulator execution on ALLOW, got %+v", out.Execution)
	}
	if out.Source != "simulated" {
		t.Fatalf("demo verdict source must be simulated, got %s", out.Source)
	}
}

func TestDecideGovernanceRevokedDenies(t *testing.T) {
	srv := testServer()
	h := srv.Handler()
	out, _ := doDecide(t, h, `{"scenario_id":"governance-revoked","request":{
		"gateway_id":"gw-01","vehicle_id":"vehicle-01","actor_identity_id":"aid-1",
		"domain":"OTA","action":"install","resource_id":"release-1"}}`)
	if out.Decision != gate.DecisionDeny || out.Reason != "CHAIN_GOVERNANCE_SUSPENDED" {
		t.Fatalf("governance-revoked expected DENY CHAIN_GOVERNANCE_SUSPENDED, got %s %s", out.Decision, out.Reason)
	}
	if out.Execution != nil {
		t.Fatalf("DENY must not execute the vehicle")
	}
}

func TestDecideIllegalBindingDenies(t *testing.T) {
	srv := testServer()
	h := srv.Handler()
	// gw-02 requests control of vehicle-01 (bound to gw-01).
	out, _ := doDecide(t, h, `{"scenario_id":"normal-ota","request":{
		"gateway_id":"gw-02","vehicle_id":"vehicle-01","actor_identity_id":"aid-1",
		"domain":"OTA","action":"install","resource_id":"release-1"}}`)
	if out.Decision != gate.DecisionDeny || out.Reason != "GATEWAY_BINDING_MISMATCH" {
		t.Fatalf("illegal binding expected DENY GATEWAY_BINDING_MISMATCH, got %s %s", out.Decision, out.Reason)
	}
}

func TestDecideLowTrustDenies(t *testing.T) {
	srv := testServer()
	h := srv.Handler()
	out, _ := doDecide(t, h, `{"scenario_id":"low-trust","request":{
		"gateway_id":"gw-01","vehicle_id":"vehicle-01","actor_identity_id":"aid-1",
		"domain":"OTA","action":"install","resource_id":"release-1"}}`)
	if out.Decision != gate.DecisionDeny || out.Reason != "TRUST_THRESHOLD_VIOLATION" {
		t.Fatalf("low-trust expected DENY TRUST_THRESHOLD_VIOLATION, got %s %s", out.Decision, out.Reason)
	}
}

func TestDecideIncompleteRequestRejected(t *testing.T) {
	srv := testServer()
	h := srv.Handler()
	req := httptest.NewRequest(http.MethodPost, "/api/decide", bytes.NewReader([]byte(`{"request":{}}`)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("incomplete request expected 422, got %d", rec.Code)
	}
}

func TestScenariosAndMeta(t *testing.T) {
	srv := testServer()
	h := srv.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/scenarios", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("scenarios status %d", rec.Code)
	}
	var list []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode scenarios: %v", err)
	}
	if len(list) < 4 {
		t.Fatalf("expected at least 4 scenarios, got %d", len(list))
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/meta", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("meta status %d", rec.Code)
	}
	var m Meta
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode meta: %v", err)
	}
	if m.VehicleBackend != vehicle.ProviderSimulator || m.TruthSource != "simulated" {
		t.Fatalf("meta mismatch: %+v", m)
	}
}

func TestDecideStateOverrideCustomScenario(t *testing.T) {
	srv := testServer()
	h := srv.Handler()
	// Custom override: force KERI fork without a pre-built scenario.
	out, _ := doDecide(t, h, `{"scenario_id":"normal-ota","state_override":{"keri_status":"FORKED"},"request":{
		"gateway_id":"gw-01","vehicle_id":"vehicle-01","actor_identity_id":"aid-1",
		"domain":"OTA","action":"install","resource_id":"release-1"}}`)
	if out.Decision != gate.DecisionFreeze || out.Reason != "KERI_FORKED" {
		t.Fatalf("override fork expected FREEZE KERI_FORKED, got %s %s", out.Decision, out.Reason)
	}
}

func TestDecideStateOverrideTrust(t *testing.T) {
	srv := testServer()
	h := srv.Handler()
	out, _ := doDecide(t, h, `{"scenario_id":"normal-ota","state_override":{"trust_score":45},"request":{
		"gateway_id":"gw-01","vehicle_id":"vehicle-01","actor_identity_id":"aid-1",
		"domain":"OTA","action":"install","resource_id":"release-1"}}`)
	if out.Decision != gate.DecisionDeny || out.Reason != "TRUST_THRESHOLD_VIOLATION" {
		t.Fatalf("override trust expected DENY TRUST_THRESHOLD_VIOLATION, got %s %s", out.Decision, out.Reason)
	}
}

func TestIndexServed(t *testing.T) {
	srv := testServer()
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("index status %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("AegisDrive Trusted Vehicle Gateway")) {
		t.Fatalf("index does not contain console title")
	}
}
