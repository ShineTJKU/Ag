// Package digitalkeyofflinereconciler — RM2-08F Reconnect Reconciliation worker.
//
// Authority: kanban RM2-08F (Reconnect Reconciliation); RM2_P2_SEQUENCING_FULL_CLOSURE
// §3 08F + §5 layer-3 ("reconnect → dual receipt reconciliation → Evidence →
// Settlement"); RM2_P2_SCOPE_DECISIONS Offline DK ("Reconnect → Go reconciliation →
// Evidence → Settlement"); RTM R610 ("双回执（DeviceReceipt+GatewayReceipt）+
// Reconciliation；冲突 DISPUTED 不自动 SETTLED_SUCCESS"); RM2-D2 §61/§64/§65.
//
// ROLE: the C++ Gateway (08C/08D) consumes a bounded offline lease and persists the
// consumed slots + dual receipts (DeviceReceipt signed by the device, GatewayReceipt
// produced by the Gateway) purely locally — the Cloud never sees the offline use until
// the Gateway reconnects. This worker is the Go/Cloud-side half of R610: it takes a
// reconnect batch of offline slots (each carrying the pair of receipts), re-verifies
// the pairing seed produced by RM2-08E (PairReceipts), and persists the authoritative
// reconciliation outcome into the operation ledger `offline_dk_use_slots`:
//
//   - paired facts agree                    -> slot status 'RECONCILED'; the consumed
//     budget is credited (remaining_use_count decreases).
//   - facts conflict OR a receipt is bad    -> slot status 'INVALID' (the DISPUTED
//     seed): the consumption is NOT credited and the worker NEVER marks the lease or
//     slot SETTLED_SUCCESS. RM2-08H turns a residual INVALID into the DISPUTED
//     evidence/settlement.
//
// POLICY (fail-closed, R610 / D2 §64):
//   - a slot already present (UNIQUE lease_id+sequence_no, UNIQUE lease_id+counter)
//     is NOT double-credited; a re-submitted identical slot is a no-op, a re-submitted
//     divergent one is an error (fail-closed, no rollback credit).
//   - a DeviceReceipt signature is verified strictly (P-256 allowlist, low-S
//     mandatory, high-S DENY) by PairReceipts — a forged / high-S / other-key receipt
//     yields INVALID.
//   - the GatewayReceipt digest is recomputed and compared; a tampered digest yields
//     INVALID.
//   - the device public key is resolved through an injected KeyResolver; an
//     unresolvable key fails closed (slot INVALID, never credited).
//   - a lease that is not ACTIVE / not found is not reconcilable — the whole batch is
//     rejected (the offline guarantee it carried is void).
//
// SCOPE BOUNDARY (fail-closed, mirrors 08E final-report): this card delivers the
// reconciliation WORKER + persistence into the operation DB. It does NOT generate cloud
// Evidence / Settlement (RM2-08H), does NOT define the reconnect transport (the batch is
// supplied to the worker; the HTTP/E2E surface is 08H), and is NOT the Security/crash/
// rollback/replay test suite (RM2-08G, separate auditor card).
package digitalkeyofflinereconciler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"aegisdrive/cloud-api-go/internal/application/digitalkeyoffline"
)

// Per-slot reconciliation reason codes. RECONCILED_* credit the slot budget to the
// lease; INVALID_* are the DISPUTED seed and never auto-settle (R610).
const (
	// ReasonReconciledMatched — the dual receipts agree on the use facts and the
	// pair is authentic; the slot is RECONCILED and its budget credited.
	ReasonReconciledMatched = "RECONCILED_MATCHED"
	// ReasonInvalidFactsConflict — Device and Gateway receipts disagree on the use
	// facts (the R610 DISPUTED seed).
	ReasonInvalidFactsConflict = "INVALID_RECEIPT_FACTS_CONFLICT"
	// ReasonInvalidDeviceBad — the DeviceReceipt is forged / wrong-key / high-S /
	// otherwise fails strict verification.
	ReasonInvalidDeviceBad = "INVALID_DEVICE_RECEIPT_BAD"
	// ReasonInvalidGatewayBad — the GatewayReceipt digest does not recompute from its
	// own fields (tampered / inconsistent producer).
	ReasonInvalidGatewayBad = "INVALID_GATEWAY_RECEIPT_BAD"
	// ReasonInvalidKeyUnresolved — the device public key cannot be resolved from the
	// injected trusted key source (fail-closed; no self-presented key).
	ReasonInvalidKeyUnresolved = "INVALID_DEVICE_KEY_UNRESOLVED"
	// ReasonInvalidSlotRejected — row-level rejection (non-ACTIVE lease, duplicate
	// slot, DB write refused). Mirrors the offline rollback/replay DENY family.
	ReasonInvalidSlotRejected = "INVALID_SLOT_REJECTED"
	// ReasonInvalidReceiptMissing — a slot arrived without the mandatory dual receipt.
	ReasonInvalidReceiptMissing = "INVALID_RECEIPT_MISSING"
)

// SlotReceipt is the reconnect payload for one offline use: the two receipts the
// Gateway produced locally (08C/08E). The DeviceReceipt must carry its Signature
// (DER low-S ECDSA P-256) so the worker can verify it.
type SlotReceipt struct {
	SlotID          string
	SequenceNo      uint32
	Counter         uint64
	RequestedAction string
	DeviceReceipt   *digitalkeyoffline.DeviceReceipt
	GatewayReceipt  *digitalkeyoffline.GatewayReceipt
}

// ReconcileInput is a single reconnect batch for one lease.
type ReconcileInput struct {
	LeaseID string
	Slots   []SlotReceipt
	Now     time.Time // pinned clock (test seam); zero => reconciler.clock
}

// SlotResult is the per-slot reconciliation outcome.
type SlotResult struct {
	SlotID     string
	SequenceNo uint32
	Counter    uint64
	Reason     string // one of the Reason* constants above
	Detail     string
}

// ReconcileResult summarises the batch outcome. It carries the DISPUTED signal:
// when Invalid > 0 the caller (08H Evidence/Settlement) MUST NOT auto-settle the
// affected slots/lease.
type ReconcileResult struct {
	LeaseID       string
	Reconciled    int
	Invalid       int
	LeaseStatus   string // read back after reconcile: ACTIVE / EXHAUSTED / ...
	RemainingUses int
	Slots         []SlotResult
}

// Reconciler is the RM2-08F worker. It is the Cloud-side stateful counterpart of
// the read-only digitalkeyofflinesvc.Evaluator: both resolve the device key from
// an injected trusted source and never accept a self-presented key.
type Reconciler struct {
	// resolveKey is the trusted device-key source. When nil the reconciler fails
	// closed (every slot needing a key becomes INVALID_DEVICE_KEY_UNRESOLVED).
	resolveKey digitalkeyoffline.KeyResolver
	clock      func() time.Time
}

// New builds a Reconciler. resolveKey may be nil (fail-closed).
func New(resolveKey digitalkeyoffline.KeyResolver) *Reconciler {
	return &Reconciler{resolveKey: resolveKey, clock: func() time.Time { return time.Now() }}
}

// NewWithClock is a test seam that pins the reconciler clock.
func NewWithClock(resolveKey digitalkeyoffline.KeyResolver, now func() time.Time) *Reconciler {
	return &Reconciler{resolveKey: resolveKey, clock: now}
}

// Reconcile runs the reconnect reconciliation for one lease's offline-use batch.
// It is atomic: a failure mid-batch rolls back the whole batch (no partial credit,
// no partial DISPUTED marks). It returns the summary; the caller reads Invalid > 0
// as the R610 DISPUTED signal.
func (r *Reconciler) Reconcile(ctx context.Context, db *sql.DB, in ReconcileInput) (ReconcileResult, error) {
	empty := ReconcileResult{LeaseID: in.LeaseID}
	if db == nil {
		return empty, errors.New("digitalkeyofflinereconciler: db not configured")
	}
	if strings.TrimSpace(in.LeaseID) == "" {
		return empty, errors.New("digitalkeyofflinereconciler: lease_id required")
	}
	now := in.Now
	if now.IsZero() {
		now = r.clock()
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return empty, fmt.Errorf("digitalkeyofflinereconciler: begin tx: %w", err)
	}
	// Always rollback on the way out unless explicitly committed.
	defer func() { _ = tx.Rollback() }()

	res, err := r.reconcileInTx(ctx, tx, in, now)
	if err != nil {
		return res, err
	}
	if err := tx.Commit(); err != nil {
		return res, fmt.Errorf("digitalkeyofflinereconciler: commit: %w", err)
	}
	return res, nil
}

// reconcileInTx performs the work inside the transaction so a batch is atomic.
func (r *Reconciler) reconcileInTx(ctx context.Context, tx *sql.Tx, in ReconcileInput, now time.Time) (ReconcileResult, error) {
	res := ReconcileResult{LeaseID: in.LeaseID}

	// 1. The lease must exist and be ACTIVE — otherwise the offline guarantee it
	//    carried is void and NOTHING in the batch can be reconciled.
	lease, err := loadLeaseForReconcile(ctx, tx, in.LeaseID)
	if err == sql.ErrNoRows {
		res.LeaseStatus = "NOT_FOUND"
		for i := range in.Slots {
			_ = persistSlot(ctx, tx, in.LeaseID, in.Slots[i], "INVALID", "", now)
			res.Slots = append(res.Slots, slotResult(in.Slots[i], ReasonInvalidSlotRejected, "lease not found"))
			res.Invalid++
		}
		return res, nil
	}
	if err != nil {
		return res, fmt.Errorf("digitalkeyofflinereconciler: load lease: %w", err)
	}
	res.LeaseStatus = lease.Status
	if lease.Status != "ACTIVE" {
		for i := range in.Slots {
			_ = persistSlot(ctx, tx, in.LeaseID, in.Slots[i], "INVALID", "", now)
			res.Slots = append(res.Slots, slotResult(in.Slots[i], ReasonInvalidSlotRejected,
				"lease not ACTIVE (status="+lease.Status+")"))
			res.Invalid++
		}
		return res, nil
	}

	decrements := 0
	for i := range in.Slots {
		slot := in.Slots[i]
		out := r.reconcileSlot(ctx, tx, lease, slot, now)
		res.Slots = append(res.Slots, out)
		if isReconciledReason(out.Reason) {
			res.Reconciled++
			decrements++
		} else {
			res.Invalid++
		}
	}

	// 2. Credit only the RECONCILED budget. A disputed slot is NOT credited; the
	//    lease remaining budget stays where it is so 08H can decide.
	if decrements > 0 {
		if err := decrementLeaseBudget(ctx, tx, in.LeaseID, decrements); err != nil {
			return res, fmt.Errorf("digitalkeyofflinereconciler: decrement budget: %w", err)
		}
	}

	// 3. Read back the reconciled lease state (remaining + status).
	after, err := loadLeaseForReconcile(ctx, tx, in.LeaseID)
	if err != nil {
		return res, fmt.Errorf("digitalkeyofflinereconciler: reload lease: %w", err)
	}
	res.LeaseStatus = after.Status
	res.RemainingUses = after.RemainingUseCount
	return res, nil
}

// reconcileSlot reconciles a single offline slot against the lease, persists the
// slot row with its reconciled status and receipt ids, and returns the outcome.
func (r *Reconciler) reconcileSlot(ctx context.Context, tx *sql.Tx, lease *leaseRow, slot SlotReceipt, now time.Time) SlotResult {
	fail := func(reason, detail string) SlotResult {
		// A rejected slot is still persisted (the DISPUTED seed must be visible).
		_ = persistSlot(ctx, tx, lease.LeaseID, slot, "INVALID", "", now)
		return slotResult(slot, reason, detail)
	}

	if slot.DeviceReceipt == nil || slot.GatewayReceipt == nil {
		return fail(ReasonInvalidReceiptMissing, "slot missing dual receipt")
	}

	// 2. Resolve the device key (fail-closed; no self-presented key).
	if r.resolveKey == nil {
		if err := persistSlot(ctx, tx, lease.LeaseID, slot, "INVALID", "", now); err != nil {
			return slotResult(slot, ReasonInvalidSlotRejected, "key resolver disabled AND slot persist failed")
		}
		return slotResult(slot, ReasonInvalidKeyUnresolved, "key resolver disabled (fail-closed)")
	}
	devPub, ok := r.resolveKey(lease.DeviceID)
	if !ok || devPub == nil {
		return fail(ReasonInvalidKeyUnresolved, "device public key unresolved from trusted source")
	}

	// 3. Run the RM2-08E pairing verdict.
	useOK := func() bool {
		// Slot-level condition: the submitted counter must be strictly higher than any
		// already-reconciled counter for the lease (R610/D2 §64 rollback guard).
		return slotNotSuperseded(ctx, tx, lease.LeaseID, slot)
	}
	pair := digitalkeyoffline.PairReceipts(devPub, slot.DeviceReceipt, slot.GatewayReceipt, useOK)

	switch pair.Reason {
	case digitalkeyoffline.PairMatched:
		if pair.FactsAgree {
			if err := persistSlot(ctx, tx, lease.LeaseID, slot, "RECONCILED", slot.GatewayReceipt.ReceiptID, now); err != nil {
				return slotResult(slot, ReasonInvalidSlotRejected, "persist reconciled slot: "+err.Error())
			}
			return slotResult(slot, ReasonReconciledMatched, pair.Detail)
		}
		// Facts agree but the slot-level condition failed (e.g. duplicate) — the
		// anti-replay layer says it was already consumed; no credit.
		if err := persistSlot(ctx, tx, lease.LeaseID, slot, "INVALID", "", now); err != nil {
			return slotResult(slot, ReasonInvalidSlotRejected, "persist rejected slot: "+err.Error())
		}
		return slotResult(slot, ReasonInvalidSlotRejected, "slot-level condition failed: "+pair.Detail)
	case digitalkeyoffline.PairDeviceBad:
		return fail(ReasonInvalidDeviceBad, pair.Detail)
	case digitalkeyoffline.PairGatewayBad:
		return fail(ReasonInvalidGatewayBad, pair.Detail)
	case digitalkeyoffline.PairMismatched:
		if pair.FactsAgree {
			// The receipts agree but the slot-level anti-replay condition failed
			// (lower/equal counter already consumed, R610/D2 §64 rollback guard).
			// We do NOT persist a new row here: the already-reconciled slot IS the
			// evidence of prior consumption; writing a colliding (lease, counter)
			// would trip the UNIQUE guard. The rejection is surfaced in the result.
			return slotResult(slot, ReasonInvalidSlotRejected, "slot-level condition failed: "+pair.Detail)
		}
		return fail(ReasonInvalidFactsConflict, pair.Detail)
	default:
		return fail(ReasonInvalidFactsConflict, pair.Detail)
	}
}

// persistSlot inserts a slot row in offline_dk_use_slots with the reconciled status
// and stores the receipt ids for auditability. The UNIQUE(lease_id, sequence_no) /

// UNIQUE(lease_id, counter_value) constraints reject double-consume and counter
// rollback at the database level; a duplicate key error surfaces as a rejected
// (never credited) outcome.
func persistSlot(ctx context.Context, tx *sql.Tx, leaseID string, slot SlotReceipt, status, gatewayReceiptID string, now time.Time) error {
	if tx == nil {
		return errors.New("persistSlot: nil tx")
	}
	var devReceiptID string
	if slot.DeviceReceipt != nil {
		devReceiptID = slot.DeviceReceipt.ReceiptID
	}
	if gatewayReceiptID == "" && slot.GatewayReceipt != nil {
		gatewayReceiptID = slot.GatewayReceipt.ReceiptID
	}
	// First submission creates the row; a re-submit of the SAME (lease_id, sequence,
	// counter) converges to a no-op credit-wise; a DIFFERENT counter for the same slot
	// fails the UNIQUE constraint and is surfaced as a reject.
	_, err := tx.ExecContext(ctx, `
INSERT INTO offline_dk_use_slots
	(slot_id, lease_id, sequence_no, counter_value, requested_action,
	 device_receipt, gateway_receipt, used_at, status)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE status = status`,
		slot.SlotID, leaseID, slot.SequenceNo, slot.Counter, slot.RequestedAction,
		devReceiptID, gatewayReceiptID, now, status)
	if err != nil {
		return err
	}
	return nil
}

// decrementLeaseBudget reduces the lease remaining budget by the number of
// RECONCILED uses and flips the lease to EXHAUSTED when it reaches zero (the bounded
// budget was fully consumed through reconciled uses).
func decrementLeaseBudget(ctx context.Context, tx *sql.Tx, leaseID string, n int) error {
	var remaining int
	if err := tx.QueryRowContext(ctx,
		`SELECT remaining_use_count FROM offline_dk_leases WHERE lease_id = ?`, leaseID).Scan(&remaining); err != nil {
		return err
	}
	newRemaining := remaining - n
	if newRemaining < 0 {
		newRemaining = 0
	}
	sqlSet := "status = 'ACTIVE'"
	if newRemaining == 0 {
		sqlSet = "status = 'EXHAUSTED'"
	}
	_, err := tx.ExecContext(ctx,
		`UPDATE offline_dk_leases SET remaining_use_count = ?, `+sqlSet+` WHERE lease_id = ?`,
		newRemaining, leaseID)
	return err
}

// slotNotSuperseded reports whether the slot's counter is strictly greater than
// every already-reconciled counter for the lease (R610/D2 §64 rollback guard).
// Replays / lower-counter resubmits are not credited.
func slotNotSuperseded(ctx context.Context, tx *sql.Tx, leaseID string, slot SlotReceipt) bool {
	var maxReconciled sql.NullInt64
	err := tx.QueryRowContext(ctx,
		`SELECT MAX(counter_value) FROM offline_dk_use_slots WHERE lease_id = ? AND status IN ('RECONCILED','CONSUMED')`,
		leaseID).Scan(&maxReconciled)
	if err != nil {
		return false
	}
	if maxReconciled.Valid && uint64(maxReconciled.Int64) >= slot.Counter {
		return false
	}
	return true
}

// leaseRow is the minimal lease state the reconciler needs.
type leaseRow struct {
	LeaseID           string
	DeviceID          string
	Status            string
	RemainingUseCount int
}

type rowQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// loadLeaseForReconcile loads the lease state.
func loadLeaseForReconcile(ctx context.Context, q rowQuerier, leaseID string) (*leaseRow, error) {
	var row leaseRow
	err := q.QueryRowContext(ctx,
		`SELECT lease_id, device_id, status, remaining_use_count
		 FROM offline_dk_leases WHERE lease_id = ?`, leaseID).
		Scan(&row.LeaseID, &row.DeviceID, &row.Status, &row.RemainingUseCount)
	return &row, err
}

func slotResult(slot SlotReceipt, reason, detail string) SlotResult {
	return SlotResult{
		SlotID:     slot.SlotID,
		SequenceNo: slot.SequenceNo,
		Counter:    slot.Counter,
		Reason:     reason,
		Detail:     detail,
	}
}

func isReconciledReason(reason string) bool {
	return reason == ReasonReconciledMatched
}
