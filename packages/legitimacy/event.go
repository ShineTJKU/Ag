// event.go implements the V2.9.1 TrustEvent (9.7). A TrustEvent is the input
// that may change a UnifiedTrustProfile version. Its lifecycle enforces the
// trust-governance invariants:
//   - PROVISIONAL events may only trigger a temporary tightening (9.7, 63.1 #8);
//   - only FINALIZED events may form a new permanent profile version (9.7, #7);
//   - reversal is modelled by appending a REVERSED event, never by deleting
//     history (9.7, 63.1 #9 / #19 / TG-05);
//   - an event always references evidence / settlement / dispute / governance
//     provenance (TG-04).
//
// Settlement (normal) and a CRITICAL Binding Conflict are the Slice B concrete
// event scenarios: the former is a positive SETTLEMENT_RESULT, the latter a
// CRITICAL BINDING_INCIDENT that must tighten immediately.
package legitimacy

import "fmt"

// TrustEventSource references the provenance chain required by TG-04.
type TrustEventSource struct {
    SourceOperationID  string // source_operation_id
    SourceSettlementID string // source_settlement_id
    SourceDisputeID    string // source_dispute_id
}

// TrustEvent is a 9.7 trust event.
type TrustEvent struct {
    TrustEventID string
    TrustSubjectID string

    RelatedSubjectRoot   string // related_subject_root
    RelationshipScopeHash string // relationship_scope_hash

    EventType TrustEventType

    Source TrustEventSource

    Severity  EventSeverity
    Confidence ConfidenceLevel
    ImpactDimensionBitmap uint64
    ImpactPolicyCode  uint32

    EvidenceRoot string

    OccurredAt   uint64
    EffectiveBlock uint64

    Status   EventStatus
    IssuerDomainID string
    ApprovalRoot   string

    // Uniqueness / ordering (69.2/69.4). transaction_index and log_index are
    // the chain coordinates used to break ties under a single effective_block.
    TransactionIndex uint64
    LogIndex         uint64
}

// Negative reports whether this event type is an adverse/negative event. A
// negative CRITICAL event must tighten immediately (Slice B / 63.1 #8).
func (e *TrustEvent) Negative() bool {
    switch e.EventType {
    case EvtIdentityConflict, EvtBindingIncident, EvtKeyIncident,
         EvtRevocationViolation, EvtEvidenceFailure:
        return true
    default:
        return false
    }
}

// Provisional reports whether this event is only a provisional (temporary)
// tightening signal and may never alone form a permanent profile version.
func (e *TrustEvent) Provisional() bool { return e.Status == EvtProvisional }

// Finalized reports whether the event may form a new permanent profile version.
func (e *TrustEvent) Finalized() bool { return e.Status == EvtFinalized }

// Reversed reports whether the event has been reversed (appended, not deleted).
func (e *TrustEvent) Reversed() bool { return e.Status == EvtReversed }

// CriticalIncident reports a CRITICAL negative incident (e.g. Slice B Binding
// Conflict), which tightens immediately.
func (e *TrustEvent) CriticalIncident() bool {
    return e.Negative() && e.Severity == SevCritical
}

// Validate enforces the event fixtures (TG-04 provenance, non-empty identity).
func (e *TrustEvent) Validate() error {
    if e == nil {
        return fmt.Errorf("legitimacy: nil trust event")
    }
    if e.TrustEventID == "" || e.TrustSubjectID == "" {
        return fmt.Errorf("legitimacy: trust event id and subject id are required")
    }
    if e.EvidenceRoot == "" && e.Source.SourceSettlementID == "" &&
        e.Source.SourceDisputeID == "" && e.EventType != EvtGovernanceAction &&
        e.EventType != EvtRegulatoryAssertion {
        return fmt.Errorf("legitimacy: trust event must reference evidence or settlement/dispute provenance (TG-04)")
    }
    return nil
}
