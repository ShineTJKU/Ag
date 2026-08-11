package handlers

// gateway_execution_result.go — RM2-INT-GWV2 (a2) cloud-side evidence/result
// ingress for the Gateway-v2 execution plane.
//
// Per RM2_INT_GWV2_APLUS_BOUNDARY.md (RATIFIED), Gateway-v2 stops at execution
// + execution result/evidence; AegisTrust owns evidence ingestion, settlement
// and transition. This endpoint is the AegisTrust side of that handoff: a
// signed Gateway-v2 (Go) POSTs its GatewayExecutionResult envelope here, and
// AegisTrust persists it as a proof-carrying evidence event and advances the
// operation ledger to EVIDENCED. The state machine then continues through the
// existing upload/anchor/settlement/transition pipeline owned by AegisTrust —
// this handler does NOT implement any of those steps (A+ boundary, no-copy).
//
// The envelope fields carry the canonical GatewayExecutionResult shape produced
// by apps/aegistrust-gateway-go/internal/execution. operation_id MUST be passed
// through verbatim from the original authorization (never regenerated here);
// execution_provider MUST be SIMULATED (no real ECU provider wired in this
// image); the request itself is authenticated by the GatewaySignature
// middleware (ECDSA P-256 request signature over the canonical base).
import (
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"

	"aegisdrive/cloud-api-go/internal/domain/evidence"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// ExecutionResultWire is the HTTP wire shape of a GatewayExecutionResult plus
// the identity fields a gateway carries on every request. All envelope fields
// map 1:1 to the canonical GatewayExecutionResult; validation is fail-closed.
type ExecutionResultWire struct {
	GatewayID               string                 `json:"gateway_id,omitempty"`
	VehicleID               string                 `json:"vehicle_id,omitempty"`
	OperationID             string                 `json:"operation_id,omitempty"`
	Domain                  string                 `json:"domain,omitempty"`
	State                   string                 `json:"state,omitempty"`
	ExecutionProvider       string                 `json:"execution_provider,omitempty"`
	ExecutionOutcome        string                 `json:"execution_outcome,omitempty"`
	ExecutionEvidence       map[string]interface{} `json:"execution_evidence,omitempty"`
	AuthoritySnapshotDigest string                 `json:"authority_snapshot_digest,omitempty"`
	ExecutedAt              string                 `json:"executed_at,omitempty"`
}

// gatewayDomains is the allow-list of business domains recognised by the
// execution-result ingress. Anything else fails closed (422).
var gatewayDomains = map[string]bool{"OTA": true, "DIGITAL_KEY": true, "V2X": true}

// PostExecutionResult ingests a Gateway-v2 GatewayExecutionResult envelope as
// evidence into AegisTrust. It is the (a2) cloud side that closes the full
// Layer 2 chain: Operation -> AuthorizeTyped -> Gateway-v2:8081 -> execution
// -> GatewayExecutionResult -> POST /execution-result -> evidence event ->
// operation EVIDENCED -> (existing AegisTrust upload/anchor/settlement/
// transition) -> Operation B.
func (h *Handlers) PostExecutionResult(w http.ResponseWriter, r *http.Request) {
	var in ExecutionResultWire
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.OperationID == "" {
		response.ErrorDetail(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"invalid execution-result request body", "malformed_body", "operation_id is required to ingress a Gateway execution result")
		return
	}

	// Fail-closed envelope validation. The execution plane only ever emits
	// EXECUTED or FAILED with execution_provider=SIMULATED; nothing else may be
	// accepted into AegisTrust evidence.
	if !gatewayDomains[in.Domain] {
		response.ErrorDetail(w, r, http.StatusUnprocessableEntity, "UNSUPPORTED_DOMAIN",
			"domain is not a supported Gateway execution domain", "unsupported_domain", "must be one of OTA, DIGITAL_KEY, V2X")
		return
	}
	if in.State != "EXECUTED" && in.State != "FAILED" {
		response.ErrorDetail(w, r, http.StatusUnprocessableEntity, "INVALID_TERMINAL_STATE",
			"execution result can only carry EXECUTED or FAILED", "invalid_state", "state must be EXECUTED or FAILED")
		return
	}
	if in.ExecutionProvider != "SIMULATED" {
		response.ErrorDetail(w, r, http.StatusUnprocessableEntity, "UNEXPECTED_EXECUTION_PROVIDER",
			"no real ECU execution provider is wired in this image", "provider_must_be_simulated", "execution_provider must be SIMULATED")
		return
	}
	rawOp, err := hex.DecodeString(in.OperationID)
	if err != nil || len(rawOp) != 32 {
		response.ErrorDetail(w, r, http.StatusBadRequest, "INVALID_OPERATION_ID",
			"operation_id must be 64 lowercase hex chars", "malformed_operation_id", "operation_id must be the canonical 64-hex authorization id")
		return
	}

	// Bind the envelope to the middleware-verified gateway identity. The
	// request is ECDSA-signed by an enrolled gateway; identity fields in the
	// body must match the authenticated identity (never trust body alone).
	// If body identity is absent it is stamped from the verified identity.
	verified, ok := middleware.VerifiedGatewayFromContext(r.Context())
	if !ok {
		response.ErrorDetail(w, r, http.StatusUnauthorized, "UNAUTHENTICATED",
			"gateway execution result requires a verified gateway signature", "missing_verified_identity", "the GatewaySignature middleware must run before this handler")
		return
	}
	if in.GatewayID != "" && in.GatewayID != verified.GatewayID {
		response.ErrorDetail(w, r, http.StatusForbidden, "GATEWAY_ID_MISMATCH",
			"body gateway_id does not match authenticated identity", "body_gateway_id_mismatch", "submit the result under the gateway that signed the request")
		return
	}
	if in.VehicleID != "" && in.VehicleID != verified.VehicleID {
		response.ErrorDetail(w, r, http.StatusForbidden, "VEHICLE_ID_MISMATCH",
			"body vehicle_id does not match authenticated identity", "body_vehicle_id_mismatch", "submit the result for the vehicle bound to the signing gateway")
		return
	}
	in.GatewayID = verified.GatewayID
	in.VehicleID = verified.VehicleID

	// Serialise the full envelope (minus identity which is already threaded
	// into evidence columns) as the evidence payload so an auditor can
	// reconstruct the exact execution fact chain.
	payload := map[string]interface{}{
		"operation_id":              in.OperationID,
		"domain":                    in.Domain,
		"state":                     in.State,
		"execution_provider":        in.ExecutionProvider,
		"execution_outcome":         in.ExecutionOutcome,
		"execution_evidence":        in.ExecutionEvidence,
		"authority_snapshot_digest": in.AuthoritySnapshotDigest,
		"executed_at":               in.ExecutedAt,
	}
	dataJSON, _ := json.Marshal(payload)

	// Create the operation ledger row idempotently if it does not yet exist.
	// The operations table (up83 chk_operations_status_16) only admits the RM2
	// 16-state vocabulary (start RECEIVED) — NOT operationssvc's legacy
	// REQUESTED — so we insert with the DB-valid start state exactly as the
	// offline-DK reconcile handler does, then advance to EVIDENCED below.
	if in.OperationID != "" {
		if _, err := h.DB.ExecContext(r.Context(), `
INSERT INTO operations (operation_id, business_type, subject_id, status, created_at, terminal_at)
VALUES (?, ?, ?, 'RECEIVED', NOW(), NULL)
ON DUPLICATE KEY UPDATE operation_id = operation_id`, in.OperationID, in.Domain, in.VehicleID); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to register execution-result operation: "+err.Error())
			return
		}
	}

	ev := &evidence.EvidenceEvent{
		EventType:   "GATEWAY_EXECUTION_RESULT",
		EntityType:  in.Domain,
		EntityID:    in.OperationID,
		Actor:       in.GatewayID,
		Data:        string(dataJSON),
		VehicleID:   in.VehicleID,
		GatewayID:   in.GatewayID,
		OperationID: in.OperationID,
	}
	var evidenceID string
	if h.EvidenceService != nil {
		var postErr error
		evidenceID, postErr = h.EvidenceService.PostEvent(r.Context(), h.DB, ev)
		if postErr != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to persist execution-result evidence: "+postErr.Error())
			return
		}
	}

	// Evidence persisted -> advance the operation to EVIDENCED via the shared
	// canonical helper (idempotent CAS, DB-valid 16-state forward guard). The
	// forward path (upload/anchor/settlement/transition) is AegisTrust's
	// existing pipeline and is not re-implemented here.
	if evidenceID != "" {
		if err := h.advanceOfflineDKOperationEVIDENCED(r.Context(), in.OperationID); err != nil {
			slog.Error("execution-result: advance operation to EVIDENCED", "op", in.OperationID, "err", err.Error())
		}
	}

	response.Success(w, r, map[string]interface{}{
		"evidence_id":  evidenceID,
		"operation_id": in.OperationID,
		"state":        "EVIDENCED",
	})
}
