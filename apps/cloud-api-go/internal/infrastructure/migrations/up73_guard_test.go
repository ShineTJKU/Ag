package migrations

import (
	"strings"
	"testing"
)

// TestUp73Registered verifies the FIX-WP3-01 up73 migration (GAP-4: DB-enforced
// state-machine enumeration CHECKs on the dkv29 use-slot state columns) is
// registered after up72, and that the governance-reserved slots 60-63 remain
// unoccupied (A1: up73 consumed by WP3 FIX-WP3-01 digital-key state backstop).
func TestUp73Registered(t *testing.T) {
	if !strings.Contains(migrationsSource, `{Version: 73, Name: "create_digital_key_v29_state_check_constraints", Up: up73},`) {
		t.Fatal("up73 must be registered in the migration list")
	}
	if !strings.Contains(migrationsSource, `{Version: 72, Name: "create_v2x_closed_loop_tables", Up: up72},`) {
		t.Fatal("up72 must precede up73")
	}
	// Up67 is a pre-A1 ISE-R migration; up68..up72 are A1-allocated. Reserved
	// slots 60-63 must never be touched.
	for _, v := range []string{
		`{Version: 60,`, `{Version: 61,`, `{Version: 62,`, `{Version: 63,`,
	} {
		if strings.Contains(migrationsSource, v) {
			t.Fatalf("governance-reserved migration slot %s must remain unoccupied", v)
		}
	}
}

// TestUp73AddsDkv29StateCheckConstraints verifies the up73 DDL declares DB-level
// enumeration CHECK constraints on the dkv29_use_slots.phone_state and
// dkv29_use_slots.vehicle_state columns (GAP-4: illegal state values rejected by
// the DB, not only by the application layer).
func TestUp73AddsDkv29StateCheckConstraints(t *testing.T) {
	idx := strings.Index(migrationsSource, "func up73(db *sql.DB) error")
	if idx < 0 {
		t.Fatal("up73 function not found")
	}
	body := migrationsSource[idx:]
	if next := strings.Index(body[1:], "\nfunc "); next > 0 {
		body = body[:next+1]
	}
	for _, need := range []string{
		"chk_dks_phone_state",
		"chk_dks_vehicle_state",
		"ALTER TABLE dkv29_use_slots ADD CONSTRAINT",
		"'FREE','RESERVED','PRESENTED','USED','ABORTED_BURNED'",
		"'UNSEEN','ACCEPTED','EXECUTED','REJECTED','EXECUTION_FAILED'",
	} {
		if !strings.Contains(body, need) {
			t.Fatalf("up73 must enforce DB CHECK for state machine: missing %q", need)
		}
	}
}
