// console.go — CPDL /console/* product-data namespace (E2/E3 + F1 facade).
//
// The Cloud Console frontend reads ONLY /console/* — never 100+ domain APIs.
// Every response block carries authority / freshness / availability so the
// UI can express UNKNOWN / STALE / UNAVAILABLE honestly instead of guessing.
//
// CPDL RESOLVES / NORMALIZES / AGGREGATES / PROJECTS — it does NOT fabricate
// truth: a KERI identity block is shown only when a real mapping exists;
// otherwise authority=UNKNOWN and identity is UNAVAILABLE (CPDL-0 error
// contract).
package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/http/response"
)

const consoleDefaultLimit = 20
const consoleMaxLimit = 100

// controlStateFreshnessWindow bounds how old a verified control-state cache
// row may be before the projection reports STALE (BINDING CARD-05).
const controlStateFreshnessWindow = 24 * time.Hour

// buildControlStateProjection renders the DERIVED control-state identity block
// (BINDING CARD-05): control_states is a derived cache, never root authority;
// the block carries provenance + freshness and NEVER claims AUTHORITATIVE or
// derives EffectiveAuthority from control_states. Pure — unit-testable.
func buildControlStateProjection(seq int64, digest, status, verificationSource string, verifiedAt sql.NullTime) map[string]interface{} {
	freshness := "UNKNOWN"
	if verifiedAt.Valid {
		if time.Since(verifiedAt.Time) <= controlStateFreshnessWindow {
			freshness = "CURRENT"
		} else {
			freshness = "STALE"
		}
	}
	return map[string]interface{}{
		"authority":           "DERIVED",
		"freshness":           freshness,
		"source":              "control_states (derived cache; not root authority)",
		"verification_source": verificationSource,
		"verified_at":         verifiedAt.Time.Format(time.RFC3339),
		"sequence":            seq,
		"event_digest":        digest,
		"status":              status,
		// BINDING CARD-05: EffectiveAuthority is an independent fact owned by
		// the Platform Control & Semantic Layer / canonical authorization gate;
		// this projection must NOT derive it from control_states. No canonical
		// snapshot is consumed here → UNKNOWN.
		"effective_authority": "UNKNOWN",
	}
}

func consoleLimit(r *http.Request) int {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return consoleDefaultLimit
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return consoleDefaultLimit
	}
	if n > consoleMaxLimit {
		return consoleMaxLimit
	}
	return n
}

// ConsoleListVehicles — GET /console/vehicles?limit=&cursor=
// Deterministic cursor pagination (vehicle_id as opaque cursor, ORDER BY
// vehicle_id) so a 10,000-vehicle fleet is never pulled in one request.
func (h *Handlers) ConsoleListVehicles(w http.ResponseWriter, r *http.Request) {
	limit := consoleLimit(r) + 1 // +1 to detect has_more
	cursor := r.URL.Query().Get("cursor")
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT v.vehicle_id, v.model, COALESCE(v.owner,''), v.status,
		       COALESCE(b.gateway_id,''), COALESCE(b.status,''),
		       COALESCE(b.bind_block_number,0),
		       (SELECT COUNT(*) FROM digital_key_grants g WHERE g.vehicle_id = v.vehicle_id) AS dk_grants,
		       (SELECT COUNT(*) FROM v2x_candidates c WHERE c.vehicle_id = v.vehicle_id) AS v2x_candidates,
		       (SELECT COUNT(*) FROM operations o WHERE o.subject_id = v.vehicle_id) AS ops_count
		FROM vehicles v
		LEFT JOIN vehicle_gateway_bindings b ON b.vehicle_id = v.vehicle_id AND b.status IN ('BOUND','ACTIVE')
		WHERE (? = '' OR v.vehicle_id > ?)
		ORDER BY v.vehicle_id ASC
		LIMIT ?
	`, cursor, cursor, limit)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list vehicles: "+err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]interface{}{}
	for rows.Next() {
		var vid, model, owner, status, gwID, bindStatus string
		var bindBlock int64
		var dkGrants, v2xCandidates, opsCount int
		if err := rows.Scan(&vid, &model, &owner, &status, &gwID, &bindStatus, &bindBlock, &dkGrants, &v2xCandidates, &opsCount); err != nil {
			continue
		}
		items = append(items, map[string]interface{}{
			"vehicle_id": vid,
			"model":      model,
			"owner":      owner,
			"binding": map[string]interface{}{
				"gateway_id": gwID,
				"status":     bindStatus,
				"authority":  "AUTHORITATIVE",
				"source":     "vehicle_gateway_bindings",
			},
			"summary": map[string]interface{}{
				"status":         status,
				"dk_grants":      dkGrants,
				"v2x_candidates": v2xCandidates,
				"operations":     opsCount,
			},
		})
	}
	if rows.Err() != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan vehicles")
		return
	}
	hasMore := false
	if len(items) > consoleLimit(r) {
		hasMore = true
		items = items[:consoleLimit(r)]
	}
	nextCursor := ""
	if hasMore && len(items) > 0 {
		nextCursor = items[len(items)-1]["vehicle_id"].(string)
	}
	response.Success(w, r, map[string]interface{}{
		"items":       items,
		"next_cursor": nextCursor,
		"has_more":    hasMore,
		"limit":       consoleLimit(r),
		"authority":   "AUTHORITATIVE",
		"freshness":   "LIVE",
	})
}
// ConsoleGetVehicle — GET /console/vehicles/{id} (Vehicle360).
// Every block carries authority / freshness; a KERI identity block is shown
// ONLY when a real subject mapping exists (control_states / projection keyed
// by subject_id), otherwise authority=UNKNOWN + identity=UNAVAILABLE.
func (h *Handlers) ConsoleGetVehicle(w http.ResponseWriter, r *http.Request) {
	vehicleID := chi.URLParam(r, "id")
	if vehicleID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "vehicle id required")
		return
	}

	var model, owner, status string
	err := h.DB.QueryRowContext(r.Context(),
		"SELECT COALESCE(model,''), COALESCE(owner,''), status FROM vehicles WHERE vehicle_id = ?", vehicleID).Scan(&model, &owner, &status)
	if err == sql.ErrNoRows {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "vehicle not found")
		return
	}
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to load vehicle: "+err.Error())
		return
	}

	// Binding (AUTHORITATIVE)
	var gwID, bindStatus string
	var bindBlock int64
	_ = h.DB.QueryRowContext(r.Context(), `SELECT COALESCE(gateway_id,''), COALESCE(status,''), COALESCE(bind_block_number,0)
		FROM vehicle_gateway_bindings WHERE vehicle_id = ? AND status IN ('BOUND','ACTIVE') ORDER BY updated_at DESC LIMIT 1`, vehicleID).Scan(&gwID, &bindStatus, &bindBlock)

	// KERI identity projection — BINDING CARD-05: control_states is a DERIVED
	// cache, never root authority. This projection must carry provenance +
	// freshness and MUST NOT claim AUTHORITATIVE (that label belongs to the
	// canonical control/authorization gate, not this read model). Expired or
	// unverifiable → UNKNOWN/STALE.
	identity := map[string]interface{}{
		"authority":    "UNKNOWN",
		"availability": "UNAVAILABLE",
		"source":       "no real subject->AID mapping for this vehicle",
	}
	var idSeq int64
	var idDigest, idStatus, idVerificationSource string
	var idVerifiedAt sql.NullTime
	if err := h.DB.QueryRowContext(r.Context(), `SELECT sequence_number, COALESCE(latest_event_digest,''), status,
			verified_at, COALESCE(verification_source,'keri-verifier')
		FROM control_states WHERE subject_id = ? LIMIT 1`, vehicleID).Scan(&idSeq, &idDigest, &idStatus, &idVerifiedAt, &idVerificationSource); err == nil {
		identity = buildControlStateProjection(idSeq, idDigest, idStatus, idVerificationSource, idVerifiedAt)
	}

	// Governance authorization grants (TASK-09 persisted)
	var govActive, govPending int
	_ = h.DB.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM governance_authorization_grants WHERE subject_id = ? AND state = 'ACTIVE'", vehicleID).Scan(&govActive)
	_ = h.DB.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM governance_authorization_grants WHERE subject_id = ? AND state = 'PENDING_CHAIN'", vehicleID).Scan(&govPending)

	// Ops summary (TASK-06 threading)
	var opsCount, evCount int
	_ = h.DB.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM operations WHERE subject_id = ?", vehicleID).Scan(&opsCount)
	_ = h.DB.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM evidence_events WHERE vehicle_id = ?", vehicleID).Scan(&evCount)

	response.Success(w, r, map[string]interface{}{
		"vehicle_id": vehicleID,
		"vehicle": map[string]interface{}{
			"model":     model,
			"owner":     owner,
			"status":    status,
			"authority": "AUTHORITATIVE",
			"source":    "vehicles",
		},
		"binding": map[string]interface{}{
			"gateway_id":   gwID,
			"status":       bindStatus,
			"block_number": bindBlock,
			"authority":    "AUTHORITATIVE",
		},
		"identity": identity,
		"governance_grants": map[string]interface{}{
			"active":    govActive,
			"pending":   govPending,
			"authority": "AUTHORITATIVE",
			"source":    "governance_authorization_grants (TASK-09)",
		},
		"operations_summary": map[string]interface{}{
			"operations": opsCount,
			"evidence":   evCount,
			"authority":  "AUTHORITATIVE",
			"source":     "operations / evidence_events",
		},
		"authority": "AGGREGATED",
		"freshness": "LIVE",
	})
}

// ConsoleVehicleActivity — GET /console/vehicles/{id}/activity
// Activity mainline = operation_id (TASK-05/06); each row carries the
// operation status + evidence count so the timeline traces
// Operation -> Decision -> Evidence -> Anchor.
func (h *Handlers) ConsoleVehicleActivity(w http.ResponseWriter, r *http.Request) {
	vehicleID := chi.URLParam(r, "id")
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT o.operation_id, o.business_type, o.status, o.created_at,
		       (SELECT COUNT(*) FROM evidence_events e WHERE e.operation_id = o.operation_id) AS evidence_count
		FROM operations o
		WHERE o.subject_id = ?
		ORDER BY o.created_at DESC
		LIMIT 50
	`, vehicleID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to load activity: "+err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]interface{}{}
	for rows.Next() {
		var opID, bizType, status string
		var createdAt time.Time
		var evCount int
		if err := rows.Scan(&opID, &bizType, &status, &createdAt, &evCount); err != nil {
			continue
		}
		items = append(items, map[string]interface{}{
			"operation_id":   opID,
			"domain":         bizType,
			"status":         status,
			"timestamp":      createdAt,
			"evidence_count": evCount,
			"authority":      "AUTHORITATIVE",
		})
	}
	response.Success(w, r, map[string]interface{}{
		"vehicle_id": vehicleID,
		"activity":   items,
		"mainline":   "operation_id",
		"authority":  "AUTHORITATIVE",
		"freshness":  "LIVE",
	})
}

