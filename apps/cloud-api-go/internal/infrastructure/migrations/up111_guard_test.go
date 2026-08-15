package migrations

import (
	"os"
	"strings"
	"testing"
)

// TestUp111Registered verifies the vehicles.status no-success-default
// migration (up111) is registered after up110.
func TestUp111Registered(t *testing.T) {
	if !strings.Contains(migrationsSource, `{Version: 111, Name: "vehicles_status_no_success_default", Up: up111},`) {
		t.Fatal("up111 must be registered in the migration list")
	}
	if !strings.Contains(migrationsSource, `{Version: 110, Name: "backend_runtime_convergence_v1_reconciliation", Up: up110},`) {
		t.Fatal("up110 must precede up111")
	}
}

// TestUp111DropsSuccessDefault verifies up111 drops the 'ACTIVE' default on
// vehicles.status (BINDING CARD-03: no success default; initial state written
// explicitly by the canonical lifecycle service) and does not rewrite rows.
func TestUp111DropsSuccessDefault(t *testing.T) {
	b, err := os.ReadFile("up111.go")
	if err != nil {
		t.Fatalf("read up111.go: %v", err)
	}
	body := string(b)
	for _, want := range []string{
		`ALTER TABLE vehicles ALTER COLUMN status DROP DEFAULT`,
		`COLUMN_DEFAULT`,
		`vehicles.status is the`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("up111 must contain %q", want)
		}
	}
	if strings.Contains(body, "UPDATE vehicles") || strings.Contains(body, "SET status") {
		t.Fatal("up111 must not rewrite existing rows (iron rule #12)")
	}
}
