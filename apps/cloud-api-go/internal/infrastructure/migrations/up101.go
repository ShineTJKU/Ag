package migrations

import (
	"database/sql"
	"fmt"
	"strings"
)

// up101 — PRE-CPDL-OPTHREAD-06 (TASK-06): thread the canonical
// operations.operation_id into the governed-domain tables that carry a
// business lifecycle from entry:
//
//   - digital_key_requests.operation_id — the DK online authorization
//     operation (CreateRequest -> Decide -> Grant -> Evidence all share ONE
//     operation_id).
//   - v2x_candidates.operation_id — the governance operation bound at the
//     FINAL decision (MARK_TRUSTED / MARK_REJECTED), NOT per support vote.
//
// Additive and idempotent via addColumnIfMissing; no historical migration is
// modified. Migration versions are allocated by team-lead only (up101 = next
// free after up100).
func up101(db *sql.DB) error {
	if err := addColumnIfMissing(db, "digital_key_requests", "operation_id", "VARCHAR(66) NULL"); err != nil {
		return fmt.Errorf("up101: add digital_key_requests.operation_id: %w", err)
	}
	if _, err := db.Exec(`CREATE INDEX idx_dkr_operation ON digital_key_requests (operation_id)`); err != nil {
		if !strings.Contains(err.Error(), "Duplicate key name") {
			return fmt.Errorf("up101: index digital_key_requests.operation_id: %w", err)
		}
	}
	if err := addColumnIfMissing(db, "v2x_candidates", "operation_id", "VARCHAR(66) NULL"); err != nil {
		return fmt.Errorf("up101: add v2x_candidates.operation_id: %w", err)
	}
	if _, err := db.Exec(`CREATE INDEX idx_v2xc_operation ON v2x_candidates (operation_id)`); err != nil {
		if !strings.Contains(err.Error(), "Duplicate key name") {
			return fmt.Errorf("up101: index v2x_candidates.operation_id: %w", err)
		}
	}
	return nil
}