package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"aegisdrive/cloud-api-go/internal/application/operatoraudit"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	"aegisdrive/cloud-api-go/internal/http/response"
	"aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

// AuditLogEntry represents an operator audit log entry from the database.
type AuditLogEntry struct {
	ID            int64     `json:"id"`
	Action        string    `json:"action"`
	Status        string    `json:"status"`
	ActorID       *int64    `json:"actor_id,omitempty"`
	ActorUsername string    `json:"actor_username"`
	TargetType    string    `json:"target_type"`
	TargetID      string    `json:"target_id"`
	Reason        *string   `json:"reason,omitempty"`
	RequestIP     *string   `json:"request_ip,omitempty"`
	RequestMethod *string   `json:"request_method,omitempty"`
	RequestPath   *string   `json:"request_path,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// ListAuditLogs returns operator audit logs.
func (h *Handlers) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, COALESCE(action,'') AS action, COALESCE(status,'') AS status,
		       actor_id, COALESCE(actor_username,'') AS actor_username,
		       COALESCE(target_type,'') AS target_type, COALESCE(target_id,'') AS target_id,
		       reason, request_ip, request_method, request_path, created_at
		FROM operator_audit_logs ORDER BY created_at DESC LIMIT 500
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query audit logs")
		return
	}
	defer rows.Close()

	var logs []AuditLogEntry
	for rows.Next() {
		var l AuditLogEntry
		if err := rows.Scan(&l.ID, &l.Action, &l.Status, &l.ActorID, &l.ActorUsername,
			&l.TargetType, &l.TargetID, &l.Reason, &l.RequestIP, &l.RequestMethod,
			&l.RequestPath, &l.CreatedAt); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan audit log")
			return
		}
		logs = append(logs, l)
	}

	if err := rows.Err(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to iterate audit logs")
		return
	}

	response.Success(w, r, logs)
}

// CreateAuditLog accepts a gateway-reported audit log entry and writes it to
// operator_audit_logs. This is the POST counterpart to ListAuditLogs (GET).
// Gateway-side callers (e.g. OTA runtime post_audit) use this endpoint to
// report governance-relevant events with GatewaySignature authentication.
//
// Actor attribution: the actor_username is taken from the verified JWT
// claims (middleware.GetClaims) when present, and the payload.ActorID is
// overridden accordingly. The client-supplied actor_id is NOT trusted as an
// attribution source — a compromised client could otherwise forge audit
// entries under another operator's identity.
func (h *Handlers) CreateAuditLog(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		ActorType  string `json:"actor_type"`
		ActorID    string `json:"actor_id"`
		Action     string `json:"action"`
		TargetType string `json:"target_type"`
		TargetID   string `json:"target_id"`
		Result     string `json:"result"`
		Reason     string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if payload.Action == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "action is required")
		return
	}

	// Actor attribution from the verified JWT context. We do NOT trust the
	// client-supplied payload.ActorID — it is overwritten with the JWT
	// username so attribution reflects the authenticated caller.
	claims := middleware.GetClaims(r.Context())
	actorUsername := ""
	if claims != nil {
		actorUsername = claims.Username
	}
	if actorUsername == "" {
		// Fall back to payload.ActorID only when no JWT context is present
		// (e.g. gateway-signed requests without an operator JWT). The
		// GatewaySignature middleware is the auth boundary in that path.
		actorUsername = payload.ActorID
	}
	if actorUsername == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "actor_id is required (no authenticated identity)")
		return
	}

	status := "SUCCESS"
	if payload.Result != "" && payload.Result != "SUCCESS" {
		status = "FAILURE"
	}
	now := time.Now().UTC()

	_, err := h.DB.ExecContext(r.Context(), `
		INSERT INTO operator_audit_logs
			(action, status, actor_username, target_type, target_id, reason, request_ip, request_method, request_path, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, payload.Action, status, actorUsername, payload.TargetType, payload.TargetID, payload.Reason, r.RemoteAddr, r.Method, r.URL.Path, now)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to write audit log: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"written":        true,
		"action":         payload.Action,
		"status":         status,
		"actor_username": actorUsername,
	})
}

// RegisterEntity registers a new governance entity (vehicle or gateway).
// After writing to MySQL, it also registers the entity on-chain via
// EntityIdentityRegistry.registerEntity().
func (h *Handlers) RegisterEntity(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		EntityType string `json:"entity_type"`
		EntityID   string `json:"entity_id"`
		PublicKey  string `json:"public_key"`
		Details    string `json:"details"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	if payload.EntityType == "" || payload.EntityID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "entity_type and entity_id are required")
		return
	}

	now := time.Now()

	// Same-transaction audit (PRE-CPDL-AUDIT-04): the entity INSERT and its
	// REQUESTED audit row commit atomically; the chain outcome is then
	// transitioned to SUCCEEDED/FAILED via MarkChainResult.
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to begin tx: "+err.Error())
		return
	}
	defer func() { _ = tx.Rollback() }()

	switch payload.EntityType {
	case "vehicle":
		_, err := tx.ExecContext(r.Context(), `
			INSERT INTO vehicles (vehicle_id, status, registered_at, created_at)
			VALUES (?, 'WAITING_GATEWAY', ?, NOW())
		`, payload.EntityID, now)
		if err != nil {
			response.Error(w, r, http.StatusConflict, "CONFLICT", "vehicle may already exist: "+err.Error())
			return
		}
	case "gateway":
		_, err := tx.ExecContext(r.Context(), `
			INSERT INTO gateways (gateway_id, status, enrolled_at, created_at)
			VALUES (?, 'PENDING_CHAIN', ?, NOW())
		`, payload.EntityID, now)
		if err != nil {
			response.Error(w, r, http.StatusConflict, "CONFLICT", "gateway may already exist: "+err.Error())
			return
		}
	default:
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "entity_type must be 'vehicle' or 'gateway'")
		return
	}

	// Write audit log (REQUESTED; chain outcome appended below).
	auditRowID, aErr := operatoraudit.NewWriter(h.DB).RecordChainInTx(r.Context(), tx, operatoraudit.AuditEntry{
		Action:      "entity.registered",
		TargetType:  payload.EntityType,
		TargetID:    payload.EntityID,
		RequestPath: "/api/v1/governance/register",
	}, operatorAuditPrincipal(r))
	if aErr != nil {
		slog.Error("operator audit failed in entity register tx",
			"entity_id", payload.EntityID, "error", aErr.Error())
		response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
			"entity not registered because its audit record failed: "+aErr.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to commit: "+err.Error())
		return
	}

	// --- On-chain registration via EntityIdentityRegistry ---
	// Check contract availability first; return 503 if missing.
	onChainStatus := "skipped"
	var txHash string
	if h.ChainRegistry != nil {
		verifyCtx, verifyCancel := context.WithTimeout(r.Context(), 5*time.Second)
		contractResults := h.ChainRegistry.VerifyContracts(verifyCtx)
		verifyCancel()

		allMissing := len(contractResults) > 0
		anyDeployed := false
		for _, ok := range contractResults {
			if ok {
				anyDeployed = true
			}
		}
		if allMissing && !anyDeployed {
			_ = operatoraudit.NewWriter(h.DB).MarkChainResult(r.Context(), auditRowID, "FAILED",
				" on_chain=chain_contracts_unavailable")
			response.Error(w, r, http.StatusServiceUnavailable, "CHAIN_CONTRACT_UNAVAILABLE",
				"no governance contracts deployed on chain")
			return
		}

		// Normalize the public key so governance registration uses the same
		// verifiable semantics as enrollment: fingerprint (64 lowercase hex,
		// NO 0x prefix — the contract requires exactly 64 chars) as
		// publicKeyHash and the canonical SPKI PEM as publicKeyPem.
		var pubKeyHashHex, pubKeyPem string
		if payload.PublicKey == "" {
			onChainStatus = "skipped"
			slog.Warn("governance: on-chain registration skipped (no public key)", "entity_id", payload.EntityID)
		} else {
			_, computedFP, pemSPKI, normErr := crypto.NormalizePublicKey(payload.PublicKey)
			if normErr != nil {
				slog.Warn("governance: on-chain registerEntity failed (public key invalid)", "entity_id", payload.EntityID, "error", normErr)
				onChainStatus = "failed"
			} else {
				pubKeyHashHex = computedFP
				pubKeyPem = pemSPKI

				permissions := "ota,vehicle"
				if payload.EntityType == "gateway" {
					permissions = "ota,governance,anchor"
				}

				receipt, err := h.ChainRegistry.RegisterEntity(
					r.Context(),
					payload.EntityID,
					payload.EntityType,
					pubKeyHashHex,
					pubKeyPem,
					permissions,
					now.Unix(),
					now.AddDate(1, 0, 0).Unix(),
					50, // default trust score
					1,  // initial key version
				)
				if err != nil {
					slog.Warn("governance: on-chain registerEntity failed", "entity_id", payload.EntityID, "error", err)
					onChainStatus = "failed"
				} else if receipt.Status == "0x0" {
					slog.Warn("governance: on-chain registerEntity reverted", "entity_id", payload.EntityID, "tx", receipt.Hash)
					onChainStatus = "reverted"
				} else {
					onChainStatus = "anchored"
					txHash = receipt.Hash
					slog.Info("governance: entity registered on-chain", "entity_id", payload.EntityID, "tx", txHash, "block", receipt.BlockNumber)
				}
			}
		}
	}

	// Transition the audit row REQUESTED -> SUCCEEDED/FAILED with the chain
	// outcome. The REQUESTED row was committed with the mutation, so the trail
	// is never lost even if this update fails (it is logged loudly).
	chainSuffix := " on_chain=" + onChainStatus
	if txHash != "" {
		chainSuffix += " tx=" + txHash
	}
	if onChainStatus == "anchored" {
		_ = operatoraudit.NewWriter(h.DB).MarkChainResult(r.Context(), auditRowID, "SUCCEEDED", chainSuffix)
	} else {
		_ = operatoraudit.NewWriter(h.DB).MarkChainResult(r.Context(), auditRowID, "FAILED", chainSuffix)
	}

	response.Success(w, r, map[string]interface{}{
		"entity_type":     payload.EntityType,
		"entity_id":       payload.EntityID,
		"status":          "registered",
		"on_chain_status": onChainStatus,
		"tx_hash":         txHash,
	})
}

// RevokeEntity revokes a governance entity by ID.
// After updating MySQL, it also revokes the entity on-chain via
// EntityIdentityRegistry.revokeEntity().
func (h *Handlers) RevokeEntity(w http.ResponseWriter, r *http.Request) {
	entityID := chi.URLParam(r, "id")
	if entityID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "entity id is required")
		return
	}

	var body struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.Reason == "" {
		body.Reason = "manual revocation"
	}

	// PRE-CPDL-OPTHREAD-06: the governance revoke enters the operation ledger.
	govOpID := ""
	if h.OperationSvc != nil {
		govOpID = uuid.NewString()
		if err := h.OperationSvc.Create(r.Context(), h.DB, govOpID, "GOV_REVOKE_ENTITY", entityID); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "OPERATION_LEDGER_FAILED", "operation ledger unavailable: "+err.Error())
			return
		}
	}

	// Same-transaction audit (PRE-CPDL-AUDIT-04): the revoke UPDATE and its
	// REQUESTED audit row commit atomically; the chain outcome is then
	// transitioned to SUCCEEDED/FAILED via MarkChainResult.
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to begin tx: "+err.Error())
		return
	}
	defer func() { _ = tx.Rollback() }()

	// OWNER DEC-06: RevokeEntity MUST NOT decommission the vehicle.
	// VehicleRegistrationState (REGISTERED/SUSPENDED/DECOMMISSIONED) is an
	// independent dimension — REGISTERED != REVOKED. Only an explicit
	// DecommissionVehicle action moves REGISTERED/SUSPENDED → DECOMMISSIONED.
	// This revoke affects the governance dimensions only:
	//   - vehicle entity → its GatewayBindingState rows → REVOKED
	//   - gateway entity → gateways.status → REVOKED
	// GovernanceSubjectStatus.REVOKED → EffectiveAuthority DENY/BLOCKED (via
	// the binding/gateway revocation the authority gate consumes).
	var vehExists, gwExists int
	_ = tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM vehicles WHERE vehicle_id = ?`, entityID).Scan(&vehExists)
	_ = tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM gateways WHERE gateway_id = ?`, entityID).Scan(&gwExists)
	if vehExists == 0 && gwExists == 0 {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "entity not found")
		return
	}

	if vehExists > 0 {
		result, err := tx.ExecContext(r.Context(), `
			UPDATE vehicle_gateway_bindings SET status = 'REVOKED', revoked_at = NOW(), updated_at = NOW()
			WHERE vehicle_id = ? AND status NOT IN ('REVOKED')
		`, entityID)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to revoke vehicle bindings: "+err.Error())
			return
		}
		if _, raErr := result.RowsAffected(); raErr != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to read revoke result: "+raErr.Error())
			return
		}
	} else {
		result, err := tx.ExecContext(r.Context(), `
			UPDATE gateways SET status = 'REVOKED' WHERE gateway_id = ? AND status != 'REVOKED'
		`, entityID)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to revoke gateway: "+err.Error())
			return
		}
		if _, raErr := result.RowsAffected(); raErr != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to read revoke result: "+raErr.Error())
			return
		}
	}

	// Write audit log (REQUESTED; chain outcome appended below).
	auditRowID, aErr := operatoraudit.NewWriter(h.DB).RecordChainInTx(r.Context(), tx, operatoraudit.AuditEntry{
		Action:      "entity.revoked",
		TargetType:  "entity",
		TargetID:    entityID,
		Reason:      body.Reason,
		RequestPath: "/api/v1/governance/revoke",
	}, operatorAuditPrincipal(r))
	if aErr != nil {
		slog.Error("operator audit failed in entity revoke tx",
			"entity_id", entityID, "error", aErr.Error())
		response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
			"entity not revoked because its audit record failed: "+aErr.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to commit: "+err.Error())
		return
	}

	// --- On-chain revocation via EntityIdentityRegistry ---
	onChainStatus := "skipped"
	var txHash string
	if h.ChainRegistry != nil {
		receipt, err := h.ChainRegistry.RevokeEntity(r.Context(), entityID, body.Reason)
		if err != nil {
			slog.Warn("governance: on-chain revokeEntity failed", "entity_id", entityID, "error", err)
			onChainStatus = "failed"
		} else if receipt.Status == "0x0" {
			slog.Warn("governance: on-chain revokeEntity reverted", "entity_id", entityID, "tx", receipt.Hash)
			onChainStatus = "reverted"
		} else {
			onChainStatus = "anchored"
			txHash = receipt.Hash
			slog.Info("governance: entity revoked on-chain", "entity_id", entityID, "tx", txHash)
		}
	}

	chainSuffix := " on_chain=" + onChainStatus
	if txHash != "" {
		chainSuffix += " tx=" + txHash
	}
	if onChainStatus == "anchored" {
		_ = operatoraudit.NewWriter(h.DB).MarkChainResult(r.Context(), auditRowID, "SUCCEEDED", chainSuffix)
	} else {
		_ = operatoraudit.NewWriter(h.DB).MarkChainResult(r.Context(), auditRowID, "FAILED", chainSuffix)
	}

	response.Success(w, r, map[string]interface{}{
		"entity_id":       entityID,
		"status":          "revoked",
		"on_chain_status": onChainStatus,
		"tx_hash":         txHash,
	})
}

// RevokeAuthorization revokes an authorization by ID (binding or token).
// After updating MySQL, it also submits a chain revocation anchor.
func (h *Handlers) RevokeAuthorization(w http.ResponseWriter, r *http.Request) {
	authID := chi.URLParam(r, "id")
	if authID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "authorization id is required")
		return
	}

	// Parse authorization ID as numeric binding ID.
	var bindingID int64
	_, parseErr := fmt.Sscanf(authID, "%d", &bindingID)

	if parseErr == nil && bindingID > 0 {
		// P0-6: Soft-delete the binding — UPDATE status='REVOKED' instead of
		// hard DELETE. This preserves the row for audit/forensic history and
		// allows evidence/anchor workers to trace the revocation. The
		// audit_event_id links to the operator_audit_logs row created below.
		revokeReason := r.URL.Query().Get("reason")
		if revokeReason == "" {
			revokeReason = "operator_revoked"
		}
		// PRE-CPDL-OPTHREAD-06: the binding revoke enters the operation ledger.
		if h.OperationSvc != nil {
			govOpID := uuid.NewString()
			if err := h.OperationSvc.Create(r.Context(), h.DB, govOpID, "GOV_REVOKE_AUTHORIZATION", fmt.Sprintf("binding-%d", bindingID)); err != nil {
				response.Error(w, r, http.StatusInternalServerError, "OPERATION_LEDGER_FAILED", "operation ledger unavailable: "+err.Error())
				return
			}
		}
		// Same-transaction audit (PRE-CPDL-AUDIT-04): the revoke UPDATE and its
		// REQUESTED audit row commit atomically; the chain outcome is then
		// transitioned to SUCCEEDED/FAILED.
		tx, err := h.DB.BeginTx(r.Context(), nil)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to begin tx: "+err.Error())
			return
		}
		defer func() { _ = tx.Rollback() }()
		result, err := tx.ExecContext(r.Context(), `
			UPDATE vehicle_gateway_bindings
			SET status = 'REVOKED', revoked_at = NOW(), revoked_reason = ?, updated_at = NOW()
			WHERE id = ? AND status != 'REVOKED'
		`, revokeReason, bindingID)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to revoke binding: "+err.Error())
			return
		}
		// CARD-15/12: never swallow the RowsAffected error; zero rows must
		// distinguish NOT_FOUND (binding absent) from STATE_CONFLICT (already
		// revoked) instead of a silent 404 conflation.
		rowsAffected, raErr := result.RowsAffected()
		if raErr != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to read revoke result: "+raErr.Error())
			return
		}
		if rowsAffected == 0 {
			var exists int
			_ = h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM vehicle_gateway_bindings WHERE id = ?`, bindingID).Scan(&exists)
			if exists == 0 {
				response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "binding not found")
			} else {
				response.Error(w, r, http.StatusConflict, "STATE_CONFLICT", "binding is not in a revocable state (already revoked)")
			}
			return
		}

		auditRowID, aErr := operatoraudit.NewWriter(h.DB).RecordChainInTx(r.Context(), tx, operatoraudit.AuditEntry{
			Action:      "authorization.revoked",
			TargetType:  "binding",
			TargetID:    authID,
			Reason:      revokeReason,
			RequestPath: "/api/v1/governance/authorizations/revoke",
		}, operatorAuditPrincipal(r))
		if aErr != nil {
			slog.Error("operator audit failed in authorization revoke tx",
				"auth_id", authID, "error", aErr.Error())
			response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
				"authorization not revoked because its audit record failed: "+aErr.Error())
			return
		}
		// Link the audit event back to the binding row.
		if _, lErr := tx.ExecContext(r.Context(), `
			UPDATE vehicle_gateway_bindings SET audit_event_id = ? WHERE id = ?
		`, auditRowID, bindingID); lErr != nil {
			slog.Warn("governance: link audit_event_id to binding failed",
				"binding_id", bindingID, "error", lErr.Error())
		}
		if err := tx.Commit(); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to commit: "+err.Error())
			return
		}

		// --- On-chain revocation anchor ---
		onChainStatus := "skipped"
		var txHash string
		if h.ChainRegistry != nil {
			receipt, err := h.ChainRegistry.RevokeEntity(r.Context(), authID, "authorization revoked")
			if err != nil {
				slog.Warn("governance: on-chain revoke authorization failed", "auth_id", authID, "error", err)
				onChainStatus = "failed"
			} else if receipt.Status == "0x0" {
				slog.Warn("governance: on-chain revoke authorization reverted", "auth_id", authID, "tx", receipt.Hash)
				onChainStatus = "reverted"
			} else {
				onChainStatus = "anchored"
				txHash = receipt.Hash
				slog.Info("governance: authorization revoked on-chain", "auth_id", authID, "tx", receipt.Hash)
			}
		}
		chainSuffix := " on_chain=" + onChainStatus
		if txHash != "" {
			chainSuffix += " tx=" + txHash
		}
		if onChainStatus == "anchored" {
			_ = operatoraudit.NewWriter(h.DB).MarkChainResult(r.Context(), auditRowID, "SUCCEEDED", chainSuffix)
		} else {
			_ = operatoraudit.NewWriter(h.DB).MarkChainResult(r.Context(), auditRowID, "FAILED", chainSuffix)
		}

		response.Success(w, r, map[string]interface{}{
			"authorization_id": authID,
			"status":           "revoked",
			"on_chain_status":  onChainStatus,
		})
		return
	}

	// Governance authorization grant (migration 102) — the current authority
	// source. F-009: this branch was missing entirely, so a governance grant_id
	// could never be revoked through this endpoint.
	var gState string
	gErr := h.DB.QueryRowContext(r.Context(), `
		SELECT state FROM governance_authorization_grants WHERE grant_id = ?`, authID).Scan(&gState)
	if gErr == nil {
		if gState == "REVOKED" {
			response.Error(w, r, http.StatusConflict, "STATE_CONFLICT", "authorization is already revoked")
			return
		}
		reason := r.URL.Query().Get("reason")
		if reason == "" {
			reason = "operator_revoked"
		}
		actor := ""
		if claims := middleware.GetClaims(r.Context()); claims != nil {
			actor = claims.Username
		}
		res, rErr := h.DB.ExecContext(r.Context(), `
			UPDATE governance_authorization_grants
			SET state = 'REVOKED', revoked_at = NOW(), revoked_by = ?, revoked_reason = ?, updated_at = NOW()
			WHERE grant_id = ? AND state != 'REVOKED'`, actor, reason, authID)
		if rErr != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to revoke authorization grant: "+rErr.Error())
			return
		}
		affected, raErr := res.RowsAffected()
		if raErr == nil && affected == 0 {
			response.Error(w, r, http.StatusConflict, "STATE_CONFLICT", "authorization is not in a revocable state")
			return
		}
		_ = operatoraudit.NewWriter(h.DB).Record(r.Context(), operatoraudit.AuditEntry{
			Action: "authorization.revoked", TargetType: "authorization_grant", TargetID: authID,
			Reason: reason, RequestPath: "/api/v1/governance/authorizations/revoke",
		}, operatorAuditPrincipal(r))
		response.Success(w, r, map[string]interface{}{
			"authorization_id": authID,
			"status":           "revoked",
			"grant_type":       "governance_authorization",
			"on_chain_status":  "n/a",
		})
		return
	}

	// Try revoking a legacy key grant.
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to begin tx: "+err.Error())
		return
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(r.Context(), `
		UPDATE ota_key_grants SET revoked = 1, status = 'revoked', updated_at = NOW()
		WHERE key_grant_id = ? AND UPPER(status) = 'ACTIVE'
	`, authID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to revoke key grant: "+err.Error())
		return
	}
	rows, raErr := result.RowsAffected()
	if raErr != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to read revoke result: "+raErr.Error())
		return
	}
	if rows == 0 {
		// CARD-12/15: distinguish NOT_FOUND vs STATE_CONFLICT.
		var exists int
		_ = h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM ota_key_grants WHERE key_grant_id = ?`, authID).Scan(&exists)
		if exists == 0 {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "key grant not found")
		} else {
			response.Error(w, r, http.StatusConflict, "STATE_CONFLICT", "key grant is not in a revocable state (already revoked)")
		}
		return
	}
	if rows > 0 {
		// Same-transaction audit: grant revoke + REQUESTED audit row atomically.
		auditRowID, aErr := operatoraudit.NewWriter(h.DB).RecordChainInTx(r.Context(), tx, operatoraudit.AuditEntry{
			Action:      "authorization.revoked",
			TargetType:  "grant",
			TargetID:    authID,
			RequestPath: "/api/v1/governance/authorizations/revoke",
		}, operatorAuditPrincipal(r))
		if aErr != nil {
			slog.Error("operator audit failed in key grant revoke tx",
				"grant_id", authID, "error", aErr.Error())
			response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
				"grant not revoked because its audit record failed: "+aErr.Error())
			return
		}
		if err := tx.Commit(); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to commit: "+err.Error())
			return
		}

		// --- On-chain revocation anchor ---
		onChainStatus := "skipped"
		var txHash string
		if h.ChainRegistry != nil {
			receipt, err := h.ChainRegistry.RevokeEntity(r.Context(), authID, "key grant revoked")
			if err != nil {
				slog.Warn("governance: on-chain revoke key grant failed", "grant_id", authID, "error", err)
				onChainStatus = "failed"
			} else if receipt.Status == "0x0" {
				slog.Warn("governance: on-chain revoke key grant reverted", "grant_id", authID, "tx", receipt.Hash)
				onChainStatus = "reverted"
			} else {
				onChainStatus = "anchored"
				txHash = receipt.Hash
				slog.Info("governance: key grant revoked on-chain", "grant_id", authID, "tx", receipt.Hash)
			}
		}
		chainSuffix := " on_chain=" + onChainStatus
		if txHash != "" {
			chainSuffix += " tx=" + txHash
		}
		if onChainStatus == "anchored" {
			_ = operatoraudit.NewWriter(h.DB).MarkChainResult(r.Context(), auditRowID, "SUCCEEDED", chainSuffix)
		} else {
			_ = operatoraudit.NewWriter(h.DB).MarkChainResult(r.Context(), auditRowID, "FAILED", chainSuffix)
		}

		response.Success(w, r, map[string]interface{}{
			"authorization_id": authID,
			"status":           "revoked",
			"on_chain_status":  onChainStatus,
		})
		return
	}
	_ = tx.Rollback()

	// Try updating user status.
	var userID int64
	_, parseErr2 := fmt.Sscanf(authID, "%d", &userID)
	if parseErr2 == nil && userID > 0 {
		tx2, err := h.DB.BeginTx(r.Context(), nil)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to begin tx: "+err.Error())
			return
		}
		defer func() { _ = tx2.Rollback() }()
		_, err = tx2.ExecContext(r.Context(), `
			UPDATE users SET status = 'REVOKED' WHERE id = ?
		`, userID)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to revoke user: "+err.Error())
			return
		}
		// Same-transaction audit: user revoke + audit row atomically.
		if aErr := operatoraudit.NewWriter(h.DB).RecordInTx(r.Context(), tx2, operatoraudit.AuditEntry{
			Action:      "authorization.revoked",
			TargetType:  "user",
			TargetID:    authID,
			RequestPath: "/api/v1/governance/authorizations/revoke",
		}, operatorAuditPrincipal(r)); aErr != nil {
			slog.Error("operator audit failed in user revoke tx",
				"user_id", userID, "error", aErr.Error())
			response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
				"user not revoked because its audit record failed: "+aErr.Error())
			return
		}
		if err := tx2.Commit(); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to commit: "+err.Error())
			return
		}
		response.Success(w, r, map[string]interface{}{
			"authorization_id": authID,
			"status":           "revoked",
		})
		return
	}

	response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "authorization not found")
}
