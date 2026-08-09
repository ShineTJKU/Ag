// feedback_ota.go — RM2-06C-B OTA Production Feedback CLOSURE (cloud-api side).
//
// The RM2-04P AuthorizationHost (this package) reads the ADR-001 twin-table
// capability_epoch_records + capability_heads (migration up85) via
// SQLCapabilityAdapter. For Operation B of the RM2-06C-B loop to DENY
// (CAPABILITY_SUSPENDED), the settlement-driven OTA SUSPEND must persist N+1
// SUSPENDED into that SAME twin-table the authorizer reads. This closure is the
// cloud-api production write-side adapter that records a settled OTA capability
// suspension as an atomic CAS transition on the twin-table.
//
// The worker module (cloud-workers-go internal/transitionexec) provides the
// settlement-driven CAS engine (ApplyCapabilityEpochCAS) as the single canonical
// write path for the deployed worker. This adapter performs the SAME ADR-001
// atomic CAS transaction (BEGIN -> SELECT head FOR UPDATE -> consume-once ->
// expected_epoch CAS -> INSERT record N+1 -> UPDATE head -> COMMIT) so a
// cloud-api acceptance trace can close the loop entirely through the RM2-04P
// host against the shared canonical twin-table. Both implementations share the
// immutable up85 schema and the same consume-once / CAS invariants.
//
// NO mock / default-ALLOW: fail-closed on nil DB / missing actor / missing
// settlement. Crash re-delivery of the same settlement never advances twice
// (source_settlement_id consume-once guard + immutable unique index).
package authorityruntime

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// OTAKeyGrantCapabilityType is the ADR-001 capability_type the OTA KeyGrant
// authorization and this closure share. It MUST equal authorization.ActionOTAKeyGrant.
const OTAKeyGrantCapabilityType = "OTA_KEY_GRANT"

// OTAProductionFeedbackClosure records a settled OTA capability suspension
// into the ADR-001 twin-table it reads, as an atomic CAS transition.
type OTAProductionFeedbackClosure struct {
	db *sql.DB
}

// NewOTAProductionFeedbackClosure binds the cloud-api production DB.
// A nil db yields a fail-closed closure (every Suspend errors).
func NewOTAProductionFeedbackClosure(db *sql.DB) *OTAProductionFeedbackClosure {
	return &OTAProductionFeedbackClosure{db: db}
}

// OTAFeedbackResult reports the outcome of the twin-table CAS suspension.
type OTAFeedbackResult struct {
	Applied        bool
	PreviousEpoch  int64
	NewEpoch       int64
	NewStatus      string
	AlreadyApplied bool
}

// closed returns a fail-closed error when the closure cannot write.
func (c *OTAProductionFeedbackClosure) closed() error {
	if c == nil || c.db == nil {
		return errors.New("authorityruntime: OTA feedback closure has no database — twin-table write refused (fail-closed)")
	}
	return nil
}

// SuspendOTAKeyGrant drives the atomic CAS transition that persists epoch N+1
// SUSPENDED for the gateway's OTA_KEY_GRANT capability, so an Operation B through
// the RM2-04P host reads N+1 and DENYs (CAPABILITY_SUSPENDED). Idempotent on
// source_settlement_id (crash replay never advances twice).
func (c *OTAProductionFeedbackClosure) SuspendOTAKeyGrant(ctx context.Context, gatewayID, sourceSettlementID string, policyVersion int64) (OTAFeedbackResult, error) {
	if err := c.closed(); err != nil {
		return OTAFeedbackResult{}, err
	}
	if gatewayID == "" || sourceSettlementID == "" {
		return OTAFeedbackResult{}, errors.New("authorityruntime: OTA feedback closure requires gateway actor + settlement id (fail-closed)")
	}

	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return OTAFeedbackResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var epoch int64
	var status, recordID string
	err = tx.QueryRowContext(ctx, `
SELECT current_epoch, current_status, current_record_id
FROM capability_heads
WHERE subject_id = ? AND domain = 'ota' AND capability_type = ?
FOR UPDATE`, gatewayID, OTAKeyGrantCapabilityType).Scan(&epoch, &status, &recordID)
	if err == sql.ErrNoRows {
		epoch, status, recordID = 0, "ACTIVE", ""
	} else if err != nil {
		return OTAFeedbackResult{}, fmt.Errorf("authorityruntime: lock OTA capability head: %w", err)
	}

	// consume-once guard: the same settlement must not advance the head twice.
	var consumed int
	if err := tx.QueryRowContext(ctx, `
SELECT COUNT(*) FROM capability_epoch_records
WHERE source_settlement_id = ? AND subject_id = ? AND domain = 'ota' AND capability_type = ?`,
		sourceSettlementID, gatewayID, OTAKeyGrantCapabilityType).Scan(&consumed); err != nil {
		return OTAFeedbackResult{}, fmt.Errorf("authorityruntime: check OTA consumption: %w", err)
	}
	if consumed > 0 {
		_ = tx.Rollback()
		return OTAFeedbackResult{Applied: false, AlreadyApplied: true, PreviousEpoch: epoch, NewStatus: status}, nil
	}

	now := time.Now().Unix()
	newEpoch := epoch + 1
	newRecordID := otaCASDigest("AEGIS:CAS:CAPEPOCH", gatewayID, "ota", OTAKeyGrantCapabilityType, fmt.Sprintf("%d", newEpoch), sourceSettlementID, "SUSPENDED")

	if _, err := tx.ExecContext(ctx, `
INSERT INTO capability_epoch_records
	(record_id, subject_id, domain, capability_type, epoch, status,
	 scope_json, valid_from, valid_until, source_settlement_id, policy_version, created_at, updated_at)
VALUES (?, ?, 'ota', ?, ?, 'SUSPENDED', NULL, ?, ?, ?, ?, NOW(), NOW())`,
		newRecordID, gatewayID, OTAKeyGrantCapabilityType, newEpoch,
		now, now+oneYearSeconds, sourceSettlementID, policyVersion); err != nil {
		return OTAFeedbackResult{}, fmt.Errorf("authorityruntime: insert OTA capability record N+1: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
INSERT INTO capability_heads
	(subject_id, domain, capability_type, current_epoch, current_status, current_record_id, updated_at)
VALUES (?, 'ota', ?, ?, 'SUSPENDED', ?, NOW())
ON DUPLICATE KEY UPDATE
	current_epoch = VALUES(current_epoch), current_status = VALUES(current_status),
	current_record_id = VALUES(current_record_id), updated_at = NOW()`,
		gatewayID, OTAKeyGrantCapabilityType, newEpoch, newRecordID); err != nil {
		return OTAFeedbackResult{}, fmt.Errorf("authorityruntime: advance OTA capability head: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return OTAFeedbackResult{}, err
	}
	return OTAFeedbackResult{Applied: true, PreviousEpoch: epoch, NewEpoch: newEpoch, NewStatus: "SUSPENDED"}, nil
}

// oneYearSeconds is the same default validity horizon as the worker CAS (one year).
const oneYearSeconds = 365 * 24 * 3600

// otaCASDigest is the deterministic 64-hex record id the closure derives for an
// epoch append (same "0x+digest" convention as the worker CAS).
func otaCASDigest(parts ...string) string {
	joined := ""
	for i, p := range parts {
		if i > 0 {
			joined += "|"
		}
		joined += p
	}
	h := sha256.Sum256([]byte(joined))
	return "0x" + hex.EncodeToString(h[:])
}
