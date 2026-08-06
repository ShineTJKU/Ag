// epoch.go implements the V2.9.1 multi-domain governance epochs (6.3):
// RootControlEpoch, DomainGovernanceEpoch and DomainDependencyRef. These
// replace the historical global VehicleKeyGovernanceRound so that a freeze or
// rotation in one domain does not force recomputation of unrelated domains
// (6.3 / 9423).
//
// Propagation rules (6.3):
//   DOMAIN_LOCAL                    => update only the target domain_epoch
//   SHARED_BINDING/SHARED_HARDWARE  => only domains that explicitly depend
//   ROOT_CONTROL fork/recovery      => freeze all high-risk domains per policy
//   ORGANIZATION_QUALIFICATION revoke => all domains the org participates in
package identityfoundation

import "fmt"

// RootControlEpoch captures a root control version (6.3). Historical
// settlements always reference the root control version / domain governance
// version / policy version in force at the time; they are never rewritten.
type RootControlEpoch struct {
	SubjectID         string
	RootAID           string
	KeriStateRefHash  string
	ControlEpoch      uint64
	Status            RootControlStatus
}

// NewRootControlEpoch creates a VERIFIED root control epoch bound to a
// finalized KeriKeyStateRef.
func NewRootControlEpoch(r *RootControlEpoch, kep *KeriKeyStateRef) error {
	if r == nil || kep == nil {
		return fmt.Errorf("identityfoundation: root epoch / keri ref must not be nil")
	}
	if !kep.ValidForControl() {
		return fmt.Errorf("identityfoundation: AD-01/AD-09: root control epoch requires a finalized control state (status=%s)", kep.Status)
	}
	if r.KeriStateRefHash == "" {
		r.KeriStateRefHash = "0x" + fmt.Sprintf("%x", mustStateRefSum(kep))
	}
	if r.Status == "" {
		r.Status = RootVerified
	}
	return nil
}

// MarkForked flags a fork (VERIFIED -> FORKED) forcing downstream freeze.
func (r *RootControlEpoch) MarkForked() error {
	r.Status = RootForked
	return nil
}

// MarkRecoveryRequired flags a recovery situation after a fork.
func (r *RootControlEpoch) MarkRecoveryRequired() error {
	r.Status = RootRecoveryReq
	return nil
}

// Supersede marks the root epoch SUPERSEDED by a newer control epoch.
func (r *RootControlEpoch) Supersede() error {
	if r.Status == RootForked {
		return fmt.Errorf("identityfoundation: forked root epoch cannot be superseded directly; resolve recovery first")
	}
	if r.Status == RootSuperseded {
		return fmt.Errorf("identityfoundation: root epoch already superseded")
	}
	r.Status = RootSuperseded
	return nil
}

// DomainGovernanceEpoch is a domain-scoped governance version (6.3). It binds
// the governance projection root and the binding/capability epoch roots so the
// domain can evolve independently of other domains.
type DomainGovernanceEpoch struct {
	DomainID                DomainType
	DomainEpoch             uint64
	RootControlEpoch        uint64
	GovernanceProjectionRoot string
	BindingEpochRoot        string
	CapabilityEpochRoot     string
	PolicyEpoch             uint64
	RestrictionRoot         string
	Status                  DomainGovernanceStatus
}

// Activate proposes->active once the projection and epoch roots are bound.
func (d *DomainGovernanceEpoch) Activate() error {
	if d.Status != DomainProposed {
		return fmt.Errorf("identityfoundation: only a proposed domain epoch can be activated (got %s)", d.Status)
	}
	if d.GovernanceProjectionRoot == "" {
		return fmt.Errorf("identityfoundation: cannot activate domain epoch without a governance projection root")
	}
	if d.RestrictionRoot == "" {
		return fmt.Errorf("identityfoundation: cannot activate domain epoch without a restriction root")
	}
	d.Status = DomainActive
	return nil
}

// Restrict marks the domain epoch RESTRICTED (policy or qualification downgrade).
func (d *DomainGovernanceEpoch) Restrict() error {
	d.Status = DomainRestricted
	return nil
}

// Freeze marks the domain epoch FROZEN (propagated from a root-control fork or
// domain conflict). Frozen domains refuse new high-risk issuance.
func (d *DomainGovernanceEpoch) Freeze() error {
	if d.Status == DomainFrozen {
		return fmt.Errorf("identityfoundation: domain epoch already frozen")
	}
	d.Status = DomainFrozen
	return nil
}

// Supersede marks the domain epoch SUPERSEDED by a newer version. The old
// version becomes VERIFY_ONLY (AD-09); historical settlements still reference it.
func (d *DomainGovernanceEpoch) Supersede() error {
	if d.Status != DomainActive && d.Status != DomainRestricted {
		return fmt.Errorf("identityfoundation: cannot supersede domain epoch in status %s", d.Status)
	}
	d.Status = DomainSuperseded
	return nil
}

// DomainDependencyRef captures an explicit cross-domain dependency (6.3).
type DomainDependencyRef struct {
	SourceObjectID    string
	TargetDomainID    string
	DependencyType    DomainDependencyType
	Status            string // ACTIVE | REMOVED
}

// ScopeAffected reports whether an event targeting `sourceObjectID` must
// propagate to `direction` the described domain, per the 6.3 propagation rules.
func (d *DomainDependencyRef) ScopeAffected(sourceObjectID, subjectDomain string) bool {
	if d.Status != "ACTIVE" {
		return false
	}
	if d.SourceObjectID != sourceObjectID {
		return false
	}
	switch d.DependencyType {
	case DepDomainLocal:
		// only the target domain listed in the dependency
		return d.TargetDomainID == subjectDomain
	case DepSharedBinding, DepSharedHardware:
		// only domains that explicitly depend on the shared object
		return d.TargetDomainID == subjectDomain
	case DepRootControl:
		// root control forks freeze all high-risk domains in scope
		return d.TargetDomainID == subjectDomain
	case DepOrgQualification:
		return d.TargetDomainID == subjectDomain
	default:
		return false
	}
}
