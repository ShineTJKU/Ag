package contractmigration

// govproposal_test.go — §72.2/§72.3 ContractUpgradeProposal lifecycle tests.

import "testing"

func fullHashReadyProposal() *ContractUpgradeProposal {
	return &ContractUpgradeProposal{
		ProposalID:             "prop-1",
		ContractNameHash:       "0x" + rep("a", 64),
		CurrentVersion:         1,
		TargetVersion:          2,
		ImplementationCodeHash: "0x" + rep("b", 64),
		StorageLayoutHash:      "0x" + rep("c", 64),
		MigrationPlanHash:      "0x" + rep("d", 64),
		RollbackPlanHash:       "0x" + rep("e", 64),
		SecurityReviewRoot:     "0x" + rep("f", 64),
		TestEvidenceRoot:       "0x" + rep("0", 64),
		TimelockSeconds:        3600,
		Category:               CatVersionedReplacement,
	}
}

func TestProposal_FullLifecycle(t *testing.T) {
	p := fullHashReadyProposal()
	if err := p.Propose(1000); err != nil {
		t.Fatalf("propose: %v", err)
	}
	if err := p.Review(true); err != nil {
		t.Fatalf("review: %v", err)
	}
	if err := p.Approve(1100); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if err := p.StartTimelock(); err != nil {
		t.Fatalf("timelock: %v", err)
	}
	// before timelock elapses -> denied.
	if err := p.Activate(1100+3599, 500); err == nil {
		t.Fatal("activate before timelock elapsed must be DENIED")
	}
	// after timelock elapses -> activated.
	if err := p.Activate(1100+3600, 500); err != nil {
		t.Fatalf("activate after timelock elapsed: %v", err)
	}
	if p.Status != StatusActivated || p.ActivationBlock != 500 {
		t.Fatalf("expected ACTIVATED with activation_block 500, got %s/%d", p.Status, p.ActivationBlock)
	}
}

func TestProposal_CannotActivateWithoutTimelockElapsed(t *testing.T) {
	p := fullHashReadyProposal()
	_ = p.Propose(1000)
	_ = p.Review(true)
	_ = p.Approve(1100)
	_ = p.StartTimelock()
	if err := p.Activate(1100+3599, 500); err == nil {
		t.Fatal("activation before the timelock window closes must fail")
	}
}

func TestProposal_ReviewRejectedWithoutHashes(t *testing.T) {
	p := fullHashReadyProposal()
	p.SecurityReviewRoot = ""
	_ = p.Propose(1000)
	if err := p.Review(true); err == nil {
		t.Fatal("review must require security_review_root/test_evidence_root/hashes (§72.3)")
	}
}

func TestProposal_ApproveRequiresTimelock(t *testing.T) {
	p := fullHashReadyProposal()
	p.TimelockSeconds = 0
	_ = p.Propose(1000)
	_ = p.Review(true)
	if err := p.Approve(1100); err == nil {
		t.Fatal("approve must fail without a positive timelock_seconds (§72.3 timelock)")
	}
}

func TestProposal_ProposeRequiresValidCategory(t *testing.T) {
	p := fullHashReadyProposal()
	p.Category = "BAD_CATEGORY"
	if err := p.Propose(1000); err == nil {
		t.Fatal("invalid upgrade category (§72.1) must be rejected")
	}
}

func TestProposal_TargetVersionMustExceedCurrent(t *testing.T) {
	p := fullHashReadyProposal()
	p.TargetVersion = 1
	if err := p.Propose(1000); err == nil {
		t.Fatal("target_version <= current_version must be rejected")
	}
}

func TestProposal_IllegalTransitionRejected(t *testing.T) {
	p := fullHashReadyProposal()
	_ = p.Propose(1000)
	if err := p.Approve(1100); err == nil {
		t.Fatal("cannot approve a PROPOSED (not REVIEWED) proposal")
	}
	if err := p.Activate(9999, 1); err == nil {
		t.Fatal("cannot activate a PROPOSED proposal")
	}
}

func TestProposal_RollbackAndReject(t *testing.T) {
	// rollback from APPROVED
	p := fullHashReadyProposal()
	_ = p.Propose(1000)
	_ = p.Review(true)
	_ = p.Approve(1100)
	if err := p.RollBack(); err != nil {
		t.Fatalf("rollback from APPROVED: %v", err)
	}
	if p.Status != StatusRolledBack {
		t.Fatalf("expected ROLLED_BACK, got %s", p.Status)
	}
	// reject from PROPOSED
	p2 := fullHashReadyProposal()
	_ = p2.Propose(1000)
	if err := p2.Reject("security review failed"); err != nil {
		t.Fatalf("reject: %v", err)
	}
	if p2.Status != StatusRejected || p2.RejectReason == "" {
		t.Fatalf("expected REJECTED + reason, got %s/%q", p2.Status, p2.RejectReason)
	}
}
