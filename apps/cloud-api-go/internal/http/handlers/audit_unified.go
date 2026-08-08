package handlers

// audit_unified.go — HTTP handler for the unified audit timeline API.
//
// Route (registered in router.go, JWT-protected):
//   GET /api/v1/audit/unified
//
// This is the backend aggregation endpoint that replaces the frontend's
// Promise.allSettled拼接 of operator-audit / evidence / trust / governance
// APIs. The frontend now calls this single endpoint, applies only the filter
// form + timeline rendering, and falls back to legacy frontend aggregation
// only when the backend returns 501/NOT_IMPLEMENTED (with a visible fallback
// badge).
//
// Honesty rules enforced by the underlying auditunifiedsvc.Service:
//   - Per-source query failures set that source's status to PARTIAL/ERROR in
//     the Sources array but the overall response stays 200 unless every source
//     fails.
//   - Evidence anchor entries with status=ANCHORED but empty tx_hash or
//     block_number are downgraded to PENDING_RECEIPT.
//   - Merkle entries return merkle_root only (never batch_root).
//   - Command AUD-09/10/11 events that are not implemented return PLANNED,
//     never SUCCESS.

import (
	"net/http"
	"strconv"

	"aegisdrive/cloud-api-go/internal/application/auditunifiedsvc"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// GetUnifiedAudit returns the unified audit timeline aggregated across
// operator_audit_logs, evidence_events, trust_events, and evidence_batches
// (anchor events).
//
// Query params (all optional):
//
//	domain=all|ota|digital_key|v2x|governance|evidence|system|chain
//	source=all|operator_audit|evidence_event|trust_event|anchor
//	status=all|SUCCESS|FAILED|ANCHORED|PENDING_RECEIPT|PLANNED|SKIPPED|NOT_EXECUTED
//	entity_id=
//	vehicle_id=
//	gateway_id=
//	evidence_id=
//	from=RFC3339
//	to=RFC3339
//	limit=100 (max 500)
//	offset=0
func (h *Handlers) GetUnifiedAudit(w http.ResponseWriter, r *http.Request) {
	if h.AuditUnifiedService == nil {
		response.Error(w, r, http.StatusNotImplemented, "NOT_IMPLEMENTED",
			"auditunifiedsvc not configured; backend aggregation unavailable")
		return
	}
	q := r.URL.Query()
	p := auditunifiedsvc.QueryParams{
		Domain:     q.Get("domain"),
		Source:     q.Get("source"),
		Status:     q.Get("status"),
		EntityID:   q.Get("entity_id"),
		VehicleID:  q.Get("vehicle_id"),
		GatewayID:  q.Get("gateway_id"),
		EvidenceID: q.Get("evidence_id"),
		From:       q.Get("from"),
		To:         q.Get("to"),
	}
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			p.Limit = n
		}
	}
	if v := q.Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			p.Offset = n
		}
	}
	resp, err := h.AuditUnifiedService.GetUnifiedAudit(r.Context(), h.DB, p)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(w, r, resp)
}
