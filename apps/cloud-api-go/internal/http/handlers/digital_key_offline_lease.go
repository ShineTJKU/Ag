package handlers

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"aegisdrive/cloud-api-go/internal/http/response"
)

// digital_key_offline_lease.go — RM2-08A Offline DK data model issuance surface
// (RM2_P2_SEQUENCING_FULL_CLOSURE §3, RM2-D2 §60-63, RM2_P2_SCOPE_DECISIONS
// H/I). Realises the Cloud-side "issue a bounded offline lease" capability
// (card 必须实现 #5) over the up90 tables offline_dk_leases / offline_dk_use_slots.
//
// The offline verification / consumption / receipt / reconciliation logic is
// 08B..08H scope; this card ONLY persists the bounded lease and refuses to
// issue one that is not bound to a valid KERI KeyStateCheckpoint (B3 — the
// lease must be independently verifiable offline, so its authority checkpoint
// digest must resolve to a real FINALIZED/VERIFIED checkpoint).
//
// Decision I (final verifier is Gateway/C++-side): the endpoint returns every
// field a Gateway verifier needs WITHOUT a Cloud API / Redis / MySQL / Besu
// dependency during offline use — lease_id, binding_digest,
// authority_checkpoint_id, allowed_actions, the validity window, the bounded
// use budget and the capability/trust epochs captured at issue.

// OfflineDKLeaseRequest is the body for POST /api/v1/digital-key/offline-lease/issue.
type OfflineDKLeaseRequest struct {
	LeaseID                string   `json:"lease_id"`
	DeviceID               string   `json:"device_id"`
	VehicleID              string   `json:"vehicle_id"`
	GatewayID              string   `json:"gateway_id"`
	BindingDigest          string   `json:"binding_digest"` // optional; recomputed if empty
	AuthorityCheckpointID  string   `json:"authority_checkpoint_id"`
	AllowedActions         []string `json:"allowed_actions"`
	ValidityStart          string   `json:"validity_start"` // RFC3339
	ValidityEnd            string   `json:"validity_end"`   // RFC3339
	MaxUseCount            int      `json:"max_use_count"`
	CapabilityEpochAtIssue int64    `json:"capability_epoch_at_issue"`
	TrustEpochAtIssue      int64    `json:"trust_epoch_at_issue"`
}

// IssueOfflineDKLease issues a bounded offline Digital Key lease (RM2-08A #5).
// refusals:
//   - a missing / blank authority_checkpoint_id is DENIED (a lease without a
//     checkpoint is not offline-verifiable and must never be issued);
//   - an authority_checkpoint_id that does not resolve to a FINALIZED/VERIFIED
//     key_state_checkpoints row is DENIED (B3);
//   - invalid binding triple / validity / budget are DENIED.
func (h *Handlers) IssueOfflineDKLease(w http.ResponseWriter, r *http.Request) {
	var p OfflineDKLeaseRequest
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if p.LeaseID == "" || p.DeviceID == "" || p.VehicleID == "" || p.GatewayID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"lease_id, device_id, vehicle_id and gateway_id are required")
		return
	}
	// 1. A lease without a checkpoint is never issued (拒绝无 checkpoint 的 lease).
	if strings.TrimSpace(p.AuthorityCheckpointID) == "" {
		response.ErrorDetail(w, r, http.StatusForbidden, "DENY",
			"offline dk lease requires a valid authority checkpoint",
			"CHECKPOINT_REQUIRED", "a lease that cannot be offline-verified is never issued")
		return
	}
	// 2. The checkpoint must resolve to a real, FINALIZED/VERIFIED key_state_checkpoints row (B3).
	valid, err := offlineCheckpointValid(r, h.DB, p.AuthorityCheckpointID)
	if err != nil {
		slog.Error("offline dk lease checkpoint lookup error", "err", err.Error())
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"checkpoint authority unavailable", "DEPENDENCY_UNAVAILABLE", err.Error())
		return
	}
	if !valid {
		response.ErrorDetail(w, r, http.StatusForbidden, "DENY",
			"authority checkpoint is missing or not FINALIZED/VERIFIED (B3)",
			"CHECKPOINT_INVALID", "the offline lease must reference a valid KERI KeyStateCheckpoint")
		return
	}

	validityStart, err := parseRFC3339(p.ValidityStart)
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "validity_start must be RFC3339: "+err.Error())
		return
	}
	validityEnd, err := parseRFC3339(p.ValidityEnd)
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "validity_end must be RFC3339: "+err.Error())
		return
	}
	if !validityEnd.After(validityStart) {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "validity_end must be after validity_start")
		return
	}
	if p.MaxUseCount <= 0 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "max_use_count must be > 0")
		return
	}
	if len(p.AllowedActions) == 0 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "allowed_actions must be non-empty")
		return
	}

	// 3. Binding digest — recomputed when not supplied so any offline verifier
	// and the Cloud always agree on the authoritative binding triple.
	bindingDigest := p.BindingDigest
	if bindingDigest == "" {
		chk := strings.TrimPrefix(p.AuthorityCheckpointID, "0x")
		s := sha256.Sum256([]byte("AEGIS-OFFLINE-DK-LEASE\n" +
			p.DeviceID + "\n" + p.VehicleID + "\n" + p.GatewayID + "\n" + chk))
		bindingDigest = hex.EncodeToString(s[:])
	}

	actionsJSON, err := json.Marshal(p.AllowedActions)
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "allowed_actions is not JSON-serialisable")
		return
	}

	_, err = h.DB.ExecContext(r.Context(), `
INSERT INTO offline_dk_leases
	(lease_id, device_id, vehicle_id, gateway_id, binding_digest,
	 authority_checkpoint_id, allowed_actions, validity_start, validity_end,
	 remaining_use_count, max_use_count, use_slot_counter,
	 capability_epoch_at_issue, trust_epoch_at_issue, status)
VALUES (?, ?, ?, ?, ?, UNHEX(?), ?, ?, ?, ?, ?, 0, ?, ?, 'ACTIVE')`,
		p.LeaseID, p.DeviceID, p.VehicleID, p.GatewayID, bindingDigest,
		strings.TrimPrefix(p.AuthorityCheckpointID, "0x"), string(actionsJSON),
		validityStart, validityEnd, p.MaxUseCount, p.MaxUseCount,
		p.CapabilityEpochAtIssue, p.TrustEpochAtIssue)
	if err != nil {
		slog.Error("offline dk lease insert error", "err", err.Error())
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"offline dk lease persistence failed", "DEPENDENCY_UNAVAILABLE", err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"lease_id":                  p.LeaseID,
		"device_id":                 p.DeviceID,
		"vehicle_id":                p.VehicleID,
		"gateway_id":                p.GatewayID,
		"binding_digest":            bindingDigest,
		"authority_checkpoint_id":   p.AuthorityCheckpointID,
		"allowed_actions":           p.AllowedActions,
		"validity_start":            validityStart.Format(time.RFC3339),
		"validity_end":              validityEnd.Format(time.RFC3339),
		"remaining_use_count":       p.MaxUseCount,
		"max_use_count":             p.MaxUseCount,
		"use_slot_counter":          0,
		"capability_epoch_at_issue": p.CapabilityEpochAtIssue,
		"trust_epoch_at_issue":      p.TrustEpochAtIssue,
		"status":                    "ACTIVE",
	})
}

// offlineCheckpointValid resolves a KERI KeyStateCheckpoint ref (B3) and reports
// whether it exists and is FINALIZED or VERIFIED (RM2-D2 §11 / RM2-02). A
// missing, DISPUTED, SUPERSEDED or PROPOSED-only checkpoint is NOT valid.
func offlineCheckpointValid(r *http.Request, db *sql.DB, checkpointRef string) (bool, error) {
	if db == nil || strings.TrimSpace(checkpointRef) == "" {
		return false, nil
	}
	var status string
	err := db.QueryRowContext(r.Context(),
		`SELECT cp.status FROM key_state_checkpoints cp WHERE cp.checkpoint_id = UNHEX(?) LIMIT 1`,
		strings.TrimPrefix(checkpointRef, "0x")).Scan(&status)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return status == "FINALIZED" || status == "VERIFIED", nil
}
