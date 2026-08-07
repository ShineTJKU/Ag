package deposition

// chainreader.go — G4 GAP-1 production wiring: a real-Besu ChainReader adapter.
//
// This package is the Apps-layer implementation of the
// packages/evidencev29.ChainReader contract that orchestration.go describes
// ("implemented naturally by cloud-workers-go/internal/chain.Client"). It turns
// the raw RPC reads of chain.Client into the domain-shaped, fail-closed
// confirmations that VerifyAnchorProvenance / SettleTrusted require:
//
//   - GetTransactionReceipt -> a full ChainReceipt (Found / Success /
//     BlockNumber / BlockHash / Finalized), where Finalized is derived from
//     deep block confirmation on the anchor chain (remaining block depth >=
//     FinalityDepth). A receipt that is mined but not yet deep enough is
//     reported Finalized=false so the orchestrator keeps the settlement in
//     ANCHOR_PENDING (never SETTLED_TRUSTED on an immature block).
//   - GetOnChainRoot -> reads the anchored evidence root for the anchor
//     (batch) via chain.Client.GetBatchOnChain, returning the on-chain
//     merkleRoot, or "" when the anchor does not exist on chain (fail-closed:
//     a missing root can never match LocalRoot).
//
// Trust boundary / attack surface:
//   - The real chain node is the single source of truth for finality, block and
//     root. This adapter NEVER trusts caller-asserted confirmation fields; it
//     re-derives them from the live chain, so a self-anchored or fabricated
//     receipt cannot pass through a nil / evasive reader.
//   - FinalityDepth is injected, not caller-trustable: an operator configures
//     the confirmation depth policy. Default applies to the single-node
//     Clique dev/consortium chain; for QBFT/IBFT set a blocker-level policy.

import (
	"context"
	"strconv"
	"strings"

	"aegisdrive/cloud-workers-go/internal/chain"
	"aegisdrive/evidencev29"
)

// FinalityDepth is the number of blocks a transaction must be buried before it
// is treated as finalized on the anchor chain. For a single-node Clique chain a
// mined block is immediately consensus-final, but keeping a configurable depth
// preserves the fail-closed guarantee on multi-validator QBFT/IBFT networks.
var FinalityDepth = uint64(0)

// RealChainReader implements evidencev29.ChainReader against the real Besu node
// via cloud-workers-go/internal/chain.Client.
type RealChainReader struct {
	client        *chain.Client
	finalityDepth uint64
}

// NewRealChainReader builds a ChainReader backed by the real chain client.
// A nil client yields a reader whose reads fail closed (returns Found=false and
// empty root), matching the library's require-real-chain guarantee.
func NewRealChainReader(client *chain.Client, finalityDepth uint64) *RealChainReader {
	if client == nil {
		// fail-closed reader: report "not on chain" / empty root on every read.
		return &RealChainReader{client: nil, finalityDepth: finalityDepth}
	}
	return &RealChainReader{client: client, finalityDepth: finalityDepth}
}

// compile-time assertion that RealChainReader satisfies the chain reader.
var _ evidencev29.ChainReader = (*RealChainReader)(nil)

func trim0x(s string) string {
	return strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "0X")
}

// GetTransactionReceipt returns the real on-chain confirmation for txHash,
// fail-closed: a receipt that does not exist, failed, non-mined or not yet
// deeply-finalized is reported with Success/Found/Finalized set to the false
// values that make VerifyAnchorProvenance reject it.
func (r *RealChainReader) GetTransactionReceipt(ctx context.Context, txHash string) evidencev29.ChainReceipt {
	res := evidencev29.ChainReceipt{}
	if r.client == nil || txHash == "" {
		return res // Found=false
	}
	txr, err := r.client.GetTransactionReceipt(ctx, txHash)
	if err != nil {
		return res // node error -> not found (invalid chain read cannot prove anchoring)
	}
	if txr == nil || txr.BlockNumber == "" {
		return res // not mined yet -> Found=false (fail-closed)
	}
	res.Found = true
	res.BlockNumber, err = strconv.ParseUint(trim0x(txr.BlockNumber), 16, 64)
	if err != nil {
		res.Found = false
		return res
	}
	res.BlockHash = txr.BlockHash
	res.Success = strings.EqualFold(trim0x(txr.Status), "1")
	if res.BlockNumber == 0 || !res.Success {
		return res // receipt failed or not mined (block==0)
	}
	// Finality by deep block confirmation relative to the chain head.
	head, err := r.client.GetBlockNumber(ctx)
	if err != nil {
		// Cannot confirm depth -> do not claim finality (fail-closed).
		res.Finalized = false
		return res
	}
	if head >= res.BlockNumber+r.finalityDepth {
		res.Finalized = true
	}
	return res
}

// GetOnChainRoot returns the on-chain anchored evidence root for anchorID (the
// anchored batch), or "" when the anchor is absent from the registry (fail-closed).
func (r *RealChainReader) GetOnChainRoot(ctx context.Context, anchorID string) string {
	if r.client == nil || anchorID == "" {
		return ""
	}
	root, _, err := r.client.GetBatchOnChain(ctx, anchorID)
	if err != nil || root == "" {
		return "" // not anchored / read error -> truthfully "no root"
	}
	return root
}
