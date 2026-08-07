//go:build integration

// WP7 up75 real-DB migration verification (quality gate B: migration must run
// the real DDL against an isolated test MySQL). up75 creates the WP7
// horizontal-governance projection tables (trust_evaluation_spec §69.1,
// trust_profile_computation_receipt §69.6, settlement_provenance_verification
// G4 GAP-1 oracle ledger, contract_upgrade_proposal §72.2), registered per
// governance-preapprovals A1 (WP7 deferred to up75 after WP6 took up74). This
// test runs the full chain against a fresh isolated test MySQL, asserts the four
// tables exist with the chain_tx_hash projection-provenance column (§53.3), and
// proves idempotency.
//
// REQUIRES real MySQL reachable via $AEGIS_TEST_MYSQL_DSN (default: disposable
// RM2 test database, 127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY creds).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestUp75RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// TestUp75RealDB runs the entire migration chain against a fresh real MySQL and
// verifies the WP7 horizontal-governance tables were created by up75.
func TestUp75RealDB(t *testing.T) {
	db, err := sql.Open("mysql", testMigrationDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure `aegisdrive-rm2-mysql` is up): %v", err)
	}

	resetSchema(t, db)

	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	wantTables := []string{
		"trust_evaluation_spec",
		"trust_profile_computation_receipt",
		"settlement_provenance_verification",
		"contract_upgrade_proposal",
	}
	for _, tbl := range wantTables {
		var n int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?",
			tbl,
		).Scan(&n)
		if err != nil {
			t.Fatalf("check table %s: %v", tbl, err)
		}
		if n != 1 {
			t.Fatalf("up75 must create table %s (found %d)", tbl, n)
		}
	}

	// chain_tx_hash projection provenance must be present on every WP7 table
	// (consistent with the up68 §53.3 projection-provenance convention).
	for _, tbl := range wantTables {
		var n int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = 'chain_tx_hash'",
			tbl,
		).Scan(&n)
		if err != nil {
			t.Fatalf("check column %s.chain_tx_hash: %v", tbl, err)
		}
		if n != 1 {
			t.Fatalf("up75 table %s must carry chain_tx_hash projection provenance", tbl)
		}
	}

	// The G4 GAP-1 oracle ledger must expose the provenance verdict columns so a
	// SETTLED_TRUSTED record can prove it was cross-verified against an
	// independent chain platform + settlement role.
	spvCols := []string{
		"source_platform", "settlement_platform", "settlement_role_id", "tx_hash",
		"block_number", "on_chain_root", "local_root", "root_match",
		"platform_independent", "tx_found_on_chain", "finalized", "verified",
		"denied_reason", "verdict_at",
	}
	for _, col := range spvCols {
		var n int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'settlement_provenance_verification' AND column_name = ?",
			col,
		).Scan(&n)
		if err != nil {
			t.Fatalf("check column settlement_provenance_verification.%s: %v", col, err)
		}
		if n != 1 {
			t.Fatalf("up75 settlement_provenance_verification must carry %s (G4 GAP-1 provenance ledger)", col)
		}
	}

	// §69.1 trust_evaluation_spec must carry the rule roots + numeric scale/bounds.
	tessCols := []string{
		"evaluation_algorithm_id", "event_type_mapping_root", "event_weight_table_root",
		"dimension_mapping_root", "confidence_update_rule_root", "time_decay_rule_root",
		"rounding_mode", "minimum_value", "maximum_value",
		"maximum_positive_delta_per_window", "maximum_negative_delta_per_event",
		"algorithm_version", "valid_from_block", "status",
	}
	for _, col := range tessCols {
		var n int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'trust_evaluation_spec' AND column_name = ?",
			col,
		).Scan(&n)
		if err != nil {
			t.Fatalf("check column trust_evaluation_spec.%s: %v", col, err)
		}
		if n != 1 {
			t.Fatalf("up75 trust_evaluation_spec must carry %s (§69.1)", col)
		}
	}

	// §69.6 recomputable-evidence receipt fields.
	pcrCols := []string{
		"previous_profile_hash", "input_event_root", "evaluation_spec_hash",
		"trust_policy_hash", "output_profile_hash",
		"reference_implementation_version", "computed_at_block",
	}
	for _, col := range pcrCols {
		var n int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'trust_profile_computation_receipt' AND column_name = ?",
			col,
		).Scan(&n)
		if err != nil {
			t.Fatalf("check column trust_profile_computation_receipt.%s: %v", col, err)
		}
		if n != 1 {
			t.Fatalf("up75 trust_profile_computation_receipt must carry %s (§69.6)", col)
		}
	}

	// §72.2 ContractUpgradeProposal lifecycle fields.
	cupCols := []string{
		"contract_name_hash", "current_version", "target_version",
		"implementation_code_hash", "storage_layout_hash", "migration_plan_hash",
		"rollback_plan_hash", "security_review_root", "test_evidence_root",
		"activation_block", "timelock_seconds", "upgrade_category", "status",
	}
	for _, col := range cupCols {
		var n int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'contract_upgrade_proposal' AND column_name = ?",
			col,
		).Scan(&n)
		if err != nil {
			t.Fatalf("check column contract_upgrade_proposal.%s: %v", col, err)
		}
		if n != 1 {
			t.Fatalf("up75 contract_upgrade_proposal must carry %s (§72.2)", col)
		}
	}

	// Idempotency: a second RunMigrations must succeed and not alter schema.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations (2nd, idempotency) failed: %v", err)
	}
}
