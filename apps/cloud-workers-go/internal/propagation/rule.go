// Package propagation implements RM2-10 Bounded Cross-Domain Propagation
// (tasks/active/RM2-10-PROPAGATION.md; 开发授权=YES; decision L =
// RM2_P2_SEQUENCING_FULL_CLOSURE §7).
//
// The engine consumes an upstream governance event (a control fork, a device
// compromise, or malicious V2X behaviour), expands it against the authoritative
// bounded propagation matrix (risk_propagation_rules, up93), and GENERATES a
// TransitionRequirement per matching rule. RTM R702 / RM2-D2 §75: the engine
// only GENERATES requirements — it NEVER directly UPDATEs authoritative
// OTA/DK/V2X domain state. The actual FREEZE / LOWER_TRUST is delegated to the
// existing 06B transition executor (internal/transitionexec), which owns the
// CAS/idempotent transition into domain_capability_epochs / v2x_reputation.
//
// This package is EXPLICITLY BOUNDED. The matrix encodes exactly:
//
//	Gateway CONTROL_FORK     -> OTA FREEZE / DK FREEZE / V2X FREEZE
//	DK     DEVICE_COMPROMISE -> DK FREEZE                                    (only DK)
//	V2X    V2X_MALICIOUS     -> V2X LOWER_TRUST                              (only V2X)
//
// Because Expand matches rules only for the event's source domain, unrelated
// domains produce NO requirement and NO executor call — bounded risk
// propagation, never a universal reputation score.
package propagation

// Domains.
const (
	DomainGateway = "GATEWAY"
	DomainDK      = "DK"
	DomainV2X     = "V2X"
	DomainOTA     = "OTA"
)

// Source event types (the governance events consumed as propagation inputs).
const (
	EventControlFork      = "CONTROL_FORK"      // GATEWAY KERI/checkpoint fork
	EventDeviceCompromise = "DEVICE_COMPROMISE" // DK device compromise
	EventV2XMalicious     = "V2X_MALICIOUS"     // malicious (but signature-valid) V2X sender
)

// Effect is a bounded propagation target effect.
type Effect string

const (
	EffectFreeze     Effect = "FREEZE"      // freeze NEW authorization (capability epoch -> FROZEN)
	EffectLowerTrust Effect = "LOWER_TRUST" // lower an entity's trust
	EffectNone       Effect = "NONE"        // declared no-op rule
)

// Transition types surfaced on the generated requirement (mirror
// evidencev29.StateTransitionRequirement RequirementType values).
const (
	TransitionFreezeDomain = "FREEZE_DOMAIN"
	TransitionLowerTrust   = "LOWER_TRUST"
)

// Rule is one row of the authoritative bounded propagation matrix
// (risk_propagation_rules, up93).
type Rule struct {
	RuleID          string
	SourceDomain    string
	SourceEventType string
	TargetDomain    string
	TargetEffect    Effect
	ScopeSelector   string
}

// PropagationEvent is an upstream governance event the engine consumes. EventID
// is the deterministic idempotency identity: re-feeding the same event must not
// re-apply (repeat -> ALREADY_APPLIED).
type PropagationEvent struct {
	EventID         string
	SourceDomain    string
	SourceEventType string
	// AffectedObjectID is the offending subject (gateway, device or malicious V2X
	// identity) that the bounded transition acts on.
	AffectedObjectID string
	PolicyVersion    uint64
}

// RequirementResult is the bounded outcome of one matrix rule for one event.
// Status is one of "GENERATED", "ALREADY_APPLIED", "NO_OP".
type RequirementResult struct {
	TargetDomain   string
	Effect         Effect
	RequirementID  string
	TransitionType string
	Status         string
}
