package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/application/operatoraudit"
	"aegisdrive/cloud-api-go/internal/authorization"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// P0-3: Digital Key authorization lifecycle handlers.
//
// The Gateway digital-key/request handler MUST NOT trust client-reported
// authorization fields (status / scopes / valid_until / revoked). Instead it
// resolves authorization from the Cloud API gateway profile snapshot, which
// emits DIGITAL_KEY grants from the digital_key_authorizations table (see
// GetGatewayProfile in vehicle.go).
//
// These handlers let operators issue, list, and revoke server-authoritative
// Digital Key authorizations so the Gateway always reads real state from the
// server, eliminating the R1 (client self-report) anti-pattern.

// CreateDigitalKeyAuthorization issues a new server-authoritative Digital Key
// authorization. The caller supplies key_id, vehicle_id, gateway_id, subject_id,
// scopes, and optional valid_from / valid_until. Status defaults to ACTIVE.
func (h *Handlers) CreateDigitalKeyAuthorization(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		AuthorizationID       string                `json:"authorization_id"`
		KeyID                 string                `json:"key_id"`
		SubjectID             string                `json:"subject_id"`
		VehicleID             string                `json:"vehicle_id"`
		GatewayID             string                `json:"gateway_id"`
		Scopes                []string              `json:"scopes"`
		ValidFrom             string                `json:"valid_from"`
		ValidUntil            string                `json:"valid_until"`
		AuthorizationEnvelope *OperationRM2Envelope `json:"authorization_envelope,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if payload.KeyID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "key_id is required")
		return
	}
	if payload.VehicleID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "vehicle_id is required")
		return
	}

	// ===== RM2-04P-WIRE (DECISION-B + scope ruling): DK_ISSUE is a governed
	// domain business action and MUST pass the single production AuthorizationHost
	// BEFORE the irreversible authorization INSERT. DECISION-A's "admin/ops keep
	// JWT/RBAC" exemption does NOT apply here — issuing a Digital Key authorization
	// is a domain business action, not management CRUD. The caller (the C++ Gateway
	// acting for the actor, or a signing rig on its behalf) presents the signed RM2
	// SignedOperationEnvelope (DK_ISSUE, digital-key domain); the actor/resource are
	// the gateway/vehicle carried in the request. A missing/malformed/unsigned
	// envelope is BLOCKED (fail-closed), never a fabricated ALLOW; a
	// DENY/FREEZE/BLOCKED fails closed and no authorization row + no operator audit
	// row is written. No Control/Eligibility/Capability/Trust/Risk judgement is
	// replicated here (AuthorityRuntime owns that).
	authRes, authErr := h.authorizeOperation(
		r.Context(),
		operationIDFromWire(keyGrantEnvelopeOpID(payload.AuthorizationEnvelope)),
		authorization.ActionDKIssue,
		payload.GatewayID, payload.VehicleID, "digital_key",
		payload.AuthorizationEnvelope,
	)
	if authErr != nil {
		slog.Error("dk issue typed authorization error", "err", authErr.Error())
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"dk issue authorization unavailable", "DEPENDENCY_UNAVAILABLE", authErr.Error())
		return
	}
	if writeAuthorizationFailure(w, r, authRes) {
		return
	}

	if payload.AuthorizationID == "" {
		payload.AuthorizationID = fmt.Sprintf("DKA-%d-%s", time.Now().Unix(), payload.KeyID)
	}

	scopes := strings.Join(payload.Scopes, ",")

	var validFrom, validUntil sql.NullTime
	// F-013: a non-empty but unparseable valid_from / valid_until is a client
	// error (400 VALIDATION_ERROR), never a silent NULL + 200.
	if payload.ValidFrom != "" {
		t, err := time.Parse(time.RFC3339, payload.ValidFrom)
		if err != nil {
			response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "valid_from must be RFC3339")
			return
		}
		validFrom = sql.NullTime{Time: t, Valid: true}
	}
	if payload.ValidUntil != "" {
		t, err := time.Parse(time.RFC3339, payload.ValidUntil)
		if err != nil {
			response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "valid_until must be RFC3339")
			return
		}
		validUntil = sql.NullTime{Time: t, Valid: true}
	}

	now := time.Now()
	// Same-transaction audit (PRE-CPDL-AUDIT-04): the authorization INSERT and
	// its actor-attributed audit row commit atomically — an issued grant
	// without its audit record is never silently accepted.
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to begin tx: "+err.Error())
		return
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(r.Context(), `
		INSERT INTO digital_key_authorizations
			(authorization_id, key_id, subject_id, vehicle_id, gateway_id, status, scopes, valid_from, valid_until, revoked, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 'ACTIVE', ?, ?, ?, 0, ?, ?)
	`, payload.AuthorizationID, payload.KeyID, payload.SubjectID, payload.VehicleID, payload.GatewayID,
		scopes, validFrom, validUntil, now, now)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			response.Error(w, r, http.StatusConflict, "DUPLICATE_KEY_ID", "key_id already exists")
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create digital key authorization: "+err.Error())
		return
	}

	if aErr := operatoraudit.NewWriter(h.DB).RecordInTx(r.Context(), tx, operatoraudit.AuditEntry{
		Action:      "digital_key_authorization.created",
		TargetType:  "digital_key_authorization",
		TargetID:    payload.KeyID,
		Reason:      fmt.Sprintf("vehicle=%s gateway=%s scopes=%s", payload.VehicleID, payload.GatewayID, scopes),
		RequestPath: "/api/v1/digital-key/authorizations",
	}, operatorAuditPrincipal(r)); aErr != nil {
		slog.Error("operator audit failed in DK authorization create tx",
			"key_id", payload.KeyID, "error", aErr.Error())
		response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
			"authorization not issued because its audit record failed: "+aErr.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to commit: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"authorization_id": payload.AuthorizationID,
		"key_id":           payload.KeyID,
		"subject_id":       payload.SubjectID,
		"vehicle_id":       payload.VehicleID,
		"gateway_id":       payload.GatewayID,
		"status":           "ACTIVE",
		"scopes":           payload.Scopes,
		"valid_from":       payload.ValidFrom,
		"valid_until":      payload.ValidUntil,
		"revoked":          false,
		"created_at":       now,
	})
}

// ListDigitalKeyAuthorizations returns Digital Key authorizations, optionally
// filtered by vehicle_id / status query parameters.
func (h *Handlers) ListDigitalKeyAuthorizations(w http.ResponseWriter, r *http.Request) {
	vehicleID := r.URL.Query().Get("vehicle_id")
	statusFilter := r.URL.Query().Get("status")

	query := `SELECT authorization_id, key_id, COALESCE(subject_id, ''), vehicle_id, COALESCE(gateway_id, ''),
			       status, scopes, valid_from, valid_until, revoked, revoked_at, revoked_reason, created_at, updated_at
			FROM digital_key_authorizations`
	conds := []string{}
	args := []interface{}{}
	if vehicleID != "" {
		conds = append(conds, "vehicle_id = ?")
		args = append(args, vehicleID)
	}
	if statusFilter != "" {
		conds = append(conds, "status = ?")
		args = append(args, statusFilter)
	}
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY created_at DESC LIMIT 200"

	rows, err := h.DB.QueryContext(r.Context(), query, args...)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query digital key authorizations")
		return
	}
	defer rows.Close()

	items := []map[string]interface{}{}
	for rows.Next() {
		var authID, keyID, subjectID, vehicleID, gatewayID, status, scopesStr string
		var validFrom, validUntil, revokedAt sql.NullTime
		var revokedInt int
		var revokedReason sql.NullString
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&authID, &keyID, &subjectID, &vehicleID, &gatewayID, &status, &scopesStr,
			&validFrom, &validUntil, &revokedInt, &revokedAt, &revokedReason, &createdAt, &updatedAt); err != nil {
			continue
		}
		scopes := []string{}
		for _, s := range strings.Split(scopesStr, ",") {
			s = strings.TrimSpace(s)
			if s != "" {
				scopes = append(scopes, s)
			}
		}
		entry := map[string]interface{}{
			"authorization_id": authID,
			"key_id":           keyID,
			"subject_id":       subjectID,
			"vehicle_id":       vehicleID,
			"gateway_id":       gatewayID,
			"status":           status,
			"scopes":           scopes,
			"revoked":          revokedInt == 1,
			"created_at":       createdAt,
			"updated_at":       updatedAt,
		}
		if validFrom.Valid {
			entry["valid_from"] = validFrom.Time.Format(time.RFC3339)
		}
		if validUntil.Valid {
			entry["valid_until"] = validUntil.Time.Format(time.RFC3339)
		}
		if revokedAt.Valid {
			entry["revoked_at"] = revokedAt.Time.Format(time.RFC3339)
		}
		if revokedReason.Valid {
			entry["revoked_reason"] = revokedReason.String
		}
		items = append(items, entry)
	}

	response.Success(w, r, items)
}

// RevokeDigitalKeyAuthorization soft-revokes a Digital Key authorization by
// key_id. This is the server-authoritative revocation path — the Gateway
// profile snapshot will no longer emit the revoked grant, so subsequent
// digital-key/request calls are denied. A revoke reason and audit_event_id are
// recorded.
func (h *Handlers) RevokeDigitalKeyAuthorization(w http.ResponseWriter, r *http.Request) {
	keyID := chi.URLParam(r, "key_id")
	if keyID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "key_id is required")
		return
	}
	var payload struct {
		Reason                string                `json:"reason"`
		AuthorizationEnvelope *OperationRM2Envelope `json:"authorization_envelope,omitempty"`
	}
	_ = json.NewDecoder(r.Body).Decode(&payload)

	// ===== RM2-04P-WIRE (DECISION-B + scope ruling, PRE-CPDL-RBAC-03): DK
	// revoke is a governed domain business action and MUST pass the single
	// production AuthorizationHost BEFORE the irreversible authorization
	// soft-delete. DECISION-A's "admin/ops keep JWT/RBAC" exemption does NOT
	// apply to a domain business action like revoking a Digital Key
	// authorization. The actor/resource (gateway/vehicle) are resolved from
	// the authorization row; the caller presents the signed RM2
	// SignedOperationEnvelope (DK_REVOKE, digital-key domain). A
	// missing/malformed/unsigned envelope is BLOCKED (fail-closed), never a
	// fabricated ALLOW; a DENY/FREEZE/BLOCKED fails closed and no
	// authorization row / audit side effect is written.
	var gateGW, gateVeh string
	err := h.DB.QueryRowContext(r.Context(),
		`SELECT vehicle_id, gateway_id FROM digital_key_authorizations WHERE key_id = ? AND revoked = 0`,
		keyID).Scan(&gateVeh, &gateGW)
	if err != nil {
		// No resolvable active authorization row: the typed gate cannot derive
		// actor/resource — fail closed. A missing row surfaces as NOT_FOUND
		// (honest; the caller already holds digital-key:revoke).
		if err == sql.ErrNoRows {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "active digital key authorization not found for key_id")
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to resolve digital key authorization: "+err.Error())
		return
	}
	authRes, authErr := h.authorizeOperation(
		r.Context(),
		operationIDFromWire(keyGrantEnvelopeOpID(payload.AuthorizationEnvelope)),
		authorization.ActionDKRevoke,
		gateGW, gateVeh, "digital_key",
		payload.AuthorizationEnvelope,
	)
	if authErr != nil {
		slog.Error("dk revoke typed authorization error", "err", authErr.Error())
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"dk revoke authorization unavailable", "DEPENDENCY_UNAVAILABLE", authErr.Error())
		return
	}
	if writeAuthorizationFailure(w, r, authRes) {
		return
	}

	now := time.Now()
	auditEventID := fmt.Sprintf("audit-dka-revoke-%d", now.Unix())
	// Same-transaction audit (PRE-CPDL-AUDIT-04): the revoke UPDATE and its
	// actor-attributed audit row commit atomically.
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to begin tx: "+err.Error())
		return
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(r.Context(), `
		UPDATE digital_key_authorizations
		SET status = 'REVOKED', revoked = 1, revoked_at = ?, revoked_reason = ?, audit_event_id = ?, updated_at = ?
		WHERE key_id = ? AND revoked = 0
	`, now, payload.Reason, auditEventID, now, keyID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to revoke digital key authorization: "+err.Error())
		return
	}
	// CARD-12: RowsAffected error must never be swallowed, and a zero-row
	// result must distinguish NOT_FOUND (no such key) from STATE_CONFLICT
	// (present but not in a revocable state, e.g. already revoked).
	rows, raErr := result.RowsAffected()
	if raErr != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to read revoke result: "+raErr.Error())
		return
	}
	if rows == 0 {
		var exists int
		_ = h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM digital_key_authorizations WHERE key_id = ?`, keyID).Scan(&exists)
		if exists == 0 {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "digital key authorization not found for key_id")
		} else {
			response.Error(w, r, http.StatusConflict, "STATE_CONFLICT", "digital key authorization is not in a revocable state (already revoked)")
		}
		return
	}

	if aErr := operatoraudit.NewWriter(h.DB).RecordInTx(r.Context(), tx, operatoraudit.AuditEntry{
		Action:      "digital_key_authorization.revoked",
		TargetType:  "digital_key_authorization",
		TargetID:    keyID,
		Reason:      payload.Reason,
		RequestPath: "/api/v1/digital-key/authorizations",
	}, operatorAuditPrincipal(r)); aErr != nil {
		slog.Error("operator audit failed in DK authorization revoke tx",
			"key_id", keyID, "error", aErr.Error())
		response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
			"authorization not revoked because its audit record failed: "+aErr.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to commit: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"key_id":         keyID,
		"status":         "REVOKED",
		"revoked":        true,
		"revoked_at":     now.Format(time.RFC3339),
		"revoked_reason": payload.Reason,
		"audit_event_id": auditEventID,
	})
}
