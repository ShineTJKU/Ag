// capability.go implements the V2.9.1 capability / purpose-key objects (6.5):
// DomainCapabilityEpoch and DomainUseKeyEpoch. Permission state is separated
// from purpose keys (6.5 / 6.2): the capability epoch expresses scope, quota
// and policy; a use-key epoch is created only when a business actually needs a
// distinct short-lived signing / agreement / pseudonym key. The historical
// mixed CapabilityKeyEpoch is kept only as a migration alias and is never
// created by new code (6.5).
//
// Slice A acceptance point 3 (CapabilityEpoch independent) is satisfied here:
// a capability epoch may exist, be revoked or suspended independently of the
// lifetime of its associated use-key epoch.
package identityfoundation

import "fmt"

// DomainCapabilityEpoch is a permission/scope/quota/policy object (6.5). It
// does NOT carry a private key.
type DomainCapabilityEpoch struct {
	CapabilityEpochID    string
	DomainID             DomainType
	SubjectID            string
	BindingID            string
	BindingEpoch         uint64
	DomainEpoch          uint64

	CapabilityType        string
	OrganizationScopeRoot string
	VehicleScopeRoot      string
	ECUScopeRoot          string
	ObjectScopeRoot       string
	ActionScopeBitmap     uint64

	MaximumOperations     uint32
	MinimumTrustTier      uint8
	MinimumLegitimacyState string

	GovernanceProjectionRoot string
	QualificationRoot        string
	RestrictionRoot          string
	PolicyEpoch              uint64

	ValidFrom       uint64
	ValidUntil      uint64
	Status          CapabilityStatus
}

// ActivationRequirement is the set of upstream states a
// DomainCapabilityEpoch must satisfy to ACTIVE (6.5 activation condition).
type ActivationRequirement struct {
	KeriVerified       bool
	ProjectionFinal   bool
	BindingActive     bool
	ScopeValid        bool
	PolicyActive      bool
	NoBlockingRestriction bool
	ApprovalsSatisfied    bool
}

// Activate attempts to activate the capability epoch. It requires every
// upstream state in the 6.5 activation condition; a single missing condition
// fails closed (no partial activation).
func (c *DomainCapabilityEpoch) Activate(req ActivationRequirement) error {
	if c.Status != CapProposed && c.Status != "" {
		return fmt.Errorf("identityfoundation: only a proposed capability epoch can be activated (got %s)", c.Status)
	}

	if c.CapabilityType == "" || c.BindingID == "" {
		return fmt.Errorf("identityfoundation: capability type and binding id are required")
	}
	if !req.KeriVerified {
		return fmt.Errorf("identityfoundation: activation requires KeriKeyStateRef VERIFIED")
	}
	if !req.ProjectionFinal {
		return fmt.Errorf("identityfoundation: activation requires GovernanceProjection FINALIZED")
	}
	if !req.BindingActive {
		return fmt.Errorf("identityfoundation: activation requires BindingKeySet ACTIVE")
	}
	if !req.ScopeValid {
		return fmt.Errorf("identityfoundation: activation requires valid capability scope")
	}
	if !req.PolicyActive {
		return fmt.Errorf("identityfoundation: activation requires active policy")
	}
	if req.NoBlockingRestriction {
		return fmt.Errorf("identityfoundation: activation requires no blocking restriction")
	}
	if !req.ApprovalsSatisfied {
		return fmt.Errorf("identityfoundation: activation requires required approvals")
	}
	c.Status = CapActive
	return nil
}

// Revoke marks the capability REVOKED. Downstream permits/allocations
// referencing it lose eligibility (must be consumed by authorization layer).
func (c *DomainCapabilityEpoch) Revoke() error {
	if c.Status == CapRevoked {
		return fmt.Errorf("identityfoundation: capability already revoked")
	}
	c.Status = CapRevoked
	return nil
}

// Suspend marks the capability SUSPENDED until revoked or restored.
func (c *DomainCapabilityEpoch) Suspend() error {
	if c.Status != CapActive {
		return fmt.Errorf("identityfoundation: only active capability can be suspended (got %s)", c.Status)
	}
	c.Status = CapSuspended
	return nil
}

// Restrict downgrades an active capability to VERIFY_ONLY.
func (c *DomainCapabilityEpoch) Restrict() error {
	if c.Status != CapActive {
		return fmt.Errorf("identityfoundation: only active capability can be restricted (got %s)", c.Status)
	}
	c.Status = CapVerifyOnly
	return nil
}

// Retire marks the capability RETIRED after its valid window ends.
func (c *DomainCapabilityEpoch) Retire() error {
	c.Status = CapRetired
	return nil
}

// DomainUseKeyEpoch is an optional, purpose-separated business key (6.5 K2).
// It references a capability epoch but is NOT the permission itself.
type DomainUseKeyEpoch struct {
	UseKeyEpochID      string
	DomainID           DomainType
	BindingID          string
	CapabilityEpochID  string
	KeyPurpose         UseKeyPurpose
	PublicKeyHash      string
	AlgorithmID        uint16
	NextEpochCommitment string
	ValidFrom          uint64
	ValidUntil         uint64
	Status             UseKeyStatus
}

// Activate marks the use-key ACTIVE, requiring a referenced capability epoch.
// Purpose keys and the capability permission are kept separate (6.2/6.5).
func (uk *DomainUseKeyEpoch) Activate() error {
	if uk.Status != "" && uk.Status != UseKeyVerifyOnly {
		return fmt.Errorf("identityfoundation: use-key cannot be activated from status %s", uk.Status)
	}
	if uk.CapabilityEpochID == "" {
		return fmt.Errorf("identityfoundation: use-key epoch must reference a capability epoch")
	}
	if uk.PublicKeyHash == "" {
		return fmt.Errorf("identityfoundation: use-key epoch requires a public key hash")
	}
	uk.Status = UseKeyActive
	return nil
}

// Revoke retires the purpose key immediately.
func (uk *DomainUseKeyEpoch) Revoke() error {
	if uk.Status == UseKeyRevoked {
		return fmt.Errorf("identityfoundation: use-key already revoked")
	}
	uk.Status = UseKeyRevoked
	return nil
}

// Retire marks the purpose key RETIRED at end of its valid window.
func (uk *DomainUseKeyEpoch) Retire() error {
	uk.Status = UseKeyRetired
	return nil
}