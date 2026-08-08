package handlers

// aud_status.go — HTTP handler for the AUD acceptance status API.
//
// Route (registered in router.go, JWT-protected):
//   GET /api/v1/audit/aud-status
//
// This endpoint is the single source of truth for the operations console's
// release-gate / AUD-01..AUD-16 acceptance panel. The frontend MUST NOT
// hardcode AUD status in constants; it consumes this endpoint and renders the
// items + release gate summary.
//
// Phase 1 returns Source=STATIC_SNAPSHOT (code-embedded authoritative table
// inside audstatussvc). Future phases may swap to DB- or report-derived
// sources without changing the response contract.
//
// Honesty rules enforced by the underlying audstatussvc.Service:
//   - AUD-09/10/11 (Command worker full chain) -> PLANNED, never CLOSED.
//   - CapacityTest -> READY_FOR_LOADTEST, never PASS without a real run.
//   - ContractsTest -> SKIPPED when Hardhat node_modules missing.
//   - GatewayCTest -> NOT_EXECUTED when CTest reports "No tests were found".
//   - GitMetadata BROKEN -> ReleaseTag BLOCKED, never AVAILABLE.

import (
	"net/http"

	"aegisdrive/cloud-api-go/internal/http/response"
)

// GetAudStatus returns the authoritative AUD-01..AUD-16 status table plus the
// release-gate summary.
func (h *Handlers) GetAudStatus(w http.ResponseWriter, r *http.Request) {
	if h.AudStatusService == nil {
		response.Error(w, r, http.StatusNotImplemented, "NOT_IMPLEMENTED",
			"audstatussvc not configured; AUD status unavailable")
		return
	}
	resp := h.AudStatusService.GetAudStatus()
	response.Success(w, r, resp)
}
