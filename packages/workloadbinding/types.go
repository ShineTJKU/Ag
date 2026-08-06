// Package workloadbinding implements the AegisTrust V2.4 service identity and
// API security foundation (WP4):
//
//   - WorkloadBinding: OrganizationIdentity -> ServiceBinding -> WorkloadInstance
//     -> CapabilityEpoch (D-06; 00 doc §70.2)
//   - mTLS verification (TLS 1.3 + client certificate; GAP-R6 handling): the
//     verification chain is a NEW issue/verify path, so there is now a concrete
//     verification contract instead of "mTLS current unknown".
//   - SignedServiceRequest for high-risk operations (request_id/operation_id/
//     caller_binding_id/caller_key_epoch/capability_epoch/nonce/sequence_number/
//     timestamp/body_hash/context_hash/signature) (D-07; §70.3).
//   - Rate limiting at user/Binding/Organization/IP layers (§70.5).
//   - Management plane isolation + MFA + dual-approval (§70.4, §71).
//   - AuditEvent with deterministic field redaction (脱敏) (§70.5, 06 V-API).
//
// The package is a pure, deterministic library with no database or chain
// coupling. It is the off-chain authority for service identity decisions and
// emits deterministic hashes (via the aegisdrive/canonical envelope) that can
// be anchored on-chain as cross-subject trust evidence. mTLS transport
// termination remains an infrastructure concern; this package verifies the
// binding invariants over a parsed client certificate subject (GAP-R6).
package workloadbinding

// =============================================================================
// Status enumerations (V2.4 service identity state machines)
// =============================================================================

// OrganizationStatus is the OrganizationIdentity lifecycle.
type OrganizationStatus string

const (
	OrgActive    OrganizationStatus = "ACTIVE"
	OrgSuspended OrganizationStatus = "SUSPENDED"
	OrgRevoked   OrganizationStatus = "REVOKED"
	OrgRetired   OrganizationStatus = "RETIRED"
)

// ServiceBindingStatus is the ServiceBinding lifecycle (workload registration).
type ServiceBindingStatus string

const (
	ServiceBindingActive    ServiceBindingStatus = "ACTIVE"
	ServiceBindingSuspended ServiceBindingStatus = "SUSPENDED"
	ServiceBindingRevoked   ServiceBindingStatus = "REVOKED"
	ServiceBindingRetired   ServiceBindingStatus = "RETIRED"
)

// WorkloadInstanceStatus is the WorkloadInstance lifecycle (one running unit).
type WorkloadInstanceStatus string

const (
	WorkloadActive    WorkloadInstanceStatus = "ACTIVE"
	WorkloadSuspended WorkloadInstanceStatus = "SUSPENDED"
	WorkloadRevoked   WorkloadInstanceStatus = "REVOKED"
	WorkloadRetired   WorkloadInstanceStatus = "RETIRED"
)

// CapabilityStatus is the CapabilitySlot/CapabilityEpoch lifecycle (§6.3).
type CapabilityStatus string

const (
	CapabilityProposed  CapabilityStatus = "PROPOSED"
	CapabilityActive    CapabilityStatus = "ACTIVE"
	CapabilityExhausted CapabilityStatus = "EXHAUSTED"
	CapabilityVerified  CapabilityStatus = "VERIFY_ONLY"
	CapabilitySuspended CapabilityStatus = "SUSPENDED"
	CapabilityRetired   CapabilityStatus = "RETIRED"
	CapabilityRevoked   CapabilityStatus = "REVOKED"
	CapabilityConflict  CapabilityStatus = "CONFLICTED"
)

// CapabilityType is the capability kind used for capability isolation and
// escalation checks (§6.4). The empty string means "no capability granted".
type CapabilityType string

const (
	CapabilityUnspecified       CapabilityType = ""
	CapabilityOtaPublish        CapabilityType = "OTA_PUBLISH"
	CapabilityOtaAuthorize      CapabilityType = "OTA_AUTHORIZE"
	CapabilityOtaOrchestrate    CapabilityType = "OTA_ORCHESTRATE"
	CapabilityOtaExecute        CapabilityType = "OTA_EXECUTE"
	CapabilityEcuAttest         CapabilityType = "ECU_ATTEST"
	CapabilityDigitalKeyUse     CapabilityType = "DIGITAL_KEY_USE"
	CapabilityV2xBroadcast      CapabilityType = "V2X_BROADCAST"
	CapabilityV2xPseudonymIssue CapabilityType = "V2X_PSEUDONYM_ISSUE"
	CapabilityV2xEventAttest    CapabilityType = "V2X_EVENT_ATTEST"
	CapabilityV2xDisputeResolve CapabilityType = "V2X_DISPUTE_RESOLVE"
	CapabilityAuditDecide       CapabilityType = "AUDIT_DECIDE"
	CapabilityAdmin             CapabilityType = "ADMIN"
	CapabilityLegitimacyRevoke  CapabilityType = "LEGITIMACY_REVOKE"
	CapabilityContractUpgrade   CapabilityType = "CONTRACT_UPGRADE"
	CapabilityRecoveryFinalize  CapabilityType = "RECOVERY_FINALIZE"
)

// =============================================================================
// Core identity binding objects (§70.2)
// =============================================================================

// OrganizationIdentity is the root actor. Not a "service identity" by itself:
// a Kubernetes pod name, IP address, host name or API key alone must never be
// treated as a service identity (§70.2).
type OrganizationIdentity struct {
	OrganizationID string
	Name           string
	Status         OrganizationStatus
	// RootKeyEphemeral is informational only; control keys live in the
	// identity/lifecycle packages (WP2). This field records the current
	// identity epoch as seen by the service identity layer so epochs are not
	// silently reused.
	IdentityEpoch uint64
}

// ServiceBinding couples an Organization to a service (workload family).
// It carries the binding-level epoch and verification key fingerprint.
type ServiceBinding struct {
	ServiceBindingID string
	OrganizationID   string
	ServiceName      string
	Status           ServiceBindingStatus
	// VerificationKeyFingerprint is the SHA-256 fingerprint (hex) of the
	// workload's bond verification public key.
	VerificationKeyFingerprint string
	BindingEpoch               uint64
}

// WorkloadInstance is one concrete running unit under a ServiceBinding.
// The mTLS client certificate subject is bound to a WorkloadInstance via the
// InstanceID (GAP-R6): a presented client cert must name this instance.
type WorkloadInstance struct {
	WorkloadInstanceID string
	ServiceBindingID   string
	// InstanceName is e.g. "cloud-api", "digital-key-worker". It must not be
	// treated as the identity; WorkloadInstanceID (a registry-assigned id) is.
	InstanceName string
	// ClientSubjectDN is the expected mTLS client certificate subject
	// distinguished name (X.509). The mTLS verify chain requires the presented
	// certificate to have exactly this subject (GAP-R6 issue/verify link).
	ClientSubjectDN string
	Status          WorkloadInstanceStatus
}

// CapabilityEpoch is the per-instance capability grant (a view into
// CapabilitySlot at an epoch). It gates which operations the workload may
// perform and is compared against the SignedServiceRequest.capability_epoch.
type CapabilityEpoch struct {
	CapabilityID       string
	WorkloadInstanceID string
	BindingID          string
	Type               CapabilityType
	Epoch              uint64
	// ActionScopeBitmap is the operation-scope bitmap (§6.3 action_scope_bitmap).
	ActionScopeBitmap uint64
	// VehicleScopeRoot / ECUScopeRoot / ObjectScopeRoot are scope roots (hashes)
	// restricting the objects the capability may act on. Empty means "unrestricted
	// within the operation scope bitmap".
	VehicleScopeRoot string
	ECUScopeRoot     string
	ObjectScopeRoot  string
	// MaximumOperations bounds the number of operations (0 = unlimited).
	MaximumOperations uint32
	// RequiredTrustTier is the minimum trust tier (0..255) required to use the
	// capability (aligned with packages/trust risk 0..255).
	RequiredTrustTier uint8
	// ValidUntilUnix is the epoch-expiry as unix seconds (0 = no expiry).
	ValidUntilUnix int64
	Status         CapabilityStatus
	// ExhaustedAt / UsedOperations track operation budget (sat down at EXHAUSTED).
	UsedOperations uint32
}

// CapabilitySlot mirrors 00 doc §6.3.
type CapabilitySlot struct {
	SubjectID           string
	BindingID           string
	CapabilityType      CapabilityType
	ActiveEpoch         uint64
	VerificationKeyHash string
	VerificationRoot    string
	NextRootCommitment  string
	VehicleScopeRoot    string
	ECUScopeRoot        string
	ObjectScopeRoot     string
	ActionScopeBitmap   uint64
	MaximumOperations   uint32
	RequiredTrustTier   uint8
	ActivationBlock     uint64
	ValidUntil          int64
	PolicyVersion       uint32
	Status              CapabilityStatus
}

// =============================================================================
// SignedServiceRequest (§70.3)
// =============================================================================

// SignedServiceRequest is the high-risk request envelope. Verification of all
// fields is performed by (VerifySignedServiceRequest); the signature field is
// opaque to this package (the actual ECDSA verification is the caller's
// responsibility and must also be verified per the crypto registry).
type SignedServiceRequest struct {
	RequestID       string
	OperationID     string
	CallerBindingID string
	CallerKeyEpoch  uint64
	CapabilityEpoch uint64
	Nonce           string
	SequenceNumber  uint64
	TimestampUnix   int64
	BodyHash        string
	ContextHash     string
	Signature       string
	// PresentedMTLSSubjectDN is the X.509 subject DN from the mTLS handshake.
	// It is used for the "mTLS identity matches signature subject" check (§70.3).
	PresentedMTLSSubjectDN string
}

// =============================================================================
// Error taxonomy
// =============================================================================

// ErrorKind enumerates the fail-closed verification failures so callers can
// map them to stable HTTP error codes without leaking secrets.
type ErrorKind string

const (
	ErrKindNone                 ErrorKind = ""
	ErrKindMissingField         ErrorKind = "WORKLOAD_REQUEST_MISSING_FIELD"
	ErrKindUnknownOrganization  ErrorKind = "WORKLOAD_UNKNOWN_ORGANIZATION"
	ErrKindUnknownBinding       ErrorKind = "WORKLOAD_UNKNOWN_BINDING"
	ErrKindUnknownInstance      ErrorKind = "WORKLOAD_UNKNOWN_INSTANCE"
	ErrKindInactiveBinding      ErrorKind = "WORKLOAD_INACTIVE_BINDING"
	ErrKindInactiveInstance     ErrorKind = "WORKLOAD_INACTIVE_INSTANCE"
	ErrKindInactiveCapability   ErrorKind = "WORKLOAD_INACTIVE_CAPABILITY"
	ErrKindCapabilityMissing    ErrorKind = "WORKLOAD_CAPABILITY_DENIED"
	ErrKindBadTimestamp         ErrorKind = "WORKLOAD_TIMESTAMP_STALE"
	ErrKindNonceReplay          ErrorKind = "WORKLOAD_NONCE_REPLAY"
	ErrKindSequenceRollback     ErrorKind = "WORKLOAD_SEQUENCE_REGRESSED"
	ErrKindBodyHashMismatch     ErrorKind = "WORKLOAD_BODY_HASH_MISMATCH"
	ErrKindScopeMismatch        ErrorKind = "WORKLOAD_SCOPE_MISMATCH"
	ErrKindMTLSIdentityMismatch ErrorKind = "WORKLOAD_MTLS_IDENTITY_MISMATCH"
	ErrKindRateLimited          ErrorKind = "WORKLOAD_RATE_LIMITED"
	ErrKindMFARequired          ErrorKind = "WORKLOAD_MFA_REQUIRED"
	ErrKindDualApprovalRequired ErrorKind = "WORKLOAD_DUAL_APPROVAL_REQUIRED"
	ErrKindCapabilityConfined   ErrorKind = "CAPABILITY_CONFINED" // §6.4 isolation
	ErrKindRequestSignature     ErrorKind = "REQUEST_SIGNATURE_INVALID"
)

// Error is a fail-closed verification failure. PublicMessage is deliberately
// a generic, redacted description so callers can expose it without leaking
// internal details (error redaction §70.5 / 06 V-API "错误脱敏").
type Error struct {
	Kind           ErrorKind
	PublicMessage  string
	InternalDetail string // NEVER expose to an untrusted client.
}

// Error implements the error interface.
func (e *Error) Error() string {
	return string(e.Kind)
}

// Redacted returns the client-safe message (PublicMessage only).
func (e *Error) Redacted() string {
	return e.PublicMessage
}

func ferr(kind ErrorKind, public, internal string) *Error {
	return &Error{Kind: kind, PublicMessage: public, InternalDetail: internal}
}
