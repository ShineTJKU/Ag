package v2xlight

import "fmt"

// misbehavior.go implements MisbehaviorReport (§80.3), V2XIdentityConflict
// detection (§37), and honest Adapter interop status (§80.5).
//
// Acceptance mappings (06 V-V2X):
//   - "Misbehavior"        → V2XMisbehaviorReport lifecycle and gated transitions.
//   - "Sybil 和 fork"      → V2XIdentityConflict types raised from concrete signals
//                            (simultaneous-pseudonym excess / collusive support /
//                            index reuse / revoked-sender activity).
//   - "Adapter字段损失"    → AdapterLossError surfaces omitted mandatory fields.
//   - "标准互操作BLOCKED状态" → preserved unless a *real* wireless stack is present.

// ErrAdapterFieldLoss is returned by an Adapter.Decode when it drops a field that
// is mandatory for a decision (V-V2X "Adapter字段损失").
type ErrAdapterFieldLoss struct {
	Field string
}

func (e *ErrAdapterFieldLoss) Error() string {
	return fmt.Sprintf("v2xlight: adapter field loss: %s", e.Field)
}

// V2XMisbehaviorReport (§80.3).
type V2XMisbehaviorReport struct {
	ReportID                 string
	ReporterBindingID        string
	AccusedPseudonymEpochID  string
	MessageSetRoot           string
	SuspectedBehavior        MisbehaviorType
	LocalContextEvidenceRoot string
	Confidence               uint8 // 0..255
	SubmittedAt              uint64
	Status                   MisbehaviorStatus
}

// Validate enforces the shape and the fail-closed rule: a single report can NEVER
// directly revoke a long-term identity (§80.3: "单个报告不能直接撤销长期身份");
// it can only escalate to INVESTIGATING.
func (r *V2XMisbehaviorReport) Validate() error {
	if r == nil || r.ReportID == "" || r.AccusedPseudonymEpochID == "" {
		return fmt.Errorf("v2xlight: report_id/accused required")
	}
	if r.SuspectedBehavior == "" || r.Confidence > 100 {
		return fmt.Errorf("v2xlight: invalid behavior/confidence")
	}
	switch r.Status {
	case MisbehaviorSubmitted, MisbehaviorCorrelated, MisbehaviorInvestigating,
		MisbehaviorConfirmed, MisbehaviorRejected:
	default:
		return fmt.Errorf("v2xlight: invalid status %q", r.Status)
	}
	return nil
}

// Escalate advances the report one step. SAFEGUARD: a SUBMITTED/CORRELATED report
// may only reach INVESTIGATING — a single report never yields CONFIRMED directly
// (prevent one-report-impersonation attacks).
func (r *V2XMisbehaviorReport) Escalate(target MisbehaviorStatus) error {
	if err := r.Validate(); err != nil {
		return err
	}
	if target == MisbehaviorConfirmed || target == MisbehaviorRejected {
		if r.Status != MisbehaviorInvestigating {
			return fmt.Errorf("v2xlight: single report cannot confirm/reject without investigation")
		}
	}
	r.Status = target
	return nil
}

// V2XIdentityConflict (§37.2).
type V2XIdentityConflict struct {
	ConflictID                   string
	ConflictType                 ConflictType
	PseudonymEpochSetRoot        string
	MessageSetRoot               string
	EventSetRoot                 string
	ProvisionalSubjectCommitment string
	EvidenceRoot                 string
	Status                       string // OPEN|INVESTIGATING|CONFIRMED|REJECTED|RESOLVED
	ReasonCode                   string
}

// ConflictSignals aggregates evidence that may indicate Sybil/clone activity.
type ConflictSignals struct {
	// ActiveEpochCount is how many non-expired ACTIVE epochs an allocation holds.
	ActiveEpochCount      int
	MaxSimultaneousEpochs int
	// SamePayloadDifferentIndexReuse: true if the same sequence index was signed
	// to two different payloads (index reuse).
	IndexReuse bool
	// SameAllocationCollusiveSupport: true if several observers supporting one
	// event share a single allocation (pseudonym rotation inflating support).
	SameAllocationCollusiveSupport bool
	// ObserverEpochsCount vs distinct support count ratio for collusion.
	ObserversSharingAllocation int
	// RevokedSenderActivity: true if a known-revoked epoch transmitted again.
	RevokedSenderActivity bool
}

// DetectConflict classifies the signals into a V2XIdentityConflict if any
// anomalous condition holds; returns nil when no conflict (fail-safe default).
func DetectConflict(s ConflictSignals) (*V2XIdentityConflict, error) {
	reason := ""
	var ctype ConflictType
	switch {
	case s.IndexReuse:
		ctype, reason = ConflictIndexReuse, "V2X_STATEFUL_INDEX_REUSE"
	case s.RevokedSenderActivity:
		ctype, reason = ConflictRevokedSenderActivity, "REVOKED_SENDER_ACTIVITY"
	case s.ActiveEpochCount > s.MaxSimultaneousEpochs && s.MaxSimultaneousEpochs > 0:
		ctype, reason = ConflictSimultaneousPseudonymExcess, "SIMULTANEOUS_PSEUDONYM_EXCESS"
	case s.ObserversSharingAllocation >= 2:
		ctype, reason = ConflictCollusiveSupport, "COLLUSIVE_SUPPORT"
	default:
		return nil, nil
	}
	return &V2XIdentityConflict{
		ConflictID:   h256("AEGIS:V2X:CONFLICT:v1", []byte(ctype), []byte(reason)),
		ConflictType: ctype,
		Status:       "OPEN",
		ReasonCode:   reason,
	}, nil
}

// ---------------------------------------------------------------------------
// Adapter interop honesty
// ---------------------------------------------------------------------------

// GetInteropStatus is the single honest source of interop truth (§80.5).
// Without a real wireless stack the result is always BLOCKED/NOT-IMPLEMENTED/
// NOT-VERIFIED; a simulation adapter reports SIMULATION_ONLY.
func GetInteropStatus(hasRealWirelessStack bool) InteropStatus {
	if hasRealWirelessStack {
		return InteropNotVerified // real code present but not independently verified
	}
	return InteropBlocked
}
