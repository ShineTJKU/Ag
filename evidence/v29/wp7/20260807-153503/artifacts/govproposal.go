package contractmigration

// govproposal.go — §72.2/§72.3 ContractUpgradeProposal governance lifecycle
// (AegisTrust V2.9.1 WP7). Every contract must choose one upgrade category and
// may not default to proxy-upgradeable (§72.1). The upgrade flow (§72.3) is
// enforced here as a monotone status machine:
//
//	PROPOSED → REVIEWED → APPROVED → TIMELOCKED → ACTIVATED
//	                              ↘ ROLLED_BACK
//	PROPOSED/REVIEWED → REJECTED
//
// A proposal cannot reach ACTIVATED unless: all code/storage/migration/rollback
// hashes and security-review/test-evidence roots are present, timelock_seconds>0,
// the timelock has elapsed (now >= approved_at + timelock), and an activation
// block is set. This matches the contract_upgrade_proposal table created by up75.
//
// Determinism: pure integer transitions with an externally-supplied now, no
// random state.

import "fmt"

// UpgradeCategory enumerates §72.1 upgrade categories.
type UpgradeCategory string

const (
	CatImmutableContract    UpgradeCategory = "IMMUTABLE_CONTRACT"
	CatVersionedReplacement UpgradeCategory = "VERSIONED_REPLACEMENT"
	CatProxyUpgradeable     UpgradeCategory = "PROXY_UPGRADEABLE"
	CatDataMigrationOnly    UpgradeCategory = "DATA_MIGRATION_ONLY"
	CatApiCompatibility     UpgradeCategory = "API_COMPATIBILITY_ADAPTER"
)

func validCategory(c UpgradeCategory) bool {
	switch c {
	case CatImmutableContract, CatVersionedReplacement, CatProxyUpgradeable,
		CatDataMigrationOnly, CatApiCompatibility:
		return true
	}
	return false
}

// ProposalStatus enumerates §72.2 proposal statuses.
type ProposalStatus string

const (
	StatusProposed   ProposalStatus = "PROPOSED"
	StatusReviewed   ProposalStatus = "REVIEWED"
	StatusApproved   ProposalStatus = "APPROVED"
	StatusTimelocked ProposalStatus = "TIMELOCKED"
	StatusActivated  ProposalStatus = "ACTIVATED"
	StatusRolledBack ProposalStatus = "ROLLED_BACK"
	StatusRejected   ProposalStatus = "REJECTED"
)

func validStatus(p ProposalStatus) bool {
	switch p {
	case StatusProposed, StatusReviewed, StatusApproved, StatusTimelocked,
		StatusActivated, StatusRolledBack, StatusRejected:
		return true
	}
	return false
}

// ContractUpgradeProposal mirrors §72.2.
type ContractUpgradeProposal struct {
	ProposalID             string
	ContractNameHash       string
	CurrentVersion         uint32
	TargetVersion          uint32
	ImplementationCodeHash string
	StorageLayoutHash      string
	MigrationPlanHash      string
	RollbackPlanHash       string
	SecurityReviewRoot     string
	TestEvidenceRoot       string
	ActivationBlock        uint64
	TimelockSeconds        uint64
	Category               UpgradeCategory
	PolicyVersion          uint32
	Status                 ProposalStatus
	ApprovedAt             uint64 // unix seconds timelock started
	CreatedAt              uint64
	RejectReason           string
}

// Validate checks the static invariants of a proposal (fail-closed).
func (p *ContractUpgradeProposal) Validate() error {
	if p == nil {
		return fmt.Errorf("govproposal: nil proposal")
	}
	if p.ProposalID == "" || p.ContractNameHash == "" {
		return fmt.Errorf("govproposal: proposal id and contract_name_hash are mandatory")
	}
	if !validCategory(p.Category) {
		return fmt.Errorf("govproposal: invalid upgrade category %q (§72.1)", p.Category)
	}
	// p.Status may be empty on a fresh object; Propose sets it. Once set it must be valid.\n\tif p.Status != "" && !validStatus(p.Status) {\n\t\treturn fmt.Errorf("govproposal: invalid status %q", p.Status)\n\t}
	if p.TargetVersion <= p.CurrentVersion {
		return fmt.Errorf("govproposal: target_version must be > current_version")
	}
	return nil
}

// Propose opens a proposal at PROPOSED.
func (p *ContractUpgradeProposal) Propose(now uint64) error {
	if err := p.Validate(); err != nil {
		return err
	}
	p.Status = StatusProposed
	p.CreatedAt = now
	return nil
}

// Review approves the technical-review gate: must carry implementation_code_hash,
// storage_layout_hash, migration_plan_hash, rollback_plan_hash, security_review_root
// and test_evidence_root (static analysis / audit evidence, §72.3).
func (p *ContractUpgradeProposal) Review(hashReady bool) error {
	if p.Status != StatusProposed {
		return fmt.Errorf("govproposal: can only review a PROPOSED proposal (state=%s)", p.Status)
	}
	if !hashReady ||
		p.ImplementationCodeHash == "" || p.StorageLayoutHash == "" ||
		p.MigrationPlanHash == "" || p.RollbackPlanHash == "" ||
		p.SecurityReviewRoot == "" || p.TestEvidenceRoot == "" {
		return fmt.Errorf("govproposal: review requires implementation/storage/migration/rollback hashes and security-review/test-evidence roots (§72.3)")
	}
	p.Status = StatusReviewed
	return nil
}

// Approve requires a positive review and records the timelock start time.
func (p *ContractUpgradeProposal) Approve(now uint64) error {
	if p.Status != StatusReviewed {
		return fmt.Errorf("govproposal: can only approve a REVIEWED proposal (state=%s)", p.Status)
	}
	if p.TimelockSeconds == 0 {
		return fmt.Errorf("govproposal: timelock_seconds must be > 0 before approval (§72.3 timelock)")
	}
	p.Status = StatusApproved
	p.ApprovedAt = now
	return nil
}

// StartTimelock moves to TIMELOCKED once approval is given.
func (p *ContractUpgradeProposal) StartTimelock() error {
	if p.Status != StatusApproved {
		return fmt.Errorf("govproposal: can only timelock an APPROVED proposal (state=%s)", p.Status)
	}
	p.Status = StatusTimelocked
	return nil
}

// Activate transitions to ACTIVATED only when:
//   - the proposal is TIMELOCKED;
//   - the timelock has fully elapsed (now >= ApprovedAt + TimelockSeconds);
//   - an activation_block is set (chains that migration clears at).
func (p *ContractUpgradeProposal) Activate(now, activationBlock uint64) error {
	if p.Status != StatusTimelocked {
		return fmt.Errorf("govproposal: cannot activate from %s (must be TIMELOCKED)", p.Status)
	}
	if p.ApprovedAt == 0 || now < p.ApprovedAt+p.TimelockSeconds {
		return fmt.Errorf("govproposal: timelock not elapsed (approvedAt=%d timelock=%d now=%d), DENIED", p.ApprovedAt, p.TimelockSeconds, now)
	}
	if activationBlock == 0 {
		return fmt.Errorf("govproposal: activation_block must be set before activation")
	}
	p.ActivationBlock = activationBlock
	p.Status = StatusActivated
	return nil
}

// Reject can terminate a PROPOSED or REVIEWED proposal.
func (p *ContractUpgradeProposal) Reject(reason string) error {
	if p.Status != StatusProposed && p.Status != StatusReviewed {
		return fmt.Errorf("govproposal: can only reject a PROPOSED/REVIEWED proposal (state=%s)", p.Status)
	}
	p.Status = StatusRejected
	p.RejectReason = reason
	return nil
}

// RollBack terminates a TIMELOCKED (or APPROVED) proposal with rollback evidence.
func (p *ContractUpgradeProposal) RollBack() error {
	if p.Status != StatusTimelocked && p.Status != StatusApproved {
		return fmt.Errorf("govproposal: can only roll back an APPROVED/TIMELOCKED proposal (state=%s)", p.Status)
	}
	p.Status = StatusRolledBack
	return nil
}
