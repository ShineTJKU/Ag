package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestGetChainContractsHonestUnknowns verifies BINDING CARD-06: without a live
// RPC/registry, version/deployed_at are UNKNOWN (never hardcoded) and
// code_verified is UNKNOWN (never assumed deployed).
func TestGetChainContractsHonestUnknowns(t *testing.T) {
	h := &Handlers{} // nil ChainRegistry
	req := httptest.NewRequest(http.MethodGet, "/chain/contracts", nil)
	rec := httptest.NewRecorder()
	h.GetChainContracts(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var envelope struct {
		Data []map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Data) == 0 {
		t.Fatal("expected at least the compiled contract names")
	}
	for _, c := range envelope.Data {
		if c["version"] != "UNKNOWN" {
			t.Fatalf("version must be UNKNOWN, got %v", c["version"])
		}
		if c["deployed_at"] != nil {
			t.Fatalf("deployed_at must be null, got %v", c["deployed_at"])
		}
		if c["code_verified"] != "UNKNOWN" {
			t.Fatalf("code_verified must be UNKNOWN without RPC, got %v", c["code_verified"])
		}
	}
}

// TestGetChainPeersNoFabricatedIds verifies BINDING CARD-06: peer identity
// comes from the actual RPC source; peer-N ids are never synthesized and a
// missing registry reports connected=false.
func TestGetChainPeersNoFabricatedIds(t *testing.T) {
	h := &Handlers{} // nil ChainRegistry
	req := httptest.NewRequest(http.MethodGet, "/chain/peers", nil)
	rec := httptest.NewRecorder()
	h.GetChainPeers(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"connected":false`) {
		t.Fatalf("expected connected=false, body=%s", body)
	}
	if !strings.Contains(body, `"peers_available":false`) {
		t.Fatalf("expected peers_available=false, body=%s", body)
	}
	if strings.Contains(body, "peer-") {
		t.Fatalf("fabricated peer ids must not appear, body=%s", body)
	}
}
