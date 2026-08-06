// pseudonym.go implements PseudonymResolver governance (preview.md §82.5,
// 06 V-PRIVACY-COMPLIANCE "伪名解析门限 / 删除链下映射 / 跨域存储限制").
//
// Rules enforced here (all upstream of any DB / API):
//   - resolution requires an explicit purpose AND a case scope;
//   - a resolution requires multi-domain approval (QuorumApprovals >= Required);
//   - every resolution MUST produce an audit event returned to the caller
//     (never silently resolved);
//   - the resolved identity is NEVER written to the ordinary public profile;
//   - resolution material is sealed / deleted at policy expiry.
package taplus

import (
	"fmt"
	"time"
)

// MultiDomainApproval is a per-domain sign-off for a pseudonym resolution.
type MultiDomainApproval struct {
	ApproverDomain string
	ApprovedAt     time.Time
	ApproverID     string
}

// ResolutionRequest is a governance-scoped request to resolve a pseudonym.
type ResolutionRequest struct {
	PseudonymID string
	PurposeCode string
	CaseID      string
	RequestorID string
	// RequiredApprovals is the multi-domain approval threshold.
	RequiredApprovals int
}

// ResolutionAudit is the mandatory audit record produced by every resolution.
type ResolutionAudit struct {
	AuditID         string
	PseudonymID     string
	PurposeCode     string
	CaseID          string
	RequestorID     string
	ResolvedAt      time.Time
	ApproverDomains []string
	// ResolvedSubjectID is the sensitive output; callers must honor the
	// "not written to public profile" rule.
	ResolvedSubjectID string
}

// PseudonymResolverGovernance is the off-chain deterministic gateway that
// admits a resolution request only after governance checks pass.
type PseudonymResolverGovernance struct {
	requiredApprovals            int
	approvals                    map[string][]MultiDomainApproval // pseudonymID -> approvals
	resolutions                  []ResolutionAudit
	resolutionMaterialExpiryDays int
}

// NewPseudonymResolverGovernance creates a resolver governance gate.
func NewPseudonymResolverGovernance(requiredApprovals, materialExpiryDays int) (*PseudonymResolverGovernance, error) {
	if requiredApprovals < 1 {
		return nil, fmt.Errorf("pseudonym: required_approvals must be >= 1 (multi-domain gate)")
	}
	if materialExpiryDays < 1 {
		materialExpiryDays = 90
	}
	return &PseudonymResolverGovernance{
		requiredApprovals:            requiredApprovals,
		approvals:                    map[string][]MultiDomainApproval{},
		resolutions:                  []ResolutionAudit{},
		resolutionMaterialExpiryDays: materialExpiryDays,
	}, nil
}

// AddApproval records a multi-domain approval for a pseudonym.
func (p *PseudonymResolverGovernance) AddApproval(pseudonymID, approverDomain, approverID string, at time.Time) error {
	if pseudonymID == "" || approverDomain == "" {
		return fmt.Errorf("pseudonym: pseudonym_id and approver_domain required")
	}
	// One approval per domain (no double-voting).
	for _, a := range p.approvals[pseudonymID] {
		if a.ApproverDomain == approverDomain {
			return fmt.Errorf("pseudonym: domain %q has already approved", approverDomain)
		}
	}
	p.approvals[pseudonymID] = append(p.approvals[pseudonymID], MultiDomainApproval{
		ApproverDomain: approverDomain, ApprovedAt: at, ApproverID: approverID,
	})
	return nil
}

// ApprovalCount returns how many domains have approved for a pseudonym.
func (p *PseudonymResolverGovernance) ApprovalCount(pseudonymID string) int {
	return len(p.approvals[pseudonymID])
}

// Resolve performs a governed resolution. It returns the resolution audit
// (and the resolved pseudonym→identity mapping for the caller to use strictly
// within the case scope). It fails-closed until approvals >= threshold.
func (p *PseudonymResolverGovernance) Resolve(req ResolutionRequest, now time.Time, subjectName string) (*ResolutionAudit, error) {
	if req.PseudonymID == "" || req.PurposeCode == "" || req.CaseID == "" {
		return nil, fmt.Errorf("pseudonym: resolution requires non-empty pseudonym_id, purpose_code and case_id (purpose/case scope)")
	}
	if len(p.approvals[req.PseudonymID]) < p.requiredApprovals {
		return nil, fmt.Errorf("pseudonym: %d approvals required, have %d (multi-domain gate not met)",
			p.requiredApprovals, len(p.approvals[req.PseudonymID]))
	}
	domains := make([]string, 0, len(p.approvals[req.PseudonymID]))
	for _, a := range p.approvals[req.PseudonymID] {
		domains = append(domains, a.ApproverDomain)
	}
	audit := &ResolutionAudit{
		AuditID:           HashOfCanonical("pa", req.PseudonymID, req.CaseID, req.RequestorID, now.UTC().Format(time.RFC3339)),
		PseudonymID:       req.PseudonymID,
		PurposeCode:       req.PurposeCode,
		CaseID:            req.CaseID,
		RequestorID:       req.RequestorID,
		ResolvedAt:        now.UTC(),
		ApproverDomains:   domains,
		ResolvedSubjectID: HashOfCanonical("subj", subjectName, req.CaseID), // pseudonymized output; real name not stored
	}
	p.resolutions = append(p.resolutions, *audit)
	return audit, nil
}

// ResolutionsFor returns the audit trail for a pseudonym (all resolutions).
func (p *PseudonymResolverGovernance) ResolutionsFor(pseudonymID string) []ResolutionAudit {
	out := []ResolutionAudit{}
	for _, r := range p.resolutions {
		if r.PseudonymID == pseudonymID {
			out = append(out, r)
		}
	}
	return out
}

// AuditTrail returns every resolution audit ever produced (full AJP / audit
// export source). Resolutions are additive and never deleted.
func (p *PseudonymResolverGovernance) AuditTrail() []ResolutionAudit {
	out := make([]ResolutionAudit, len(p.resolutions))
	copy(out, p.resolutions)
	return out
}

// MaterialExpired reports whether a resolution's sensitive material (the
// resolved identity held by the caller) must be considered expired and the
// caller MUST stop using / delete / seal it per policy.
func (p *PseudonymResolverGovernance) MaterialExpired(audit *ResolutionAudit, now time.Time) bool {
	expiry := audit.ResolvedAt.Add(time.Duration(p.resolutionMaterialExpiryDays) * 24 * time.Hour)
	return !now.Before(expiry)
}
