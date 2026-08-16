package truth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"aegisdrive/trusted-gateway-v3/internal/gate"
)

// TestKeriHTTPProviderMapsSequenceField is the regression guard for the
// legacy gateway-v2 defect: the verifier responds with "sequence" (not
// "seq") and this adapter must decode it. A real-verifier-shaped response
// is served by the fake endpoint.
func TestKeriHTTPProviderMapsSequenceField(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/aids/aid-1/state" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		// Exact shape of keri-verifier /v1/aids/{aid}/state (api.go:520-532):
		// field is "sequence", never "seq".
		_, _ = w.Write([]byte(`{
			"aid":"aid-1","status":"ACTIVE","sequence":7,
			"event_digest":"0xkelhead","current_key_digest":"0xkey",
			"next_commitment":[],"keys":["k0"],"witness_state_digest":"",
			"recovery":false,"verification_source":"keri-verifier","verified_at":"now"
		}`))
	}))
	defer srv.Close()

	p := &KeriHTTPProvider{BaseURL: srv.URL}
	st, err := p.ResolveKeri(context.Background(), "aid-1", 7)
	if err != nil {
		t.Fatalf("ResolveKeri: %v", err)
	}
	if st.Status != "ACTIVE" || st.Sequence != 7 || st.EventDigest != "0xkelhead" || st.Fork {
		t.Fatalf("decoded KERI state mismatch: %+v", st)
	}
}

func TestKeriHTTPProviderUnknownAidFailsClosed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"AID_UNKNOWN"}`))
	}))
	defer srv.Close()
	p := &KeriHTTPProvider{BaseURL: srv.URL}
	if _, err := p.ResolveKeri(context.Background(), "missing", 0); err == nil {
		t.Fatal("unknown AID must fail closed")
	}
}

func TestGovernanceHTTPProviderDecodesHead(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/governance/head" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ACTIVE","control_epoch":3,"event_said_ref":"0xkel",
			"sequence":7,"tx_hash":"0xtx","block_number":128}`))
	}))
	defer srv.Close()
	p := &GovernanceHTTPProvider{BaseURL: srv.URL}
	h, err := p.ResolveGovernance(context.Background(), "aid-1", 3)
	if err != nil {
		t.Fatalf("ResolveGovernance: %v", err)
	}
	if h.Status != "ACTIVE" || h.ControlEpoch != 3 || h.Sequence != 7 || h.EventSaidRef != "0xkel" || h.TxHash != "0xtx" {
		t.Fatalf("chain head mismatch: %+v", h)
	}
}

func TestCloudProviderMissingBaseFailsClosed(t *testing.T) {
	p := &CloudBindingTrustPolicyProvider{BaseURL: ""}
	if _, err := p.ResolveBinding(context.Background(), "a", "v"); err == nil {
		t.Fatal("unconfigured cloud must fail closed")
	}
}

func TestDemoProviderChainEndToEnd(t *testing.T) {
	state := NewDemoState()
	p := NewDemoProvider(state)
	providers := gate.Providers{
		Keri: p, Governance: p, Binding: p, Trust: p, Policy: p,
	}
	c := gate.New(providers, "simulated")
	v := c.Evaluate(context.Background(), gate.ActorRequest{
		OperationID: "op-1", ActorIdentityID: "aid-controller-1", VehicleID: "vehicle-01",
		GatewayID: "gw-01", Domain: "OTA", Action: "install", ResourceID: "release-1",
		KeyStateSequence: 7, CapabilityEpoch: 3,
	})
	if v.Decision != gate.DecisionAllow {
		t.Fatalf("demo happy path expected ALLOW, got %s (%s) gates=%+v", v.Decision, v.Reason, v.Gates)
	}
	if v.Source != "simulated" {
		t.Fatalf("demo verdict must carry source=simulated, got %s", v.Source)
	}

	// Governance revoked scenario.
	state.Update(func(s *DemoState) { s.ChainStatus = "SUSPENDED" })
	v = c.Evaluate(context.Background(), gate.ActorRequest{
		OperationID: "op-2", ActorIdentityID: "aid-controller-1", VehicleID: "vehicle-01",
		GatewayID: "gw-01", Domain: "OTA", Action: "install", ResourceID: "release-1",
		KeyStateSequence: 7, CapabilityEpoch: 3,
	})
	if v.Decision != gate.DecisionDeny || v.Reason != "CHAIN_GOVERNANCE_SUSPENDED" {
		t.Fatalf("revoked scenario expected DENY CHAIN_GOVERNANCE_SUSPENDED, got %s %s", v.Decision, v.Reason)
	}
}
