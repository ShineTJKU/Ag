package evidencev29

// anchor_receipt.go — AnchorReceipt (V2.9.1 §45 + §90.2) and the strict
// anchoring rule. This is the WP6 "锚定规则" deliverable.
//
// V2.9.1 §45:
//
//	ANCHORED iff
//	    receipt.success == true
//	and block_number > 0
//	and transaction finalized == true
//	and on_chain_root == local_root
//
// and §90.2 AnchorReceipt mirrors the same condition. SOP §8.5 and §63.5 #110
// require that "transaction hash alone is NOT proof of anchoring" — so this
// package defines Anchored() to require the FULL confirmation (receipt success,
// block number, finality, on-chain == local root); a receipt carrying only a
// tx_hash (or any missing confirmation field) is NEVER ANCHORED. It is instead
// surfaced as PENDING_RECEIPT / ANCHOR_PENDING / ANCHOR_FAILED /
// EVIDENCE_ROOT_MISMATCH (§45), i.e. it can never drive a SETTLED_TRUSTED
// settlement (§46.4 #1 / §63.5 #112).

import "fmt"

// AnchorStatus is the §90.2/§45 status set.
type AnchorStatus string

const (
	AnchorPendingReceipt AnchorStatus = "PENDING_RECEIPT"        // not yet a receipt
	AnchorPending        AnchorStatus = "ANCHOR_PENDING"         // receipt present, not yet finalized/verified
	AnchorFailed         AnchorStatus = "ANCHOR_FAILED"          // tx failed or block_number == 0
	AnchorRootMismatch   AnchorStatus = "EVIDENCE_ROOT_MISMATCH" // on_chain_root != local_root
	AnchorAnchored       AnchorStatus = "ANCHORED"               // full §45 condition satisfied
	AnchorConflicted     AnchorStatus = "CONFLICTED"             // unique-index conflict on the evidence root
)

// AnchorReceipt mirrors V2.9.1 §90.2.
type AnchorReceipt struct {
	AnchorID        string
	EvidenceRoot    string
	Source          string // provenance: independent platform/gateway that produced the on-chain confirmation. MUST be present and differ from the settlement AuthDomain (G4 GAP-1).
	LocalRoot       string
	TransactionHash string
	ReceiptSuccess  bool
	BlockNumber     uint64
	BlockHash       string
	Finalized       bool
	OnChainRoot     string
	RootEqual       bool
	Status          AnchorStatus
	PolicyVersion   uint64
	SubmittedAt     uint64
}

// Anchored computes the §45 ANCHORED predicate. It returns true ONLY when the
// full confirmation set holds. It deliberately ignores the transaction hash as
// a sufficient condition (SOP §8.5 / §63.5 #110): a non-empty TransactionHash
// alone cannot make a receipt anchored.
func (r *AnchorReceipt) Anchored() bool {
	if r == nil {
		return false
	}
	return r.ReceiptSuccess && r.BlockNumber > 0 && r.Finalized && r.OnChainRoot == r.LocalRoot && r.RootEqual
}

// StatusOf derives the §45 status from the raw confirmation fields. It never
// returns ANCHORED unless Anchored() is true; otherwise it returns the most
// specific pending/failed/mismatch status so an operator can act (§45).
func (r *AnchorReceipt) StatusOf() AnchorStatus {
	if r == nil {
		return AnchorFailed
	}
	if r.Anchored() {
		return AnchorAnchored
	}
	if r.TransactionHash == "" {
		return AnchorPendingReceipt
	}
	if !r.ReceiptSuccess || r.BlockNumber == 0 {
		return AnchorFailed
	}
	if r.OnChainRoot != r.LocalRoot || !r.RootEqual {
		return AnchorRootMismatch
	}
	return AnchorPending // receipt ok but not finalized/verified yet
}

// Check reports whether the receipt satisfies full anchoring, and why not if it
// fails (useful for fail-closed evidence and for the ANCHOR_PENDING path).
func (r *AnchorReceipt) Check() (AnchorStatus, string) {
	if r == nil {
		return AnchorFailed, "nil receipt"
	}
	if r.Anchored() {
		return AnchorAnchored, "full §45 confirmation satisfied"
	}
	missing := ""
	if r.TransactionHash == "" {
		missing = "no transaction hash"
	} else {
		if !r.ReceiptSuccess {
			missing = "receipt not successful"
		} else if r.BlockNumber == 0 {
			missing = "block_number == 0"
		} else if !r.Finalized {
			missing = "transaction not finalized"
		} else if r.OnChainRoot != r.LocalRoot || !r.RootEqual {
			missing = "on_chain_root != local_root"
		} else {
			missing = "confirmation incomplete"
		}
	}
	return r.StatusOf(), fmt.Sprintf("not anchored: %s (tx_hash alone is never anchoring, SOP §8.5)", missing)
}
