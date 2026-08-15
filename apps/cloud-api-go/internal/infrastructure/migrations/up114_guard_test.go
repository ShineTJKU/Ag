package migrations

import (
	"os"
	"strings"
	"testing"
)

// TestUp114Registered verifies the ota_campaigns.updated_at reconciliation
// migration is registered in the chain (version 114) and is idempotent
// (information_schema guard, never a blind ALTER).
func TestUp114Registered(t *testing.T) {
	src, err := os.ReadFile("migrations.go")
	if err != nil {
		t.Fatal(err)
	}
	body := string(src)
	if !strings.Contains(body, "{Version: 114, Name: \"ota_campaigns_updated_at\", Up: up114}") {
		t.Fatal("up114 must be registered in the migration chain (version 114)")
	}
	u, err := os.ReadFile("up114.go")
	if err != nil {
		t.Fatal(err)
	}
	ub := string(u)
	if !strings.Contains(ub, "ALTER TABLE ota_campaigns") || !strings.Contains(ub, "ADD COLUMN updated_at") {
		t.Fatal("up114 must add ota_campaigns.updated_at")
	}
	if !strings.Contains(ub, "information_schema.COLUMNS") {
		t.Fatal("up114 must be idempotent (information_schema guard, not a blind ALTER)")
	}
}
