// snapshot.go implements the V2.9.1 EffectiveAuthoritySnapshot (6.8). Every
// high-value operation must freeze the actual authority state in force, not
// merely record "some public key signed correctly". The snapshot is
// deterministic: the same input, same chain finality and same PolicyEpoch must
// recompute to the same snapshot (6.8), and Verify() lets an auditor
// independently re-derive the snapshot_hash.
//
// Slice A acceptance point 4 (revocation and trust changes truly affect
// authorization) is the core invariant: a revoked capability / frozen domain /
// conflicted control state yields DENY / FREEZE, never ALLOW.
package identityfoundation

import "fmt"

// EffectiveAuthoritySnapshot freezes the authority state used for a
// high-value operation (6.8). It is derived on-demand for high-risk grants,
// leases, permits, allocations, recovery and settlement, not for every cached
// message (6.8 / 9506).
type EffectiveAuthoritySnapshot struct {
	AuthoritySnapshotID    string
	OperationID            string
	KeyRoundID             string
	KeriStateRefHash       string
	GovernanceProjectionRoot string
	AuthorityDerivationRefID string
	AuthorityDerivationPathRoot string
	QualificationRoot      string

	BindingID            string
	BindingEpoch         uint64
	CapabilityEpochID    string
	CapabilityDomain     DomainType

	OperationStateID     string
	OperationIndex       uint64

	PolicyEpoch          uint64
	RestrictionRoot      string
	RevocationSequence   uint64

	AuthorizationContextHash string
	Decision             AuthorityDecision
	DecisionReasonRoot   string

	ValidUntil     uint64
	FinalizedBlock uint64
	SnapshotHash   string
}

// SnapshotInput captures the (already-verified) upstream state the snapshot is
// frozen over. All fields are required for a valid decision.
type SnapshotInput struct {
	KeriValidated            bool // KERI control reference validated & finalized
	ProjectionFinalized      bool // GovernanceProjection FINALIZED & not revoked
	BindingActive            bool // BindingKeySet ACTIVE
	CapabilityActive         bool // DomainCapabilityEpoch ACTIVE (and not revoked/suspended)
	CapabilityDomainActive   bool // DomainGovernanceEpoch ACTIVE (not frozen)
	PolicyActive             bool
	BlockingRestriction      bool // a restriction that blocks this operation
	RevocationAffected       bool // a revocation in the chain affects this subject/op
	StepUpRequired           bool // policy demands step-up for this op/context
}

// Evaluate freezes the effective decision over the given inputs. It is
// fail-closed: any invalid upstream state produces DENY or FREEZE depending on
// whether a revocation/conflict is the cause. The snapshot_hash is set
// deterministically so an independent audit can re-derive it.
func (s *EffectiveAuthoritySnapshot) Evaluate(in SnapshotInput) error {
	if s == nil {
		return fmt.Errorf("identityfoundation: nil snapshot")
	}
	if s.AuthoritySnapshotID == "" || s.OperationID == "" {
		return fmt.Errorf("identityfoundation: snapshot and operation id are required")
	}
	if !in.KeriValidated || !in.ProjectionFinalized || !in.BindingActive {
		s.Decision = DecisionDeny
		s.DecisionReasonRoot = reasonRoot("idp-chain-broken")
		s.SnapshotHash = s.computeHash(nil)
		return nil
	}
	if in.RevocationAffected {
		// slice A: revocation must truly affect authorization -> hard DENY.
		s.Decision = DecisionDeny
		s.DecisionReasonRoot = reasonRoot("revocation-affected")
		s.SnapshotHash = s.computeHash(nil)
		return nil
	}
	if !in.CapabilityActive || !in.CapabilityDomainActive {
		// a frozen domain or non-active capability freezes rather than a plain deny.
		s.Decision = DecisionFreeze
		s.DecisionReasonRoot = reasonRoot("domain-or-capability-not-active")
		s.SnapshotHash = s.computeHash(nil)
		return nil
	}
	if in.BlockingRestriction {
		s.Decision = DecisionDeny
		s.DecisionReasonRoot = reasonRoot("blocking-restriction")
		s.SnapshotHash = s.computeHash(nil)
		return nil
	}
	if !in.PolicyActive {
		s.Decision = DecisionDeny
		s.DecisionReasonRoot = reasonRoot("policy-inactive")
		s.SnapshotHash = s.computeHash(nil)
		return nil
	}
	if in.StepUpRequired {
		s.Decision = DecisionRequireStepUp
		s.DecisionReasonRoot = reasonRoot("step-up-required")
		s.SnapshotHash = s.computeHash(nil)
		return nil
	}
	s.Decision = DecisionAllow
	s.DecisionReasonRoot = s.deriveAllowReason()
	s.SnapshotHash = s.computeHash(nil)
	return nil
}

// computeHash deterministically digests the snapshot payload. `exclude` is for
// Verify(); a nil exclude hashes all decision fields.
func (s *EffectiveAuthoritySnapshot) computeHash(exclude *string) string {
	h := newHasher()
	h.writeString("AEGIS:AUTHORITY:SNAPSHOT:v1")
	h.writeString(s.AuthoritySnapshotID)
	h.writeString(s.OperationID)
	h.writeString(s.KeyRoundID)
	h.writeString(s.KeriStateRefHash)
	h.writeString(s.GovernanceProjectionRoot)
	h.writeString(s.AuthorityDerivationRefID)
	h.writeString(s.AuthorityDerivationPathRoot)
	h.writeString(s.QualificationRoot)
	h.writeString(s.BindingID)
	h.writeU64(s.BindingEpoch)
	h.writeString(s.CapabilityEpochID)
	h.writeString(string(s.CapabilityDomain))
	h.writeString(s.OperationStateID)
	h.writeU64(s.OperationIndex)
	h.writeU64(s.PolicyEpoch)
	h.writeString(s.RestrictionRoot)
	h.writeU64(s.RevocationSequence)
	h.writeString(s.AuthorizationContextHash)
	h.writeString(string(s.Decision))
	h.writeString(s.DecisionReasonRoot)
	h.writeU64(s.ValidUntil)
	h.writeU64(s.FinalizedBlock)
	return "0x" + fmt.Sprintf("%x", h.sum())
}

// Verify independently re-derives the snapshot_hash from the same inputs and
// compares. It fails on any mismatch (audit re-derivation, 6.8).
func (s *EffectiveAuthoritySnapshot) Verify() (bool, error) {
	if s.SnapshotHash == "" {
		return false, fmt.Errorf("identityfoundation: snapshot hash empty")
	}
	got := *s
	got.SnapshotHash = ""
	re := got.computeHash(nil)
	return re == s.SnapshotHash, nil
}

// reasonRoot produces a deterministic content-addressed reason root.
func reasonRoot(tag string) string {
	h := newHasher()
	h.writeString("AEGIS:AUTHORITY:REASON:v1")
	h.writeString(tag)
	return "0x" + fmt.Sprintf("%x", h.sum())
}

func (s *EffectiveAuthoritySnapshot) deriveAllowReason() string {
	h := newHasher()
	h.writeString("AEGIS:AUTHORITY:REASON:v1")
	h.writeString("allow")
	h.writeString(s.AuthorizationContextHash)
	return "0x" + fmt.Sprintf("%x", h.sum())
}

