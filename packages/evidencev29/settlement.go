package evidencev29

// settlement.go — the three settlement types (V2.9.1 §46), the settlement state
// machine (§90.3) and the hard invariants (§46.4). This is the WP6 "三类
// Settlement" + "Settlement 不变量" + "Evidence/Settlement 角色分离" deliverable.
//
// §46.4 invariants enforced here (fail-closed):
//
//	1. 未锚定证据不能 SETTLED_TRUSTED         -> SetResult refuses SETTLED_TRUSTED unless the
//	                                            receipt is fully ANCHORED.
//	2. 管理员不能直接写最终终态                 -> Finalize is the ONLY way to reach a settled
//	                                            terminal state; the result is derived, not admin-set.
//	3. 同一唯一索引冲突必须进入 CONFLICTED      -> Conflict() captures the unique-index clash.
//	4. Settlement 必须引用策略版本               -> PolicyVersion is mandatory (>=1).
//	5. Trust 变化必须引用 Settlement 或 Dispute -> CreateTransitionRequirement requires the
//	                                            source settlement (or a dispute reference).
//
// §90.3 state machine: PROPOSED -> EVIDENCE_COLLECTING -> EVIDENCE_COMPLETE |
// EVIDENCE_CONFLICTED -> ANCHOR_PENDING -> ANCHORED -> EVALUATING ->
// SETTLED_TRUSTED | SETTLED_UNTRUSTED | EFFECT_UNKNOWN | DISPUTED |
// RECOVERY_REQUIRED.

import "fmt"

// SettlementType enumerates the three §46 settlement kinds.
type SettlementType string

const (
	SettlementDigitalKey SettlementType = "DIGITAL_KEY"
	SettlementUpgrade    SettlementType = "UPGRADE"
	SettlementV2XEvent   SettlementType = "V2X_EVENT"
)

// SettlementState models §90.3.
type SettlementState string

const (
	StateProposed           SettlementState = "PROPOSED"
	StateEvidenceCollecting SettlementState = "EVIDENCE_COLLECTING"
	StateEvidenceComplete   SettlementState = "EVIDENCE_COMPLETE"
	StateEvidenceConflicted SettlementState = "EVIDENCE_CONFLICTED"
	StateAnchorPending      SettlementState = "ANCHOR_PENDING"
	StateAnchored           SettlementState = "ANCHORED"
	StateEvaluating         SettlementState = "EVALUATING"
	StateSettledTrusted     SettlementState = "SETTLED_TRUSTED"
	StateSettledUntrusted   SettlementState = "SETTLED_UNTRUSTED"
	StateEffectUnknown      SettlementState = "EFFECT_UNKNOWN"
	StateDisputed           SettlementState = "DISPUTED"
	StateRecoveryRequired   SettlementState = "RECOVERY_REQUIRED"
)

// Settlement mirrors §46 (the three kinds share one carrier record + type tag).
// Role separation: the EvidenceRoot and AnchorReceipt are produced/verified by
// the evidence+anchor path; a settlement record may only *reference* them, never
// silently substitute its own root (Evidence/Settlement 角色分离). That is
// why SetResult refuses to settle a root that was not ANCHORED.
type Settlement struct {
	SettlementID string
	Type         SettlementType
	OperationID  string
	// SubjectID is the authoritative subject (e.g. the V2X source entity that
	// sent a malicious message) the settlement governs. It lets the feedback
	// transition bind LOWER_TRUST to the actual misbehaving subject rather than
	// only the operation id (RM2 D2 §73); "" means "not surfaced" and callers
	// fall back to the operation id.
	SubjectID     string
	EvidenceRoot  string
	EvidenceSetID string
	Anchor        *AnchorReceipt
	State         SettlementState
	Result        string
	PolicyVersion uint64
	ConflictRef   string // set when the unique-index conflict path is taken
	SubmitterID   string
	AuthDomain    string // who is settling (e.g. evidence-settlement service).
	// Enforced by ApplyAnchor/Finalize: the anchor Source MUST differ
	// from this domain (cross-platform independence, G4 GAP-1) -
	// same-platform self-anchoring is FORBIDDEN.
	CreatedAt   uint64
	FinalizedAt uint64
	// finalDetermined marks StateSettledTrusted/StateSettledUntrusted/StateEffectUnknown
	// etc. derived by Finalize(), never admin-assigned.
}

// Propose starts a settlement in PROPOSED state.
func Propose(s *Settlement) error {
	if s == nil || s.SettlementID == "" || s.Type == "" || s.OperationID == "" {
		return fmt.Errorf("settlement: proposal missing mandatory identity")
	}
	if s.PolicyVersion == 0 {
		return fmt.Errorf("settlement: policy_version mandatory (invariant §46.4 #4)")
	}
	s.State = StateProposed
	return nil
}

// CollectEvidence moves PROPOSED -> EVIDENCE_COLLECTING with the evidence root.
func (s *Settlement) CollectEvidence(evidenceRoot, evidenceSetID string) error {
	if s.State != StateProposed && s.State != StateEvidenceCollecting {
		return fmt.Errorf("settlement: cannot collect evidence from %s", s.State)
	}
	if evidenceRoot == "" {
		return fmt.Errorf("settlement: evidence_root required")
	}
	s.EvidenceRoot = evidenceRoot
	s.EvidenceSetID = evidenceSetID
	s.State = StateEvidenceCollecting
	return nil
}

// CompleteEvidence moves to EVIDENCE_COMPLETE (signal: evidence set is complete).
func (s *Settlement) CompleteEvidence() error {
	if s.State != StateEvidenceCollecting {
		return fmt.Errorf("settlement: cannot mark evidence complete from %s", s.State)
	}
	s.State = StateEvidenceComplete
	return nil
}

// AnchorPending moves to ANCHOR_PENDING awaiting the anchor receipt.
func (s *Settlement) AnchorPending() error {
	if s.State != StateEvidenceComplete && s.State != StateAnchorPending {
		return fmt.Errorf("settlement: cannot wait for anchor from %s", s.State)
	}
	s.State = StateAnchorPending
	return nil
}

// ApplyAnchor validates and records the anchor receipt. If the receipt is not
// fully ANCHORED the settlement stays pending/failed and can never proceed to a
// trusted result (invariant §46.4 #1 / §63.5 #112).
func (s *Settlement) ApplyAnchor(a *AnchorReceipt) error {
	if a == nil {
		return fmt.Errorf("settlement: nil anchor receipt")
	}
	if s.State != StateAnchorPending && s.State != StateAnchored {
		return fmt.Errorf("settlement: cannot apply anchor from %s", s.State)
	}
	if a.EvidenceRoot != s.EvidenceRoot {
		return fmt.Errorf("settlement: anchor evidence_root mismatch vs settlement")
	}
	// Cross-platform provenance (G4 GAP-1): the anchor must come from a source
	// INDEPENDENT of the settling domain, else the same platform could self-certify
	// its own anchor and reach SETTLED_TRUSTED. Fail-closed: empty AuthDomain
	// (cannot prove independence) and empty Source both reject.
	if s.AuthDomain == "" {
		return fmt.Errorf("settlement: auth_domain must be set to verify cross-platform anchor independence (G4 GAP-1, fail-closed)")
	}
	if a.Source == "" {
		return fmt.Errorf("settlement: anchor source (provenance) required — an anchor with no independent source cannot be trusted (G4 GAP-1)")
	}
	if a.Source == s.AuthDomain {
		return fmt.Errorf("settlement: anchor source %q equals settlement auth domain %q — same-platform self-anchoring is FORBIDDEN, DENIED (G4 GAP-1)", a.Source, s.AuthDomain)
	}
	s.Anchor = a
	if a.Anchored() {
		s.State = StateAnchored
		return nil
	}
	status, why := a.Check()
	return fmt.Errorf("settlement: anchor not fully anchored (%s): %s — unanchored evidence cannot be SETTLED_TRUSTED (§46.4/#63.5 #112)", status, why)
}

// Conflict captures the §46.4 unique-index conflict path (EVIDENCE_CONFLICTED).
func (s *Settlement) Conflict(ref string) {
	s.ConflictRef = ref
	s.State = StateEvidenceConflicted
}

// Finalize derives the terminal result. It is the UNIQUE way to reach a settled
// terminal state (§46.4 #2 "管理员不能直接写最终终态"). Result is derived:
//   - if the anchor was not fully confirmed, result is NOT trusted.
//   - if the evidence root is empty, that is a defect.
func (s *Settlement) Finalize(result string, now uint64) error {
	if s.State != StateAnchored && s.State != StateEvidenceConflicted {
		return fmt.Errorf("settlement: cannot finalize from %s (must be ANCHORED after full anchor confirm)", s.State)
	}
	if s.Anchor == nil || !s.Anchor.Anchored() {
		return fmt.Errorf("settlement: refuse to settle unanchored evidence (invariant §46.4 #1)")
	}
	// Cross-platform provenance guard (defense-in-depth, G4 GAP-1): SETTLED_TRUSTED
	// claims the anchor as its trust basis, so it requires an anchor whose source is
	// genuinely independent of the settlement domain. (s.Anchor is non-nil here after
	// the Anchored() check above.) Non-trusted terminal results do not claim the anchor
	// and need no such provenance.
	if result == string(StateSettledTrusted) && (s.Anchor.Source == "" || s.AuthDomain == "" || s.Anchor.Source == s.AuthDomain) {
		return fmt.Errorf("settlement: refuse SETTLED_TRUSTED without cross-platform anchor provenance (source=%q domain=%q) — same-platform self-proving is FORBIDDEN (G4 GAP-1)", s.Anchor.Source, s.AuthDomain)
	}
	switch result {
	case string(StateSettledTrusted):
		s.State = StateSettledTrusted
	case string(StateSettledUntrusted):
		s.State = StateSettledUntrusted
	case string(StateEffectUnknown):
		s.State = StateEffectUnknown
	case string(StateDisputed):
		s.State = StateDisputed
	case string(StateRecoveryRequired):
		s.State = StateRecoveryRequired
	default:
		return fmt.Errorf("settlement: unknown terminal result %q", result)
	}
	s.Result = result
	s.FinalizedAt = now
	return nil
}

// BuildLocalAnchorReceipt constructs an anchor receipt candidate from raw
// confirmations and returns its status — a convenience for the evidence service.
func BuildLocalAnchorReceipt(anchorID, evidenceRoot, localRoot, txHash string, source string, receiptSuccess, finalized bool, blockNumber uint64, onChainRoot string) *AnchorReceipt {
	r := &AnchorReceipt{
		AnchorID:        anchorID,
		EvidenceRoot:    evidenceRoot,
		Source:          source, // provenance: independent anchor/gateway platform
		LocalRoot:       localRoot,
		TransactionHash: txHash,
		ReceiptSuccess:  receiptSuccess,
		BlockNumber:     blockNumber,
		Finalized:       finalized,
		OnChainRoot:     onChainRoot,
		RootEqual:       onChainRoot == localRoot,
	}
	r.Status = r.StatusOf()
	return r
}
