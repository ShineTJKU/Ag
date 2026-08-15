package handlers

import (
	"context"
	"strings"
	"testing"
)

// BACKEND-BUGFIX-WAVE-A A03 (EV-02): zero/missing anchor contract address must
// fail closed BEFORE any RPC interaction — a bare value transfer to 0x000...0
// is never a valid anchor.

func TestParseTargetContractAddress(t *testing.T) {
	cases := []struct {
		name    string
		addr    string
		wantErr bool
	}{
		{"valid 20-byte hex", "0x23c294a664e79e9024a5a89d7282757225d4d221", false},
		{"valid without 0x prefix", "23c294a664e79e9024a5a89d7282757225d4d221", false},
		{"empty", "", true},
		{"whitespace only", "   ", true},
		{"zero address", "0x0000000000000000000000000000000000000000", true},
		{"too short", "0x1234", true},
		{"non-hex", "0xzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := parseTargetContractAddress(c.addr)
			if c.wantErr && err == nil {
				t.Fatalf("parseTargetContractAddress(%q) must error", c.addr)
			}
			if !c.wantErr && err != nil {
				t.Fatalf("parseTargetContractAddress(%q) unexpected error: %v", c.addr, err)
			}
		})
	}
}

func TestSendBesuRawTransactionZeroAddressFailsClosed(t *testing.T) {
	// Step 0 (destination resolution) runs BEFORE the private-key parse and any
	// RPC, so an unreachable RPC URL + empty key still yields the address error.
	_, _, _, _, err := sendBesuRawTransaction(
		context.Background(),
		"http://127.0.0.1:1",
		"",
		20261209,
		"0xabcd",
		"",
	)
	if err == nil || !strings.Contains(err.Error(), "anchor contract address") {
		t.Fatalf("zero/missing address must fail closed before any RPC: %v", err)
	}
}
