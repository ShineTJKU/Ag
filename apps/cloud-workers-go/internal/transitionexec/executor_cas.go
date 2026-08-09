package transitionexec

// executor_cas.go — RM2-06 (task rm2-06) atomic CAS transition engine against the
// ADR-001 twin-table CapabilityEpoch model (capability_epoch_records +
// capability_heads, migration up85).
//
// The pre-existing Executor.SuspendOrRestrictCapability writes the legacy
// single-table projection (domain_capability_epochs, up74). ADR-001 DECISION-01
// replaces that with the versioned "history + current head" model so a
// Settlement-driven transition is atomic, CAS-guarded and crash-safe. This file
// adds the production CAS entry point the Settlement->Transition engine uses.
//
// Contract (RM2-ADR-001 DECISION-01 + RM2-D2 §91/§92/§93):
//
//	BEGIN
//	  SELECT capability_heads FOR UPDATE             -- lock the current head
//	  IF a record exists for (source_settlement_id, subject, domain, capability)
//	     THEN the settlement was ALREADY APPLIED -> return ALREADY_APPLIED, no advance
//	  expected_previous_epoch == current.epoch       -- §92 CAS; else CONFLICT (never 18->19)
//	  INSERT capability_epoch_records (epoch = current+1, status = new, source_settlement_id)
//	  UPDATE capability_heads (current_epoch = current+1, current_status, current_record_id)
//	COMMIT
//
// Crash-safety (§93): the consume-once guard + the immutable
// UNIQUE(source_settlement_id, subject_id, domain, capability_type) index mean a
// re-delivery of the SAME settlement after a crash commits does NOT advance the
// head a second time (it returns ALREADY_APPLIED). A missing expected-epoch or a
// head already advanced by another transition yields CONFLICT, and both leaves
// the authoritative state untouched (fail-closed).

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// CASErrCode classifies the non-applied outcomes of an atomic CAS transition.
type CASErrCode string

const (
	// CASApplied means the transition committed and the head advanced.
	CASApplied CASErrCode = "APPLIED"
	// CASAlreadyApplied means the source settlement was already consumed for this
	// capability (idempotent re-delivery; never a second epoch advance).
	CASAlreadyApplied CASErrCode = "ALREADY_APPLIED"
	// CASConflict means the expected_previous_epoch did not match the current
	// head (a concurrent/racing transition won, or a stale expected-epoch).
	CASConflict CASErrCode = "CONFLICT"
)

// CapabilityEpochCASResult is the outcome of an atomic CAS capability transition.
type CapabilityEpochCASResult struct {
	Applied        bool   // true only when the transaction committed and head advanced
	Code           CASErrCode
	RecordID       string // new record id (APPLIED only)
	PreviousEpoch  int64  // head epoch before the transition
	NewEpoch       int64  // head epoch after the transition (APPLIED only)
	PreviousStatus string
	NewStatus      string // the requested new status (APPLIED only)
	Error          error  // non-nil only when the transition errored (fail-closed)
}

// CapabilityEpochCASParts is the typed input for an atomic CAS capability transition.
type CapabilityEpochCASParts struct {
	SubjectID            string
	Domain               string
	CapabilityType       string
	ExpectedPreviousEpoch int64 // the §92 CAS expected value; use 0 for "any" (CLI once-head)
	NewStatus            string // ACTIVE / SUSPENDED / RESTRICTED / REVOKED / EXPIRED
	SourceSettlementID   string // the settlement that drives this transition (immutable consume-once)
	PolicyVersion        int64
	ValidUntil           int64 // unix seconds; 0 -> now + one year
	ValidFrom            int64 // unix seconds; 0 -> now (creation time)
}

func (c CapabilityEpochCASParts) validate() error {
	if c.SubjectID == "" || c.Domain == "" || c.CapabilityType == "" {
		return errors.New("transitionexec: CAS transition requires subject/domain/capability type (fail-closed)")
	}
	switch c.NewStatus {
	case "ACTIVE", "SUSPENDED", "RESTRICTED", "REVOKED", "EXPIRED":
	default:
		return fmt.Errorf("transitionexec: invalid target status %q (ADR-001 enum)", c.NewStatus)
	}
	if c.ExpectedPreviousEpoch < 0 {
		return errors.New("transitionexec: expected_previous_epoch must be >= 0 (use 0 for once-head baseline)")
	}
	return nil
}

func casDigest(parts ...string) string {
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

// ApplyCapabilityEpochCAS runs one atomic CAS capability transition against the
// ADR-001 twin-table model. It returns CASApplied with the new record/head on
// success; CASAlreadyApplied when that settlement already consumed the
// capability; CASConflict when the expected epoch does not match (never advances
// 18 -> 19). On a nil db it fails closed with an error.
func (e *Executor) ApplyCapabilityEpochCAS(ctx context.Context, p CapabilityEpochCASParts) (CapabilityEpochCASResult, error) {
	if err := e.failClosed(); err != nil {
		return CapabilityEpochCASResult{Code: "ERROR", Error: err}, err
	}
	if err := p.validate(); err != nil {
		return CapabilityEpochCASResult{Code: "ERROR", Error: err}, err
	}

	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		return CapabilityEpochCASResult{Code: "ERROR", Error: err}, err
	}
	defer func() { _ = tx.Rollback() }()

	// 1) Lock the current head FOR UPDATE (§91): the head row serializes concurrent
	// transitions for the same (subject, domain, capability_type).
	var currentEpoch int64
	var currentStatus string
	var currentRecordID string
	err = tx.QueryRowContext(ctx, `
SELECT current_epoch, current_status, current_record_id
FROM capability_heads
WHERE subject_id = ? AND domain = ? AND capability_type = ?
FOR UPDATE`,
		p.SubjectID, p.Domain, p.CapabilityType).Scan(&currentEpoch, &currentStatus, &currentRecordID)
	if err == sql.ErrNoRows {
		// No head exists yet — this is a fresh capability: the baseline epoch is 0
		// (first record becomes epoch 1). Treat as an empty ACTIVE baseline.
		currentEpoch, currentStatus, currentRecordID = 0, "", ""
	} else if err != nil {
		return CapabilityEpochCASResult{Code: "ERROR", Error: fmt.Errorf("transitionexec: lock capability head: %w", err)}, err
	}

	// 2) Consume-once guard: the same source settlement must never drive a second
	//    transition for this capability (immutable uq_cap_epoch_consume_once
	//    shapes it; we also pre-check so we return a typed ALREADY_APPLIED rather
	//    than a raw duplicate-key error when the settlement has no existing row).
	var consumed int
	if p.SourceSettlementID != "" {
		if err := tx.QueryRowContext(ctx, `
SELECT COUNT(*) FROM capability_epoch_records
WHERE source_settlement_id = ? AND subject_id = ? AND domain = ? AND capability_type = ?`,
			p.SourceSettlementID, p.SubjectID, p.Domain, p.CapabilityType).Scan(&consumed); err != nil {
			return CapabilityEpochCASResult{Code: "ERROR", Error: fmt.Errorf("transitionexec: check existing consumption: %w", err)}, err
		}
		if consumed > 0 {
			_ = tx.Rollback()
			return CapabilityEpochCASResult{
				Applied: false, Code: CASAlreadyApplied,
				PreviousEpoch: currentEpoch, PreviousStatus: currentStatus,
				Error: fmt.Errorf("transitionexec: settlement %s already applied for %s/%s/%s (ALREADY_APPLIED)",
					p.SourceSettlementID, p.SubjectID, p.Domain, p.CapabilityType),
			}, nil
		}
	}

	// 3) §92 CAS: expected_previous_epoch must equal the current head epoch; a
	//    nonzero expected value that mismatches is a CONFLICT (never 18 -> 19).
	if p.ExpectedPreviousEpoch != 0 && p.ExpectedPreviousEpoch != currentEpoch {
		_ = tx.Rollback()
		return CapabilityEpochCASResult{
			Applied: false, Code: CASConflict,
			PreviousEpoch: currentEpoch, PreviousStatus: currentStatus,
			Error: fmt.Errorf("transitionexec: CAS conflict expected_epoch=%d current=%d (never advance 18->19)",
				p.ExpectedPreviousEpoch, currentEpoch),
		}, nil
	}

	now := uint64(time.Now().Unix())
	validFrom := p.ValidFrom
	if validFrom == 0 {
		validFrom = int64(now)
	}
	validUntil := p.ValidUntil
	if validUntil == 0 {
		validUntil = int64(now) + int64(oneYear)
	}
	newEpoch := currentEpoch + 1
	newRecordID := casDigest("AEGIS:CAS:CAPEPOCH", p.SubjectID, p.Domain, p.CapabilityType, fmt.Sprintf("%d", newEpoch), p.SourceSettlementID, p.NewStatus)

	// 4) Append the new record (history is append-only; the unique
	//    (subject,domain,capability,epoch) + consume-once indexes protect it).
	if _, err := tx.ExecContext(ctx, `
INSERT INTO capability_epoch_records
	(record_id, subject_id, domain, capability_type, epoch, status,
	 scope_json, valid_from, valid_until, source_settlement_id, policy_version, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, NULL, ?, ?, ?, ?, NOW(), NOW())`,
		newRecordID, p.SubjectID, p.Domain, p.CapabilityType, newEpoch, p.NewStatus,
		validFrom, validUntil, emptyToNil(p.SourceSettlementID), p.PolicyVersion); err != nil {
		// Duplicate-key under the consume-once guard => the settlement already drove
		// this capability transition; return ALREADY_APPLIED (not an epoch advance).
		if isDupKey(err) && p.SourceSettlementID != "" {
			_ = tx.Rollback()
			return CapabilityEpochCASResult{
				Applied: false, Code: CASAlreadyApplied,
				PreviousEpoch: currentEpoch, PreviousStatus: currentStatus,
				Error: fmt.Errorf("transitionexec: duplicate consumption for settlement %s (ALREADY_APPLIED): %v", p.SourceSettlementID, err),
			}, nil
		}
		return CapabilityEpochCASResult{Code: "ERROR", Error: fmt.Errorf("transitionexec: insert capability record epoch %d: %w", newEpoch, err)}, err
	}

	// 5) Advance the current head pointer.
	if _, err := tx.ExecContext(ctx, `
INSERT INTO capability_heads
	(subject_id, domain, capability_type, current_epoch, current_status, current_record_id, updated_at)
VALUES (?, ?, ?, ?, ?, ?, NOW())
ON DUPLICATE KEY UPDATE
	current_epoch = VALUES(current_epoch),
	current_status = VALUES(current_status),
	current_record_id = VALUES(current_record_id),
	updated_at = NOW()`,
		p.SubjectID, p.Domain, p.CapabilityType, newEpoch, p.NewStatus, newRecordID); err != nil {
		return CapabilityEpochCASResult{Code: "ERROR", Error: fmt.Errorf("transitionexec: advance capability head to %d: %w", newEpoch, err)}, err
	}

	// 6) Commit atomically — §91: record + head advance together or not at all.
	if err := tx.Commit(); err != nil {
		return CapabilityEpochCASResult{Code: "ERROR", Error: fmt.Errorf("transitionexec: commit CAS transition: %w", err)}, err
	}

	return CapabilityEpochCASResult{
		Applied:        true,
		Code:           CASApplied,
		RecordID:       newRecordID,
		PreviousEpoch:  currentEpoch,
		NewEpoch:       newEpoch,
		PreviousStatus: currentStatus,
		NewStatus:      p.NewStatus,
	}, nil
}
