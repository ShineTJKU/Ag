package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/canonical"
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
//
// PRE-CPDL-KERI-02-RM1 (KERI-R1 repair): the caller supplies the COMPLETE
// KERI verification envelope — the exact event bytes plus indexed signature
// material — NOT a flattened event digest. The Cloud API must not reconstruct
// a KERI event from trusted-looking scalar fields: SAID, serialization and
// signature verification depend on the real event material.
//
// The old flattened fields (sequence_number/event_digest/ilk/keys/...) are
// rejected with an explicit 400 KERI_EVENT_MATERIAL_REQUIRED — the relay
// never silently accepts both shapes and picks whichever succeeds.
type controlEventsBody struct {
	AID        string              `json:"aid"`
	Event      json.RawMessage     `json:"event"`
	Signatures []canonical.KeriSigWire `json:"signatures"`
	Receipts   []json.RawMessage   `json:"receipts"`
	SubjectID  string              `json:"subject_id,omitempty"`

	// Legacy flattened fields (rejected when present without event).
	SequenceNumber     int64           `json:"sequence_number,omitempty"`
	EventDigest        string          `json:"event_digest,omitempty"`
	PreviousEventDigest string         `json:"previous_event_digest,omitempty"`
	Ilk                string          `json:"ilk,omitempty"`
	Keys               json.RawMessage `json:"keys,omitempty"`
	NextCommitment     json.RawMessage `json:"next_commitment,omitempty"`
	KeyDigest          string          `json:"key_digest,omitempty"`
}

// V2ControlEventIngress accepts a control event (KERI control-plane event)
// and forwards it to the KERI verifier authority for REAL verification.
//
// PRE-CPDL-KERI-02 (authority invariants): the Cloud API is NOT a KERI
// authority. It NEVER sets verified=1 itself and NEVER writes derived control
// state (control_events / control_states / governance_subject_projection)
// directly. Verified state can only originate from a real KEL commit inside
// the KERI verifier (keri-verifier-go, which projects the verified verdict
// into the derived control read state through its VerifiedControlStateSink).
// This handler only relays the request and reports the verifier's verdict.
func (h *Handlers) V2ControlEventIngress(w http.ResponseWriter, r *http.Request) {
	var body controlEventsBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body: "+err.Error())
		return
	}

	// RM1: reject the legacy flattened shape explicitly. The relay forwards
	// the complete KERI verification envelope only; a flattened body lacks
	// event bytes and signatures, so no cryptographic verification is
	// possible. Accepting it (or silently converting) would preserve the
	// ambiguous authority semantics that KERI-R1 introduced.
	if len(body.Event) == 0 {
		response.Error(w, r, http.StatusBadRequest, "KERI_EVENT_MATERIAL_REQUIRED",
			"control event requires the complete KERI event material (event + signatures); the legacy flattened body is not accepted")
		return
	}
	if len(body.Signatures) == 0 {
		response.Error(w, r, http.StatusBadRequest, "KERI_EVENT_MATERIAL_REQUIRED",
			"control event requires indexed signatures")
		return
	}

	// RM1 §7: subject binding must use a trusted AID↔subject mapping. This
	// repository has NO trustworthy mapping table (KERI-02 finding), so the
	// relay fails closed unless the caller binds the subject to the AID
	// itself. A caller-provided subject_id that differs from the AID is never
	// sufficient to rebind the AID to another subject.
	subject := body.SubjectID
	if subject == "" {
		subject = body.AID
	} else if subject != body.AID {
		response.Error(w, r, http.StatusBadRequest, "SUBJECT_AID_MISMATCH",
			"no trusted aid<->subject mapping exists; subject_id must equal the aid (or be omitted)")
		return
	}

	verifierURL := "http://127.0.0.1:8600"
	if h.Config != nil && h.Config.KeriVerifierURL != "" {
		verifierURL = h.Config.KeriVerifierURL
	}

	// Forward the COMPLETE verification envelope to the KERI verifier. The
	// verifier performs the real KERI validation (parsing / SAID / signature
	// / threshold / sequence / prior / next-commitment / fork / recovery)
	// and, ONLY after a valid KEL commit, projects the verified verdict into
	// control_events/control_states via its VerifiedControlStateSink. A
	// missing/unreachable verifier fails closed: no accepted event, no
	// derived state.
	env := canonical.KeriWireEnvelope{
		AID:        body.AID,
		Event:      body.Event,
		Signatures: body.Signatures,
		Receipts:   body.Receipts,
		SubjectID:  subject,
	}
	payload, err := json.Marshal(env)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "marshal control event: "+err.Error())
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, verifierURL+"/v1/events/verify", bytes.NewReader(payload))
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "build verifier request: "+err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.keriHTTPClient().Do(req)
	if err != nil {
		// Fail closed: verifier unreachable means no verification happened.
		response.Error(w, r, http.StatusServiceUnavailable, "KERI_VERIFIER_UNAVAILABLE",
			"control event not accepted: KERI verifier unreachable: "+err.Error())
		return
	}
	defer resp.Body.Close()
	var verdict map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&verdict); err != nil {
		response.Error(w, r, http.StatusServiceUnavailable, "KERI_VERIFIER_ERROR",
			"control event not accepted: invalid verifier response")
		return
	}
	valid, _ := verdict["valid"].(bool)
	if !valid {
		reason, _ := verdict["reason"].(string)
		if reason == "" {
			reason = "verifier rejected the control event"
		}
		detail, _ := verdict["detail"].(string)
		if detail != "" {
			reason = reason + ": " + detail
		}
		// The verifier already persisted NO trusted mutation for an invalid
		// event. Report the honest rejection.
		response.Error(w, r, http.StatusBadRequest, "KERI_REJECTED", reason)
		return
	}

	// Verified by the KERI authority. The derived control state
	// (control_events / control_states / projection) was written by the
	// verifier's VerifiedControlStateSink after the real KEL commit. This
	// handler performs no trusted-state mutation.
	response.Success(w, r, map[string]interface{}{
		"accepted":   true,
		"aid":        body.AID,
		"subject_id": subject,
		"status":     verdict["status"],
	})
}

// keriHTTPClient returns a short-timeout client used only to relay control
// events to the KERI verifier. Kept as a method so tests can override it if
// needed; production uses the default.
func (h *Handlers) keriHTTPClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Second}
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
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