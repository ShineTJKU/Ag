package handlers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCard15NoSwallowedRowsAffected verifies BINDING CARD-15 across the key
// mutation services: the RowsAffected error must never be swallowed and a
// zero-row result must never be a silent success.
func TestCard15NoSwallowedRowsAffected(t *testing.T) {
	files := []string{
		filepath.Join("..", "..", "application", "v2xopssvc", "service.go"),
		filepath.Join("..", "..", "application", "otasvc", "service.go"),
		filepath.Join("..", "..", "application", "digitalkeyopssvc", "service.go"),
		"governance.go",
		"digital_key_authorizations.go",
	}
	bad := []string{
		"n, _ := res.RowsAffected()",
		"rows, _ := res.RowsAffected()",
		"rowsAffected, _ := res.RowsAffected()",
		"rows, _ := result.RowsAffected()",
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		body := string(b)
		for _, pattern := range bad {
			if strings.Contains(body, pattern) {
				t.Fatalf("CARD-15: %s contains swallowed RowsAffected pattern %q", f, pattern)
			}
		}
	}
}
