package authorityruntime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"aegisdrive/cloud-api-go/internal/authorization"
	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

// supplier_gate.go — RM2-07A Supplier Identity & Eligibility gate (Boundary B1,
// RM2_07_OTA_GOVERNANCE_SPLIT.md). Supplier is a REAL independent governance
// subject (Identity ── SUPPLIER), NOT an admin role label. This gate is the
// fail-closed authority consulted by the OTA release-proposal pre-check:
//
//	1. Identity-type gate: the actor MUST resolve to a registered SUPPLIER
//	   principal (ota_suppliers bound to a SUPPLIER_<...> identity_id). An admin
//	   JWT session, a gateway identity, or an unregistered identity is NOT a
//	   supplier — deny with IDENTITY_TYPE_MISMATCH. There is no
//	   admin(role=supplier) shortcut anywhere.
//	2. Proposal-signature gate: the proposal signature is a strict low-S ES256
//	   (P-256/SHA-256) signature over the proposal signing base. It proves the
//	   actor holds the signing key. This step runs BEFORE the eligibility check
//	   so the REVOKED contract can be proven: a REVOKED supplier is denied even
//	   when the signature is cryptographically valid.
//	3. Eligibility gate (fail-closed, RM2-06C DECISION 9): the supplier's own
//	   ota_suppliers.status AND its OTA-domain eligibility_profiles row
//	   (subject_type='SUPPLIER', domain='ota') must both be ACTIVE. A REVOKED /
//	   SUSPENDED / EXPIRED supplier — or a REVOKED / missing / unknown provider
//	   profile — is denied, never a fabricated ACTIVE.
//
// Identity vs Eligibility (§17): a supplier identity may remain ACTIVE as a
// principal while its OTA eligibility is REVOKED — the eligibility verdict is
// authoritative for the proposal and yields ELIGIBILITY_REVOKED.

// SupplierGateErrorReason is the stable business reason a release proposal was
// denied. The handler maps it to the HTTP/API reason code.
type SupplierGateErrorReason string

const (
	SupplierReasonIdentityTypeMismatch SupplierGateErrorReason = "IDENTITY_TYPE_MISMATCH"
	SupplierReasonSignatureInvalid     SupplierGateErrorReason = "AUTH_SIGNATURE_INVALID"
	SupplierReasonEligibilityRevoked   SupplierGateErrorReason = "ELIGIBILITY_REVOKED"
	SupplierReasonUnavailable          SupplierGateErrorReason = "DEPENDENCY_UNAVAILABLE"
)

// SupplierProposalResult is the gate outcome returned to the proposal pre-check
// caller.
type SupplierProposalResult struct {
	Allowed        bool
	Reason         SupplierGateErrorReason
	SignatureValid bool
	SupplierStatus Status
	Eligibility    Status
}

// SupplierGate enforces the RM2-07A release-proposal supplier gate over the
// real ota_suppliers + eligibility_profiles authorities. A nil DB fails closed.
type SupplierGate struct {
	DB *sql.DB
}

// ErrSupplierProposalDenied wraps a deny verdict with a stable reason string so
// callers can map it without re-deriving semantics.
type ErrSupplierProposalDenied struct {
	Reason SupplierGateErrorReason
}

func (e *ErrSupplierProposalDenied) Error() string {
	return fmt.Sprintf("supplier proposal denied: %s", e.Reason)
}

// ProposalSignature public material. The proposal signing base is a stable,
// unambiguous canonical string over supplier identity, release and payload.
func proposalSigningBase(supplierID, identityID, releaseID, releaseDigest string) string {
	return "AEGIS-OTA-PROPOSE\nsupplier_id=" + supplierID + "\nidentity_id=" + identityID +
		"\nrelease_id=" + releaseID + "\nrelease_digest=" + releaseDigest
}

// VerifyProposalSignature verifies a strict low-S ES256 (P-256/SHA-256) ASN.1 DER
// signature over the canonical proposal signing base. It reuses the codebase's
// strict low-S P-256 verifier (the same low-S discipline mandated for AegisDrive
// JWT/JWS: allowlist P-256, low-S only, malformed DER / zero r / zero s denied).
// A nil public key or empty signature fails closed (AUTH_SIGNATURE_INVALID).
func VerifyProposalSignature(supplierID, identityID, releaseID, releaseDigest, publicKeyPEM, sigHex string) error {
	if publicKeyPEM == "" || sigHex == "" {
		return fmt.Errorf("supplier proposal signature: missing public key or signature")
	}
	pub, err := appcrypto.ParseGatewayPublicKey(publicKeyPEM)
	if err != nil {
		return fmt.Errorf("supplier proposal signature: invalid public key: %w", err)
	}
	return appcrypto.VerifyGatewaySignature(pub, proposalSigningBase(supplierID, identityID, releaseID, releaseDigest), sigHex)
}

// AuthorizeProposal evaluates a release proposal for the given supplier identity
// binder. adminSession reports whether the HTTP call was authenticated as an
// admin/operator JWT — an admin JWT is never a supplier principal (B1: no
// admin(role=supplier) impersonation). Returns a *SupplierProposalResult with
// Allowed=true only when identity-type, signature and eligibility all pass.
func (g *SupplierGate) AuthorizeProposal(
	ctx context.Context,
	adminSession bool,
	supplierID, identityID, releaseID, releaseDigest, publicKeyPEM, sigHex string,
) (*SupplierProposalResult, error) {
	if g == nil || g.DB == nil {
		return &SupplierProposalResult{Allowed: false, Reason: SupplierReasonUnavailable}, nil
	}

	// 1. Identity-type gate: an admin/operator JWT is not a supplier principal.
	if adminSession {
		return &SupplierProposalResult{
			Allowed: false, Reason: SupplierReasonIdentityTypeMismatch,
			SignatureValid: false,
		}, nil
	}

	// The claimed supplier must be registered (rm2-07A B1: a real independent
	// subject, not an unregistered label).
	var regStatus string
	var regEligibilityProfileID, regOrgDigest string
	err := g.DB.QueryRowContext(ctx, `
SELECT status, eligibility_profile_id, organization_digest
FROM ota_suppliers
WHERE supplier_id = ? AND identity_id = ?
LIMIT 1`, supplierID, identityID).Scan(&regStatus, &regEligibilityProfileID, &regOrgDigest)
	if errors.Is(err, sql.ErrNoRows) {
		// Unregistered / mismatched supplier identity -> not a SUPPLIER.
		return &SupplierProposalResult{
			Allowed: false, Reason: SupplierReasonIdentityTypeMismatch, SignatureValid: false,
		}, nil
	}
	if err != nil {
		return &SupplierProposalResult{Allowed: false, Reason: SupplierReasonUnavailable}, err
	}

	// 2. Signature gate (before eligibility → the REVOKED-with-valid-signature
	// contract is provable).
	signatureValid := VerifyProposalSignature(supplierID, identityID, releaseID, releaseDigest, publicKeyPEM, sigHex) == nil

	// 3. Supplier own-status gate. REVOKED/SUSPENDED/EXPIRED deny even with a
	// valid signature (fail-closed).
	supplierStatus := eligibilityStatus(regStatus)
	if supplierStatus == StatusRevoked || supplierStatus == StatusSuspended ||
		supplierStatus == StatusExpired || supplierStatus == StatusUnavailable {
		return &SupplierProposalResult{
			Allowed: false, Reason: SupplierReasonEligibilityRevoked,
			SignatureValid: signatureValid, SupplierStatus: supplierStatus,
		}, nil
	}

	// 4. Supplier OTA-domain eligibility via the production EligibilityPort
	// (RM2-03A adapter, subject_type='SUPPLIER', domain='ota'). Fail-closed:
	// a missing / REVOKED / unknown profile is never ACTIVE.
	eligibility, elErr := (&SQLEligibilityAdapter{DB: g.DB}).ResolveForSubject(
		ctx, identityID, SubjectTypeSupplier, authorization.ActionOTAReleasePropose)
	if elErr != nil {
		// Eligibility authority unavailable (no profile / nil-DB) -> BLOCKED.
		return &SupplierProposalResult{
			Allowed: false, Reason: SupplierReasonUnavailable,
			SignatureValid: signatureValid, SupplierStatus: supplierStatus,
		}, fmt.Errorf("supplier eligibility unavailable: %w", elErr)
	}

	if eligibility.Status == StatusRevoked || eligibility.Status == StatusSuspended ||
		eligibility.Status == StatusExpired || eligibility.Status == StatusUnavailable {
		return &SupplierProposalResult{
			Allowed: false, Reason: SupplierReasonEligibilityRevoked,
			SignatureValid: signatureValid, SupplierStatus: supplierStatus, Eligibility: eligibility.Status,
		}, nil
	}

	return &SupplierProposalResult{
		Allowed: true, Reason: "", SignatureValid: signatureValid,
		SupplierStatus: supplierStatus, Eligibility: eligibility.Status,
	}, nil
}
