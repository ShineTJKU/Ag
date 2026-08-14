// Package authorization defines the RM2 typed-authorization domain model
// (RM2-D2 §29-§32 + RM2-00B AUTHORITY_MODEL §2). It is the single source of
// truth for the protocol objects the cloud-api-go AuthorityRuntime consumes
// and persists. Decision semantics live in the authorityruntime package, NOT
// here — this package only carries types + enumerated constants so the full
// OTA / Digital Key / V2X surface picks the same vocabulary.
package authorization

import (
	"time"

	"aegisdrive/canonical"
)

// ActionType is the full RM2 action set (RM2-D2 §30 / RM2-00B §2.3).
type ActionType string

const (
	ActionOTAReleasePropose        ActionType = "OTA_RELEASE_PROPOSE"
	ActionOTAReleaseApprove        ActionType = "OTA_RELEASE_APPROVE"
	ActionOTAPermitIssue           ActionType = "OTA_PERMIT_ISSUE"
	ActionOTAGatewayAccept         ActionType = "OTA_GATEWAY_ACCEPT"
	ActionOTAFIrstIrreversibleStep ActionType = "OTA_FIRST_IRREVERSIBLE_STEP"
	ActionOTAKeyGrant              ActionType = "OTA_KEY_GRANT"
	ActionDKIssue                  ActionType = "DK_ISSUE"
	ActionDKUnlock                 ActionType = "DK_UNLOCK"
	ActionDKControl                ActionType = "DK_CONTROL"
	ActionDKOfflineUse             ActionType = "DK_OFFLINE_USE"
	ActionDKReconcile              ActionType = "DK_RECONCILE"
	// ActionDKRevoke is the typed action for the Digital Key revoke ingress
	// (POST /api/v1/digital-key/ops/grants/{grant_id}/revoke and
	// POST /api/v1/digital-key/authorizations/{key_id}/revoke). PRE-CPDL-RBAC-03:
	// both DK revoke paths now pass the single production AuthorizationHost with
	// this action before the irreversible soft-delete side effect.
	ActionDKRevoke                 ActionType = "DK_REVOKE"
	ActionV2XAllocate              ActionType = "V2X_ALLOCATE"
	ActionV2XPublish               ActionType = "V2X_PUBLISH"
	ActionV2XConfirm               ActionType = "V2X_CONFIRM"
	ActionV2XReputationTransition  ActionType = "V2X_REPUTATION_TRANSITION"
)

// Decision is the TypedAuthorizationDecision outcome (RM2-D2 §31).
type Decision string

const (
	DecisionAllow           Decision = "ALLOW"
	DecisionAllowRestricted Decision = "ALLOW_RESTRICTED"
	DecisionDeny            Decision = "DENY"
	DecisionFreeze          Decision = "FREEZE"
	DecisionBlocked         Decision = "BLOCKED"
)

// ReasonCode is the standardized reason vocabulary (RM2-D2 §32 / RM2-00B §2.5).
// UIs only render these.
type ReasonCode string

const (
	ReasonSignatureInvalid      ReasonCode = "AUTH_SIGNATURE_INVALID"
	ReasonNonceReplay           ReasonCode = "AUTH_NONCE_REPLAY"
	ReasonControlForked         ReasonCode = "CONTROL_FORKED"
	ReasonControlStale          ReasonCode = "CONTROL_STALE"
	ReasonIdentityRevoked       ReasonCode = "IDENTITY_REVOKED"
	ReasonBindingInvalid        ReasonCode = "BINDING_INVALID"
	ReasonBindingStale          ReasonCode = "BINDING_STALE"
	ReasonEligibilityRevoked    ReasonCode = "ELIGIBILITY_REVOKED"
	ReasonCapabilitySuspended   ReasonCode = "CAPABILITY_SUSPENDED"
	ReasonCapabilityEpochStale  ReasonCode = "CAPABILITY_EPOCH_STALE"
	ReasonTrustBelowPolicy      ReasonCode = "TRUST_BELOW_POLICY"
	ReasonRiskTooHigh           ReasonCode = "RISK_TOO_HIGH"
	ReasonPolicyDeny            ReasonCode = "POLICY_DENY"
	ReasonDependencyUnavailable ReasonCode = "DEPENDENCY_UNAVAILABLE"
)

// SubjectRef identifies a subject (actor or target) as actor_identity_id +
// operation_key_id (RM2-D2 §37 / RM2-00B §2.1).
type SubjectRef struct {
	IdentityID     string `json:"identity_id"`
	OperationKeyID string `json:"operation_key_id,omitempty"`
}

// ResourceRef identifies the resource an action targets.
type ResourceRef struct {
	ResourceID string `json:"resource_id"`
	Domain     string `json:"domain,omitempty"`
}

// TypedAuthorizationRequest is the core protocol object presented to
// AuthorityRuntime.AuthorizeTyped (RM2-D2 §29 / RM2-00B §2.1).
type TypedAuthorizationRequest struct {
	OperationID [32]byte
	ActionType  ActionType
	Actor       SubjectRef
	Resource    ResourceRef
	Target      *SubjectRef
	Envelope    canonical.SignedOperationEnvelope
	RequestedAt time.Time
}

// EnvelopeRef is a compact canonical pointer into a SignedOperationEnvelope
// that an authority_snapshots row records so auditors can rebuild the signing
// base from the snapshot alone.
type EnvelopeRef struct {
	ProtocolVersion string
	OperationID     string
	Action          string
	KeyStateSeq     string
	CapabilityEpoch string
}
