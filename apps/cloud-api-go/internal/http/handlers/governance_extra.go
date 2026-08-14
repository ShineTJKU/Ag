package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"aegisdrive/cloud-api-go/internal/http/response"
)

// ---------- Entities ----------

// ListGovernanceEntities returns a list of governance entities from MySQL (vehicles + gateways).
func (h *Handlers) ListGovernanceEntities(w http.ResponseWriter, r *http.Request) {
	entities := []map[string]interface{}{}

	// Query vehicles
	vRows, err := h.DB.QueryContext(r.Context(), `
		SELECT vehicle_id, model, owner, status, risk_level, created_at
		FROM vehicles ORDER BY created_at DESC
	`)
	if err == nil {
		defer vRows.Close()
		for vRows.Next() {
			var vehicleID, model, owner, status, riskLevel string
			var createdAt time.Time
			if err := vRows.Scan(&vehicleID, &model, &owner, &status, &riskLevel, &createdAt); err != nil {
				continue
			}
			entities = append(entities, map[string]interface{}{
				"entity_id":     vehicleID,
				"entity_type":   "vehicle",
				"subject_name":  model,
				"chain_address": "",
				"status":        status,
				"latest_tx_hash": nil,
				"registered_at": createdAt,
			})
		}
	}

	// Query gateways
	gRows, err := h.DB.QueryContext(r.Context(), `
		SELECT gateway_id, software_version, trust_status, status, risk_level, enrolled_at
		FROM gateways ORDER BY enrolled_at DESC
	`)
	if err == nil {
		defer gRows.Close()
		for gRows.Next() {
			var gatewayID, swVersion, trustStatus, status, riskLevel string
			var enrolledAt time.Time
			if err := gRows.Scan(&gatewayID, &swVersion, &trustStatus, &status, &riskLevel, &enrolledAt); err != nil {
				continue
			}
			entities = append(entities, map[string]interface{}{
				"entity_id":     gatewayID,
				"entity_type":   "gateway",
				"subject_name":  fmt.Sprintf("Gateway %s", gatewayID),
				"chain_address": "",
				"status":        status,
				"latest_tx_hash": nil,
				"registered_at": enrolledAt,
			})
		}
	}

	response.Success(w, r, entities)
}

// ---------- Identities ----------

// ListIdentities returns a list of identities from MySQL (vehicles + gateways).
func (h *Handlers) ListIdentities(w http.ResponseWriter, r *http.Request) {
	identities := []map[string]interface{}{}

	// Vehicles
	vRows, err := h.DB.QueryContext(r.Context(), `
		SELECT vehicle_id, model, status, created_at FROM vehicles ORDER BY created_at DESC
	`)
	if err == nil {
		defer vRows.Close()
		for vRows.Next() {
			var vehicleID, model, status string
			var createdAt time.Time
			if err := vRows.Scan(&vehicleID, &model, &status, &createdAt); err != nil {
				continue
			}
			identities = append(identities, map[string]interface{}{
				"entity_id":     vehicleID,
				"entity_type":   "vehicle",
				"subject_name":  model,
				"chain_address": "",
				"status":        status,
				"latest_tx_hash": nil,
				"identifier":    fmt.Sprintf("did:aegis:vehicle:%s", vehicleID),
				"verified":      status == "ACTIVE",
			})
		}
	}

	// Gateways
	gRows, err := h.DB.QueryContext(r.Context(), `
		SELECT gateway_id, trust_status, status, enrolled_at FROM gateways ORDER BY enrolled_at DESC
	`)
	if err == nil {
		defer gRows.Close()
		for gRows.Next() {
			var gatewayID, trustStatus, status string
			var enrolledAt time.Time
			if err := gRows.Scan(&gatewayID, &trustStatus, &status, &enrolledAt); err != nil {
				continue
			}
			identities = append(identities, map[string]interface{}{
				"entity_id":     gatewayID,
				"entity_type":   "gateway",
				"subject_name":  fmt.Sprintf("Gateway %s", gatewayID),
				"chain_address": "",
				"status":        status,
				"latest_tx_hash": nil,
				"identifier":    fmt.Sprintf("did:aegis:gateway:%s", gatewayID),
				"verified":      trustStatus == "TRUSTED",
			})
		}
	}

	response.Success(w, r, identities)
}

// GetIdentity returns a single identity by entity ID.
func (h *Handlers) GetIdentity(w http.ResponseWriter, r *http.Request) {
	entityID := chi.URLParam(r, "entityId")

	// Try vehicle first
	var model, status string
	var createdAt time.Time
	err := h.DB.QueryRowContext(r.Context(), `
		SELECT model, status, created_at FROM vehicles WHERE vehicle_id = ?
	`, entityID).Scan(&model, &status, &createdAt)
	if err == nil {
		response.Success(w, r, map[string]interface{}{
			"entity_id":      entityID,
			"entity_type":    "vehicle",
			"subject_name":   model,
			"chain_address":  "",
			"status":         status,
			"latest_tx_hash": nil,
			"identifier":     fmt.Sprintf("did:aegis:vehicle:%s", entityID),
			"verified":       status == "ACTIVE",
		})
		return
	}

	// Try gateway
	var trustStatus, gwStatus string
	var enrolledAt time.Time
	err = h.DB.QueryRowContext(r.Context(), `
		SELECT trust_status, status, enrolled_at FROM gateways WHERE gateway_id = ?
	`, entityID).Scan(&trustStatus, &gwStatus, &enrolledAt)
	if err == nil {
		response.Success(w, r, map[string]interface{}{
			"entity_id":      entityID,
			"entity_type":    "gateway",
			"subject_name":   fmt.Sprintf("Gateway %s", entityID),
			"chain_address":  "",
			"status":         gwStatus,
			"latest_tx_hash": nil,
			"identifier":     fmt.Sprintf("did:aegis:gateway:%s", entityID),
			"verified":       trustStatus == "TRUSTED",
		})
		return
	}

	response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "entity not found")
}

// ---------- Trusted Nodes ----------

// ListTrustedNodes returns trusted gateway nodes from MySQL.
func (h *Handlers) ListTrustedNodes(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT gateway_id, ip_address, online_status, trust_status, software_version, last_seen_at
		FROM gateways WHERE trust_status = 'TRUSTED' ORDER BY gateway_id
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query trusted nodes")
		return
	}
	defer rows.Close()

	nodes := []map[string]interface{}{}
	for rows.Next() {
		var gatewayID, ipAddress, onlineStatus, trustStatus, swVersion string
		var lastSeen time.Time
		if err := rows.Scan(&gatewayID, &ipAddress, &onlineStatus, &trustStatus, &swVersion, &lastSeen); err != nil {
			continue
		}
		nodes = append(nodes, map[string]interface{}{
			"node_id":   gatewayID,
			"node_type": "gateway",
			"endpoint":  ipAddress,
			"status":    onlineStatus,
			"trust_status": trustStatus,
			"software_version": swVersion,
			"last_seen_at": lastSeen,
		})
	}

	response.Success(w, r, nodes)
}

// ---------- Authorizations ----------

// ListAuthorizations returns a list of authorizations from MySQL (bindings + key grants).
func (h *Handlers) ListAuthorizations(w http.ResponseWriter, r *http.Request) {
	auths := []map[string]interface{}{}

	// Vehicle-gateway bindings
	bRows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, vehicle_id, gateway_id, COALESCE(status, 'WAITING_GATEWAY'), created_at
		FROM vehicle_gateway_bindings ORDER BY created_at DESC
	`)
	if err == nil {
		defer bRows.Close()
		for bRows.Next() {
			var id int64
			var vehicleID, gatewayID, status string
			var createdAt time.Time
			if err := bRows.Scan(&id, &vehicleID, &gatewayID, &status, &createdAt); err != nil {
				continue
			}
			auths = append(auths, map[string]interface{}{
				"grant_id":   fmt.Sprintf("BIND-%d", id),
				"entity_id":  vehicleID,
				"domain":     "fleet_binding",
				"status":     status,
				"granted_at": createdAt,
				"expires_at": nil,
			})
		}
	}

	// OTA key grants
	gRows, err := h.DB.QueryContext(r.Context(), `
		SELECT key_grant_id, vehicle_id, release_id, status, created_at, updated_at, expires_at
		FROM ota_key_grants ORDER BY created_at DESC
	`)
	if err == nil {
		defer gRows.Close()
		for gRows.Next() {
			var grantID, vehicleID, firmwareID, status string
			var createdAt, updatedAt time.Time
			var expiresAt sql.NullTime
			if err := gRows.Scan(&grantID, &vehicleID, &firmwareID, &status, &createdAt, &updatedAt, &expiresAt); err != nil {
				continue
			}
			grant := map[string]interface{}{
				"grant_id":   grantID,
				"entity_id":  vehicleID,
				"domain":     "ota_access",
				"status":     status,
				"granted_at": createdAt,
			}
			if expiresAt.Valid {
				grant["expires_at"] = expiresAt.Time.Format(time.RFC3339)
			} else {
				grant["expires_at"] = nil
			}
			auths = append(auths, grant)
		}
	}

	response.Success(w, r, auths)
}

// ListAuthorizationsExpiring returns authorizations expiring within 30 days.
func (h *Handlers) ListAuthorizationsExpiring(w http.ResponseWriter, r *http.Request) {
	// OTA key grants don't have expiry; check firmware releases valid_until
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT r.release_id, r.target_vehicle, r.valid_until, r.status
		FROM firmware_releases r
		WHERE r.valid_until IS NOT NULL
		  AND r.valid_until <= DATE_ADD(NOW(), INTERVAL 30 DAY)
		  AND r.valid_until > NOW()
		  AND r.status NOT IN ('REVOKED')
		ORDER BY r.valid_until ASC
	`)
	if err != nil {
		response.Success(w, r, []interface{}{})
		return
	}
	defer rows.Close()

	auths := []map[string]interface{}{}
	for rows.Next() {
		var releaseID, targetVehicle, status string
		var validUntil time.Time
		if err := rows.Scan(&releaseID, &targetVehicle, &validUntil, &status); err != nil {
			continue
		}
		auths = append(auths, map[string]interface{}{
			"grant_id":   fmt.Sprintf("FW-%s", releaseID),
			"entity_id":  targetVehicle,
			"domain":     "firmware_validity",
			"status":     "EXPIRING",
			"granted_at": validUntil.AddDate(-1, 0, 0),
			"expires_at": validUntil,
		})
	}

	response.Success(w, r, auths)
}

// GetAuthorization returns a single authorization by grant ID.
func (h *Handlers) GetAuthorization(w http.ResponseWriter, r *http.Request) {
	grantID := chi.URLParam(r, "grantId")

	// Try OTA key grant
	var vehicleID, firmwareID, status string
	var createdAt, updatedAt time.Time
	err := h.DB.QueryRowContext(r.Context(), `
		SELECT vehicle_id, firmware_id, status, created_at, updated_at
		FROM ota_key_grants WHERE key_grant_id = ?
	`, grantID).Scan(&vehicleID, &firmwareID, &status, &createdAt, &updatedAt)
	if err == nil {
		response.Success(w, r, map[string]interface{}{
			"grant_id":   grantID,
			"entity_id":  vehicleID,
			"domain":     "ota_access",
			"status":     status,
			"granted_at": createdAt,
			"expires_at": nil,
		})
		return
	}

	response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "authorization not found")
}

// ---------- Revocations ----------

// ListRevocations returns revocation records from operator_audit_logs.
func (h *Handlers) ListRevocations(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, action, target_type, target_id, reason, created_at
		FROM operator_audit_logs
		WHERE action LIKE '%.revok%' OR action LIKE '%.revoke%'
		ORDER BY created_at DESC LIMIT 200
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query revocations")
		return
	}
	defer rows.Close()

	revocations := []map[string]interface{}{}
	for rows.Next() {
		var id int64
		var action, targetType, targetID string
		var reason *string
		var createdAt time.Time
		if err := rows.Scan(&id, &action, &targetType, &targetID, &reason, &createdAt); err != nil {
			continue
		}
		reasonStr := ""
		if reason != nil {
			reasonStr = *reason
		}
		revocations = append(revocations, map[string]interface{}{
			"revocation_id": fmt.Sprintf("REV-%d", id),
			"entity_id":     targetID,
			"action":        action,
			"target_type":   targetType,
			"reason":        reasonStr,
			"revoked_at":    createdAt,
		})
	}

	response.Success(w, r, revocations)
}

// ---------- Trust View ----------

// GetTrustView returns the trust view computed from MySQL gateway/vehicle risk levels.
func (h *Handlers) GetTrustView(w http.ResponseWriter, r *http.Request) {
	views := []map[string]interface{}{}

	// Gateways
	gRows, err := h.DB.QueryContext(r.Context(), `
		SELECT gateway_id, trust_status, risk_level, online_status, last_seen_at
		FROM gateways ORDER BY gateway_id
	`)
	if err == nil {
		defer gRows.Close()
		for gRows.Next() {
			var gatewayID, trustStatus, riskLevel, onlineStatus string
			var lastSeen time.Time
			if err := gRows.Scan(&gatewayID, &trustStatus, &riskLevel, &onlineStatus, &lastSeen); err != nil {
				continue
			}
			reputation, trustLevel, riskPenalty := computeTrustMetrics(trustStatus, riskLevel, onlineStatus)
			views = append(views, map[string]interface{}{
				"entity_id":     gatewayID,
				"reputation":    reputation,
				"trust_level":   trustLevel,
				"risk_penalty":  riskPenalty,
				"last_updated":  lastSeen,
			})
		}
	}

	// Vehicles
	vRows, err := h.DB.QueryContext(r.Context(), `
		SELECT vehicle_id, risk_level, status FROM vehicles ORDER BY vehicle_id
	`)
	if err == nil {
		defer vRows.Close()
		for vRows.Next() {
			var vehicleID, riskLevel, status string
			if err := vRows.Scan(&vehicleID, &riskLevel, &status); err != nil {
				continue
			}
			trustStatus := "UNTRUSTED"
			if status == "ACTIVE" {
				trustStatus = "TRUSTED"
			}
			reputation, trustLevel, riskPenalty := computeTrustMetrics(trustStatus, riskLevel, "ONLINE")
			views = append(views, map[string]interface{}{
				"entity_id":     vehicleID,
				"reputation":    reputation,
				"trust_level":   trustLevel,
				"risk_penalty":  riskPenalty,
				"last_updated":  time.Now(),
			})
		}
	}

	response.Success(w, r, views)
}

func computeTrustMetrics(trustStatus, riskLevel, onlineStatus string) (reputation int, trustLevel string, riskPenalty int) {
	reputation = 50
	riskPenalty = 0

	if trustStatus == "TRUSTED" {
		reputation += 30
	}
	if onlineStatus == "ONLINE" {
		reputation += 10
	}

	switch riskLevel {
	case "LOW":
		reputation += 10
	case "MEDIUM":
		reputation -= 10
		riskPenalty = 10
	case "HIGH":
		reputation -= 30
		riskPenalty = 30
	}

	if reputation < 0 {
		reputation = 0
	}
	if reputation > 100 {
		reputation = 100
	}

	switch {
	case reputation >= 80:
		trustLevel = "TRUSTED"
	case reputation >= 50:
		trustLevel = "NEUTRAL"
	case reputation >= 20:
		trustLevel = "SUSPICIOUS"
	default:
		trustLevel = "BLOCKED"
	}
	return
}

// ---------- Publisher / Vehicle Authorization ----------

// AuthorizePublisher authorizes a publisher entity after verifying pre-conditions.
// The entity must exist and have ACTIVE status with chain confirmation.
func (h *Handlers) AuthorizePublisher(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		EntityID string `json:"entity_id"`
		Domain   string `json:"domain"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	if payload.EntityID == "" || payload.Domain == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "entity_id and domain are required")
		return
	}

	// Pre-check: entity must exist and be ACTIVE with chain confirmation.
	var entityStatus string
	var bindStatus sql.NullString
	var bindBlock sql.NullInt64
	err := h.DB.QueryRowContext(r.Context(), `
		SELECT v.status, b.status, b.bind_block_number
		FROM vehicles v
		LEFT JOIN vehicle_gateway_bindings b ON b.vehicle_id = v.vehicle_id AND b.status = 'ACTIVE'
		WHERE v.vehicle_id = ?
		ORDER BY b.updated_at DESC LIMIT 1
	`, payload.EntityID).Scan(&entityStatus, &bindStatus, &bindBlock)
	if err == sql.ErrNoRows {
		// Try gateway entity
		var gwStatus string
		err2 := h.DB.QueryRowContext(r.Context(), `
			SELECT g.status, b.status, b.bind_block_number
			FROM gateways g
			LEFT JOIN vehicle_gateway_bindings b ON b.gateway_id = g.gateway_id AND b.status = 'ACTIVE'
			WHERE g.gateway_id = ?
			ORDER BY b.updated_at DESC LIMIT 1
		`, payload.EntityID).Scan(&gwStatus, &bindStatus, &bindBlock)
		if err2 == sql.ErrNoRows {
			response.Error(w, r, http.StatusNotFound, "ENTITY_NOT_FOUND", "entity not found")
			return
		}
		if err2 != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to check entity status")
			return
		}
		entityStatus = gwStatus
	}
	if err != nil && err != sql.ErrNoRows {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to check entity status")
		return
	}

	if entityStatus != "ACTIVE" {
		response.Error(w, r, http.StatusConflict, "STATE_CONFLICT",
			fmt.Sprintf("entity status is %s, must be ACTIVE with chain-confirmed binding", entityStatus))
		return
	}
	if !bindStatus.Valid || bindStatus.String != "ACTIVE" {
		response.Error(w, r, http.StatusConflict, "STATE_CONFLICT",
			"no ACTIVE gateway binding found for this entity")
		return
	}
	if !bindBlock.Valid || bindBlock.Int64 <= 0 {
		response.Error(w, r, http.StatusConflict, "STATE_CONFLICT",
			"binding chain confirmation pending (block_number not confirmed)")
		return
	}

	now := time.Now()
	grantID := fmt.Sprintf("GRANT-PUB-%d", now.Unix())

	// PRE-CPDL-OPTHREAD-06: the governance authorization enters the canonical
	// operation ledger from the start (grant persistence is TASK-09; the
	// operation threading + audit is this task).
	govOpID := ""
	if h.OperationSvc != nil {
		govOpID = uuid.NewString()
		if err := h.OperationSvc.Create(r.Context(), h.DB, govOpID, "GOV_AUTHORIZE_PUBLISHER", payload.EntityID); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "OPERATION_LEDGER_FAILED", "operation ledger unavailable: "+err.Error())
			return
		}
	}

	// High-risk governance authorization: audit must persist, else fail loudly.
	if aErr := h.writeOperatorAuditStrict(r, "publisher.authorized", "publisher", payload.EntityID, payload.Domain); aErr != nil {
		slog.Error("operator audit failed for publisher authorization",
			"entity_id", payload.EntityID, "error", aErr.Error())
		response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
			"publisher not authorized because its audit record failed: "+aErr.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"grant_id":   grantID,
		"entity_id":  payload.EntityID,
		"domain":     payload.Domain,
		"granted_at": now,
		"expires_at": now.AddDate(1, 0, 0),
		"status":     "PENDING_CHAIN",
		"operation_id": govOpID,
	})
}

// AuthorizeVehicle authorizes a vehicle entity after verifying pre-conditions.
// The vehicle must be ACTIVE with a chain-confirmed gateway binding.
func (h *Handlers) AuthorizeVehicle(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		EntityID string `json:"entity_id"`
		Domain   string `json:"domain"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	if payload.EntityID == "" || payload.Domain == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "entity_id and domain are required")
		return
	}

	// Pre-check: vehicle must exist, be ACTIVE, and have a chain-confirmed gateway binding.
	var vehicleStatus string
	var bindStatus sql.NullString
	var bindBlock sql.NullInt64
	err := h.DB.QueryRowContext(r.Context(), `
		SELECT v.status, b.status, b.bind_block_number
		FROM vehicles v
		LEFT JOIN vehicle_gateway_bindings b ON b.vehicle_id = v.vehicle_id AND b.status = 'ACTIVE'
		WHERE v.vehicle_id = ?
		ORDER BY b.updated_at DESC LIMIT 1
	`, payload.EntityID).Scan(&vehicleStatus, &bindStatus, &bindBlock)
	if err == sql.ErrNoRows {
		response.Error(w, r, http.StatusNotFound, "ENTITY_NOT_FOUND", "vehicle not found")
		return
	}
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to check vehicle status")
		return
	}

	if vehicleStatus != "ACTIVE" {
		response.Error(w, r, http.StatusConflict, "STATE_CONFLICT",
			fmt.Sprintf("vehicle status is %s, must be ACTIVE with chain-confirmed binding", vehicleStatus))
		return
	}
	if !bindStatus.Valid || bindStatus.String != "ACTIVE" {
		response.Error(w, r, http.StatusConflict, "STATE_CONFLICT",
			"no ACTIVE gateway binding found for this vehicle")
		return
	}
	if !bindBlock.Valid || bindBlock.Int64 <= 0 {
		response.Error(w, r, http.StatusConflict, "STATE_CONFLICT",
			"binding chain confirmation pending (block_number not confirmed)")
		return
	}

	now := time.Now()
	grantID := fmt.Sprintf("GRANT-VEH-%d", now.Unix())

	// PRE-CPDL-OPTHREAD-06: governance authorization enters the operation ledger.
	govOpID := ""
	if h.OperationSvc != nil {
		govOpID = uuid.NewString()
		if err := h.OperationSvc.Create(r.Context(), h.DB, govOpID, "GOV_AUTHORIZE_VEHICLE", payload.EntityID); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "OPERATION_LEDGER_FAILED", "operation ledger unavailable: "+err.Error())
			return
		}
	}

	// High-risk governance authorization: audit must persist, else fail loudly.
	if aErr := h.writeOperatorAuditStrict(r, "vehicle.authorized", "vehicle", payload.EntityID, payload.Domain); aErr != nil {
		slog.Error("operator audit failed for vehicle authorization",
			"entity_id", payload.EntityID, "error", aErr.Error())
		response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
			"vehicle not authorized because its audit record failed: "+aErr.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"grant_id":   grantID,
		"entity_id":  payload.EntityID,
		"domain":     payload.Domain,
		"granted_at": now,
		"expires_at": now.AddDate(1, 0, 0),
		"status":     "PENDING_CHAIN",
		"operation_id": govOpID,
	})
}
