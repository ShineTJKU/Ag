package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"aegisdrive/cloud-api-go/internal/authorityruntime"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// ota_supplier.go — RM2-07A Supplier Identity & Eligibility HTTP surface
// (Boundary B1, RM2_07_OTA_GOVERNANCE_SPLIT.md). Supplier is a REAL independent
// governance subject (Identity ── SUPPLIER), NOT an admin role label.
//
//   - POST /api/v1/ota/suppliers                          (admin) register/update a supplier
//   - POST /api/v1/ota/suppliers/precheck-proposal        (supplier-facing) release-proposal gate
//
// The proposal gate is supplier-facing: it does NOT require an admin JWT so a
// real supplier can submit a signed proposal. When a valid admin/operator JWT
// IS presented, the gate treats the call as an admin session and DENYs with
// IDENTITY_TYPE_MISMATCH — the no-admin-impersonation contract is enforced at
// the handler boundary, never trusting a supplier_id/identity_id carried by an
// admin JWT.

// RegisterSupplier creates or updates an ota_suppliers row (admin/ops register).
// It does NOT fabricate eligibility: the supplier's OTA-domain eligibility lives
// in its eligibility_profiles row (subject_type='SUPPLIER'), which must be
// provisioned/transitioned separately (RM2-03B).
func (h *Handlers) RegisterSupplier(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		SupplierID           string `json:"supplier_id"`
		IdentityID           string `json:"identity_id"`
		Status               string `json:"status"`
		EligibilityProfileID string `json:"eligibility_profile_id"`
		OrganizationDigest   string `json:"organization_digest"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if payload.SupplierID == "" || payload.IdentityID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "supplier_id and identity_id are required")
		return
	}
	if !strings.HasPrefix(payload.IdentityID, "SUPPLIER_") {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "supplier identity_id must use the SUPPLIER_ namespace (B1: distinct from user/admin/gateway)")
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
INSERT INTO ota_suppliers (supplier_id, identity_id, status, eligibility_profile_id, organization_digest, updated_at)
VALUES (?, ?, ?, ?, ?, NOW())
ON DUPLICATE KEY UPDATE status = VALUES(status), eligibility_profile_id = VALUES(eligibility_profile_id),
  organization_digest = VALUES(organization_digest), updated_at = NOW()`,
		payload.SupplierID, payload.IdentityID, norm, payload.EligibilityProfileID, payload.OrganizationDigest)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to register supplier: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"supplier_id":            payload.SupplierID,
		"identity_id":            payload.IdentityID,
		"status":                 norm,
		"eligibility_profile_id": payload.EligibilityProfileID,
		"organization_digest":    payload.OrganizationDigest,
	})
}

// PrecheckSupplierProposal is the RM2-07A release-proposal gate. A supplier
// presents a signed proposal (supplier_id / identity_id / release_id /
// release_digest / proposal_public_key_pem / proposal_signature_hex). The gate:
//   - identity-type: a valid admin/operator JWT session is never a supplier → DENY
//     IDENTITY_TYPE_MISMATCH (B1: no admin(role=supplier) impersonation);
//   - signature: strict low-S ES256 over the canonical proposal base;
//   - eligibility: ota_suppliers.status AND the SUPPLIER OTA-domain
//     eligibility_profiles row must be ACTIVE — REVOKED denies EVEN with a valid
//     signature (fail-closed).
func (h *Handlers) PrecheckSupplierProposal(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		SupplierID        string `json:"supplier_id"`
		IdentityID        string `json:"identity_id"`
		ReleaseID         string `json:"release_id"`
		ReleaseDigest     string `json:"release_digest"`
		ProposalPublicKey string `json:"proposal_public_key_pem"`
		ProposalSignature string `json:"proposal_signature_hex"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}
	if payload.SupplierID == "" || payload.IdentityID == "" || payload.ReleaseID == "" || payload.ReleaseDigest == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			"supplier_id, identity_id, release_id and release_digest are required")
		return
	}

	// admin-session detection: a valid admin/operator JWT on this call = an
	// admin trying to act as a supplier → the gate DENYs (B1, fail-closed).
	adminSession := h.detectAdminJWT(r)

	gate := &authorityruntime.SupplierGate{DB: h.DB}
	result, err := gate.AuthorizeProposal(r.Context(), adminSession,
		payload.SupplierID, payload.IdentityID, payload.ReleaseID, payload.ReleaseDigest,
		payload.ProposalPublicKey, payload.ProposalSignature)
	if err != nil {
		// Authority unavailable (e.g. no eligibility profile) → BLOCKED.
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"supplier eligibility authority unavailable",
			string(authorityruntime.SupplierReasonUnavailable), "ensure an ACTIVE SUPPLIER OTA-domain eligibility profile exists")
		return
	}

	if !result.Allowed {
		code, msg, status := supplierDenyMapping(result.Reason)
		response.ErrorDetail(w, r, status, code, msg, string(result.Reason),
			"release proposal denied by supplier eligibility gate")
		return
	}

	response.Success(w, r, map[string]interface{}{
		"allowed":         true,
		"reason_code":     "ALLOWED",
		"signature_valid": result.SignatureValid,
		"supplier_status": string(result.SupplierStatus),
		"eligibility":     string(result.Eligibility),
	})
}

func supplierDenyMapping(reason authorityruntime.SupplierGateErrorReason) (code, msg string, status int) {
	switch reason {
	case authorityruntime.SupplierReasonIdentityTypeMismatch:
		return "DENY", "actor is not a SUPPLIER identity (admin impersonation or non-supplier subject)", http.StatusForbidden
	case authorityruntime.SupplierReasonSignatureInvalid:
		return "DENY", "proposal signature is invalid (low-S ES256 mandatory)", http.StatusForbidden
	case authorityruntime.SupplierReasonEligibilityRevoked:
		return "DENY", "supplier or its OTA-domain eligibility is not ACTIVE (fail-closed even with a valid signature)", http.StatusForbidden
	default:
		return "BLOCKED", "supplier eligibility authority unavailable", http.StatusServiceUnavailable
	}
}

// detectAdminJWT reports whether the request presented a VALID admin/operator
// JWT (an admin session). It reuses the same HMAC key + revocation check as the
// Auth middleware but is OPTIONAL: a supplier proposal without a JWT is not an
// admin session. Returns false on any missing/invalid token so the gate can
// still evaluate the supplier signature+eligibility.
func (h *Handlers) detectAdminJWT(r *http.Request) bool {
	header := r.Header.Get("Authorization")
	if header == "" {
		return false
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return false
	}
	claims := &middleware.AuthClaims{}
	token, err := jwt.ParseWithClaims(parts[1], claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(h.Config.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return false
	}
	if middleware.IsTokenRevoked(claims.ID) {
		return false
	}
	return true
}
