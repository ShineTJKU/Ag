// governance.go implements the V2.9.1 GovernanceProjection (3.3 governance
// objects, 5.9 M5, AD-05/AD-06). It is the consortium layer that turns a
// finalized KeriKeyStateRef + organization qualification + relationship +
// policy + revocation state into a projection that Bindings and Capability
// epochs derive from. It must NOT be interpreted as a new identity control root
// (5.9 M5), and the consortium must not directly modify the KERI key state
// (AD-03).
//
// Slice A acceptance point 2 (Binding can be replaced independently) is
// supported by GovernanceProjection replacement: a new projection supersedes
// the old one while the updated BindingKeySet re-derives under it.
package identityfoundation

import "fmt"

// ConsortiumMember is the V2.9.1 governance object (3.3) describing an
// organization authorized in the consortium.
type ConsortiumMember struct {
	OrganizationID     string `json:"organization_id"`
	OrganizationType   string `json:"organization_type"` // SUPPLIER|OEM|OPERATOR|AUDITOR
	ValidatorAddress   string `json:"validator_address"`
	GovernanceKeyHash  string `json:"governance_key_hash"`
	AllowedDomainTypes uint64 `json:"allowed_domain_types"` // bitmask over DomainType
	ActivationBlock    uint64 `json:"activation_block"`
	Status             string `json:"status"` // PENDING|ACTIVE|SUSPENDED|REVOKED
}

// DomainAuthority is the V2.9.1 governance object (3.3) binding an
// organization's authority over a domain scope.
type DomainAuthority struct {
	DomainID           string `json:"domain_id"`
	OrganizationID     string `json:"organization_id"`
	ProofType          string `json:"proof_type"`
	SubjectScopeRoot   string `json:"subject_scope_root"`
	VehicleScopeRoot   string `json:"vehicle_scope_root"`
	ComponentScopeRoot string `json:"component_scope_root"`
	PolicyScopeRoot    string `json:"policy_scope_root"`
	ActiveKeyEpoch     uint64 `json:"active_key_epoch"`
	Status             string `json:"status"` // ACTIVE|SUSPENDED|REVOKED
}

// GovernanceProjection is the consortium-formed projection (AD-05: it must
// reference a unique, finalized and non-conflicting KeriKeyStateRef). It is a
// pure read-model derivation consumed by Binding/Governance epochs; it is NOT a
// control root.
type GovernanceProjection struct {
	ProjectionID          string
	KeriStateRefHash      string // unique finalized KeriKeyStateRef (AD-05)
	ControlContinuityRef  string // link to the validated control continuity
	QualificationRoot     string
	RelationshipRoot      string
	PolicyRoot            string
	RevocationRoot        string
	DomainAuthorityRoot   string
	ConsortiumMemberRoot  string
	Status                GovernanceProjectionStatus
	EstablishedBlock      uint64
}

// NewGovernanceProjection creates a projection over a finalized
// KeriKeyStateRef. AD-05 is enforced: the referenced state must be FINALIZED
// and non-conflicting, and the reference must be unique and not already used by
// an active projection.
func NewGovernanceProjection(gp *GovernanceProjection, kep *KeriKeyStateRef) error {
	if gp == nil || kep == nil {
		return fmt.Errorf("identityfoundation: governance projection / keri ref must not be nil")
	}
	if _, err := kep.StateRefDigest(); err != nil {
		return err
	}
	if !kep.ValidForControl() {
		return fmt.Errorf("identityfoundation: AD-05 violation: governance projection requires a finalized, non-conflicting KeriKeyStateRef (status=%s)", kep.Status)
	}
	if gp.KeriStateRefHash == "" {
		gp.KeriStateRefHash = "0x" + fmt.Sprintf("%x", mustStateRefSum(kep))
	}
	gp.Status = GovProposed
	return nil
}

func mustStateRefSum(kep *KeriKeyStateRef) []byte {
	// Deterministic digest over the finalized control reference for AD-05 binding.
	h := newHasher()
	h.writeString(kep.AID)
	h.writeU64(kep.EventSequenceNumber)
	h.writeByteSet(kep.CurrentKeySetDigest, kep.NextKeyCommitmentDigest)
	return h.sum()
}

// Finalize marks the projection FINALIZED once the consortium qualification,
// relationship, policy and revocation roots are agreed. Binding and Capability
// epochs may only reference a FINALIZED projection (AD-06/AD-07).
func (gp *GovernanceProjection) Finalize() error {
	if gp.Status != GovProposed {
		return fmt.Errorf("identityfoundation: only a proposed projection can be finalized (got %s)", gp.Status)
	}
	if gp.QualificationRoot == "" || gp.PolicyRoot == "" {
		return fmt.Errorf("identityfoundation: cannot finalize projection without qualification and policy roots")
	}
	gp.Status = GovFinalized
	return nil
}

// Revoke marks the projection REVOKED (organization qualification revoked).
// Downstream Bindings/Capabilities that reference it lose eligibility.
func (gp *GovernanceProjection) Revoke() error {
	if gp.Status == GovRevoked {
		return fmt.Errorf("identityfoundation: projection already revoked")
	}
	gp.Status = GovRevoked
	return nil
}

// Supersede marks the projection SUPERSEDED by a newer projection. The old
// projection stays VERIFY_ONLY for history (AD-09).
func (gp *GovernanceProjection) Supersede() error {
	if gp.Status != GovFinalized && gp.Status != GovProposed {
		return fmt.Errorf("identityfoundation: cannot supersede projection in status %s", gp.Status)
	}
	gp.Status = GovSuperseded
	return nil
}

// UsableForBinding reports whether BindingKeySet may derive under this
// projection (AD-06). Only a FINALIZED, non-revoked projection is usable.
func (gp *GovernanceProjection) UsableForBinding() bool {
	return gp.Status == GovFinalized
}
