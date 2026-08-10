// Package digitalkeyofflinesvc — RM2-08B "server-side development". It wires
// the Go ReferenceOfflineGateway (package digitalkeyoffline) to the RM2-08A
// offline data model: it loads a bounded offline lease from offline_dk_leases
// (reads the binding fields + authority checkpoint + validity + budget + epochs,
// exactly the parent production-callers note: "08B reads lease binding fields +
// checkpoint re-verify") and runs the reference offline decision.
//
// DECISION I / PRODUCTION BOUNDARY: this is the cloud-side REFERENCE + replays
// surface (E2E-05, 08H, auditor replay). The FINAL offline verifier is the
// C++ Gateway verifier (08C) which resolves device credentials locally and NEVER
// reaches the Cloud while offline. This service therefore:
//   - reads the lease facts from the authoritative up90 table,
//   - runs the deterministic reference decision (digitalkeyoffline.VerifyOfflineUse),
//     and
//   - is READ-ONLY: it does NOT persist consumed slots or generate receipts
//     (08D = local anti-replay/persistent state, 08E = dual receipts, 08F =
//     reconciliation).
//
// The device public key is resolved through an injected resolver (the caller —
// E2E harness, auditor — supplies the trusted key source). No self-presented key
// is ever accepted as the production authority; the service fails closed when
// the key cannot be resolved from the injected source.
package digitalkeyofflinesvc

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"aegisdrive/cloud-api-go/internal/application/digitalkeyoffline"
)

// EvaluateInput is what the server-side reference evaluation needs.
type EvaluateInput struct {
	LeaseID               string
	ProtocolVersion       string
	RequestID             string
	SequenceNo            uint32
	Counter               uint64
	DeviceID              string
	VehicleID             string
	GatewayID             string
	Action                string
	Nonce                 string
	AuthorityCheckpointID string
	PayloadDigest         string
	RequestedAt           time.Time
	Signature             []byte // DER low-S ECDSA P-256, as produced by the reference
	Now                   time.Time
}

// Evaluator wires the reference offline decision to the offline_dk_leases table.
type Evaluator struct {
	// resolveKey is the trusted device-key source. When nil the evaluator fails
	// closed (DENY on key resolution) instead of accepting a self-presented key.
	resolveKey digitalkeyoffline.KeyResolver
	clock      func() time.Time
}

// NewEvaluator builds an Evaluator. resolveKey may be nil (fail-closed).
func NewEvaluator(resolveKey digitalkeyoffline.KeyResolver) *Evaluator {
	return &Evaluator{resolveKey: resolveKey, clock: func() time.Time { return time.Now() }}
}

// NewEvaluatorWithClock is a test seam that pins the reference clock.
func NewEvaluatorWithClock(resolveKey digitalkeyoffline.KeyResolver, now func() time.Time) *Evaluator {
	return &Evaluator{resolveKey: resolveKey, clock: now}
}

// leaseRow mirrors the relevant offline_dk_leases columns read by the service.
type leaseRow struct {
	LeaseID                string
	DeviceID               string
	VehicleID              string
	GatewayID              string
	BindingDigest          string
	AuthorityCheckpointID  string
	AllowedActionsJSON     string
	ValidityStart          time.Time
	ValidityEnd            time.Time
	RemainingUseCount      int
	MaxUseCount            int
	CapabilityEpochAtIssue int64
	TrustEpochAtIssue      int64
	Status                 string
}

// Evaluate loads the lease from offline_dk_leases and runs the reference
// decision. It returns the reference Verdict (read-only; no slot persistence).
func (e *Evaluator) Evaluate(ctx context.Context, db *sql.DB, in EvaluateInput) (digitalkeyoffline.Verdict, error) {
	if db == nil {
		return digitalkeyoffline.Verdict{}, fmt.Errorf("digitalkeyofflinesvc: db not configured")
	}
	empty := digitalkeyoffline.Verdict{Allow: false, ReasonCode: digitalkeyoffline.ReasonUnknownLease}
	if strings.TrimSpace(in.LeaseID) == "" {
		return empty, nil // treat a missing lease id as not-found (fail closed)
	}
	row, err := loadLease(ctx, db, in.LeaseID)
	if err != nil {
		if err == sql.ErrNoRows {
			return empty, nil
		}
		return empty, fmt.Errorf("digitalkeyofflinesvc: load lease: %w", err)
	}

	var actions []string
	if err := json.Unmarshal([]byte(row.AllowedActionsJSON), &actions); err != nil {
		return empty, fmt.Errorf("digitalkeyofflinesvc: parse allowed_actions: %w", err)
	}

	lease := &digitalkeyoffline.Lease{
		LeaseID:                row.LeaseID,
		DeviceID:               row.DeviceID,
		VehicleID:              row.VehicleID,
		GatewayID:              row.GatewayID,
		BindingDigest:          row.BindingDigest,
		AuthorityCheckpointID:  row.AuthorityCheckpointID,
		AllowedActions:         actions,
		ValidityStart:          row.ValidityStart,
		ValidityEnd:            row.ValidityEnd,
		RemainingUseCount:      row.RemainingUseCount,
		MaxUseCount:            row.MaxUseCount,
		CapabilityEpochAtIssue: row.CapabilityEpochAtIssue,
		TrustEpochAtIssue:      row.TrustEpochAtIssue,
		Status:                 row.Status,
	}

	now := in.Now
	if now.IsZero() {
		now = e.clock()
	}
	req := &digitalkeyoffline.OfflineUseRequest{
		ProtocolVersion:       in.ProtocolVersion,
		RequestID:             in.RequestID,
		LeaseID:               in.LeaseID,
		SequenceNo:            in.SequenceNo,
		Counter:               in.Counter,
		DeviceID:              in.DeviceID,
		VehicleID:             in.VehicleID,
		GatewayID:             in.GatewayID,
		Action:                in.Action,
		Nonce:                 in.Nonce,
		AuthorityCheckpointID: in.AuthorityCheckpointID,
		PayloadDigest:         in.PayloadDigest,
		RequestedAt:           in.RequestedAt,
		Signature:             in.Signature,
	}
	verifier := digitalkeyoffline.NewVerifier(e.resolveKey)
	return verifier.VerifyOfflineUse(lease, req, nil, now), nil
}

// loadLease reads the binding fields + checkpoint + validity + budget + epochs
// from offline_dk_leases for a single lease (RM2-08A up90).
func loadLease(ctx context.Context, db *sql.DB, leaseID string) (*leaseRow, error) {
	var row leaseRow
	// HEX(authority_checkpoint_id) turns the BINARY(32) back into the text ref the
	// issue handler accepted (0x-prefixed by callers).
	err := db.QueryRowContext(ctx, `
		SELECT lease_id, device_id, vehicle_id, gateway_id,
		       binding_digest,
		       CONCAT('0x', HEX(authority_checkpoint_id)) AS authority_checkpoint_id,
		       allowed_actions,
		       validity_start, validity_end,
		       remaining_use_count, max_use_count,
		       capability_epoch_at_issue, trust_epoch_at_issue,
		       status
		FROM offline_dk_leases
		WHERE lease_id = ?`, leaseID).
		Scan(&row.LeaseID, &row.DeviceID, &row.VehicleID, &row.GatewayID,
			&row.BindingDigest, &row.AuthorityCheckpointID, &row.AllowedActionsJSON,
			&row.ValidityStart, &row.ValidityEnd,
			&row.RemainingUseCount, &row.MaxUseCount,
			&row.CapabilityEpochAtIssue, &row.TrustEpochAtIssue,
			&row.Status)
	return &row, err
}
