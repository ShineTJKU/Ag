package migrations

import (
	"database/sql"
	"fmt"
)

// up100 — PRE-CPDL-AUDIT-04: additive actor-attribution columns on
// operator_audit_logs.
//
// actor_id / actor_username have existed since up17 but most historical INSERT
// sites never populated them (writeOperatorAudit omitted them entirely), so
// audit rows carried a NULL actor. This migration:
//   - re-asserts actor_id / actor_username (idempotent no-op where present),
//   - adds actor_type (USER | SERVICE | WORKER | SYSTEM),
//   - adds operation_id so chain/operation-ledger audit entries can carry the
//     operations.operation_id they belong to.
//
// Additive and idempotent via addColumnIfMissing: an existing deployment that
// already ran up98 gets exactly the same schema as a fresh one, and no
// historical migration is modified.
func up100(db *sql.DB) error {
	cols := []struct{ name, def string }{
		{"actor_id", "BIGINT NULL"},
		{"actor_username", "VARCHAR(128) NULL"},
		{"actor_type", "VARCHAR(32) NULL"},
		{"operation_id", "VARCHAR(66) NULL"},
	}
	for _, c := range cols {
		if err := addColumnIfMissing(db, "operator_audit_logs", c.name, c.def); err != nil {
			return fmt.Errorf("up99: add operator_audit_logs.%s: %w", c.name, err)
		}
	}
	return nil
}
