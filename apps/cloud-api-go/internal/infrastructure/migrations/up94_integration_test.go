//go:build integration

// up94 real-DB migration verification (RM2-11 governance read model). Resets
// the schema, runs the full chain up1..up94 against the REAL RM2 test MySQL,
// then asserts:
//
//   - governance_subject_projection exists with the RM2 §78 subject-centric
//     read-model columns (control_status / identity_status / binding_status /
//     eligibility_status / capability_*_epoch / trust_tier / risk_level /
//     latest_settlement_id);
//   - governance_subject_operations exists with the operation timeline columns;
//   - the read-model is READ-MODEL ONLY: it accepts manual projection-row
//     writes (it is a query projection, not a guarded authority), and a second
//     RunMigrations is a no-op (idempotent).
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp94RealDB(t *testing.T) {
	db, err := sql.Open("mysql", testMigrationDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}

	resetSchema(t, db)
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	// 1. governance_subject_projection exists with the §78 subject-centric columns.
	assertUp93Columns(t, db, "governance_subject_projection",
		"subject_id", "control_status", "control_sequence", "control_aid",
		"checkpoint_status", "checkpoint_epoch",
		"identity_status", "identity_key_status",
		"binding_status", "binding_gateway_id", "binding_epoch",
		"eligibility_status", "eligibility_domain",
		"capability_ota_epoch", "capability_dk_epoch", "capability_v2x_epoch", "capability_status",
		"trust_tier", "trust_version",
		"risk_level", "risk_score",
		"latest_settlement_id", "settlement_state",
		"updated_block", "updated_tx_hash", "derived_at")

	// 2. governance_subject_operations operation timeline exists.
	assertUp93Columns(t, db, "governance_subject_operations",
		"operation_id", "subject_id", "business_type", "action_type", "actor_id",
		"status", "created_at", "terminal_at",
		"authorization_id", "evidence_root", "settlement_id")

	// 3. read-model accepts a projection-row write (query projection, derived).
	if _, err := db.Exec(`
		INSERT INTO governance_subject_projection
			(subject_id, control_status, updated_block, updated_tx_hash, derived_at)
		VALUES ('rm2-11-probe-subject', 'ACTIVE', 42, '', CURRENT_TIMESTAMP)`); err != nil {
		t.Fatalf("governance_subject_projection insert: %v", err)
	}

	// 4. idempotent re-run is a no-op.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	assertUp93Columns(t, db, "governance_subject_projection", "subject_id")
}