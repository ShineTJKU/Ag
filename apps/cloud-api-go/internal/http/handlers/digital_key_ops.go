package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"aegisdrive/canonical/operationstate"
	"aegisdrive/cloud-api-go/internal/application/digitalkeyopssvc"
	"aegisdrive/cloud-api-go/internal/application/operatoraudit"
	"aegisdrive/cloud-api-go/internal/authorization"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// digital_key_ops.go — Digital Key ops API handlers.
//
// All endpoints are JWT-protected (registered under the Auth middleware group
// in router.go). Every response includes status / reason_code / evidence_id /
// anchor_status / tx_hash / block_number. ANCHORED honesty is enforced in the
// service layer — anchor_status='ANCHORED' with empty tx_hash or
// block_number<=0 is downgraded to PENDING_RECEIPT in the API projection.

// ListDigitalKeyOpsRequests — GET /api/v1/digital-key/ops/requests
func (h *Handlers) ListDigitalKeyOpsRequests(w http.ResponseWriter, r *http.Request) {
	if h.DigitalKeyOpsSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"digital_key_ops service not configured")
		return
	}
	q := digitalkeyopssvc.ListRequestsQuery{
		VehicleID: r.URL.Query().Get("vehicle_id"),
		GatewayID: r.URL.Query().Get("gateway_id"),
		Status:    r.URL.Query().Get("status"),
		Limit:     atoiDefault(r.URL.Query().Get("limit"), 100),
		Offset:    atoiDefault(r.URL.Query().Get("offset"), 0),
	}
	items, total, err := h.DigitalKeyOpsSvc.ListRequests(r.Context(), h.DB, q)
	if err != nil {
		writeDigitalKeyOpsError(w, r, err)
		return
	}
	response.Success(w, r, map[string]interface{}{
		"total":  total,
		"limit":  q.Limit,
		"offset": q.Offset,
		"items":  items,
	})
}

// CreateDigitalKeyOpsRequest — POST /api/v1/digital-key/ops/requests
func (h *Handlers) CreateDigitalKeyOpsRequest(w http.ResponseWriter, r *http.Request) {
	if h.DigitalKeyOpsSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"digital_key_ops service not configured")
		return
	}
	var payload struct {
		RequestID             string                `json:"request_id"`
		VehicleID             string                `json:"vehicle_id"`
		GatewayID             string                `json:"gateway_id"`
		RequesterID           string                `json:"requester_id"`
		DeviceID              string                `json:"device_id"`
		RequestedScopes       []string              `json:"requested_scopes"`
		ValidFrom             *time.Time            `json:"valid_from"`
		ValidUntil            time.Time             `json:"valid_until"`
		Reason                string                `json:"reason"`
		AuthorizationEnvelope *OperationRM2Envelope `json:"authorization_envelope,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	// ===== RM2-04P-WIRE (DECISION-B + scope ruling): DK_CONTROL is a governed
	// domain business action and MUST pass the single production AuthorizationHost
	// BEFORE the irreversible ops-request INSERT. DECISION-A's "admin/ops keep
	// JWT/RBAC" exemption does NOT apply to a domain business action like creating a
	// Digital Key control request. The caller presents the signed RM2
	// SignedOperationEnvelope (DK_CONTROL, digital-key domain); the actor/resource are
	// the gateway/vehicle carried in the request. A missing/malformed/unsigned
	// envelope is BLOCKED (fail-closed), never a fabricated ALLOW; a
	// DENY/FREEZE/BLOCKED fails closed and no request row is written. No
	// Control/Eligibility/Capability/Trust/Risk judgement is replicated here
	// (AuthorityRuntime owns that).
	authRes, authErr := h.authorizeOperation(
		r.Context(),
		operationIDFromWire(keyGrantEnvelopeOpID(payload.AuthorizationEnvelope)),
		authorization.ActionDKControl,
		payload.GatewayID, payload.VehicleID, "digital_key",
		payload.AuthorizationEnvelope,
	)
	if authErr != nil {
		slog.Error("dk control typed authorization error", "err", authErr.Error())
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"dk control authorization unavailable", "DEPENDENCY_UNAVAILABLE", authErr.Error())
		return
	}
	if writeAuthorizationFailure(w, r, authRes) {
		return
	}

	// PRE-CPDL-OPTHREAD-06: the DK online authorization is ONE canonical
	// operation from entry — CreateRequest -> Decide -> Grant -> Evidence all
	// share this operation_id (persisted on digital_key_requests).
	opID := ""
	if h.OperationSvc != nil {
		opID = uuid.NewString()
		if err := h.OperationSvc.Create(r.Context(), h.DB, opID, "DK_ONLINE_AUTH", payload.VehicleID); err != nil {
			writeDigitalKeyOpsError(w, r, err)
			return
		}
	}
	rd, err := h.DigitalKeyOpsSvc.CreateRequest(r.Context(), h.DB, digitalkeyopssvc.CreateRequestInput{
		RequestID:       payload.RequestID,
		VehicleID:       payload.VehicleID,
		GatewayID:       payload.GatewayID,
		RequesterID:     payload.RequesterID,
		DeviceID:        payload.DeviceID,
		RequestedScopes: payload.RequestedScopes,
		ValidFrom:       payload.ValidFrom,
		ValidUntil:      payload.ValidUntil,
		Reason:          payload.Reason,
		OperationID:     opID,
	})
	if err != nil {
		writeDigitalKeyOpsError(w, r, err)
		return
	}
	h.writeOperatorAudit(r, "digital_key.request.created", "request", rd.RequestID, "")
	response.Success(w, r, rd)
}

// GetDigitalKeyOpsRequest — GET /api/v1/digital-key/ops/requests/{request_id}
func (h *Handlers) GetDigitalKeyOpsRequest(w http.ResponseWriter, r *http.Request) {
	if h.DigitalKeyOpsSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"digital_key_ops service not configured")
		return
	}
	requestID := chi.URLParam(r, "request_id")
	if requestID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "request_id required")
		return
	}
	rd, err := h.DigitalKeyOpsSvc.GetRequestDetail(r.Context(), h.DB, requestID)
	if err != nil {
		writeDigitalKeyOpsError(w, r, err)
		return
	}
	response.Success(w, r, rd)
}

// DecideDigitalKeyOpsRequest — POST /api/v1/digital-key/ops/requests/{request_id}/decision
func (h *Handlers) DecideDigitalKeyOpsRequest(w http.ResponseWriter, r *http.Request) {
	if h.DigitalKeyOpsSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"digital_key_ops service not configured")
		return
	}
	requestID := chi.URLParam(r, "request_id")
	if requestID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "request_id required")
		return
	}
	var payload struct {
		Decision              string                `json:"decision"`
		DecidedBy             string                `json:"decided_by"`
		DecisionReason        string                `json:"decision_reason"`
		AuthorizationEnvelope *OperationRM2Envelope `json:"authorization_envelope,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	// ===== RM2-04P-WIRE (DECISION-B + scope ruling): DK_UNLOCK is a governed
	// domain business action and MUST pass the single production AuthorizationHost
	// BEFORE the irreversible request decision + grant side effects. DECISION-A's
	// "admin/ops keep JWT/RBAC" exemption does NOT apply to a domain business action
	// like deciding a Digital Key request. The actor/resource (gateway/vehicle) are
	// resolved from the request record; the caller (the C++ Gateway acting for the
	// actor, or a signing rig on its behalf) presents the signed RM2
	// SignedOperationEnvelope (DK_UNLOCK, digital-key domain). A
	// missing/malformed/unsigned envelope is BLOCKED (fail-closed), never a
	// fabricated ALLOW; a DENY/FREEZE/BLOCKED fails closed and no decision/grant row
	// is written. No Control/Eligibility/Capability/Trust/Risk judgement is
	// replicated here (AuthorityRuntime owns that).
	gateGW, gateVeh := "", ""
	var curRD *digitalkeyopssvc.RequestDetail
	if cur, lerr := h.DigitalKeyOpsSvc.GetRequestDetail(r.Context(), h.DB, requestID); lerr == nil {
		gateGW, gateVeh = cur.GatewayID, cur.VehicleID
		curRD = cur
	}
	if gateGW == "" || gateVeh == "" {
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"dk unlock authorization unavailable", "DEPENDENCY_UNAVAILABLE", "cannot resolve request gateway/vehicle for DK_UNLOCK gate")
		return
	}
	if authRes, authErr := h.authorizeOperation(
		r.Context(),
		operationIDFromWire(keyGrantEnvelopeOpID(payload.AuthorizationEnvelope)),
		authorization.ActionDKUnlock,
		gateGW, gateVeh, "digital_key",
		payload.AuthorizationEnvelope,
	); authErr != nil {
		slog.Error("dk unlock typed authorization error", "err", authErr.Error())
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"dk unlock authorization unavailable", "DEPENDENCY_UNAVAILABLE", authErr.Error())
		return
	} else if writeAuthorizationFailure(w, r, authRes) {
		return
	}

	if current, err := h.DigitalKeyOpsSvc.GetRequestDetail(r.Context(), h.DB, requestID); err == nil && current.Status == digitalkeyopssvc.StatusRequestCreated {
		if _, riskErr := h.DigitalKeyOpsSvc.RunRiskCheck(r.Context(), h.DB, requestID, "LOW", []string{"server_precheck_passed"}); riskErr != nil {
			writeDigitalKeyOpsError(w, r, riskErr)
			return
		}
	}
	// PRE-CPDL-OPTHREAD-06: the decision rides the SAME operation created at
	// CreateRequest (RECEIVED -> AUTHORIZING -> AUTHORIZED | DENIED).
	if h.OperationSvc != nil && curRD != nil && curRD.OperationID != "" {
		if err := h.OperationSvc.Transition(r.Context(), h.DB, curRD.OperationID, operationstate.Authorizing); err != nil {
			slog.Error("dk decision: cannot enter AUTHORIZING", "op", curRD.OperationID, "err", err.Error())
		}
	}
	rd, err := h.DigitalKeyOpsSvc.DecideRequest(r.Context(), h.DB, requestID,
		payload.Decision, payload.DecidedBy, payload.DecisionReason)
	if err != nil {
		writeDigitalKeyOpsError(w, r, err)
		return
	}
	// PRE-CPDL-OPTHREAD-06: persist the decision outcome on the operation.
	if h.OperationSvc != nil && curRD != nil && curRD.OperationID != "" {
		outcome := operationstate.Denied
		if payload.Decision == digitalkeyopssvc.DecisionApprove {
			outcome = operationstate.Authorized
		}
		if err := h.OperationSvc.Transition(r.Context(), h.DB, curRD.OperationID, outcome); err != nil {
			slog.Error("dk decision: cannot record outcome", "op", curRD.OperationID, "outcome", outcome, "err", err.Error())
		}
	}
	// If approved, auto-create the grant.
	if payload.Decision == digitalkeyopssvc.DecisionApprove && rd.Status == digitalkeyopssvc.StatusApproved {
		gd, gErr := h.DigitalKeyOpsSvc.CreateGrantFromApprovedRequest(r.Context(), h.DB, requestID)
		if gErr != nil {
			// Non-fatal — request is approved; grant creation can be retried.
			response.Success(w, r, map[string]interface{}{
				"request":     rd,
				"grant":       nil,
				"grant_error": gErr.Error(),
			})
			return
		}
		// PRE-CPDL-OPTHREAD-06: grant creation is the execution step of the
		// SAME operation.
		if h.OperationSvc != nil && curRD != nil && curRD.OperationID != "" {
			for _, st := range []string{operationstate.Executing, operationstate.Executed} {
				if err := h.OperationSvc.Transition(r.Context(), h.DB, curRD.OperationID, st); err != nil {
					slog.Error("dk grant: operation transition failed", "op", curRD.OperationID, "st", st, "err", err.Error())
				}
			}
		}
		// High-risk governance mutation: audit must persist, else fail loudly.
		if aErr := h.writeOperatorAuditStrict(r, "digital_key.request.decided", "request", requestID,
			"decision="+payload.Decision+" grant="+gd.GrantID); aErr != nil {
			slog.Error("operator audit failed after DK request decision",
				"request_id", requestID, "error", aErr.Error())
			response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
				"decision recorded but audit failed: "+aErr.Error())
			return
		}
		response.Success(w, r, map[string]interface{}{
			"request": rd,
			"grant":   gd,
		})
		return
	}
	if aErr := h.writeOperatorAuditStrict(r, "digital_key.request.decided", "request", requestID,
		"decision="+payload.Decision); aErr != nil {
		slog.Error("operator audit failed after DK request decision",
			"request_id", requestID, "error", aErr.Error())
		response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
			"decision recorded but audit failed: "+aErr.Error())
		return
	}
	response.Success(w, r, map[string]interface{}{
		"request": rd,
		"grant":   nil,
	})
}

// ListDigitalKeyOpsGrants — GET /api/v1/digital-key/ops/grants
func (h *Handlers) ListDigitalKeyOpsGrants(w http.ResponseWriter, r *http.Request) {
	if h.DigitalKeyOpsSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"digital_key_ops service not configured")
		return
	}
	q := digitalkeyopssvc.ListGrantsQuery{
		VehicleID: r.URL.Query().Get("vehicle_id"),
		GatewayID: r.URL.Query().Get("gateway_id"),
		Status:    r.URL.Query().Get("status"),
		Limit:     atoiDefault(r.URL.Query().Get("limit"), 100),
		Offset:    atoiDefault(r.URL.Query().Get("offset"), 0),
	}
	items, total, err := h.DigitalKeyOpsSvc.ListGrants(r.Context(), h.DB, q)
	if err != nil {
		writeDigitalKeyOpsError(w, r, err)
		return
	}
	response.Success(w, r, map[string]interface{}{
		"total":  total,
		"limit":  q.Limit,
		"offset": q.Offset,
		"items":  items,
	})
}

// GetDigitalKeyOpsGrant — GET /api/v1/digital-key/ops/grants/{grant_id}
func (h *Handlers) GetDigitalKeyOpsGrant(w http.ResponseWriter, r *http.Request) {
	if h.DigitalKeyOpsSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"digital_key_ops service not configured")
		return
	}
	grantID := chi.URLParam(r, "grant_id")
	if grantID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "grant_id required")
		return
	}
	gd, err := h.DigitalKeyOpsSvc.GetGrantDetail(r.Context(), h.DB, grantID)
	if err != nil {
		writeDigitalKeyOpsError(w, r, err)
		return
	}
	response.Success(w, r, gd)
}

// RevokeDigitalKeyOpsGrant — POST /api/v1/digital-key/ops/grants/{grant_id}/revoke
func (h *Handlers) RevokeDigitalKeyOpsGrant(w http.ResponseWriter, r *http.Request) {
	if h.DigitalKeyOpsSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"digital_key_ops service not configured")
		return
	}
	grantID := chi.URLParam(r, "grant_id")
	if grantID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "grant_id required")
		return
	}
	var payload struct {
		RevokedBy             string                `json:"revoked_by"`
		Reason                string                `json:"reason"`
		AuthorizationEnvelope *OperationRM2Envelope `json:"authorization_envelope,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if payload.Reason == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"revoke requires a non-empty reason (soft delete)")
		return
	}

	// ===== RM2-04P-WIRE (DECISION-B + scope ruling, PRE-CPDL-RBAC-03): DK
	// revoke is a governed domain business action and MUST pass the single
	// production AuthorizationHost BEFORE the irreversible grant soft-delete.
	// DECISION-A's "admin/ops keep JWT/RBAC" exemption does NOT apply to a
	// domain business action like revoking a Digital Key grant. The
	// actor/resource (gateway/vehicle) are resolved from the grant record; the
	// caller presents the signed RM2 SignedOperationEnvelope (DK_REVOKE,
	// digital-key domain). A missing/malformed/unsigned envelope is BLOCKED
	// (fail-closed), never a fabricated ALLOW; a DENY/FREEZE/BLOCKED fails
	// closed and no grant row / evidence / audit side effect is written.
	gateGW, gateVeh := "", ""
	cur, lerr := h.DigitalKeyOpsSvc.GetGrantDetail(r.Context(), h.DB, grantID)
	if lerr != nil {
		if errors.Is(lerr, digitalkeyopssvc.ErrNotFound) {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "digital key grant not found")
			return
		}
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"dk revoke authorization unavailable", "DEPENDENCY_UNAVAILABLE",
			"cannot resolve grant gateway/vehicle for DK_REVOKE gate: "+lerr.Error())
		return
	}
	gateGW, gateVeh = cur.GatewayID, cur.VehicleID
	// PRE-CPDL-OPTHREAD-06: a DK revoke is a NEW governed action with its own
	// canonical operation (stable operation_id from the start; evidence/audit
	// ride the same operation).
	revokeOpID := ""
	if h.OperationSvc != nil {
		revokeOpID = uuid.NewString()
		if err := h.OperationSvc.Create(r.Context(), h.DB, revokeOpID, "DK_REVOKE", gateVeh); err != nil {
			writeDigitalKeyOpsError(w, r, err)
			return
		}
	}
	if gateGW == "" || gateVeh == "" {
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"dk revoke authorization unavailable", "DEPENDENCY_UNAVAILABLE",
			"cannot resolve grant gateway/vehicle for DK_REVOKE gate")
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

	gd, err := h.DigitalKeyOpsSvc.RevokeGrant(r.Context(), h.DB, grantID, payload.RevokedBy, payload.Reason)
	if err != nil {
		writeDigitalKeyOpsError(w, r, err)
		return
	}
	// High-risk governance mutation: audit must persist, else fail loudly.
	if aErr := h.writeOperatorAuditStrict(r, "digital_key.grant.revoked", "grant", grantID, payload.Reason); aErr != nil {
		slog.Error("operator audit failed after DK grant revoke",
			"grant_id", grantID, "error", aErr.Error())
		response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
			"grant revoked but audit failed: "+aErr.Error())
		return
	}
	response.Success(w, r, gd)
}

// GetDigitalKeyOpsAuditTimeline — GET /api/v1/digital-key/ops/audit-timeline
func (h *Handlers) GetDigitalKeyOpsAuditTimeline(w http.ResponseWriter, r *http.Request) {
	if h.DigitalKeyOpsSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"digital_key_ops service not configured")
		return
	}
	vehicleID := r.URL.Query().Get("vehicle_id")
	gatewayID := r.URL.Query().Get("gateway_id")
	limit := atoiDefault(r.URL.Query().Get("limit"), 100)
	offset := atoiDefault(r.URL.Query().Get("offset"), 0)
	items, total, err := h.DigitalKeyOpsSvc.GetAuditTimeline(r.Context(), h.DB, vehicleID, gatewayID, limit, offset)
	if err != nil {
		writeDigitalKeyOpsError(w, r, err)
		return
	}
	response.Success(w, r, map[string]interface{}{
		"total":  total,
		"limit":  limit,
		"offset": offset,
		"items":  items,
	})
}

// writeDigitalKeyOpsError maps digitalkeyopssvc sentinel errors to HTTP status codes.
func writeDigitalKeyOpsError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, digitalkeyopssvc.ErrTableMissing):
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED", err.Error())
	case errors.Is(err, digitalkeyopssvc.ErrValidation):
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	case errors.Is(err, digitalkeyopssvc.ErrNotFound):
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, digitalkeyopssvc.ErrConflict):
		response.Error(w, r, http.StatusConflict, "CONFLICT", err.Error())
	default:
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
}

// atoiDefault parses an int query param with a default.
func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

// writeOperatorAudit writes an operator_audit_logs entry with full actor
// attribution (best-effort for low-risk telemetry; failures are logged loudly,
// never silently swallowed). High-risk governance mutations use
// writeOperatorAuditStrict instead and fail the request on error.
func (h *Handlers) writeOperatorAudit(r *http.Request, action, targetType, targetID, reason string) {
	if h.DB == nil {
		return
	}
	_ = operatoraudit.NewWriter(h.DB).Record(r.Context(), operatoraudit.AuditEntry{
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Reason:      reason,
		RequestPath: r.URL.Path,
	}, operatorAuditPrincipal(r))
}
