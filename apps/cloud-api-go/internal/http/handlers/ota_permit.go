package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"aegisdrive/cloud-api-go/internal/authorityruntime"
	"aegisdrive/cloud-api-go/internal/authorization"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// ota_permit.go — RM2-07D Pre-State + OTAPermit HTTP surface (RM2_07_OTA_GOVERNANCE_SPLIT.md 07D).
//
//   - POST /api/v1/ota/permit/pre-state  (ops) record a Vehicle Pre-State bound
//     to a valid KERI KeyStateCheckpoint ref (B3). A pre-state with an invalid
//     / missing checkpoint is DENIED — it can never lead to a permit.
//   - POST /api/v1/ota/permit/issue        (ops) issue an unambiguous OTAPermit
//     that BINDS the full authority chain (target ECU + release approval +
//     pre-state + supplier + OEM approver + control/checkpoint + epoch +
//     authorization decision). The permit is Cloud-Authority P-256 low-S signed
//     and persisted to ota_permits so 07E/07F rechecks re-verify it.
//
// The Cloud Authority signer is wired from staff config (OTA_PERMIT_SIGNER_PRIVATE_KEY,
// documented dev default when unset). A nil/failed signer fails closed to
// DEPENDENCY_UNAVAILABLE — no unsigned permit is ever issued.

// VehiclePreStateRequest is the body for POST /api/v1/ota/permit/pre-state.
type VehiclePreStateRequest struct {
	PreStateID              string `json:"pre_state_id"`
	OperationID             string `json:"operation_id"`
	VehicleID               string `json:"vehicle_id"`
	GatewayID               string `json:"gateway_id"`
	CapabilityEpoch         int64  `json:"capability_epoch"`
	EligibilityVersion      string `json:"eligibility_version"`
	KernelStateDigest       string `json:"kernel_state_digest"`
	ControlCheckpointRef    string `json:"control_checkpoint_ref"`
	AuthoritySnapshotDigest string `json:"authority_snapshot_digest"`
	ExpiresAt               string `json:"expires_at"` // RFC3339
}

// RecordVehiclePreState records a Vehicle Pre-State (RM2-07D 必须实现 #1).
func (h *Handlers) RecordVehiclePreState(w http.ResponseWriter, r *http.Request) {
	var payload VehiclePreStateRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if payload.ControlCheckpointRef != "" {
		payload.ControlCheckpointRef = normalizeHex(payload.ControlCheckpointRef)
	}
	expiresAt, err := parseRFC3339(payload.ExpiresAt)
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "expires_at must be RFC3339: "+err.Error())
		return
	}
	gate := &authorityruntime.OTAPermitGate{DB: h.DB, Signer: h.OTAPermitSigner}
	res, err := gate.RecordPreState(r.Context(), authorityruntime.PreStateParams{
		PreStateID: payload.PreStateID, OperationID: payload.OperationID,
		VehicleID: payload.VehicleID, GatewayID: payload.GatewayID,
		CapabilityEpoch: payload.CapabilityEpoch, EligibilityVersion: payload.EligibilityVersion,
		KernelStateDigest: payload.KernelStateDigest, ControlCheckpointRef: payload.ControlCheckpointRef,
		AuthoritySnapshotDigest: payload.AuthoritySnapshotDigest, ExpiresAt: expiresAt,
	})
	if err != nil {
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"ota pre-state authority unavailable", "DEPENDENCY_UNAVAILABLE", err.Error())
		return
	}
	if !res.Allowed {
		code, msg := otaPermitDenyMapping(res.Reason)
		response.ErrorDetail(w, r, http.StatusForbidden, code, msg, string(res.Reason), "ota pre-state denied by the RM2-07D gate")
		return
	}
	response.Success(w, r, map[string]interface{}{
		"recorded":               true,
		"pre_state_id":           payload.PreStateID,
		"vehicle_id":             payload.VehicleID,
		"gateway_id":             payload.GatewayID,
		"control_checkpoint_ref": payload.ControlCheckpointRef,
	})
}

// OTPermitRequest is the body for POST /api/v1/ota/permit/issue.
type OTPermitRequest struct {
	PermitID                string                `json:"permit_id"`
	OperationID             string                `json:"operation_id"`
	AuthorizationDecisionID string                `json:"authorization_decision_id"`
	TargetECUID             string                `json:"target_ecu_id"`
	ReleaseID               string                `json:"release_id"`
	ReleaseApprovalID       string                `json:"release_approval_id"`
	PreStateID              string                `json:"pre_state_id"`
	SupplierID              string                `json:"supplier_id"`
	OEMApproverID           string                `json:"oem_approver_id"`
	PolicyVersion           string                `json:"policy_version"`
	BindingVersions         []string              `json:"binding_versions"`
	Restrictions            []string              `json:"restrictions"`
	AuthorizationEnvelope   *OperationRM2Envelope `json:"authorization_envelope,omitempty"`
}

// IssueOTAPermit issues an unambiguous, signed OTAPermit (RM2-07D 必须实现 #2/#3/#4/#5).
func (h *Handlers) IssueOTAPermit(w http.ResponseWriter, r *http.Request) {
	var payload OTPermitRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	// ===== RM2-04P-WIRE (DECISION-B + scope ruling): OTA_PERMIT_ISSUE is a
	// governed domain business action and MUST pass the single production
	// AuthorizationHost BEFORE any irreversible permit issuance. The actor/
	// resource (gateway/vehicle) are resolved from the bound pre-state record
	// (ota_pre_state_snapshots), matching how IssuePermit itself resolves them.
	// The caller presents the signed RM2 SignedOperationEnvelope (OTA_PERMIT_ISSUE,
	// ota domain). A missing/malformed/unsigned envelope is BLOCKED (fail-closed),
	// never a fabricated ALLOW; a DENY/FREEZE/BLOCKED fails closed and no permit is
	// signed or persisted. No Control/Eligibility/Capability/Trust/Risk judgement is
	// replicated here (AuthorityRuntime owns that).
	gateGW, gateVeh := "", ""
	if payload.PreStateID != "" {
		_ = h.DB.QueryRowContext(r.Context(),
			`SELECT vehicle_id, gateway_id FROM ota_pre_state_snapshots WHERE pre_state_id = ? LIMIT 1`,
			payload.PreStateID).Scan(&gateVeh, &gateGW)
	}
	if gateGW == "" || gateVeh == "" {
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"ota permit authorization unavailable", "DEPENDENCY_UNAVAILABLE",
			"cannot resolve vehicle/gateway from pre-state for OTA_PERMIT_ISSUE gate")
		return
	}
	if authRes, authErr := h.authorizeOperation(
		r.Context(),
		operationIDFromWire(keyGrantEnvelopeOpID(payload.AuthorizationEnvelope)),
		authorization.ActionOTAPermitIssue,
		gateGW, gateVeh, "ota",
		payload.AuthorizationEnvelope,
	); authErr != nil {
		slog.Error("ota permit typed authorization error", "err", authErr.Error())
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"ota permit authorization unavailable", "DEPENDENCY_UNAVAILABLE", authErr.Error())
		return
	} else if writeAuthorizationFailure(w, r, authRes) {
		return
	}

	gate := &authorityruntime.OTAPermitGate{DB: h.DB, Signer: h.OTAPermitSigner}
	res, err := gate.IssuePermit(r.Context(), authorityruntime.OTAPermitIssuerParams{
		PermitID: payload.PermitID, OperationID: payload.OperationID,
		AuthorizationDecisionID: payload.AuthorizationDecisionID,
		TargetECUID:             payload.TargetECUID, ReleaseID: payload.ReleaseID,
		ReleaseApprovalID: payload.ReleaseApprovalID, PreStateID: payload.PreStateID,
		SupplierID: payload.SupplierID, OEMApproverID: payload.OEMApproverID,
		PolicyVersion: payload.PolicyVersion, BindingVersions: payload.BindingVersions,
		Restrictions: payload.Restrictions,
	})
	if err != nil {
		slog.Error("ota permit issue error", "err", err.Error())
		slog.Error("ota permit issue error", "err", err.Error())
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"ota permit authority unavailable", "DEPENDENCY_UNAVAILABLE", err.Error())
		return
	}
	if !res.Allowed {
		code, msg := otaPermitDenyMapping(res.Reason)
		response.ErrorDetail(w, r, http.StatusForbidden, code, msg, string(res.Reason), "ota permit denied by the RM2-07D gate")
		return
	}
	response.Success(w, r, map[string]interface{}{
		"allowed":       true,
		"permit_id":     res.PermitID,
		"permit_digest": res.PermitDigest,
		"signature":     res.SignatureHex,
		"expires_at":    res.ExpiresAt.UTC().Format(time.RFC3339),
	})
}

// otaPermitDenyMapping maps a gate deny reason to the HTTP/API reason code.
func otaPermitDenyMapping(reason authorityruntime.OTAPermitReason) (code, msg string) {
	switch reason {
	case authorityruntime.OTAPermitReasonPreStateInvalid:
		return "DENY", "ota pre-state is invalid or already consumed"
	case authorityruntime.OTAPermitReasonPreStateExpired:
		return "DENY", "ota pre-state has expired"
	case authorityruntime.OTAPermitReasonDecisionInvalid:
		return "DENY", "authorization decision is missing or not an OTA_PERMIT_ISSUE decision"
	case authorityruntime.OTAPermitReasonDecisionDenied:
		return "DENY", "authorization decision is not an ALLOW (deny/freeze/blocked)"
	case authorityruntime.OTAPermitReasonTargetBinding:
		return "DENY", "release->target ECU binding is invalid or not BOUND for the release"
	case authorityruntime.OTAPermitReasonApprovalInvalid:
		return "DENY", "release approval is missing or not APPROVED for the release"
	case authorityruntime.OTAPermitReasonSupplierRevoked:
		return "DENY", "supplier is not ACTIVE (revoked/suspended/expired)"
	case authorityruntime.OTAPermitReasonOEMRevoked:
		return "DENY", "OEM approver is not ACTIVE (revoked/suspended/expired)"
	case authorityruntime.OTAPermitReasonCheckpointInvalid:
		return "DENY", "KERI control checkpoint is missing or not FINALIZED/VERIFIED (B3)"
	case authorityruntime.OTAPermitReasonContextIncomplete:
		return "DENY", "permit context is incomplete or ambiguous"
	default:
		return "BLOCKED", "ota permit authority unavailable"
	}
}

// normalizeHex strips a leading 0x so BINARY(32) checkpoint ids compare equal.
func normalizeHex(s string) string {
	if len(s) > 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		return s[2:]
	}
	return s
}

func parseRFC3339(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, err
	}
	return t, nil
}
