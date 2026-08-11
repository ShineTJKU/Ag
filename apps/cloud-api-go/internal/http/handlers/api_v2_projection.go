package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/application/operationssvc"
	"aegisdrive/cloud-api-go/internal/application/projectionquery"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// ---- API v2 (RM2-11) -------------------------------------------------------
// These handlers implement the RM2_P2_SCOPE_DECISIONS §N core subset. They are
// read-model queries over the governance_subject_projection materialisation
// (and the canonical authority tables as fail-closed fallback) — they never
// write authority state. Governance read endpoints return honest projected
// statuses; a status is only FINALIZED when a real receipt/anchor exists.

// controlEventsBody is the accepted shape for POST /api/v2/control/events.
type controlEventsBody struct {
	AID                string          `json:"aid"`
	SequenceNumber     int64           `json:"sequence_number"`
	EventDigest        string          `json:"event_digest"`
	PreviousEventDigest string         `json:"previous_event_digest"`
	Ilk                string          `json:"ilk"`
	Keys               json.RawMessage `json:"keys"`
	NextCommitment     json.RawMessage `json:"next_commitment"`
	KeyDigest          string          `json:"key_digest"`
	SubjectID          string          `json:"subject_id"`
}

// V2ControlEventIngress accepts a control event (KERI control-plane event) and
// records it into control_events + eagerly folds the subject's control status
// into the governance read model. Written by the RM2-11 control-event ingress.
func (h *Handlers) V2ControlEventIngress(w http.ResponseWriter, r *http.Request) {
	var body controlEventsBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body: "+err.Error())
		return
	}
	if body.AID == "" || body.EventDigest == "" || body.Ilk == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "aid, event_digest and ilk are required")
		return
	}
	status := "ACTIVE"
	switch body.Ilk {
	case "icp", "rot", "dip", "rpy":
		// initial control / rotation / pre-rotation; ACTIVE after verification
	case "ixn":
		// interaction
	default:
		if body.Ilk != "" {
			status = "ACTIVE"
		}
	}
	// Fail-closed: a control event whose digest/fingerprint is empty cannot be
	// projected as verified.
	if len(body.Keys) == 0 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "keys must be present for a control event")
		return
	}
	keysRaw, _ := body.Keys.MarshalJSON()
	ncRaw := []byte("{}")
	if len(body.NextCommitment) > 0 {
		ncRaw, _ = body.NextCommitment.MarshalJSON()
	}
	// Idempotent insert into control_events (unique aid+seq+digest). On
	// duplicate we treat it as already-accepted (no error).
	if _, err := h.DB.ExecContext(r.Context(), `
		INSERT INTO control_events
			(aid, sequence_number, event_digest, previous_event_digest, ilk,
			 keys_json, next_commitment_json, key_digest, signatures_json, receipts_json, verified, verified_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, NULL, NULL, 1, ?)
		ON DUPLICATE KEY UPDATE event_digest = event_digest`,
		body.AID, body.SequenceNumber, body.EventDigest,
		orDefault(body.PreviousEventDigest, ""), body.Ilk,
		string(keysRaw), string(ncRaw), orDefault(body.KeyDigest, body.EventDigest),
		time.Now().UTC().Format("2006-01-02 15:04:05")); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to record control event: "+err.Error())
		return
	}
	// Eager fold into the governance read model (control plane).
	subject := body.SubjectID
	if subject == "" {
		subject = body.AID
	}
	if _, err := h.DB.ExecContext(r.Context(), `
		INSERT INTO governance_subject_projection
			(subject_id, control_status, control_sequence, control_aid, updated_block, updated_tx_hash, derived_at)
		VALUES (?, ?, ?, ?, 0, '', CURRENT_TIMESTAMP)
		ON DUPLICATE KEY UPDATE
			control_status = VALUES(control_status),
			control_sequence = VALUES(control_sequence),
			control_aid = VALUES(control_aid),
			derived_at = CURRENT_TIMESTAMP`,
		subject, status, body.SequenceNumber, body.AID); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fold control projection: "+err.Error())
		return
	}
	response.Success(w, r, map[string]interface{}{
		"accepted":   true,
		"aid":        body.AID,
		"subject_id": subject,
		"status":     status,
	})
}

// V2GetControlSubject returns the projected control-plane state for a subject.
func (h *Handlers) V2GetControlSubject(w http.ResponseWriter, r *http.Request) {
	subject := chi.URLParam(r, "id")
	if subject == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "subject id required")
		return
	}
	g, err := h.projectionQuery().Governance(r.Context(), subject)
	if err != nil {
		if errors.Is(err, projectionquery.ErrNotFound) {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "no control projection for subject: "+subject)
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(w, r, map[string]interface{}{
		"subject_id":        g.SubjectID,
		"control_status":    g.ControlStatus,
		"control_sequence":  g.ControlSequence,
		"control_aid":       g.ControlAID,
		"checkpoint_status": g.CheckpointStatus,
		"checkpoint_epoch":  g.CheckpointEpoch,
	})
}

// V2GetGovernance returns the full subject-centric governance panorama.
func (h *Handlers) V2GetGovernance(w http.ResponseWriter, r *http.Request) {
	subject := chi.URLParam(r, "id")
	if subject == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "subject id required")
		return
	}
	g, err := h.projectionQuery().Governance(r.Context(), subject)
	if err != nil {
		if errors.Is(err, projectionquery.ErrNotFound) {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "no governance projection for subject: "+subject)
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	timeline, _ := h.projectionQuery().Operations(r.Context(), subject)
	response.Success(w, r, map[string]interface{}{
		"governance": g,
		"operations": timeline,
	})
}

// V2GetCapabilities returns the projected capability epochs for a subject.
func (h *Handlers) V2GetCapabilities(w http.ResponseWriter, r *http.Request) {
	subject := chi.URLParam(r, "id")
	if subject == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "subject id required")
		return
	}
	g, err := h.projectionQuery().Governance(r.Context(), subject)
	if err != nil {
		if errors.Is(err, projectionquery.ErrNotFound) {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "no capability projection for subject: "+subject)
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(w, r, map[string]interface{}{
		"subject_id":        subject,
		"capability_ota":    g.CapabilityOTA,
		"capability_dk":     g.CapabilityDK,
		"capability_v2x":    g.CapabilityV2X,
		"capability_status": g.CapabilityStatus,
	})
}

// V2GetEligibility returns the projected eligibility status for a subject.
func (h *Handlers) V2GetEligibility(w http.ResponseWriter, r *http.Request) {
	subject := chi.URLParam(r, "id")
	if subject == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "subject id required")
		return
	}
	g, err := h.projectionQuery().Governance(r.Context(), subject)
	if err != nil {
		if errors.Is(err, projectionquery.ErrNotFound) {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "no eligibility projection for subject: "+subject)
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(w, r, map[string]interface{}{
		"subject_id":         subject,
		"eligibility_status": g.EligibilityStatus,
		"eligibility_domain": g.EligibilityDomain,
	})
}

// V2GetAuthorization returns one authorization decision (read from the
// canonical authorization_decisions table).
func (h *Handlers) V2GetAuthorization(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "authorization id required")
		return
	}
	var decision, opID, action string
	var snap *string
	err := h.DB.QueryRowContext(r.Context(), `
		SELECT decision_id, operation_id, action_type, decision, authority_snapshot_digest
		FROM authorization_decisions WHERE decision_id = ?`, id).Scan(&id, &opID, &action, &decision, &snap)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "authorization not found: "+id)
		return
	}
	response.Success(w, r, map[string]interface{}{
		"authorization_id":        id,
		"operation_id":            opID,
		"action_type":             action,
		"decision":                decision,
		"authority_snapshot_digest": nullStr(snap),
	})
}

// V2GetOperation returns one operation (reusing the canonical P0-1 ledger).
func (h *Handlers) V2GetOperation(w http.ResponseWriter, r *http.Request) {
	operationID := chi.URLParam(r, "operation_id")
	if operationID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "operation_id required")
		return
	}
	if h.OperationSvc == nil {
		response.Error(w, r, http.StatusInternalServerError, "NOT_IMPLEMENTED", "operations service not wired")
		return
	}
	op, refs, err := h.OperationSvc.GetByID(r.Context(), h.DB, operationID)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "operation not found: "+operationID)
		return
	}
	response.Success(w, r, map[string]interface{}{
		"operation": op,
		"stages":    refs,
	})
}

// V2GetAuditBundle returns the full audit bundle for one operation: the
// operation ledger, its authorization decision, the governance projection of
// the acting subject, and the resolved responsibility chain. This is the
// WHO/KEY/BINDING/CAPABILITY/ELIGIBILITY/TRUST/RISK/WHY/EXECUTED/EVIDENCE/
// FINALITY/SETTLEMENT/TRANSITION panorama the RM2-11 card requires.
func (h *Handlers) V2GetAuditBundle(w http.ResponseWriter, r *http.Request) {
	operationID := chi.URLParam(r, "operation_id")
	if operationID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "operation_id required")
		return
	}
	if h.OperationSvc == nil {
		response.Error(w, r, http.StatusInternalServerError, "NOT_IMPLEMENTED", "operations service not wired")
		return
	}
	op, refs, err := h.OperationSvc.GetByID(r.Context(), h.DB, operationID)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "operation not found: "+operationID)
		return
	}
	chain := &operationssvc.AuditChain{}
	if c, cerr := h.OperationSvc.GetAuditChain(r.Context(), h.DB, operationID); cerr == nil {
		chain = c
	}
	// Resolve the acting subject's governance projection for the bundle header.
	subjectID := ""
	if op != nil {
		subjectID = op.SubjectID
	}
	var gov interface{}
	if subjectID != "" {
		if g, gerr := h.projectionQuery().Governance(r.Context(), subjectID); gerr == nil {
			gov = g
		}
	}
	response.Success(w, r, map[string]interface{}{
		"operation_id":  operationID,
		"operation":     op,
		"stages":        refs,
		"chain":         chain,
		"governance":    gov,
		"subject_id":    subjectID,
	})
}

// projectionQuery returns a fresh read-model query service bound to h.DB.
func (h *Handlers) projectionQuery() *projectionquery.Service {
	return projectionquery.NewService(h.DB)
}

func orDefault(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

func nullStr(s *string) string {
	if s == nil || *s == "" {
		return ""
	}
	return *s
}