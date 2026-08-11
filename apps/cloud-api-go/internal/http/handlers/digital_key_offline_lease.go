package handlers

import (
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"aegisdrive/cloud-api-go/internal/authorization"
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
	// AuthorizationEnvelope (RM2-04P-WIRE DECISION-A/B) is the signed RM2
	// operation envelope the C++ Gateway presents for this governed business
	// action (DK_OFFLINE_USE). Missing/malformed/unsigned -> fail-closed (BLOCKED),
	// never a fabricated ALLOW.
	AuthorizationEnvelope *OperationRM2Envelope `json:"authorization_envelope,omitempty"`
	// DeviceKeyID is the device operation key id bound at issuance. It is
	// resolved from the existing Identity/Binding authority (gateway_identities)
	// — the client MUST NOT submit the public key itself (A+ decision
	// RM2_08H_RM1_KEY_SNAPSHOT.md). If empty, the server resolves the key by
	// device_id via gateway_identities.
	DeviceKeyID string `json:"device_key_id,omitempty"`
}

// resolveIssuanceKeySnapshot resolves the device operation key from the
// existing Identity authority and returns the canonical SEC1-uncompressed
// public key bytes + SHA256 digest. A+ decision: the lease freezes the
// issuance-time key snapshot; key identity stays under gateway_identities.
func resolveIssuanceKeySnapshot(ctx context.Context, db *sql.DB, deviceID, deviceKeyID string) (keyID, algo string, snap []byte, digest string, err error) {
	// Prefer explicit key id; else resolve by device identity.
	q := `SELECT gateway_id, COALESCE(public_key_pem,''), COALESCE(key_algorithm,''), COALESCE(key_status,''), COALESCE(status,'')
	      FROM gateway_identities WHERE gateway_id = ? ORDER BY created_at DESC LIMIT 1`
	if deviceKeyID != "" {
		q = `SELECT gateway_id, COALESCE(public_key_pem,''), COALESCE(key_algorithm,''), COALESCE(key_status,''), COALESCE(status,'')
		     FROM gateway_identities WHERE identity_id = ? ORDER BY created_at DESC LIMIT 1`
	}
	var gwID, pemStr, alg, keyStatus, status string
	lookup := deviceID
	if deviceKeyID != "" {
		lookup = deviceKeyID
	}
	if err := db.QueryRowContext(ctx, q, lookup).Scan(&gwID, &pemStr, &alg, &keyStatus, &status); err != nil {
		return "", "", nil, "", fmt.Errorf("resolve device key: %w", err)
	}
	if keyStatus != "ACTIVE" || status != "ACTIVE" {
		return "", "", nil, "", fmt.Errorf("device key not ACTIVE (key_status=%s status=%s)", keyStatus, status)
	}
	keyID = gwID
	if deviceKeyID != "" {
		keyID = deviceKeyID
	}
	if alg == "" {
		alg = "ECDSA_P256"
	}
	// canonical public key bytes: SEC1 uncompressed (0x04 || X || Y), never PEM text.
	blk, _ := pem.Decode([]byte(pemStr))
	raw := []byte(pemStr)
	if blk != nil {
		raw = blk.Bytes
	}
	canonical, cerr := canonicalPubBytes(raw, alg)
	if cerr != nil {
		return "", "", nil, "", cerr
	}
	sum := sha256.Sum256(canonical)
	return keyID, alg, canonical, hex.EncodeToString(sum[:]), nil
}

// canonicalPubBytes converts a parsed PEM/DER public key into canonical SEC1
// uncompressed bytes (0x04||X||Y) for digest stability. Accepts PEM text or
// DER/SEC1 raw bytes (defensive: issuer may store either).
func canonicalPubBytes(raw []byte, algo string) ([]byte, error) {
	if algo == "" {
		algo = "ECDSA_P256"
	}
	// Defensive PEM decode: if the input looks like PEM text, unwrap it first.
	if blk, _ := pem.Decode(raw); blk != nil {
		raw = blk.Bytes
	}
	// Try PKIX first.
	if pub, err := x509.ParsePKIXPublicKey(raw); err == nil {
		switch typed := pub.(type) {
		case *ecdsa.PublicKey:
			return sec1Uncompressed(typed), nil
		default:
			return nil, fmt.Errorf("unsupported public key type %T for algorithm %s", pub, algo)
		}
	}
	// Fallback: SEC1 raw (0x04||X||Y) already.
	if len(raw) == 65 && raw[0] == 0x04 {
		return raw, nil
	}
	return nil, fmt.Errorf("unsupported public key encoding for algorithm %s", algo)
}

func sec1Uncompressed(pub *ecdsa.PublicKey) []byte {
	out := make([]byte, 65)
	out[0] = 0x04
	pub.X.FillBytes(out[1:33])
	pub.Y.FillBytes(out[33:65])
	return out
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

	// ===== RM2-04P-WIRE: typed authorization gate BEFORE any irreversible
	// business side effect (the offline-lease INSERT is an irreversible deliverable).
	// The gateway-side business caller presents the signed RM2 SignedOperationEnvelope
	// (DK_OFFLINE_USE, digital-key domain); the actor is the presenting gateway; the
	// resource is the vehicle the lease binds. A missing/malformed/unsigned envelope
	// is BLOCKED (fail-closed), never a fabricated ALLOW; a DENY/FREEZE/BLOCKED fails
	// closed and no lease row is written. No Control/Eligibility/Capability/Trust/Risk
	// judgement is replicated here (AuthorityRuntime owns that).
	authRes, authErr := h.authorizeOperation(
		r.Context(),
		operationIDFromWire(keyGrantEnvelopeOpID(p.AuthorizationEnvelope)),
		authorization.ActionDKOfflineUse,
		p.GatewayID, p.VehicleID, "digital_key",
		p.AuthorizationEnvelope,
	)
	if authErr != nil {
		slog.Error("offline dk lease typed authorization error", "err", authErr.Error())
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"offline dk lease authorization unavailable", "DEPENDENCY_UNAVAILABLE", authErr.Error())
		return
	}
	if writeAuthorizationFailure(w, r, authRes) {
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

	// 4. Issuance-key snapshot (A+ decision RM2_08H_RM1_KEY_SNAPSHOT.md):
	// resolve the device operation key from the existing Identity/Binding
	// authority (gateway_identities), NOT from client-supplied public key.
	keyID, keyAlgo, keySnap, keyDigest, err := resolveIssuanceKeySnapshot(r.Context(), h.DB, p.DeviceID, p.DeviceKeyID)
	if err != nil {
		slog.Error("offline dk lease key snapshot error", "err", err.Error())
		response.ErrorDetail(w, r, http.StatusForbidden, "DENY",
			"device operation key could not be resolved from identity authority",
			"DEVICE_KEY_UNAVAILABLE", err.Error())
		return
	}

	_, err = h.DB.ExecContext(r.Context(), `
INSERT INTO offline_dk_leases
	(lease_id, device_id, vehicle_id, gateway_id, binding_digest,
	 authority_checkpoint_id, allowed_actions, validity_start, validity_end,
	 remaining_use_count, max_use_count, use_slot_counter,
	 capability_epoch_at_issue, trust_epoch_at_issue, status,
	 device_key_id, device_key_algorithm, device_public_key_snapshot, device_public_key_digest)
VALUES (?, ?, ?, ?, ?, UNHEX(?), ?, ?, ?, ?, ?, 0, ?, ?, 'ACTIVE', ?, ?, ?, ?)`,
		p.LeaseID, p.DeviceID, p.VehicleID, p.GatewayID, bindingDigest,
		strings.TrimPrefix(p.AuthorityCheckpointID, "0x"), string(actionsJSON),
		validityStart, validityEnd, p.MaxUseCount, p.MaxUseCount,
		p.CapabilityEpochAtIssue, p.TrustEpochAtIssue,
		keyID, keyAlgo, keySnap, keyDigest)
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
