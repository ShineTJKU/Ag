package chain

// events_test.go — unit coverage for the G4-PROJECTION ingress primitive:
// eth_getLogs decoding, log finality gating (fail-closed), block-tag parsing
// and keccak topic derivation. No live node is required.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// mockRPCServer serves a canned jsonrpc result for a single method.
func mockRPCServer(t *testing.T, result interface{}) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		method, _ := req["method"].(string)
		w.Header().Set("Content-Type", "application/json")
		switch method {
		case "eth_blockNumber":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": 1, "result": "0x38"}) // head 56
		default:
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": 1, "result": result})
		}
	}))
}

func TestClassifyLogFinality_FailClosedOnNonFinal(t *testing.T) {
	srv := mockRPCServer(t, nil)
	defer srv.Close()
	c, err := NewClient(srv.URL, 1337, "")
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	ctx := context.Background()

	log := LogEntry{
		Address: "0xabc", Topics: []string{"0xE800000000000000000000000000000000000000000000000000000000000001"},
		BlockNumber: "0x38", TransactionHash: "0xdead", LogIndex: "0x0", // block at head 56
	}
	// head=56, block=56, depth=1 => 56 >= 57 false => NOT finalized (not buried)
	fin := c.ClassifyLogFinality(ctx, log, 1, true)
	if fin.Finalized {
		t.Fatalf("expected non-final for block at head under depth=1, got Finalized=true")
	}
	if fin.EventSigOrEmpty != log.Topics[0] {
		t.Fatalf("topic not captured: %q", fin.EventSigOrEmpty)
	}

	// block 55 with depth 1 (head 56): 56 >= 55+1 => finalized
	log2 := log
	log2.BlockNumber = "0x37"
	fin2 := c.ClassifyLogFinality(ctx, log2, 1, true)
	if !fin2.Finalized {
		t.Fatalf("expected finalized at depth>=1, got false (head=%d block=%d)", fin2.HeadBlock, fin2.BlockNumber)
	}
}

func TestClassifyLogFinality_ArchivedNoHead(t *testing.T) {
	// fetchHead=false treats the event as already-final (archived path).
	log := LogEntry{BlockNumber: "0x7", Topics: []string{"0xAA", "0xBB"}}
	// nil client, fetchHead=false => Finalized=true, EventSig=0xAA
	var c *Client
	fin := c.ClassifyLogFinality(context.Background(), log, 0, false)
	if !fin.Finalized {
		t.Fatalf("archived path should mark Finalized=true")
	}
	if fin.EventSigOrEmpty != "0xAA" {
		t.Fatalf("archived topic wrong: %q", fin.EventSigOrEmpty)
	}
}

func TestClassifyLogFinality_RefusesRemoved(t *testing.T) {
	log := LogEntry{BlockNumber: "0x7", Removed: true, Topics: []string{"0xAA"}}
	var c *Client
	fin := c.ClassifyLogFinality(context.Background(), log, 0, false)
	if fin.Finalized {
		t.Fatalf("removed log must never be final")
	}
}

func TestToHexBlockTag(t *testing.T) {
	cases := map[string]string{
		"":       "latest",
		"latest": "latest",
		"0x10":   "0x10",
		"10":     "0xa",
		"ff":     "0xff",
		"0":      "0x0",
	}
	for in, want := range cases {
		if got := toHexBlockTag(in); got != want {
			t.Errorf("toHexBlockTag(%q)=%q want %q", in, got, want)
		}
	}
}

func TestLogKeccak256Topic(t *testing.T) {
	got := LogKeccak256Topic("Transfer(address,address,uint256)")
	if len(got) != 66 || got[:2] != "0x" {
		t.Fatalf("unexpected topic format: %q", got)
	}
	// Deterministic.
	if LogKeccak256Topic("Transfer(address,address,uint256)") != got {
		t.Fatalf("keccak topic not deterministic")
	}
}
