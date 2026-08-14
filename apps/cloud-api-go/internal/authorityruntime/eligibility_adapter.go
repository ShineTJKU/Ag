package authorityruntime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"aegisdrive/cloud-api-go/internal/authorization"
)

// eligibilityDomainFor maps an authorization ActionType to the governance
// eligibility domain it belongs to (RM2-00B §1 Eligibility per-domain rows;
// proposed-scope "EligibilityDomain 判定 (ActionType→domain 映射)"). The
// eligibility adapter owns this mapping because AuthorizeTyped step 5 calls
// Eligibility.Resolve with (subjectID, action) — the domain is derived from
// the action surface, mirroring the shared framework / per-domain semantics
// of the risk adapter (RM2-D2 §25). The domain identifiers are the frozen
// values used by the risk_policies source ("ota" / "digital_key" / "v2x").
func eligibilityDomainFor(action authorization.ActionType) (string, bool) {
	switch {
	case action == authorization.ActionOTAReleasePropose ||
		action == authorization.ActionOTAReleaseApprove ||
		action == authorization.ActionOTAPermitIssue ||
		action == authorization.ActionOTAGatewayAccept ||
		action == authorization.ActionOTAFIrstIrreversibleStep ||
		action == authorization.ActionOTAKeyGrant:
		return "ota", true
	case action == authorization.ActionDKIssue ||
		action == authorization.ActionDKUnlock ||
		action == authorization.ActionDKControl ||
		action == authorization.ActionDKOfflineUse ||
		action == authorization.ActionDKReconcile ||
		action == authorization.ActionDKRevoke:
		return "digital_key", true
	case action == authorization.ActionV2XAllocate ||
		action == authorization.ActionV2XPublish ||
		action == authorization.ActionV2XConfirm ||
		action == authorization.ActionV2XReputationTransition:
		return "v2x", true
	default:
		return "", false
	}
}

// eligibilityStatus maps a persisted eligibility_profiles.status to the
// runtime Status enum (RM2-00B §3.3). The mapping is 1:1 for the frozen set;
// any unknown stored value resolves to StatusUnavailable so the runtime treats
// an unrecognised status as BLOCKED (fail-closed), never ACTIVE.
func eligibilityStatus(s string) Status {
	switch s {
	case "ACTIVE":
		return StatusActive
	case "RESTRICTED":
		return StatusRestricted
	case "PROBATION":
		return StatusProbation
	case "SUSPENDED":
		return StatusSuspended
	case "REVOKED":
		return StatusRevoked
	case "EXPIRED":
		return StatusExpired
	default:
		return StatusUnavailable
	}
}

// SQLEligibilityAdapter is the RM2-03A production EligibilityPort
// (EligibilityPort.Resolve, RM2-D2 §15 + RM2-00B AUTHORITY_MODEL §1
// "Eligibility = Governance authority" + §3.3 state machine; migration plan
// RM2-00B MIG v1 M3=82 eligibility_profiles). It replaces the notWiredEligibility
// stand-in (RM2-04 notwired.go) so AuthorizeTyped step 5 reads the CURRENT
// versioned eligibility profile for (subject, domain) — never a fabricated ACTIVE.
//
// Scope disclosure (RM2-03A conclusion limit = ELIGIBILITY_PORT_WIRED, NOT the
// full eligibility model/transition): the adapter wires the production
// EligibilityPort over the eligibility_profiles versioned source and maps the
// profile status to the runtime enum. Profile WRITES (ACTIVE→REVOKE→...,
// version+1 + previous_digest chaining, driven by settlement→transition) are
// RM2-03B work, out of scope here.
//
// Fail-closed discipline (RM2-06C DECISION 9 — NO default-ACTIVE fallback):
//   - nil / nil-DB -> ErrAuthorityUnavailable (runtime resolves to BLOCKED +
//     DEPENDENCY_UNAVAILABLE), NEVER a fabricated ACTIVE.
//   - an unrecognised action (no domain mapping) -> ErrAuthorityUnavailable (BLOCKED).
//   - a (subject, domain) with NO current eligibility_profiles row ->
//     ErrAuthorityUnavailable (BLOCKED). The eligible fact is only ever derived
//     from a real profile row; absence is NOT license to assume ACTIVE.
//   - an expired / not-yet-valid profile -> StatusExpired (deny), not ACTIVE.
//   - an unknown persisted status -> StatusUnavailable (BLOCKED).
type SQLEligibilityAdapter struct {
	DB *sql.DB
}

// Resolve reads the newest eligibility profile for (subjectID, domain derived
// Resolve reads the newest eligibility profile for (subjectID, domain derived
// from action) and returns the current EligibilityState verdict (RM2-00B §3.3
// / AuthorizeTyped §34 step 5; the runtime DENYs on StatusRevoked and FREEZEs
// on StatusSuspended). Scope: single subject_type "GATEWAY" for this minimal
// production port (the governance actor is the identity/gateway performing the
// typed operation); a widened subject_type (e.g. "SUPPLIER", RM2-07A) goes
// through ResolveForSubject.
func (a *SQLEligibilityAdapter) Resolve(ctx context.Context, subjectID string, action authorization.ActionType) (EligibilityState, error) {
	return a.ResolveForSubject(ctx, subjectID, SubjectTypeGateway, action)
}

// SubjectType is the governance subject-kind dimension of an eligibility
// profile (eligibility_profiles.subject_type). RM2-00B B1: SUPPLIER is a
// distinct governance identity from GATEWAY / user / admin — a supplier's OTA
// eligibility is a profile row with subject_type='SUPPLIER', never an
// admin-role fallback.
type SubjectType string

const (
	// SubjectTypeGateway is the gateway / wrapped-identity subject kind wired
	// by RM2-03A (the minimal production port).
	SubjectTypeGateway SubjectType = "GATEWAY"
	// SubjectTypeSupplier is the OTA firmware supplier subject kind introduced
	// by RM2-07A (RM2-D2 §50 ota_suppliers + §17 separation of Identity vs
	// Eligibility; supplier OTA eligibility lives in eligibility_profiles with
	// subject_type='SUPPLIER', domain='ota').
	SubjectTypeSupplier SubjectType = "SUPPLIER"
	// SubjectTypeOEMApprover is the OTA OEM approver subject kind introduced
	// by RM2-07B (RM2_07_OTA_GOVERNANCE_SPLIT 07B; B1: OEM_APPROVER is a REAL
	// independent governance identity, distinct from SUPPLIER / user / admin).
	// OEM OTA eligibility lives in eligibility_profiles with
	// subject_type="OEM_APPROVER", domain="ota"; a REVOKED / SUSPENDED /
	// EXPIRED OEM approver profile yields StatusRevoked / Suspended / Expired
	// (fail-closed, never a fabricated ACTIVE).
	SubjectTypeOEMApprover SubjectType = "OEM_APPROVER"
)

// ResolveForSubject is the subject-type-aware form of Resolve. It reads the
// newest eligibility profile for (subjectID, subjectType, domain derived from
// action) and returns the current EligibilityState verdict (RM2-00B §3.3).
// RM2-07A supplier eligibility uses subjectType=SUPPLIER so a REVOKED /
// SUSPENDED / EXPIRED supplier profile yields StatusRevoked / Suspended /
// Expired — fail-closed, never a fabricated ACTIVE (RM2-06C DECISION 9).
func (a *SQLEligibilityAdapter) ResolveForSubject(ctx context.Context, subjectID string, subjectType SubjectType, action authorization.ActionType) (EligibilityState, error) {
	if a == nil || a.DB == nil {
		return EligibilityState{}, fmt.Errorf("%w: eligibility/%s", ErrAuthorityUnavailable, "nil-DB EligibilityPort")
	}
	domain, ok := eligibilityDomainFor(action)
	if !ok {
		return EligibilityState{}, fmt.Errorf("%w: eligibility/unknown-action %s", ErrAuthorityUnavailable, action)
	}

	var profileID, status string
	var version, policyVersion int64
	var validFrom, validUntil sql.NullTime
	err := a.DB.QueryRowContext(ctx, `
SELECT profile_id, status, version, policy_version, valid_from, valid_until
FROM eligibility_profiles
WHERE subject_id = ? AND subject_type = ? AND domain = ?
ORDER BY version DESC, created_at DESC
LIMIT 1`, subjectID, string(subjectType), domain).Scan(&profileID, &status, &version, &policyVersion, &validFrom, &validUntil)
	if errors.Is(err, sql.ErrNoRows) {
		// No eligibility profile row for this (subject, domain) -> the port
		// cannot authoritatively adjudicate eligibility. FAIL-CLOSED (BLOCKED),
		// never default-ACTIVE (RM2-06C DECISION 9).
		return EligibilityState{}, fmt.Errorf("%w: eligibility/no-profile subject=%s subject_type=%s domain=%s", ErrAuthorityUnavailable, subjectID, subjectType, domain)
	}
	if err != nil {
		return EligibilityState{}, fmt.Errorf("authorityruntime: read eligibility_profiles: %w", err)
	}

	st := eligibilityStatus(status)

	// Time-window guard (§3.3 "任何 → EXPIRED (valid_until 到期)"). A profile
	// whose window has elapsed / not yet begun is EXPIRED (deny), never ACTIVE,
	// regardless of its stored status.
	now := Now()
	if (validFrom.Valid && now.Before(validFrom.Time)) ||
		(validUntil.Valid && now.After(validUntil.Time)) {
		st = StatusExpired
	}

	return EligibilityState{Status: st, Profile: domain + "/" + profileID, Version: policyVersion}, nil
}
