package migrations

import (
	"database/sql"
	"fmt"
)

// up110 — backend_runtime_convergence_v1_forward_reconciliation.
//
// OWNERSHIP: version 110 allocated by the central migration registry
// (docs/migration/MIGRATION_REGISTRY.md, Owner directive 2026-08-15:
// Runtime-first Convergence). Owner = BACKEND / MIGRATION_GOVERNANCE.
//
// PURPOSE: history is NEVER rewritten. Databases migrated by parallel lines
// (gc-04 / KERI kb / legacy WP numbering — see registry §2 Legacy Provenance,
// versions 55-67 / 98-104 / 103-104) are reconciled FORWARD to the canonical
// target schema defined by the canonical line 1..109. Fully idempotent and
// data-preserving: it only drops columns that were mirrors of the canonical
// integrity root, re-applies idempotent canonical migrations whose tables may
// be missing on a parallel-line DB, and ensures canonical DK-F1 columns exist.
// Parallel-only legacy tables (tgr_anchor_outbox / trust_epoch / policy_rules /
// controlstate-*) are PRESERVED, never dropped, and registered as LEGACY_EXTRA.
func up110(db *sql.DB) error {
	// 1. evidence_batches: merkle_root is the ONLY integrity root (canonical
	//    up45). Parallel lines that never ran canonical up45 may still carry
	//    the legacy mirror columns → drop-if-exists (idempotent; these columns
	//    were mirrors of merkle_root, no data loss).
	if err := dropColumnIfExists(db, "evidence_batches", "batch_root"); err != nil {
		return fmt.Errorf("up110: drop evidence_batches.batch_root: %w", err)
	}
	if err := dropColumnIfExists(db, "evidence_batches", "is_legacy_merkle"); err != nil {
		return fmt.Errorf("up110: drop evidence_batches.is_legacy_merkle: %w", err)
	}

	// 2. operations canonical 16-state CHECK (canonical up83): re-run
	//    idempotently so a parallel-line DB that never ran up83 converges to
	//    the canonical 16-state constraint (legacy 9-state CHECK replaced).
	if err := up83(db); err != nil {
		return fmt.Errorf("up110: reconcile operations status CHECK: %w", err)
	}

	// 3. offline_dk_leases canonical columns (up90 / Wave-A A01 DK-F1): ensure
	//    the canonical column names exist on databases that still carry the
	//    pre-canonical names. Legacy rows missing the values get the epoch
	//    placeholder so the canonical reader never 1054s; DK domain cleans up
	//    these placeholders in the DK truth wave.
	if err := ensureColumnOnExistingTable(db, "offline_dk_leases", "validity_start",
		"DATETIME NOT NULL DEFAULT '1970-01-01 00:00:00'"); err != nil {
		return fmt.Errorf("up110: ensure offline_dk_leases.validity_start: %w", err)
	}
	if err := ensureColumnOnExistingTable(db, "offline_dk_leases", "validity_end",
		"DATETIME NOT NULL DEFAULT '1970-01-01 00:00:00'"); err != nil {
		return fmt.Errorf("up110: ensure offline_dk_leases.validity_end: %w", err)
	}

	// 4. Canonical tables a parallel-line DB may lack (idempotent
	//    CREATE TABLE IF NOT EXISTS).
	if err := up102(db); err != nil {
		return fmt.Errorf("up110: reconcile governance_authorization_grants: %w", err)
	}
	if err := up109(db); err != nil {
		return fmt.Errorf("up110: reconcile revoked_tokens: %w", err)
	}

	return nil
}

// dropColumnIfExists drops a column if present (idempotent; safe for columns
// that were mirrors of canonical data and are removed by the canonical line).
func dropColumnIfExists(db *sql.DB, table, column string) error {
	exists, err := columnExists(db, table, column)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	_, err = db.Exec(fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", table, column))
	return err
}

// ensureColumnOnExistingTable adds a column only when the table exists and the
// column is missing (idempotent; never fails on a missing table).
func ensureColumnOnExistingTable(db *sql.DB, table, column, definition string) error {
	exists, err := tableExists(db, table)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	return addColumnIfMissing(db, table, column, definition)
}

func tableExists(db *sql.DB, table string) (bool, error) {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*)
		FROM INFORMATION_SCHEMA.TABLES
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?
	`, table).Scan(&count)
	return count > 0, err
}
