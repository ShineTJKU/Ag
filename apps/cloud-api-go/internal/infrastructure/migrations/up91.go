package migrations

import (
	"database/sql"
	"fmt"
)

// up91 — RM2-08H-RM1 Offline DK issuance-key snapshot (A+ decision
// RM2_08H_RM1_KEY_SNAPSHOT.md, 2026-08-10).
//
// Offline DK verification semantics are "which device operation key was bound
// at lease issuance, was the offline use signed by THAT key, and was the
// lease/key/authority-checkpoint valid at that time". Therefore the lease
// freezes the issuance-time device key snapshot instead of depending on a
// current-key registry that may have rotated since.
//
// Governance: up90 is IMMUTABLE (already applied, real-DB verified). This
// migration EXTENDS the lease with the issuance-key snapshot. Key identity is
// still governed by the existing Identity/Device Binding authority; the
// snapshot is NOT a new key authority.
//
// Columns added:
//
//	device_key_id                the device operation key id bound at issuance
//	device_key_algorithm         e.g. "ecdsa-p256-sec1-uncompressed"
//	device_public_key_snapshot   canonical public key bytes (SEC1 uncompressed
//	                             or SPKI DER), NEVER PEM text
//	device_public_key_digest     SHA256(canonical_public_key_bytes) hex
//
// device_public_key_digest MUST be computed over canonical key bytes, never
// over PEM text (whitespace/header/encoding variance would break equality).
func up91(db *sql.DB) error {
	// Only the 4 new columns; the lease body (binding/checkpoint/validity/
	// budget/counter) stays owned by up90. Column adds are idempotent-safe via
	// IF NOT EXISTS semantics where MySQL supports it; we guard each ADD COLUMN
	// by checking information_schema to stay idempotent across reruns.
	ensure := func(stmt string, args ...interface{}) error {
		if _, err := db.Exec(stmt, args...); err != nil {
			return err
		}
		return nil
	}
	_ = ensure

	cols := []struct {
		name    string
		ddl     string
	}{
		{"device_key_id", "ALTER TABLE offline_dk_leases ADD COLUMN device_key_id VARCHAR(128) NOT NULL DEFAULT ''"},
		{"device_key_algorithm", "ALTER TABLE offline_dk_leases ADD COLUMN device_key_algorithm VARCHAR(64) NOT NULL DEFAULT ''"},
		{"device_public_key_snapshot", "ALTER TABLE offline_dk_leases ADD COLUMN device_public_key_snapshot MEDIUMBLOB NULL"},
		{"device_public_key_digest", "ALTER TABLE offline_dk_leases ADD COLUMN device_public_key_digest VARCHAR(66) NOT NULL DEFAULT ''"},
	}

	for _, col := range cols {
		// Idempotency guard: skip if the column already exists.
		var cnt int
		if err := db.QueryRow(
			`SELECT COUNT(*) FROM information_schema.COLUMNS
			 WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'offline_dk_leases' AND COLUMN_NAME = ?`,
			col.name,
		).Scan(&cnt); err != nil {
			return fmt.Errorf("up91: check column %s: %w", col.name, err)
		}
		if cnt > 0 {
			continue
		}
		if _, err := db.Exec(col.ddl); err != nil {
			return fmt.Errorf("up91: add column %s: %w", col.name, err)
		}
	}

	// Supporting index on key identity for reconcile lookups (idempotent via
	// information_schema; MySQL has no CREATE INDEX IF NOT EXISTS).
	var idxCnt int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM information_schema.STATISTICS
		 WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'offline_dk_leases'
		   AND INDEX_NAME = 'idx_odkl_device_key'`,
	).Scan(&idxCnt); err != nil {
		return fmt.Errorf("up91: check index device_key_id: %w", err)
	}
	if idxCnt == 0 {
		if _, err := db.Exec(
			`CREATE INDEX idx_odkl_device_key ON offline_dk_leases (device_key_id)`); err != nil {
			return fmt.Errorf("up91: index device_key_id: %w", err)
		}
	}

	return nil
}
