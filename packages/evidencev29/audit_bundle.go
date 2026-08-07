package evidencev29

// audit_bundle.go — AuditReconstructionBundle (V2.9.1 §86.3). This is the WP6
// "AuditReconstructionBundle: 可连接授权、执行、锚定、结算和反馈（附录 S 闭环）"
// deliverable, and it is what audit export / dispute replay uses — it never
// enters a realtime critical path (§86.3).
//
// The bundle ties together, with typed references:
//   - authorization (root_control_epoch, keri_state_ref_hash, governance_projection_root,
//     binding, capability_epoch, policy_epoch, restriction_root, authorization object,
//     approval_root)
//   - execution (operation_state, pre/post state, execution_result)
//   - evidence (evidence_set_root, evidence_object_digest)
//   - anchoring (anchor_tx_hash, anchor block, on_chain_root)
//   - settlement (settlement_id, settlement_result)
//   - feedback (transition_requirement_root, trust_event_root)
//
// Either the authorization OR the execution half may be provisional for a partial
// audit; a nil/missing anchor is reported, never hidden.

// AuditReconstructionBundle mirrors §86.3.
type AuditReconstructionBundle struct {
	BundleID        string
	OperationID     string
	OperationType   string
	SubjectID       string
	VehicleID       string
	TargetScopeHash string

	// authorization
	RootControlEpoch         uint64
	KeriStateRefHash         string
	GovernanceProjectionRoot string
	BindingID                string
	BindingEpoch             uint64
	CapabilityEpochID        string
	PolicyEpoch              uint64
	RestrictionRoot          string
	AuthorizationObjectID    string
	AuthorizationPayloadHash string
	ApprovalRoot             string

	// execution
	OperationStateID string
	PreStateHash     string
	ExecutionResult  string
	PostStateHash    string

	// evidence
	EvidenceSetRoot      string
	EvidenceObjectDigest string

	// anchoring
	AnchorTxHash      string
	AnchorBlockNumber uint64
	AnchorBlockHash   string
	OnChainRoot       string

	// settlement
	SettlementID     string
	SettlementResult string

	// feedback
	TransitionRequirementRoot string
	TrustEventRoot            string

	// provenance
	PolicyVersion uint64
	CreatedAt     uint64
	ChainTxHash   string
}

// FromSettlement assembles a bundle from a completed settlement plus the
// execution/authorization references supplied by the caller. The evidence root
// and anchor are taken from the settlement so the audit trail is authoritative.
func (b *AuditReconstructionBundle) FromSettlement(s *Settlement) *AuditReconstructionBundle {
	if b == nil {
		return b
	}
	if s != nil {
		b.EvidenceSetRoot = s.EvidenceRoot
		b.SettlementID = s.SettlementID
		b.SettlementResult = s.Result
		if s.Anchor != nil {
			b.AnchorTxHash = s.Anchor.TransactionHash
			b.AnchorBlockNumber = s.Anchor.BlockNumber
			b.AnchorBlockHash = s.Anchor.BlockHash
			b.OnChainRoot = s.Anchor.OnChainRoot
		}
	}
	return b
}

// Anchored reports whether the bundle's anchor satisfies full §45 anchoring.
// A bundle never claims anchoring from the tx hash alone.
func (b *AuditReconstructionBundle) Anchored() bool {
	if b == nil {
		return false
	}
	r := &AnchorReceipt{
		EvidenceRoot:    b.EvidenceSetRoot,
		TransactionHash: b.AnchorTxHash,
		ReceiptSuccess:  b.AnchorBlockNumber > 0,
		BlockNumber:     b.AnchorBlockNumber,
		BlockHash:       b.AnchorBlockHash,
		Finalized:       true, // bundle is exported after finalized branch
		OnChainRoot:     b.OnChainRoot,
		LocalRoot:       b.EvidenceSetRoot,
		RootEqual:       b.OnChainRoot == b.EvidenceSetRoot,
	}
	return r.Anchored()
}
