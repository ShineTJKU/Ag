package chain

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestGetBatchOnChain_EmptyResult_FailsLoud verifies the fail-enumerated
// behavior in GetBatchOnChain: when the configured registry address resolves to
// NO contract code (eth_call returns an empty 0x result), the reader returns a
// descriptive error instead of silently reporting ("","",nil). This makes a
// registry misconfiguration (wrong AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY or
// CHAIN_RPC_URL) loud instead of masquerading as "batch not anchored" — the
// A-AUDIT-2 / GAP-1 "fake root read-back" root cause.
//
// (The valid-registry / genuinely-not-registered path is already pinned by
// TestDecodeEvidenceBatchTupleFirstTwoStrings's golden vector and by the live
// real-chain probes, which return ("","") with nil for a batch absent from a
// real registry — that path must remain distinct from this no-code error.)
func TestGetBatchOnChain_EmptyResult_FailsLoud(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x"}`))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, 20261209, "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, _, err = client.GetBatchOnChain(context.Background(), "BATCH-any")
	if err == nil {
		t.Fatalf("GetBatchOnChain with empty eth_call result must return an error (registry no-code), got nil")
	}
	if !strings.Contains(err.Error(), "no contract code") {
		t.Errorf("error does not explain the no-code root cause: %v", err)
	}
}
