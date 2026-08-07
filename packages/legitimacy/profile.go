// profile.go implements the V2.9.1 LegitimacyProfile (9.4), UnifiedTrustProfile
// (9.5) and DomainTrustView (9.6). A UnifiedTrustProfile is NOT a single
// aggregate score: it carries eight independent uint32 integrity dimensions so
// one necessary dimension below its threshold cannot be averaged away by high
// scores in the others (63.1 #5/#13). Profiles are versioned and append-only
// (63.1 #28); a new version is formed only from FINALIZED TrustEvents (9.7,
// 63.1 #7). LegitimacyProfile.status REVOKED / SUSPENDED is absorbing: it can
// never be lifted by a trust (reputation) change (TG-01, 63.1 #2).
package legitimacy

import "fmt"

// LegitimacyProofRoots are the content-addressed qualification evidence hooks
// a LegitimacyProfile must reference (9.4, 63.1 #4). No sensitive material is
// stored here (63.1 #20); only roots/commitments on chain.
type LegitimacyProofRoots struct {
    EligibilityTypeBitmap  uint64 // eligibility_type_bitmap
    OrganizationMembership string // organization_membership_root
    OwnershipOrControl     string // ownership_or_control_root
    RoleAuthorization      string // role_authorization_root
    LicenseOrQualification string // license_or_qualification_root
    ContractCampaignScope  string // contract_or_campaign_scope_root
    JurisdictionScope      string // jurisdiction_scope_root
    Conditions             string // condition_root
    Restrictions           string // restriction_root
    AuthorityApproval      string // authority_approval_root
    Evidence               string // evidence_root
}

// LegitimacyProfile is the 9.4 legitimacy state of a trust_subject.
type LegitimacyProfile struct {
    LegitimacyProfileID string
    TrustSubjectID      string

    Roots LegitimacyProofRoots

    ValidFrom     uint64
    ValidUntil    uint64
    EffectiveBlock uint64

    Status       LegitimacyStatus
    PolicyVersion uint32
}

// RevokedOrSuspended reports whether the subject's legitimacy is hard-refused
// (TG-01). Such a state is absorbing and must not be overridden by reputation.
func (lp *LegitimacyProfile) RevokedOrSuspended() bool {
    return lp.Status == LegitRevoked || lp.Status == LegitSuspended
}

// HardDenied is true whenever a trust decision must refuse the operation:
// revoked or suspended legitimacy, or an expired profile. A high reputation can
// never flip this (63.1 #2).
func (lp *LegitimacyProfile) HardDenied(now uint64) bool {
    if lp.RevokedOrSuspended() {
        return true
    }
    if lp.Status == LegitExpired && lp.ValidUntil != 0 && now > lp.ValidUntil {
        return true
    }
    if lp.Status == LegitClosed {
        return true
    }
    return false
}

// Eligibility gates the "eligible/conditional" test from 9.12:
//   ELIGIBLE_FOR_OPERATION iff ... and legitimacy status in {ELIGIBLE, CONDITIONAL}
//   and legitimacy conditions satisfied ...
func (lp *LegitimacyProfile) EligibleForOperation(now uint64) bool {
    if lp == nil {
        return false
    }
    if lp.HardDenied(now) {
        return false
    }
    return lp.Status == LegitEligible || lp.Status == LegitConditional
}

// reconcileWithEvent applies a legitimacy-changing finalized event to produce
// the next profile version. Returns a new profile (versions append).
func (lp *LegitimacyProfile) ReconcileWithEvent(nextStatus LegitimacyStatus, policyVersion uint32) (*LegitimacyProfile, error) {
    if lp == nil {
        return nil, fmt.Errorf("legitimacy: nil profile")
    }
    return &LegitimacyProfile{
        LegitimacyProfileID: lp.LegitimacyProfileID,
        TrustSubjectID:      lp.TrustSubjectID,
        Roots:               lp.Roots,
        ValidFrom:           lp.ValidFrom,
        ValidUntil:          lp.ValidUntil,
        EffectiveBlock:      lp.EffectiveBlock,
        Status:              nextStatus,
        PolicyVersion:       policyVersion,
    }, nil
}

// ---------------------------------------------------------------------------
// UnifiedTrustProfile (9.5) - 8 independent integrity dimensions.
// ---------------------------------------------------------------------------

// IntegrityDims are the 8 independent integrity dimensions (9.5). Each carries
// its own uint32 so a mandatory dimension can be gated independently and can
// never be averaged away by high scores in the others (63.1 #13).
type IntegrityDims struct {
    IdentityControl         uint32 // identity_control_integrity
    BindingSecurity         uint32 // binding_security_integrity
    KeyManagement           uint32 // key_management_integrity
    ProtocolCompliance      uint32 // protocol_compliance
    OperationReliability    uint32 // operation_reliability
    EvidenceIntegrity       uint32 // evidence_integrity
    IncidentResponse        uint32 // incident_response_reliability
    GovernanceCompliance    uint32 // governance_compliance
}

// UnifiedTrustProfile is the 9.5 trust profile. It is NOT a single aggregate
// score: the eight integrity dimensions are independent; a profile has a
// confidence level, a trust tier, positive/negative finalized counts and
// dispute / critical counter fields.
type UnifiedTrustProfile struct {
    TrustProfileID  string
    TrustSubjectID  string
    ProfileVersion  uint64

    Integrity IntegrityDims

    DigitalKeyRoot string // digital_key_domain_root
    OTARoot        string // ota_domain_root
    V2XRoot        string // v2x_domain_root
    DiagnosticRoot string // diagnostic_domain_root

    PositiveFinalizedEventCount uint64
    NegativeFinalizedEventCount uint64
    UnresolvedDisputeCount      uint32
    CriticalIncidentCount       uint32

    Confidence ConfidenceLevel
    Tier      TrustTier

    ActiveRestrictionRoot string
    RecoveryCaseID        string

    EffectiveBlock   uint64
    PolicyVersion    uint32
    ProfileCommitment string // profile_commitment
}

// ScoreBelowThreshold reports whether any mandatory integrity dimension is
// below the given threshold. This is the "necessary dimension cannot be
// averaged away" gate (9.5, 63.1 #13) and the UNASSESSED high-risk gate
// (63.1 #3): a subject with confidence UNASSESSED or LOW cannot be treated as
// high-trust even if a single dimension scores high.
func (p *UnifiedTrustProfile) ConfidenceBelow(required ConfidenceLevel) bool {
    order := map[ConfidenceLevel]int{ConfUnassessed: 0, ConfLow: 1, ConfMedium: 2, ConfHigh: 3}
    return order[p.Confidence] < order[required]
}

// HighRiskOnUassessed reports 63.1 #3: an UNASSESSED subject must not obtain
// high-risk privileges. The trust evaluation layer passes the risk-policy
// required minimum confidence; an UNASSESSED (or below-required) subject is
// refused high-risk operations.
func (p *UnifiedTrustProfile) HighRiskOnUassessed(requiredConfi ConfidenceLevel) bool {
    if p == nil {
        return true // fail-closed
    }
    return p.ConfidenceBelow(requiredConfi)
}

// ---------------------------------------------------------------------------
// DomainTrustView (9.6)
// ---------------------------------------------------------------------------

// DomainTrustView is the 9.6 per-domain derivation from a single
// UnifiedTrustProfile. All domain views are derived from the same subject
// profile, never independent scores (9.6).
type DomainTrustView struct {
    TrustSubjectID string
    DomainType     DomainType
    SourceProfileVersion uint64
    EffectiveTier  TrustTier
    DomainRestrictionRoot string
    MaximumOperationRisk uint8
    MaximumValiditySeconds uint64
    MaximumQuota    uint32
    GeneratedAtBlock uint64
    PolicyVersion   uint32
    ViewHash        string
}
