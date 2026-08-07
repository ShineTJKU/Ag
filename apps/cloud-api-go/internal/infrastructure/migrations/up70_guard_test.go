package migrations

import (
	"strings"
	"testing"
)

// TestUp70Registered verifies the WP3 digital-key V2.9.1 migration (up70) is
// registered after up69 and before up71, and that the governance-reserved
// slots 60-63 remain unoccupied (A1: up70 = digital key closed loop).
func TestUp70Registered(t *testing.T) {
	if !strings.Contains(migrationsSource, `{Version: 70, Name: "create_digital_key_v29_closed_loop_tables", Up: up70},`) {
		t.Fatal("up70 must be registered in the migration list")
	}
	if !strings.Contains(migrationsSource, `{Version: 69, Name: "create_legitimacy_governance_tables", Up: up69},`) {
		t.Fatal("up69 must precede up70")
	}
	for _, v := range []string{
		`{Version: 60,`, `{Version: 61,`, `{Version: 62,`, `{Version: 63,`,
	} {
		if strings.Contains(migrationsSource, v) {
			t.Fatalf("governance-reserved migration slot %s must remain unoccupied", v)
		}
	}
}

// TestUp70CreatesDigitalKeyV29Tables verifies the WP3 DDL declares the V2.9.1
// digital-key closed-loop projection tables (Slice C) with the global-uniqueness
// use-slot key (13.3), dual-receipt one-per-slot backstops, and chain-event
// provenance.
func TestUp70CreatesDigitalKeyV29Tables(t *testing.T) {
	idx := strings.Index(migrationsSource, "func up70(db *sql.DB) error")
	if idx < 0 {
		t.Fatal("up70 function not found")
	}
	body := migrationsSource[idx:]
	if next := strings.Index(body[1:], "\nfunc "); next > 0 {
		body = body[:next+1]
	}
	for _, tbl := range []string{
		"dkv29_grants",
		"dkv29_leases",
		"dkv29_use_slots",
		"dkv29_mobile_receipts",
		"dkv29_vehicle_receipts",
		"dkv29_settlements",
	} {
		if !strings.Contains(body, tbl) {
			t.Fatalf("up70 must create table %s", tbl)
		}
	}
	if !strings.Contains(body, "uq_dks_global_key") {
		t.Fatal("up70 use-slot table must enforce global-uniqueness key (13.3)")
	}
	if !strings.Contains(body, "chain_tx_hash") {
		t.Fatal("up70 object tables must carry chain_tx_hash projection provenance (53.3)")
	}
	if !strings.Contains(body, "UNIQUE KEY uq_dkmr_slot (slot_id)") || !strings.Contains(body, "UNIQUE KEY uq_dkvr_slot (slot_id)") {
		t.Fatal("up70 receipt tables must allow at most one mobile / one vehicle receipt per slot (dual-receipt backstop)")
	}
	if !strings.Contains(body, "UNIQUE KEY uq_dksettl_slot (slot_id)") {
		t.Fatal("up70 settlement table must allow one settlement per slot")
	}
}
