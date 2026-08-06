package workloadbinding

import (
	"strings"
	"time"
)

// VerifyOptions carries the server-side context for verifying a
// SignedServiceRequest (§70.3). SignatureCheckFunc must verify the signature
// over the canonical signing base; it returns the operation scope bitmap and
// scope roots that the signed message is bound to, which are then compared
// against the granted capability (operation scope consistency §70.3).
type VerifyOptions struct {
	// Store resolves the binding/capability/instance/org objects.
	Store WorkloadStore
	// Now is the server clock (injectable for deterministic tests).
	Now time.Time
	// MaxClockSkew is the allowed timestamp skew (default 5 minutes).
	MaxClockSkew time.Duration
	// SignatureCheckFunc verifies the cryptographic signature. It receives the
	// request plus the resolved verification key fingerprint/binding and must
	// verify the signature over the canonical base. It returns the signed
	// operation scope bitmap and scope roots the message is bound to.
	SignatureCheckFunc func(req *SignedServiceRequest, binding *ServiceBinding, instance *WorkloadInstance) (signedScopeBitmap uint64, signedVehicleScopeRoot, signedECUScopeRoot, signedObjectScopeRoot string, err error)
}

// VerifyDecision is the outcome of a successful (or failed) SignedServiceRequest
// verification.
type VerifyDecision struct {
	Ok           bool
	Err          *Error
	Binding      *ServiceBinding
	Instance     *WorkloadInstance
	Capability   *CapabilityEpoch
	Organization *OrganizationIdentity
	// ConsumedCallerState is the post-verification caller state to persist
	// (nonce marked used, sequence advanced) when Ok is true.
	ConsumedCallerState *CallerState
}

func defaultVerifyOptions(opts VerifyOptions) VerifyOptions {
	if opts.MaxClockSkew == 0 {
		opts.MaxClockSkew = 5 * time.Minute
	}
	return opts
}

// VerifySignedServiceRequest performs the full §70.3 service-side checks,
// fail-closed. This is the heart of WP4's high-risk request signing protection.
//
// Order of checks (all must pass):
//  1. required fields present
//  2. caller binding exists, belongs to an ACTIVE org, and is ACTIVE
//  3. workload instance exists, is ACTIVE, and its ServiceBindingID matches
//  4. capability exists for the instance, is ACTIVE, and its Epoch matches the
//     request capability_epoch
//  5. timestamp within the freshness window (fails closed on clock skew)
//  6. nonce not previously used
//  7. sequence_number strictly greater than the last seen (no rollback)
//  8. body_hash non-empty and (caller check) consistent
//  9. signature verification (caller-provided crypto) + signed scope matches the
//     granted capability (operation scope consistency)
//  10. mTLS identity matches the signature subject: presented mTLS subject DN ==
//     instance's client subject DN (GAP-R6)
//
// On success the caller must persist ConsumedCallerState so replay is truly
// blocked; on failure the caller must not persist anything (and should record
// an AuditEvent separately).
func VerifySignedServiceRequest(opts VerifyOptions, req *SignedServiceRequest) *VerifyDecision {
	opts = defaultVerifyOptions(opts)
	d := &VerifyDecision{Ok: false}

	if req == nil {
		d.Err = ferr(ErrKindMissingField, "request is missing", "nil request")
		return d
	}
	// 1. required fields
	if strings.TrimSpace(req.RequestID) == "" || strings.TrimSpace(req.OperationID) == "" ||
		strings.TrimSpace(req.CallerBindingID) == "" || strings.TrimSpace(req.Nonce) == "" ||
		strings.TrimSpace(req.Signature) == "" || strings.TrimSpace(req.BodyHash) == "" {
		d.Err = ferr(ErrKindMissingField, "request is missing required fields", "missing SignedServiceRequest field")
		return d
	}

	store := opts.Store

	// 2. binding + org
	binding, err := store.LoadServiceBinding(req.CallerBindingID)
	if err != nil {
		d.Err = ferr(ErrKindUnknownBinding, "unknown service binding", err.Error())
		return d
	}
	if binding.Status != ServiceBindingActive {
		d.Err = ferr(ErrKindInactiveBinding, "service binding is not active", "binding status "+string(binding.Status))
		return d
	}
	org, err := store.LoadOrganization(binding.OrganizationID)
	if err != nil {
		d.Err = ferr(ErrKindUnknownOrganization, "unknown organization", err.Error())
		return d
	}
	if org.Status != OrgActive {
		d.Err = ferr(ErrKindInactiveBinding, "organization is not active", "org status "+string(org.Status))
		return d
	}
	if binding.BindingEpoch != req.CallerKeyEpoch {
		d.Err = ferr(ErrKindRequestSignature, "caller key epoch does not match binding epoch", "epoch mismatch")
		return d
	}
	d.Organization = org

	// 3. instance + binding consistency
	instance, err := LoadWorkloadInstanceForBinding(store, req.CallerBindingID)
	if err != nil {
		d.Err = ferr(ErrKindUnknownInstance, "unknown workload instance for binding", err.Error())
		return d
	}
	if instance.ServiceBindingID != req.CallerBindingID {
		d.Err = ferr(ErrKindInactiveInstance, "instance is not bound to the caller binding", "instance binding mismatch")
		return d
	}
	if instance.Status != WorkloadActive {
		d.Err = ferr(ErrKindInactiveInstance, "workload instance is not active", "instance status "+string(instance.Status))
		return d
	}
	d.Instance = instance

	// 4. capability + epoch
	capability, err := LoadCapabilityForBinding(store, req.CallerBindingID, req.CapabilityEpoch)
	if err != nil {
		d.Err = ferr(ErrKindInactiveCapability, "no active capability for the requested epoch", err.Error())
		return d
	}
	if capability.Status != CapabilityActive {
		d.Err = ferr(ErrKindInactiveCapability, "capability is not active", "capability status "+string(capability.Status))
		return d
	}
	if capability.Epoch != req.CapabilityEpoch {
		d.Err = ferr(ErrKindInactiveCapability, "capability epoch mismatch", "epoch mismatch")
		return d
	}
	if capability.ValidUntilUnix != 0 && capability.ValidUntilUnix < opts.Now.Unix() {
		d.Err = ferr(ErrKindInactiveCapability, "capability has expired", "capability expired")
		return d
	}
	d.Capability = capability

	// 5. timestamp freshness
	skewA := opts.Now.Sub(time.Unix(req.TimestampUnix, 0))
	if skewA < 0 {
		skewA = -skewA
	}
	if req.TimestampUnix <= 0 || skewA > opts.MaxClockSkew {
		d.Err = ferr(ErrKindBadTimestamp, "request timestamp is outside the allowed freshness window", "clock skew")
		return d
	}

	// 6+7. nonce replay + sequence rollback
	state, err := store.LoadCallerState(req.CallerBindingID)
	if err != nil {
		d.Err = ferr(ErrKindRequestSignature, "failed to load caller state", err.Error())
		return d
	}
	if state.SeenNonces == nil {
		state.SeenNonces = map[string]bool{}
	}
	if state.SeenNonces[req.Nonce] {
		d.Err = ferr(ErrKindNonceReplay, "nonce has already been used", "nonce replay")
		return d
	}
	if req.SequenceNumber <= state.LastSequence {
		d.Err = ferr(ErrKindSequenceRollback, "sequence_number has regressed", "sequence rollback")
		return d
	}

	// 8. body hash consistency (caller may further verify the actual bytes;
	// here we enforce it is present and non-empty — the actual hash computed
	// over the request body must match BodyHash, handled by the caller via
	// SignatureCheckFunc result binding; we additionally validate it parses).
	if !isHexish(req.BodyHash) {
		d.Err = ferr(ErrKindBodyHashMismatch, "request body hash is malformed", "body hash not hex")
		return d
	}

	// 10. mTLS identity matches signature subject (GAP-R6) — check BEFORE
	// consuming caller state so a rejected request does not advance sequence.
	if !strings.EqualFold(strings.TrimSpace(req.PresentedMTLSSubjectDN), strings.TrimSpace(instance.ClientSubjectDN)) {
		d.Err = ferr(ErrKindMTLSIdentityMismatch, "mTLS client identity does not match the workload binding", "mTLS subject mismatch")
		return d
	}

	// 9. signature check + signed scope vs granted capability.
	signedScope, sVeh, sEcu, sObj, serr := opts.SignatureCheckFunc(req, binding, instance)
	if serr != nil {
		d.Err = ferr(ErrKindRequestSignature, "request signature is invalid", serr.Error())
		return d
	}
	// Capability confined check (§6.4): when a capability grants no operation
	// scope (empty ActionScopeBitmap) but the request claims a nonzero signed
	// scope, the operation is confined and must be rejected regardless of any
	// other gate.
	if capability.ActionScopeBitmap == 0 && signedScope != 0 {
		d.Err = ferr(ErrKindCapabilityConfined, "capability is confined and does not authorize this operation", "empty granted scope but nonzero signed scope")
		return d
	}
	// operation scope consistency (§70.3): the signed scope must not exceed the
	// granted capability. Capability escalation (V-API).
	if signedScope&capability.ActionScopeBitmap != signedScope {
		d.Err = ferr(ErrKindScopeMismatch, "signed operation scope exceeds granted capability", "scope escalation")
		return d
	}
	// A capability gated behind a required trust tier still needs the request to
	// claim a granted operation scope.
	if capability.RequiredTrustTier > 0 && signedScope == 0 {
		d.Err = ferr(ErrKindScopeMismatch, "request does not select a granted operation scope", "empty signed scope for tier-gated capability")
		return d
	}
	if sVeh != "" && capability.VehicleScopeRoot != "" && sVeh != capability.VehicleScopeRoot {
		d.Err = ferr(ErrKindScopeMismatch, "signed vehicle scope does not match granted scope root", "vehicle scope mismatch")
		return d
	}
	if sEcu != "" && capability.ECUScopeRoot != "" && sEcu != capability.ECUScopeRoot {
		d.Err = ferr(ErrKindScopeMismatch, "signed ECU scope does not match granted scope root", "ECU scope mismatch")
		return d
	}
	if sObj != "" && capability.ObjectScopeRoot != "" && sObj != capability.ObjectScopeRoot {
		d.Err = ferr(ErrKindScopeMismatch, "signed object scope does not match granted scope root", "object scope mismatch")
		return d
	}

	// Optionally consume an operation budget.
	if capability.MaximumOperations > 0 {
		if capability.UsedOperations >= capability.MaximumOperations {
			d.Err = ferr(ErrKindInactiveCapability, "capability operation budget is exhausted", "capability exhausted")
			return d
		}
		capability.UsedOperations++
		if capability.UsedOperations >= capability.MaximumOperations {
			capability.Status = CapabilityExhausted
		}
		if err := store.SaveCapability(capability); err != nil {
			d.Err = ferr(ErrKindRequestSignature, "failed to persist capability budget", err.Error())
			return d
		}
	}

	// Consume caller state (advance sequence + mark nonce used). This is the
	// authoritative anti-replay / anti-rollback commit point.
	state.SeenNonces[req.Nonce] = true
	if req.SequenceNumber > state.LastSequence {
		state.LastSequence = req.SequenceNumber
	}
	state.LastTimestampUnix = req.TimestampUnix
	if err := store.SaveCallerState(req.CallerBindingID, state); err != nil {
		d.Err = ferr(ErrKindRequestSignature, "failed to persist caller state", err.Error())
		return d
	}

	d.Ok = true
	d.ConsumedCallerState = state
	return d
}

// isHexish reports whether s is a non-empty ASCII hex string.
func isHexish(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}
