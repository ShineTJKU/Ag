package authorityruntime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// SQLCapabilityAdapter is the RM2-06 production CapabilityPort that resolves the
// authoritative capability across the ADR-001 twin-table model (RM2-00B §3.4,
// migration up85):
//
//	capability_heads (current_epoch, current_status, current_record_id)
//		-> capability_epoch_records(current_record_id).status
//
// It replaces the notWiredCapability stand-in (RM2-04 notwired.go) so the
// AuthorizeTyped CAPABILITY hard gate (Step 6) reads the CURRENT epoch status,
// not a fabricated value. Fail-closed: a missing/errored DB resolves to
// StatusUnavailable (BLOCKED by the runtime), never an implicit ALLOW.
//
// Semantics (reverse-influence discipline, ADR-001 DECISION-01):
//   - ACTIVE  -> StatusActive   (allow)
//   - RESTRICTED -> StatusRestricted (allow-per-restriction)
//   - SUSPENDED -> StatusSuspended   (deny)
//   - REVOKED / EXPIRED -> those statuses (deny)
//   - no head established -> StatusActive (open capability; only the PRESENCE of
//     a restrictive state flips the next decision to deny)
type SQLCapabilityAdapter struct {
	DB *sql.DB
}

// Resolve reads the current head and maps the status to the runtime enum.
func (a *SQLCapabilityAdapter) Resolve(ctx context.Context, subjectID, domain, capability string, requestedEpoch int64) (CapabilityState, error) {
	if a == nil || a.DB == nil {
		return CapabilityState{}, fmt.Errorf("%w: capability/%s", ErrAuthorityUnavailable, "nil-DB CapabilityPort")
	}
	var epoch int64
	var status, recordID string
	err := a.DB.QueryRowContext(ctx, `
SELECT h.current_epoch, h.current_status, h.current_record_id
FROM capability_heads h
WHERE h.subject_id = ? AND h.domain = ? AND h.capability_type = ?`,
		subjectID, domain, capability).Scan(&epoch, &status, &recordID)
	if errors.Is(err, sql.ErrNoRows) {
		// No capability head established -> open (neutral allow).
		return CapabilityState{Status: StatusActive, CurrentEpoch: 0, RequestedEpoch: requestedEpoch}, nil
	}
	if err != nil {
		return CapabilityState{}, fmt.Errorf("authorityruntime: resolve capability head: %w", err)
	}
	return CapabilityState{Status: capabilityStatus(status), CurrentEpoch: epoch, RequestedEpoch: requestedEpoch}, nil
}

// capabilityStatus maps a capability_epoch_records.status to the runtime Status enum.
func capabilityStatus(s string) Status {
	switch s {
	case "ACTIVE":
		return StatusActive
	case "RESTRICTED":
		return StatusRestricted
	case "SUSPENDED":
		return StatusSuspended
	case "REVOKED":
		return StatusRevoked
	case "EXPIRED":
		return StatusExpired
	default:
		return StatusUnavailable
	}
}
