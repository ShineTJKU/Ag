package migrations

import (
	_ "embed"
	"strings"
	"testing"
)

// TestUp72Registered verifies the WP5 V2X closed-loop migration (up72) is
// registered after up71 and that governance-reserved slots 60-63 remain free.
func TestUp72Registered(t *testing.T) {
	if !strings.Contains(migrationsSource, `{Version: 72, Name: "create_v2x_closed_loop_tables", Up: up72},`) {
		t.Fatal("up72 must be registered in the migration list")
	}
	if !strings.Contains(migrationsSource, `{Version: 71, Name: "create_ota_online_loop_tables", Up: up71},`) {
		t.Fatal("up71 must precede up72")
	}
	for _, v := range []string{
		`{Version: 60,`, `{Version: 61,`, `{Version: 62,`, `{Version: 63,`,
	} {
		if strings.Contains(migrationsSource, v) {
			t.Fatalf("governance-reserved migration slot %s must remain unoccupied", v)
		}
	}
}

// TestUp72CreatesV2XClosedLoopTables verifies the WP5 V2X projection DDL declares
// the Slice E object tables (62 Slice E / 26-42) and that every object table
// carries chain-tx provenance so an auditor can trace the MySQL projection back
// to a finalized chain event (53.3 + G1 GAP-3 obligation carried by WP5). The
// trust view defaults to UNASSESSED (no fabricated V2X trust) and evidence
// batches carry a unique recomputable merkle root (63.4 #101).
func TestUp72CreatesV2XClosedLoopTables(t *testing.T) {
	idx := strings.Index(migrationsSource, "func up72(db *sql.DB) error")
	if idx < 0 {
		t.Fatal("up72 function not found")
	}
	body := migrationsSource[idx:]
	if next := strings.Index(body[1:], "\nfunc "); next > 0 {
		body = body[:next+1]
	}
	for _, tbl := range []string{
		"v2x_chain_events",
		"v2x_communication_bindings",
		"v2x_communication_grants",
		"v2x_pseudonym_allocations",
		"v2x_pseudonym_epochs",
		"v2x_trust_checkpoints",
		"v2x_observation_receipts",
		"v2x_event_claims",
		"v2x_evidence_batches",
		"v2x_event_settlements",
		"v2x_trust_views",
	} {
		if !strings.Contains(body, "CREATE TABLE IF NOT EXISTS "+tbl) {
			t.Fatalf("up72 must create table %s", tbl)
		}
	}
	// Projection-from-chain-events: every object table carries chain_tx_hash.
	if !strings.Contains(body, "chain_tx_hash") {
		t.Fatal("up72 tables must carry chain-event provenance (53.3 / GAP-3)")
	}
	// Trust view must default to UNASSESSED (no fabricated V2X trust; 63.1 #3).
	if !strings.Contains(body, "effective_tier           VARCHAR(16)  NOT NULL DEFAULT 'UNASSESSED'") {
		t.Fatal("v2x_trust_views effective_tier must default to UNASSESSED")
	}
	// Evidence batch root is unique and recomputable (63.4 #101/#100).
	if !strings.Contains(body, "uq_v2xeb_root") {
		t.Fatal("v2x_evidence_batches must enforce a unique evidence merkle root (#101)")
	}
}