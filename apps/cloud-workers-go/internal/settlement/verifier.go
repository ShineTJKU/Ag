package settlement

// verifier.go — the P0-2 (t_19fe168680738) chain-finality + Settlement
// construction boundary. It turns a verified ANCHOR_FINALIZED handoff into a
// canonical §46 Settlement object, applying the D2 anchor hard rule: SETTLED is
// only reachable after the real chain confirms receipt.success==true AND
// block_number>0 AND finality_confirmed AND evidence_root==anchored_root. No
// fallback to a fabricated/synthetic anchor is ever permitted (fail-closed to
// BLOCKED otherwise).
//
// This is the "who is anchoring it" boundary inside the worker: the chain is the
// single source of truth for finality/block/root — never the caller's
// self-asserted handoff fields. We re-derive every confirmation from the live
// chain via deposition.RealChainReader, so a fabricated/mis-keyed handoff cannot
// reach a trusted settlement.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"aegisdrive/cloud-workers-go/internal/deposition"
	"aegisdrive/evidencev29"
)

// settlementRole is the independent settlement identity (G4 GAP-1): its
// platform MUST differ from the chain-anchor plane so the same platform can
// never self-certify its own anchor (same-platform self-anchoring forbidden).
var settlementRole = evidencev29.SettlementRole{
	RoleID:       "settlement-service@v1",
	PlatformID:   "evidence-settlement-plane",
	SigningKeyID: "settlement-service-key-v1",
}

// chainAnchorSource is the independent platform that produced the anchor
// (distinct from the settlement plane above).
const chainAnchorSource = "chain-anchor-plane"

// gatheredEvidence is the operation's collected evidence summary used to derive
// the settlement decision (trusted vs untrusted).
type gatheredEvidence struct {
	Count   int
	Root    string
	Adverse bool // any HIGH/CRITICAL risk or conflict/untrusted/attack signal
}

// settlementOutcome is the result of a verified settlement pass.
type settlementOutcome struct {
	Settlement *evidencev29.Settlement
	Verdict    evidencev29.ProvenanceVerdict
}

// CollectAndDecide gathers the operation's evidence (evidence_events via
// operation_id), derives the merkle evidence root for the settlement and
// whether any adverse signal forces an untrusted settlement. This is a pure
// decision surface — the anchor verification happens separately in
// VerifySettleTrusted.
func (w *Worker) CollectAndDecide(ctx context.Context, handoff OutboxMessage) (gatheredEvidence, error) {
	g := gatheredEvidence{}
	rows, err := w.db.QueryContext(ctx, `
SELECT evidence_id, COALESCE(risk_level, 'MEDIUM'),
       COALESCE(event_type, '')
FROM evidence_events
WHERE operation_id = ? ORDER BY id ASC`, handoff.OperationID)
	if err != nil {
		return g, fmt.Errorf("settlement: collect evidence: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, risk, etype string
		if err := rows.Scan(&id, &risk, &etype); err != nil {
			return g, err
		}
		g.Count++
		r := upperAuth(risk)
		et := upperAuth(etype)
		// RM2-08H domain refinement (settlement layer, offline digital-key):
		// a clean OFFLINE_DK_RECONCILE_OK event is the "not disputed" path
		// (the reconcile handler sets disputed=!isOK); it must settle TRUSTED,
		// not be forced ADVERSE solely by the shared evidence service's blanket
		// risk_level=HIGH default. The authoritative adverse signal for offline-DK
		// is the event_type itself: OFFLINE_DK_RECONCILE_INVALID (a receipt/replay/
		// binding dispute) is adverse. Leave OTA / V2X / typed digital-key events
		// on the existing risk_level-based determination unchanged.
		if strings.Contains(et, "OFFLINE_DK_RECONCILE_INVALID") {
			// dispute/security signal -> adverse (untrusted settlement + lease freeze)
			g.Adverse = true
		} else if strings.Contains(et, "OFFLINE_DK_RECONCILE_OK") {
			// clean matched reconcile -> trusted; do NOT treat the generic HIGH
			// risk_level default as an incident for this domain.
		} else {
			if r == "HIGH" || r == "CRITICAL" {
				g.Adverse = true
			}
			if containsAny(et, "CONFLICT", "UNTRUSTED", "ATTACK", "FAIL", "DENY", "MISMATCH", "ANOMALY") {
				g.Adverse = true
			}
		}
	}
	if err := rows.Err(); err != nil {
		return g, err
	}
	if g.Count == 0 {
		return g, fmt.Errorf("settlement: operation %s has no evidence to settle (fail-closed)", handoff.OperationID)
	}
	// The settlement evidence root is the batch merkle root carried by the
	// handoff — the integrity root the evidence path anchored on chain.
	g.Root = handoff.EvidenceRoot
	return g, nil
}

// VerifyAndSettleTrusted drives the §46 settlement state machine through a
// trusted terminal state ONLY after real-chain provenance verification passes
// (deposition.RebuildAnchorReceiptFromChain + evidencev29.SettleTrusted). On any
// doubt it returns an error — the worker then marks the handoff BLOCKED, never
// SETTLED. The caller supplies the verified gathered evidence + metadata.
func (w *Worker) VerifyAndSettleTrusted(ctx context.Context, handoff OutboxMessage, g gatheredEvidence, meta operationMeta, policyVersion uint64) (*settlementOutcome, error) {
	if w.reader == nil {
		return nil, fmt.Errorf("settlement: no real chain reader bound — SETTLED is DENIED (fail-closed)")
	}
	if g.Root == "" {
		return nil, fmt.Errorf("settlement: empty evidence root — cannot settle (fail-closed)")
	}
	now := uint64(time.Now().Unix())
	if policyVersion == 0 {
		policyVersion = 1
	}

	cand := deposition.AnchorCandidate{
		AnchorID:     handoff.EvidenceBatchID,
		EvidenceRoot: g.Root,
		TxHash:       handoff.TxHash,
		Source:       chainAnchorSource, // independent of the settlement plane
		SubmittedAt:  now,
	}
	// Rebuild the anchor receipt from the REAL chain (fail-closed on fabricated
	// tx / wrong block / missing root).
	rc, err := deposition.RebuildAnchorReceiptFromChain(ctx, w.reader, cand, policyVersion)
	if err != nil {
		return nil, fmt.Errorf("settlement: real-chain anchor rebuild failed: %w", err)
	}
	if !rc.Anchored() {
		status, why := rc.Check()
		return nil, fmt.Errorf("settlement: anchor not fully anchored (%s): %s — BLOCKED (D2 hard rule)", status, why)
	}

	s := &evidencev29.Settlement{
		SettlementID:  settleID(handoff.OperationID),
		Type:          settlementTypeOf(meta.BusinessType),
		OperationID:   handoff.OperationID,
		AuthDomain:    settlementRole.PlatformID,
		PolicyVersion: policyVersion,
		SubmitterID:   settlementRole.RoleID,
	}
	if err := evidencev29.Propose(s); err != nil {
		return nil, err
	}
	if err := s.CollectEvidence(g.Root, handoff.EvidenceBatchID); err != nil {
		return nil, err
	}
	if err := s.CompleteEvidence(); err != nil {
		return nil, err
	}
	if err := s.AnchorPending(); err != nil {
		return nil, err
	}
	if err := s.ApplyAnchor(rc); err != nil {
		return nil, fmt.Errorf("settlement: apply anchor: %w", err)
	}

	// derive the terminal result: adverse evidence force an UNTRUSTED settlement
	// (no fabricated positive outcome); a fully verified + clean operation is
	// SETTLED_TRUSTED.
	if g.Adverse {
		if err := s.Finalize(string(evidencev29.StateSettledUntrusted), now); err != nil {
			return nil, err
		}
		// Provenance still verified; verdict is informational for the ledger.
		vd, _ := evidencev29.VerifyAnchorProvenance(ctx, w.reader, settlementRole, rc)
		return &settlementOutcome{Settlement: s, Verdict: vd}, nil
	}
	vd, err := evidencev29.SettleTrusted(ctx, w.reader, settlementRole, s, now)
	if err != nil {
		return nil, fmt.Errorf("settlement: trusted settle refused: %w", err)
	}
	return &settlementOutcome{Settlement: s, Verdict: vd}, nil
}

// settlementTypeOf maps the operations business_type to the §46 settlement type.
func settlementTypeOf(businessType string) evidencev29.SettlementType {
	switch businessType {
	case "OTA":
		return evidencev29.SettlementUpgrade
	case "DIGITAL_KEY", "DIGITALKEY":
		return evidencev29.SettlementDigitalKey
	case "OFFLINE_DK", "OFFLINE_DK_RECONCILE":
		// RM2-08H offline digital-key reconcile is a digital-key settlement
		// (not a generic UPGRADE): the offline-DK reconcile handler registers the
		// operation with business_type=OFFLINE_DK_RECONCILE (digital_key_offline
		// _reconcile.go). Mapping it to SettlementDigitalKey keeps the on-chain
		// settlement semantically typed as DIGITAL_KEY so an auditor reading
		// settlement_record sees the correct domain.
		return evidencev29.SettlementDigitalKey
	case "V2X":
		return evidencev29.SettlementV2XEvent
	default:
		return evidencev29.SettlementUpgrade
	}
}

func upperAuth(s string) string {
	out := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			c = c - 'a' + 'A'
		}
		out[i] = c
	}
	return string(out)
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if containsSub(s, sub) {
			return true
		}
	}
	return false
}

func containsSub(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// settleID returns a deterministic 64-hex settlement id bound to the operation
// (fits settlement_record.settlement_id VARCHAR(64)). A settlement is a pure
// function of its originating operation, so the id is reproducible across
// crash-retry and guarantees the idempotent upsert deduplicates re-delivery.
func settleID(operationID string) string {
	h := sha256.Sum256([]byte("AEGIS:SETTLE:" + operationID))
	return hex.EncodeToString(h[:])
}

// verifyID returns the 64-hex settlement_provenance_verification primary key.
func verifyID(operationID string) string {
	h := sha256.Sum256([]byte("AEGIS:VERIFY:" + operationID))
	return hex.EncodeToString(h[:])
}
