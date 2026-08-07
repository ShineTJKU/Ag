// recovery.go implements the V2.9.1 TrustRecoveryCase (9.15). Recovery is a
// guarded, evidence-gated workflow: a subject that suffered a revocation / key
// leak must rotate keys / replace binding, submit remediation evidence, serve a
// restricted Probation, and only then be restored. An administrator directly
// clicking "restore" is forbidden (9.15); the state machine below only reaches
// RESTORED through the prescribed Remediation -> EvidenceReview -> Probation ->
// RESTORED path (63.1 #18, TG-11). The terminal state RESTORED is reached only
// when remediation evidence is present and the probation period has elapsed.
package legitimacy

import "fmt"

// TrustRecoveryCase is the 9.15 recovery case state machine.
type TrustRecoveryCase struct {
    RecoveryCaseID   string
    TrustSubjectID   string
    TriggeringEventRoot string

    RequiredRemediationRoot string // required_remediation_root
    RemediationEvidenceRoot string // remediation_evidence_root
    ProbationRestrictionRoot string // probation_restriction_root

    OpenedAt      uint64
    ProbationUntil uint64

    Status       RecoveryStatus
    ReviewerDomainRoot string
    DecisionRoot string
}

// Next advances the recovery case by one governed transition. It enforces the
// 9.15 path: a case may only move OPEN -> REMEDIATION_PENDING -> EVIDENCE_REVIEW
// -> PROBATION -> RESTORED, and RESTORED requires remediation evidence AND the
// probation window elapsed. Any attempt to jump straight to RESTORED without
// evidence or without probation ("admin clicks restore") returns an error.
func (c *TrustRecoveryCase) Next(now uint64) error {
    if c == nil {
        return fmt.Errorf("legitimacy: nil recovery case")
    }
    switch c.Status {
    case RecOpen:
        c.Status = RecRemediationPending
        return nil
    case RecRemediationPending:
        if c.RemediationEvidenceRoot == "" {
            return fmt.Errorf("legitimacy: remediation evidence required before review (9.15)")
        }
        c.Status = RecEvidenceReview
        return nil
    case RecEvidenceReview:
        if c.RemediationEvidenceRoot == "" {
            return fmt.Errorf("legitimacy: remediation evidence required to grant probation (9.15)")
        }
        c.Status = RecProbation
        return nil
    case RecProbation:
        if c.RemediationEvidenceRoot == "" {
            return fmt.Errorf("legitimacy: remediation evidence required to restore (9.15)")
        }
        if c.ProbationUntil == 0 || now < c.ProbationUntil {
            return fmt.Errorf("legitimacy: probation period not elapsed (9.15)")
        }
        c.Status = RecRestored
        return nil
    case RecRestored, RecRejected, RecClosed:
        return fmt.Errorf("legitimacy: terminal recovery state %s", c.Status)
    default:
        return fmt.Errorf("legitimacy: unknown recovery status %q", c.Status)
    }
}

// Restored reports the terminal favorable outcome.
func (c *TrustRecoveryCase) Restored() bool { return c != nil && c.Status == RecRestored }

// OpenReportedRemediation registers submission of remediation evidence while
// still at OPEN/REMEDIATION_PENDING, so the case may proceed to evidence review
// (an audit must see that evidence, not a bare admin action).
func (c *TrustRecoveryCase) SubmitRemediationEvidence(evidenceRoot string) error {
    if c == nil {
        return fmt.Errorf("legitimacy: nil recovery case")
    }
    if evidenceRoot == "" {
        return fmt.Errorf("legitimacy: empty remediation evidence root")
    }
    c.RemediationEvidenceRoot = evidenceRoot
    return nil
}
