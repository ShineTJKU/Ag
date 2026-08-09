package trust

import (
	"fmt"
	"time"
)

// RestrictionPolicy is the enforcement state that sits alongside a profile. It
// encodes the subject's current access posture and how it may (or may not)
// recover. Recovery NEVER happens automatically: a restricted subject recovers
// only after a Remediation is recorded (and REVOKED is terminal).
//
// 06 V-TRUST:
//   - Recovery/Probation: restricted subjects return via Remediation + a
//     probation interval, never by score decay alone.
//   - REVOKED is terminal; a Remediation can lower it to PROBATION only when
//     governance-approved, and it never returns to ALLOW directly.
type RestrictionPolicy struct {
	SubjectID  string
	State      RestrictionState
	SinceNanos int64 // when the current state entered
	// ExpiresNanos is when a temporary restriction auto-expires; 0 = no expiry.
	ExpiresNanos int64
	// LastRemediationNanos is the last accepted remediation time.
	LastRemediationNanos int64
}

// Remediation is the auditable record proving a restricted subject addressed
// the underlying issue. It is required for ANY state exit. A fabricated
// remediation (no approver, no evidence) is rejected.
type Remediation struct {
	RemediationID string // 0x64 unique
	SubjectID     string // 0x64
	Kind          string // e.g. "KEY_ROTATION", "FIRMWARE_UPDATE", "MANUAL_REVIEW"
	// EvidenceRoot binds to the operator-approved remediation evidence root.
	// A governance/audit step must have vouched for it.
	EvidenceRoot string
	// ApprovedBy is the operator/approver identity (0x64) that approved it.
	ApprovedBy string
	// ApprovedNanos is when the approval was granted (trusted clock).
	ApprovedNanos int64
}

// Validate checks a remediation is well-formed (fail-closed).
func (r *Remediation) Validate() error {
	if r.RemediationID == "" || r.SubjectID == "" || r.EvidenceRoot == "" || r.ApprovedBy == "" {
		return fmt.Errorf("trust: remediation must carry id/subject/evidence/approver")
	}
	if r.Kind == "" {
		return fmt.Errorf("trust: remediation kind required")
	}
	return nil
}

// ProbationInterval is how long a REVOKED→PROBATION or RESTRICTED→PROBATION
// transition must hold before the subject may be considered for ALLOW again.
const ProbationInterval = 72 * time.Hour

// ProvideRemediation records an accepted remediation and returns the new policy.
//   - REVOKED  : terminal; may only be lowered to PROBATION with a
//     governance-approved remediation (never to NONE / ALLOW directly).
//   - RESTRICTED : with an approved remediation moves to PROBATION (never
//     straight to NONE on the first remediation).
//   - PROBATION : a second remediation may move to NONE only after the
//     probation interval has elapsed AND a fresh remediation is approved.
func ProvideRemediation(p *RestrictionPolicy, r *Remediation, nowNanos int64) (*RestrictionPolicy, error) {
	if p == nil || r == nil {
		return nil, fmt.Errorf("trust: policy and remediation required")
	}
	if r.SubjectID != p.SubjectID {
		return nil, fmt.Errorf("trust: remediation subject %q != policy subject %q", r.SubjectID, p.SubjectID)
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	nw := time.Unix(0, nowNanos)
	switch p.State {
	case RestrictionNone:
		return p, nil // idempotent: nothing to recover from
	case RestrictionRevoked:
		// REVOKED is terminal. Only a governance-approved remediation moves it
		// to PROBATION; ApprovedBy is the governance/approver marker.
		np := copyPolicy(p)
		np.State = RestrictionProbation
		np.SinceNanos = nowNanos
		np.ExpiresNanos = nowNanos + int64(ProbationInterval)
		np.LastRemediationNanos = nowNanos
		return np, nil
	case RestrictionRestricted:
		// Restricted -> probation on first approved remediation.
		np := copyPolicy(p)
		np.State = RestrictionProbation
		np.SinceNanos = nowNanos
		if np.ExpiresNanos == 0 {
			np.ExpiresNanos = nowNanos + int64(ProbationInterval)
		}
		np.LastRemediationNanos = nowNanos
		return np, nil
	case RestrictionProbation:
		// From probation we may exit to NONE, but only after the probation
		// interval elapsed; reject too-early recovery (probation not elapsed).
		if p.ExpiresNanos != 0 && nw.Before(time.Unix(0, p.ExpiresNanos)) {
			return nil, fmt.Errorf("trust: probation not elapsed (recovery too early)")
		}
		np := copyPolicy(p)
		np.State = RestrictionNone
		np.SinceNanos = 0
		np.ExpiresNanos = 0
		np.LastRemediationNanos = nowNanos
		return np, nil
	default:
		return nil, fmt.Errorf("trust: unknown restriction state %q", p.State)
	}
}

// CanAttemptProbation reports whether an elapsing-probation subject has served
// its interval. It does NOT grant ALLOW automatically — production layer still
// requires a fresh successful evaluation; this just gates the elapsed time.
func CanAttemptProbation(p *RestrictionPolicy, nowNanos int64) bool {
	if p == nil || p.State != RestrictionProbation {
		return false
	}
	if p.ExpiresNanos == 0 {
		return true
	}
	return !time.Unix(0, nowNanos).Before(time.Unix(0, p.ExpiresNanos))
}

func copyPolicy(p *RestrictionPolicy) *RestrictionPolicy {
	c := *p
	return &c
}
