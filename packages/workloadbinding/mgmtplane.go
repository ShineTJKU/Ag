package workloadbinding

import (
	"time"
)

// AdminAction is a management/governance plane operation that requires the
// isolation, MFA and dual-approval gates (§70.4, §71.2 separation of duties).
type AdminAction struct {
	ActionID       string
	ActionType     string // e.g. "org.onboard", "trust.policy.activate", "contract.upgrade"
	OperatorID     string
	OrganizationID string
	CreatedAtUnix  int64
	// MFAPassed indicates the operator completed a strong second-factor
	// challenge (hard token / TOTP). Single factor is insufficient (§70.4).
	MFAPassed bool
}

// MFAResult is the outcome of the management-plane MFA gate.
type MFAResult struct {
	Ok  bool
	Err *Error
}

// RequireMFA evaluates the management-plane isolation + MFA gate. The admin
// operator must be MFA-verified; otherwise the action is refused (§70.4: 单独
// 网络平面 + 强 MFA + 管理工作站 + 双人批准 + 完整审计 + 禁止共享管理员账户).
func RequireMFA(a AdminAction) *MFAResult {
	if a.OperatorID == "" {
		return &MFAResult{Err: ferr(ErrKindMFARequired, "management plane requires an identified operator", "empty operator")}
	}
	if !a.MFAPassed {
		return &MFAResult{Err: ferr(ErrKindMFARequired, "management plane requires strong MFA", "MFA not passed")}
	}
	return &MFAResult{Ok: true}
}

// ApprovalVote is a single approver's vote on a governance action.
type ApprovalVote struct {
	ApproverID     string
	OrganizationID string
	Role           string
	Approved       bool
	VotedAtUnix    int64
}

// GovernanceApprovalPolicy mirrors 00 doc §71.1. It encodes the dual-approval /
// separation-of-duties threshold for management-plane actions.
type GovernanceApprovalPolicy struct {
	PolicyID                     string
	ActionType                   string
	RequiredDomainBitmap         uint64
	MinimumDistinctOrganizations uint16
	MinimumDistinctRoles         uint16
	ProposerCannotApprove        bool
	SameOrganizationMaxVotes     uint16
	NormalThreshold              uint16
	EmergencyThreshold           uint16
	RecoveryThreshold            uint16
	TimelockSeconds              uint64
	EmergencyMaxSingleOrgApprove bool
}

// VoteTally aggregates votes and returns whether the threshold is met.
type VoteTally struct {
	ApprovalCount     int
	DistinctOrgs      int
	DistinctRoles     int
	SameOrgMaxReached bool
	Threshold         uint16
	Met               bool
}

// EvaluateApproval applies the GovernanceApprovalPolicy to a set of votes
// (V-API "双人批准" / dual approval). It is fail-closed:
//   - proposer cannot approve (when configured)
//   - organization cap on votes
//   - must meet the normal threshold of distinct votes and role/org diversity
func EvaluateApproval(policy GovernanceApprovalPolicy, proposerID string, votes []ApprovalVote) (*VoteTally, *Error) {
	approvedOrgCount := map[string]int{}
	approvedRoles := map[string]bool{}
	approvedOrgs := map[string]bool{}
	approvalCount := 0
	maxSameOrg := 0

	for _, v := range votes {
		if !v.Approved {
			continue
		}
		if policy.ProposerCannotApprove && v.ApproverID == proposerID {
			continue // proposer cannot approve (self-approval rejected)
		}
		if v.OrganizationID == "" {
			continue
		}
		approvedOrgCount[v.OrganizationID]++
		approvedOrgs[v.OrganizationID] = true
		if v.Role != "" {
			approvedRoles[v.Role] = true
		}
		approvalCount++
	}
	for _, n := range approvedOrgCount {
		if n > maxSameOrg {
			maxSameOrg = n
		}
	}

	if policy.SameOrganizationMaxVotes > 0 && maxSameOrg > int(policy.SameOrganizationMaxVotes) {
		return &VoteTally{
			ApprovalCount: approvalCount, DistinctOrgs: len(approvedOrgs),
			DistinctRoles: len(approvedRoles), SameOrgMaxReached: true,
			Threshold: policy.NormalThreshold, Met: false,
		}, ferr(ErrKindDualApprovalRequired, "approval requires votes from distinct organizations", "same-org vote cap exceeded")
	}

	met := approvalCount >= int(policy.NormalThreshold) &&
		len(approvedOrgs) >= int(policy.MinimumDistinctOrganizations) &&
		len(approvedRoles) >= int(policy.MinimumDistinctRoles)

	if !met {
		return &VoteTally{
			ApprovalCount: approvalCount, DistinctOrgs: len(approvedOrgs),
			DistinctRoles: len(approvedRoles), Threshold: policy.NormalThreshold, Met: false,
		}, ferr(ErrKindDualApprovalRequired, "management plane action requires dual approval from distinct roles", "threshold not met")
	}

	return &VoteTally{
		ApprovalCount: approvalCount, DistinctOrgs: len(approvedOrgs),
		DistinctRoles: len(approvedRoles), Threshold: policy.NormalThreshold, Met: true,
	}, nil
}

// ManagementPlaneGate is the combined §70.4 gate: an action passes only when the
// operator is MFA-verified AND the required approvals are met. If this gate is
// not passed the action is rejected before execution.
type ManagementPlaneGate struct {
	Policy GovernanceApprovalPolicy
}

// Evaluate runs the full management-plane gate: MFA + dual approval. It returns
// a fail-closed Error when any sub-gate fails.
func (g *ManagementPlaneGate) Evaluate(a AdminAction, votes []ApprovalVote) (bool, *Error) {
	if mfa := RequireMFA(a); !mfa.Ok {
		return false, mfa.Err
	}
	if g.Policy.ActionType != "" && a.ActionType != g.Policy.ActionType {
		return false, ferr(ErrKindDualApprovalRequired, "action type does not match this gate policy", "action type mismatch")
	}
	_, err := EvaluateApproval(g.Policy, a.OperatorID, votes)
	if err != nil {
		return false, err
	}
	return true, nil
}

// TimelockNotElapsed reports whether the configured timelock has been respected
// (the action only becomes executable after timelock_seconds from CreatedAt).
func (g *ManagementPlaneGate) TimelockNotElapsed(a AdminAction, now time.Time) bool {
	if g.Policy.TimelockSeconds == 0 {
		return false // no timelock configured => not an "is locked" condition
	}
	return now.Unix() < a.CreatedAtUnix+int64(g.Policy.TimelockSeconds)
}
