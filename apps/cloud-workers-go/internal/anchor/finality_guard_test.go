package anchor

import "testing"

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
