package keri

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"aegisdrive/canonical"
	"aegisdrive/cloud-workers-go/internal/controlstate"
)

// G7 HTTP compatibility layer (ADR-011 G7).
//
// Implements the Python keri-verifier HTTP API surface (falcon) with
// byte-compatible request/response JSON and stable error mapping
// (G7-HTTP-ORACLE H1-H6). The API contract is the Python surface, NOT the Go
// internal error strings.
//
// Stable error mapping (H6):
//
//	internal error            → API error code          → HTTP status
//	KERIError(reason)         → reason                  → 400
//	  CONTROL_FORKED          → "CONTROL_FORKED"        → 400
//	  AUTH_SIGNATURE_INVALID  → "AUTH_SIGNATURE_INVALID" → 400
//	  AID_UNKNOWN             → "AID_UNKNOWN"           → 404 (state endpoint)
//	non-KERI exception        → "AUTH_SIGNATURE_INVALID" (fallback) → 400
//	malformed JSON body       → "INVALID_BODY"          → 400
//	non-qb64 aid              → "INVALID_AID"           → 400

// VerifierAPI is the HTTP handler bundle for the KERI verifier.
type VerifierAPI struct {
	engine *APIEngine
}

// APIEngine wraps a durable KEL store behind the verifier operations.
//
// PRE-CPDL-KERI-02: the engine is the single KERI authority. After every
// VALID KEL commit it projects the verified verdict into the derived control
// read state (control_events/control_states) through the optional
// VerifiedControlStateSink. The sink is the ONLY production writer of the
// derived control state; no HTTP handler ever sets verified=1 itself.
type APIEngine struct {
	store *DurableKELStore
	sink  controlstate.VerifiedControlStateSink
}

// NewVerifierAPI builds the API over a MySQL-backed durable store.
func NewVerifierAPI(db *sql.DB) (*VerifierAPI, error) {
	ds, err := NewDurableKELStore(db)
	if err != nil {
		return nil, err
	}
	return &VerifierAPI{engine: &APIEngine{store: ds}}, nil
}

// NewVerifierAPIWithSink builds the API over a MySQL-backed durable store and
// wires the VerifiedControlStateSink: after every valid KEL commit the engine
// projects the verified verdict into control_events/control_states. This is
// the PRE-CPDL-KERI-02 production wiring (keri-verifier-go main).
func NewVerifierAPIWithSink(db *sql.DB, sink controlstate.VerifiedControlStateSink) (*VerifierAPI, error) {
	ds, err := NewDurableKELStore(db)
	if err != nil {
		return nil, err
	}
	return &VerifierAPI{engine: &APIEngine{store: ds, sink: sink}}, nil
}

// NewVerifierAPIWithStore builds the API over an existing durable store.
func NewVerifierAPIWithStore(ds *DurableKELStore) *VerifierAPI {
	return &VerifierAPI{engine: &APIEngine{store: ds}}
}

// SetSink wires (or replaces) the verified-control-state sink. Test/embedded
// deployments may leave it nil (verifier-only, no derived projection).
func (e *APIEngine) SetSink(sink controlstate.VerifiedControlStateSink) {
	e.sink = sink
}

// projectVerified records a verified KEL commit into the derived control read
// state. Called ONLY after a successful Apply* (real KEL commit). A sink
// write failure is surfaced so the caller can fail the request honestly —
// retry is idempotent (KEL replay + RecordVerified replay).
func (e *APIEngine) projectVerified(ctx context.Context, st *KELState, subjectID string) error {
	if e.sink == nil {
		return nil
	}
	ev := controlstate.VerifiedControlEvent{
		AID:                st.AID,
		Ilk:                st.Ilk,
		Sequence:           st.Seq,
		EventDigest:        st.LastDigest,
		Status:             controlstate.Status(st.Status),
		Keys:               append([]string(nil), st.Keys...),
		KeyDigest:          keyDigestOf(st),
		NextKeyCommitment:  nextCommitmentList(st),
		WitnessStateDigest: witnessStateDigestOf(st),
		SubjectID:          subjectID,
	}
	if err := e.sink.RecordVerified(ctx, []controlstate.VerifiedControlEvent{ev}); err != nil {
		return fmt.Errorf("keri: project verified control state: %w", err)
	}
	return nil
}

// --- request/response types (Python-compatible wire schema) -------------------
//
// PRE-CPDL-KERI-02-RM1 (KERI-R1 repair): the Cloud API relay and this
// verifier must share ONE canonical wire contract. The transport DTO shape is
// defined once in packages/canonical (KeriWireEnvelope); verifyRequest keeps
// the package-internal struct (used by verify/recover logic) but its field
// types now reference the canonical signature wire type so the encoded JSON
// is byte-identical to what the Cloud API relay produces.

type verifyRequest struct {
	AID        string                `json:"aid"`
	Event      json.RawMessage       `json:"event"`
	Signatures []canonical.KeriSigWire `json:"signatures"`
	Receipts   []json.RawMessage     `json:"receipts"`
	// SubjectID is OPTIONAL (PRE-CPDL-KERI-02): the governance subject the
	// verified event is projected under (control_states.subject_id). The
	// ingress resolves it from an existing aid<->subject mapping and falls
	// back to the AID itself — the verifier never fabricates a binding.
	SubjectID string `json:"subject_id,omitempty"`
}

// sigWire is retained as an alias for the canonical indexed-signature wire
// type (kept for the recoverRequest path and any legacy call sites).
type sigWire = canonical.KeriSigWire

// receiptWire is the Python _validate_receipts wire form.
type receiptWire struct {
	Witness string `json:"witness"`
	Raw     string `json:"raw"`
	Index   int    `json:"index"`
	Digest  string `json:"digest"`
}

type recoverRequest struct {
	Event      json.RawMessage   `json:"event"`
	Signatures []sigWire         `json:"signatures"`
	Receipts   []json.RawMessage `json:"receipts"`
	// SubjectID is OPTIONAL — see verifyRequest.
	SubjectID string `json:"subject_id,omitempty"`
}

// now returns the Python-compatible timestamp format.
func now() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05Z")
}

// apiError is the fail-closed 400/404 response envelope.
type apiError struct {
	Valid       *bool  `json:"valid,omitempty"`
	Error       string `json:"error,omitempty"`
	AID         string `json:"aid,omitempty"`
	Reason      string `json:"reason,omitempty"`
	Detail      string `json:"detail,omitempty"`
	Status      string `json:"status,omitempty"`
	ValidatedAt string `json:"verified_at,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// --- route dispatch -----------------------------------------------------------

// Handler returns the root http.Handler with the three endpoints mounted.
func (a *VerifierAPI) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/events/verify", a.handleVerify)
	mux.HandleFunc("/v1/aids/", a.handleAIDSub)
	return mux
}

// handleAIDSub routes /v1/aids/{aid}/state and /v1/aids/{aid}/recover.
func (a *VerifierAPI) handleAIDSub(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/aids/")
	parts := strings.Split(rest, "/")
	if len(parts) < 2 {
		writeJSON(w, http.StatusNotFound, apiError{Error: "NOT_FOUND"})
		return
	}
	aid := parts[0]
	sub := parts[1]
	switch sub {
	case "state":
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "METHOD_NOT_ALLOWED"})
			return
		}
		a.handleState(w, r, aid)
	case "recover":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "METHOD_NOT_ALLOWED"})
			return
		}
		a.handleRecover(w, r, aid)
	default:
		writeJSON(w, http.StatusNotFound, apiError{Error: "NOT_FOUND"})
	}
}

// isQB64 is the Go equivalent of Python _is_qb64 (44-char qb64 identifier).
func isQB64(s string) bool {
	if len(s) != 44 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z') && !(c >= 'a' && c <= 'z') && !(c >= '0' && c <= '9') && c != '-' && c != '_' {
			return false
		}
	}
	return true
}

// --- POST /v1/events/verify ---------------------------------------------------

func (a *VerifierAPI) handleVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "METHOD_NOT_ALLOWED"})
		return
	}
	var req verifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Valid: boolPtr(false), Reason: "INVALID_BODY"})
		return
	}
	aid := req.AID
	if aid == "" {
		// extract from event.i / event.pre
		var ev map[string]interface{}
		if err := json.Unmarshal(req.Event, &ev); err == nil {
			if i, ok := ev["i"].(string); ok {
				aid = i
			} else if p, ok := ev["pre"].(string); ok {
				aid = p
			}
		}
	}
	if !isQB64(aid) {
		writeJSON(w, http.StatusBadRequest, apiError{Valid: boolPtr(false), Reason: "INVALID_AID", AID: aid})
		return
	}
	resp, status := a.engine.verify(r.Context(), aid, req)
	writeJSON(w, status, resp)
}

// --- GET /v1/aids/{aid}/state -------------------------------------------------

func (a *VerifierAPI) handleState(w http.ResponseWriter, r *http.Request, aid string) {
	if !isQB64(aid) {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "INVALID_AID", AID: aid})
		return
	}
	resp, status := a.engine.state(r.Context(), aid)
	writeJSON(w, status, resp)
}

// --- POST /v1/aids/{aid}/recover ----------------------------------------------

func (a *VerifierAPI) handleRecover(w http.ResponseWriter, r *http.Request, aid string) {
	if !isQB64(aid) {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "INVALID_AID", AID: aid})
		return
	}
	var req recoverRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "INVALID_BODY"})
		return
	}
	// event aid must equal path aid (H5)
	var ev map[string]interface{}
	if err := json.Unmarshal(req.Event, &ev); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "INVALID_BODY"})
		return
	}
	evAID, _ := ev["i"].(string)
	if evAID == "" {
		evAID, _ = ev["pre"].(string)
	}
	if evAID != aid {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "AID_MISMATCH", Detail: "recovery event aid must equal path aid"})
		return
	}
	resp, status := a.engine.recover(r.Context(), aid, req)
	writeJSON(w, status, resp)
}

func boolPtr(b bool) *bool { return &b }

// verifySigWithKeyQB64 verifies one signature against a qb64 key (used for
// ixn events which verify against the PRIOR key set).
func verifySigWithKeyQB64(keyQB64 string, raw []byte, sig Signature) error {
	pub, err := ParseVerifier(keyQB64)
	if err != nil {
		return &ErrInvalidSignature{Index: sig.Index}
	}
	pubKey := make(ed25519.PublicKey, 32)
	copy(pubKey, pub.Key[:])
	if !ed25519.Verify(pubKey, raw, sig.Raw) {
		return &ErrInvalidSignature{Index: sig.Index}
	}
	return nil
}

// --- engine operations ---------------------------------------------------------

// verify processes one event and returns the Python-compatible response.
func (e *APIEngine) verify(ctx context.Context, aid string, req verifyRequest) (interface{}, int) {
	sigs := make([]Signature, 0, len(req.Signatures))
	for _, s := range req.Signatures {
		raw, err := hexDecode(s.Raw)
		if err != nil {
			return apiError{Valid: boolPtr(false), AID: aid, Reason: "AUTH_SIGNATURE_INVALID",
				Detail: "signature raw must be hex", Status: "DISPUTED", ValidatedAt: now()}, http.StatusBadRequest
		}
		sigs = append(sigs, Signature{Raw: raw, Index: s.Index})
	}
	raw := []byte(req.Event)
	res, err := VerifyEvent(raw, sigs)
	if err != nil {
		return e.verifyError(aid, err), http.StatusBadRequest
	}
	ev := res.Event

	var st *KELState
	var aerr error
	// ixn events carry no k/kt fields (G5); they verify against the PRIOR
	// key set. Handle them without the G2 threshold path.
	if ev.Ilk == IlkInteraction {
		prior, err := e.store.LoadCurrentState(ctx, ev.AID)
		if err != nil {
			return e.verifyError(aid, err), http.StatusBadRequest
		}
		if prior == nil || len(prior.Keys) == 0 {
			return e.verifyError(aid, fmt.Errorf("keri: no prior keys for ixn")), http.StatusBadRequest
		}
		for _, sig := range sigs {
			if err := verifySigWithKeyQB64(prior.Keys[sig.Index], raw, sig); err != nil {
				return e.verifyError(aid, err), http.StatusBadRequest
			}
		}
		st, aerr = e.store.ApplyIxn(ctx, ev, res.ValidIndices)
		if aerr != nil {
			return e.verifyError(aid, aerr), http.StatusBadRequest
		}
		// G8-R1: receipts for ixn (same wiring)
		if len(req.Receipts) > 0 {
			for _, r := range req.Receipts {
				var rw receiptWire
				if err := json.Unmarshal(r, &rw); err != nil {
					return e.verifyError(aid, &ErrWitnessReceipt{Reason: "malformed witness receipt"}), http.StatusBadRequest
				}
				sigRaw, err := hexDecode(rw.Raw)
				if err != nil {
					return e.verifyError(aid, &ErrWitnessReceipt{Reason: "witness signature raw must be hex"}), http.StatusBadRequest
				}
				rec := WitnessReceipt{WitnessIndex: rw.Index, WitnessQB64: rw.Witness, EventDigest: rw.Digest}
				if err := e.store.AddWitnessReceipt(ctx, st.AID, rec, Signature{Raw: sigRaw, Index: rw.Index}, raw); err != nil {
					return e.verifyError(aid, err), http.StatusBadRequest
				}
			}
		}
		// PRE-CPDL-KERI-02: project the verified commit into the derived control
		// state (control_events/control_states) — ONLY after the KEL accepted it.
		if err := e.projectVerified(ctx, st, req.SubjectID); err != nil {
			return e.derivedStateError(aid, err), http.StatusInternalServerError
		}
		return map[string]interface{}{
			"valid": true, "aid": st.AID, "seq": st.Seq, "ilk": st.Ilk,
			"event_digest": st.LastDigest, "current_key_digest": keyDigestOf(st),
			"next_commitment": nextCommitmentOf(st), "keys": st.Keys,
			"witness_state_digest": witnessStateDigestOf(st),
			"status":               "ACTIVE", "verified_at": now(),
		}, http.StatusOK
		}

		switch ev.Ilk {
	case IlkInception:
		st, aerr = e.store.ApplyInception(ctx, ev, res.ValidIndices)
	case IlkRotation:
		cur, _ := e.store.LoadCurrentState(ctx, ev.AID)
		if cur != nil && ev.Seq <= cur.Seq {
			st, aerr = e.store.ApplyRecoveryRotation(ctx, ev, res.ValidIndices)
		} else {
			st, aerr = e.store.ApplyRotation(ctx, ev, res.ValidIndices)
		}
	case IlkInteraction:
		st, aerr = e.store.ApplyIxn(ctx, ev, res.ValidIndices)
	default:
		return e.verifyError(aid, fmt.Errorf("unsupported ilk")), http.StatusBadRequest
	}
	if aerr != nil {
		return e.verifyError(aid, aerr), http.StatusBadRequest
	}

	// G8-R1: wire receipts into the G4 witness receipt verifier. Python
	// _validate_receipts VALIDATES every supplied receipt; any invalid
	// receipt fails closed (never silently ignored).
	if len(req.Receipts) > 0 {
		for _, r := range req.Receipts {
			var rw receiptWire
			if err := json.Unmarshal(r, &rw); err != nil {
				return e.verifyError(aid, &ErrWitnessReceipt{Reason: "malformed witness receipt"}), http.StatusBadRequest
			}
			sigRaw, err := hexDecode(rw.Raw)
			if err != nil {
				return e.verifyError(aid, &ErrWitnessReceipt{Reason: "witness signature raw must be hex"}), http.StatusBadRequest
			}
			rec := WitnessReceipt{
				WitnessIndex: rw.Index,
				WitnessQB64:  rw.Witness,
				EventDigest:  rw.Digest,
			}
			if err := e.store.AddWitnessReceipt(ctx, st.AID, rec, Signature{Raw: sigRaw, Index: rw.Index}, raw); err != nil {
				return e.verifyError(aid, err), http.StatusBadRequest
			}
		}
	}

	// PRE-CPDL-KERI-02: project the verified commit into the derived control
	// state (control_events/control_states) — ONLY after the KEL accepted it.
	if err := e.projectVerified(ctx, st, req.SubjectID); err != nil {
		return e.derivedStateError(aid, err), http.StatusInternalServerError
	}

	return map[string]interface{}{
		"valid":                true,
		"aid":                  st.AID,
		"seq":                  st.Seq,
		"ilk":                  st.Ilk,
		"event_digest":         st.LastDigest,
		"current_key_digest":   keyDigestOf(st),
		"next_commitment":      nextCommitmentOf(st),
		"keys":                 st.Keys,
		"witness_state_digest": witnessStateDigestOf(st),
		"status":               "ACTIVE",
		"verified_at":          now(),
	}, http.StatusOK
}

// verifyError maps internal errors to the stable API envelope (H6).
func (e *APIEngine) verifyError(aid string, err error) apiError {
	reason := apiReasonOf(err)
	return apiError{
		Valid:       boolPtr(false),
		AID:         aid,
		Reason:      reason,
		Detail:      err.Error(),
		Status:      statusForReason(reason),
		ValidatedAt: now(),
	}
}

// derivedStateError is the fail-closed envelope for a sink write failure AFTER
// a valid KEL commit: the KEL accepted the event but the derived control state
// could not be projected. 500 (not 400) so the caller knows the event was
// committed and a retry is safe (idempotent).
func (e *APIEngine) derivedStateError(aid string, err error) apiError {
	return apiError{
		Valid:       boolPtr(false),
		AID:         aid,
		Reason:      "DERIVED_STATE_WRITE_FAILED",
		Detail:      err.Error(),
		Status:      "DISPUTED",
		ValidatedAt: now(),
	}
}

// apiReasonOf maps an internal error to the stable API reason code (H6).
func apiReasonOf(err error) string {
	switch err.(type) {
	case *ErrFork, *ErrPriorDigestMismatch, *ErrNextCommitment:
		return "CONTROL_FORKED"
	case *ErrSequenceGap:
		return "CONTROL_STALE"
	case *ErrInvalidSignature, *ErrMalformedSignature, *ErrSignatureIndex, *ErrThresholdUnsatisfied,
		*ErrInvalidSAID, *ErrMalformedEvent, *ErrUnsupportedIlk:
		// Python kel_engine maps ALL non-KERIError failures (including SAID
		// tamper and parse failures) to AUTH_SIGNATURE_INVALID via the
		// fail-closed fallback (H6). Go mirrors that for parity.
		return "AUTH_SIGNATURE_INVALID"
	case *ErrIllegalRecovery, *ErrRecoveryPriorMismatch:
		return "RECOVERY_REJECTED"
	case *ErrWitnessReceipt:
		// Python kel_engine WitnessReceiptInvalid surfaces as
		// WITNESS_RECEIPT_INVALID (observed in G8 S18/S20 debug).
		return "WITNESS_RECEIPT_INVALID"
	case *ErrUnknownAID:
		return "AID_UNKNOWN"
	default:
		return "KERI_REJECTED"
	}
}

func statusForReason(reason string) string {
	if reason == "CONTROL_FORKED" {
		return "FORKED"
	}
	return "DISPUTED"
}

// state returns GET /state response (H3).
func (e *APIEngine) state(ctx context.Context, aid string) (interface{}, int) {
	st, err := e.store.LoadCurrentState(ctx, aid)
	if err != nil {
		return apiError{Error: "KERI_REJECTED", Detail: err.Error()}, http.StatusBadRequest
	}
	if st == nil {
		return apiError{Error: "AID_UNKNOWN", AID: aid}, http.StatusNotFound
	}
	return map[string]interface{}{
		"aid":                  st.AID,
		"status":               "ACTIVE",
		"sequence":             st.Seq,
		"event_digest":         st.LastDigest,
		"current_key_digest":   keyDigestOf(st),
		"next_commitment":      nextCommitmentOf(st),
		"keys":                 st.Keys,
		"witness_state_digest": witnessStateDigestOf(st),
		"recovery":             false,
		"verification_source":  "keri-verifier",
		"verified_at":          now(),
	}, http.StatusOK
}

// recover processes a recovery event and returns the recovered state (H5).
func (e *APIEngine) recover(ctx context.Context, aid string, req recoverRequest) (interface{}, int) {
	sigs := make([]Signature, 0, len(req.Signatures))
	for _, s := range req.Signatures {
		raw, err := hexDecode(s.Raw)
		if err != nil {
			return apiError{Error: "RECOVERY_REJECTED", Reason: "AUTH_SIGNATURE_INVALID", Detail: "signature raw must be hex"}, http.StatusBadRequest
		}
		sigs = append(sigs, Signature{Raw: raw, Index: s.Index})
	}
	raw := []byte(req.Event)
	res, err := VerifyEvent(raw, sigs)
	if err != nil {
		return apiError{Error: "RECOVERY_REJECTED", Reason: apiReasonOf(err), Detail: err.Error()}, http.StatusBadRequest
	}
	st, aerr := e.store.ApplyRecoveryRotation(ctx, res.Event, res.ValidIndices)
	if aerr != nil {
		return apiError{Error: "RECOVERY_REJECTED", Reason: apiReasonOf(aerr), Detail: aerr.Error()}, http.StatusBadRequest
	}
	// PRE-CPDL-KERI-02: the recovery committed to the KEL — project the
	// verified recovered state into the derived control state.
	if err := e.projectVerified(ctx, st, req.SubjectID); err != nil {
		return e.derivedStateError(aid, err), http.StatusInternalServerError
	}
	_ = aid
	return map[string]interface{}{
		"aid":                  st.AID,
		"status":               "ACTIVE",
		"sequence":             st.Seq,
		"event_digest":         st.LastDigest,
		"current_key_digest":   keyDigestOf(st),
		"next_commitment":      nextCommitmentOf(st),
		"keys":                 st.Keys,
		"witness_state_digest": witnessStateDigestOf(st),
		"recovery":             true,
		"verification_source":  "keri-verifier",
		"verified_at":          now(),
	}, http.StatusOK
}

// --- field helpers --------------------------------------------------------------

func keyDigestOf(st *KELState) string {
	if len(st.Keys) == 0 {
		return ""
	}
	d, err := DigestFromBytes([]byte(st.Keys[0]))
	if err != nil {
		return ""
	}
	return d
}

func nextCommitmentOf(st *KELState) interface{} {
	if len(st.Next) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(st.Next))
	for _, nc := range st.Next {
		out = append(out, nc.QB64)
	}
	return out
}

// nextCommitmentList is the []string form of nextCommitmentOf for the derived
// control state sink (VerifiedControlEvent.NextKeyCommitment).
func nextCommitmentList(st *KELState) []string {
	if len(st.Next) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(st.Next))
	for _, nc := range st.Next {
		out = append(out, nc.QB64)
	}
	return out
}

func witnessStateDigestOf(st *KELState) string {
	// Python kel_engine: witness_state_digest = digest over sorted witness set
	if len(st.Witnesses) == 0 {
		return ""
	}
	// simplest Python-compatible form: diger over joined qb64 list
	joined := strings.Join(st.Witnesses, "")
	d, err := DigestFromBytes([]byte(joined))
	if err != nil {
		return ""
	}
	return d
}

// hexDecode is a small helper (kept local to avoid import churn).
func hexDecode(s string) ([]byte, error) {
	var out []byte
	_, err := fmt.Sscanf(s, "%x", &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}
