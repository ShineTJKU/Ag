package trust

import (
	"encoding/hex"
	"fmt"
)

// TrustDecisionSnapshot is the frozen allowness result for one high-risk /
// governed operation. It is computed deterministically from a profile and the
// operation context and, once frozen, can be anchored on-chain (it embeds
// profile_root and snapshot_hash so any auditor can re-verify).
// It mirrors schemas/trust-decision-snapshot.schema.json (decision enum,
// contextual_risk_level, valid_until, finalized_block…).
type TrustDecisionSnapshot struct {
	TrustDecisionID   string // 0x64, stable for (operation, subject, decision)
	OperationID       string // 0x64 originating operation
	SubjectID         string // 0x64 subject whose profile drives the decision
	Decision          Decision
	ContextualRisk    RiskLevel
	ProfileRoot       string // trust_profile_version_root
	RestrictionRoot   string // 0x64 or empty (no restriction)
	RequiredStepUp    string // 0x64 or empty
	ValidUntil        uint64
	FinalizedBlock    uint64
	SnapshotHash      string // 0x64 deterministic snapshot hash
	FreezeSourceEvent string // event id that forced a freeze (if any), 0x64
}

// DecisionInput is the operation context the decision is made for.
type DecisionInput struct {
	OperationID string
	// HighRisk indicates an operation sensitive enough that UNASSESSED or LOW
	// subjects must be restricted; a CRITICAL adverse event freezes it.
	HighRisk bool
	// RequiredTrustForAllow is the minimum TrustLevel required to ALLOW.
	// Default = HIGH (fail-closed: UNASSESSED/LOW are never ALLOWed by default).
	RequiredTrustForAllow TrustLevel
	// RequiredTrustForLimits is the minimum level to ALLOW_WITH_LIMITS.
	// Default = MEDIUM.
	RequiredTrustForLimits TrustLevel
	// ContextualRiskSeed drives the contextual_risk_level (an opaque 0..255
	// calibrated factor). Determinism holds for a fixed seed.
	ContextualRiskSeed uint32
}

// defaultDecisionInput returns safe defaults (fail-closed).
func defaultDecisionInput(in *DecisionInput) {
	if in == nil {
		return
	}
	if in.RequiredTrustForAllow == "" {
		in.RequiredTrustForAllow = TrustLevelHigh
	}
	if in.RequiredTrustForLimits == "" {
		in.RequiredTrustForLimits = TrustLevelMedium
	}
}

// MakeTrustDecision deterministically derives a snapshot from a profile and
// operation context.
//
// Enforcement semantics (06 V-TRUST):
//   - cold start / UNASSESSED subject  => never ALLOW (UNASSESSED 受限)
//   - REVOKED restriction              => DENY, cannot be overridden by any
//     profile level (高信誉不能覆盖 REVOKED)
//   - high-risk + adverse saturation   => FREEZE (关键事件临时冻结)
//   - profile below required level     => ALLOW_WITH_LIMITS / REQUIRE_STEP_UP
//   - recovery needs Remediation       => see recovery.go
func MakeTrustDecision(profile *UnifiedTrustProfile, in DecisionInput, now uint64) (*TrustDecisionSnapshot, error) {
	defaultDecisionInput(&in)
	if profile == nil {
		return nil, fmt.Errorf("trust: profile required")
	}
	if profile.Aggregate == nil {
		return nil, fmt.Errorf("trust: profile aggregate missing")
	}

	var decision Decision
	switch profile.Restriction {
	case RestrictionRevoked:
		// Terminal state: a REVOKED subject is DENIED regardless of any
		// positive reputation the profile may still carry (V-TRUST
		// "高信誉不能覆盖REVOKED").
		decision = DecisionDeny
	case RestrictionRestricted:
		// Restricted subjects may never be ALLOWed directly; at most they get a
		// step-up gate when the operation itself is not high-risk.
		decision = DecisionRequireStepUp
	case RestrictionProbation:
		decision = DecisionAllowWithLimits
	default:
		decision = classifyDecision(profile, in)
	}

	// High-risk + adverse saturation => FREEZE, even for otherwise-high-profile
	// subjects (critical event temporary freeze). This is the only override of
	// a would-be ALLOW by a high-reputation subject.
	if in.HighRisk && hasCriticalAdverse(profile) {
		decision = DecisionFreeze
	}

	// UNASSESSED (cold start) is never unconditionally ALLOWed.
	if profile.Level == TrustLevelUnassessed {
		if decision == DecisionAllow {
			decision = DecisionAllowWithLimits
		}
	}

	snapshot := &TrustDecisionSnapshot{
		TrustDecisionID:   decisionID(in.OperationID, profile.TrustSubjectID),
		OperationID:       in.OperationID,
		SubjectID:         profile.TrustSubjectID,
		Decision:          decision,
		ContextualRisk:    RiskLevel(in.ContextualRiskSeed % 256),
		ProfileRoot:       profile.ProfileRoot,
		ValidUntil:        now + 3600,
		FreezeSourceEvent: freezeSourceID(profile, in),
	}
	if err := snapshot.finish(); err != nil {
		return nil, err
	}
	return snapshot, nil
}

// decisionID is a stable 32-byte hex id for (operation, subject). It does NOT
// depend on decision-time so a re-derivation of the same operation yields the
// same id (determinism under recompute).
func decisionID(opID, subject string) string {
	h := newHasher()
	h.writeString(opID)
	h.writeString(subject)
	return "0x" + hex.EncodeToString(h.sum())
}

// classifyDecision is the pure decision matrix for a non-restricted profile.
func classifyDecision(profile *UnifiedTrustProfile, in DecisionInput) Decision {
	allowAt := in.RequiredTrustForAllow
	if levelAtLeast(profile.Level, allowAt) {
		return DecisionAllow
	}
	// Below the allow threshold.
	limitsAt := in.RequiredTrustForLimits
	if limitsAt == "" {
		limitsAt = TrustLevelMedium
	}
	if levelAtLeast(profile.Level, limitsAt) {
		return DecisionAllowWithLimits
	}
	// Too low: require step-up or multi-domain approval depending on risk.
	if in.HighRisk {
		return DecisionRequireMultiDomain
	}
	return DecisionRequireStepUp
}

// levelAtLeast reports whether l meets or exceeds the required level.
func levelAtLeast(l, req TrustLevel) bool {
	return levelRank(l) >= levelRank(req)
}

func levelRank(l TrustLevel) int {
	switch l {
	case TrustLevelHigh:
		return 3
	case TrustLevelMedium:
		return 2
	case TrustLevelLow:
		return 1
	default: // UNASSESSED
		return 0
	}
}

// hasCriticalAdverse returns true if the aggregate has saturated adverse
// exposure (drives FREEZE for high-risk operations).
func hasCriticalAdverse(profile *UnifiedTrustProfile) bool {
	return profile.Aggregate.AdverseExposure >= thresholdMediumAdverseExposure
}

// freezeSourceID returns a non-empty marker when a freeze is being forced, else
// "" (so an auditor can see the freeze provenance in the snapshot).
func freezeSourceID(profile *UnifiedTrustProfile, in DecisionInput) string {
	if !hasCriticalAdverse(profile) {
		return ""
	}
	h := newHasher()
	h.writeString(profile.TrustSubjectID)
	h.writeString(in.OperationID)
	h.writeString("FREEZE")
	return "0x" + hex.EncodeToString(h.sum())
}

// finish computes the deterministic snapshot hash over all identity+decision
// fields (pure function => reproducible). The hash does not include profile or
// restriction roots in a way that would make it non-recomputable; it binds the
// decision outcome to the input identifiers.
func (s *TrustDecisionSnapshot) finish() error {
	if s.TrustDecisionID == "" {
		return fmt.Errorf("trust: decision id required")
	}
	if !validDecision(s.Decision) {
		return fmt.Errorf("trust: invalid decision %q", s.Decision)
	}
	h := newHasher()
	h.writeString(s.TrustDecisionID)
	h.writeString(s.OperationID)
	h.writeString(s.SubjectID)
	h.writeString(string(s.Decision))
	h.writeU64(uint64(s.ContextualRisk))
	h.writeString(s.ProfileRoot)
	h.writeString(s.RestrictionRoot)
	h.writeString(s.RequiredStepUp)
	h.writeU64(s.FinalizedBlock)
	h.writeString(s.FreezeSourceEvent)
	s.SnapshotHash = "0x" + hex.EncodeToString(h.sum())
	return nil
}

// Verify trusts that a stored snapshot hash matches a deterministic recompute
// of its inputs (independent re-derivation by an auditor).
func (s *TrustDecisionSnapshot) Verify() (bool, error) {
	if s.SnapshotHash == "" {
		return false, fmt.Errorf("trust: snapshot hash empty")
	}
	got := *s
	got.SnapshotHash = ""
	if err := got.finish(); err != nil {
		return false, err
	}
	return got.SnapshotHash == s.SnapshotHash, nil
}
