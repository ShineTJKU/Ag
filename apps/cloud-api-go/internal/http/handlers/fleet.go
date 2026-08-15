package handlers

import (
	"net/http"
	"strings"
	"time"

	"aegisdrive/cloud-api-go/internal/http/response"
)

// FleetStatus returns aggregated fleet status counts from the database.
func (h *Handlers) FleetStatus(w http.ResponseWriter, r *http.Request) {
	var totalVehicles int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM vehicles`).Scan(&totalVehicles)

	// BINDING CARD-03: availability is DERIVED from the binding lifecycle, NOT
	// from vehicles.status (which is the VehicleRegistrationState dimension:
	// REGISTERED/SUSPENDED/DECOMMISSIONED). A vehicle is AVAILABLE when it has a
	// receipt-gated ACTIVE binding (vehicle_gateway_bindings.status, promoted by
	// the outbox worker only on a real chain receipt).
	var onlineVehicles int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(DISTINCT vehicle_id) FROM vehicle_gateway_bindings WHERE status IN ('BOUND','ACTIVE')`).Scan(&onlineVehicles)

	// offline = not currently available (no active binding). Derived, honest.
	offlineVehicles := totalVehicles - onlineVehicles
	if offlineVehicles < 0 {
		offlineVehicles = 0
	}

	var totalGateways int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM gateways`).Scan(&totalGateways)

	var onlineGateways int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM gateways WHERE online_status = 'ONLINE'`).Scan(&onlineGateways)

	var highRiskVehicles int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM vehicles WHERE risk_level = 'HIGH'`).Scan(&highRiskVehicles)

	var otaPending int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM vehicles WHERE ota_status = 'PENDING'`).Scan(&otaPending)

	var otaReceived int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM vehicles WHERE ota_status = 'RECEIVED'`).Scan(&otaReceived)

	// Calculate OTA success rate from real data:
	// success = vehicles with ota_status RECEIVED or COMPLETED
	// total_attempted = success + FAILED
	var otaSuccess, otaFailed int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM vehicles WHERE ota_status IN ('RECEIVED','COMPLETED')`).Scan(&otaSuccess)
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM vehicles WHERE ota_status = 'FAILED'`).Scan(&otaFailed)

	otaSuccessRate := 100.0
	if otaSuccess+otaFailed > 0 {
		otaSuccessRate = float64(otaSuccess) / float64(otaSuccess+otaFailed) * 100.0
	}

	response.Success(w, r, map[string]interface{}{
		"total_vehicles":     totalVehicles,
		"online_vehicles":    onlineVehicles,
		"offline_vehicles":   offlineVehicles,
		"total_gateways":     totalGateways,
		"online_gateways":    onlineGateways,
		"high_risk_vehicles": highRiskVehicles,
		"ota_pending":        otaPending,
		"ota_received":       otaReceived,
		"ota_success_rate":   otaSuccessRate,
		"status":             "OPERATIONAL",
	})
}

// OTADistribution returns OTA version distribution data from the database.
// Groups vehicles by their current_version field and calculates percentages.
func (h *Handlers) OTADistribution(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT
			COALESCE(NULLIF(current_version, ''), 'unknown') AS version,
			COUNT(*) AS count
		FROM vehicles
		WHERE current_version IS NOT NULL
		GROUP BY COALESCE(NULLIF(current_version, ''), 'unknown')
		ORDER BY count DESC
		LIMIT 20
	`)
	if err != nil {
		response.Success(w, r, []interface{}{})
		return
	}
	defer rows.Close()

	type versionEntry struct {
		Version   string  `json:"version"`
		Count     int     `json:"count"`
		Percentage float64 `json:"percentage"`
		Status    string  `json:"status"`
	}

	var entries []versionEntry
	var totalVehicles int

	// First pass: collect data and count total
	for rows.Next() {
		var v string
		var c int
		if err := rows.Scan(&v, &c); err != nil {
			continue
		}
		entries = append(entries, versionEntry{
			Version: v,
			Count:   c,
			Status:  "current",
		})
		totalVehicles += c
	}

	// If no vehicles with versions, check firmware_releases for available versions
	if totalVehicles == 0 {
		releaseRows, err := h.DB.QueryContext(r.Context(), `
			SELECT version, created_at FROM firmware_releases
			ORDER BY created_at DESC LIMIT 10
		`)
		if err == nil {
			defer releaseRows.Close()
			for releaseRows.Next() {
				var ver string
				var created time.Time
				if err := releaseRows.Scan(&ver, &created); err != nil {
					continue
				}
				entries = append(entries, versionEntry{
					Version: ver,
					Count:   0,
					Status:  "available",
				})
			}
		}
	}

	// Determine the latest version from firmware_releases
	var latestVersion string
	h.DB.QueryRowContext(r.Context(), `
		SELECT version FROM firmware_releases ORDER BY created_at DESC LIMIT 1
	`).Scan(&latestVersion)

	// Calculate percentages and assign status
	for i := range entries {
		if totalVehicles > 0 {
			entries[i].Percentage = float64(entries[i].Count) / float64(totalVehicles) * 100.0
		}
		if latestVersion != "" && entries[i].Version == latestVersion {
			entries[i].Status = "current"
		} else if entries[i].Version == "unknown" || entries[i].Version == "" {
			entries[i].Status = "outdated"
		} else if latestVersion != "" && entries[i].Version != latestVersion {
			entries[i].Status = "outdated"
		}
	}

	if entries == nil {
		entries = []versionEntry{}
	}

	response.Success(w, r, entries)
}

// SecurityStream returns recent security events from the evidence_events table.
func (h *Handlers) SecurityStream(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT
			COALESCE(event_type, 'unknown') AS event_type,
			COALESCE(entity_id, vehicle_id, 'N/A') AS vehicle_id,
			COALESCE(actor, gateway_id, 'N/A') AS gateway_id,
			COALESCE(anchor_status, 'PENDING') AS result,
			COALESCE(current_hash, '') AS hash,
			COALESCE(entity_type, 'vehicle') AS entity_type,
			created_at
		FROM evidence_events
		ORDER BY created_at DESC
		LIMIT 50
	`)
	if err != nil {
		response.Success(w, r, []interface{}{})
		return
	}
	defer rows.Close()

	type securityEvent struct {
		EventType  string    `json:"event_type"`
		VehicleID  string    `json:"vehicle_id"`
		GatewayID  string    `json:"gateway_id"`
		RiskLevel  string    `json:"risk_level"`
		Result     string    `json:"result"`
		Message    string    `json:"message"`
		Timestamp  time.Time `json:"timestamp"`
	}

	events := []securityEvent{}
	for rows.Next() {
		var ev securityEvent
		var hash string
		var entityType string
		if err := rows.Scan(&ev.EventType, &ev.VehicleID, &ev.GatewayID, &ev.Result, &hash, &entityType, &ev.Timestamp); err != nil {
			continue
		}

		// Derive risk level and message from event type and result
		ev.RiskLevel = "LOW"
		ev.Message = ev.EventType + " completed"
		if ev.Result == "FAILED" || ev.Result == "REVERTED" {
			ev.RiskLevel = "HIGH"
			ev.Message = ev.EventType + " failed"
		}
		if containsAny(ev.EventType, "anomaly", "attack", "tamper", "unauthorized") {
			ev.RiskLevel = "HIGH"
			ev.Message = ev.EventType + " detected"
		}
		if containsAny(ev.EventType, "verify", "check", "attest") && ev.Result != "FAILED" {
			ev.RiskLevel = "MEDIUM"
		}

		events = append(events, ev)
	}

	response.Success(w, r, events)
}

// containsAny checks if s contains any of the substrings (case-insensitive).
func containsAny(s string, subs ...string) bool {
	sLower := strings.ToLower(s)
	for _, sub := range subs {
		if strings.Contains(sLower, strings.ToLower(sub)) {
			return true
		}
	}
	return false
}

