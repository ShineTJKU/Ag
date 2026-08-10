package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"aegisdrive/cloud-api-go/internal/authorityruntime"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// ota_oem.go — RM2-07B OEM Approval HTTP surface (Boundary B1,
// RM2_07_OTA_GOVERNANCE_SPLIT.md 07B). The OEM Approver is a REAL independent
// governance subject (Identity ── OEM_APPROVER), NOT an admin role label.
//
//   - POST /api/v1/ota/oem/approvers              (admin) register/update an OEM approver
//   - POST /api/v1/ota/oem/release-proposals       (supplier-facing) register a release proposal
//   - POST /api/v1/ota/oem/approve                 (OEM-facing) submit an OEM approval
//
// The approval endpoint is OEM-facing: it does NOT require an admin JWT so a
// real OEM_APPROVER can submit a signed approval. When a valid admin/operator
// JWT IS presented, the gate treats the call as an admin session and DENYs with
// IDENTITY_TYPE_MISMATCH — the no-admin-impersonation contract is enforced at
// the handler boundary, never trusting an oem_approver_id/identity_id carried
// by an admin JWT.

// RegisterOEMApprover creates or updates an ota_approvers row (admin/ops
// register). It does NOT fabricate eligibility: the OEM approver's OTA-domain
// eligibility lives in its eligibility_profiles row
// (subject_type='OEM_APPROVER'), which must be provisioned/transitioned
// separately (RM2-03B transitions, RM2-07B reads).
func (h *Handlers) RegisterOEMApprover(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		OEMApproverID       string `json:"oem_approver_id"`
		IdentityID          string `json:"identity_id"`
		Status              string `json:"status"`
		EligibilityProfileID string `json:"eligibility_profile_id"`
		OrganizationDigest  string `json:"organization_digest"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if payload.OEMApproverID == "" || payload.IdentityID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "oem_approver_id and identity_id are required")
		return
	}
	if !strings.HasPrefix(payload.IdentityID, "OEM_APPROVER_") {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "oem identity_id must use the OEM_APPROVER_ namespace (B1: distinct from user/admin/gateway/SUPPLIER)")
		return
	}
	status := payload.Status
	if status == "" {
		status = "ACTIVE"
	}
	sqlStatus := map[string]string{
		"ACTIVE": "ACTIVE", "RESTRICTED": "RESTRICTED", "SUSPENDED": "SUSPENDED",
		"REVOKED": "REVOKED", "EXPIRED": "EXPIRED",
	}
	norm, ok := sqlStatus[strings.ToUpper(status)]
	if !ok {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"status must be one of ACTIVE/RESTRICTED/SUSPENDED/REVOKED/EXPIRED")
		return
	}

	_, err := h.DB.ExecContext(r.Context(), `
INSERT INTO ota_approvers (oem_approver_id, identity_id, status, eligibility_profile_id, organization_digest, updated_at)
VALUES (?, ?, ?, ?, ?, NOW())
ON DUPLICATE KEY UPDATE status = VALUES(status), eligibility_profile_id = VALUES(eligibility_profile_id),
  organization_digest = VALUES(organization_digest), updated_at = NOW()`,
		payload.OEMApproverID, payload.IdentityID, norm, payload.EligibilityProfileID, payload.OrganizationDigest)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to register oem approver: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"oem_approver_id":       payload.OEMApproverID,
		"identity_id":           payload.IdentityID,
		"status":                norm,
		"eligibility_profile_id": payload.EligibilityProfileID,
		"organization_digest":   payload.OrganizationDigest,
	})
}

// RegisterReleaseProposal registers a supplier's Release Proposal record that
// the OEM approval references (release_id / supplier_id / identity_id /
// release_digest / status). This is the OBJECT the OEM approves; the OEM
// approval gate requires a matching proposal (supplier + digest) before it will
// record an approval (wrong-release structural denial).
func (h *Handlers) RegisterReleaseProposal(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		ProposalID    string `json:"proposal_id"`
		ReleaseID     string `json:"release_id"`
		SupplierID    string `json:"supplier_id"`
		IdentityID    string `json:"identity_id"`
		ReleaseDigest string `json:"release_digest"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if payload.ProposalID == "" || payload.ReleaseID == "" || payload.SupplierID == "" || payload.ReleaseDigest == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"proposal_id, release_id, supplier_id and release_digest are required")
		return
	}
	if !strings.HasPrefix(payload.IdentityID, "SUPPLIER_") {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"proposal identity_id must use the SUPPLIER_ namespace (RM2-07A B1)")
		return
	}

	_, err := h.DB.ExecContext(r.Context(), `
INSERT INTO ota_release_proposals (proposal_id, release_id, supplier_id, identity_id, release_digest, status)
VALUES (?, ?, ?, ?, ?, 'OPEN')
ON DUPLICATE KEY UPDATE supplier_id = VALUES(supplier_id), identity_id = VALUES(identity_id),
  release_digest = VALUES(release_digest)`,
		payload.ProposalID, payload.ReleaseID, payload.SupplierID, payload.IdentityID, payload.ReleaseDigest)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to register release proposal: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"proposal_id":    payload.ProposalID,
		"release_id":     payload.ReleaseID,
		"supplier_id":    payload.SupplierID,
		"identity_id":    payload.IdentityID,
		"release_digest": payload.ReleaseDigest,
		"status":         "OPEN",
	})
}

// ApplyOEMApproval is the RM2-07B OEM approval endpoint. An OEM_APPROVER
// presents a signed approval (oem_approver_id / identity_id / release_id /
// release_digest / supplier_id / policy_version / approval_public_key_pem /
// approval_signature_hex). The gate:
//   - identity-type: a valid admin/operator JWT session is never an OEM → DENY
//     IDENTITY_TYPE_MISMATCH (B1: no admin(role=oem) impersonation);
//   - release-match: approval references an existing proposal with matching
//     supplier + digest → else RELEASE_MISMATCH (wrong release);
//   - replay: same (release_digest+supplier+policy_version) already approved →
//     DENY REPLAY_DETECTED;
//   - signature: strict low-S ES256 over the canonical approval binding base;
//   - eligibility: ota_approvers.status AND the OEM_APPROVER OTA-domain
//     eligibility_profiles row must be ACTIVE — REVOKED denies EVEN with a valid
//     signature (fail-closed).
func (h *Handlers) ApplyOEMApproval(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		OEMApproverID      string `json:"oem_approver_id"`
		IdentityID         string `json:"identity_id"`
		ReleaseID          string `json:"release_id"`
		ReleaseDigest      string `json:"release_digest"`
		SupplierID         string `json:"supplier_id"`
		PolicyVersion      int64  `json:"policy_version"`
		ApprovalID         string `json:"approval_id"`
		ApprovalPublicKey  string `json:"approval_public_key_pem"`
		ApprovalSignature  string `json:"approval_signature_hex"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if payload.OEMApproverID == "" || payload.IdentityID == "" || payload.ReleaseID == "" ||
		payload.ReleaseDigest == "" || payload.SupplierID == "" || payload.PolicyVersion <= 0 || payload.ApprovalID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"oem_approver_id, identity_id, release_id, release_digest, supplier_id, policy_version and approval_id are required")
		return
	}

	// admin-session detection: a valid admin/operator JWT on this call = an
	// admin trying to act as an OEM → the gate DENYs (B1, fail-closed).
	adminSession := h.detectAdminJWT(r)

	gate := &authorityruntime.OEMApprovalGate{DB: h.DB}
	result, err := gate.AuthorizeApproval(r.Context(), adminSession, authorityruntime.OEMApprovalParams{
		OEMApproverID: payload.OEMApproverID,
		IdentityID:    payload.IdentityID,
		ReleaseID:     payload.ReleaseID,
		ReleaseDigest: payload.ReleaseDigest,
		SupplierID:    payload.SupplierID,
		PolicyVersion: payload.PolicyVersion,
		ApprovalID:    payload.ApprovalID,
		PublicKeyPEM:  payload.ApprovalPublicKey,
		SignatureHex:  payload.ApprovalSignature,
	})
	if err != nil {
		// Authority unavailable (e.g. no eligibility profile) → BLOCKED.
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"oem eligibility authority unavailable",
			string(authorityruntime.OEMReasonUnavailable), "ensure an ACTIVE OEM_APPROVER OTA-domain eligibility profile exists")
		return
	}

	if !result.Allowed {
		code, msg, statusCode := oemApprovalDenyMapping(result.Reason)
		response.ErrorDetail(w, r, statusCode, code, msg, string(result.Reason),
			"oem approval denied by the OEM approval gate")
		return
	}

	response.Success(w, r, map[string]interface{}{
		"allowed":         true,
		"reason_code":     "APPROVED",
		"signature_valid": result.SignatureValid,
		"oem_status":      string(result.OEMStatus),
		"eligibility":     string(result.Eligibility),
		"approval_id":     result.ApprovalID,
		"policy_version":  payload.PolicyVersion,
	})
}

func oemApprovalDenyMapping(reason authorityruntime.OEMApprovalErrorReason) (code, msg string, status int) {
	switch reason {
	case authorityruntime.OEMReasonIdentityTypeMismatch:
		return "DENY", "actor is not an OEM_APPROVER identity (admin impersonation or non-OEM subject)", http.StatusForbidden
	case authorityruntime.OEMReasonSignatureInvalid:
		return "DENY", "oem approval signature is invalid (low-S ES256 mandatory)", http.StatusForbidden
	case authorityruntime.OEMReasonEligibilityRevoked:
		return "DENY", "oem approver or its OTA-domain eligibility is not ACTIVE (fail-closed even with a valid signature)", http.StatusForbidden
	case authorityruntime.OEMReasonReleaseMismatch:
		return "DENY", "release does not match the approved proposal (wrong release: supplier/digest mismatch)", http.StatusForbidden
	case authorityruntime.OEMReasonReplayDetected:
		return "DENY", "approval replay detected (same release_digest+supplier+policy_version already approved)", http.StatusForbidden
	default:
		return "BLOCKED", "oem eligibility authority unavailable", http.StatusServiceUnavailable
	}
}
