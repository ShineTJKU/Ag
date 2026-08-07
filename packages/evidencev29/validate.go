package evidencev29

// validate.go — small validation helpers used by tests and callers to keep the
// evidence / settlement / audit-bundle fields in the canonical 0x-hex digest
// shape and reject values that look like inline key material.

import (
	"encoding/hex"
	"strings"
)

// is0x64 reports whether s is a 0x-prefixed, exactly-64-char (32-byte) hex
// digest — the canonical shape of every evidence/root/anchor/state hash in the
// V2.9.1 model.
func is0x64(s string) bool {
	if !strings.HasPrefix(s, "0x") || len(s) != 66 {
		return false
	}
	_, err := hex.DecodeString(s[2:])
	return err == nil
}

// looksSecret reports whether a value appears to carry inline key/CEK material
// rather than a digest reference (fail-closed guard used by audit export: a
// bundle must never persist a wrapped key or plaintext).
func looksSecret(s string) bool {
	low := strings.ToLower(s)
	return strings.Contains(low, "cek") ||
		strings.Contains(low, "private") ||
		strings.Contains(low, "secret") ||
		strings.Contains(low, "plaintext") ||
		!is0x64(s) // any non-digest string is suspicious as a persisted secret
}
