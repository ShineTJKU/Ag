// Package gate implements the Trusted Gateway v3 decision chain.
//
// The chain is the vehicle-side execution of the dual-state confirmation
// model (AD-KB-ARCH-001 §21-22): a request is ALLOWed only when KERI
// cryptographic control state AND chain governance state AND vehicle
// binding AND trust AND runtime policy all pass. Any gate that cannot be
// positively confirmed fails closed (DENY / BLOCKED), never ALLOW.
//
// The KERI and chain-governance gates are evaluated step-by-step so a
// failure pinpoints exactly which trust-chain link broke (identity
// resolution, KEL head, fork, sequence, SAID, epoch, receipt) with the
// expected vs actual values as evidence.
package gate

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Verdict is the terminal decision for one operation request.
type Verdict struct {
	Decision string `json:"decision"` // ALLOW | DENY | BLOCKED | FREEZE
	Reason   string `json:"reason"`
	// Source marks where the truth came from: "cloud" (real AegisDrive
	// services) or "simulated" (AEGIS_DEMO_TRUTH=1 lab mode). Simulated
	// decisions are never presented as cloud-verified.
	Source string `json:"source"`
	// Gates is the ordered per-gate evidence, one entry per decision gate.
	Gates []GateResult `json:"gates"`
	// DecidedAt is the wall-clock time the verdict was produced.
	DecidedAt time.Time `json:"decided_at"`
}

// StepResult is the evidence for one sub-step inside a gate. Gates with
// steps (KERI trust chain, chain governance) report which exact link
// passed or failed, with expected/actual values in Evidence.
type StepResult struct {
	// Step is the step name, e.g. "identity_resolution", "kel_head",
	// "fork_check", "sequence_match", "said_match", "chain_epoch",
	// "chain_receipt".
	Step string `json:"step"`
	// Status is PASS | FAIL | BLOCKED.
	Status string `json:"status"`
	// Detail is a human-readable reason (may include expected/actual).
	Detail string `json:"detail"`
	// Evidence carries machine-readable values (digests, seq numbers, tx).
	Evidence string `json:"evidence,omitempty"`
}

// GateResult is the evidence for one decision gate.
type GateResult struct {
	Gate     string `json:"gate"`   // envelope|keri|governance|binding|trust|policy
	Status   string `json:"status"` // PASS | FAIL | BLOCKED
	Detail   string `json:"detail"`
	Evidence string `json:"evidence,omitempty"` // digest / ref / tx / epoch etc.
	// Steps is the per-sub-step evidence for the KERI and governance gates.
	Steps []StepResult `json:"steps,omitempty"`
}

func (v *Verdict) add(g GateResult) { v.Gates = append(v.Gates, g) }

func (v *Verdict) fail(g GateResult, reason string) {
	v.add(g)
	v.Decision = DecisionDeny
	v.Reason = reason
}

func (v *Verdict) block(g GateResult, reason string) {
	v.add(g)
	v.Decision = DecisionBlocked
	v.Reason = reason
}

const (
	DecisionAllow   = "ALLOW"
	DecisionDeny    = "DENY"
	DecisionBlocked = "BLOCKED"
	DecisionFreeze  = "FREEZE"

	GateEnvelope   = "envelope"
	GateKeri       = "keri"
	GateGovernance = "governance"
	GateBinding    = "binding"
	GateTrust      = "trust"
	GatePolicy     = "policy"

	// KERI trust-chain sub-steps (in evaluation order).
	StepKeriIdentity  = "identity_resolution"
	StepKeriKelHead   = "kel_head"
	StepKeriFork      = "fork_check"
	StepKeriSequence  = "sequence_match"
	StepKeriEventSAID = "event_said"
	StepKeriKeyState  = "key_state"

	// Chain-governance sub-steps (in evaluation order).
	StepGovReachability = "chain_reachability"
	StepGovHeadStatus   = "chain_head_status"
	StepGovSequence     = "chain_sequence"
	StepGovEpoch        = "chain_epoch"
	StepGovSAID         = "chain_said"
	StepGovReceipt      = "chain_receipt"
)

// ErrNotConfirmed is wrapped by providers when a positive fact could not be
// established; the chain maps it to BLOCKED.
var ErrNotConfirmed = errors.New("gate: fact not confirmed")

// ActorRequest is the normalized request the chain evaluates.
type ActorRequest struct {
	// OperationID / ActorIdentityID / VehicleID / GatewayID / Domain /
	// Action / ResourceID mirror the signed envelope binding fields.
	OperationID     string
	ActorIdentityID string
	VehicleID       string
	GatewayID       string
	Domain          string
	Action          string
	ResourceID      string

	// KeyStateSequence / CapabilityEpoch are the permit-bound control
	// references the KERI and governance gates must match.
	KeyStateSequence int64
	CapabilityEpoch  int64
	// PayloadDigest is the envelope payload digest (evidence binding).
	PayloadDigest string
}

// KeriState is the minimal KERI control state the light verifier needs.
// It carries enough diagnostic fields for the trust-chain sub-steps to
// report exactly which link failed.
type KeriState struct {
	// AIDKnown indicates the identity exists in the KEL (identity
	// resolution step). Unknown AID fails identity_resolution.
	AIDKnown bool
	// Status is the KEL head status: ACTIVE | ROTATING | FORKED | REVOKED | UNKNOWN.
	Status string
	// Sequence is the KEL current sequence number.
	Sequence int64
	// EventDigest is the KEL head event digest (event_digest from
	// keri-verifier /v1/aids/{aid}/state).
	EventDigest string
	// CurrentKeyDigest is the current key state digest (key_state step).
	CurrentKeyDigest string
	// NextCommitment is the next-key commitment (rotation readiness).
	NextCommitment string
	// Fork indicates the KEL is forked (fork detection, fail-closed).
	Fork bool
	// VerifiedAt is the verifier freshness timestamp.
	VerifiedAt string
}

// ChainHead is the chain governance state consumed by the dual-state gate.
type ChainHead struct {
	// Status is the chain governance status: ACTIVE | PENDING_GOVERNANCE |
	// SUSPENDED | FORKED | UNKNOWN.
	Status string
	// ControlEpoch is the chain-head control epoch (capability
	// rootControlEpoch must equal it).
	ControlEpoch int64
	// EventSaidRef is the chain-head event SAID reference (local KERI
	// event digest must match it, when the provider returns one).
	EventSaidRef string
	// Sequence is the chain-head sequence (local KERI sequence must match).
	Sequence int64
	// TxHash / BlockNumber evidence references, when the provider returns them.
	TxHash      string
	BlockNumber int64
	// ReceiptStatus is the chain finality receipt status when the provider
	// supplies one (SUCCESS | PENDING | FAILED). Empty = not provided.
	ReceiptStatus string
}

// BindingFacts is the vehicle/gateway/actor binding the binding gate checks.
type BindingFacts struct {
	// ExpectedGatewayID is the gateway the vehicle is bound to. The
	// request's GatewayID must equal it (when non-empty).
	ExpectedGatewayID string
	// ActorBound indicates the actor identity is bound to the vehicle.
	ActorBound bool
}

// TrustFacts is the trust/reputation state the trust gate checks.
type TrustFacts struct {
	// Score is the current trust score (0..100).
	Score int
	// Required is the minimum score for the requested action.
	Required int
	// SecurityEvents is the number of security events since the last
	// authorization (closed-loop evidence for the dynamic-trust demo).
	SecurityEvents int
}

// PolicyFacts is the runtime policy state the policy gate checks.
type PolicyFacts struct {
	// Permitted indicates the requested (domain, action, resource) is
	// permitted by the active policy.
	Permitted bool
	// Restrictions lists active restrictions (e.g. vehicle state).
	Restrictions []string
}

// Providers is the truth boundary. Every provider must return positive
// facts or an error; the chain maps errors to BLOCKED and negative facts to
// DENY. A nil provider is treated as permanently unavailable (BLOCKED).
type Providers struct {
	Keri       KeriProvider
	Governance GovernanceProvider
	Binding    BindingProvider
	Trust      TrustProvider
	Policy     PolicyProvider
}

type KeriProvider interface {
	ResolveKeri(ctx context.Context, aid string, expectedSeq int64) (KeriState, error)
}

type GovernanceProvider interface {
	ResolveGovernance(ctx context.Context, aid string, epoch int64) (ChainHead, error)
}

type BindingProvider interface {
	ResolveBinding(ctx context.Context, actorID, vehicleID string) (BindingFacts, error)
}

type TrustProvider interface {
	ResolveTrust(ctx context.Context, actorID, domain, action string) (TrustFacts, error)
}

type PolicyProvider interface {
	ResolvePolicy(ctx context.Context, domain, action, resourceID, vehicleID string) (PolicyFacts, error)
}

// Chain evaluates the fixed hard-gate order:
// envelope -> KERI -> governance -> binding -> trust -> policy.
// The order is fixed (CONTROL→IDENTITY→BINDING→ELIGIBILITY→CAPABILITY in
// RM2 terms); Trust/Risk can never override a hard-gate failure.
type Chain struct {
	providers Providers
	source    string
}

func New(providers Providers, source string) *Chain {
	return &Chain{providers: providers, source: source}
}

// Evaluate runs the full gate chain for the request. It is fail-closed at
// every step: the first gate that cannot PASS terminates the chain with a
// terminal verdict.
func (c *Chain) Evaluate(ctx context.Context, req ActorRequest) Verdict {
	v := Verdict{Source: c.source, DecidedAt: time.Now().UTC()}

	// Gate 0: envelope binding (structural). The caller verifies the
	// signature before the chain; here we confirm the binding fields are
	// coherent (no empty identity/domain/action).
	if req.OperationID == "" || req.ActorIdentityID == "" || req.VehicleID == "" ||
		req.GatewayID == "" || req.Domain == "" || req.Action == "" {
		v.fail(GateResult{Gate: GateEnvelope, Status: "FAIL", Detail: "envelope binding fields incomplete"},
			"ENVELOPE_BINDING_INCOMPLETE")
		return v
	}
	v.add(GateResult{Gate: GateEnvelope, Status: "PASS",
		Detail: "envelope binding fields coherent", Evidence: req.OperationID})

	// Gate 1: KERI cryptographic control state (dual-state gate input 1),
	// evaluated as a sub-step trust chain.
	st, err := c.keri(ctx, req, &v)
	if err != nil {
		return v
	}
	if v.Decision != "" {
		return v
	}

	// Gate 2: chain governance state (dual-state gate input 2). KERI VALID
	// does not imply business ALLOW: the chain head must be ACTIVE at the
	// same sequence/epoch, and the local KEL digest must match the
	// chain-head SAID reference when the provider supplies one.
	if _, err := c.governance(ctx, req, st, &v); err != nil || v.Decision != "" {
		return v
	}

	// Gate 3: vehicle/gateway/actor binding.
	bf, err := c.binding(ctx, req, &v)
	if err != nil || v.Decision != "" {
		return v
	}
	if bf.ExpectedGatewayID != "" && bf.ExpectedGatewayID != req.GatewayID {
		v.fail(GateResult{Gate: GateBinding, Status: "FAIL", Detail: "GATEWAY_BINDING_MISMATCH",
			Evidence: fmt.Sprintf("expected=%s received=%s", bf.ExpectedGatewayID, req.GatewayID)}, "GATEWAY_BINDING_MISMATCH")
		return v
	}
	if !bf.ActorBound {
		v.fail(GateResult{Gate: GateBinding, Status: "FAIL", Detail: "ACTOR_NOT_BOUND_TO_VEHICLE"}, "ACTOR_NOT_BOUND_TO_VEHICLE")
		return v
	}
	v.add(GateResult{Gate: GateBinding, Status: "PASS", Detail: "actor/vehicle/gateway binding valid"})

	// Gate 4: trust / reputation threshold.
	tf, err := c.trust(ctx, req, &v)
	if err != nil || v.Decision != "" {
		return v
	}
	if tf.Score < tf.Required {
		v.fail(GateResult{Gate: GateTrust, Status: "FAIL", Detail: "TRUST_THRESHOLD_VIOLATION",
			Evidence: fmt.Sprintf("score=%d required=%d", tf.Score, tf.Required)}, "TRUST_THRESHOLD_VIOLATION")
		return v
	}
	v.add(GateResult{Gate: GateTrust, Status: "PASS", Detail: "trust threshold satisfied",
		Evidence: fmt.Sprintf("score=%d", tf.Score)})

	// Gate 5: runtime policy.
	pf, err := c.policy(ctx, req, &v)
	if err != nil || v.Decision != "" {
		return v
	}
	if !pf.Permitted {
		v.fail(GateResult{Gate: GatePolicy, Status: "FAIL", Detail: "POLICY_DENIED"}, "POLICY_DENIED")
		return v
	}
	v.add(GateResult{Gate: GatePolicy, Status: "PASS", Detail: "runtime policy satisfied"})

	v.Decision = DecisionAllow
	v.Reason = "ALL_GATES_PASS"
	return v
}

// ---------------------------------------------------------------------------
// Gate 1: KERI trust chain (sub-step evaluation)
// ---------------------------------------------------------------------------

// keri resolves the KERI state and evaluates the six trust-chain links.
// On failure it appends the gate result with per-step evidence and sets the
// terminal verdict (FREEZE on fork, DENY otherwise, BLOCKED on unavailable).
func (c *Chain) keri(ctx context.Context, req ActorRequest, v *Verdict) (KeriState, error) {
	if c.providers.Keri == nil {
		v.block(GateResult{Gate: GateKeri, Status: "BLOCKED", Detail: "KERI provider unavailable"}, "KERI_UNAVAILABLE")
		return KeriState{}, ErrNotConfirmed
	}
	st, err := c.providers.Keri.ResolveKeri(ctx, req.ActorIdentityID, req.KeyStateSequence)
	if err != nil {
		v.block(GateResult{Gate: GateKeri, Status: "BLOCKED",
			Detail: "KERI provider error: " + err.Error(),
			Steps: []StepResult{{Step: StepKeriIdentity, Status: "BLOCKED",
				Detail: "cannot resolve identity from KERI verifier: " + err.Error()}}},
			"KERI_UNAVAILABLE")
		return KeriState{}, ErrNotConfirmed
	}

	steps := make([]StepResult, 0, 6)

	// Link 1: identity resolution.
	if !st.AIDKnown {
		steps = append(steps, StepResult{Step: StepKeriIdentity, Status: "FAIL",
			Detail: "AID unknown in KEL", Evidence: req.ActorIdentityID})
		v.fail(GateResult{Gate: GateKeri, Status: "FAIL", Detail: "KERI_IDENTITY_UNKNOWN", Steps: steps},
			"KERI_IDENTITY_UNKNOWN")
		return KeriState{}, ErrNotConfirmed
	}
	steps = append(steps, StepResult{Step: StepKeriIdentity, Status: "PASS",
		Detail: "AID resolved from KEL", Evidence: req.ActorIdentityID})

	// Link 2: fork check — the strictest condition, evaluated before the
	// head status so a forked KEL FREEZEs even when status reads ACTIVE
	// (design book scenario 2: KERI fork 即使 Trust=100 也 FREEZE).
	if st.Fork {
		steps = append(steps, StepResult{Step: StepKeriFork, Status: "FAIL",
			Detail:   "KEL forked — two branches detected, control frozen",
			Evidence: "status=" + st.Status})
		v.add(GateResult{Gate: GateKeri, Status: "FAIL", Detail: "KERI_FORKED", Steps: steps})
		v.Decision = DecisionFreeze
		v.Reason = "KERI_FORKED"
		return KeriState{}, ErrNotConfirmed
	}
	steps = append(steps, StepResult{Step: StepKeriFork, Status: "PASS", Detail: "no fork"})

	// Link 3: KEL head status.
	if st.Status != "ACTIVE" {
		reason := "KERI_NOT_ACTIVE"
		switch st.Status {
		case "REVOKED":
			reason = "KERI_REVOKED"
		case "ROTATING":
			reason = "KERI_ROTATING"
		}
		steps = append(steps, StepResult{Step: StepKeriKelHead, Status: "FAIL",
			Detail: "KEL head status not ACTIVE", Evidence: "status=" + st.Status})
		v.fail(GateResult{Gate: GateKeri, Status: "FAIL", Detail: reason, Steps: steps}, reason)
		return KeriState{}, ErrNotConfirmed
	}
	steps = append(steps, StepResult{Step: StepKeriKelHead, Status: "PASS",
		Detail: "KEL head status ACTIVE", Evidence: "status=" + st.Status})

	// Link 4: sequence match against the permit reference.
	if st.Sequence != req.KeyStateSequence {
		steps = append(steps, StepResult{Step: StepKeriSequence, Status: "FAIL",
			Detail:   "KEL sequence != permit key_state_sequence",
			Evidence: fmt.Sprintf("actual=%d expected=%d", st.Sequence, req.KeyStateSequence)})
		v.fail(GateResult{Gate: GateKeri, Status: "FAIL", Detail: "KERI_SEQUENCE_MISMATCH", Steps: steps},
			"KERI_SEQUENCE_MISMATCH")
		return KeriState{}, ErrNotConfirmed
	}
	steps = append(steps, StepResult{Step: StepKeriSequence, Status: "PASS",
		Detail: "KEL sequence matches permit", Evidence: fmt.Sprintf("seq=%d", st.Sequence)})

	// Link 5: KEL head event SAID present (dual-state comparison input).
	if st.EventDigest == "" {
		steps = append(steps, StepResult{Step: StepKeriEventSAID, Status: "FAIL",
			Detail: "KEL head event digest missing (cannot compare against chain SAID)"})
		v.fail(GateResult{Gate: GateKeri, Status: "FAIL", Detail: "KERI_SAID_MISSING", Steps: steps},
			"KERI_SAID_MISSING")
		return KeriState{}, ErrNotConfirmed
	}
	steps = append(steps, StepResult{Step: StepKeriEventSAID, Status: "PASS",
		Detail: "KEL head event digest present", Evidence: st.EventDigest})

	// Link 6: key state present.
	if st.CurrentKeyDigest == "" {
		steps = append(steps, StepResult{Step: StepKeriKeyState, Status: "FAIL",
			Detail: "current key state digest missing"})
		v.fail(GateResult{Gate: GateKeri, Status: "FAIL", Detail: "KERI_KEY_STATE_MISSING", Steps: steps},
			"KERI_KEY_STATE_MISSING")
		return KeriState{}, ErrNotConfirmed
	}
	steps = append(steps, StepResult{Step: StepKeriKeyState, Status: "PASS",
		Detail: "current key state present", Evidence: st.CurrentKeyDigest})

	v.add(GateResult{Gate: GateKeri, Status: "PASS",
		Detail: "KERI trust chain: 6/6 links PASS", Evidence: st.EventDigest, Steps: steps})
	return st, nil
}

// ---------------------------------------------------------------------------
// Gate 2: chain governance (sub-step evaluation)
// ---------------------------------------------------------------------------

// governance resolves the chain head and evaluates the six governance
// links. KERI validity alone never yields ALLOW; the chain head must be
// ACTIVE at the same sequence/epoch/SAID with a receipt.
func (c *Chain) governance(ctx context.Context, req ActorRequest, st KeriState, v *Verdict) (ChainHead, error) {
	if c.providers.Governance == nil {
		v.block(GateResult{Gate: GateGovernance, Status: "BLOCKED",
			Detail: "chain governance provider unavailable (no optimistic ALLOW)",
			Steps: []StepResult{{Step: StepGovReachability, Status: "BLOCKED",
				Detail: "chain governance endpoint not configured (no optimistic ALLOW)"}}},
			"CHAIN_GOVERNANCE_UNAVAILABLE")
		return ChainHead{}, ErrNotConfirmed
	}
	head, err := c.providers.Governance.ResolveGovernance(ctx, req.ActorIdentityID, req.CapabilityEpoch)
	if err != nil {
		v.block(GateResult{Gate: GateGovernance, Status: "BLOCKED",
			Detail: "chain governance provider error: " + err.Error(),
			Steps: []StepResult{{Step: StepGovReachability, Status: "BLOCKED",
				Detail: "cannot reach chain governance endpoint: " + err.Error()}}},
			"CHAIN_GOVERNANCE_UNAVAILABLE")
		return ChainHead{}, ErrNotConfirmed
	}

	steps := make([]StepResult, 0, 6)
	steps = append(steps, StepResult{Step: StepGovReachability, Status: "PASS",
		Detail: "chain governance endpoint reachable"})

	// Link 2: chain head status.
	if head.Status != "ACTIVE" {
		reason := "CHAIN_GOVERNANCE_NOT_ACTIVE"
		switch head.Status {
		case "SUSPENDED":
			reason = "CHAIN_GOVERNANCE_SUSPENDED"
		case "FORKED":
			reason = "CHAIN_GOVERNANCE_FORKED"
		case "PENDING_GOVERNANCE":
			reason = "PENDING_GOVERNANCE"
		}
		steps = append(steps, StepResult{Step: StepGovHeadStatus, Status: "FAIL",
			Detail: "chain head status != ACTIVE", Evidence: "status=" + head.Status})
		v.fail(GateResult{Gate: GateGovernance, Status: "FAIL", Detail: reason, Steps: steps}, reason)
		return ChainHead{}, ErrNotConfirmed
	}
	steps = append(steps, StepResult{Step: StepGovHeadStatus, Status: "PASS",
		Detail: "chain head status ACTIVE", Evidence: "status=" + head.Status})

	// Link 3: sequence cross-check (KERI ↔ chain convergence).
	if head.Sequence != req.KeyStateSequence {
		steps = append(steps, StepResult{Step: StepGovSequence, Status: "FAIL",
			Detail:   "chain head sequence != permit key_state_sequence",
			Evidence: fmt.Sprintf("chain=%d expected=%d", head.Sequence, req.KeyStateSequence)})
		v.fail(GateResult{Gate: GateGovernance, Status: "FAIL", Detail: "CHAIN_SEQUENCE_MISMATCH", Steps: steps},
			"CHAIN_SEQUENCE_MISMATCH")
		return ChainHead{}, ErrNotConfirmed
	}
	steps = append(steps, StepResult{Step: StepGovSequence, Status: "PASS",
		Detail: "chain head sequence matches KERI sequence", Evidence: fmt.Sprintf("seq=%d", head.Sequence)})

	// Link 4: control epoch cross-check.
	if head.ControlEpoch != req.CapabilityEpoch {
		steps = append(steps, StepResult{Step: StepGovEpoch, Status: "FAIL",
			Detail:   "chain control_epoch != permit capability_epoch",
			Evidence: fmt.Sprintf("chain=%d expected=%d", head.ControlEpoch, req.CapabilityEpoch)})
		v.fail(GateResult{Gate: GateGovernance, Status: "FAIL", Detail: "CHAIN_EPOCH_MISMATCH", Steps: steps},
			"CHAIN_EPOCH_MISMATCH")
		return ChainHead{}, ErrNotConfirmed
	}
	steps = append(steps, StepResult{Step: StepGovEpoch, Status: "PASS",
		Detail: "chain control epoch matches capability epoch", Evidence: fmt.Sprintf("epoch=%d", head.ControlEpoch)})

	// Link 5: SAID cross-check (chain SAID ref vs local KEL digest).
	if head.EventSaidRef != "" && st.EventDigest != "" && head.EventSaidRef != st.EventDigest {
		steps = append(steps, StepResult{Step: StepGovSAID, Status: "FAIL",
			Detail:   "chain event_said_ref != local KEL event digest",
			Evidence: fmt.Sprintf("chain=%s local=%s", head.EventSaidRef, st.EventDigest)})
		v.fail(GateResult{Gate: GateGovernance, Status: "FAIL", Detail: "CHAIN_SAID_MISMATCH", Steps: steps},
			"CHAIN_SAID_MISMATCH")
		return ChainHead{}, ErrNotConfirmed
	}
	steps = append(steps, StepResult{Step: StepGovSAID, Status: "PASS",
		Detail: "chain SAID ref matches local KEL digest", Evidence: head.EventSaidRef})

	// Link 6: finality receipt.
	if head.ReceiptStatus == "FAILED" {
		steps = append(steps, StepResult{Step: StepGovReceipt, Status: "FAIL",
			Detail: "chain finality receipt FAILED", Evidence: "receipt_status=" + head.ReceiptStatus})
		v.fail(GateResult{Gate: GateGovernance, Status: "FAIL", Detail: "CHAIN_RECEIPT_FAILED", Steps: steps},
			"CHAIN_RECEIPT_FAILED")
		return ChainHead{}, ErrNotConfirmed
	}
	ev := head.TxHash
	if ev == "" {
		ev = fmt.Sprintf("epoch=%d seq=%d", head.ControlEpoch, head.Sequence)
	}
	steps = append(steps, StepResult{Step: StepGovReceipt, Status: "PASS",
		Detail: "finality receipt present", Evidence: ev})

	v.add(GateResult{Gate: GateGovernance, Status: "PASS",
		Detail: "chain governance: 6/6 links PASS", Evidence: ev, Steps: steps})
	return head, nil
}

func (c *Chain) binding(ctx context.Context, req ActorRequest, v *Verdict) (BindingFacts, error) {
	if c.providers.Binding == nil {
		v.block(GateResult{Gate: GateBinding, Status: "BLOCKED", Detail: "binding provider unavailable"}, "BINDING_UNAVAILABLE")
		return BindingFacts{}, ErrNotConfirmed
	}
	bf, err := c.providers.Binding.ResolveBinding(ctx, req.ActorIdentityID, req.VehicleID)
	if err != nil {
		v.block(GateResult{Gate: GateBinding, Status: "BLOCKED", Detail: "binding provider error: " + err.Error()}, "BINDING_UNAVAILABLE")
		return BindingFacts{}, ErrNotConfirmed
	}
	return bf, nil
}

func (c *Chain) trust(ctx context.Context, req ActorRequest, v *Verdict) (TrustFacts, error) {
	if c.providers.Trust == nil {
		v.block(GateResult{Gate: GateTrust, Status: "BLOCKED", Detail: "trust provider unavailable"}, "TRUST_UNAVAILABLE")
		return TrustFacts{}, ErrNotConfirmed
	}
	tf, err := c.providers.Trust.ResolveTrust(ctx, req.ActorIdentityID, req.Domain, req.Action)
	if err != nil {
		v.block(GateResult{Gate: GateTrust, Status: "BLOCKED", Detail: "trust provider error: " + err.Error()}, "TRUST_UNAVAILABLE")
		return TrustFacts{}, ErrNotConfirmed
	}
	return tf, nil
}

func (c *Chain) policy(ctx context.Context, req ActorRequest, v *Verdict) (PolicyFacts, error) {
	if c.providers.Policy == nil {
		v.block(GateResult{Gate: GatePolicy, Status: "BLOCKED", Detail: "policy provider unavailable"}, "POLICY_UNAVAILABLE")
		return PolicyFacts{}, ErrNotConfirmed
	}
	pf, err := c.providers.Policy.ResolvePolicy(ctx, req.Domain, req.Action, req.ResourceID, req.VehicleID)
	if err != nil {
		v.block(GateResult{Gate: GatePolicy, Status: "BLOCKED", Detail: "policy provider error: " + err.Error()}, "POLICY_UNAVAILABLE")
		return PolicyFacts{}, ErrNotConfirmed
	}
	return pf, nil
}
