package vehicle

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestOVBExecutorContract verifies the OVB bridge client against the
// reference bridge protocol: POST /v1/signal/write with a six-value
// result_state, and PASS mapping to EXECUTED with the receipt id.
func TestOVBExecutorContract(t *testing.T) {
	var seenPath string
	var seenBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/health":
			_, _ = w.Write([]byte(`{"result_state":"PASS"}`))
		case "/v1/signal/write":
			_ = decodeJSON(r, &seenBody)
			_, _ = w.Write([]byte(`{"result_state":"PASS","receipt_id":"ovb-receipt-1"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	e := &OVBExecutor{BaseURL: srv.URL}
	if err := e.Health(context.Background()); err != nil {
		t.Fatalf("health: %v", err)
	}
	res, err := e.Execute(context.Background(), Operation{
		OperationID: "op-1", Domain: "OTA", Action: "install", ResourceID: "release-1",
		VehicleID: "vehicle-01", GatewayID: "gw-01",
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if seenPath != "/v1/signal/write" {
		t.Fatalf("expected /v1/signal/write, got %s", seenPath)
	}
	if res.Status != "EXECUTED" || res.Provider != ProviderOVB {
		t.Fatalf("execution result mismatch: %+v", res)
	}
	if res.Detail["receipt_id"] != "ovb-receipt-1" {
		t.Fatalf("receipt id not propagated: %+v", res.Detail)
	}
}

func TestOVBExecutorBlockedOnBridgeFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result_state":"BLOCKED","detail":"provider unavailable"}`))
	}))
	defer srv.Close()
	e := &OVBExecutor{BaseURL: srv.URL}
	res, err := e.Execute(context.Background(), Operation{OperationID: "op-1", Domain: "OTA", Action: "install"})
	if err != nil {
		t.Fatalf("execute must not error on bridge BLOCKED: %v", err)
	}
	if res.Status != "BLOCKED" {
		t.Fatalf("expected BLOCKED execution result, got %+v", res)
	}
}

func TestOVBExecutorUnreachableFailsClosed(t *testing.T) {
	e := &OVBExecutor{BaseURL: "http://127.0.0.1:1"}
	if _, err := e.Execute(context.Background(), Operation{OperationID: "op-1", Domain: "OTA", Action: "install"}); err == nil {
		t.Fatal("unreachable bridge must fail closed")
	}
}

func TestSimulatorBackend(t *testing.T) {
	e := SimulatorExecutor{}
	if e.Backend() != ProviderSimulator {
		t.Fatalf("simulator backend tag wrong: %s", e.Backend())
	}
	res, err := e.Execute(context.Background(), Operation{OperationID: "op-1", Domain: "OTA", ResourceID: "r1"})
	if err != nil {
		t.Fatalf("simulator execute: %v", err)
	}
	if res.Status != "EXECUTED" || res.Provider != ProviderSimulator {
		t.Fatalf("simulator result mismatch: %+v", res)
	}
	if _, ok := res.Detail["receipt_id"]; !ok {
		t.Fatalf("simulator must return a receipt: %+v", res.Detail)
	}
}
