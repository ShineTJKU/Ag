package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/application/otacampaignsvc"
	"aegisdrive/cloud-api-go/internal/application/otainstalltaskssvc"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// ---------- Access Grants ----------

// CreateAccessGrant creates an OTA access grant.
//
// AUD-02/AUD-03 main path: INSERT into the new ota_access_grants table
// (clean authorization-only semantics, separate from CEK wrap material).
// The legacy ota_key_grants row is retained as a LEGACY_COMPAT dual-write so
// existing read paths that still consult the legacy table keep working
// during the compat stage. A legacy dual-write failure is logged via
// slog.Warn — it is NOT silently swallowed — but is non-fatal because the
// authoritative authorization record now lives in ota_access_grants.
//
// Permission gates enforced before the INSERT:
//   - vehicle must exist and not be revoked (revoked grant rejected)
//   - gateway must exist and not be revoked when gateway_id is supplied
//     (gateway mismatch rejected)
//   - vehicle-gateway binding must exist when both are supplied
//     (vehicle mismatch / gateway mismatch rejected)
//   - an existing ACTIVE, non-expired grant for the same scope is returned
//     idempotently instead of creating a duplicate; an expired existing
//     grant is rejected so the caller must explicitly revoke it first
//     (expired grant rejected)
func (h *Handlers) CreateAccessGrant(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		FirmwareID  string `json:"firmware_id"`
		ScopeType   string `json:"scope_type"`
		CampaignID  string `json:"campaign_id"`
		TargetModel string `json:"target_model"`
		VehicleID   string `json:"vehicle_id"`
		GatewayID   string `json:"gateway_id"`
		// F-039 (API-FULL-CONTRACT-ACCEPTANCE-V1): the API previously hardcoded
		// scope='OTA_INSTALL', so the KeyGrant happy path (which requires a
		// KEY_DECRYPT grant) was unreachable through any API. Optional scope
		// defaults to OTA_INSTALL; KEY_DECRYPT provisions key-delivery grants.
		Scope string `json:"scope"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	if payload.FirmwareID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "firmware_id is required")
		return
	}

	scopeType := payload.ScopeType
	if scopeType == "" {
		if payload.CampaignID != "" {
			scopeType = "campaign"
		} else if payload.TargetModel != "" {
			scopeType = "model"
		} else {
			scopeType = "vehicle"
		}
	}

	scopeValue := ""
	vehicleID := payload.VehicleID
	gatewayID := payload.GatewayID
	onChainStatus := "skipped"
	var txHash string

	// F-039: grant scope — default OTA_INSTALL; KEY_DECRYPT supported for the
	// key-grant delivery path. Any other scope is rejected (no silent fallback).
	grantScope := payload.Scope
	if grantScope == "" {
		grantScope = "OTA_INSTALL"
	}
	if grantScope != "OTA_INSTALL" && grantScope != "KEY_DECRYPT" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "scope must be OTA_INSTALL or KEY_DECRYPT")
		return
	}
	switch scopeType {
	case "campaign":
		if payload.CampaignID == "" {
			response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "campaign_id is required for campaign scope")
			return
		}
		scopeValue = payload.CampaignID
	case "model":
		if payload.TargetModel == "" {
			response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "target_model is required for model scope")
			return
		}
		scopeValue = payload.TargetModel
	case "vehicle":
		if payload.VehicleID == "" {
			response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "vehicle_id is required for vehicle scope")
			return
		}
		scopeValue = payload.VehicleID
	default:
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "scope_type must be campaign, model or vehicle")
		return
	}

	// --- Permission gates ---------------------------------------------------
	// Vehicle must exist and must not be revoked. A revoked vehicle can no
	// longer receive OTA access grants (revoked grant rejected).
	if vehicleID != "" {
		var vehicleStatus string
		err := h.DB.QueryRowContext(r.Context(),
			`SELECT status FROM vehicles WHERE vehicle_id = ?`, vehicleID,
		).Scan(&vehicleStatus)
		if err != nil {
			if err == sql.ErrNoRows {
				response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "vehicle not found")
				return
			}
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query vehicle")
			return
		}
		if strings.EqualFold(vehicleStatus, "revoked") {
			response.Error(w, r, http.StatusForbidden, "FORBIDDEN", "vehicle is revoked — revoked grant rejected")
			return
		}
	}

	// Gateway must exist and must not be revoked when supplied. A revoked
	// gateway cannot be the target of a new access grant (gateway mismatch
	// rejected / revoked gateway rejected).
	if gatewayID != "" {
		var gatewayStatus string
		err := h.DB.QueryRowContext(r.Context(),
			`SELECT status FROM gateways WHERE gateway_id = ?`, gatewayID,
		).Scan(&gatewayStatus)
		if err != nil {
			if err == sql.ErrNoRows {
				response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "gateway not found")
				return
			}
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query gateway")
			return
		}
		if strings.EqualFold(gatewayStatus, "revoked") {
			response.Error(w, r, http.StatusForbidden, "FORBIDDEN", "gateway is revoked — revoked grant rejected")
			return
		}
	}

	// Vehicle-gateway binding must exist when both are supplied. A missing
	// binding means the gateway is not authorized to act for this vehicle
	// (vehicle mismatch rejected / gateway mismatch rejected).
	if vehicleID != "" && gatewayID != "" {
		var bindingID int64
		err := h.DB.QueryRowContext(r.Context(), `
			SELECT id FROM vehicle_gateway_bindings
			WHERE vehicle_id = ? AND gateway_id = ?
		`, vehicleID, gatewayID).Scan(&bindingID)
		if err != nil {
			if err == sql.ErrNoRows {
				response.Error(w, r, http.StatusForbidden, "FORBIDDEN",
					"no binding between vehicle and gateway — vehicle/gateway mismatch rejected")
				return
			}
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query binding")
			return
		}
	}

	now := time.Now()
	// F-014: AG-<unix-seconds> collided for two same-second logical operations and
	// INSERT IGNORE silently dropped the second row while still returning 200.
	grantID := fmt.Sprintf("AG-%d-%06d", now.Unix(), now.UnixNano()%1000000)
	expiresAt := now.Add(30 * 24 * time.Hour)
	// F-039: the scope is part of the logical operation — a KEY_DECRYPT grant and
	// an OTA_INSTALL grant for the same (firmware, vehicle, gateway) must not
	// collide on the idempotency lookup.
	idempotencyKey := fmt.Sprintf("createaccessgrant:%s:%s:%s:%s:%s:%s",
		payload.FirmwareID, scopeType, scopeValue, vehicleID, gatewayID, grantScope)

	// --- Idempotency / expired-grant gate ----------------------------------
	// Check the new ota_access_grants table for an existing grant with the
	// same idempotency key. If an ACTIVE, non-expired grant exists, return
	// it instead of creating a duplicate. If the existing grant is expired
	// or revoked, the caller must explicitly revoke/replace it first
	// (expired grant rejected).
	var existingGrantID string
	var existingStatus string
	var existingRevokedAt sql.NullTime
	var existingExpiresAt sql.NullTime
	err := h.DB.QueryRowContext(r.Context(), `
		SELECT grant_id, status, revoked_at, expires_at
		FROM ota_access_grants
		WHERE idempotency_key = ?
		ORDER BY created_at DESC LIMIT 1
	`, idempotencyKey).Scan(&existingGrantID, &existingStatus, &existingRevokedAt, &existingExpiresAt)
	if err != nil && err != sql.ErrNoRows {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to check existing access grant: "+err.Error())
		return
	}
	if err == nil && existingGrantID != "" {
		// expired grant rejected — caller must revoke first.
		if existingExpiresAt.Valid && existingExpiresAt.Time.Before(now) {
			response.Error(w, r, http.StatusConflict, "CONFLICT",
				"existing access grant is expired — revoke it before creating a new one (expired grant rejected)")
			return
		}
		// revoked grant rejected — caller must revoke first.
		if existingRevokedAt.Valid || strings.EqualFold(existingStatus, "REVOKED") {
			response.Error(w, r, http.StatusConflict, "CONFLICT",
				"existing access grant is revoked — create a new one explicitly (revoked grant rejected)")
			return
		}
		// ACTIVE, non-expired — idempotent return.
		response.Success(w, r, map[string]interface{}{
			"grant_id":        existingGrantID,
			"firmware_id":     payload.FirmwareID,
			"scope_type":      scopeType,
			"scope_value":     scopeValue,
			"campaign_id":     payload.CampaignID,
			"target_model":    payload.TargetModel,
			"vehicle_id":      payload.VehicleID,
			"gateway_id":      payload.GatewayID,
			"scope":           grantScope,
			"status":          "granted",
			"created_at":      now,
			"on_chain_status": "skipped",
			"tx_hash":         "",
			"idempotent":      true,
		})
		return
	}

	// --- Main path: INSERT into ota_access_grants --------------------------
	// AUD-02/AUD-03 primary write. ota_access_grants is the authorization
	// authority (no CEK wrap material). INSERT IGNORE makes this idempotent
	// against the uq_oag_scope unique index.
	_, err = h.DB.ExecContext(r.Context(), `
		INSERT IGNORE INTO ota_access_grants
			(grant_id, release_id, campaign_id, vehicle_id, gateway_id,
			 scope, status, created_at, expires_at, idempotency_key)
		VALUES (?, ?, ?, ?, ?, ?, 'ACTIVE', ?, ?, ?)
	`, grantID, payload.FirmwareID, payload.CampaignID, vehicleID, gatewayID,
		grantScope, now, expiresAt, idempotencyKey)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR",
			"failed to create access grant in ota_access_grants: "+err.Error())
		return
	}

	// --- LEGACY_COMPAT dual-write into ota_key_grants ----------------------
	// The legacy ota_key_grants table historically carried both authorization
	// and CEK wrap material. During the LEGACY_COMPAT stage we mirror the
	// authorization row into the legacy table so existing read paths that
	// still consult ota_key_grants keep working. A failure here is
	// non-fatal (the authoritative record is in ota_access_grants) but is
	// logged via slog.Warn — it is NOT silently swallowed — so migration
	// progress stays observable.
	legacyGrantID := fmt.Sprintf("LEG-%d-%06d", now.Unix(), now.UnixNano()%1000000)
	if _, dwErr := h.DB.ExecContext(r.Context(), `
		INSERT IGNORE INTO ota_key_grants
			(key_grant_id, release_id, scope_type, scope_value, campaign_id,
			 vehicle_id, gateway_id, status, revoked, expires_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, NULLIF(?, ''), ?, ?, 'active', 0, ?, ?, ?)
	`, legacyGrantID, payload.FirmwareID, scopeType, scopeValue, payload.CampaignID,
		vehicleID, gatewayID, expiresAt, now, now); dwErr != nil {
		slog.Warn("CreateAccessGrant: LEGACY_COMPAT ota_key_grants dual-write failed (non-fatal, authoritative record is in ota_access_grants)",
			"grant_id", grantID, "legacy_grant_id", legacyGrantID, "error", dwErr.Error())
	}

	// Audit log (high-risk grant issuance: strict — a grant without its audit
	// record fails the response loudly).
	if aErr := h.writeOperatorAuditStrict(r, "access_grant.created", "grant", grantID,
		fmt.Sprintf("firmware=%s scope=%s scope_value=%s vehicle=%s gateway=%s",
			payload.FirmwareID, scopeType, scopeValue, vehicleID, gatewayID)); aErr != nil {
		slog.Error("operator audit failed after OTA access grant create",
			"grant_id", grantID, "error", aErr.Error())
		response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
			"access grant created but audit failed: "+aErr.Error())
		return
	}

	// Vehicle exception grants can still be mirrored on-chain. Batch grants stay local to avoid fake per-car writes.
	if scopeType == "vehicle" && h.ChainRegistry != nil {
		validUntil := expiresAt.Unix() // 30-day validity
		receipt, chainErr := h.ChainRegistry.GrantAccess(r.Context(), grantID, payload.FirmwareID, payload.VehicleID, validUntil)
		if chainErr != nil {
			slog.Warn("ota: on-chain grantAccess failed", "grant_id", grantID, "error", chainErr)
			onChainStatus = "failed"
		} else if receipt.Status == "0x0" {
			slog.Warn("ota: on-chain grantAccess reverted", "grant_id", grantID, "tx", receipt.Hash)
			onChainStatus = "reverted"
		} else {
			onChainStatus = "anchored"
			txHash = receipt.Hash
			slog.Info("ota: access grant anchored on-chain", "grant_id", grantID, "tx", txHash)
		}
	}

	response.Success(w, r, map[string]interface{}{
		"grant_id":        grantID,
		"firmware_id":     payload.FirmwareID,
		"scope_type":      scopeType,
		"scope_value":     scopeValue,
		"campaign_id":     payload.CampaignID,
		"target_model":    payload.TargetModel,
		"vehicle_id":      payload.VehicleID,
		"gateway_id":      payload.GatewayID,
		"status":          "granted",
		"created_at":      now,
		"on_chain_status": onChainStatus,
		"tx_hash":         txHash,
	})
}

func (h *Handlers) listCampaignTargetVehicles(ctx context.Context, releaseID string) ([]string, int, error) {
	var targetModel sql.NullString
	var targetVehicle sql.NullString
	if err := h.DB.QueryRowContext(ctx, `
		SELECT target_model, target_vehicle FROM firmware_releases WHERE release_id = ?
	`, releaseID).Scan(&targetModel, &targetVehicle); err != nil {
		return nil, 0, err
	}

	targetVehicles := make([]string, 0)
	switch {
	case targetVehicle.Valid && targetVehicle.String != "":
		targetVehicles = append(targetVehicles, targetVehicle.String)
	case targetModel.Valid && targetModel.String != "":
		rows, err := h.DB.QueryContext(ctx, `
			SELECT vehicle_id FROM vehicles WHERE model = ? ORDER BY vehicle_id ASC
		`, targetModel.String)
		if err != nil {
			return nil, 0, err
		}
		defer rows.Close()
		for rows.Next() {
			var vehicleID string
			if err := rows.Scan(&vehicleID); err != nil {
				return nil, 0, err
			}
			targetVehicles = append(targetVehicles, vehicleID)
		}
		if err := rows.Err(); err != nil {
			return nil, 0, err
		}
	default:
		rows, err := h.DB.QueryContext(ctx, `SELECT vehicle_id FROM vehicles ORDER BY vehicle_id ASC`)
		if err != nil {
			return nil, 0, err
		}
		defer rows.Close()
		for rows.Next() {
			var vehicleID string
			if err := rows.Scan(&vehicleID); err != nil {
				return nil, 0, err
			}
			targetVehicles = append(targetVehicles, vehicleID)
		}
		if err := rows.Err(); err != nil {
			return nil, 0, err
		}
	}

	return targetVehicles, len(targetVehicles), nil
}

// ---------- Campaigns ----------

// ListCampaigns returns OTA campaigns from MySQL.
func (h *Handlers) ListCampaigns(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT campaign_id, release_id, name, status, strategy, target_count, completed_count, failed_count,
		       started_at, completed_at, created_at
		FROM ota_campaigns ORDER BY created_at DESC
	`)
	if err != nil {
		response.Success(w, r, []interface{}{})
		return
	}
	defer rows.Close()

	campaigns := []map[string]interface{}{}
	for rows.Next() {
		var campaignID, releaseID, name, status, strategy string
		var targetCount, completedCount, failedCount int
		var startedAt, completedAt, createdAt *time.Time
		if err := rows.Scan(&campaignID, &releaseID, &name, &status, &strategy,
			&targetCount, &completedCount, &failedCount,
			&startedAt, &completedAt, &createdAt); err != nil {
			continue
		}
		entry := map[string]interface{}{
			"campaign_id":     campaignID,
			"release_id":      releaseID,
			"name":            name,
			"status":          status,
			"strategy":        strategy,
			"target_count":    targetCount,
			"completed_count": completedCount,
			"failed_count":    failedCount,
		}
		targetVehicles, derivedTargetCount, targetErr := h.listCampaignTargetVehicles(r.Context(), releaseID)
		if targetErr == nil {
			entry["target_vehicles"] = targetVehicles
			entry["target_count"] = derivedTargetCount
		} else {
			entry["target_vehicles"] = []string{}
		}
		if createdAt != nil {
			entry["created_at"] = *createdAt
		}
		if startedAt != nil {
			entry["started_at"] = *startedAt
		}
		if completedAt != nil {
			entry["completed_at"] = *completedAt
		}
		campaigns = append(campaigns, entry)
	}

	response.Success(w, r, campaigns)
}

// CreateCampaign creates a new OTA campaign in MySQL.
func (h *Handlers) CreateCampaign(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Name       string   `json:"name"`
		FirmwareID string   `json:"firmware_id"`
		ReleaseID  string   `json:"release_id"`
		Strategy   string   `json:"strategy"`
		Targets    []struct {
			VehicleID string `json:"vehicle_id"`
			GatewayID string `json:"gateway_id"`
		} `json:"targets"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	if payload.Name == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "name is required")
		return
	}

	now := time.Now()
	campaignID := fmt.Sprintf("CAMP-%d", now.Unix())
	releaseID := payload.ReleaseID
	if releaseID == "" {
		releaseID = payload.FirmwareID
	}
	strategy := payload.Strategy
	if strategy == "" {
		strategy = "IMMEDIATE"
	}

	targetVehicles, targetCount, err := h.listCampaignTargetVehicles(r.Context(), releaseID)
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "failed to resolve campaign targets: "+err.Error())
		return
	}

	_, err = h.DB.ExecContext(r.Context(), `
		INSERT INTO ota_campaigns (campaign_id, release_id, name, status, strategy, target_count, completed_count, failed_count, created_at)
		VALUES (?, ?, ?, 'DRAFT', ?, ?, 0, 0, ?)
	`, campaignID, releaseID, payload.Name, strategy, targetCount, now)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create campaign: "+err.Error())
		return
	}

	// Generate per-vehicle ota_install_tasks rows so the Campaign Monitor can
	// show install phase / progress / failure / evidence / anchor per target.
	// If the caller supplied explicit targets, use those; otherwise derive
	// from the release's target_model / target_vehicle metadata.
	taskResult := &otainstalltaskssvc.CreateTasksResult{}
	if h.OtaInstallTaskSvc != nil {
		// Fetch release version for target_version.
		var targetVersion sql.NullString
		_ = h.DB.QueryRowContext(r.Context(), `SELECT version FROM firmware_releases WHERE release_id = ?`, releaseID).Scan(&targetVersion)

		var taskTargets []otainstalltaskssvc.CreateTaskTarget
		if len(payload.Targets) > 0 {
			for _, t := range payload.Targets {
				if t.VehicleID == "" || t.GatewayID == "" {
					continue
				}
				var currentVer sql.NullString
				_ = h.DB.QueryRowContext(r.Context(), `SELECT current_version FROM vehicles WHERE vehicle_id = ?`, t.VehicleID).Scan(&currentVer)
				taskTargets = append(taskTargets, otainstalltaskssvc.CreateTaskTarget{
					VehicleID: t.VehicleID, GatewayID: t.GatewayID,
					CurrentVersion: currentVer.String,
				})
			}
		} else {
			for _, vID := range targetVehicles {
				var gatewayID sql.NullString
				var currentVer sql.NullString
				_ = h.DB.QueryRowContext(r.Context(), `
					SELECT b.gateway_id, v.current_version
					FROM vehicles v
					LEFT JOIN vehicle_gateway_bindings b ON b.vehicle_id = v.vehicle_id AND b.status IN ('BOUND','ACTIVE')
					WHERE v.vehicle_id = ?
					LIMIT 1
				`, vID).Scan(&gatewayID, &currentVer)
				if !gatewayID.Valid || gatewayID.String == "" {
					// No active gateway binding — skip task creation for this
					// vehicle. The campaign row still records target_count, but
					// the install task is not created to avoid a task that can
					// never complete.
					continue
				}
				taskTargets = append(taskTargets, otainstalltaskssvc.CreateTaskTarget{
					VehicleID: vID, GatewayID: gatewayID.String,
					CurrentVersion: currentVer.String,
				})
			}
		}
		if len(taskTargets) > 0 {
			taskResult, err = h.OtaInstallTaskSvc.CreateTasksForCampaign(r.Context(), h.DB, otainstalltaskssvc.CreateTasksInput{
				CampaignID:    campaignID,
				ReleaseID:     releaseID,
				TargetVersion: targetVersion.String,
				Targets:       taskTargets,
			})
			if err != nil {
				slog.Warn("CreateCampaign: failed to generate ota_install_tasks (non-fatal — campaign row created)",
					"campaign_id", campaignID, "error", err.Error())
			}
		}
	}

	response.Success(w, r, map[string]interface{}{
		"campaign_id":          campaignID,
		"release_id":           releaseID,
		"name":                 payload.Name,
		// F-015: the canonical created state is DRAFT (CARD-04). The previous
		// "CREATED" string was not a valid campaign state and contradicted the
		// GET response + the DB row.
		"status":               "DRAFT",
		"strategy":             strategy,
		"target_count":         targetCount,
		"target_vehicles":      targetVehicles,
		"completed_count":      0,
		"created_at":           now,
		"install_tasks_created": taskResult.Created,
		"install_tasks_existing": taskResult.Existing,
		"install_tasks_failed":  taskResult.Failed,
	})
}

// GetCampaign returns a single campaign by ID from MySQL.
func (h *Handlers) GetCampaign(w http.ResponseWriter, r *http.Request) {
	campaignID := chi.URLParam(r, "campaignId")

	var releaseID, name, status, strategy string
	var targetCount, completedCount, failedCount int
	var startedAt, completedAt, createdAt *time.Time

	err := h.DB.QueryRowContext(r.Context(), `
		SELECT release_id, name, status, strategy, target_count, completed_count, failed_count,
		       started_at, completed_at, created_at
		FROM ota_campaigns WHERE campaign_id = ?
	`, campaignID).Scan(&releaseID, &name, &status, &strategy, &targetCount, &completedCount, &failedCount,
		&startedAt, &completedAt, &createdAt)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "campaign not found")
		return
	}

	result := map[string]interface{}{
		"campaign_id":     campaignID,
		"release_id":      releaseID,
		"name":            name,
		"status":          status,
		"strategy":        strategy,
		"target_count":    targetCount,
		"completed_count": completedCount,
		"failed_count":    failedCount,
	}
	targetVehicles, derivedTargetCount, targetErr := h.listCampaignTargetVehicles(r.Context(), releaseID)
	if targetErr == nil {
		result["target_vehicles"] = targetVehicles
		result["target_count"] = derivedTargetCount
	} else {
		result["target_vehicles"] = []string{}
	}
	if createdAt != nil {
		result["created_at"] = *createdAt
	}
	if startedAt != nil {
		result["started_at"] = *startedAt
	}
	if completedAt != nil {
		result["completed_at"] = *completedAt
	}

	response.Success(w, r, result)
}

// StartCampaign starts a campaign and systematically creates vehicle-scoped
// OTA access grants for every target vehicle.
//
// P0-2: Previously this handler was an empty shell that only UPDATEd the
// campaign status to STARTED. This left key-grant/install dependent on
// manual SQL grant creation. The rewritten handler:
//  1. Resolves target vehicles from the release metadata.
//  2. For each vehicle, looks up its bound gateway.
//  3. Idempotently creates an OTA_INSTALL access grant per
//     (campaign_id, release_id, vehicle_id, gateway_id, scope) using
//     INSERT IGNORE (backed by unique index uq_oag_scope).
//  4. Tracks created / existing / failed counts.
//  5. Sets campaign status to STARTED, or STARTED_WITH_ERRORS if any
//     grants failed to create.
//  6. Writes audit logs for both the campaign start and each grant.
//  7. Returns target_count, grant_created_count, grant_existing_count,
//     grant_failed_count so callers can verify the distribution.
//
// AUD-02/AUD-03 main path: the primary INSERT goes to ota_access_grants
// (authorization-only). The legacy ota_key_grants INSERT is a
// LEGACY_COMPAT dual-write whose failure is logged via slog.Warn and is
// non-fatal.
func (h *Handlers) StartCampaign(w http.ResponseWriter, r *http.Request) {
	campaignID := chi.URLParam(r, "campaignId")

	// 1. Look up the campaign to get the release_id.
	var releaseID string
	err := h.DB.QueryRowContext(r.Context(), `
		SELECT release_id FROM ota_campaigns WHERE campaign_id = ?
	`, campaignID).Scan(&releaseID)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "campaign not found: "+err.Error())
		return
	}

	// 2. Resolve target vehicles from the release metadata.
	targetVehicles, targetCount, err := h.listCampaignTargetVehicles(r.Context(), releaseID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to resolve campaign targets: "+err.Error())
		return
	}

	// 3. For each target vehicle, look up the bound gateway and create an
	// idempotent OTA_INSTALL access grant.
	now := time.Now()
	grantCreated := 0
	grantExisting := 0
	grantFailed := 0
	var failedVehicles []string

	for _, vehicleID := range targetVehicles {
		// Look up the active gateway binding for this vehicle.
		var gatewayID string
		gwErr := h.DB.QueryRowContext(r.Context(), `
			SELECT gateway_id FROM vehicle_gateway_bindings
			WHERE vehicle_id = ? AND status IN ('BOUND','ACTIVE')
			ORDER BY updated_at DESC LIMIT 1
		`, vehicleID).Scan(&gatewayID)
		if gwErr != nil {
			// No active gateway binding — record as failed, do not abort
			// the entire campaign.
			grantFailed++
			failedVehicles = append(failedVehicles, vehicleID)
			slog.Warn("StartCampaign: vehicle has no active gateway binding, skipping grant",
				"campaign_id", campaignID, "vehicle_id", vehicleID, "error", gwErr.Error())
			continue
		}

		// Idempotent grant creation. The unique index uq_oag_scope on
		// (campaign_id, release_id, vehicle_id, gateway_id, scope) ensures
		// that retrying StartCampaign does not create duplicate grants.
		//
		// AUD-02/AUD-03 main path: the primary INSERT goes to the new
		// ota_access_grants table (authorization-only semantics). The
		// legacy ota_key_grants INSERT below is a LEGACY_COMPAT dual-write
		// so existing read paths that still consult the legacy table keep
		// working during the compat stage.
		// F-014: grant_id must be unique per logical operation; retry idempotency is
		// enforced by uq_oag_scope (campaign, release, vehicle, gateway, scope), not
		// by grant_id. The nano-suffix prevents same-second collisions from being
		// silently swallowed by INSERT IGNORE.
		grantID := fmt.Sprintf("AG-%s-%s-%s-%06d", campaignID, vehicleID, now.Format("20060102"), now.UnixNano()%1000000)
		idempotencyKey := fmt.Sprintf("startcampaign:%s:%s:%s:%s:OTA_INSTALL", campaignID, releaseID, vehicleID, gatewayID)
		result, insertErr := h.DB.ExecContext(r.Context(), `
			INSERT IGNORE INTO ota_access_grants
				(grant_id, release_id, campaign_id, vehicle_id, gateway_id,
				 scope, status, created_at, expires_at, idempotency_key)
			VALUES (?, ?, ?, ?, ?, 'OTA_INSTALL', 'ACTIVE', ?, ?, ?)
		`, grantID, releaseID, campaignID, vehicleID, gatewayID,
			now, now.Add(30*24*time.Hour), idempotencyKey)
		if insertErr != nil {
			grantFailed++
			failedVehicles = append(failedVehicles, vehicleID)
			slog.Error("StartCampaign: failed to create access grant in ota_access_grants",
				"campaign_id", campaignID, "vehicle_id", vehicleID, "error", insertErr.Error())
			continue
		}
		// LEGACY_COMPAT dual-write: mirror the access grant into the
		// legacy ota_key_grants table so existing read paths that still
		// consult it keep working during the compat stage. A failure here
		// is non-fatal (the authoritative record is in ota_access_grants)
		// but is logged via slog.Warn — NOT silently swallowed — so
		// migration progress stays observable.
		legacyGrantID := fmt.Sprintf("LEG-%s-%s-%s", campaignID, vehicleID, now.Format("20060102"))
		if _, dwErr := h.DB.ExecContext(r.Context(), `
			INSERT IGNORE INTO ota_key_grants
				(key_grant_id, release_id, scope_type, scope_value, scope, idempotency_key,
				 campaign_id, vehicle_id, gateway_id, status, revoked, expires_at, created_at, updated_at)
			VALUES (?, ?, 'vehicle', ?, 'OTA_INSTALL', ?, ?, ?, ?, 'ACTIVE', 0, ?, ?, ?)
		`, legacyGrantID, releaseID, vehicleID, idempotencyKey, campaignID, vehicleID, gatewayID,
			now.Add(30*24*time.Hour), now, now); dwErr != nil {
			slog.Warn("StartCampaign: LEGACY_COMPAT ota_key_grants dual-write failed (non-fatal, authoritative record is in ota_access_grants)",
				"campaign_id", campaignID, "vehicle_id", vehicleID, "grant_id", grantID, "error", dwErr.Error())
		}
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			grantCreated++
			// Audit log for each new grant.
			h.DB.ExecContext(r.Context(), `
				INSERT INTO operator_audit_logs
					(action, status, target_type, target_id, reason, request_path, created_at)
				VALUES ('access_grant.created', 'success', 'grant', ?, ?, '/api/v1/ota/campaigns/start', NOW())
			`, grantID, fmt.Sprintf("campaign=%s release=%s vehicle=%s gateway=%s scope=OTA_INSTALL",
				campaignID, releaseID, vehicleID, gatewayID))
		} else {
			// INSERT IGNORE hit an existing row — grant was already created
			// by a previous StartCampaign call. This is the idempotent path.
			grantExisting++
		}
	}

	// 4. BINDING CARD-04: campaign lifecycle through the canonical transition
	//    service (single transition owner — /start, /actions START and workers
	//    all go through otacampaignsvc.Transition). PUBLISH moves DRAFT→READY
	//    (the authorization-prep phase where grants above are created), then
	//    either FAIL (no grants could be created at all) or START
	//    (READY + Authorization=GRANTED → RUNNING). There is no canonical
	//    STARTED; STARTED_WITH_ERRORS is gone.
	var campaignStatus string
	if _, terr := otacampaignsvc.Transition(r.Context(), h.DB, campaignID, otacampaignsvc.ActionPublish, otacampaignsvc.AuthGranted); terr != nil {
		response.Error(w, r, http.StatusConflict, "CAMPAIGN_STATE", "failed to publish campaign: "+terr.Error())
		return
	}
	if grantCreated == 0 && grantExisting == 0 && grantFailed > 0 {
		// All grants failed — the campaign cannot run; fail closed.
		// CARD-04 frozen transition table has NO FAIL from READY (READY only
		// allows START and CANCEL), so the previous ActionFail attempt
		// surfaced a misleading 409 CAMPAIGN_STATE ("no transition FAIL from
		// READY") and left the campaign stranded in READY.
		// AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1 F-003: the contract
		// result for "no grant possible" is BLOCKED (owner spec §35: no grant
		// -> BLOCKED/DENY); the campaign stays READY so the operator can bind
		// a gateway and retry start.
		response.ErrorDetail(w, r, http.StatusForbidden, "BLOCKED",
			"campaign start blocked: no OTA install grant could be created (no bound gateway for target vehicle(s))",
			"NO_GRANT", "bind a gateway to the target vehicle(s), then retry start")
		return
	} else {
		if _, terr := otacampaignsvc.Transition(r.Context(), h.DB, campaignID, otacampaignsvc.ActionStart, otacampaignsvc.AuthGranted); terr != nil {
			response.Error(w, r, http.StatusConflict, "CAMPAIGN_STATE", "failed to start campaign: "+terr.Error())
			return
		}
		campaignStatus = "RUNNING"
	}

	// 5. Campaign-level audit log.
	h.DB.ExecContext(r.Context(), `
		INSERT INTO operator_audit_logs
			(action, status, target_type, target_id, reason, request_path, created_at)
		VALUES ('campaign.started', ?, 'campaign', ?, ?, '/api/v1/ota/campaigns/start', NOW())
	`, campaignStatus, campaignID,
		fmt.Sprintf("target=%d created=%d existing=%d failed=%d",
			targetCount, grantCreated, grantExisting, grantFailed))

	response.Success(w, r, map[string]interface{}{
		"campaign_id":           campaignID,
		"release_id":            releaseID,
		"status":                campaignStatus,
		"started_at":            now,
		"target_count":          targetCount,
		"grant_created_count":   grantCreated,
		"grant_existing_count":  grantExisting,
		"grant_failed_count":    grantFailed,
		"failed_vehicles":       failedVehicles,
	})
}

// PauseCampaign pauses a campaign through the canonical transition service
// (CARD-04: RUNNING → PAUSED). AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1
// F-005: the previous raw UPDATE bypassed the state machine (e.g. it allowed
// DRAFT → PAUSED, which the frozen table forbids).
func (h *Handlers) PauseCampaign(w http.ResponseWriter, r *http.Request) {
	campaignID := chi.URLParam(r, "campaignId")

	if _, err := otacampaignsvc.Transition(r.Context(), h.DB, campaignID, otacampaignsvc.ActionPause, otacampaignsvc.AuthGranted); err != nil {
		writeCampaignTransitionError(w, r, "pause", err)
		return
	}

	h.DB.ExecContext(r.Context(), `
		INSERT INTO operator_audit_logs
			(action, status, target_type, target_id, request_path, created_at)
		VALUES ('campaign.paused', 'success', 'campaign', ?, '/api/v1/ota/campaigns/pause', NOW())
	`, campaignID)

	response.Success(w, r, map[string]interface{}{
		"campaign_id": campaignID,
		"status":      "PAUSED",
	})
}

// RevokeCampaign revokes a campaign through the canonical transition service.
// CARD-04 has NO REVOKED state: the canonical terminal for revoke is CANCELLED
// (ActionCancel; READY/RUNNING/PAUSED → CANCELLED). The previous raw UPDATE to
// status='REVOKED' violated chk_ota_campaigns_status and always returned HTTP
// 500 (AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1 F-004).
func (h *Handlers) RevokeCampaign(w http.ResponseWriter, r *http.Request) {
	campaignID := chi.URLParam(r, "campaignId")

	if _, err := otacampaignsvc.Transition(r.Context(), h.DB, campaignID, otacampaignsvc.ActionCancel, otacampaignsvc.AuthGranted); err != nil {
		writeCampaignTransitionError(w, r, "revoke", err)
		return
	}

	h.DB.ExecContext(r.Context(), `
		INSERT INTO operator_audit_logs
			(action, status, target_type, target_id, request_path, created_at)
		VALUES ('campaign.revoked', 'success', 'campaign', ?, '/api/v1/ota/campaigns/revoke', NOW())
	`, campaignID)

	response.Success(w, r, map[string]interface{}{
		"campaign_id":  campaignID,
		"status":       "CANCELLED",
		"completed_at": time.Now(),
	})
}

// ---------- Chunks ----------

// ListReleaseChunks returns all chunks for a release, queried from firmware_chunks table.
func (h *Handlers) ListReleaseChunks(w http.ResponseWriter, r *http.Request) {
	releaseID := chi.URLParam(r, "release_id")

	type ChunkInfo struct {
		ChunkIndex int32  `json:"chunk_index"`
		ChunkHash  string `json:"chunk_hash"`
		Size       int64  `json:"size"`
	}

	rows, err := h.DB.QueryContext(r.Context(),
		`SELECT chunk_index, chunk_hash, chunk_size FROM firmware_chunks WHERE release_id = ? ORDER BY chunk_index`,
		releaseID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query chunks: "+err.Error())
		return
	}
	defer rows.Close()

	var chunks []ChunkInfo
	for rows.Next() {
		var c ChunkInfo
		if err := rows.Scan(&c.ChunkIndex, &c.ChunkHash, &c.Size); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan chunk: "+err.Error())
			return
		}
		chunks = append(chunks, c)
	}

	if err := rows.Err(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to iterate chunks: "+err.Error())
		return
	}

	if chunks == nil {
		chunks = []ChunkInfo{}
	}

	response.Success(w, r, chunks)
}

// writeCampaignTransitionError maps otacampaignsvc.Transition errors to the
// contract HTTP responses shared by /pause and /revoke (F-004/F-005):
// unknown campaign -> 404 NOT_FOUND; state-machine violation -> 409
// CAMPAIGN_STATE; anything else -> 500 INTERNAL_ERROR.
func writeCampaignTransitionError(w http.ResponseWriter, r *http.Request, action string, err error) {
	if errors.Is(err, otacampaignsvc.ErrCampaignNotFound) {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "campaign not found")
		return
	}
	var te *otacampaignsvc.TransitionError
	if errors.As(err, &te) {
		response.Error(w, r, http.StatusConflict, "CAMPAIGN_STATE", "failed to "+action+" campaign: "+err.Error())
		return
	}
	response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to "+action+" campaign: "+err.Error())
}
