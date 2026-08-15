// e2e_store.go — MySQL-backed OTA E2E trace persistence (V2.9.2 §100.1 P0-4).
//
// The production OTA closed loop threads `operation_id` across
// authorize -> recheck -> receipt -> evidence -> anchor -> settlement -> feedback
// and the audit trail must be rebuildable from that single id (V2.9.2 §97
// GovernedOperationEnvelope: operation_id must thread through API, worker,
// Evidence, Settlement and audit export; never "authorize operation A, settle
// operation C").
//
// This store persists each stage into the EXISTING migration tables only — it
// does NOT introduce a new migration (migration numbering is governance-gated).
// Three tables carry the authoritative trace:
//
//   - settlement_provenance_verification  (up75, G4 oracle ledger) — keyed by
//     operation_id, holds the cross-platform verdict after real-chain anchoring.
//   - evidence_events / evidence_anchors  (up14/up15) — the evidence records.
//   - trust_events                        (up42) — the "next version" trust feedback
//     (TrustEvent, versioned; never a bare trust_score -= n).
//
// Fail-closed: every write returns an error rather than silently dropping a
// stage; the caller can then abort rather than ship a partial trace. All ids
// are 0x64-length hashes so they fit the VARCHAR(64) schema keys.

package ota

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	"aegisdrive/trustevents"
)

func hexID(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// otaIdx returns a 0x-prefixed 66-char index that satisfies the otaupgrade
// 0x-index format invariant (isIndex length==66, 0x prefix + 64 lower-hex),
// used by the OTA authorize path (ReleaseID/PermitID/Transition...).
func otaIdx(plainHex string) string {
	if len(plainHex) == 64 {
		return "0x" + plainHex
	}
	return plainHex
}

// e2ePersistence is the MySQL-backed stage writer for the OTA production loop.
type e2ePersistence struct {
	db *sql.DB
}

// newE2EPersistence builds the persistence handle. A nil db yields a writer
// whose every method fails closed (no dirty partial writes).
func newE2EPersistence(db *sql.DB) *e2ePersistence {
	return &e2ePersistence{db: db}
}

// persistEvidence writes an evidence record + chain anchor row (up14/up15).
func (p *e2ePersistence) persistEvidence(ctx context.Context, operationID, evidenceID, eventHash, payloadJSON, gatewayID, vehicleID, status, txHash string, blockNumber int64, chainMode string) error {
	if p == nil || p.db == nil {
		return errors.New("ota-e2e: no db for evidence persistence (fail-closed)")
	}
	if _, err := p.db.ExecContext(ctx,
		`INSERT INTO evidence_events (evidence_id, event_type, event_hash, payload_json, gateway_id, vehicle_id, status, operation_id)
		 VALUES (?, 'OTA_EVENT', ?, ?, ?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE event_hash = VALUES(event_hash), status = VALUES(status), operation_id = VALUES(operation_id)`,
		evidenceID, eventHash, payloadJSON, gatewayID, vehicleID, status, operationID,
	); err != nil {
		return fmt.Errorf("ota-e2e: persist evidence_events: %w", err)
	}
	if _, err := p.db.ExecContext(ctx,
		`INSERT INTO evidence_anchors (evidence_id, tx_hash, block_number, chain_mode, chain_id, anchored_at)
		 VALUES (?, ?, ?, ?, 'besu-gb44495', NOW())
		 ON DUPLICATE KEY UPDATE tx_hash = VALUES(tx_hash), block_number = VALUES(block_number)`,
		evidenceID, txHash, blockNumber, chainMode,
	); err != nil {
		return fmt.Errorf("ota-e2e: persist evidence_anchors: %w", err)
	}
	return nil
}

// persistSettlementVerdict writes the G4 cross-platform settlement verdict,
// keyed by operation_id (up75 oracle ledger). created_at is a required NOT NULL
// BIGINT column (no default), so it is always supplied by the caller.
func (p *e2ePersistence) persistSettlementVerdict(ctx context.Context, verificationID, settlementID, operationID, txHash string, blockNumber uint64, onChainRoot, localRoot string, rootMatch, platformIndependent, txFoundOnChain bool, finalized, verified bool, deniedReason string, now, policyVersion uint64, status string) error {
	if p == nil || p.db == nil {
		return errors.New("ota-e2e: no db for settlement persistence (fail-closed)")
	}
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO settlement_provenance_verification
		   (verification_id, settlement_id, anchor_id, operation_id,
		    source_platform, settlement_platform, settlement_role_id,
		    tx_hash, block_number, on_chain_root, local_root, root_match,
		    platform_independent, tx_found_on_chain, finalized, verified,
		    denied_reason, verdict_at, policy_version, content_hash, status,
		    created_at, effective_block, chain_tx_hash)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE
		    settlement_id = VALUES(settlement_id), verified = VALUES(verified),
		    root_match = VALUES(root_match), denied_reason = VALUES(denied_reason),
		    verdict_at = VALUES(verdict_at), status = VALUES(status)`,
		verificationID, settlementID, operationID, operationID,
		"chain-anchor-plane", "evidence-settlement-plane", "ota-settlement-role",
		txHash, blockNumber, onChainRoot, localRoot, rootMatch,
		platformIndependent, txFoundOnChain, finalized, verified,
		deniedReason, now, policyVersion, "", status,
		now, blockNumber, txHash,
	)
	if err != nil {
		return fmt.Errorf("ota-e2e: persist settlement_provenance_verification: %w", err)
	}
	return nil
}

// trustEvent is the "next-version" trust feedback carrier (V2.9.2 §99). It is a
// versioned TrustEvent, NOT a bare score decrement. CARD-19: the actual
// trust_events write goes through the shared single semantic writer
// (packages/trustevents Post); this struct is the worker-side carrier.
type trustEvent struct {
	TrustEventID  string
	SubjectID     string
	VehicleID     string
	GatewayID     string
	Domain        string
	EventType     string
	ReasonCode    string
	ScoreBefore   int
	ScoreAfter    int
	ServiceBefore string
	ServiceAfter  string
	EvidenceID    string
}

// persistTrustEvent writes a versioned TrustEvent to trust_events (up42) via
// the SHARED single semantic writer (CARD-13 + CARD-19: packages/trustevents
// Post is the only INSERT owner; no dual-track). The deterministic
// TrustEventID (hexID("trust", operationID)) makes replay idempotent through
// the shared writer's ON DUPLICATE KEY UPDATE.
func (p *e2ePersistence) persistTrustEvent(ctx context.Context, e trustEvent) error {
	if p == nil || p.db == nil {
		return errors.New("ota-e2e: no db for trust feedback (fail-closed)")
	}
	scoreBefore, scoreAfter := e.ScoreBefore, e.ScoreAfter
	terr := trustevents.Post(ctx, p.db, trustevents.TrustEvent{
		TrustEventID:        e.TrustEventID,
		SubjectID:           e.SubjectID,
		VehicleID:           e.VehicleID,
		GatewayID:           e.GatewayID,
		Domain:              e.Domain,
		EventType:           e.EventType,
		ReasonCode:          e.ReasonCode,
		ScoreBefore:         &scoreBefore,
		ScoreAfter:          &scoreAfter,
		ServiceStatusBefore: e.ServiceBefore,
		ServiceStatusAfter:  e.ServiceAfter,
		EvidenceID:          e.EvidenceID,
	})
	if terr != nil {
		return fmt.Errorf("ota-e2e: persist trust_events via shared writer: %w", terr)
	}
	return nil
}
