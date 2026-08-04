package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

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

	switch payload.EntityType {
	case "vehicle":
		_, err := h.DB.ExecContext(r.Context(), `
			INSERT INTO vehicles (vehicle_id, status, registered_at, created_at)
			VALUES (?, 'WAITING_GATEWAY', ?, NOW())
		`, payload.EntityID, now)
		if err != nil {
			response.Error(w, r, http.StatusConflict, "CONFLICT", "vehicle may already exist: "+err.Error())
			return
		}
	case "gateway":
		_, err := h.DB.ExecContext(r.Context(), `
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

	// Write audit log.
	h.DB.ExecContext(r.Context(), `
		INSERT INTO operator_audit_logs
			(action, status, target_type, target_id, request_path, created_at)
		VALUES ('entity.registered', 'success', ?, ?, '/api/v1/governance/register', NOW())
	`, payload.EntityType, payload.EntityID)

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

	// Try revoking as vehicle first.
	result, err := h.DB.ExecContext(r.Context(), `
		UPDATE vehicles SET status = 'REVOKED' WHERE vehicle_id = ? AND status != 'REVOKED'
	`, entityID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to revoke vehicle: "+err.Error())
		return
	}
	rows, _ := result.RowsAffected()

	if rows == 0 {
		// Try gateway.
		result, err = h.DB.ExecContext(r.Context(), `
			UPDATE gateways SET status = 'REVOKED' WHERE gateway_id = ? AND status != 'REVOKED'
		`, entityID)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to revoke gateway: "+err.Error())
			return
		}
		rows, _ = result.RowsAffected()
	}

	if rows == 0 {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "entity not found or already revoked")
		return
	}

	// Write audit log.
	h.DB.ExecContext(r.Context(), `
		INSERT INTO operator_audit_logs
			(action, status, target_id, reason, request_path, created_at)
		VALUES ('entity.revoked', 'success', ?, ?, '/api/v1/governance/revoke', NOW())
	`, entityID, body.Reason)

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
		result, err := h.DB.ExecContext(r.Context(), `
			UPDATE vehicle_gateway_bindings
			SET status = 'REVOKED', revoked_at = NOW(), revoked_reason = ?, updated_at = NOW()
			WHERE id = ? AND status != 'REVOKED'
		`, revokeReason, bindingID)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to revoke binding: "+err.Error())
			return
		}
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			// Either the binding doesn't exist or is already REVOKED.
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "binding not found or already revoked")
			return
		}

		auditResult, auditErr := h.DB.ExecContext(r.Context(), `
			INSERT INTO operator_audit_logs
				(action, status, target_type, target_id, request_path, reason, created_at)
			VALUES ('authorization.revoked', 'success', 'binding', ?, '/api/v1/governance/authorizations/revoke', ?, NOW())
		`, authID, revokeReason)
		auditEventID := ""
		if auditErr == nil {
			if id, idErr := auditResult.LastInsertId(); idErr == nil {
				auditEventID = fmt.Sprintf("%d", id)
			}
		}
		// Link the audit event back to the binding row.
		if auditEventID != "" {
			h.DB.ExecContext(r.Context(), `
				UPDATE vehicle_gateway_bindings SET audit_event_id = ? WHERE id = ?
			`, auditEventID, bindingID)
		}

		// --- On-chain revocation anchor ---
		onChainStatus := "skipped"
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
				slog.Info("governance: authorization revoked on-chain", "auth_id", authID, "tx", receipt.Hash)
			}
		}

		response.Success(w, r, map[string]interface{}{
			"authorization_id": authID,
			"status":           "revoked",
			"on_chain_status":  onChainStatus,
		})
		return
	}

	// Try revoking a key grant.
	result, err := h.DB.ExecContext(r.Context(), `
		UPDATE ota_key_grants SET revoked = 1, status = 'revoked', updated_at = NOW()
		WHERE key_grant_id = ? AND status = 'active'
	`, authID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to revoke key grant: "+err.Error())
		return
	}
	rows, _ := result.RowsAffected()
	if rows > 0 {
		h.DB.ExecContext(r.Context(), `
			INSERT INTO operator_audit_logs
				(action, status, target_type, target_id, request_path, created_at)
			VALUES ('authorization.revoked', 'success', 'grant', ?, '/api/v1/governance/authorizations/revoke', NOW())
		`, authID)

		// --- On-chain revocation anchor ---
		onChainStatus := "skipped"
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
				slog.Info("governance: key grant revoked on-chain", "grant_id", authID, "tx", receipt.Hash)
			}
		}

		response.Success(w, r, map[string]interface{}{
			"authorization_id": authID,
			"status":           "revoked",
			"on_chain_status":  onChainStatus,
		})
		return
	}

	// Try updating user status.
	var userID int64
	_, parseErr2 := fmt.Sscanf(authID, "%d", &userID)
	if parseErr2 == nil && userID > 0 {
		_, err = h.DB.ExecContext(r.Context(), `
			UPDATE users SET status = 'REVOKED' WHERE id = ?
		`, userID)
		if err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to revoke user: "+err.Error())
			return
		}
		h.DB.ExecContext(r.Context(), `
			INSERT INTO operator_audit_logs
				(action, status, target_type, target_id, request_path, created_at)
			VALUES ('authorization.revoked', 'success', 'user', ?, '/api/v1/governance/authorizations/revoke', NOW())
		`, authID)
		response.Success(w, r, map[string]interface{}{
			"authorization_id": authID,
			"status":           "revoked",
		})
		return
	}

	response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "authorization not found")
}
