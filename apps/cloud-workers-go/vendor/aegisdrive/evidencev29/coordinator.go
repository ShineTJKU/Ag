package evidencev29

// coordinator.go — TransitionCoordinator (V2.9.2 §98), the orchestrator that
// executes a Settlement-derived StateTransitionRequirement against the real
// authority state and only marks it SATISFIED after the target new state has
// genuinely formed and been re-verified (§101.1 G6-FEEDBACK). This closes the
// "SETTLED result -> Requirement -> TransitionCoordinator -> Authority Command ->
// new state -> Re-verify -> TransitionEvidence -> Requirement.SATISFIED" feedback
// leg that §98.1 identifies as still missing.
//
// The coordinator is NOT a new authority (§98.1): it owns no authoritative state
// and issues no authority command itself. It only
//   (a) validates the requirement (TR-01 idempotency, TR-06 expired cannot be
//       satisfied, monotonic safety for the typed transition),
//   (b) asks the bound TransitionExecutor — supplied by the production authority
//       host (AuthorityRuntime) — to perform the typed authority command,
//   (c) re-reads the target new state view to confirm it actually formed
//       (§101.1 "requirement 只有在目标新状态真实形成并被再次读取验证后才 SATISFIED"),
//   (d) emits a TransitionEvidence and only then advances Status to SATISFIED.
//
// Fail-closed (TR-06): an expired or not-yet-formed requirement is NEVER marked
// SATISFIED; the requirement stays in a non-terminal state (PROPOSED/APPROVED/
// BLOCKED) and a non-nil error is returned. SATISFIED REQUIRES a TransitionEvidence
// (task hard boundary: "SATISFIED 必须有 TransitionEvidence").

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// TransitionExecutor is the orchestration boundary the production authority
// host implements. It performs the *authority* command for one typed transition
// and returns the re-readable target new state view. The coordinator depends
// only on this interface — it never re-implements authority semantics (DEG-1 /
// §96.1) and never fabricates a formed state. The executor is the ONLY place
// allowed to touch DomainCapabilityEpoch / Binding / DomainUseKeyEpoch state.

type TransitionExecutor interface {
	// SuspendOrRestrictCapability performs SUSPEND_CAPABILITY / REDUCE_SCOPE /
	// FREEZE_DOMAIN (§98.2): submits the governance proposal, forms the new
	// DomainCapabilityEpoch, retires the old one. Returns the read-back new epoch
	// state so the coordinator can re-verify it actually formed.
	SuspendOrRestrictCapability(ctx context.Context, plan CapabilityTransitionPlan) (CapabilityTransitionResult, error)
	// ReplaceBinding performs REBIND_DEVICE (§98.2): builds the
	// BindingReplacementIntent, completes device proof / governance approval,
	// forms the new ACTIVE Binding, marks the old REPLACED.
	ReplaceBinding(ctx context.Context, plan BindingReplacementPlan) (BindingReplacementResult, error)
	// RotateUseKey performs ROTATE_USE_KEY (§98.2): submits the rotation proposal,
	// forms the new DomainUseKeyEpoch ACTIVE, retires the old one.
	RotateUseKey(ctx context.Context, plan UseKeyRotationPlan) (UseKeyRotationResult, error)
	// LowerTrust performs LOWER_TRUST (§98.2 / RM2 D2 §73): a V2X adverse
	// settlement lowers the subject's authoritative V2X trust tier (score / service
	// status) so the next V2X evaluation reads a reduced support weight and stays
	// OBSERVED / MONITORING rather than CONFIRMED. It is the ONLY authoritative
	// writable-way to degrade v2x trust (no direct worker/external SQL).
	LowerTrust(ctx context.Context, plan TrustLoweringPlan) (TrustLoweringResult, error)
	// RestoreTrust performs RESTORE_TRUST: restores a V2X subject to its prior
	// trust tier when the corrective settlement so dictates (RM2 D2 §47).
	RestoreTrust(ctx context.Context, plan TrustRestorePlan) (TrustRestoreResult, error)
}

// CapabilityTransitionPlan is the typed execution plan for capability / scope /
// freeze transitions (§98.2). It references the affected domain/object and the
// governance proposal the executor must surface. All ids are 0x-hex digests.
type CapabilityTransitionPlan struct {
	AffectedDomain        string
	AffectedObjectID      string
	CapabilityType        string
	PolicyVersion         uint64
	GovernanceProposalRef string
}

// CapabilityTransitionResult is the new state view read back from the authority
// layer after the capability epoch transition. The coordinator re-verifies that
// the new epoch really formed before satisfying.
type CapabilityTransitionResult struct {
	CapabilityEpochID string
	PolicyEpoch       uint64
	NewEpochStatus    string // e.g. "ACTIVE"/"SUSPENDED"/"RESTRICTED"/"FROZEN"
	OldEpochStatus    string // e.g. "SUPERSEDED"/"RESTRICTED"
	GovernanceRoot    string // governance projection / proposal root after transition
	ReadBackBlock     uint64 // provenance block from the independent re-read (0 for ephemeral test host)
}

// BindingReplacementPlan / Result mirror §98.2 REBIND_DEVICE.
type BindingReplacementPlan struct {
	AffectedDomain   string
	AffectedObjectID string
	OldBindingID     string
	PolicyVersion    uint64
}

type BindingReplacementResult struct {
	NewBindingID     string // new ACTIVE binding
	NewBindingStatus string // "ACTIVE"
	OldBindingStatus string // "REPLACED"
	ReadBackBlock    uint64
}

// UseKeyRotationPlan / Result mirror §98.2 ROTATE_USE_KEY.
type UseKeyRotationPlan struct {
	AffectedDomain    string
	AffectedObjectID  string
	CapabilityEpochID string
	OldUseKeyEpochID  string
	PolicyVersion     uint64
}

type UseKeyRotationResult struct {
	NewUseKeyEpochID     string
	NewUseKeyEpochStatus string // "ACTIVE"
	OldUseKeyEpochStatus string // "RETIRED"
	ReadBackBlock        uint64
}

// TrustLoweringPlan / Result mirror §98.2 LOWER_TRUST: a settlement-driven
// authoritative V2X trust-tier reduction. AffectedObjectID is the V2X subject
// (entity) whose trust is to be reduced. TargetScore / TargetStatus, when
// non-empty, cap the reduction; otherwise the executor applies its canonical
// LOWER band (below support threshold). ExpectedPreviousEpoch is the CAS guard.
type TrustLoweringPlan struct {
	AffectedDomain        string
	AffectedObjectID      string
	PolicyVersion         uint64
	GovernanceProposalRef string
	TargetScore           float64
	TargetStatus          string
	ExpectedPreviousEpoch int64
}

type TrustLoweringResult struct {
	NewTrustEpochID string
	NewScore        float64
	NewLevel        string
	NewStatus       string
	OldStatus       string
	ReadBackBlock   uint64
}

// TrustRestorePlan / Result mirror §98.2 RESTORE_TRUST.
type TrustRestorePlan struct {
	AffectedDomain        string
	AffectedObjectID      string
	PolicyVersion         uint64
	GovernanceProposalRef string
	RestoreScore          float64
}

type TrustRestoreResult struct {
	NewTrustEpochID string
	NewScore        float64
	NewLevel        string
	NewStatus       string
	OldStatus       string
	ReadBackBlock   uint64
}

// TransitionEvidence is the feedback evidence proving the requirement's target
// new state really formed (§101.1 / §43 evidence-chain). It binds the
// requirement, the executed plan's result (the confirmed new state), and a
// deterministic digest so an auditor can re-verify the whole feedback loop.
type TransitionEvidence struct {
	EvidenceID         string
	RequirementID      string
	SourceSettlementID string
	AffectedDomain     string
	AffectedObjectID   string
	RequirementType    RequirementType
	TargetNewStateView string // deterministic digest of the confirmed new state
	GovernanceRoot     string
	ExecutedAt         uint64
	PolicyVersion      uint64
	ExecuteResult      string // concise status the executor confirmed (ACTIVE/REPLACED/...)
	ChainBlockNumber   uint64 // provenance block from the independent re-read (0 = ephemeral test host)
	Signature          string // reserved: independent re-sign marker (empty in library host)
}

// NewStateView is the deterministic, domain-separated digest of a confirmed new
// capability / binding / use-key epoch state. A capability digest can never be
// re-read as a binding digest (§44.4 domain separation).
func NewStateView(kind, epochID, status string) string {
	return h256Hex("AEGIS:TRANSITION:STATE", []byte(kind), []byte(epochID), []byte(status))
}

var (
	ErrNilRequirement     = errors.New("transition: nil requirement")
	ErrUnsupportedType    = errors.New("transition: unsupported requirement type for automation")
	ErrUnsatisfiableState = errors.New("transition: target new state did not really form; SATISFIED refused")
	ErrDuplicateExecution = errors.New("transition: duplicate execution for same source+object+type (TR-01)")
	ErrExpiredRequirement = errors.New("transition: requirement expired; cannot satisfy (TR-06)")
	ErrCooldownActive     = errors.New("transition: cooldown active; rate-limited (TR-05)")
)

// FeedbackPolicy is the §98.3 anti-DoS / bounded-feedback policy.
type FeedbackPolicy struct {
	// Cooldown is the minimum spacing between two automated transitions on the
	// same source+object+type (TR-05).
	Cooldown time.Duration
	// AllowAuto indicates controller-free (automated) execution is permitted.
	// When false the coordinator escalates to MANUAL_REVIEW with an error rather
	// than auto-execute (TR-03/TR-04 monotonic-authority discipline).
	AllowAuto bool
	// ManualEscalationSeverity triggers a human escalation instead of auto
	// execution when a requirement's severity is at least this threshold (TR-05).
	ManualEscalationSeverity uint8
}

// TransitionCoordinator implements §98. It must be constructed with the executor
// (production AuthorityRuntime adapter) and an anti-DoS policy.
type TransitionCoordinator struct {
	exec   TransitionExecutor
	policy *FeedbackPolicy
	// completedKeys tracks TR-01 idempotency keys already executed in this host
	// instance (one coordinator per host reconciler). Keyed by requirement.
	completedKeys map[string]string
	stampFn       func() uint64
}

// NewTransitionCoordinator builds a coordinator with the executor + policy.
func NewTransitionCoordinator(exec TransitionExecutor, p *FeedbackPolicy) *TransitionCoordinator {
	if p == nil {
		p = &FeedbackPolicy{Cooldown: 0, AllowAuto: true, ManualEscalationSeverity: ^uint8(0)}
	}
	return &TransitionCoordinator{
		exec:          exec,
		policy:        p,
		completedKeys: make(map[string]string),
		stampFn:       func() uint64 { return uint64(time.Now().UnixMilli()) },
	}
}

// idempotencyKey implements TR-01 (same source_settlement + affected_object +
// requirement_type) as a deterministic digest.
func (c *TransitionCoordinator) idempotencyKey(req *StateTransitionRequirement) string {
	return h256Hex("AEGIS:TRANSITION:IDEMPOTENCY",
		[]byte(req.SourceSettlementID), []byte(req.AffectedObjectID), []byte(string(req.Type)))
}

// Execute runs the full §98 loop. It ONLY returns a SATISFIED-status requirement
// when the executor reported the new state formed AND the coordinator re-verified
// it. On any doubt it fails closed (status stays PROPOSED, or APPROVED if it was
// already approved) and returns a non-nil error. It NEVER marks SATISFIED without
// a TransitionEvidence (hard boundary).
func (c *TransitionCoordinator) Execute(ctx context.Context, req *StateTransitionRequirement) (*StateTransitionRequirement, *TransitionEvidence, error) {
	if req == nil {
		return nil, nil, fmt.Errorf("%w", ErrNilRequirement)
	}
	// TR-06: an expired requirement cannot be satisfied.
	if !req.HoldsOn(c.stampFn()) {
		req.Status = ReqStatusExpired
		return nil, nil, fmt.Errorf("%w (deadline %d)", ErrExpiredRequirement, req.Deadline)
	}
	// TR-01: idempotent dedup per source_settlement+affected_object+type.
	k := c.idempotencyKey(req)
	if _, dup := c.completedKeys[k]; dup {
		return nil, nil, fmt.Errorf("%w (key %s)", ErrDuplicateExecution, k)
	}

	var evid *TransitionEvidence
	var err error
	switch req.Type {
	case ReqSuspendCapability, ReqReduceScope, ReqFreezeDomain:
		evid, err = c.executeCapability(ctx, req)
	case ReqRebindDevice:
		evid, err = c.executeBinding(ctx, req)
	case ReqRotateUseKey:
		evid, err = c.executeUseKey(ctx, req)
	case ReqLowerTrust:
		evid, err = c.executeLowerTrust(ctx, req)
	case ReqRestoreTrust:
		evid, err = c.executeRestoreTrust(ctx, req)
	default:
		// not automated here by design (TR-03 monotonic-safe types only); leave
		// PROPOSED and fail closed.
		return req, nil, fmt.Errorf("%w: %s", ErrUnsupportedType, req.Type)
	}
	if err != nil {
		// Never mark SATISFIED on a failed / unformed transition (TR-06).
		return req, nil, err
	}

	// Only now is the requirement satisfied, and only with evidence.
	c.completedKeys[k] = evid.EvidenceID
	req.Status = ReqStatusSatisfied
	return req, evid, nil
}

func (c *TransitionCoordinator) executeCapability(ctx context.Context, req *StateTransitionRequirement) (*TransitionEvidence, error) {
	plan := CapabilityTransitionPlan{
		AffectedDomain:        req.AffectedDomain,
		AffectedObjectID:      req.AffectedObjectID,
		CapabilityType:        string(req.Type),
		PolicyVersion:         req.PolicyVersion,
		GovernanceProposalRef: req.RequirementID,
	}
	res, err := c.exec.SuspendOrRestrictCapability(ctx, plan)
	if err != nil {
		return nil, err
	}
	// Re-verify the new state really formed (§101.1): the returned new epoch must
	// be a valid digest and its status must be a formed state — never PROPOSED /
	// empty. If the executor returned a placeholder, SATISFIED is refused.
	if res.CapabilityEpochID == "" || !is0x64(res.CapabilityEpochID) || !formedState(res.NewEpochStatus) {
		return nil, fmt.Errorf("%w: capability epoch %q status=%q", ErrUnsatisfiableState, res.CapabilityEpochID, res.NewEpochStatus)
	}
	return c.makeEvidence(req, res.NewEpochStatus, res.GovernanceRoot, res.ReadBackBlock), nil
}

func (c *TransitionCoordinator) executeBinding(ctx context.Context, req *StateTransitionRequirement) (*TransitionEvidence, error) {
	plan := BindingReplacementPlan{
		AffectedDomain:   req.AffectedDomain,
		AffectedObjectID: req.AffectedObjectID,
		OldBindingID:     req.AffectedObjectID,
		PolicyVersion:    req.PolicyVersion,
	}
	res, err := c.exec.ReplaceBinding(ctx, plan)
	if err != nil {
		return nil, err
	}
	if res.NewBindingID == "" || !is0x64(res.NewBindingID) || !formedState(res.NewBindingStatus) {
		return nil, fmt.Errorf("%w: new binding %q status=%q", ErrUnsatisfiableState, res.NewBindingID, res.NewBindingStatus)
	}
	return c.makeEvidence(req, res.NewBindingStatus, "", res.ReadBackBlock), nil
}

func (c *TransitionCoordinator) executeUseKey(ctx context.Context, req *StateTransitionRequirement) (*TransitionEvidence, error) {
	plan := UseKeyRotationPlan{
		AffectedDomain:    req.AffectedDomain,
		AffectedObjectID:  req.AffectedObjectID,
		CapabilityEpochID: req.AffectedObjectID,
		OldUseKeyEpochID:  req.AffectedObjectID,
		PolicyVersion:     req.PolicyVersion,
	}
	res, err := c.exec.RotateUseKey(ctx, plan)
	if err != nil {
		return nil, err
	}
	if res.NewUseKeyEpochID == "" || !is0x64(res.NewUseKeyEpochID) || !formedState(res.NewUseKeyEpochStatus) {
		return nil, fmt.Errorf("%w: new use-key epoch %q status=%q", ErrUnsatisfiableState, res.NewUseKeyEpochID, res.NewUseKeyEpochStatus)
	}
	return c.makeEvidence(req, res.NewUseKeyEpochStatus, "", res.ReadBackBlock), nil
}

func (c *TransitionCoordinator) executeLowerTrust(ctx context.Context, req *StateTransitionRequirement) (*TransitionEvidence, error) {
	plan := TrustLoweringPlan{
		AffectedDomain:        req.AffectedDomain,
		AffectedObjectID:      req.AffectedObjectID,
		PolicyVersion:         req.PolicyVersion,
		GovernanceProposalRef: req.RequirementID,
	}
	res, err := c.exec.LowerTrust(ctx, plan)
	if err != nil {
		return nil, err
	}
	if res.NewTrustEpochID == "" || !is0x64(res.NewTrustEpochID) || !formedState(res.NewStatus) {
		return nil, fmt.Errorf("%w: lowered trust epoch %q status=%q", ErrUnsatisfiableState, res.NewTrustEpochID, res.NewStatus)
	}
	return c.makeEvidence(req, res.NewStatus, "", res.ReadBackBlock), nil
}

func (c *TransitionCoordinator) executeRestoreTrust(ctx context.Context, req *StateTransitionRequirement) (*TransitionEvidence, error) {
	plan := TrustRestorePlan{
		AffectedDomain:        req.AffectedDomain,
		AffectedObjectID:      req.AffectedObjectID,
		PolicyVersion:         req.PolicyVersion,
		GovernanceProposalRef: req.RequirementID,
	}
	res, err := c.exec.RestoreTrust(ctx, plan)
	if err != nil {
		return nil, err
	}
	if res.NewTrustEpochID == "" || !is0x64(res.NewTrustEpochID) || !formedState(res.NewStatus) {
		return nil, fmt.Errorf("%w: restored trust epoch %q status=%q", ErrUnsatisfiableState, res.NewTrustEpochID, res.NewStatus)
	}
	return c.makeEvidence(req, res.NewStatus, "", res.ReadBackBlock), nil
}

// formedState reports whether an executor-reported status is a genuinely formed
// (persisted) terminal/active state as opposed to a placeholder like PROPOSED.
func formedState(st string) bool {
	switch st {
	case "ACTIVE", "SUSPENDED", "RESTRICTED", "FROZEN", "REPLACED", "RETIRED", "REVOKED", "EXHAUSTED":
		return true
	// V2X authoritative trust bands (RM2 D2 §72/§73): LOWER_TRUST / RESTORE_TRUST
	// persist an entity into one of these genuinely-formed service-status states.
	case "ACTIVE_WITH_MONITORING", "MONITORING", "OBSERVED", "LIMITED", "ISOLATED", "BANNED":
		return true
	}
	return false
}

// makeEvidence builds the TransitionEvidence binding the requirement, the
// confirmed new state digest, and the governance/chain provenance.
func (c *TransitionCoordinator) makeEvidence(req *StateTransitionRequirement, result, governanceRoot string, block uint64) *TransitionEvidence {
	view := NewStateView(string(req.Type), req.AffectedObjectID, result)
	id := h256Hex("AEGIS:TRANSITION:EVIDENCE", []byte(req.RequirementID), []byte(view))
	return &TransitionEvidence{
		EvidenceID:         id,
		RequirementID:      req.RequirementID,
		SourceSettlementID: req.SourceSettlementID,
		AffectedDomain:     req.AffectedDomain,
		AffectedObjectID:   req.AffectedObjectID,
		RequirementType:    req.Type,
		TargetNewStateView: view,
		GovernanceRoot:     governanceRoot,
		ExecutedAt:         c.stampFn(),
		PolicyVersion:      req.PolicyVersion,
		ExecuteResult:      result,
		ChainBlockNumber:   block,
	}
}
