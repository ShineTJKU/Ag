package handlers

// P2-5: Web Console audit / aggregate view APIs.
//
// These endpoints expose the dedicated trust_events audit table (created in
// migration up42) and the v2x_reputation table, so the Web Console can render
// aggregated reputation / trust-transition views without scraping
// evidence_events or running ad-hoc SQL.
//
// Constraints honored (see project_memory.md):
//   - Only vehicle / gateway / V2X entity reputation is exposed. Blockchain
//     node business reputation scores are NEVER returned.
//   - No real-time telemetry panels, no per-vehicle real-time cockpits.
//   - All endpoints are read-only audit / aggregate views.
//
// Routes (registered in router.go):
//   GET /api/v1/governance/trust-events       — paginated trust_events audit
//   GET /api/v1/governance/trust-events/{subject_id} — single-subject history
//   GET /api/v1/v2x/reputation               — V2X entity reputation table

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/http/response"
)

// TrustEventEntry mirrors a row in the trust_events audit table (P2-2). All
// fields are read straight from the DB; no client-supplied state is trusted.
type TrustEventEntry struct {
	TrustEventID        string    `json:"trust_event_id"`
	SubjectID           string    `json:"subject_id"`
	VehicleID           string    `json:"vehicle_id,omitempty"`
	GatewayID           string    `json:"gateway_id,omitempty"`
	Domain              string    `json:"domain"`
	EventType           string    `json:"event_type"`
	ReasonCode          string    `json:"reason_code,omitempty"`
	ScoreBefore         *float64  `json:"score_before,omitempty"`
	ScoreAfter          *float64  `json:"score_after,omitempty"`
	ServiceStatusBefore string    `json:"service_status_before,omitempty"`
	ServiceStatusAfter  string    `json:"service_status_after,omitempty"`
	EvidenceID          string    `json:"evidence_id,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}

// ListTrustEvents returns a paginated list of trust_events rows, newest first.
//
// Query params:
//   ?domain=V2X|DIGITAL_KEY   — filter by domain
//   ?subject_id=<id>          — filter by subject_id
//   ?vehicle_id=<id>          — filter by vehicle_id
//   ?gateway_id=<id>          — filter by gateway_id
//   ?limit=100                — page size (max 500, default 100)
//   ?offset=0                 — pagination offset
//
// This endpoint is the canonical audit source for trust-state transitions
// (reputation changes, service-status demotions, key revocations). The Web
// Console must use this endpoint rather than inferring transitions from
// evidence_events.
func (h *Handlers) ListTrustEvents(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	// Build WHERE clause from optional filters. All filters use parameterized
	// placeholders — no string interpolation of user input.
	var (
		clauses []string
		args    []interface{}
	)
	if v := strings.TrimSpace(q.Get("domain")); v != "" {
		clauses = append(clauses, "domain = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(q.Get("subject_id")); v != "" {
		clauses = append(clauses, "subject_id = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(q.Get("vehicle_id")); v != "" {
		clauses = append(clauses, "vehicle_id = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(q.Get("gateway_id")); v != "" {
		clauses = append(clauses, "gateway_id = ?")
		args = append(args, v)
	}

	limit := 100
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}
	offset := 0
	if v := q.Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}

	where := ""
	if len(clauses) > 0 {
		where = "WHERE " + strings.Join(clauses, " AND ")
	}

	query := fmt.Sprintf(`
SELECT trust_event_id, subject_id, vehicle_id, gateway_id, domain,
       event_type, reason_code, score_before, score_after,
       service_status_before, service_status_after, evidence_id, created_at
FROM trust_events
%s
ORDER BY created_at DESC
LIMIT ? OFFSET ?
`, where)
	args = append(args, limit, offset)

	rows, err := h.DB.QueryContext(r.Context(), query, args...)
	if err != nil {
		response.ErrorDetail(w, r, http.StatusInternalServerError,
			"INTERNAL_ERROR", "failed to query trust_events",
			"DB_QUERY_FAILED", "Check database connectivity and table existence (migration up42)")
		return
	}
	defer rows.Close()

	entries := make([]TrustEventEntry, 0, limit)
	for rows.Next() {
		var e TrustEventEntry
		var vehicleID, gatewayID, reasonCode, serviceBefore, serviceAfter, evidenceID sql.NullString
		var scoreBefore, scoreAfter sql.NullFloat64
		if err := rows.Scan(
			&e.TrustEventID, &e.SubjectID, &vehicleID, &gatewayID, &e.Domain,
			&e.EventType, &reasonCode, &scoreBefore, &scoreAfter,
			&serviceBefore, &serviceAfter, &evidenceID, &e.CreatedAt,
		); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan trust_event row")
			return
		}
		e.VehicleID = vehicleID.String
		e.GatewayID = gatewayID.String
		e.ReasonCode = reasonCode.String
		e.ServiceStatusBefore = serviceBefore.String
		e.ServiceStatusAfter = serviceAfter.String
		e.EvidenceID = evidenceID.String
		if scoreBefore.Valid {
			sb := scoreBefore.Float64
			e.ScoreBefore = &sb
		}
		if scoreAfter.Valid {
			sa := scoreAfter.Float64
			e.ScoreAfter = &sa
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to iterate trust_events")
		return
	}

	// Total count for pagination (without LIMIT/OFFSET).
	countQuery := "SELECT COUNT(*) FROM trust_events"
	if len(clauses) > 0 {
		countQuery += " WHERE " + strings.Join(clauses, " AND ")
	}
	var total int64
	// Reuse the filter args (without limit/offset) for the count query.
	countArgs := args[:len(args)-2]
	_ = h.DB.QueryRowContext(r.Context(), countQuery, countArgs...).Scan(&total)

	response.Success(w, r, map[string]interface{}{
		"items":  entries,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// GetTrustEventsBySubject returns the trust-event history for a single
// subject (vehicle_id, gateway_id, or V2X entity_id). Useful for the Web
// Console's per-entity reputation timeline view.
func (h *Handlers) GetTrustEventsBySubject(w http.ResponseWriter, r *http.Request) {
	subjectID := chi.URLParam(r, "subject_id")
	if subjectID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "subject_id is required")
		return
	}

	limit := 100
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}

	rows, err := h.DB.QueryContext(r.Context(), `
SELECT trust_event_id, subject_id, vehicle_id, gateway_id, domain,
       event_type, reason_code, score_before, score_after,
       service_status_before, service_status_after, evidence_id, created_at
FROM trust_events
WHERE subject_id = ?
ORDER BY created_at DESC
LIMIT ?
`, subjectID, limit)
	if err != nil {
		response.ErrorDetail(w, r, http.StatusInternalServerError,
			"INTERNAL_ERROR", "failed to query trust_events for subject",
			"DB_QUERY_FAILED", "Check database connectivity and table existence (migration up42)")
		return
	}
	defer rows.Close()

	entries := make([]TrustEventEntry, 0, limit)
	for rows.Next() {
		var e TrustEventEntry
		var vehicleID, gatewayID, reasonCode, serviceBefore, serviceAfter, evidenceID sql.NullString
		var scoreBefore, scoreAfter sql.NullFloat64
		if err := rows.Scan(
			&e.TrustEventID, &e.SubjectID, &vehicleID, &gatewayID, &e.Domain,
			&e.EventType, &reasonCode, &scoreBefore, &scoreAfter,
			&serviceBefore, &serviceAfter, &evidenceID, &e.CreatedAt,
		); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan trust_event row")
			return
		}
		e.VehicleID = vehicleID.String
		e.GatewayID = gatewayID.String
		e.ReasonCode = reasonCode.String
		e.ServiceStatusBefore = serviceBefore.String
		e.ServiceStatusAfter = serviceAfter.String
		e.EvidenceID = evidenceID.String
		if scoreBefore.Valid {
			sb := scoreBefore.Float64
			e.ScoreBefore = &sb
		}
		if scoreAfter.Valid {
			sa := scoreAfter.Float64
			e.ScoreAfter = &sa
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to iterate trust_events")
		return
	}

	response.Success(w, r, map[string]interface{}{
		"subject_id": subjectID,
		"items":      entries,
		"count":      len(entries),
	})
}

// V2XReputationEntry mirrors a row in v2x_reputation. This is the
// server-authoritative V2X entity reputation view — the Web Console must use
// this endpoint, NOT blockchain node ratings.
type V2XReputationEntry struct {
	EntityID        string    `json:"entity_id"`
	Score           float64   `json:"score"`
	Level           string    `json:"level"`
	ServiceStatus   string    `json:"service_status"`
	IdentityStatus  string    `json:"identity_status"`
	EventCount      int       `json:"event_count"`
	ConsecutiveRej  int       `json:"consecutive_rejected"`
	LastEventAt     time.Time `json:"last_event_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ListV2XReputation returns the full v2x_reputation table for the Web
// Console's V2X entity reputation view. Results are sorted by score ascending
// so the riskiest entities surface first.
//
// Query params:
//   ?status=ACTIVE|LIMITED|ISOLATED|BANNED  — filter by service_status
//   ?min_score=0                            — filter by minimum score
//   ?limit=100                              — page size (max 500, default 100)
//
// This endpoint complies with the project constraint: "Web Console must only
// display vehicle/Gateway/V2X entity reputation, not blockchain node ratings".
// Only V2X entity reputation is returned — no chain-node business scores.
func (h *Handlers) ListV2XReputation(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	var (
		clauses []string
		args    []interface{}
	)
	if v := strings.TrimSpace(q.Get("status")); v != "" {
		clauses = append(clauses, "service_status = ?")
		args = append(args, v)
	}
	if v := q.Get("min_score"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			clauses = append(clauses, "score >= ?")
			args = append(args, f)
		}
	}

	limit := 100
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}

	where := ""
	if len(clauses) > 0 {
		where = "WHERE " + strings.Join(clauses, " AND ")
	}

	query := fmt.Sprintf(`
SELECT entity_id, score, level, service_status, COALESCE(identity_status,'ACTIVE'),
       event_count, COALESCE(consecutive_rejected,0), COALESCE(last_event_at, updated_at), updated_at
FROM v2x_reputation
%s
ORDER BY score ASC, entity_id ASC
LIMIT ?
`, where)
	args = append(args, limit)

	rows, err := h.DB.QueryContext(r.Context(), query, args...)
	if err != nil {
		response.ErrorDetail(w, r, http.StatusInternalServerError,
			"INTERNAL_ERROR", "failed to query v2x_reputation",
			"DB_QUERY_FAILED", "Check database connectivity and v2x_reputation table (migration up33)")
		return
	}
	defer rows.Close()

	entries := make([]V2XReputationEntry, 0, limit)
	for rows.Next() {
		var e V2XReputationEntry
		if err := rows.Scan(
			&e.EntityID, &e.Score, &e.Level, &e.ServiceStatus, &e.IdentityStatus,
			&e.EventCount, &e.ConsecutiveRej, &e.LastEventAt, &e.UpdatedAt,
		); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan v2x_reputation row")
			return
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to iterate v2x_reputation")
		return
	}

	response.Success(w, r, map[string]interface{}{
		"items": entries,
		"count": len(entries),
	})
}
