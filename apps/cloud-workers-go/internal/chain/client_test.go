package chain

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// mockBesuServer answers eth_getCode (hex string) and
// eth_getTransactionReceipt (object) like a minimal Besu JSON-RPC node.
func mockBesuServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req rpcRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "eth_getCode":
			result := "0x6001600055"
			if len(req.Params) > 0 {
				if addr, ok := req.Params[0].(string); ok && strings.Contains(strings.ToLower(addr), "dead") {
					result = "0x"
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": req.ID, "result": result})
		case "eth_getTransactionReceipt":
			result := map[string]interface{}{
				"hash":        "0xabc",
				"blockNumber": "0x10",
				"blockHash":   "0xbb",
				"status":      "0x1",
				"to":          "0x00000000000000000000000000000000000000aa",
				"logs": []interface{}{
					map[string]interface{}{
						"address": "0x00000000000000000000000000000000000000aa",
						"topics":  []interface{}{"0xaaaaaaaa", "0xbbbbbbbb"},
					},
				},
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": req.ID, "result": result})
		default:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": req.ID, "result": nil})
		}
	}))
}

func TestGetCode(t *testing.T) {
	srv := mockBesuServer(t)
	defer srv.Close()
	c, err := NewClient(srv.URL, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	code, err := c.GetCode(context.Background(), "0x00000000000000000000000000000000000000aa")
	if err != nil {
		t.Fatal(err)
	}
	if code != "0x6001600055" {
		t.Fatalf("unexpected code %q", code)
	}
	empty, err := c.GetCode(context.Background(), "0xdead000000000000000000000000000000000000")
	if err != nil {
		t.Fatal(err)
	}
	if empty != "0x" {
		t.Fatalf("expected 0x for empty code, got %q", empty)
	}
}

func TestGetTransactionReceiptParsesTo(t *testing.T) {
	srv := mockBesuServer(t)
	defer srv.Close()
	c, err := NewClient(srv.URL, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	rcpt, err := c.GetTransactionReceipt(context.Background(), "0xabc")
	if err != nil {
		t.Fatal(err)
	}
	if rcpt == nil {
		t.Fatal("nil receipt")
	}
	if rcpt.To != "0x00000000000000000000000000000000000000aa" {
		t.Fatalf("unexpected to %q", rcpt.To)
	}
	if rcpt.Status != "0x1" {
		t.Fatalf("unexpected status %q", rcpt.Status)
	}
	if len(rcpt.Logs) != 1 {
		t.Fatalf("expected 1 receipt log, got %d", len(rcpt.Logs))
	}
	if rcpt.Logs[0].Address != "0x00000000000000000000000000000000000000aa" {
		t.Fatalf("unexpected log address %q", rcpt.Logs[0].Address)
	}
	if len(rcpt.Logs[0].Topics) != 2 || rcpt.Logs[0].Topics[0] != "0xaaaaaaaa" {
		t.Fatalf("unexpected log topics %v", rcpt.Logs[0].Topics)
	}
}
