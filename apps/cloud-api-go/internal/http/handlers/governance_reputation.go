package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/application/reputationsvc"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// governance_reputation.go — Governance reputation API handlers.
//
// These endpoints expose the unified business-entity reputation model
// (vehicle / gateway / publisher / v2x source / device / operator). They are
// NOT Besu consensus node reputation — that is exposed via
// /governance/trusted-nodes.
//
// All endpoints are JWT-protected. ANCHORED honesty is enforced in the
// service layer.

// GetGovernanceReputation — GET /api/v1/governance/ops/reputation/{subject_id}
func (h *Handlers) GetGovernanceReputation(w http.ResponseWriter, r *http.Request) {
	if h.ReputationSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"reputation service not configured")
		return
	}
	subjectID := chi.URLParam(r, "subject_id")
	if subjectID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "subject_id required")
		return
	}
	st, err := h.ReputationSvc.GetReputation(r.Context(), h.DB, subjectID)
	if err != nil {
		writeReputationError(w, r, err)
		return
	}
	// Include recent events in the response.
	limit := atoiDefault(r.URL.Query().Get("event_limit"), 20)
	events, eventTotal, _ := h.ReputationSvc.ListReputationEvents(r.Context(), h.DB, subjectID, limit, 0)
	response.Success(w, r, map[string]interface{}{
		"subject_id":         st.SubjectID,
		"subject_type":       st.SubjectType,
		"score":              st.Score,
		"trust_level":        st.TrustLevel,
		"service_status":     st.ServiceStatus,
		"risk_level":         st.RiskLevel,
		"positive_count":     st.PositiveCount,
		"negative_count":     st.NegativeCount,
		"last_event_id":      st.LastEventID,
		"last_reason_code":   st.LastReasonCode,
		"last_updated_at":    st.LastUpdatedAt,
		"version":            st.Version,
		"recent_events":      events,
		"recent_events_total": eventTotal,
		// Chain checkpoint status — NOT_CONFIGURED means no contract support;
		// the API MUST NOT fabricate ANCHORED.
		"chain_checkpoint_status": "NOT_CONFIGURED",
	})
}

// ListGovernanceReputationEvents — GET /api/v1/governance/ops/reputation-events
func (h *Handlers) ListGovernanceReputationEvents(w http.ResponseWriter, r *http.Request) {
	if h.ReputationSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"reputation service not configured")
		return
	}
	subjectID := r.URL.Query().Get("subject_id")
	if subjectID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"subject_id query param required")
		return
	}
	limit := atoiDefault(r.URL.Query().Get("limit"), 100)
	offset := atoiDefault(r.URL.Query().Get("offset"), 0)
	events, total, err := h.ReputationSvc.ListReputationEvents(r.Context(), h.DB, subjectID, limit, offset)
	if err != nil {
		writeReputationError(w, r, err)
		return
	}
	response.Success(w, r, map[string]interface{}{
		"subject_id": subjectID,
		"total":      total,
		"limit":      limit,
		"offset":     offset,
		"items":      events,
	})
}

// CreateGovernanceReputationCheckpoint — POST /api/v1/governance/ops/reputation/{subject_id}/checkpoint
func (h *Handlers) CreateGovernanceReputationCheckpoint(w http.ResponseWriter, r *http.Request) {
	if h.ReputationSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"reputation service not configured")
		return
	}
	subjectID := chi.URLParam(r, "subject_id")
	if subjectID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "subject_id required")
		return
	}
	cp, err := h.ReputationSvc.CreateCheckpoint(r.Context(), h.DB, subjectID)
	if err != nil {
		writeReputationError(w, r, err)
		return
	}
	h.writeOperatorAudit(r, "governance.reputation.checkpoint", "subject", subjectID, cp.CheckpointID)
	response.Success(w, r, map[string]interface{}{
		"checkpoint_id":            cp.CheckpointID,
		"subject_id":               cp.SubjectID,
		"score":                    cp.Score,
		"trust_level":              cp.TrustLevel,
		"service_status":           cp.ServiceStatus,
		"event_count":              cp.EventCount,
		"anchor_status":            cp.AnchorStatus,
		"chain_checkpoint_status":  "NOT_CONFIGURED",
		"evidence_anchor_status":   "PENDING_ANCHOR",
		"on_chain_checked":         false,
		"on_chain_root_match":      false,
		"created_at":               cp.CreatedAt,
	})
}

// GetGovernanceReputationCheckpoint — GET /api/v1/governance/ops/reputation-checkpoints/{checkpoint_id}
func (h *Handlers) GetGovernanceReputationCheckpoint(w http.ResponseWriter, r *http.Request) {
	if h.ReputationSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"reputation service not configured")
		return
	}
	checkpointID := chi.URLParam(r, "checkpoint_id")
	if checkpointID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "checkpoint_id required")
		return
	}
	cp, err := h.ReputationSvc.GetCheckpoint(r.Context(), h.DB, checkpointID)
	if err != nil {
		writeReputationError(w, r, err)
		return
	}
	response.Success(w, r, map[string]interface{}{
		"checkpoint_id":           cp.CheckpointID,
		"subject_id":              cp.SubjectID,
		"score":                   cp.Score,
		"trust_level":             cp.TrustLevel,
		"service_status":          cp.ServiceStatus,
		"event_count":             cp.EventCount,
		"events_root":             cp.EventsRoot,
		"evidence_batch_id":       cp.EvidenceBatchID,
		"merkle_root":             cp.MerkleRoot,
		"anchor_status":           cp.AnchorStatus,
		"tx_hash":                 cp.TxHash,
		"block_number":            cp.BlockNumber,
		"on_chain_checked":        false, // NOT_CONFIGURED — no chain checkpoint contract
		"on_chain_root_match":     false,
		"chain_checkpoint_status": "NOT_CONFIGURED",
		"created_at":              cp.CreatedAt,
	})
}

// ApplyGovernanceReputationEvent — POST /api/v1/governance/ops/reputation/{subject_id}/event
// (Admin/test endpoint for manually applying a reputation event.)
func (h *Handlers) ApplyGovernanceReputationEvent(w http.ResponseWriter, r *http.Request) {
	if h.ReputationSvc == nil {
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED",
			"reputation service not configured")
		return
	}
	subjectID := chi.URLParam(r, "subject_id")
	if subjectID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "subject_id required")
		return
	}
	var payload struct {
		SubjectType    string  `json:"subject_type"`
		Domain         string  `json:"domain"`
		EventType      string  `json:"event_type"`
		ScoreDelta     float64 `json:"score_delta"`
		ReasonCode     string  `json:"reason_code"`
		SourceEventID  string  `json:"source_event_id"`
		IdempotencyKey string  `json:"idempotency_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if payload.IdempotencyKey == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"idempotency_key required (prevents double-deduction on retry)")
		return
	}
	st, rec, err := h.ReputationSvc.ApplyReputationEvent(r.Context(), h.DB, reputationsvc.ReputationEventInput{
		SubjectID:      subjectID,
		SubjectType:    payload.SubjectType,
		Domain:         payload.Domain,
		EventType:      payload.EventType,
		ScoreDelta:     payload.ScoreDelta,
		ReasonCode:     payload.ReasonCode,
		SourceEventID:  payload.SourceEventID,
		IdempotencyKey: payload.IdempotencyKey,
	})
	if err != nil {
		writeReputationError(w, r, err)
		return
	}
	h.writeOperatorAudit(r, "governance.reputation.event_applied", "subject", subjectID,
		"delta="+payload.ReasonCode)
	response.Success(w, r, map[string]interface{}{
		"state": st,
		"event": rec,
	})
}

// writeReputationError maps reputationsvc sentinel errors to HTTP status codes.
func writeReputationError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, reputationsvc.ErrTableMissing):
		response.Error(w, r, http.StatusNotImplemented, "BACKEND_REQUIRED", err.Error())
	case errors.Is(err, reputationsvc.ErrValidation):
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	case errors.Is(err, reputationsvc.ErrNotFound):
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", err.Error())
	default:
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
}
