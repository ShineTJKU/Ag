package handlers

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/domain/gateway"
	"aegisdrive/cloud-api-go/internal/domain/vehicle"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	"aegisdrive/cloud-api-go/internal/http/response"
	"aegisdrive/cloud-api-go/internal/infrastructure/crypto"
	"aegisdrive/cloud-api-go/internal/infrastructure/outbox"
	"aegisdrive/protocol"
)

func newEnrollmentToken() (string, string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	token := hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))
	return token, hex.EncodeToString(sum[:]), nil
}

// RegisterVehiclePayload is the request body for POST /api/v1/vehicles/register.
type RegisterVehiclePayload struct {
	VehicleID string `json:"vehicle_id"`
	VIN       string `json:"vin"`
	Model     string `json:"model"`
}

// RegisterVehicle registers a new vehicle in the system.
func (h *Handlers) RegisterVehicle(w http.ResponseWriter, r *http.Request) {
	var payload RegisterVehiclePayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	if payload.VehicleID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "vehicle_id is required")
		return
	}

	v := &vehicle.Vehicle{
		VehicleID: payload.VehicleID,
		Status:    "REGISTERED",
	}

	if payload.VIN != "" {
		v.VIN = &payload.VIN
	}
	if payload.Model != "" {
		v.Model = &payload.Model
	}

	_, err := h.DB.ExecContext(r.Context(), `
		INSERT INTO vehicles (vehicle_id, vin, model, status, risk_level, ota_status, created_at)
		VALUES (?, ?, ?, 'REGISTERED', 'LOW', 'IDLE', NOW())
	`, v.VehicleID, v.VIN, v.Model)
	if err != nil {
		response.Error(w, r, http.StatusConflict, "CONFLICT", "vehicle may already exist: "+err.Error())
		return
	}

	token, tokenHash, err := newEnrollmentToken()
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to generate enrollment token")
		return
	}
	expiresAt := time.Now().UTC().Add(24 * time.Hour)
	if _, err := h.DB.ExecContext(r.Context(), `
		INSERT INTO gateway_enrollment_tokens
			(vehicle_id, token_hash, code_hash, token_prefix, status, used, issued_at, expires_at, created_at)
		VALUES (?, ?, ?, ?, 'ACTIVE', 0, NOW(), ?, NOW())
	`, v.VehicleID, tokenHash, tokenHash, token[:12], expiresAt); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to persist enrollment token: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"vehicle":                        v,
		"enrollment_token_plaintext":     token,
		"enrollment_token_expires_at":    expiresAt.Format(time.RFC3339),
		"enrollment_token_returned_once": true,
		"chain_status":                   "NOT_SUBMITTED",
	})
}

// ListVehicles returns all registered vehicles.
func (h *Handlers) ListVehicles(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, vehicle_id, vin, model, owner, gateway_id, current_version, status, risk_level, ota_status, created_at, updated_at
		FROM vehicles ORDER BY created_at DESC
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query vehicles")
		return
	}
	defer rows.Close()

	var vehicles []*vehicle.Vehicle
	for rows.Next() {
		v := &vehicle.Vehicle{}
		if err := rows.Scan(&v.ID, &v.VehicleID, &v.VIN, &v.Model, &v.Owner, &v.GatewayID,
			&v.CurrentVersion, &v.Status, &v.RiskLevel, &v.OTAStatus, &v.CreatedAt, &v.UpdatedAt); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan vehicle")
			return
		}
		vehicles = append(vehicles, v)
	}

	if err := rows.Err(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to iterate vehicles")
		return
	}

	response.Success(w, r, vehicles)
}

// ListGateways returns all enrolled gateways.
func (h *Handlers) ListGateways(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, gateway_id, vehicle_id, ip_address, online_status, trust_status,
		       software_version, risk_level, last_seen_at, enrollment_token,
		       runtime_status, runtime_instance_id, status, created_at, updated_at
		FROM gateways ORDER BY created_at DESC
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query gateways")
		return
	}
	defer rows.Close()

	var gateways []*gateway.Gateway
	for rows.Next() {
		gw := &gateway.Gateway{}
		if err := rows.Scan(&gw.ID, &gw.GatewayID, &gw.VehicleID, &gw.IPAddress,
			&gw.OnlineStatus, &gw.TrustStatus, &gw.SoftwareVersion, &gw.RiskLevel,
			&gw.LastSeenAt, &gw.EnrollmentToken, &gw.RuntimeStatus, &gw.RuntimeInstanceID,
			&gw.Status, &gw.CreatedAt, &gw.UpdatedAt); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan gateway")
			return
		}
		gateways = append(gateways, gw)
	}

	if err := rows.Err(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to iterate gateways")
		return
	}

	response.Success(w, r, gateways)
}

// FleetTopology returns the fleet topology with vehicle and gateway counts.
func (h *Handlers) FleetTopology(w http.ResponseWriter, r *http.Request) {
	var vehicleCount int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM vehicles`).Scan(&vehicleCount)

	var gatewayCount int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM gateways`).Scan(&gatewayCount)

	var bindingCount int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM vehicle_gateway_bindings`).Scan(&bindingCount)

	response.Success(w, r, map[string]interface{}{
		"vehicles":        vehicleCount,
		"gateways":        gatewayCount,
		"active_bindings": bindingCount,
	})
}

// FleetLiveStatus returns the live status of vehicles and gateways.
func (h *Handlers) FleetLiveStatus(w http.ResponseWriter, r *http.Request) {
	vehicleRows, err := h.DB.QueryContext(r.Context(), `
		SELECT vehicle_id, status, vin, model FROM vehicles ORDER BY vehicle_id ASC
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query vehicles")
		return
	}
	defer vehicleRows.Close()

	var vehicles []map[string]interface{}
	for vehicleRows.Next() {
		var vid, status string
		var vin, model sql.NullString
		if err := vehicleRows.Scan(&vid, &status, &vin, &model); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan vehicle")
			return
		}
		v := map[string]interface{}{
			"vehicle_id": vid,
			"status":     status,
		}
		if vin.Valid {
			v["vin"] = vin.String
		}
		if model.Valid {
			v["model"] = model.String
		}
		vehicles = append(vehicles, v)
	}

	gatewayRows, err := h.DB.QueryContext(r.Context(), `
		SELECT gateway_id, status, last_seen_at FROM gateways ORDER BY gateway_id ASC
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query gateways")
		return
	}
	defer gatewayRows.Close()

	var gateways []map[string]interface{}
	for gatewayRows.Next() {
		var gid, status string
		var lastSeen sql.NullTime
		if err := gatewayRows.Scan(&gid, &status, &lastSeen); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan gateway")
			return
		}
		g := map[string]interface{}{
			"gateway_id": gid,
			"status":     status,
		}
		if lastSeen.Valid {
			g["last_heartbeat"] = lastSeen.Time.Format(time.RFC3339)
		}
		gateways = append(gateways, g)
	}

	response.Success(w, r, map[string]interface{}{
		"vehicles": vehicles,
		"gateways": gateways,
	})
}

// ListGatewayBindings returns all vehicle-gateway bindings.
func (h *Handlers) ListGatewayBindings(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, vehicle_id, gateway_id, bound_at
		FROM vehicle_gateway_bindings ORDER BY bound_at DESC
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query bindings")
		return
	}
	defer rows.Close()

	var bindings []gateway.VehicleGatewayBinding
	for rows.Next() {
		var b gateway.VehicleGatewayBinding
		if err := rows.Scan(&b.ID, &b.VehicleID, &b.GatewayID, &b.BoundAt); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan binding")
			return
		}
		bindings = append(bindings, b)
	}

	if err := rows.Err(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to iterate bindings")
		return
	}

	response.Success(w, r, bindings)
}

// EnrollGatewayPayload is the request body for POST /api/v1/gateways/enroll.
type EnrollGatewayPayload struct {
	EnrollmentToken            string `json:"enrollment_token"`
	GatewayID                  string `json:"gateway_id"`
	PublicKeyFingerprint       string `json:"public_key_fingerprint"`
	PublicKey                  string `json:"public_key,omitempty"`
	PublicKeyPEM               string `json:"public_key_pem,omitempty"`
	Nonce                      string `json:"nonce,omitempty"`
	ProofOfPossessionSignature string `json:"proof_of_possession_signature,omitempty"`
	SoftwareVersion            string `json:"software_version"`
}

// enrollProofOfPossessionFailed records a security audit entry for a failed
// proof-of-possession verification during gateway enrollment.
func enrollProofOfPossessionFailed(ctx context.Context, db *sql.DB, r *http.Request, gatewayID, reason string) {
	if db == nil {
		return
	}
	_, err := db.ExecContext(ctx, `
		INSERT INTO operator_audit_logs
			(action, status, actor_username, target_type, target_id, reason, request_ip, request_method, request_path, created_at)
		VALUES (?, 'FAILURE', ?, 'gateway', ?, ?, ?, ?, ?, ?)
	`, "gateway_enroll_proof_of_possession", gatewayID, gatewayID, reason, r.RemoteAddr, r.Method, r.URL.Path, time.Now().UTC())
	if err != nil {
		slog.Warn("enroll: failed to write proof-of-possession audit log",
			"error", err.Error(),
			"gateway_id", gatewayID,
		)
	}
}

// EnrollGateway registers a new gateway.
func (h *Handlers) EnrollGateway(w http.ResponseWriter, r *http.Request) {
	var payload EnrollGatewayPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	if payload.EnrollmentToken == "" || payload.GatewayID == "" || payload.PublicKeyFingerprint == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "enrollment_token, gateway_id and public_key_fingerprint are required")
		return
	}

	// public_key_pem is the preferred field name; fall back to public_key for
	// backward compatibility with existing gateway clients.
	identityPublicKey := payload.PublicKeyPEM
	if identityPublicKey == "" {
		identityPublicKey = payload.PublicKey
	}
	identityAlgorithm := "ECDH_P256"
	proofVerified := false
	if identityPublicKey == "" {
		// Fail closed: enrollment REQUIRES a real public key. The legacy
		// FINGERPRINT_ONLY fallback (storing a hash as the identity) made the
		// on-chain identity unverifiable and is no longer accepted.
		response.Error(w, r, http.StatusBadRequest, "PUBLIC_KEY_REQUIRED",
			"public_key or public_key_pem is required for enrollment")
		return
	}

	// Server-side public key normalization: parse the key, recompute the
	// fingerprint for its format, and reject any mismatch with the declared
	// fingerprint. The declared fingerprint is never trusted blindly.
	{
		_, computedFingerprint, _, normalizeErr := crypto.NormalizePublicKey(identityPublicKey)
		if normalizeErr != nil {
			response.Error(w, r, http.StatusBadRequest, "PUBLIC_KEY_INVALID",
				"public key is not a valid ECDSA P-256 key: "+normalizeErr.Error())
			return
		}
		if !crypto.FingerprintMatches(payload.PublicKeyFingerprint, computedFingerprint) {
			enrollProofOfPossessionFailed(r.Context(), h.DB, r, payload.GatewayID,
				"declared public_key_fingerprint does not match recomputed fingerprint")
			response.Error(w, r, http.StatusUnprocessableEntity, "FINGERPRINT_MISMATCH",
				"public_key_fingerprint does not match the supplied public key")
			return
		}
	}

	now := time.Now()
	tokenSum := sha256.Sum256([]byte(payload.EnrollmentToken))
	tokenHash := hex.EncodeToString(tokenSum[:])

	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to start enrollment transaction")
		return
	}
	defer tx.Rollback()

	var tokenID int64
	var vehicleID string
	var tokenStatus string
	var used sql.NullTime
	var revoked sql.NullTime
	var expiresAt time.Time
	err = tx.QueryRowContext(r.Context(), `
		SELECT id, vehicle_id, status, used_at, revoked_at, expires_at
		FROM gateway_enrollment_tokens
		WHERE token_hash = ? OR code_hash = ?
		FOR UPDATE
	`, tokenHash, tokenHash).Scan(&tokenID, &vehicleID, &tokenStatus, &used, &revoked, &expiresAt)
	if err != nil {
		if err == sql.ErrNoRows {
			response.Error(w, r, http.StatusUnauthorized, "TOKEN_INVALID", "enrollment token is invalid")
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query enrollment token")
		return
	}
	if revoked.Valid || tokenStatus == "REVOKED" {
		response.Error(w, r, http.StatusForbidden, "TOKEN_REVOKED", "enrollment token is revoked")
		return
	}
	if used.Valid || tokenStatus == "USED" {
		response.Error(w, r, http.StatusConflict, "TOKEN_ALREADY_USED", "enrollment token has already been used")
		return
	}
	if time.Now().After(expiresAt) {
		response.Error(w, r, http.StatusGone, "TOKEN_EXPIRED", "enrollment token is expired")
		return
	}

	// Proof-of-possession: when the gateway supplies a real P-256 public key
	// (i.e. not falling back to FINGERPRINT_ONLY), it MUST also supply a nonce
	// and an ECDSA signature proving it holds the corresponding private key.
	// The signing base is:
	//   vehicle_id|gateway_id|public_key_fingerprint|pairing_token|nonce
	// where pairing_token is the plaintext enrollment_token.
	if identityAlgorithm == "ECDH_P256" {
		if payload.Nonce == "" || payload.ProofOfPossessionSignature == "" {
			enrollProofOfPossessionFailed(r.Context(), h.DB, r, payload.GatewayID, "missing nonce or proof_of_possession_signature")
			response.Error(w, r, http.StatusBadRequest, "PROOF_OF_POSSESSION_REQUIRED", "nonce and proof_of_possession_signature are required when public_key is provided")
			return
		}
		// Fingerprint conflict check: the same public key must not already be
		// bound to another gateway in any non-revoked state (ACTIVE or
		// PENDING_CHAIN). Newly enrolled gateways start in PENDING_CHAIN
		// before chain confirmation, so checking only ACTIVE would let a
		// duplicate fingerprint slip through. This prevents a stolen key
		// from being re-enrolled against a different vehicle.
		var conflictCount int
		if err := tx.QueryRowContext(r.Context(), `
			SELECT COUNT(*)
			FROM gateway_identities
			WHERE public_key_pem = ?
			  AND gateway_id <> ?
			  AND key_status IN ('ACTIVE', 'PENDING_CHAIN')
		`, identityPublicKey, payload.GatewayID).Scan(&conflictCount); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to check public key conflict")
			return
		}
		if conflictCount > 0 {
			enrollProofOfPossessionFailed(r.Context(), h.DB, r, payload.GatewayID, "public key already bound to another gateway")
			response.Error(w, r, http.StatusConflict, "PUBLIC_KEY_CONFLICT", "public key is already bound to another gateway")
			return
		}
		// Also check by fingerprint to catch cases where the PEM encoding
		// differs but the underlying key is the same.
		var fingerprintConflict int
		if err := tx.QueryRowContext(r.Context(), `
			SELECT COUNT(*)
			FROM gateway_identities
			WHERE public_key_fingerprint = ?
			  AND gateway_id <> ?
			  AND key_status IN ('ACTIVE', 'PENDING_CHAIN')
		`, payload.PublicKeyFingerprint, payload.GatewayID).Scan(&fingerprintConflict); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to check fingerprint conflict")
			return
		}
		if fingerprintConflict > 0 {
			enrollProofOfPossessionFailed(r.Context(), h.DB, r, payload.GatewayID, "fingerprint already bound to another gateway")
			response.Error(w, r, http.StatusConflict, "FINGERPRINT_CONFLICT", "public_key_fingerprint is already bound to another gateway")
			return
		}
		if err := crypto.VerifyProofOfPossession(
			identityPublicKey,
			vehicleID,
			payload.GatewayID,
			payload.PublicKeyFingerprint,
			payload.EnrollmentToken,
			payload.Nonce,
			payload.ProofOfPossessionSignature,
		); err != nil {
			enrollProofOfPossessionFailed(r.Context(), h.DB, r, payload.GatewayID, err.Error())
			response.Error(w, r, http.StatusForbidden, "proof_of_possession_failed", "proof-of-possession signature verification failed")
			return
		}
		proofVerified = true
	}

	var existing int
	if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM gateways WHERE gateway_id = ?`, payload.GatewayID).Scan(&existing); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to check gateway conflict")
		return
	}
	if existing > 0 {
		response.Error(w, r, http.StatusConflict, "GATEWAY_ID_CONFLICT", "gateway_id already exists")
		return
	}
	// F-045 (API-FULL-CONTRACT-ACCEPTANCE-V1, vehicle-gateway-auth domain):
	// the conflict gate previously checked only the legacy statuses
	// ('ACTIVE','PENDING_RECEIPT') and missed the DEC-07 canonical namespace —
	// enrollment writes PENDING (up113) and the outbox worker settles it to
	// BOUND. A vehicle with a PENDING or BOUND binding could therefore enroll a
	// SECOND gateway. The gate now covers all active/in-progress canonical
	// states (BOUND/PENDING + legacy ACTIVE/PENDING_RECEIPT); REVOKED/FAILED/
	// UNKNOWN do not block re-enrollment.
	if err := tx.QueryRowContext(r.Context(), `
		SELECT COUNT(*) FROM vehicle_gateway_bindings
		WHERE vehicle_id = ? AND status IN ('BOUND', 'PENDING', 'ACTIVE', 'PENDING_RECEIPT')
	`, vehicleID).Scan(&existing); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to check active binding")
		return
	}
	if existing > 0 {
		response.Error(w, r, http.StatusConflict, "BINDING_ALREADY_ACTIVE", "vehicle already has an active or pending binding")
		return
	}

	// Check chain contract availability before proceeding.
	// Per runtime_status_contract.md + OWNER DEC-07: enrollment sets binding to
	// PENDING (the GatewayBindingState namespace no longer writes the legacy
	// PENDING_RECEIPT — up113 froze the enum to
	// UNBOUND/PENDING/BOUND/FAILED/REVOKED/UNKNOWN and the CHECK rejects
	// legacy values). Only the anchor/outbox worker may transition to BOUND
	// after a real on-chain receipt with tx_hash + block_number.
	var bindingStatus string
	bindingStatus = "PENDING"
	var bindTxHash *string
	var bindBlockNumber *int64

	var outboxID int64
	if h.ChainRegistry == nil {
		bindingStatus = "UNKNOWN"
	} else {
		// Async chain registration via the outbox worker. The worker re-checks
		// contract availability and FAILS CLOSED when the chain is unusable.
		// A fabricated tx hash is NEVER generated: ACTIVE is only reached after
		// a real eth_sendRawTransaction + successful receipt (writeback path).
		//
		// The outbox payload carries a stable identity reference so the worker
		// resolves the real public key from gateway_identities instead of
		// reusing the event payload hash as identity material.
		payloadHash := outbox.HashPayload(payload.GatewayID, "gateway", payload.PublicKeyFingerprint, "gateway:vehicle_binding")
		payloadJSON, _ := json.Marshal(map[string]interface{}{
			"entity_id":              payload.GatewayID,
			"entity_type":            "gateway",
			"key_id":                 payload.PublicKeyFingerprint,
			"public_key_fingerprint": payload.PublicKeyFingerprint,
			"public_key_algorithm":   identityAlgorithm,
			"identity_record_id":     0, // backfilled from the tx after INSERT
			"requested_at":           now.UTC().Format(time.RFC3339),
		})
		// Enqueue inside the enrollment transaction so a DB failure rolls back
		// the outbox row too (atomicity).
		var enqueueErr error
		outboxID, enqueueErr = outbox.NewWriter(h.DB).EnqueueWithPayloadTx(r.Context(), tx, outbox.SubjectGatewayIdentity, payload.GatewayID, payloadHash, string(payloadJSON))
		if enqueueErr != nil {
			// Non-fatal: enrollment continues, outbox retry will pick it up.
			bindingStatus = "PENDING"
		} else {
			bindingStatus = "PENDING"
		}
	}

	// BOUND is ONLY reached through the outbox writeback path after a real
	// chain receipt. Enrollment itself never sets BOUND and never fabricates
	// a tx hash.

	if _, err := tx.ExecContext(r.Context(), `
		UPDATE gateway_enrollment_tokens
		SET used = 1, used_at = ?, status = 'USED', gateway_id = ?
		WHERE id = ?
	`, now, payload.GatewayID, tokenID); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to consume enrollment token")
		return
	}
	trustStatus := "UNVERIFIED"
	if proofVerified {
		trustStatus = "VERIFIED"
	}
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO gateways
			(gateway_id, vehicle_id, status, online_status, trust_status, software_version, risk_level, created_at)
		VALUES (?, ?, ?, 'OFFLINE', ?, ?, 'LOW', ?)
	`, payload.GatewayID, vehicleID, bindingStatus, trustStatus, payload.SoftwareVersion, now); err != nil {
		response.Error(w, r, http.StatusConflict, "GATEWAY_ID_CONFLICT", "failed to create gateway: "+err.Error())
		return
	}
	// chainRegistrationStatus reflects whether chain registration is possible.
	chainRegistrationStatus := "PENDING_CHAIN_REGISTRATION"
	if bindingStatus == "CHAIN_UNAVAILABLE" {
		chainRegistrationStatus = "CHAIN_UNAVAILABLE"
	}
	// Explicitly set the up50 lifecycle columns — never rely on their ACTIVE
	// defaults: the identity must not look ACTIVE before the chain confirms.
	identityRes, err := tx.ExecContext(r.Context(), `
		INSERT INTO gateway_identities
			(gateway_id, public_key_pem, public_key_fingerprint, key_algorithm, key_status,
			 status, binding_status, trust_status, fingerprint, chain_registration_status,
			 created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, payload.GatewayID, identityPublicKey, payload.PublicKeyFingerprint, identityAlgorithm,
		bindingStatus, bindingStatus, bindingStatus, trustStatus, payload.PublicKeyFingerprint,
		chainRegistrationStatus, now, now)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create gateway identity")
		return
	}
	if identityRecordID, idErr := identityRes.LastInsertId(); idErr == nil && identityRecordID > 0 && outboxID > 0 {
		// Backfill the stable identity record reference into the outbox payload.
		_, _ = tx.ExecContext(r.Context(), `
			UPDATE governance_anchor_outbox
			SET payload_json = JSON_SET(payload_json, '$.identity_record_id', ?)
			WHERE id = ?
		`, identityRecordID, outboxID)
	}
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO vehicle_gateway_bindings
			(vehicle_id, gateway_id, status, bind_tx_hash, bind_block_number, bound_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, vehicleID, payload.GatewayID, bindingStatus, bindTxHash, bindBlockNumber, now, now, now); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create vehicle-gateway binding")
		return
	}
	// BINDING CARD-03: vehicles.status is the VehicleRegistrationState
	// dimension (REGISTERED/SUSPENDED/DECOMMISSIONED); enrollment must NOT
	// force it to ACTIVE. Binding finality is expressed by
	// vehicle_gateway_bindings.status (receipt-driven, outbox), never by the
	// vehicle inventory row. REGISTERED != BOUND != AVAILABLE != AUTHORIZED.
	if _, err := tx.ExecContext(r.Context(), `UPDATE vehicles SET gateway_id = ? WHERE vehicle_id = ?`, payload.GatewayID, vehicleID); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update vehicle binding")
		return
	}
	// Only promote the gateway to BOUND/ONLINE when the binding is ACTIVE
	// (real chain receipt). Otherwise keep the enrollment status.
	gwStatus := bindingStatus
	gwOnline := "OFFLINE"
	if bindingStatus == "ACTIVE" {
		gwStatus = "BOUND"
		gwOnline = "ONLINE"
	}
	if _, err := tx.ExecContext(r.Context(), `UPDATE gateways SET status = ?, trust_status = ?, online_status = ?, last_seen_at = ? WHERE gateway_id = ?`, gwStatus, trustStatus, gwOnline, now, payload.GatewayID); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update gateway status")
		return
	}
	if err := tx.Commit(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to commit enrollment")
		return
	}

	response.Success(w, r, map[string]interface{}{
		"gateway_id":             payload.GatewayID,
		"vehicle_id":             vehicleID,
		"public_key_fingerprint": payload.PublicKeyFingerprint,
		"public_key":             identityPublicKey,
		"key_algorithm":          identityAlgorithm,
		"binding_status":         bindingStatus,
		"bind_tx_hash":           bindTxHash,
		"bind_block_number":      bindBlockNumber,
		"enrolled_at":            now.Format(time.RFC3339),
		"chain_status":           "PENDING_CHAIN",
		"proof_of_possession":    proofVerified,
		"trust_status":           trustStatus,
	})
}

// GatewayHeartbeatPayload is the request body for POST /api/v1/gateways/heartbeat.
type GatewayHeartbeatPayload struct {
	GatewayID            string `json:"gateway_id"`
	VehicleID            string `json:"vehicle_id,omitempty"`
	RuntimeInstanceID    string `json:"runtime_instance_id,omitempty"`
	PublicKey            string `json:"public_key,omitempty"`
	PublicKeyFingerprint string `json:"public_key_fingerprint,omitempty"`
}

// GatewayHeartbeat records a heartbeat from a gateway.
func (h *Handlers) GatewayHeartbeat(w http.ResponseWriter, r *http.Request) {
	var payload GatewayHeartbeatPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	// Authentication: heartbeat MUST come from a verified gateway identity,
	// and the payload gateway_id MUST match the authenticated identity. The
	// heartbeat endpoint is NOT a key-rotation surface — public key updates
	// must go through the dedicated enrollment/key-rotation flow.
	verified, ok := middleware.VerifiedGatewayFromContext(r.Context())
	if !ok {
		response.Error(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "gateway signature required")
		return
	}
	if payload.GatewayID != verified.GatewayID {
		response.Error(w, r, http.StatusForbidden, "GATEWAY_ID_MISMATCH", "payload gateway_id does not match authenticated gateway identity")
		return
	}
	// Vehicle ID check: if the heartbeat carries a vehicle_id, it MUST match
	// the authenticated gateway identity's vehicle_id. This blocks a gateway
	// from heartbeating under a different vehicle context.
	if payload.VehicleID != "" && payload.VehicleID != verified.VehicleID {
		response.Error(w, r, http.StatusForbidden, "VEHICLE_ID_MISMATCH", "payload vehicle_id does not match authenticated gateway identity")
		return
	}

	if payload.GatewayID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "gateway_id is required")
		return
	}

	now := time.Now()
	if payload.RuntimeInstanceID != "" {
		_, err := h.DB.ExecContext(r.Context(), `
			UPDATE gateways SET last_seen_at = ?, runtime_instance_id = ?, online_status = 'ONLINE' WHERE gateway_id = ?
		`, now, payload.RuntimeInstanceID, payload.GatewayID)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update heartbeat")
			return
		}
	} else {
		_, err := h.DB.ExecContext(r.Context(), `
			UPDATE gateways SET last_seen_at = ?, online_status = 'ONLINE' WHERE gateway_id = ?
		`, now, payload.GatewayID)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update heartbeat")
			return
		}
	}

	response.Success(w, r, map[string]interface{}{
		"gateway_id": payload.GatewayID,
		"heartbeat":  now.Format(time.RFC3339),
	})
}

// GetGatewayRuntime returns the runtime state for a gateway.
func (h *Handlers) GetGatewayRuntime(w http.ResponseWriter, r *http.Request) {
	gatewayID := chi.URLParam(r, "gateway_id")
	if gatewayID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "gateway_id is required")
		return
	}

	var state gateway.GatewayRuntimeState
	err := h.DB.QueryRowContext(r.Context(), `
		SELECT id, gateway_id, active_slot, encryption_mode, ota_version, updated_at
		FROM gateway_runtime_states WHERE gateway_id = ?
	`, gatewayID).Scan(&state.ID, &state.GatewayID, &state.ActiveSlot, &state.EncryptionMode, &state.OTAVersion, &state.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "gateway runtime state not found")
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query runtime state")
		return
	}

	response.Success(w, r, &state)
}

// GetGatewayProfile returns the Cloud-authoritative binding profile for a gateway.
func (h *Handlers) GetGatewayProfile(w http.ResponseWriter, r *http.Request) {
	gatewayID := chi.URLParam(r, "gateway_id")
	if gatewayID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "gateway_id is required")
		return
	}

	// FIX-V292-SEC-01 / NEW-GAP-D: proof-of-possession gate for the profile read.
	// A caller is authorized to receive the FULL profile (including active OTA
	// grants and active DIGITAL_KEY authorizations) ONLY when the
	// OptionalGatewaySignature middleware verified a valid X-Aegis-* request
	// signature whose binding gateway_id matches the requested gateway_id. An
	// unauthenticated caller - or a caller whose verified gateway is a different
	// gateway - receives only minimal non-sensitive metadata with active_grants
	// stripped (IDOR-style unauth enumeration of the authorization surface closed).
	var vehicleID string
	verified, _ := middleware.VerifiedGatewayFromContext(r.Context())
	profileAuthorized := verified.GatewayID != "" && verified.GatewayID == gatewayID
	var publicKey sql.NullString
	var keyAlgorithm sql.NullString
	var softwareVersion sql.NullString
	var gatewayStatus string
	var keyStatus string
	err := h.DB.QueryRowContext(r.Context(), `
		SELECT COALESCE(g.vehicle_id, ''), COALESCE(gi.public_key_pem, ''), COALESCE(gi.key_algorithm, ''), COALESCE(g.software_version, ''), COALESCE(g.status, ''), COALESCE(gi.key_status, '')
		FROM gateways g
		LEFT JOIN gateway_identities gi ON gi.gateway_id = g.gateway_id
		WHERE g.gateway_id = ?
	`, gatewayID).Scan(&vehicleID, &publicKey, &keyAlgorithm, &softwareVersion, &gatewayStatus, &keyStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			response.Error(w, r, http.StatusNotFound, "GATEWAY_NOT_FOUND", "gateway not found")
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query gateway profile")
		return
	}

	var bindingStatus string
	var bindTxHash sql.NullString
	var bindBlockNumber sql.NullInt64
	err = h.DB.QueryRowContext(r.Context(), `
		SELECT COALESCE(status, 'UNBOUND'), bind_tx_hash, bind_block_number
		FROM vehicle_gateway_bindings
		WHERE gateway_id = ?
		ORDER BY updated_at DESC, bound_at DESC LIMIT 1
	`, gatewayID).Scan(&bindingStatus, &bindTxHash, &bindBlockNumber)
	if err != nil && err != sql.ErrNoRows {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query gateway binding")
		return
	}
	if err == sql.ErrNoRows {
		bindingStatus = "UNBOUND"
	}
	if gatewayStatus == "REVOKED" || gatewayStatus == "revoked" {
		bindingStatus = "REVOKED"
	}

	// Query active authorizations for this gateway's vehicle
	var authStatus string = "NONE"
	grants := []map[string]interface{}{}
	if profileAuthorized && vehicleID != "" {
		var vehicleModel sql.NullString
		_ = h.DB.QueryRowContext(r.Context(), `
			SELECT model FROM vehicles WHERE vehicle_id = ?
		`, vehicleID).Scan(&vehicleModel)

		gRows, gErr := h.DB.QueryContext(r.Context(), `
			SELECT key_grant_id, release_id, scope_type, scope_value, campaign_id, status, revoked, expires_at, created_at
			FROM ota_key_grants
			WHERE status = 'active'
			  AND revoked = 0
			  AND scope_type IN ('vehicle', 'campaign', 'model')
			  AND (
				(scope_type = 'vehicle' AND scope_value = ?)
				OR (scope_type = 'model' AND scope_value = ?)
				OR (scope_type = 'campaign' AND EXISTS (
					SELECT 1
					FROM ota_campaigns c
					JOIN firmware_releases r ON r.release_id = c.release_id
					WHERE c.campaign_id = ota_key_grants.campaign_id
					  AND c.status IN ('CREATED', 'STARTED', 'PAUSED')
					  AND (COALESCE(r.target_vehicle, '') = '' OR r.target_vehicle = ?)
					  AND (COALESCE(r.target_model, '') = '' OR r.target_model = ?)
				))
			  )
			ORDER BY created_at DESC
		`, vehicleID, vehicleModel.String, vehicleID, vehicleModel.String)
		if gErr == nil {
			defer gRows.Close()
			for gRows.Next() {
				var grantID, firmwareID, scopeType, gStatus string
				var scopeValue, campaignID sql.NullString
				var revoked int
				var expiresAt sql.NullTime
				var createdAt time.Time
				if err := gRows.Scan(&grantID, &firmwareID, &scopeType, &scopeValue, &campaignID, &gStatus, &revoked, &expiresAt, &createdAt); err != nil {
					continue
				}
				grant := map[string]interface{}{
					"grant_id":   grantID,
					"domain":     "ota_access",
					"type":       "OTA_INSTALL",
					"release_id": firmwareID,
					"scope_type": scopeType,
					"status":     gStatus,
					"revoked":    revoked == 1,
					"granted_at": createdAt,
				}
				if scopeValue.Valid {
					grant["scope_value"] = scopeValue.String
				}
				if campaignID.Valid {
					grant["campaign_id"] = campaignID.String
				}
				if expiresAt.Valid {
					grant["expires_at"] = expiresAt.Time.Format(time.RFC3339)
				}
				grants = append(grants, grant)
			}
		}
	}

	if !profileAuthorized {
		// Do not reveal whether binding/keys are ACTIVE to an unauthenticated or
		// non-owning caller; they only learn that authorization material requires
		// a valid proof-of-possession for this gateway.
		authStatus = "AUTH_REQUIRED"
	} else if len(grants) > 0 {
		authStatus = "ACTIVE"
	} else if bindingStatus == "ACTIVE" && keyStatus == "ACTIVE" {
		authStatus = "BOUND_NO_GRANTS"
	}

	// P0-3 / AUD-05/06/07 (Digital Key legacy exit): Append
	// server-authoritative Digital Key authorizations from
	// digital_key_authorizations. The Gateway digital-key/request handler MUST
	// NOT trust client-reported authorization fields; it consumes these grants
	// via the gateway profile snapshot instead. Only ACTIVE, non-revoked,
	// non-expired rows are emitted — the WHERE clause filters out:
	//   - revoked authorizations (revoked = 0)  → REVOKED rows excluded
	//   - expired authorizations (valid_until > NOW() or NULL)
	//   - non-ACTIVE lifecycle states (status = 'ACTIVE')
	// so revoked / expired authorizations never appear in active_grants.
	// The legacy ota_key_grants table is NOT a data source for DIGITAL_KEY
	// grants; only the OTA_INSTALL grants above still read ota_key_grants.
	if profileAuthorized && vehicleID != "" {
		dkRows, dkErr := h.DB.QueryContext(r.Context(), `
			SELECT authorization_id, key_id, COALESCE(subject_id, ''), vehicle_id, COALESCE(gateway_id, ''),
			       status, scopes, valid_from, valid_until, revoked, revoked_at, revoked_reason
			FROM digital_key_authorizations
			WHERE vehicle_id = ?
			  AND status = 'ACTIVE'
			  AND revoked = 0
			  AND (valid_until IS NULL OR valid_until > NOW())
			ORDER BY created_at DESC
		`, vehicleID)
		if dkErr == nil {
			for dkRows.Next() {
				var authID, keyID, subjectID, dkVehicle, dkGateway, dkStatus, dkScopes string
				var validFrom, validUntil sql.NullTime
				var revokedInt int
				var revokedAt sql.NullTime
				var revokedReason sql.NullString
				if err := dkRows.Scan(&authID, &keyID, &subjectID, &dkVehicle, &dkGateway, &dkStatus, &dkScopes, &validFrom, &validUntil, &revokedInt, &revokedAt, &revokedReason); err != nil {
					continue
				}
				if h.dkLeaseSuppressesGrant(r.Context(), subjectID, keyID) {
					continue
				}
				actions := []string{}
				for _, s := range strings.Split(dkScopes, ",") {
					s = strings.TrimSpace(s)
					if s != "" {
						actions = append(actions, s)
					}
				}
				grant := map[string]interface{}{
					"grant_id":         keyID,
					"authorization_id": authID,
					"domain":           "digital_key",
					"type":             "DIGITAL_KEY",
					"key_id":           keyID,
					"subject_id":       subjectID,
					"vehicle_id":       dkVehicle,
					"gateway_id":       dkGateway,
					"status":           dkStatus,
					"revoked":          revokedInt == 1,
					"actions":          actions,
					"scopes":           actions,
					"chain_confirmed":  "UNKNOWN",
					"chain_confirmed_reason": "no on-chain finality proof for this grant (BINDING CARD-12)",
					"cloud_sourced":    true,
				}
				if validUntil.Valid {
					grant["valid_until_epoch"] = validUntil.Time.Unix()
					grant["expires_at"] = validUntil.Time.Format(time.RFC3339)
				} else {
					// BINDING CARD-12: valid_until = NULL stays NULL/UNKNOWN;
					// never fabricated now()+30d.
					grant["valid_until_epoch"] = nil
					grant["expires_at"] = nil
				}
				if validFrom.Valid {
					grant["valid_from_epoch"] = validFrom.Time.Unix()
				}
				grants = append(grants, grant)
			}
			dkRows.Close()
		}
		if len(grants) > 0 {
			authStatus = "ACTIVE"
		}
	}

	resp := map[string]interface{}{
		"profile_version":          "p0-profile-v1",
		"gateway_id":               gatewayID,
		"vehicle_id":               vehicleID,
		"public_key":               publicKey.String,
		"public_key_fingerprint":   fingerprintFromIdentityValue(publicKey.String),
		"key_algorithm":            keyAlgorithm.String,
		"software_version":         softwareVersion.String,
		"authorization_status":     authStatus,
		"active_grants":            grants,
		"last_profile_sync_source": "cloud",
	}
	// FIX-V292-SEC-02 / GAP-1: only a caller that presented a valid
	// proof-of-possession for this gateway receives binding/identity lifecycle
	// state and the on-chain bind transaction metadata. An unauthenticated or
	// non-owning caller must never be able to distinguish ACTIVE from any other
	// binding/identity lifecycle state (aligns the response with the "does not
	// expose whether binding/keys are ACTIVE" claim; the EC public key, its
	// fingerprint, key algorithm and vehicle_id are public metadata and remain
	// present for every caller).
	if profileAuthorized {
		resp["binding_status"] = bindingStatus
		resp["identity_status"] = keyStatus
		resp["key_identity_status"] = keyStatus
		resp["bind_tx_hash"] = nullableString(bindTxHash)
		resp["bind_block_number"] = nullableInt64(bindBlockNumber)
	}
	response.Success(w, r, resp)
}

func nullableString(value sql.NullString) interface{} {
	if value.Valid {
		return value.String
	}
	return nil
}

// fingerprintFromIdentityValue derives a public_key_fingerprint from the value
// stored in gateway_identities.public_key_pem.
//
// The DB column is historically named "public_key_pem" but in production the
// C++ Gateway stores its AEGIS-ECDH-P256 SEC1 base64 string here. This helper
// routes each shape through the shared protocol library so we do not maintain
// a parallel sha256 implementation:
//
//  1. Empty string -> empty.
//  2. 64-char hex string -> LEGACY pass-through. Some rows store a previously
//     computed fingerprint (pre-Protocol Contract v1). We surface it verbatim
//     so the profile response stays backward compatible. New enrollments MUST
//     NOT rely on this path; they always write the fingerprint computed by the
//     Gateway via protocol.FingerprintFromAegisString.
//  3. "AEGIS-ECDH-P256:<base64>" -> protocol.FingerprintFromAegisString (the
//     canonical legacy algorithm SHA256_AEGIS_ECDH_P256_SEC1).
//  4. PEM PUBLIC KEY block -> protocol.FingerprintFromPEM (canonical v1
//     algorithm SHA256_SPKI_DER).
//
// This function is ONLY used for the gateway profile read path. Enrollment
// (handleEnrollGateway) writes payload.PublicKeyFingerprint supplied by the
// Gateway and never calls this helper.
func fingerprintFromIdentityValue(value string) string {
	if value == "" {
		return ""
	}
	// LEGACY: 64-char hex fingerprint pass-through for pre-v1 rows.
	if len(value) == 64 {
		if _, err := hex.DecodeString(value); err == nil {
			return value
		}
	}
	// Canonical legacy algorithm: SHA256_AEGIS_ECDH_P256_SEC1.
	if strings.HasPrefix(value, protocol.GatewayPublicKeyPrefix) {
		return protocol.FingerprintFromAegisString(value)
	}
	// Canonical v1 algorithm: SHA256_SPKI_DER over the PEM DER bytes.
	if strings.HasPrefix(value, "-----BEGIN") {
		if fp, err := protocol.FingerprintFromPEM([]byte(value)); err == nil {
			return fp
		}
	}
	// Unknown shape: fall back to protocol.FingerprintFromAegisString which
	// is the same sha256_hex(value) behaviour the C++ Gateway uses for any
	// public_key string. This keeps the read path total for rows that were
	// written before the shape rules were enforced.
	return protocol.FingerprintFromAegisString(value)
}

func nullableInt64(value sql.NullInt64) interface{} {
	if value.Valid {
		return value.Int64
	}
	return nil
}

