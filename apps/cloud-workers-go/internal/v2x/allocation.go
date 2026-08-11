package v2x

// allocation.go — RM2-09 V2X Pseudonym / AllocationEpoch domain lifecycle
// (决策 J/K; tasks/active/RM2-09-V2X-PSEUDONYM.md; 开发授权=YES).
//
// The authoritative message-verification allocation lives in v2x_allocations
// (migration up92). Each row leases a pseudonym to a vehicle for a bounded
// epoch with a bounded counter range and a fixed quota, freezing the trust
// epoch at issue so Settlement feedback (RM2-06E LOWER_TRUST) can change the
// weight of subsequent messages for the same source.
//
// Counter semantics (monotonic high-water mark):
//   - counter_floor is the HIGHEST counter accepted so far. A message whose
//     counter <= counter_floor is a REPLAY or a rollback -> DENY. A message
//     whose counter > counter_ceiling exceeds the allocation -> DENY.
//   - On an ACCEPTED message the floor advances to that counter (Consume).
//   - quota_remaining counts remaining messages; when it reaches 0 the
//     allocation is marked EXHAUSTED and no further message is accepted.
//
// Pseudonym protection mapping:
//   - Allocation carries vehicle_id, but the authoritative RESOLVER from a
//     pseudonym back to its vehicle lives behind the authority-gated accessor
//     (ResolveVehicle) which is the ONLY path that can expose the mapping.
//   - The message VERIFIER reads only the pseudonym-facing fields and NEVER
//     returns vehicle_id; the message surface therefore cannot reverse the
//     pseudonym to a vehicle.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Allocation statuses — must match the up92 CHECK constraint.
const (
	AllocActive    = "ACTIVE"
	AllocExhausted = "EXHAUSTED"
	AllocExpired   = "EXPIRED"
	AllocRevoked   = "REVOKED"
)

// Allocation is the authoritative pseudonym allocation row (message-facing
// fields only; vehicle_id is NOT exposed on this struct).
type Allocation struct {
	AllocationID      string
	PseudonymID       string
	EpochID           string
	ValidFrom         time.Time
	ValidUntil        time.Time
	CounterFloor      int64 // highest accepted counter (high-water mark)
	CounterCeiling    int64 // maximum allowed counter
	QuotaRemaining    int64 // remaining accepted messages
	TrustEpochAtIssue int64
	Status            string
}

// IssuanceSpec is the authority-side input to issue a new allocation.
type IssuanceSpec struct {
	AllocationID      string
	PseudonymID       string
	VehicleID         string // authoritative side only; never returned by verifier
	EpochID           string
	ValidFrom         time.Time
	ValidUntil        time.Time
	CounterCeiling    int64 // initial floor is 0 (no message yet)
	Quota             int64 // number of accepted messages
	TrustEpochAtIssue int64
}

// AllocationManager owns the v2x_allocations lifecycle. All methods are
// real-DB against the authoritative table.
type AllocationManager struct {
	db *sql.DB
}

// NewAllocationManager returns a manager bound to the authoritative store.
func NewAllocationManager(db *sql.DB) *AllocationManager {
	return &AllocationManager{db: db}
}

// Issue creates a new ACTIVE allocation. Idempotent on allcoation_id: a
// re-issue with the same allocation_id is a no-op and does not overwrite.
func (m *AllocationManager) Issue(ctx context.Context, spec IssuanceSpec) error {
	if spec.ValidUntil.Before(spec.ValidFrom) {
		return fmt.Errorf("issue: validity window inverted")
	}
	if spec.CounterCeiling <= 0 {
		return fmt.Errorf("issue: counter ceiling must be > 0")
	}
	if spec.Quota <= 0 {
		return fmt.Errorf("issue: quota must be > 0")
	}
	_, err := m.db.ExecContext(ctx, `
INSERT INTO v2x_allocations
  (allocation_id, pseudonym_id, vehicle_id, epoch_id, valid_from, valid_until,
   counter_floor, counter_ceiling, quota_remaining, trust_epoch_at_issue, status)
VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?, ?, 'ACTIVE')
ON DUPLICATE KEY UPDATE allocation_id = allocation_id`,
		spec.AllocationID, spec.PseudonymID, spec.VehicleID, spec.EpochID,
		spec.ValidFrom, spec.ValidUntil, spec.CounterCeiling, spec.Quota, spec.TrustEpochAtIssue)
	if err != nil {
		return fmt.Errorf("issue allocation %s: %w", spec.AllocationID, err)
	}
	return nil
}

// Revoke transitions the pseudonym's allocation to REVOKED. Fail-closed: a
// missing allocation is an error, not a silent success. Idempotent when already
// revoked.
func (m *AllocationManager) Revoke(ctx context.Context, pseudonymID string) error {
	res, err := m.db.ExecContext(ctx, `
UPDATE v2x_allocations SET status = 'REVOKED'
WHERE pseudonym_id = ? AND status <> 'REVOKED'`, pseudonymID)
	if err != nil {
		return fmt.Errorf("revoke pseudonym %s: %w", pseudonymID, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		// Either unknown or already revoked. Distinguish so a truly missing
		// allocation cannot be masked as an idempotent success.
		var exists int
		if err := m.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM v2x_allocations WHERE pseudonym_id = ?`, pseudonymID).Scan(&exists); err != nil {
			return fmt.Errorf("revoke exists-check %s: %w", pseudonymID, err)
		}
		if exists == 0 {
			return fmt.Errorf("revoke: allocation for pseudonym %s not found", pseudonymID)
		}
	}
	return nil
}

// GetByPseudonym reads the authoritative allocation for a pseudonym. It returns
// only the message-facing fields; vehicle_id is intentionally excluded so the
// message surface cannot resolve the vehicle↔pseudonym link.
func (m *AllocationManager) GetByPseudonym(ctx context.Context, pseudonymID string) (*Allocation, error) {
	var a Allocation
	var vf, vu time.Time
	err := m.db.QueryRowContext(ctx, `
SELECT allocation_id, pseudonym_id, epoch_id, valid_from, valid_until,
       counter_floor, counter_ceiling, quota_remaining, trust_epoch_at_issue, status
FROM v2x_allocations WHERE pseudonym_id = ?`, pseudonymID).
		Scan(&a.AllocationID, &a.PseudonymID, &a.EpochID, &vf, &vu,
			&a.CounterFloor, &a.CounterCeiling, &a.QuotaRemaining,
			&a.TrustEpochAtIssue, &a.Status)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get allocation %s: %w", pseudonymID, err)
	}
	a.ValidFrom = vf
	a.ValidUntil = vu
	return &a, nil
}

// ResolveVehicle is the authority-gated accessor for the protected pseudonym→
// vehicle mapping. It is the ONLY path that can reverse a pseudonym to its
// vehicle and is intentionally NOT part of the message verification path.
// Returns "" when the pseudonym is unknown.
func (m *AllocationManager) ResolveVehicle(ctx context.Context, pseudonymID string) (string, error) {
	var v string
	err := m.db.QueryRowContext(ctx,
		`SELECT vehicle_id FROM v2x_allocations WHERE pseudonym_id = ?`, pseudonymID).Scan(&v)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("resolve vehicle for %s: %w", pseudonymID, err)
	}
	return v, nil
}

// ErrUnknownPseudonym is returned when the verifier has no allocation for the
// presented pseudonym.
var ErrUnknownPseudonym = errors.New("unknown pseudonym")
