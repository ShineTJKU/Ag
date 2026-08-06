// dispute.go implements data-subject correction / appeal of automated decision
// (preview.md §82.4, 06 V-PRIVACY-COMPLIANCE "纠错和Reversal / 申诉自动决策").
//
// Corrections are applied by APPENDING a Reversal/correction event; the
// original (possibly erroneous) record is NEVER silently deleted. Off-chain
// sensitive mappings may be sealed/deleted, but the on-chain committed history
// and its chronological order are preserved, and a public query returns the
// CORRECTED (current-effective) view. This mirrors how TrustEvent reversals
// work in the trust engine (packages/trust recovery.go).
package taplus

import (
	"fmt"
	"time"
)

// DisputeStatus is the correction / appeal lifecycle.
type DisputeStatus string

const (
	DisputeStatusSubmitted DisputeStatus = "SUBMITTED"
	DisputeStatusReviewing DisputeStatus = "REVIEWING"
	DisputeStatusAccepted  DisputeStatus = "ACCEPTED" // correction applied via Reversal
	DisputeStatusRejected  DisputeStatus = "REJECTED" // appeal denied (with reason)
	DisputeStatusAppealed  DisputeStatus = "APPEALED" // human escalation requested
)

// ReversalKind distinguishes a data-correction from an automated-decision appeal.
type ReversalKind string

const (
	KindCorrection ReversalKind = "CORRECTION" // correct erroneous off-chain material
	KindAppeal     ReversalKind = "APPEAL"     // appeal an automated decision
)

// DisputeCase is a data-subject request to correct data or appeal a decision.
type DisputeCase struct {
	CaseID         string
	SubjectID      string
	Kind           ReversalKind
	References     string // ids of objects being corrected / appealed
	Reason         string
	Status         DisputeStatus
	SubmittedAt    time.Time
	ResolutionNote string
}

// CorrectionJournal is the deterministic ledger of corrections. It keeps the
// full history: every original + correction event is retained, so an auditor
// can replay the sequence. The Current view reflects the last accepted state.
type CorrectionJournal struct {
	cases       map[string]*DisputeCase
	corrections []CorrectionEvent
}

// CorrectionEvent represents an applied correction. The original reference is
// retained alongside the corrected value; nothing is silently deleted.
type CorrectionEvent struct {
	EventID                 string
	CaseID                  string
	Kind                    ReversalKind
	OriginalValueHash       string
	CorrectedValueHash      string
	AppliedAt               time.Time
	ReviewerID              string
	OnChainHistoryPreserved bool // always true in this design; documented for audit clarity
}

// NewCorrectionJournal returns an empty journal.
func NewCorrectionJournal() *CorrectionJournal {
	return &CorrectionJournal{cases: map[string]*DisputeCase{}, corrections: []CorrectionEvent{}}
}

// Submit records a new data-subject correction / appeal request.
func (j *CorrectionJournal) Submit(subjectID string, kind ReversalKind, refs, reason string, at time.Time) (*DisputeCase, error) {
	if subjectID == "" || refs == "" {
		return nil, fmt.Errorf("dispute: subject_id and refs required")
	}
	switch kind {
	case KindCorrection, KindAppeal:
	default:
		return nil, fmt.Errorf("dispute: invalid kind %q", kind)
	}
	c := &DisputeCase{
		CaseID:      HashOfCanonical("dc", subjectID, refs, reason, at.UTC().Format(time.RFC3339)),
		SubjectID:   subjectID,
		Kind:        kind,
		References:  refs,
		Reason:      reason,
		Status:      DisputeStatusSubmitted,
		SubmittedAt: at.UTC(),
	}
	j.cases[c.CaseID] = c
	return c, nil
}

// Review transitions a case to REVIEWING.
func (j *CorrectionJournal) Review(caseID string) error {
	c, ok := j.cases[caseID]
	if !ok {
		return fmt.Errorf("dispute: unknown case %q", caseID)
	}
	c.Status = DisputeStatusReviewing
	return nil
}

// ApplyCorrection performs the correction as a Reversal: original + corrected
// values are both recorded (append-only), the case moves to ACCEPTED, and the
// current-effective view becomes the corrected value.
func (j *CorrectionJournal) ApplyCorrection(caseID, reviewerID string, originalValueHash, correctedValueHash string, at time.Time) (*CorrectionEvent, error) {
	c, ok := j.cases[caseID]
	if !ok {
		return nil, fmt.Errorf("dispute: unknown case %q", caseID)
	}
	if c.Status == DisputeStatusAccepted {
		return nil, fmt.Errorf("dispute: case %s already accepted", caseID)
	}
	if originalValueHash == "" || correctedValueHash == "" {
		return nil, fmt.Errorf("dispute: correction requires original and corrected value hashes")
	}
	ev := CorrectionEvent{
		EventID:                 HashOfCanonical("cor", caseID, originalValueHash, correctedValueHash, at.UTC().Format(time.RFC3339)),
		CaseID:                  caseID,
		Kind:                    c.Kind,
		OriginalValueHash:       originalValueHash,
		CorrectedValueHash:      correctedValueHash,
		AppliedAt:               at.UTC(),
		ReviewerID:              reviewerID,
		OnChainHistoryPreserved: true, // never delete committed history
	}
	j.corrections = append(j.corrections, ev)
	c.Status = DisputeStatusAccepted
	c.ResolutionNote = "corrected via appended Reversal; original hash retained"
	return &ev, nil
}

// Reject records a denial with a reason; the case is terminal REJECTED (the
// subject may still escalate to APPEALED).
func (j *CorrectionJournal) Reject(caseID, reason string) error {
	c, ok := j.cases[caseID]
	if !ok {
		return fmt.Errorf("dispute: unknown case %q", caseID)
	}
	if reason == "" {
		return fmt.Errorf("dispute: rejection requires a reason")
	}
	c.Status = DisputeStatusRejected
	c.ResolutionNote = reason
	return nil
}

// EscalateAppeal promotes a rejected/feedback case to APPEALED (human
// oversight) — the automated-decision appeal path.
func (j *CorrectionJournal) EscalateAppeal(caseID string) error {
	c, ok := j.cases[caseID]
	if !ok {
		return fmt.Errorf("dispute: unknown case %q", caseID)
	}
	if c.Status != DisputeStatusRejected && c.Status != DisputeStatusReviewing {
		return fmt.Errorf("dispute: only a REJECTED or REVIEWING case may be escalated to APPEALED (have %s)", c.Status)
	}
	c.Status = DisputeStatusAppealed
	return nil
}

// CurrentEffectiveValue returns the latest accepted corrected value for a
// references scope, or falls back to the original if no correction has been
// applied. This is the "公开查询返回当前有效状态" view: it reflects the current
// truth while the history (original + Reversal) remains fully auditable.
func (j *CorrectionJournal) CurrentEffectiveValue(references string) (effectiveHash string, corrected bool) {
	if j.correctedCase(references) {
		for i := len(j.corrections) - 1; i >= 0; i-- {
			ev := j.corrections[i]
			c := j.cases[ev.CaseID]
			if c != nil && c.References == references {
				return ev.CorrectedValueHash, true
			}
		}
	}
	return "", false
}

// correctedCase reports whether the references scope has an accepted correction.
func (j *CorrectionJournal) correctedCase(references string) bool {
	for _, c := range j.cases {
		if c.References == references && c.Status == DisputeStatusAccepted {
			return true
		}
	}
	return false
}

// History returns the full append-only correction ledger (original retained).
func (j *CorrectionJournal) History() []CorrectionEvent {
	out := make([]CorrectionEvent, len(j.corrections))
	copy(out, j.corrections)
	return out
}

// Case returns a case by id, or nil.
func (j *CorrectionJournal) Case(caseID string) *DisputeCase {
	if c, ok := j.cases[caseID]; ok {
		cc := *c
		return &cc
	}
	return nil
}
