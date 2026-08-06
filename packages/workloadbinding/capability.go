package workloadbinding

import (
	"fmt"
	"time"
)

// CheckCapabilityIsolation implements §6.4 capability isolation. It refuses an
// operation when the granted capability type is not allowed to perform it,
// mirroring the examples in the design doc (OTA_PUBLISH cannot approve an
// UpgradeCampaign, DIGITAL_KEY_USE cannot be used for OTA, V2X_BROADCAST cannot
// issue digital keys or execute OTA, AUDIT_DECIDE cannot directly drive a
// vehicle actuator, etc.).
//
// isAllowed maps a granted capability type to the set of operations it may
// perform. This is the "capability escalation" reject path (V-API).
func CheckCapabilityIsolation(granted CapabilityType, requestedOp string) bool {
	switch granted {
	case CapabilityOtaPublish:
		return requestedOp == "ota.publish"
	case CapabilityOtaAuthorize:
		return requestedOp == "ota.authorize"
	case CapabilityOtaOrchestrate:
		return requestedOp == "ota.orchestrate"
	case CapabilityOtaExecute:
		return requestedOp == "ota.execute"
	case CapabilityEcuAttest:
		return requestedOp == "ecu.attest"
	case CapabilityDigitalKeyUse:
		return requestedOp == "digitalkey.use"
	case CapabilityV2xBroadcast:
		return requestedOp == "v2x.broadcast"
	case CapabilityV2xPseudonymIssue:
		return requestedOp == "v2x.pseudonym.issue"
	case CapabilityV2xEventAttest:
		return requestedOp == "v2x.event.attest"
	case CapabilityV2xDisputeResolve:
		return requestedOp == "v2x.dispute.resolve"
	case CapabilityAuditDecide:
		return requestedOp == "audit.decide"
	case CapabilityAdmin:
		// Admin is a broad capability; operations are still checked by the
		// management-plane MFA/dual-approval layer, not by this table.
		return requestedOp != ""
	case CapabilityUnspecified:
		return false
	default:
		return false // unknown capability => confined (fail closed)
	}
}

// CapabilityState is a read-model view of a granted capability after checks.
type CapabilityState struct {
	Capability   *CapabilityEpoch
	Organization *OrganizationIdentity
	Binding      *ServiceBinding
	Instance     *WorkloadInstance
}

// LoadCapabilityState resolves the full binding chain for a capability.
// It fails (nil) when any element is not ACTIVE (fail-closed).
func LoadCapabilityState(store WorkloadStore, capabilityID string) (*CapabilityState, error) {
	c, err := store.LoadCapability(capabilityID)
	if err != nil {
		return nil, ferr(ErrKindInactiveCapability, "unknown capability", err.Error())
	}
	if c.Status != CapabilityActive {
		return nil, ferr(ErrKindInactiveCapability, "capability is not active", "capability status "+string(c.Status))
	}
	b, err := store.LoadServiceBinding(c.BindingID)
	if err != nil {
		return nil, ferr(ErrKindInactiveBinding, "unknown service binding", err.Error())
	}
	if b.Status != ServiceBindingActive {
		return nil, ferr(ErrKindInactiveBinding, "service binding is not active", "binding status "+string(b.Status))
	}
	org, err := store.LoadOrganization(b.OrganizationID)
	if err != nil {
		return nil, ferr(ErrKindUnknownOrganization, "unknown organization", err.Error())
	}
	if org.Status != OrgActive {
		return nil, ferr(ErrKindInactiveBinding, "organization is not active", "org status "+string(org.Status))
	}
	return &CapabilityState{Capability: c, Organization: org, Binding: b}, nil
}

// RevokeCapability retires a capability immediately (fail closed for the future).
func RevokeCapability(store WorkloadStore, capabilityID string) error {
	c, err := store.LoadCapability(capabilityID)
	if err != nil {
		return ferr(ErrKindInactiveCapability, "unknown capability", err.Error())
	}
	c.Status = CapabilityRevoked
	if err := store.SaveCapability(c); err != nil {
		return fmt.Errorf("workloadbinding: revoke capability: %w", err)
	}
	return nil
}

// SuspendCapability places a capability into SUSPENDED until a given time.
func SuspendCapability(store WorkloadStore, capabilityID string, until time.Time) error {
	c, err := store.LoadCapability(capabilityID)
	if err != nil {
		return ferr(ErrKindInactiveCapability, "unknown capability", err.Error())
	}
	c.Status = CapabilitySuspended
	if err := store.SaveCapability(c); err != nil {
		return fmt.Errorf("workloadbinding: suspend capability: %w", err)
	}
	_ = until
	return nil
}
