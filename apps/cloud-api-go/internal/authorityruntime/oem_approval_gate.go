package authorityruntime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/authorization"
	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

// oem_approval_gate.go — RM2-07B OEM Approval (Boundary B1,
// RM2_07_OTA_GOVERNANCE_SPLIT.md). The OEM Approver is a REAL independent
// governance subject (Identity ── OEM_APPROVER), NOT an admin role label.
// This gate is the fail-closed authority consulted by the OEM approval
// endpoint:
//
//	1. Identity-type gate: the actor MUST resolve to a registered OEM_APPROVER
//	   principal (ota_approvers bound to a OEM_APPROVER_<...> identity_id). An
//	   admin JWT session, a gateway identity, a SUPPLIER, or an unregistered
//	   identity is NOT an OEM approver — deny with IDENTITY_TYPE_MISMATCH.
//	   There is no admin(role=oem) shortcut anywhere (B1, RM2_P2 F).
//	2. Release-match gate: the approval references a Release Proposal that MUST
//	   exist, belong to the claimed supplier, and carry the same release_digest.
//	   A wrong release (digest or supplier mismatch) is denied with
//	   RELEASE_MISMATCH.
//	3. Replay gate: an approval is BOUND to release_digest + supplier_id +
//	   policy_version. A second approval for the same binding is a replay and is
//	   denied with REPLAY_DETECTED (the DB UNIQUE(release_digest, supplier_id,
//	   policy_version) is the idempotent atomic guard).
//	4. Signature gate: the approval signature is a strict low-S ES256
//	   (P-256/SHA-256) signature over the canonical approval signing base. It
//	   runs BEFORE the eligibility check so the REVOKED contract can be proven:
//	   a REVOKED OEM approver is denied even when the signature is
//	   cryptographically valid.
//	5. Eligibility gate (fail-closed, RM2-06C DECISION 9): the approver's own
//	   ota_approvers.status AND its OTA-domain eligibility_profiles row
//	   (subject_type='OEM_APPROVER', domain='ota') must both be ACTIVE. A
//	   REVOKED / SUSPENDED / EXPIRED approver — or a REVOKED / missing / unknown
//	   provider profile — is denied, never a fabricated ACTIVE.
//
// On success the gate RECORDS the approval atomically (INSERT into
// ota_release_approvals) and advances the proposal status to APPROVED. The
// approval binding (release_digest+supplier+policy_version) is what makes a
// replay detectable and a wrong release structurally unreachable.

// OEMApprovalErrorReason is the stable business reason an approval was denied.
type OEMApprovalErrorReason string

const (
	OEMReasonIdentityTypeMismatch OEMApprovalErrorReason = "IDENTITY_TYPE_MISMATCH"
	OEMReasonSignatureInvalid     OEMApprovalErrorReason = "AUTH_SIGNATURE_INVALID"
	OEMReasonEligibilityRevoked   OEMApprovalErrorReason = "ELIGIBILITY_REVOKED"
	OEMReasonReleaseMismatch      OEMApprovalErrorReason = "RELEASE_MISMATCH"
	OEMReasonReplayDetected       OEMApprovalErrorReason = "REPLAY_DETECTED"
	OEMReasonUnavailable          OEMApprovalErrorReason = "DEPENDENCY_UNAVAILABLE"
)

// OEMApprovalResult is the gate outcome returned to the approval caller.
type OEMApprovalResult struct {
	Allowed         bool
	Reason          OEMApprovalErrorReason
	SignatureValid  bool
	OEMStatus       Status
	Eligibility     Status
	ApprovalID      string
}

// ErrOEMApprovalDenied wraps a deny verdict with a stable reason string so
// callers can map it without re-deriving semantics.
type ErrOEMApprovalDenied struct {
	Reason OEMApprovalErrorReason
}

func (e *ErrOEMApprovalDenied) Error() string {
	return fmt.Sprintf("oem approval denied: %s", e.Reason)
}

// OEMApprovalGate enforces the RM2-07B OEM approval gate over the real
// ota_approvers + ota_release_proposals + ota_release_approvals +
// eligibility_profiles authorities. A nil DB fails closed.
type OEMApprovalGate struct {
	DB *sql.DB
}

// oemApprovalBindingBase is the stable, unambiguous canonical signing base over
// the approval binding. It BINDS release_digest + supplier + policy_version
// (card) plus the approver identity and the targeted release, so the signature
// cannot be transplanted to a different release / supplier / policy.
func oemApprovalBindingBase(oemApproverID, identityID, releaseID, releaseDigest, supplierID, policyVersion string) string {
	return "AEGIS-OTA-APPROVE\noem_approver_id=" + oemApproverID +
		"\nidentity_id=" + identityID +
		"\nrelease_id=" + releaseID +
		"\nrelease_digest=" + releaseDigest +
		"\nsupplier_id=" + supplierID +
		"\npolicy_version=" + policyVersion
}

// VerifyOEMApprovalSignature verifies a strict low-S ES256 (P-256/SHA-256)
// ASN.1 DER signature over the canonical approval signing base. It reuses the
// codebase's strict low-S P-256 verifier (low-S only, malformed DER / zero
// r / zero s denied). A nil public key or empty signature fails closed.
func VerifyOEMApprovalSignature(oemApproverID, identityID, releaseID, releaseDigest, supplierID, policyVersion, publicKeyPEM, sigHex string) error {
	if publicKeyPEM == "" || sigHex == "" {
		return fmt.Errorf("oem approval signature: missing public key or signature")
	}
	pub, err := appcrypto.ParseGatewayPublicKey(publicKeyPEM)
	if err != nil {
		return fmt.Errorf("oem approval signature: invalid public key: %w", err)
	}
	return appcrypto.VerifyGatewaySignature(pub,
		oemApprovalBindingBase(oemApproverID, identityID, releaseID, releaseDigest, supplierID, policyVersion), sigHex)
}

// OEMApprovalParams carries the approval request inputs.
type OEMApprovalParams struct {
	OEMApproverID   string
	IdentityID      string
	ReleaseID       string
	ReleaseDigest   string
	SupplierID      string
	PolicyVersion   int64
	ApprovalID      string
	PublicKeyPEM    string
	SignatureHex    string
}

// AuthorizeApproval evaluates and RECORDS an OEM approval for the given
// approver. adminSession reports whether the HTTP call was authenticated as an
// admin/operator JWT — an admin JWT is never an OEM approver principal (B1).
// Returns an *OEMApprovalResult with Allowed=true only when identity-type,
// release-match, replay, signature and eligibility all pass AND the approval
// row was inserted + the proposal advanced to APPROVED (atomic).
func (g *OEMApprovalGate) AuthorizeApproval(
	ctx context.Context,
	adminSession bool,
	p OEMApprovalParams,
) (*OEMApprovalResult, error) {
	if g == nil || g.DB == nil {
		return &OEMApprovalResult{Allowed: false, Reason: OEMReasonUnavailable}, nil
	}

	// 1. Identity-type gate: an admin/operator JWT is not an OEM approver.
	if adminSession {
		return &OEMApprovalResult{
			Allowed: false, Reason: OEMReasonIdentityTypeMismatch,
		}, nil
	}

	// The claimed OEM approver must be registered (B1): a real independent
	// subject (ota_approvers bound to a OEM_APPROVER_<...> identity_id).
	var regStatus string
	var regEligibilityProfileID, regOrgDigest string
	err := g.DB.QueryRowContext(ctx, `
SELECT status, eligibility_profile_id, organization_digest
FROM ota_approvers
WHERE oem_approver_id = ? AND identity_id = ?
LIMIT 1`, p.OEMApproverID, p.IdentityID).Scan(&regStatus, &regEligibilityProfileID, &regOrgDigest)
	if errors.Is(err, sql.ErrNoRows) {
		// Unregistered / mismatched approver identity -> not an OEM_APPROVER.
		return &OEMApprovalResult{
			Allowed: false, Reason: OEMReasonIdentityTypeMismatch,
		}, nil
	}
	if err != nil {
		return &OEMApprovalResult{Allowed: false, Reason: OEMReasonUnavailable}, err
	}

	// 2. Release-match gate: the referenced release proposal must exist, belong
	// to the claimed supplier, and carry the same release_digest (wrong release
	// is a structural denial, independent of the signature).
	var propSupplier, propDigest, propStatus string
	err = g.DB.QueryRowContext(ctx, `
SELECT supplier_id, release_digest, status
FROM ota_release_proposals
WHERE release_id = ?
LIMIT 1`, p.ReleaseID).Scan(&propSupplier, &propDigest, &propStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return &OEMApprovalResult{
			Allowed: false, Reason: OEMReasonReleaseMismatch,
		}, nil
	}
	if err != nil {
		return &OEMApprovalResult{Allowed: false, Reason: OEMReasonUnavailable}, err
	}
	if propSupplier != p.SupplierID {
		return &OEMApprovalResult{
			Allowed: false, Reason: OEMReasonReleaseMismatch,
		}, nil
	}
	if propDigest != p.ReleaseDigest {
		return &OEMApprovalResult{
			Allowed: false, Reason: OEMReasonReleaseMismatch,
		}, nil
	}

	// 3. Replay gate: an approval already recorded for this exact binding
	// (release_digest + supplier + policy_version) is a replay -> DENY
	// REPLAY_DETECTED (the DB UNIQUE is the atomic guard for concurrent calls).
	replayGuard := fmt.Sprintf("%s|%s|%d", p.ReleaseDigest, p.SupplierID, p.PolicyVersion)
	var existingDecision string
	err = g.DB.QueryRowContext(ctx, `
SELECT decision FROM ota_release_approvals
WHERE release_digest = ? AND supplier_id = ? AND policy_version = ?
LIMIT 1`, p.ReleaseDigest, p.SupplierID, p.PolicyVersion).Scan(&existingDecision)
	if err == nil {
		return &OEMApprovalResult{
			Allowed: false, Reason: OEMReasonReplayDetected,
		}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return &OEMApprovalResult{Allowed: false, Reason: OEMReasonUnavailable}, err
	}

	// 4. Signature gate (before eligibility → the REVOKED-with-valid-signature
	// contract is provable). A cryptographically INVALID / missing / mistyped
	// signature DENIES with AUTH_SIGNATURE_INVALID — fail-closed: an unsigned
	// or forged approval must never be recorded.
	signatureValid := VerifyOEMApprovalSignature(
		p.OEMApproverID, p.IdentityID, p.ReleaseID, p.ReleaseDigest, p.SupplierID,
		fmt.Sprintf("%d", p.PolicyVersion), p.PublicKeyPEM, p.SignatureHex) == nil
	if !signatureValid {
		return &OEMApprovalResult{Allowed: false, Reason: OEMReasonSignatureInvalid}, nil
	}

	// 5. OEM own-status gate. REVOKED/SUSPENDED/EXPIRED deny even with a valid
	// signature (fail-closed).
	oemStatus := eligibilityStatus(regStatus)
	if oemStatus == StatusRevoked || oemStatus == StatusSuspended ||
		oemStatus == StatusExpired || oemStatus == StatusUnavailable {
		return &OEMApprovalResult{
			Allowed: false, Reason: OEMReasonEligibilityRevoked,
			SignatureValid: signatureValid, OEMStatus: oemStatus,
		}, nil
	}

	// 6. OEM OTA-domain eligibility via the production EligibilityPort
	// (RM2-03A adapter, subject_type='OEM_APPROVER', domain='ota'). Fail-closed:
	// a missing / REVOKED / unknown profile is never ACTIVE.
	eligibility, elErr := (&SQLEligibilityAdapter{DB: g.DB}).ResolveForSubject(
		ctx, p.IdentityID, SubjectTypeOEMApprover, authorization.ActionOTAReleaseApprove)
	if elErr != nil {
		return &OEMApprovalResult{
			Allowed: false, Reason: OEMReasonUnavailable,
			SignatureValid: signatureValid, OEMStatus: oemStatus,
		}, fmt.Errorf("oem eligibility unavailable: %w", elErr)
	}
	if eligibility.Status == StatusRevoked || eligibility.Status == StatusSuspended ||
		eligibility.Status == StatusExpired || eligibility.Status == StatusUnavailable {
		return &OEMApprovalResult{
			Allowed: false, Reason: OEMReasonEligibilityRevoked,
			SignatureValid: signatureValid, OEMStatus: oemStatus, Eligibility: eligibility.Status,
		}, nil
	}

	// 7. Record the approval atomically (INSERT + proposal APPROVED in a single
	// transaction). The UNIQUE(release_digest, supplier_id, policy_version) is
	// the DB-level replay guard: if a concurrent call slipped past step 3, the
	// INSERT fails and we report REPLAY_DETECTED.
	tx, err := g.DB.BeginTx(ctx, nil)
	if err != nil {
		return &OEMApprovalResult{Allowed: false, Reason: OEMReasonUnavailable}, err
	}
	defer tx.Rollback()

	decision := "APPROVED"
	if _, err := tx.ExecContext(ctx, `
INSERT INTO ota_release_approvals
	(approval_id, release_id, supplier_id, release_digest, policy_version,
	 oem_approver_id, identity_id, decision, approval_replay_guard)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ApprovalID, p.ReleaseID, p.SupplierID, p.ReleaseDigest, p.PolicyVersion,
		p.OEMApproverID, p.IdentityID, decision, replayGuard); err != nil {
		// Duplicate binding -> concurrent replay.
		if isDuplicateKeyErr(err) {
			return &OEMApprovalResult{
				Allowed: false, Reason: OEMReasonReplayDetected,
				SignatureValid: signatureValid, OEMStatus: oemStatus, Eligibility: eligibility.Status,
			}, nil
		}
		return &OEMApprovalResult{Allowed: false, Reason: OEMReasonUnavailable}, err
	}

	if _, err := tx.ExecContext(ctx, `
UPDATE ota_release_proposals SET status = 'APPROVED', updated_at = NOW() WHERE release_id = ?`,
		p.ReleaseID); err != nil {
		return &OEMApprovalResult{Allowed: false, Reason: OEMReasonUnavailable}, err
	}

	if err := tx.Commit(); err != nil {
		return &OEMApprovalResult{Allowed: false, Reason: OEMReasonUnavailable}, err
	}

	return &OEMApprovalResult{
		Allowed: true, Reason: "", SignatureValid: signatureValid,
		OEMStatus: oemStatus, Eligibility: eligibility.Status, ApprovalID: p.ApprovalID,
	}, nil
}

// isDuplicateKeyErr reports whether err is a MySQL duplicate-key error
// (ER_DUP_ENTRY, SQLSTATE 23000 / MySQL error 1062), which is what the
// UNIQUE(release_digest, supplier_id, policy_version) replay guard surfaces on
// a concurrent duplicate INSERT.
func isDuplicateKeyErr(err error) bool {
	if err == nil {
		return false
	}
	if me, ok := err.(*mysql.MySQLError); ok {
		return me.Number == 1062
	}
	return strings.Contains(err.Error(), "1062") || strings.Contains(err.Error(), "Duplicate entry")
}

