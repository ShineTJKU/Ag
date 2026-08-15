package digitalkeyopssvc

import (
	"os"
	"strings"
	"testing"
)

// TestNoSwallowedRowsAffected verifies BINDING CARD-12: no DK mutation may
// swallow the RowsAffected error (zero rows must never be a silent success).
func TestNoSwallowedRowsAffected(t *testing.T) {
	b, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatalf("read service.go: %v", err)
	}
	body := string(b)
	for _, bad := range []string{
		"n, _ := res.RowsAffected()",
		"_, _ := res.RowsAffected()",
		"rows, _ := result.RowsAffected()",
	} {
		if strings.Contains(body, bad) {
			t.Fatalf("CARD-12: swallowed RowsAffected pattern %q must not exist in DK service", bad)
		}
	}
	if !strings.Contains(body, "raErr := res.RowsAffected()") {
		t.Fatal("DK mutations must capture and check the RowsAffected error")
	}
}
