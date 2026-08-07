package deposition

// settle.go — G4 GAP-1 production orchestration boundary: the Apps-layer
// call-sites that drive evidencev29.VerifyAnchorProvenance / SettleTrusted on
// the real deployment path.
//
// Before this wiring existed there were ZERO production call-sites for
// SettleTrusted / VerifyAnchorProvenance (GAP-1 MAJOR). This file closes the
// gap by exposing rebuild-anchor + settle primitives that production workers /
// operators call. The orchestration library semantics in packages/evidencev29
// are untouched; this is pure wiring.
//
// Hard constraints honoured here (fail-closed):
//   - An AnchorReceipt will NEVER be granted SETTLED_TRUSTED unless its
//     confirmation (receipt success, block, finality, on-chain root) is
//     re-derived from the real chain via RealChainReader — never from the
//     caller's self-asserted fields.
//   - The settlement role (SettlementRole) platform must be verifiably distinct
//     from the anchor Source (same-platform self-anchoring is DENIED by the
//     library and this boundary never fabricates an independent source).
//   - A nil / unavailable real chain reader forces rejection of any trusted
//     settlement (no chain to cross-verify against). This keeps the G4 hard
//     constraint "before wiring exists on the real path, no production
//     SETTLED_TRUSTED" true even during partial deployment.

import (
	"context"
	"errors"
	"fmt"
	"time"

	"aegisdrive/evidencev29"
)

// AnchorCandidate is the production input for rebuilding an anchor receipt
// from *real chain state* before settlement. Fields that are self-reported here
// (transaction hash, claimed source, evidence/local root) become the *query*
// for the chain-read; the authoritative confirmation still comes from the chain.
type AnchorCandidate struct {
	AnchorID     string // registry keyed by anchored batch / evidence set
	EvidenceRoot string // the settlement evidence root (local root) being anchored
	TxHash       string
	Source       string // independent platform/gateway that produced the anchor — MUST differ from the settlement role platform
	SubmittedAt  uint64
}

// SettlementRole mirrors evidencev29.SettlementRole: an independent settlement
// identity whose platform differs from the anchor Source.
type SettlementRole = evidencev29.SettlementRole

// RebuildAnchorReceiptFromChain re-derives the anchor confirmation from the real
// chain and constructs an evidencev29.AnchorReceipt. Any confirmation the chain
// cannot prove yields a non-anchored receipt (fail-closed). This is the
// production replacement for the un-safe "self-reported fields" path.
func RebuildAnchorReceiptFromChain(ctx context.Context, reader evidencev29.ChainReader, cand AnchorCandidate, policyVersion uint64) (*evidencev29.AnchorReceipt, error) {
	if reader == nil {
		return nil, errors.New("G4 GAP-1 wiring: no real chain reader supplied; refusing to build a trusted anchor (fail-closed)")
	}
	if cand.AnchorID == "" || cand.EvidenceRoot == "" {
		return nil, fmt.Errorf("G4 GAP-1 wiring: anchor id and evidence root are mandatory (anchor=%q root=%q)", cand.AnchorID, cand.EvidenceRoot)
	}

	// 1) Cross-verify the transaction confirmation against the real chain.
	receipt := reader.GetTransactionReceipt(ctx, cand.TxHash)
	if !receipt.Found {
		return nil, fmt.Errorf("G4 GAP-1 wiring: transaction %s not found on chain — fabricated anchor DENIED", cand.TxHash)
	}
	// 2) Cross-verify the on-chain evidence root against the real chain.
	onChainRoot := reader.GetOnChainRoot(ctx, cand.AnchorID)

	rc := &evidencev29.AnchorReceipt{
		AnchorID:        cand.AnchorID,
		EvidenceRoot:    cand.EvidenceRoot,
		Source:          cand.Source,
		LocalRoot:       cand.EvidenceRoot,
		TransactionHash: cand.TxHash,
		ReceiptSuccess:  receipt.Success,
		BlockNumber:     receipt.BlockNumber,
		BlockHash:       receipt.BlockHash,
		Finalized:       receipt.Finalized,
		OnChainRoot:     onChainRoot,
		RootEqual:       onChainRoot == cand.EvidenceRoot,
		PolicyVersion:   policyVersion,
		SubmittedAt:     cand.SubmittedAt,
	}
	rc.Status = rc.StatusOf()
	return rc, nil
}

// ProduceSettledTrusted is the production call-site for the trusted settlement.
// It rebuilds the anchor from the real chain and only lets the settlement reach
// SETTLED_TRUSTED after evidencev29.SettleTrusted confirms cross-platform
// provenance (real chain). It returns the final settlement result and the
// provenance verdict.
func ProduceSettledTrusted(ctx context.Context, reader evidencev29.ChainReader, role evidencev29.SettlementRole, cand AnchorCandidate, policyVersion uint64, now uint64) (evidencev29.ProvenanceVerdict, error) {
	if reader == nil {
		return evidencev29.ProvenanceVerdict{}, errors.New("G4 GAP-1 wiring: no real chain reader — SETTLED_TRUSTED is DENIED (fail-closed)")
	}
	if now == 0 {
		now = uint64(time.Now().Unix())
	}

	// The settlement record (evidencev29.Settlement) with the §46 carrier fields.
	s := &evidencev29.Settlement{
		SettlementID:  "settle-" + cand.AnchorID,
		Type:          evidencev29.SettlementUpgrade,
		OperationID:   "deposition-" + cand.AnchorID,
		EvidenceRoot:  cand.EvidenceRoot,
		EvidenceSetID: cand.AnchorID,
		AuthDomain:    role.PlatformID,
		PolicyVersion: policyVersion,
	}
	if err := evidencev29.Propose(s); err != nil {
		return evidencev29.ProvenanceVerdict{}, err
	}
	if err := s.CollectEvidence(cand.EvidenceRoot, cand.AnchorID); err != nil {
		return evidencev29.ProvenanceVerdict{}, err
	}
	if err := s.CompleteEvidence(); err != nil {
		return evidencev29.ProvenanceVerdict{}, err
	}
	if err := s.AnchorPending(); err != nil {
		return evidencev29.ProvenanceVerdict{}, err
	}
	rc, err := RebuildAnchorReceiptFromChain(ctx, reader, cand, policyVersion)
	if err != nil {
		return evidencev29.ProvenanceVerdict{}, err
	}
	if err := s.ApplyAnchor(rc); err != nil {
		return evidencev29.ProvenanceVerdict{}, err
	}
	// SettleTrusted cross-verifies the anchor against the real chain + role
	// independence, then derives SETTLED_TRUSTED (Finalize is the only way to a
	// trusted terminal state).
	return evidencev29.SettleTrusted(ctx, reader, role, s, now)
}

// VerifyProvenance exposes the cross-chain provenance verification for the
// read path (e.g. an operator re-checks an existing anchor's trustworthiness)
// without advancing any settlement state.
func VerifyProvenance(ctx context.Context, reader evidencev29.ChainReader, role evidencev29.SettlementRole, a *evidencev29.AnchorReceipt) (evidencev29.ProvenanceVerdict, error) {
	if reader == nil {
		return evidencev29.ProvenanceVerdict{}, errors.New("G4 GAP-1 wiring: no real chain reader — provenance cannot be verified (fail-closed)")
	}
	return evidencev29.VerifyAnchorProvenance(ctx, reader, role, a)
}
