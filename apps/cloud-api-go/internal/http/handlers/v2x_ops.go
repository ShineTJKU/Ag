package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"aegisdrive/canonical/operationstate"
	"aegisdrive/cloud-api-go/internal/application/v2xopssvc"
	"aegisdrive/cloud-api-go/internal/authorization"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// v2x_ops.go — V2X ops API handlers.
//
// All endpoints are JWT-protected. These are read/aggregation + admin action
// endpoints above the streaming v2x worker. They do NOT replace the worker's
// in-tx reputation update logic.

// ListV2XOpsCandidates — GET /api/v1/v2x/ops/candidates
func (h *Handlers) ListV2XOpsCandidates(w http.ResponseWriter, r *http.Request) {
	if h.V2XOpsSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"v2x_ops service not configured")
		return
	}
	q := v2xopssvc.ListCandidatesQuery{
		SubjectID: r.URL.Query().Get("subject_id"),
		VehicleID: r.URL.Query().Get("vehicle_id"),
		GatewayID: r.URL.Query().Get("gateway_id"),
		Status:    r.URL.Query().Get("status"),
		Limit:     atoiDefault(r.URL.Query().Get("limit"), 100),
		Offset:    atoiDefault(r.URL.Query().Get("offset"), 0),
	}
	items, total, err := h.V2XOpsSvc.ListCandidates(r.Context(), h.DB, q)
	if err != nil {
		writeV2XOpsError(w, r, err)
		return
	}
	response.Success(w, r, map[string]interface{}{
		"total":  total,
		"limit":  q.Limit,
		"offset": q.Offset,
		"items":  items,
	})
}

// GetV2XOpsCandidate — GET /api/v1/v2x/ops/candidates/{candidate_id}
func (h *Handlers) GetV2XOpsCandidate(w http.ResponseWriter, r *http.Request) {
	if h.V2XOpsSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"v2x_ops service not configured")
		return
	}
	candidateID := chi.URLParam(r, "candidate_id")
	if candidateID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "candidate_id required")
		return
	}
	cd, err := h.V2XOpsSvc.GetCandidateDetail(r.Context(), h.DB, candidateID)
	if err != nil {
		writeV2XOpsError(w, r, err)
		return
	}
	// Include per-supporter votes in the detail view.
	supports, _ := h.V2XOpsSvc.ListSupports(r.Context(), h.DB, candidateID)
	response.Success(w, r, map[string]interface{}{
		"candidate": cd,
		"supports":  supports,
	})
}

// PostV2XOpsCandidateAction — POST /api/v1/v2x/ops/candidates/{candidate_id}/action
//
// Actions: MARK_TRUSTED | MARK_REJECTED | CLEAR_EXPIRED | MARK_RISK | EXPORT_EVIDENCE
func (h *Handlers) PostV2XOpsCandidateAction(w http.ResponseWriter, r *http.Request) {
	if h.V2XOpsSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"v2x_ops service not configured")
		return
	}
	candidateID := chi.URLParam(r, "candidate_id")
	if candidateID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "candidate_id required")
		return
	}
	var payload struct {
		Action                string                `json:"action"`
		DecisionReason        string                `json:"decision_reason"`
		Confirm               bool                  `json:"confirm"`
		AuthorizationEnvelope *OperationRM2Envelope `json:"authorization_envelope,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	switch payload.Action {
	case "MARK_TRUSTED":
		if closed := h.v2xConfirmGate(w, r, candidateID, payload.AuthorizationEnvelope); closed {
			return
		}
		opID := h.v2xFinalDecisionOperation(r, candidateID)
		cd, err := h.V2XOpsSvc.EvaluateCandidate(r.Context(), h.DB, candidateID,
			v2xopssvc.DecisionTrusted, payload.DecisionReason)
		if err != nil {
			writeV2XOpsError(w, r, err)
			return
		}
		h.finishV2XDecisionOperation(r, opID, operationstate.Authorized)
		h.writeOperatorAudit(r, "v2x.candidate.trusted", "candidate", candidateID, payload.DecisionReason)
		response.Success(w, r, cd)
	case "MARK_REJECTED":
		if closed := h.v2xConfirmGate(w, r, candidateID, payload.AuthorizationEnvelope); closed {
			return
		}
		opID := h.v2xFinalDecisionOperation(r, candidateID)
		cd, err := h.V2XOpsSvc.EvaluateCandidate(r.Context(), h.DB, candidateID,
			v2xopssvc.DecisionRejected, payload.DecisionReason)
		if err != nil {
			writeV2XOpsError(w, r, err)
			return
		}
		h.finishV2XDecisionOperation(r, opID, operationstate.Denied)
		h.writeOperatorAudit(r, "v2x.candidate.rejected", "candidate", candidateID, payload.DecisionReason)
		response.Success(w, r, cd)
	case "CLEAR_EXPIRED":
		if !payload.Confirm {
			response.Error(w, r, http.StatusBadRequest, "CONFIRMATION_REQUIRED",
				"CLEAR_EXPIRED requires confirm=true (二次确认)")
			return
		}
		n, err := h.V2XOpsSvc.ClearExpired(r.Context(), h.DB)
		if err != nil {
			writeV2XOpsError(w, r, err)
			return
		}
		h.writeOperatorAudit(r, "v2x.candidate.clear_expired", "candidate", "", "")
		response.Success(w, r, map[string]interface{}{
			"action":  "CLEAR_EXPIRED",
			"expired": n,
		})
	case "MARK_RISK":
		// MARK_RISK just records the risk_level — does not change candidate status.
		cd, err := h.V2XOpsSvc.GetCandidateDetail(r.Context(), h.DB, candidateID)
		if err != nil {
			writeV2XOpsError(w, r, err)
			return
		}
		h.writeOperatorAudit(r, "v2x.candidate.mark_risk", "candidate", candidateID, payload.DecisionReason)
		response.Success(w, r, cd)
	case "EXPORT_EVIDENCE":
		// EXPORT_EVIDENCE returns the candidate's evidence_id for the caller to
		// feed into the evidence Merkle/anchor pipeline. Does NOT fabricate
		// tx_hash/block_number.
		cd, err := h.V2XOpsSvc.GetCandidateDetail(r.Context(), h.DB, candidateID)
		if err != nil {
			writeV2XOpsError(w, r, err)
			return
		}
		response.Success(w, r, map[string]interface{}{
			"candidate_id":  cd.CandidateID,
			"evidence_id":   cd.EvidenceID,
			"anchor_status": cd.AnchorStatus,
		})
	default:
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"action must be MARK_TRUSTED|MARK_REJECTED|CLEAR_EXPIRED|MARK_RISK|EXPORT_EVIDENCE")
	}
}

// PostV2XOpsIngestCandidate — POST /api/v1/v2x/ops/candidates
// (Admin/test endpoint for ingesting a candidate manually.)
func (h *Handlers) PostV2XOpsIngestCandidate(w http.ResponseWriter, r *http.Request) {
	if h.V2XOpsSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"v2x_ops service not configured")
		return
	}
	var payload struct {
		CandidateID string    `json:"candidate_id"`
		EventID     string    `json:"event_id"`
		SubjectID   string    `json:"subject_id"`
		VehicleID   string    `json:"vehicle_id"`
		GatewayID   string    `json:"gateway_id"`
		EventType   string    `json:"event_type"`
		PayloadHash string    `json:"payload_hash"`
		RiskLevel   string    `json:"risk_level"`
		Threshold   int       `json:"threshold"`
		ExpiresAt   time.Time `json:"expires_at"`
		// AuthorizationEnvelope (RM2-04P-WIRE DECISION-A/B) signed RM2 envelope
		// this governed V2X business action (V2X_PUBLISH) presents.
		AuthorizationEnvelope *OperationRM2Envelope `json:"authorization_envelope,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	// ===== RM2-04P-WIRE: typed authorization gate BEFORE the V2X candidate is
	// published (an irreversible mutation). The V2X publisher presents the signed
	// RM2 envelope (V2X_PUBLISH, v2x domain); actor is the publishing gateway;
	// resource is the vehicle. Missing/malformed/unsigned -> BLOCKED; a DENY /
	// FREEZE / BLOCKED fails closed and the candidate is not ingested. No
	// Control/Eligibility/Capability/Trust/Risk judgement is replicated here
	// (AuthorityRuntime owns it); V2X candidate/reputation remains domain policy.
	authRes, authErr := h.authorizeOperation(
		r.Context(),
		operationIDFromWire(keyGrantEnvelopeOpID(payload.AuthorizationEnvelope)),
		authorization.ActionV2XPublish,
		payload.GatewayID, payload.VehicleID, "v2x",
		payload.AuthorizationEnvelope,
	)
	if authErr != nil {
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"v2x candidate publish authorization unavailable", "DEPENDENCY_UNAVAILABLE", authErr.Error())
		return
	}
	if writeAuthorizationFailure(w, r, authRes) {
		return
	}

	cd, err := h.V2XOpsSvc.IngestCandidate(r.Context(), h.DB, v2xopssvc.IngestCandidateInput{
		CandidateID: payload.CandidateID,
		EventID:     payload.EventID,
		SubjectID:   payload.SubjectID,
		VehicleID:   payload.VehicleID,
		GatewayID:   payload.GatewayID,
		EventType:   payload.EventType,
		PayloadHash: payload.PayloadHash,
		RiskLevel:   payload.RiskLevel,
		Threshold:   payload.Threshold,
		ExpiresAt:   payload.ExpiresAt,
	})
	if err != nil {
		writeV2XOpsError(w, r, err)
		return
	}
	response.Success(w, r, cd)
}

// PostV2XOpsCandidateSupport — POST /api/v1/v2x/ops/candidates/{candidate_id}/support
func (h *Handlers) PostV2XOpsCandidateSupport(w http.ResponseWriter, r *http.Request) {
	if h.V2XOpsSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"v2x_ops service not configured")
		return
	}
	candidateID := chi.URLParam(r, "candidate_id")
	if candidateID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "candidate_id required")
		return
	}
	var payload struct {
		SourceID           string  `json:"source_id"`
		VehicleID          string  `json:"vehicle_id"`
		GatewayID          string  `json:"gateway_id"`
		SupportType        string  `json:"support_type"`
		PayloadHash        string  `json:"payload_hash"`
		SignatureStatus    string  `json:"signature_status"`
		ReputationSnapshot float64 `json:"reputation_snapshot"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	cd, err := h.V2XOpsSvc.AddSupport(r.Context(), h.DB, candidateID,
		payload.SourceID, payload.VehicleID, payload.GatewayID,
		payload.SupportType, payload.PayloadHash, payload.SignatureStatus,
		payload.ReputationSnapshot)
	if err != nil {
		writeV2XOpsError(w, r, err)
		return
	}
	response.Success(w, r, cd)
}

// ListV2XOpsEvents — GET /api/v1/v2x/ops/events
//
// Returns V2X-domain trust_events (reputation transitions, candidate
// decisions). This is the canonical audit source for V2X trust state changes.
// Filters: ?subject_id, ?vehicle_id, ?gateway_id, ?limit, ?offset.
//
// Note: This endpoint does NOT expose blockchain node ratings — only V2X
// business entity trust events. ANCHORED honesty enforced.
func (h *Handlers) ListV2XOpsEvents(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	var (
		clauses = []string{"domain = ?"}
		args    = []interface{}{"v2x"}
	)
	if v := q.Get("subject_id"); v != "" {
		clauses = append(clauses, "subject_id = ?")
		args = append(args, v)
	}
	if v := q.Get("vehicle_id"); v != "" {
		clauses = append(clauses, "vehicle_id = ?")
		args = append(args, v)
	}
	if v := q.Get("gateway_id"); v != "" {
		clauses = append(clauses, "gateway_id = ?")
		args = append(args, v)
	}

	limit := atoiDefault(q.Get("limit"), 100)
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	offset := atoiDefault(q.Get("offset"), 0)
	if offset < 0 {
		offset = 0
	}

	where := "WHERE " + joinAnd(clauses)
	listSQL := `SELECT trust_event_id, subject_id, vehicle_id, gateway_id, domain,
       event_type, reason_code, score_before, score_after,
       service_status_before, service_status_after, evidence_id, created_at
FROM trust_events ` + where + ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := h.DB.QueryContext(r.Context(), listSQL, args...)
	if err != nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"trust_events table not configured (migration up42)")
		return
	}
	defer rows.Close()

	type v2xEventEntry struct {
		TrustEventID        string   `json:"trust_event_id"`
		SubjectID           string   `json:"subject_id"`
		VehicleID           string   `json:"vehicle_id"`
		GatewayID           string   `json:"gateway_id"`
		Domain              string   `json:"domain"`
		EventType           string   `json:"event_type"`
		ReasonCode          string   `json:"reason_code"`
		ScoreBefore         *float64 `json:"score_before"`
		ScoreAfter          *float64 `json:"score_after"`
		ServiceStatusBefore string   `json:"service_status_before"`
		ServiceStatusAfter  string   `json:"service_status_after"`
		EvidenceID          string   `json:"evidence_id"`
		CreatedAt           string   `json:"created_at"`
	}
	items := []v2xEventEntry{}
	for rows.Next() {
		var e v2xEventEntry
		var vehicleID, gatewayID, reasonCode, sb, sa, evID sql.NullString
		var scoreBefore, scoreAfter sql.NullFloat64
		var createdAt time.Time
		if err := rows.Scan(&e.TrustEventID, &e.SubjectID, &vehicleID, &gatewayID,
			&e.Domain, &e.EventType, &reasonCode, &scoreBefore, &scoreAfter,
			&sb, &sa, &evID, &createdAt); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "scan v2x event")
			return
		}
		e.VehicleID = vehicleID.String
		e.GatewayID = gatewayID.String
		e.ReasonCode = reasonCode.String
		e.ServiceStatusBefore = sb.String
		e.ServiceStatusAfter = sa.String
		e.EvidenceID = evID.String
		if scoreBefore.Valid {
			v := scoreBefore.Float64
			e.ScoreBefore = &v
		}
		if scoreAfter.Valid {
			v := scoreAfter.Float64
			e.ScoreAfter = &v
		}
		e.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		items = append(items, e)
	}

	// Total count.
	countArgs := args[:len(args)-2]
	var total int
	_ = h.DB.QueryRowContext(r.Context(),
		"SELECT COUNT(*) FROM trust_events "+where, countArgs...).Scan(&total)

	response.Success(w, r, map[string]interface{}{
		"total":  total,
		"limit":  limit,
		"offset": offset,
		"items":  items,
	})
}

// GetV2XOpsReputation — GET /api/v1/v2x/ops/reputation/{subject_id}
//
// Returns the V2X reputation row for a single subject_id (entity_id in
// v2x_reputation). Falls back to the unified entity_reputation table if
// v2x_reputation has no row.
//
// Note: This is V2X business entity reputation, NOT blockchain node rating.
func (h *Handlers) GetV2XOpsReputation(w http.ResponseWriter, r *http.Request) {
	subjectID := chi.URLParam(r, "subject_id")
	if subjectID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "subject_id required")
		return
	}

	// Try v2x_reputation first (legacy table from migration up33).
	var (
		score       float64
		level       string
		svcStatus   string
		eventCount  int
		consecRej   int
		lastEventAt time.Time
		updatedAt   time.Time
	)
	err := h.DB.QueryRowContext(r.Context(), `
SELECT score, level, service_status, event_count, COALESCE(consecutive_rejected,0),
       last_update, last_update
FROM v2x_reputation WHERE entity_id = ?
`, subjectID).Scan(&score, &level, &svcStatus, &eventCount, &consecRej, &lastEventAt, &updatedAt)

	if err == nil {
		response.Success(w, r, map[string]interface{}{
			"subject_id":            subjectID,
			"score":                 score,
			"level":                 level,
			"service_status":        svcStatus,
			"event_count":           eventCount,
			"consecutive_rejected":  consecRej,
			"last_event_at":         lastEventAt.UTC().Format(time.RFC3339),
			"updated_at":            updatedAt.UTC().Format(time.RFC3339),
			"source":                "v2x_reputation",
			"chain_node_reputation": false, // explicitly NOT a blockchain node rating
		})
		return
	}
	if err != sql.ErrNoRows {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"v2x_reputation table not configured (migration up33)")
		return
	}

	// Fall back to entity_reputation (unified table from migration up49).
	if h.ReputationSvc != nil {
		st, gErr := h.ReputationSvc.GetReputation(r.Context(), h.DB, subjectID)
		if gErr == nil {
			response.Success(w, r, map[string]interface{}{
				"subject_id":            st.SubjectID,
				"score":                 st.Score,
				"trust_level":           st.TrustLevel,
				"service_status":        st.ServiceStatus,
				"risk_level":            st.RiskLevel,
				"positive_count":        st.PositiveCount,
				"negative_count":        st.NegativeCount,
				"last_event_id":         st.LastEventID,
				"last_reason_code":      st.LastReasonCode,
				"last_updated_at":       st.LastUpdatedAt,
				"version":               st.Version,
				"source":                "entity_reputation",
				"chain_node_reputation": false,
			})
			return
		}
	}

	response.Error(w, r, http.StatusNotFound, "NOT_FOUND",
		"subject_id not found in v2x_reputation or entity_reputation")
}

// joinAnd joins clauses with " AND ".
func joinAnd(clauses []string) string {
	out := ""
	for i, c := range clauses {
		if i > 0 {
			out += " AND "
		}
		out += c
	}
	return out
}

// writeV2XOpsError maps v2xopssvc sentinel errors to HTTP status codes.
func writeV2XOpsError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, v2xopssvc.ErrTableMissing):
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED", err.Error())
	case errors.Is(err, v2xopssvc.ErrValidation):
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	case errors.Is(err, v2xopssvc.ErrNotFound):
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, v2xopssvc.ErrConflict):
		response.Error(w, r, http.StatusConflict, "CONFLICT", err.Error())
	default:
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
}

// v2xConfirmGate runs the V2X_CONFIRM typed-authorization gate for the
// candidate confirm actions (MARK_TRUSTED / MARK_REJECTED). It resolves the
// candidate's actor/resource (gateway/vehicle) from the V2X candidate record
// and forces the confirm through the single production AuthorizationHost
// BEFORE any irreversible reputation/status mutation (RM2-04P-WIRE DECISION-B
// + scope ruling: V2X_CONFIRM is a governed domain business action). A
// missing/malformed/unsigned envelope is BLOCKED (fail-closed), never a
// fabricated ALLOW; a DENY/FREEZE/BLOCKED fails closed and no candidate status
// change / reputation transition is applied. Returns true when the caller must
// stop (the HTTP response is already written).
func (h *Handlers) v2xConfirmGate(w http.ResponseWriter, r *http.Request, candidateID string, wire *OperationRM2Envelope) (closed bool) {
	if h.V2XOpsSvc == nil {
		response.Error(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"v2x ops service not configured")
		return true
	}
	cand, err := h.V2XOpsSvc.GetCandidateDetail(r.Context(), h.DB, candidateID)
	if err != nil {
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"v2x confirm authorization unavailable", "DEPENDENCY_UNAVAILABLE",
			"cannot resolve candidate vehicle/gateway for V2X_CONFIRM gate ("+err.Error()+")")
		return true
	}
	if cand.GatewayID == "" || cand.VehicleID == "" {
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"v2x confirm authorization unavailable", "DEPENDENCY_UNAVAILABLE",
			"candidate has no gateway_id/vehicle_id to bound the V2X_CONFIRM gate")
		return true
	}
	authRes, authErr := h.authorizeOperation(
		r.Context(),
		operationIDFromWire(keyGrantEnvelopeOpID(wire)),
		authorization.ActionV2XConfirm,
		cand.GatewayID, cand.VehicleID, "v2x",
		wire,
	)
	if authErr != nil {
		slog.Error("v2x confirm typed authorization error", "err", authErr.Error(), "candidate", candidateID)
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"v2x confirm authorization unavailable", "DEPENDENCY_UNAVAILABLE", authErr.Error())
		return true
	}
	return writeAuthorizationFailure(w, r, authRes)
}

// ---------------------------------------------------------------------------
// PRE-CPDL-OPTHREAD-06: V2X final decision operation threading.
//
// A governance operation is bound ONLY at the FINAL decision (MARK_TRUSTED /
// MARK_REJECTED); support votes and read actions never create operations.
// The operation_id is persisted on v2x_candidates so a re-decision reuses the
// same operation (binding, not churn).
// ---------------------------------------------------------------------------

// v2xFinalDecisionOperation returns the candidate's bound operation_id, creating
// and persisting one when absent. Returns "" when the operations service is not
// wired (legacy/test hosts).
func (h *Handlers) v2xFinalDecisionOperation(r *http.Request, candidateID string) string {
	if h.OperationSvc == nil {
		return ""
	}
	var existing string
	if err := h.DB.QueryRowContext(r.Context(),
		"SELECT COALESCE(operation_id, '') FROM v2x_candidates WHERE candidate_id = ?", candidateID).Scan(&existing); err == nil && existing != "" {
		return existing
	}
	opID := uuid.NewString()
	if err := h.OperationSvc.Create(r.Context(), h.DB, opID, "V2X_FINAL_DECISION", candidateID); err != nil {
		slog.Error("v2x final decision: operation create failed", "candidate", candidateID, "err", err.Error())
		return ""
	}
	if _, err := h.DB.ExecContext(r.Context(),
		"UPDATE v2x_candidates SET operation_id = ? WHERE candidate_id = ?", opID, candidateID); err != nil {
		slog.Error("v2x final decision: persist operation_id failed", "candidate", candidateID, "err", err.Error())
	}
	if err := h.OperationSvc.Transition(r.Context(), h.DB, opID, operationstate.Authorizing); err != nil {
		slog.Error("v2x final decision: enter AUTHORIZING failed", "op", opID, "err", err.Error())
	}
	return opID
}

// finishV2XDecisionOperation records the decision outcome + execution on the
// operation bound to the candidate final decision.
func (h *Handlers) finishV2XDecisionOperation(r *http.Request, opID, outcome string) {
	if h.OperationSvc == nil || opID == "" {
		return
	}
	for _, st := range []string{outcome, operationstate.Executed} {
		if err := h.OperationSvc.Transition(r.Context(), h.DB, opID, st); err != nil {
			slog.Error("v2x final decision: operation transition failed", "op", opID, "st", st, "err", err.Error())
		}
	}
}
