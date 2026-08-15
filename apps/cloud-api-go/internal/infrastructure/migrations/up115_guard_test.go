package migrations

import (
	"os"
	"strings"
	"testing"
)

// TestUp115Registered verifies the users.failed_login_count reconciliation
// migration (API contract acceptance finding F-001) is registered in the chain
// (version 115) and is idempotent (information_schema guard, never a blind ALTER).
func TestUp115Registered(t *testing.T) {
	src, err := os.ReadFile("migrations.go")
	if err != nil {
		t.Fatal(err)
	}
	body := string(src)
	if !strings.Contains(body, "{Version: 115, Name: \"users_failed_login_count\", Up: up115}") {
		t.Fatal("up115 must be registered in the migration chain (version 115)")
	}
	u, err := os.ReadFile("up115.go")
	if err != nil {
		t.Fatal(err)
	}
	ub := string(u)
	if !strings.Contains(ub, "ALTER TABLE users") || !strings.Contains(ub, "ADD COLUMN failed_login_count") {
		t.Fatal("up115 must add users.failed_login_count")
	}
	if !strings.Contains(ub, "information_schema.COLUMNS") {
		t.Fatal("up115 must be idempotent (information_schema guard, not a blind ALTER)")
	}
}
