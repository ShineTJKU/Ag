package migrations

import (
	"os"
	"strings"
	"testing"
)

// up110Source reads the standalone up110.go file (separate-file migrations,
// matching the up80+ convention; migrationsSource only embeds migrations.go).
func up110Source(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("up110.go")
	if err != nil {
		t.Fatalf("read up110.go: %v", err)
	}
	return string(b)
}

// TestUp110Registered verifies the forward-only reconciliation migration
// (up110) is registered after up109 and that versions 103-108 remain
// RESERVED for the external KERI workline (never forged in this branch).
func TestUp110Registered(t *testing.T) {
	if !strings.Contains(migrationsSource, `{Version: 110, Name: "backend_runtime_convergence_v1_reconciliation", Up: up110},`) {
		t.Fatal("up110 must be registered in the migration list")
	}
	if !strings.Contains(migrationsSource, `{Version: 109, Name: "create_revoked_tokens_persistence", Up: up109},`) {
		t.Fatal("up109 must precede up110")
	}
	for _, v := range []string{
		`{Version: 103,`, `{Version: 104,`, `{Version: 105,`, `{Version: 106,`,
		`{Version: 107,`, `{Version: 108,`,
	} {
		if strings.Contains(migrationsSource, v) {
			t.Fatalf("KERI-reserved migration slot %s must remain unoccupied in this branch", v)
		}
	}
}

// TestUp110ReconciliationIsForwardOnlyAndDataPreserving verifies up110:
//   - only drops the legacy mirror columns (batch_root / is_legacy_merkle)
//   - re-runs idempotent canonical migrations (up83 / up102 / up109) instead
//     of rewriting history
//   - never drops legacy-extra tables
func TestUp110ReconciliationIsForwardOnlyAndDataPreserving(t *testing.T) {
	body := up110Source(t)
	for _, want := range []string{
		`dropColumnIfExists(db, "evidence_batches", "batch_root")`,
		`dropColumnIfExists(db, "evidence_batches", "is_legacy_merkle")`,
		`up83(db)`,
		`up102(db)`,
		`up109(db)`,
		`ensureColumnOnExistingTable(db, "offline_dk_leases", "validity_start"`,
		`ensureColumnOnExistingTable(db, "offline_dk_leases", "validity_end"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("up110 must contain %q (forward-only reconciliation)", want)
		}
	}
	// Data preservation: no DROP TABLE anywhere in up110.
	if strings.Contains(body, "DROP TABLE") {
		t.Fatal("up110 must never DROP TABLE (legacy-extra tables are preserved)")
	}
}
