package migrations

import (
	"strings"
	"testing"
)

// TestUp74Registered verifies the WP6 up74 evidence/settlement common migration is
// registered after up73, and that the governance-reserved slots 60-63 remain
// unoccupied (A1: up74 consumed by WP6 evidence/anchor/settlement commonization,
// deferred from the original up73 allocation by the FIX-WP3-01 note).
func TestUp74Registered(t *testing.T) {
	if !strings.Contains(migrationsSource, `{Version: 74, Name: "create_evidence_settlement_common_tables", Up: up74},`) {
		t.Fatal("up74 must be registered in the migration list")
	}
	if !strings.Contains(migrationsSource, `{Version: 73, Name: "create_digital_key_v29_state_check_constraints", Up: up73},`) {
		t.Fatal("up73 must precede up74")
	}
	for _, v := range []string{
		`{Version: 60,`, `{Version: 61,`, `{Version: 62,`, `{Version: 63,`,
	} {
		if strings.Contains(migrationsSource, v) {
			t.Fatalf("governance-reserved migration slot %s must remain unoccupied", v)
		}
	}
}

// TestUp74AddsEvidenceSettlementTables verifies the up74 DDL declares the six
// V2.9.1 appendix L.4 evidence/audit/settlement tables, and that the anchoring
// contract is NOT "tx_hash only" (SOP §8.5 / §63.5 #110-111): the anchor receipt
// table stores receipt fields, block_number, finalized and on_chain_root, not
// just the tx hash.
func TestUp74AddsEvidenceSettlementTables(t *testing.T) {
	idx := strings.Index(migrationsSource, "func up74(db *sql.DB) error")
	if idx < 0 {
		t.Fatal("up74 function not found")
	}
	body := migrationsSource[idx:]
	if next := strings.Index(body[1:], "\nfunc "); next > 0 {
		body = body[:next+1]
	}
	for _, need := range []string{
		"CREATE TABLE IF NOT EXISTS evidence_record",
		"CREATE TABLE IF NOT EXISTS evidence_set",
		"CREATE TABLE IF NOT EXISTS evidence_anchor_receipt",
		"CREATE TABLE IF NOT EXISTS settlement_record",
		"CREATE TABLE IF NOT EXISTS state_transition_requirement",
		"CREATE TABLE IF NOT EXISTS audit_reconstruction_bundle",
		// anchor receipt must carry the full finality/root confirmation fields
		"receipt_success",
		"block_number",
		"finalized",
		"on_chain_root",
		"root_equal",
	} {
		if !strings.Contains(body, need) {
			t.Fatalf("up74 must create evidence/settlement tables + anchor finality fields: missing %q", need)
		}
	}
}
