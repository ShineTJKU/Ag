package evidencev29

// state_transition.go — StateTransitionRequirement (V2.9.1 §90.4), the bounded
// feedback a Settlement may generate. This closes invariant §46.4 #5 ("Trust
// 变化必须引用 Settlement 或 Dispute") and the WP6 "Settlement -> 反馈/TrustEvent"
// direction of the appendix-S closed loop.
//
// A transition requirement can only reference a source settlement (or a valid
// dispute reference) and its evidence root — it can never fabricate control
// events or bypass approval to enlarge scope (§90.4).

import "fmt"

// RequirementType / RequiredAuthority mirror §90.4.
type RequirementType string

const (
	ReqRotateUseKey        RequirementType = "ROTATE_USE_KEY"
	ReqRebindDevice        RequirementType = "REBIND_DEVICE"
	ReqSuspendCapability   RequirementType = "SUSPEND_CAPABILITY"
	ReqReduceScope         RequirementType = "REDUCE_SCOPE"
	ReqFreezeDomain        RequirementType = "FREEZE_DOMAIN"
	ReqRevokeQualification RequirementType = "REVOKE_QUALIFICATION"
	ReqRecoverIdentity     RequirementType = "RECOVER_IDENTITY"
	ReqManualReview        RequirementType = "MANUAL_REVIEW"
	ReqLowerTrust          RequirementType = "LOWER_TRUST"
	ReqRestoreTrust        RequirementType = "RESTORE_TRUST"
)

type RequiredAuthority string

const (
	AuthControlEvent       RequiredAuthority = "CONTROL_EVENT"
	AuthGovernanceApproval RequiredAuthority = "GOVERNANCE_APPROVAL"
	AuthBothSeparate       RequiredAuthority = "BOTH_SEPARATE"
	AuthLocalHardware      RequiredAuthority = "LOCAL_HARDWARE_ACTION"
)

type RequirementStatus string

const (
	ReqStatusProposed   RequirementStatus = "PROPOSED"
	ReqStatusApproved   RequirementStatus = "APPROVED"
	ReqStatusInProgress RequirementStatus = "IN_PROGRESS"
	ReqStatusSatisfied  RequirementStatus = "SATISFIED"
	ReqStatusRejected   RequirementStatus = "REJECTED"
	ReqStatusExpired    RequirementStatus = "EXPIRED"
)

// StateTransitionRequirement mirrors §90.4.
type StateTransitionRequirement struct {
	RequirementID      string
	SourceSettlementID string
	DisputeRef         string // alternative source (a Dispute id) when no settlement yet
	AffectedDomain     string
	AffectedObjectID   string
	Type               RequirementType
	Severity           uint8
	RequiredAuthority  RequiredAuthority
	EvidenceRoot       string
	Deadline           uint64
	Status             RequirementStatus
	PolicyVersion      uint64
}

// RequireFromSettlement builds a transition requirement that MUST reference the
// originating settlement's evidence root and policy version (invariant §46.4 #5:
// a Trust change must reference a Settlement or Dispute). Fail-closed: without a
// settlement id or a dispute ref the requirement is rejected.
func RequireFromSettlement(id string, s *Settlement, typ RequirementType, domain, object string, severity uint8, auth RequiredAuthority, deadline uint64) (*StateTransitionRequirement, error) {
	if s == nil {
		return nil, fmt.Errorf("state_transition: nil source settlement")
	}
	if id == "" || domain == "" || object == "" {
		return nil, fmt.Errorf("state_transition: missing identity/scope")
	}
	if s.ConflictRef == "" && s.SettlementID == "" {
		return nil, fmt.Errorf("state_transition: must reference a settlement or dispute")
	}
	return &StateTransitionRequirement{
		RequirementID:      id,
		SourceSettlementID: s.SettlementID,
		DisputeRef:         s.ConflictRef,
		AffectedDomain:     domain,
		AffectedObjectID:   object,
		Type:               typ,
		Severity:           severity,
		RequiredAuthority:  auth,
		EvidenceRoot:       s.EvidenceRoot,
		Deadline:           deadline,
		Status:             ReqStatusProposed,
		PolicyVersion:      s.PolicyVersion,
	}, nil
}

// HoldsOn returns whether the requirement is still actionable at time t.
func (r *StateTransitionRequirement) HoldsOn(t uint64) bool {
	return r.Deadline == 0 || t <= r.Deadline
}
