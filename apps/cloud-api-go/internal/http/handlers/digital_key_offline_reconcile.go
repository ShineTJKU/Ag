package handlers

// digital_key_offline_reconcile.go — RM2-08H Reconnect reconciliation HTTP
// surface (governance decision #1: add POST /api/v1/digital-key/offline-lease/reconcile,
// the 08F reconciler's PRODUCTION HTTP entry).
// Authority: tasks/active/RM2-08H-FULL-E2E.md (开发授权 = YES); RM2_P2_SEQUENCING
// _FULL_CLOSURE §3 08H + §5 layer-3; RM2_P2_SCOPE_DECISIONS H/I; RTM R610;
// RM2-D2 §61/§64/§65.
//
// The C++ Gateway (08C/08D) consumed a bounded offline lease locally and returns
// on reconnect a batch of offline slots, each carrying the dual receipts minted
// offline (DeviceReceipt signed by the device, GatewayReceipt produced by the
// Gateway). This endpoint is the Cloud-side reconnect entry: it runs the 08F
// digitalkeyofflinereconciler.Reconciler against the authoritative operation
// ledger (offline_dk_leases / offline_dk_use_slots, up90), and per RM2-08H
// governance decisions #2 (evidence bridge) and #3 (settlement/transition) feeds
// every per-slot outcome into the canonical Evidence hash chain
// (evidencesvc.PostEvent) and persists an offline-DK settlement/transition so the
// NEXT Authorization reads the new (EXHAUSTED / REVOKED / CONSUMED) state.
//
// FAIL-CLOSED (R610 / D2 §64):
//   - a slot already reconciled is NOT double-credited (reconciler no-op);
//   - a conflicting / forged / missing-receipt slot is persisted INVALID (the
//     DISPUTED seed) and is NEVER settled success;
//   - the device public key is resolved through an injected trusted source; when
//     nil the endpoint fails closed (every slot needing a key becomes
//     INVALID_DEVICE_KEY_UNRESOLVED) — a self-presented key is never accepted;
//   - a non-ACTIVE / missing lease rejects the whole batch.
//
// The wire carries the device signature as hex-encoded DER (low-S ECDSA P-256);
// the reference verifier re-derives and re-verifies it strictly.

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"strings"
	"time"

	"aegisdrive/cloud-api-go/internal/application/digitalkeyoffline"
	"aegisdrive/cloud-api-go/internal/application/digitalkeyofflinereconciler"
	"aegisdrive/cloud-api-go/internal/authorization"
	"aegisdrive/cloud-api-go/internal/domain/evidence"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// OfflineDKReconcileRequest is the body of POST /api/v1/digital-key/offline-lease/reconcile
// (governance decision #1). It carries one lease's reconnect batch.
type OfflineDKReconcileRequest struct {
	LeaseID     string                   `json:"lease_id"`
	OperationID string                   `json:"operation_id,omitempty"`
	Slots       []OfflineDKReconcileSlot `json:"slots"`
	// AuthorizationEnvelope (RM2-04P-WIRE DECISION-A/B) is the signed RM2
	// envelope the C++ Gateway presents for this governed business action
	// (DK_RECONCILE). Missing/malformed/unsigned -> fail-closed (BLOCKED).
	AuthorizationEnvelope *OperationRM2Envelope `json:"authorization_envelope,omitempty"`
}

// OfflineDKReconcileSlot is one reconnect slot with its dual receipts.
type OfflineDKReconcileSlot struct {
	SlotID          string                            `json:"slot_id"`
	SequenceNo      uint32                            `json:"sequence_no"`
	CounterValue    uint64                            `json:"counter_value"`
	RequestedAction string                            `json:"requested_action"`
	DeviceReceipt   *offlineDeviceReceiptWire         `json:"device_receipt"`
	GatewayReceipt  *digitalkeyoffline.GatewayReceipt `json:"gateway_receipt"`
}

// offlineDeviceReceiptWire mirrors digitalkeyoffline.DeviceReceipt but carries the
// signature as hex-encoded DER (the exported struct's Signature field is json:"-",
// so the HTTP body needs an explicit wire shape). Decoded back to DER bytes before
// reconciliation; the reference verifies it strictly.
type offlineDeviceReceiptWire struct {
	ReceiptID      string `json:"receipt_id"`
	DeviceID       string `json:"device_id"`
	LeaseID        string `json:"lease_id"`
	VehicleID      string `json:"vehicle_id"`
	GatewayID      string `json:"gateway_id"`
	Action         string `json:"action"`
	SequenceNo     uint32 `json:"sequence_no"`
	Counter        uint64 `json:"counter"`
	Status         string `json:"status"`
	VerifiedAtUnix int64  `json:"verified_at_unix"`
	SignatureHex   string `json:"signature_hex"`
}

// toModel decodes the wire receipt into the reconciler model.
func (w *offlineDeviceReceiptWire) toModel() (*digitalkeyoffline.DeviceReceipt, error) {
	if w == nil {
		return nil, errors.New("offline dk reconcile: nil device receipt")
	}
	if strings.TrimSpace(w.SignatureHex) == "" {
		return nil, errors.New("offline dk reconcile: device receipt signature_hex is required")
	}
	sig, err := hex.DecodeString(w.SignatureHex)
	if err != nil || len(sig) == 0 {
		return nil, errors.New("offline dk reconcile: device receipt signature_hex is not valid hex DER")
	}
	return &digitalkeyoffline.DeviceReceipt{
		ReceiptID: w.ReceiptID, DeviceID: w.DeviceID, LeaseID: w.LeaseID,
		VehicleID: w.VehicleID, GatewayID: w.GatewayID, Action: w.Action,
		SequenceNo: w.SequenceNo, Counter: w.Counter, Status: w.Status,
		VerifiedAtUnix: w.VerifiedAtUnix, Signature: sig,
	}, nil
}

// reconcileSlotReceipt converts a wire slot into the reconciler's SlotReceipt.
func reconcileSlotReceipt(s OfflineDKReconcileSlot) digitalkeyofflinereconciler.SlotReceipt {
	dev, err := s.DeviceReceipt.toModel()
	if err != nil {
		dev = nil
	}
	return digitalkeyofflinereconciler.SlotReceipt{
		SlotID: s.SlotID, SequenceNo: s.SequenceNo, Counter: s.CounterValue,
		RequestedAction: s.RequestedAction, DeviceReceipt: dev,
		GatewayReceipt: s.GatewayReceipt,
	}
}

// ReconcileOfflineDK runs one lease's reconnect reconciliation and, on a
// successful reconcile, bridges per-slot outcomes into the canonical Evidence
// chain and persists the offline-DK settlement/transition.
func (h *Handlers) ReconcileOfflineDK(w http.ResponseWriter, r *http.Request) {
	var req OfflineDKReconcileRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body: "+err.Error())
		return
	}
	if strings.TrimSpace(req.LeaseID) == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "lease_id is required")
		return
	}
	if len(req.Slots) == 0 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "slots must not be empty")
		return
	}

	// Resolve the lease binding (read-only) so the typed-authorization gate can
	// bind the actor (gateway) and resource (vehicle) before any side effect.
	binding, err := offlineDKLeaseBinding(r.Context(), h.DB, req.LeaseID)
	if err != nil {
		slog.Error("offline dk reconcile lease lookup error", "lease_id", req.LeaseID, "err", err.Error())
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"offline dk reconcile unavailable", "DEPENDENCY_UNAVAILABLE", err.Error())
		return
	}

	// ===== RM2-04P-WIRE: typed authorization gate BEFORE any reconcile side effect
	// (the C++ Gateway returns a reconnect batch that settles offline-use slots —
	// an irreversible state change). The gateway presents the signed RM2 envelope
	// (DK_RECONCILE, digital-key domain); actor is the lease-bound gateway; resource
	// is the lease-bound vehicle. Missing/malformed/unsigned -> BLOCKED; a DENY /
	// FREEZE / BLOCKED fails closed and nothing is settled (including the operations
	// ledger row). No Control/Eligibility/Capability/Trust/Risk judgement is
	// replicated here (AuthorityRuntime owns it).
	authRes, authErr := h.authorizeOperation(
		r.Context(),
		operationIDFromWire(keyGrantEnvelopeOpID(req.AuthorizationEnvelope)),
		authorization.ActionDKReconcile,
		binding.GatewayID, binding.VehicleID, "digital_key",
		req.AuthorizationEnvelope,
	)
	if authErr != nil {
		slog.Error("offline dk reconcile typed authorization error", "err", authErr.Error())
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"offline dk reconcile authorization unavailable", "DEPENDENCY_UNAVAILABLE", authErr.Error())
		return
	}
	if writeAuthorizationFailure(w, r, authRes) {
		return
	}

	// Register the reconcile operation in the operations ledger (idempotent).
	// settlement worker LoadOperationMeta requires the operation_id to exist in
	// operations before it can finalize the ANCHOR_FINALIZED outbox into
	// SETTLED; without this row the worker fail-closes and the offline-DK
	// settlement stays PENDING_CHAIN (fail-closed, never fabricated).
	// Status uses the RM2 16-state machine start state (up83 chk_operations_status_16).
	if req.OperationID != "" {
		if _, err := h.DB.ExecContext(r.Context(), `
INSERT INTO operations (operation_id, business_type, subject_id, status, created_at, terminal_at)
VALUES (?, 'OFFLINE_DK_RECONCILE', ?, 'RECEIVED', NOW(), NULL)
ON DUPLICATE KEY UPDATE operation_id = operation_id`, req.OperationID, req.LeaseID); err != nil {
			slog.Error("offline dk reconcile operations ledger error", "op", req.OperationID, "err", err.Error())
			response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
				"offline dk reconcile unavailable", "DEPENDENCY_UNAVAILABLE", err.Error())
			return
		}
	}

	resolveKey := h.OfflineDKResolveKey
	if resolveKey == nil {
		// Production wiring (A+ RM2_08H_RM1_KEY_SNAPSHOT.md): resolve the
		// issuance-time key snapshot bound to THIS lease, not a current-key
		// registry. The lease row carries device_public_key_snapshot +
		// device_public_key_digest; verify digest over canonical bytes, then
		// parse SEC1 uncompressed (0x04||X||Y) -> ECDSA P-256 public key.
		resolveKey = func(deviceID string) (*ecdsa.PublicKey, bool) {
			var snap []byte
			var digest string
			err := h.DB.QueryRowContext(r.Context(),
				`SELECT device_public_key_snapshot, device_public_key_digest
				 FROM offline_dk_leases WHERE lease_id = ?`,
				req.LeaseID).Scan(&snap, &digest)
			if err != nil || len(snap) == 0 || digest == "" {
				return nil, false
			}
			// Digest guard: SHA256(canonical bytes) must equal the frozen digest.
			sum := sha256.Sum256(snap)
			if !strings.EqualFold(hex.EncodeToString(sum[:]), digest) {
				return nil, false
			}
			if len(snap) != 65 || snap[0] != 0x04 {
				return nil, false
			}
			pub := &ecdsa.PublicKey{Curve: elliptic.P256()}
			pub.X = new(big.Int).SetBytes(snap[1:33])
			pub.Y = new(big.Int).SetBytes(snap[33:65])
			if !pub.Curve.IsOnCurve(pub.X, pub.Y) {
				return nil, false
			}
			return pub, true
		}
	}

	rec := digitalkeyofflinereconciler.New(resolveKey)
	slots := make([]digitalkeyofflinereconciler.SlotReceipt, 0, len(req.Slots))
	for _, s := range req.Slots {
		slots = append(slots, reconcileSlotReceipt(s))
	}

	res, err := rec.Reconcile(r.Context(), h.DB, digitalkeyofflinereconciler.ReconcileInput{
		LeaseID: req.LeaseID,
		Slots:   slots,
		Now:     time.Now(),
	})
	if err != nil {
		slog.Error("offline dk reconcile error", "lease_id", req.LeaseID, "err", err.Error())
		response.ErrorDetail(w, r, http.StatusConflict, "RECONCILE_FAILED",
			"offline dk reconcile failed", "DEPENDENCY_UNAVAILABLE", err.Error())
		return
	}

	// Decision #2: evidence bridge.
	evidenceIDs, evErr := h.bridgeReconcileToEvidence(r.Context(), req, res, binding)
	// Advance the reconcile operation RECEIVED -> EVIDENCED (the canonical OTA
	// chain contract: an orchestrator advances the ledger only to EVIDENCED -
	// evidence recorded; the shared settlement-feedback-worker drives SETTLED ..
	// COMPLETED after re-verifying real-chain finality). Without this, the
	// worker's monotone canAdvance() rejects RECEIVED -> SETTLED and the
	// offline-DK settlement can never leave PENDING_CHAIN. Idempotent: an
	// already-advanced operation is a no-op (at-least-once re-delivery).
	if req.OperationID != "" && evErr == nil {
		if aerr := h.advanceOfflineDKOperationEVIDENCED(r.Context(), req.OperationID); aerr != nil {
			slog.Error("offline dk reconcile: advance operation to EVIDENCED", "op", req.OperationID, "err", aerr.Error())
		}
	}

	// Decision #3: settlement/transition.
	stmt, seErr := h.persistOfflineDKSettlement(r.Context(), req.LeaseID, req.OperationID, res, binding)

	out := map[string]interface{}{
		"lease_id":       res.LeaseID,
		"reconciled":     res.Reconciled,
		"invalid":        res.Invalid,
		"lease_status":   res.LeaseStatus,
		"remaining_uses": res.RemainingUses,
		"disputed":       res.Invalid > 0,
		"chain_finality": "PENDING_CHAIN",
		"settlement":     stmt,
		"slots":          reconcileSlotSummaries(res.Slots),
	}
	if len(evidenceIDs) > 0 {
		out["evidence"] = evidenceIDs
	}
	if evErr != nil {
		out["evidence_error"] = evErr.Error()
	}
	if seErr != nil {
		out["settlement_error"] = seErr.Error()
	}
	response.Success(w, r, out)
}

// reconcileSlotSummaries renders per-slot results for the API response.
func reconcileSlotSummaries(slots []digitalkeyofflinereconciler.SlotResult) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(slots))
	for _, s := range slots {
		out = append(out, map[string]interface{}{
			"slot_id": s.SlotID, "sequence_no": s.SequenceNo, "counter": s.Counter,
			"reason": s.Reason, "detail": s.Detail,
		})
	}
	return out
}

// bridgeReconcileToEvidence (decision #2) appends one canonical evidence event per
// reconciled slot into the hash chain. RECONCILED_MATCHED -> OFFLINE_DK_RECONCILE_OK;
// INVALID_* -> OFFLINE_DK_RECONCILE_INVALID (the R610 DISPUTED seed).
func (h *Handlers) bridgeReconcileToEvidence(
	ctx context.Context,
	req OfflineDKReconcileRequest,
	res digitalkeyofflinereconciler.ReconcileResult,
	binding *offlineDKLease,
) ([]string, error) {
	if h.EvidenceService == nil {
		return nil, errors.New("offline dk reconcile: EvidenceService not configured")
	}
	ids := make([]string, 0, len(res.Slots))
	for _, sr := range res.Slots {
		isOK := sr.Reason == digitalkeyofflinereconciler.ReasonReconciledMatched
		eventType := "OFFLINE_DK_RECONCILE_INVALID"
		if isOK {
			eventType = "OFFLINE_DK_RECONCILE_OK"
		}
		payload, _ := json.Marshal(map[string]interface{}{
			"event": "offline_dk_reconcile", "lease_id": req.LeaseID,
			"slot_id": sr.SlotID, "sequence_no": sr.SequenceNo, "counter": sr.Counter,
			"device_id": binding.DeviceID, "vehicle_id": binding.VehicleID,
			"gateway_id": binding.GatewayID, "reason": sr.Reason, "detail": sr.Detail,
			"disputed": !isOK, "operation_id": req.OperationID,
			"reconciled_at_unix": time.Now().Unix(),
		})
		id, err := h.EvidenceService.PostEvent(ctx, h.DB, &evidence.EvidenceEvent{
			EventType: eventType, EntityType: "DIGITAL_KEY", EntityID: req.LeaseID,
			Data: string(payload), VehicleID: binding.VehicleID, GatewayID: binding.GatewayID,
			// OperationID links this offline-DK evidence to the reconcile
			// operation so settlement's ReconcileAnchoredHandoffs can publish
			// the ANCHOR_FINALIZED outbox row -> real SETTLED (never manual).
			OperationID: req.OperationID,
		})
		if err != nil {
			return ids, fmt.Errorf("offline dk reconcile: evidence bridge: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// offlineDKLease carries the authoritative lease binding fields.
type offlineDKLease struct {
	LeaseID   string
	DeviceID  string
	VehicleID string
	GatewayID string
	Status    string
	Remaining int
}

// offlineDKLeaseBinding reads the lease binding + current state (server authority).
func offlineDKLeaseBinding(ctx context.Context, db *sql.DB, leaseID string) (*offlineDKLease, error) {
	if db == nil {
		return nil, errors.New("offline dk reconcile: db not configured")
	}
	var b offlineDKLease
	err := db.QueryRowContext(ctx, `
		SELECT lease_id, device_id, vehicle_id, gateway_id, status, remaining_use_count
		FROM offline_dk_leases WHERE lease_id = ?`, leaseID).
		Scan(&b.LeaseID, &b.DeviceID, &b.VehicleID, &b.GatewayID, &b.Status, &b.Remaining)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

// persistOfflineDKSettlement (decision #3) writes the offline-DK settlement record
// + transition requirement and applies the transition, bounded to the existing
// legal states of offline_dk_leases (NO new FROZEN status). Chain-finality is
// honest: state is PENDING_CHAIN until a real chain confirmation attaches; a
// fabricated SETTLED is never written here.
func (h *Handlers) persistOfflineDKSettlement(
	ctx context.Context,
	leaseID string,
	operationID string,
	res digitalkeyofflinereconciler.ReconcileResult,
	binding *offlineDKLease,
) (map[string]interface{}, error) {
	if h.DB == nil {
		return nil, errors.New("offline dk reconcile: db not configured")
	}
	now := time.Now()
	settlementID := boundedSettlementID("ODK", leaseID)

	summary := map[string]interface{}{
		"settlement_id": settlementID, "lease_id": leaseID, "state": "PENDING_CHAIN",
		"reconciled": res.Reconciled, "invalid": res.Invalid,
		"lease_status": res.LeaseStatus, "disputed": res.Invalid > 0,
	}

	_, err := h.DB.ExecContext(ctx, `
INSERT INTO settlement_record
   (settlement_id, settlement_type, operation_id, evidence_root,
    evidence_set_id, anchor_id, state, result, policy_version,
    anchor_block_number, submitter_id, conflict_ref, created_at,
    finalized_at, chain_tx_hash, subject_id, decision, reason_code,
    previous_state_digest, resulting_transition_type, authority_version)
VALUES (?, 'OFFLINE_DK', ?, '', '', '', 'PENDING_CHAIN', 'PENDING', 1, 0,
        ?, '', ?, 0, '', ?, ?, ?, '', '', 1)
ON DUPLICATE KEY UPDATE
    state = VALUES(state), result = VALUES(result)`,
		settlementID,
		coalesceStr(operationID, ""),
		binding.GatewayID,
		now.Unix(), binding.DeviceID,
		decisionFromReconcile(res), reasonFromReconcile(res),
	)
	_ = err
	if err != nil {
		if !strings.Contains(err.Error(), "Duplicate entry") {
			return summary, fmt.Errorf("offline dk reconcile: persist settlement_record: %w", err)
		}
	}

	if res.Invalid > 0 {
		reqID := "ODK-DISPUTE-" + leaseID
		_, err = h.DB.ExecContext(ctx, `
INSERT INTO transition_requirements
   (requirement_id, settlement_id, target_subject, target_domain,
    transition_type, expected_previous_epoch, payload_json, status,
    created_at, updated_at)
VALUES (?, ?, ?, 'OFFLINE_DK', 'SUSPEND_OFFLINE_DK_LEASE', 0, ?, 'PENDING',
        NOW(), NOW())
ON DUPLICATE KEY UPDATE status = VALUES(status), updated_at = NOW()`,
			reqID, settlementID, binding.DeviceID,
			fmt.Sprintf(`{"lease_id": %q, "reconciled": %d, "invalid": %d, "disputed": true}`,
				leaseID, res.Reconciled, res.Invalid))
		if err != nil {
			return summary, fmt.Errorf("offline dk reconcile: persist transition requirement: %w", err)
		}

		// Fail-closed transition: a disputed batch means the offline use facts
		// cannot be trusted. REVOKE the lease (a legal offline_dk_leases status —
		// no FROZEN status is invented) so the NEXT Authorization reads REVOKED
		// and denies further offline use. Budget-offset transitions (RECONCILED)
		// already flipped the lease to EXHAUSTED via the reconciler's decrement.
		if _, revErr := h.DB.ExecContext(ctx,
			`UPDATE offline_dk_leases SET status = 'REVOKED', updated_at = CURRENT_TIMESTAMP WHERE lease_id = ? AND status = 'ACTIVE'`,
			leaseID); revErr != nil {
			return summary, fmt.Errorf("offline dk reconcile: transition lease to REVOKED: %w", revErr)
		}
	}
	return summary, nil
}

// boundedSettlementID derives a deterministic settlement_id bounded to the
// VARCHAR(64) production column (settlement_record.settlement_id). Mirrors the
// worker's boundedID convention so a long lease_id cannot overflow the schema.
func boundedSettlementID(prefix, leaseID string) string {
	h := sha256.New()
	h.Write([]byte(prefix))
	h.Write([]byte{0})
	h.Write([]byte(leaseID))
	return prefix + "-" + hex.EncodeToString(h.Sum(nil))[:16]
}
func coalesceStr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func decisionFromReconcile(res digitalkeyofflinereconciler.ReconcileResult) string {
	if res.Invalid > 0 {
		return "DISPUTED"
	}
	if res.Reconciled > 0 {
		return "RECONCILED"
	}
	return "PENDING"
}

func reasonFromReconcile(res digitalkeyofflinereconciler.ReconcileResult) string {
	if res.Invalid > 0 {
		return fmt.Sprintf("reconcile produced %d INVALID (DISPUTED), %d reconciled", res.Invalid, res.Reconciled)
	}
	if res.Reconciled > 0 {
		return fmt.Sprintf("reconcile produced %d reconciled slots; lease status %s", res.Reconciled, res.LeaseStatus)
	}
	return fmt.Sprintf("reconcile produced no settled slots; lease status %s", res.LeaseStatus)
}

// advanceOfflineDKOperationEVIDENCED moves the reconcile operation from RECEIVED
// to EVIDENCED (monotone, mirroring OTA's opCanAdvance): evidence for the
// reconcile batch was recorded, so EVIDENCED is the truthful current lifecycle
// state and is the exact pre-state the settlement-feedback-worker's
// canAdvance(EVIDENCED, SETTLED) accepts (settlement/store.go). Idempotent and
// fail-safe: an operation already at EVIDENCED or later, or with an unknown
// earlier current status, is left unchanged (no regression, no BLOCK on
// re-delivery). Uses a CAS guard (WHERE status = ?) so a concurrent advance is
// never double-applied.
func (h *Handlers) advanceOfflineDKOperationEVIDENCED(ctx context.Context, operationID string) error {
	if h.DB == nil {
		return errors.New("offline dk reconcile: db not configured")
	}
	var cur string
	err := h.DB.QueryRowContext(ctx,
		`SELECT status FROM operations WHERE operation_id = ?`, operationID).Scan(&cur)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // no operation row registered - nothing to advance
	}
	if err != nil {
		return err
	}
	const evidenced = "EVIDENCED"
	if cur == evidenced {
		return nil
	}
	// forward-order guard: only a status that precedes EVIDENCED in the up83
	// 16-state machine is advanced (up83.go order: RECEIVED .. EVIDENCED). Any
	// later current status is a no-op (at-least-once re-delivery).
	preceded := false
	for _, s := range []string{"RECEIVED", "AUTHORIZING", "AUTHORIZED", "DENIED",
		"EXECUTING", "EXECUTED", "EVIDENCED"} {
		if s == cur {
			preceded = true
			break
		}
	}
	if !preceded {
		return nil
	}
	if _, err = h.DB.ExecContext(ctx,
		`UPDATE operations SET status = ? WHERE operation_id = ? AND status = ?`,
		evidenced, operationID, cur); err != nil {
		return fmt.Errorf("offline dk reconcile: advance operation %s to EVIDENCED: %w", operationID, err)
	}
	return nil
}
