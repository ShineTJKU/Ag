// Package authorityruntime implements the RM2 AuthorityRuntime
// (RM2-D2 §33-§35 + RM2-00B AUTHORITY_MODEL §2.4/§4). It is the single
// typed-authorization entry point shared by OTA / Digital Key / V2X.
//
// Design contract (RM2-D2 §35 / RM2-00B §4):
//   - The hard-gate order is FIXED: CONTROL → IDENTITY → BINDING →
//     ELIGIBILITY → CAPABILITY. Any hard-gate failure yields DENY/FREEZE
//     immediately.
//   - Trust and Risk are INPUTS, recorded into the authority snapshot; they
//     NEVER override a failing hard gate (Trust=100 / Risk=LOW do not rescue a
//     REVOKED identity).
//   - Ports follow the Port/Adapter boundary (DEG-1 elimination): production
//     code forwards to single-source authorities; nil/unavailable authority
//     input fails closed (BLOCKED / DEPENDENCY_UNAVAILABLE), never a fabricated
//     positive.
package authorityruntime

import (
	"context"
	"time"

	"aegisdrive/canonical"
	"aegisdrive/cloud-api-go/internal/authorization"
)

// Status is the normalized authority status returned by the gate ports.
type Status string

const (
	StatusActive           Status = "ACTIVE"
	StatusRotating         Status = "ROTATING"
	StatusRestricted       Status = "RESTRICTED"
	StatusProbation        Status = "PROBATION"
	StatusSuspended        Status = "SUSPENDED"
	StatusRevoked          Status = "REVOKED"
	StatusExpired          Status = "EXPIRED"
	StatusForked           Status = "FORKED"
	StatusDisputed         Status = "DISPUTED"
	StatusRecoveryRequired Status = "RECOVERY_REQUIRED"
	StatusUnavailable      Status = "UNAVAILABLE"
)

// ControlState is the KERI continuous-control verdict (RM2-00B §3.1).
// A forked / disputed / stale control state is a HARD gate failure.
type ControlState struct {
	Status        Status
	KeyStateSeq   int64
	DirtySeqCheck bool // true when the envelope key_state_sequence disagrees
}

// BindingRef is one resolved binding (RM2-00B §2.4 binding_refs[]).
type BindingRef struct {
	BindingID string
	Version   int64
	Status    Status
}

// EligibilityState is the resolved eligibility verdict (RM2-00B §3.3).
type EligibilityState struct {
	Status  Status
	Profile string
	Version int64
}

// CapabilityState is the resolved capability verdict (RM2-00B §3.4):
// resolved across the current epoch head, status + current epoch number.
type CapabilityState struct {
	Status         Status
	CurrentEpoch   int64
	RequestedEpoch int64
}

// TrustState is the resolved trust input (RM2-00B §3.5). It is an INPUT,
// recorded into the snapshot; it does not override a failing hard gate.
type TrustState struct {
	Score float64
	Level string
}

// RiskState is the resolved contextual-risk input (RM2-00B §2.8). INPUT only.
type RiskState struct {
	Score   float64
	Policy  string
	Version int64
}

// PolicyResult is the typed-policy outcome (RM2-00B §4 step 9).
type PolicyResult struct {
	Decision      authorization.Decision
	Restrictions  []string
	ReasonCodes   []authorization.ReasonCode
	PolicyVersion string
}

// Ports are the independent authorities AuthorizeTyped consults in fixed
// order. Each returns a typed verdict; an error of ErrAuthorityUnavailable
// resolves to BLOCKED (fail-closed), never a fabricated ALLOW.
type Ports struct {
	ControlState ControlStatePort
	Identity     IdentityPort
	Binding      BindingPort
	Eligibility  EligibilityPort
	Capability   CapabilityPort
	Trust        TrustPort
	Risk         RiskPort
	Policy       PolicyPort
	Decisions    DecisionStore
	Nonce        NonceStore
}

// ControlStatePort resolves the KERI continuous-control state for an actor
// (RM2-D2 §34 step 2).
type ControlStatePort interface {
	Resolve(ctx context.Context, identityID string, keyStateSeq int64) (ControlState, error)
}

// IdentityPort snapshots the governance identity for an actor (§34 step 3).
type IdentityPort interface {
	Snapshot(ctx context.Context, identityID string) (Status, error)
}

// BindingPort resolves the required bindings for a (vehicle, gateway) pair
// (§34 step 4). RM2-00B §1: Supplier Identity ACTIVE but OTA Eligibility
// REVOKED → DENY; a binding that is not current / not ACTIVE is BINDING_*.
type BindingPort interface {
	ResolveRequiredBindings(ctx context.Context, vehicleID, gatewayID string) ([]BindingRef, error)
}

// EligibilityPort resolves whether the domain permits the action (§34 step 5).
type EligibilityPort interface {
	Resolve(ctx context.Context, subjectID string, action authorization.ActionType) (EligibilityState, error)
}

// CapabilityPort resolves the capability across current epoch / head (§34
// step 6, RM2-00B §3.4).
type CapabilityPort interface {
	Resolve(ctx context.Context, subjectID, domain, capability string, requestedEpoch int64) (CapabilityState, error)
}

// TrustPort resolves the trust input (§34 step 7). INPUT, not an override.
type TrustPort interface {
	Resolve(ctx context.Context, subjectID, domain string) (TrustState, error)
}

// RiskPort evaluates contextual risk under the domain policy (§34 step 8).
// INPUT, not an override.
type RiskPort interface {
	Evaluate(ctx context.Context, subjectID, domain string, action authorization.ActionType) (RiskState, error)
}

// PolicyPort evaluates the typed policy to a final decision + restrictions
// (§34 step 9).
type PolicyPort interface {
	Evaluate(ctx context.Context, req authorization.TypedAuthorizationRequest, caps CapabilityState) (PolicyResult, error)
}

// DecisionStore persists the EffectiveAuthoritySnapshot + the
// TypedAuthorizationDecision (RM2-D2 §34 step 10-11) and lets the caller
// thread authority_snapshot_id / authorization_decision_id into the operation.
type DecisionStore interface {
	// Persist persists the snapshot and the decision atomically; returns the
	// generated snapshot_id and decision_id.
	Persist(ctx context.Context, snapshot *AuthoritySnapshot, decision *authorization.TypedAuthorizationDecision) (snapshotID, decisionID string, err error)
}

// NonceStore guards against nonce replay (§34 step 1).
type NonceStore interface {
	// CheckReplay reports whether nonce for operation/actor has already been
	// consumed. Returns ErrNonceReplay when replayed.
	CheckReplay(ctx context.Context, operationKey string, envelope canonical.SignedOperationEnvelope) error
}

// ErrAuthorityUnavailable marks a port whose authority is not (yet)
// production-wired. AuthorizeTyped resolves it to BLOCKED +
// DEPENDENCY_UNAVAILABLE (fail-closed), so an untested / unavailable authority
// can never yield an ALLOW.
var ErrAuthorityUnavailable = &authorityUnavailableError{}

type authorityUnavailableError struct{}

func (*authorityUnavailableError) Error() string { return "authorityruntime: authority unavailable" }

// ErrNonceReplay marks a replayed envelope nonce.
var ErrNonceReplay = &nonceReplayError{}

type nonceReplayError struct{}

func (*nonceReplayError) Error() string { return "authorityruntime: nonce replay" }

// Now returns the current monotonic clock (overridable in tests).
var Now = func() time.Time { return time.Now().UTC() }
