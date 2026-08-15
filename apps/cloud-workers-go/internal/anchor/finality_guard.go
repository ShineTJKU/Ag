package anchor

// BINDING matrix CARD-01 (owner adjudication 2026-08-15):
// ANCHORED requires a verifiable finality proof; TX HASH != ANCHORED (iron rule #6).
// This file implements the fail-closed finality guard the anchor worker applies
// before promoting a batch to ANCHORED.

import (
	"context"
	"fmt"
	"strings"

	"aegisdrive/cloud-workers-go/internal/chain"
)

// checkAnchorFinalityGuard is the pure string-level CARD-01 guard:
// the configured contract address must be non-zero, code must exist at it,
// and the receipt's tx.to must equal the expected contract address.
// Returns (true, "") when all checks pass, otherwise (false, reason).
func checkAnchorFinalityGuard(registryAddr, codeHex, receiptTo string) (bool, string) {
	if isZeroAddress(registryAddr) {
		return false, "CONTRACT_ADDRESS_UNCONFIGURED"
	}
	if isZeroCode(codeHex) {
		return false, "CONTRACT_CODE_MISSING"
	}
	if !sameAddress(receiptTo, registryAddr) {
		return false, "RECEIPT_TO_MISMATCH"
	}
	return true, ""
}

// evaluateAnchorFinality performs the full CARD-01 guard: contract identity
// (code existence via eth_getCode), tx.to binding, and — when the contract
// exposes authoritative state — digest readback match.
// Returns ("", nil) when the batch qualifies as ANCHORED; otherwise a permanent
// FAILED reason, or a transient error (caller keeps the batch PENDING_RECEIPT
// so the reconcile poll re-evaluates; never ANCHORED on uncertainty).
func (w *Worker) evaluateAnchorFinality(ctx context.Context, receipt *chain.TxReceipt, batchID, merkleRoot string) (string, error) {
	addr := chain.ResolveContractAddress(
		"AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY", "GatewayEvidenceAnchorRegistry", chain.AddrGatewayEvidenceAnchorRegistry)
	if isZeroAddress(addr) {
		return "CONTRACT_ADDRESS_UNCONFIGURED", nil
	}
	codeHex, err := w.chain.GetCode(ctx, addr)
	if err != nil {
		return "", fmt.Errorf("contract code check: %w", err)
	}
	if ok, reason := checkAnchorFinalityGuard(addr, codeHex, receipt.To); !ok {
		return reason, nil
	}
	// CARD-01 "expected event/log exists": the receipt must contain at least
	// one log emitted by the expected contract (a successful anchor tx that
	// emitted no logs cannot be an anchor).
	if !hasLogFrom(receipt.Logs, addr) {
		return "EXPECTED_EVENT_MISSING", nil
	}
	// Digest readback: the registry exposes GetBatch; readback must match the
	// exact batch/merkle-root digest (CARD-01 readback clause).
	exists, err := w.chain.VerifyBatchExistsOnChain(ctx, batchID, merkleRoot)
	if err != nil {
		return "", fmt.Errorf("digest readback: %w", err)
	}
	if !exists {
		return "READBACK_MISMATCH", nil
	}
	return "", nil
}

// hasLogFrom reports whether the receipt contains at least one log emitted by
// the expected contract address (BINDING CARD-01 "expected event/log exists").
func hasLogFrom(logs []chain.ReceiptLog, contractAddr string) bool {
	for _, l := range logs {
		if sameAddress(l.Address, contractAddr) {
			return true
		}
	}
	return false
}

func isZeroAddress(addr string) bool {
	h := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(addr)), "0x")
	if h == "" {
		return true
	}
	for _, r := range h {
		if r != '0' {
			return false
		}
	}
	return true
}

func isZeroCode(codeHex string) bool {
	h := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(codeHex)), "0x")
	if h == "" {
		return true
	}
	for _, r := range h {
		if r != '0' {
			return false
		}
	}
	return true
}

func sameAddress(a, b string) bool {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(a)), "0x") ==
		strings.TrimPrefix(strings.ToLower(strings.TrimSpace(b)), "0x")
}
