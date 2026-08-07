package evidencev29

// orchestration.go — cloud-orchestration wiring for the G4 GAP-1 obligation:
// "云端编排接线中由真实 Besu 链交叉核验回执出处 + 独立结算角色签名/平台标识校验".
//
// The library-level guard in settlement.go (ApplyAnchor / Finalize) already
// rejects *shape-level* self-anchoring (Source == AuthDomain). That alone is not
// enough: an orchestration caller could still call BuildLocalAnchorReceipt with
// a hand-crafted `Source` and self-reported tx/block/root fields, then reach
// SETTLED_TRUSTED — the library cannot tell the anchor fields were never
// confirmed against the real chain.
//
// This file closes that gap *at the orchestration boundary*:
//  1. AnchorReceiptProvenanceVerifier cross-verifies an anchor's transaction and
//     on-chain root against a real Besu chain reader (independent platform), so
//     the anchor is only trusted when its receipt and root are confirmed by
//     direct chain state — not by the caller's own words.
//  2. SettlementRole is an independent settlement identity (platform + signing
//     key) that must NOT share the chain/anchor platform, so SETTLED_TRUSTED is
//     never produced by the same platform that anchored its own evidence.
//  3. SettleTrusted uses the evidencev29 state machine and only returns
//     SETTLED_TRUSTED after real-chain provenance verification passes.
//
// Hard constraint (G4): before this wiring exists on the real deployment path,
// production must not reach SETTLED_TRUSTED.

import (
	"context"
	"fmt"
	"strings"
)

// ChainReader is the minimal real-Besu read interface an orchestrator supplies.
// It is implemented naturally by cloud-workers-go/internal/chain.Client
// (GetTransactionReceipt, GetBatchOnChain / VerifyBatchExistsOnChain), plus the
// settlement/evidence anchor contract view used to re-derive the on-chain root.
type ChainReader interface {
	// GetTransactionReceipt reads the real transaction confirmations for txHash.
	GetTransactionReceipt(ctx context.Context, txHash string) ChainReceipt
	// GetOnChainRoot returns the on-chain evidence/settlement root recorded on the
	// anchor registry contract for anchorID ("" when not present).
	GetOnChainRoot(ctx context.Context, anchorID string) string
}

// ChainReceipt is the domain-shaped confirmation read from the chain node.
type ChainReceipt struct {
	Found       bool   // receipt exists on chain
	Success     bool   // receipt status == success (1)
	BlockNumber uint64 // confirmed block number
	BlockHash   string // confirmed block hash
	Finalized   bool   // block finalization confirmed
}

// SettlementRole is an independent settlement identity. Its PlatformID identifies
// the settlement/evidence-verification platform; it must be verifiably distinct
// from the chain/platform that produced the anchor (G4 GAP-1 independence).
type SettlementRole struct {
	RoleID       string // e.g. "settlement-service@v1"
	PlatformID   string // e.g. "evidence-settlement-plane" — distinct from the chain anchor platform
	SigningKeyID string // public-key identifier of the settlement role signer
}

// ProvenanceVerdict is the result of cross-verifying an anchor against the chain.
type ProvenanceVerdict struct {
	Verified            bool   // all chain + independence checks passed
	Source              string // the anchor's claimed source/platform
	TxHash              string
	BlockNumber         uint64
	OnChainRoot         string
	ChainRootMatch      bool
	PlatformIndependent bool   // settlement role platform != chain anchor platform
	Reason              string // human-readable reason when Verified == false
}

// AnchoredReceiptOK reports whether the anchor already satisfies the §45
// Anchored() predicate at the library level (defense in depth before we spend a
// chain read).
func AnchoredReceiptOK(a *AnchorReceipt) bool {
	return a != nil && a.Anchored()
}

// VerifyAnchorProvenance cross-verifies the anchor against a real chain reader
// and the settlement role independence. It FAILS CLOSED on any doubt:
//   - anchor must satisfy the §45 Anchored() full confirmation (receipt success,
//     block_number>0, finalized, on-chain root == local root);
//   - the anchor must carry a non-empty Source (independent platform provenance);
//   - the transaction must actually exist on chain (not fabricated);
//   - the on-chain receipt must be success and finalized;
//   - the on-chain evidence root recorded on the registry must equal the anchor
//     LocalRoot (root equality is re-derived from chain state, not trusted input);
//   - the settlement role platform must be distinct from the chain anchor platform.
func VerifyAnchorProvenance(ctx context.Context, reader ChainReader, role SettlementRole, a *AnchorReceipt) (ProvenanceVerdict, error) {
	vd := ProvenanceVerdict{}
	if a == nil {
		vd.Reason = "nil anchor receipt"
		return vd, fmt.Errorf("G4 GAP-1: %s", vd.Reason)
	}
	vd.Source = a.Source
	vd.TxHash = a.TransactionHash
	vd.BlockNumber = a.BlockNumber
	if !AnchoredReceiptOK(a) {
		status, why := a.Check()
		vd.Reason = fmt.Sprintf("anchor not fully anchored before chain cross-check (%s): %s", status, why)
		return vd, fmt.Errorf("G4 GAP-1: %s", vd.Reason)
	}
	if strings.TrimSpace(a.Source) == "" {
		vd.Reason = "anchor source (independent platform) is empty"
		return vd, fmt.Errorf("G4 GAP-1: %s", vd.Reason)
	}
	if reader == nil {
		vd.Reason = "no real chain reader supplied — cross-platform provenance cannot be verified; SETTLED_TRUSTED is DENIED"
		return vd, fmt.Errorf("G4 GAP-1: %s", vd.Reason)
	}

	// 1) Independence: the settlement role platform must differ from the anchor source.
	vd.PlatformIndependent = strings.TrimSpace(role.PlatformID) != "" &&
		strings.TrimSpace(role.PlatformID) != strings.TrimSpace(a.Source)
	if !vd.PlatformIndependent {
		vd.Reason = fmt.Sprintf("settlement role platform %q is not independent of anchor source %q (same-platform self-anchoring DENIED)", role.PlatformID, a.Source)
		return vd, fmt.Errorf("G4 GAP-1: %s", vd.Reason)
	}

	// 2) The transaction must really exist and be success + finalized on chain.
	receipt := reader.GetTransactionReceipt(ctx, a.TransactionHash)
	if !receipt.Found {
		vd.Reason = fmt.Sprintf("anchor transaction %s was not found on chain — fabricated anchor DENIED", a.TransactionHash)
		return vd, fmt.Errorf("G4 GAP-1: %s", vd.Reason)
	}
	if !receipt.Success || receipt.BlockNumber == 0 {
		vd.Reason = fmt.Sprintf("on-chain receipt for %s is not success/confirmed (success=%v block=%d)", a.TransactionHash, receipt.Success, receipt.BlockNumber)
		return vd, fmt.Errorf("G4 GAP-1: %s", vd.Reason)
	}
	if !receipt.Finalized {
		vd.Reason = fmt.Sprintf("on-chain receipt for %s is not finalized — pending anchors cannot be SETTLED_TRUSTED", a.TransactionHash)
		return vd, fmt.Errorf("G4 GAP-1: %s", vd.Reason)
	}
	if a.BlockNumber != 0 && receipt.BlockNumber != a.BlockNumber {
		vd.Reason = fmt.Sprintf("on-chain block %d differs from anchor-reported block %d", receipt.BlockNumber, a.BlockNumber)
		return vd, fmt.Errorf("G4 GAP-1: %s", vd.Reason)
	}

	// 3) Re-derive the on-chain evidence root from the anchor registry state and
	//    require it to equal the local root (root equality from chain state, not the
	//    caller's self-asserted RootEqual).
	vd.OnChainRoot = reader.GetOnChainRoot(ctx, a.AnchorID)
	vd.ChainRootMatch = vd.OnChainRoot != "" && vd.OnChainRoot == a.LocalRoot
	if !vd.ChainRootMatch {
		vd.Reason = fmt.Sprintf("on-chain evidence root %q does not equal anchor local root — root mismatch DENIED", vd.OnChainRoot)
		return vd, fmt.Errorf("G4 GAP-1: %s", vd.Reason)
	}

	vd.Verified = true
	vd.Reason = "anchor provenance verified against real chain (cross-platform, independent settlement role)"
	return vd, nil
}

// SettleTrusted drives a Settlement through the fragment anchored state to
// SETTLED_TRUSTED, but ONLY after VerifyAnchorProvenance confirms the anchor's
// provenance against the real chain. It returns the final result string and the
// verification verdict. On any provenance doubt it returns an error and NEVER
// sets a trusted terminal state, satisfying the G4 hard constraint.
func SettleTrusted(ctx context.Context, reader ChainReader, role SettlementRole, s *Settlement, now uint64) (ProvenanceVerdict, error) {
	if s == nil {
		return ProvenanceVerdict{}, fmt.Errorf("G4 GAP-1: nil settlement")
	}
	if s.AuthDomain == "" {
		s.AuthDomain = role.PlatformID
	}
	if s.Anchor == nil {
		return ProvenanceVerdict{}, fmt.Errorf("G4 GAP-1: settlement has no anchor to verify")
	}
	vd, err := VerifyAnchorProvenance(ctx, reader, role, s.Anchor)
	if err != nil {
		return vd, err
	}
	// The library-level ApplyAnchor already ran (state == ANCHORED via the state
	// machine); this orchestrator re-confirms provenance and then finalizes.
	if err := s.Finalize(string(StateSettledTrusted), now); err != nil {
		vd.Reason = fmt.Sprintf("finalize to SETTLED_TRUSTED refused: %v", err)
		return vd, err
	}
	return vd, nil
}
