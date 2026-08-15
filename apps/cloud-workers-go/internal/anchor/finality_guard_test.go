package anchor

import (
	"testing"

	"aegisdrive/cloud-workers-go/internal/chain"
)

// TestCheckAnchorFinalityGuard verifies the pure CARD-01 string-level guard:
// non-zero configured address + deployed code + tx.to == expected contract.
func TestCheckAnchorFinalityGuard(t *testing.T) {
	const registry = "0x00000000000000000000000000000000000000AA"
	const code = "0x6001600055"
	cases := []struct {
		name   string
		addr   string
		code   string
		to     string
		ok     bool
		reason string
	}{
		{"ok", registry, code, registry, true, ""},
		{"zero address", "0x0000000000000000000000000000000000000000", code, registry, false, "CONTRACT_ADDRESS_UNCONFIGURED"},
		{"empty address", "", code, registry, false, "CONTRACT_ADDRESS_UNCONFIGURED"},
		{"missing code", registry, "0x", registry, false, "CONTRACT_CODE_MISSING"},
		{"empty code", registry, "", registry, false, "CONTRACT_CODE_MISSING"},
		{"to mismatch", registry, code, "0x00000000000000000000000000000000000000BB", false, "RECEIPT_TO_MISMATCH"},
		{"case-insensitive address", "0X00000000000000000000000000000000000000AA", code, "0x00000000000000000000000000000000000000aa", true, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ok, reason := checkAnchorFinalityGuard(tc.addr, tc.code, tc.to)
			if ok != tc.ok || reason != tc.reason {
				t.Fatalf("got ok=%v reason=%q want ok=%v reason=%q", ok, reason, tc.ok, tc.reason)
			}
		})
	}
}

// TestHasLogFrom verifies the CARD-01 "expected event/log exists" check.
func TestHasLogFrom(t *testing.T) {
	const registry = "0x00000000000000000000000000000000000000AA"
	logsWithContract := []chain.ReceiptLog{
		{Address: "0x0000000000000000000000000000000000000001", Topics: []string{"0x1"}},
		{Address: registry, Topics: []string{"0xaaa"}},
	}
	if !hasLogFrom(logsWithContract, registry) {
		t.Fatal("expected log from contract to be found")
	}
	otherLogs := []chain.ReceiptLog{{Address: "0x0000000000000000000000000000000000000001"}}
	if hasLogFrom(otherLogs, registry) {
		t.Fatal("must not find log from a different address")
	}
	if hasLogFrom(nil, registry) {
		t.Fatal("empty logs must fail the event-existence check")
	}
}
