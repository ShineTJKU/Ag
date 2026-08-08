package handlers

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/application/operationssvc"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// OperationIDHeader is the canonical cross-service operation-id carrier. The
// ENVELOPE-01 contract (docs/project-history/2026-08-08_envelope-contract-design.md
// §1.2) designates the HTTP header as the root carrier so API and worker can
// correlate one business request across OTA / Digital Key / V2X.
const OperationIDHeader = "X-Aegis-Operation-Id"

// GetOperation returns the complete REQUESTED..COMPLETED state machine plus
// the reconstructed per-stage refs (evidence / settlement / transition /
// audit bundle) AND the full P0-11 resolved responsibility chain for one
// operation_id. This is the P0-1 + P0-11 "one-click pull the full chain" entry
// used by the demo and by the closed-loop auditor: every stage
// (AuthorizationDecision -> Execution -> Evidence -> Anchor -> Settlement ->
// Transition -> new state) is resolved from the same canonical operation_id, so
// the Envelope rule ("authorize A / execute B / evidence on C") is impossible.
func (h *Handlers) GetOperation(w http.ResponseWriter, r *http.Request) {
	operationID := chi.URLParam(r, "operation_id")
	if operationID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "operation_id path param is required")
		return
	}
	if h.OperationSvc == nil {
		response.Error(w, r, http.StatusInternalServerError, "NOT_IMPLEMENTED", "operations service not wired")
		return
	}
	op, refs, err := h.OperationSvc.GetByID(r.Context(), h.DB, operationID)
	if errors.Is(err, operationssvc.ErrNotFound) {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "operation_id not found: "+operationID)
		return
	}
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to load operation: "+err.Error())
		return
	}

	// P0-11: resolve the full responsibility chain from the same operation_id.
	chain, err := h.OperationSvc.GetAuditChain(r.Context(), h.DB, operationID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to rebuild audit chain: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"operation": op,
		"stages":    refs,
		"chain":     chain,
	})
}
