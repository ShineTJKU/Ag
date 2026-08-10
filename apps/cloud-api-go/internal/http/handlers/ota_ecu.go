package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"aegisdrive/cloud-api-go/internal/authorityruntime"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// ota_ecu.go — RM2-07C Multi-ECU Target Binding HTTP surface (Boundary B2,
// RM2_07_OTA_GOVERNANCE_SPLIT.md 07C). The OTA upgrade governance object is a
// REAL multi-ECU model (vehicle -> gateway -> ecu-adas/body/ivi), NOT a single
// opaque target.
//
//   - POST /api/v1/ota/ecus                    (admin/ops) register the vehicle's
//                                               on-field ECU inventory
//   - POST /api/v1/ota/ecus/bind-target        (ops) bind a Release to an
//                                               explicit TargetECU (the gate
//                                               recomputes the compatibility
//                                               digest; client digest ignored)
//   - POST /api/v1/ota/ecus/execute-sim        (ops) run the SIMULATED_ECU_PROVIDER
//                                               install execution on a bound target
//
// These are the model + binding + simulated-execution surfaces for 07C. They do
// NOT issue an OTAPermit (that is 07D via the permit issuer). The binding is
// the lawful pre-condition a 07D OTAPermit later references.

// RegisterVehicleECU creates / updates an ECU entry in the vehicle's on-field
// ECU inventory (ota_vehicle_ecus). Each ECU id occurs once per vehicle
// (PK vehicle_id+ecu_id), and carries the hardware profile + current installed
// firmware version that a release-to-target binding must match.
func (h *Handlers) RegisterVehicleECU(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		VehicleID       string `json:"vehicle_id"`
		GatewayID       string `json:"gateway_id"`
		ECUID           string `json:"ecu_id"`
		ECURole         string `json:"ecu_role"`
		HardwareProfile string `json:"hardware_profile"`
		CurrentVersion  string `json:"current_version"`
		Status          string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if payload.VehicleID == "" || payload.GatewayID == "" || payload.ECUID == "" ||
		payload.ECURole == "" || payload.HardwareProfile == "" || payload.CurrentVersion == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"vehicle_id, gateway_id, ecu_id, ecu_role, hardware_profile and current_version are required")
		return
	}
	role := strings.ToLower(payload.ECURole)
	switch role {
	case "ecu-adas", "ecu-body", "ecu-ivi":
	default:
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"ecu_role must be one of ecu-adas/ecu-body/ecu-ivi")
		return
	}
	status := payload.Status
	if status == "" {
		status = "ACTIVE"
	}
	sqlStatus := map[string]string{
		"ACTIVE": "ACTIVE", "SUSPENDED": "SUSPENDED", "REVOKED": "REVOKED", "EXPIRED": "EXPIRED",
	}
	norm, ok := sqlStatus[strings.ToUpper(status)]
	if !ok {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"status must be one of ACTIVE/SUSPENDED/REVOKED/EXPIRED")
		return
	}

	_, err := h.DB.ExecContext(r.Context(), `
INSERT INTO ota_vehicle_ecus (vehicle_id, gateway_id, ecu_id, ecu_role, hardware_profile_sha256, current_version, status, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, NOW())
ON DUPLICATE KEY UPDATE gateway_id = VALUES(gateway_id), ecu_role = VALUES(ecu_role),
  hardware_profile_sha256 = VALUES(hardware_profile_sha256), current_version = VALUES(current_version),
  status = VALUES(status), updated_at = NOW()`,
		payload.VehicleID, payload.GatewayID, payload.ECUID, role, payload.HardwareProfile,
		payload.CurrentVersion, norm)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to register vehicle ECU: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"vehicle_id":       payload.VehicleID,
		"gateway_id":       payload.GatewayID,
		"ecu_id":           payload.ECUID,
		"ecu_role":         role,
		"hardware_profile": payload.HardwareProfile,
		"current_version":  payload.CurrentVersion,
		"status":           norm,
	})
}

// BindTargetECU binds a Release to an explicit TargetECU via the RM2-07C gate.
// The compatibility_digest is COMPUTED SERVER-SIDE (client-supplied value is
// ignored and never trusted). Fail-closed: an ECU not in the vehicle's
// inventory, a hardware/version mismatch, a vehicle/gateway incoherence, or a
// repeat binding for the same (release, vehicle, ECU) is denied.
func (h *Handlers) BindTargetECU(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TargetID        string `json:"target_id"`
		ReleaseID       string `json:"release_id"`
		ReleaseDigest   string `json:"release_digest"`
		SupplierID      string `json:"supplier_id"`
		TargetVehicle   string `json:"target_vehicle"`
		TargetECU       string `json:"target_ecu"`
		HardwareProfile string `json:"hardware_profile"`
		FromVersion     string `json:"from_version"`
		ToVersion       string `json:"to_version"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if payload.TargetID == "" || payload.ReleaseID == "" || payload.ReleaseDigest == "" ||
		payload.TargetVehicle == "" || payload.TargetECU == "" || payload.HardwareProfile == "" ||
		payload.FromVersion == "" || payload.ToVersion == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"target_id, release_id, release_digest, target_vehicle, target_ecu, hardware_profile, from_version and to_version are required")
		return
	}

	gate := &authorityruntime.ECUTargetBindingGate{DB: h.DB}
	result, err := gate.BindTargetECU(r.Context(), authorityruntime.ECUTargetParams{
		TargetID:        payload.TargetID,
		ReleaseID:       payload.ReleaseID,
		ReleaseDigest:   payload.ReleaseDigest,
		SupplierID:      payload.SupplierID,
		TargetVehicle:   payload.TargetVehicle,
		TargetECU:       payload.TargetECU,
		HardwareProfile: payload.HardwareProfile,
		FromVersion:     payload.FromVersion,
		ToVersion:       payload.ToVersion,
	})
	if err != nil {
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"ecu target binding authority unavailable",
			string(authorityruntime.ECUReasonUnavailable), "err="+err.Error())
		return
	}
	if !result.Allowed {
		code, msg, statusCode := ecuTargetDenyMapping(result.Reason)
		response.ErrorDetail(w, r, statusCode, code, msg, string(result.Reason),
			"release target-ECU binding denied by the RM2-07C gate")
		return
	}

	response.Success(w, r, map[string]interface{}{
		"allowed":              true,
		"reason_code":          "BOUND",
		"target_id":            result.TargetID,
		"compatibility_digest": result.CompatibilityDigest,
		"release_id":           payload.ReleaseID,
		"target_vehicle":       payload.TargetVehicle,
		"target_ecu":           payload.TargetECU,
	})
}

// ExecuteSimulatedInstall runs the SIMULATED_ECU_PROVIDER install execution on
// a bound target (B2: ECU execution may be SIMULATED). Fail-closed: an
// unbound / non-live / cross-release / cross-vehicle target is denied; the
// binding transitions BOUND -> EXECUTED only on a provider-accepted execution.
func (h *Handlers) ExecuteSimulatedInstall(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TargetID      string `json:"target_id"`
		ResultID      string `json:"result_id"`
		ReleaseID     string `json:"release_id"`
		ReleaseDigest string `json:"release_digest"`
		TargetVehicle string `json:"target_vehicle"`
		TargetECU     string `json:"target_ecu"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if payload.TargetID == "" || payload.ReleaseID == "" || payload.ReleaseDigest == "" ||
		payload.TargetVehicle == "" || payload.TargetECU == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"target_id, release_id, release_digest, target_vehicle and target_ecu are required")
		return
	}

	provider := &authorityruntime.SimulatedECUProvider{DB: h.DB}
	res, err := provider.ExecuteInstall(r.Context(), authorityruntime.ECUExecutionParams{
		TargetID:      payload.TargetID,
		TempResultID:  payload.ResultID,
		ReleaseID:     payload.ReleaseID,
		ReleaseDigest: payload.ReleaseDigest,
		TargetVehicle: payload.TargetVehicle,
		TargetECU:     payload.TargetECU,
	})
	if err != nil {
		if deny, ok := err.(*authorityruntime.ErrECUTargetDenied); ok {
			code, msg, statusCode := ecuTargetDenyMapping(deny.Reason)
			response.ErrorDetail(w, r, statusCode, code, msg, string(deny.Reason),
				"simulated ECU execution denied by the SIMULATED_ECU_PROVIDER")
			return
		}
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"simulated ECU execution unavailable",
			string(authorityruntime.ECUReasonUnavailable), err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"executed":  res.Executed,
		"status":    res.Status,
		"result_id": res.ResultID,
		"reason":    res.Reason,
	})
}

func ecuTargetDenyMapping(reason authorityruntime.ECUReason) (code, msg string, status int) {
	switch reason {
	case authorityruntime.ECUReasonBindingInvalid:
		return "DENY", "vehicle/gateway/ECU binding is invalid (no coherent vehicle-gateway-ECU object)", http.StatusForbidden
	case authorityruntime.ECUReasonTargetUnknown:
		return "DENY", "target ECU is unknown or not ACTIVE in the vehicle's ECU inventory", http.StatusForbidden
	case authorityruntime.ECUReasonHardwareMismatch:
		return "DENY", "hardware profile does not match the target ECU (release not built for this hardware)", http.StatusForbidden
	case authorityruntime.ECUReasonVersionMismatch:
		return "DENY", "upgrade path mismatch (from_version must equal ECU current_version; to_version must differ)", http.StatusForbidden
	case authorityruntime.ECUReasonReplayDetected:
		return "DENY", "release already bound to this vehicle+ECU (replay)", http.StatusForbidden
	default:
		return "BLOCKED", "ecu target binding authority unavailable", http.StatusServiceUnavailable
	}
}
