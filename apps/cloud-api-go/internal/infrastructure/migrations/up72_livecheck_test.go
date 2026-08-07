//go:build integration

// WP5 up72 non-destructive live-DB verification. Unlike TestUp72RealDB (which
// resetSchema's the shared RM2 test DB), this applies ONLY the idempotent up72
// DDL against the current live test MySQL and verifies the V2X tables. This is
// the safe path while WP3/WP4 run their own resetSchema-based integration tests
// against the SAME shared aegisdrive_rm2_test database in parallel (A6 parallel
// dispatch): dropping tables here would corrupt the parallel peers' runs (SOP
// 8.10). It still proves the up72 DDL is valid real MySQL and creates the full
// Slice E projection contract.
//
//	go test -tags=integration -run TestUp72NonDestructiveLiveDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp72NonDestructiveLiveDB(t *testing.T) {
	db, err := sql.Open("mysql", testMigrationDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}
	// Apply ONLY the idempotent up72 migration. CREATE TABLE IF NOT EXISTS never
	// drops any peer worker's tables, so it is collision-safe under parallel
	// dispatch (A6).
	if err := up72(db); err != nil {
		t.Fatalf("up72 direct apply: %v", err)
	}

	wantTables := []string{
		"v2x_chain_events", "v2x_communication_bindings", "v2x_communication_grants",
		"v2x_pseudonym_allocations", "v2x_pseudonym_epochs", "v2x_trust_checkpoints",
		"v2x_observation_receipts", "v2x_event_claims", "v2x_evidence_batches",
		"v2x_event_settlements", "v2x_trust_views",
	}
	for _, tbl := range wantTables {
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?", tbl).Scan(&n); err != nil {
			t.Fatalf("check table %s: %v", tbl, err)
		}
		if n != 1 {
			t.Fatalf("up72 must create table %s", tbl)
		}
	}
	// chain_tx_hash provenance on object tables (53.3 / GAP-3).
	for _, tbl := range []string{
		"v2x_communication_bindings", "v2x_communication_grants",
		"v2x_pseudonym_allocations", "v2x_pseudonym_epochs", "v2x_trust_checkpoints",
		"v2x_observation_receipts", "v2x_event_claims", "v2x_evidence_batches",
		"v2x_event_settlements", "v2x_trust_views",
	} {
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = 'chain_tx_hash'", tbl).Scan(&n); err != nil {
			t.Fatalf("check col %s.chain_tx_hash: %v", tbl, err)
		}
		if n != 1 {
			t.Fatalf("up72 %s must carry chain_tx_hash (GAP-3)", tbl)
		}
	}
	// UNASSESSED default + unique evidence root (63.1 #3 / 63.4 #101).
	var defCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'v2x_trust_views' AND column_name = 'effective_tier' AND column_default = 'UNASSESSED'").Scan(&defCount); err != nil {
		t.Fatalf("check UNASSESSED default: %v", err)
	}
	if defCount != 1 {
		t.Fatal("v2x_trust_views effective_tier must default to UNASSESSED (63.1 #3)")
	}
	var uniqCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'v2x_evidence_batches' AND index_name = 'uq_v2xeb_root' AND non_unique = 0").Scan(&uniqCount); err != nil {
		t.Fatalf("check uq_v2xeb_root: %v", err)
	}
	if uniqCount == 0 {
		t.Fatal("v2x_evidence_batches must have unique uq_v2xeb_root (#101)")
	}
}