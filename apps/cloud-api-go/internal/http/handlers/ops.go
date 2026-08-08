package handlers

// ops.go — HTTP handler for the Entity Panorama aggregation API.
//
// Route (registered in router.go, JWT-protected):
//   GET /api/v1/ops/entities/{entity_id}/panorama
//
// This is the backend aggregation endpoint that replaces the frontend's
// Promise.allSettled拼接 of fleet / digital-key / v2x / evidence APIs.
// The frontend now calls this single endpoint and only renders the result;
// if the backend returns 404 ENTITY_NOT_FOUND the frontend shows EmptyState,
// and only on 501/NOT_IMPLEMENTED does it fall back to legacy frontend
// aggregation (clearly marked as a fallback view).
//
// Honesty rules enforced by the underlying opssvc.Service:
//   - tx_hash / block_number are only returned when truly present; an empty
//     tx_hash or block_number <= 0 MUST NOT be reported as ANCHORED.
//   - Evidence Merkle state uses merkle_root only (never batch_root).
//   - OnChainChecked=false is returned honestly, never upgraded to PASS.
//   - Per-chain query failures become PanoramaDiagnostic entries; the overall
//     response stays 200 unless the entity cannot be identified at all.

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/http/response"
	"aegisdrive/cloud-api-go/internal/application/opssvc"
)

// GetEntityPanorama returns the full Entity Panorama for the given entity_id.
//
// Query params (all optional):
//   ?limit=50         — cap on recent_events (currently bounded inside the
//                       service; param accepted for forward compatibility)
//   ?event_limit=50   — alias of limit for recent events
//   ?include_payload=false — whether to include event payloads (currently
//                            always false; param accepted for forward compat)
func (h *Handlers) GetEntityPanorama(w http.ResponseWriter, r *http.Request) {
	entityID := chi.URLParam(r, "entity_id")
	if entityID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "entity_id is required")
		return
	}
	if h.OpsService == nil {
		// Backend aggregation not wired — explicit 501 so the frontend can
		// fall back to legacy aggregation with a visible badge.
		response.Error(w, r, http.StatusNotImplemented, "NOT_IMPLEMENTED",
			"opssvc not configured; backend aggregation unavailable")
		return
	}
	resp, err := h.OpsService.GetEntityPanorama(r.Context(), h.DB, entityID)
	if err != nil {
		var notFound *opssvc.EntityNotFoundError
		if errors.As(err, &notFound) {
			response.Error(w, r, http.StatusNotFound, "ENTITY_NOT_FOUND", err.Error())
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(w, r, resp)
}
