package evidencesvc

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"aegisdrive/cloud-api-go/internal/domain/evidence"
	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
	"aegisdrive/cloud-api-go/internal/protocol"
)

// EvidenceService provides evidence event recording and chain verification.
type EvidenceService struct{}

var evidenceWriteMu sync.Mutex

// NewEvidenceService creates a new EvidenceService.
func NewEvidenceService() *EvidenceService {
	return &EvidenceService{}
}

// CallerSuppliedFieldError is returned when a caller tries to supply a
// canonical field (sequence, hashes, anchor_status, evidence_id) directly.
// BINDING CARD-02 STRICT: caller supplied → REJECT (previously silently
// overwritten, which let non-canonical writers pretend to own the chain).
type CallerSuppliedFieldError struct{ Field string }

func (e *CallerSuppliedFieldError) Error() string {
	return "evidencesvc: caller supplied canonical field: " + e.Field
}

// PostEvent records a new evidence event onto the hash chain and returns its
// evidence ID.
//
// Hash formula follows Protocol Contract v1 §8.1:
//
//	payload_hash   = sha256_hex(canonical_json(payload))
//	event_hash     = sha256_hex(
//	    protocol_version | vehicle_id | gateway_id | event_type |
//	    sequence_number | prev_event_hash | payload_hash
//	)
//
// BINDING CARD-02 (owner adjudication 2026-08-15): PostEvent is the ONLY
// semantic writer of evidence_events. It enforces:
//   - STRICT: caller-supplied sequence/hash/anchor_status/evidence_id → REJECT
//   - Transactional Global Chain Head: head-row lock + sequence allocation +
//     prev_hash binding + hash computation + insert + commit in ONE
//     transaction, so sequence allocation is serialized across processes
//     (the process-local mutex is only a fast path)
//   - Idempotency: when ProducerID + IdempotencyKey are supplied, evidence_id
//     is derived deterministically and an already-processed logical request
//     returns the existing id (safe no-op)
//   - Historical noncanonical evidence is PRESERVED, never rewritten
//
// Events submitted with vehicle_id + gateway_id use the protocol 7-field
// formula; legacy callers fall back to the pre-protocol 6-field formula.
func (s *EvidenceService) PostEvent(
	ctx context.Context,
	db *sql.DB,
	event *evidence.EvidenceEvent,
) (string, error) {
	// CARD-02 STRICT: caller-supplied canonical fields are rejected, not
	// silently overwritten.
	if err := rejectCallerSupplied(event); err != nil {
		return "", err
	}

	evidenceWriteMu.Lock()
	defer evidenceWriteMu.Unlock()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("evidencesvc: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// CARD-02 idempotency: deterministic evidence_id from producer identity +
	// idempotency key; an already-processed logical request is a no-op.
	evidenceID := uuid.NewString()
	if event.ProducerID != "" && event.IdempotencyKey != "" {
		evidenceID = idempotentEvidenceID(event.ProducerID, event.IdempotencyKey)
		var existing string
		if err := tx.QueryRowContext(ctx,
			`SELECT evidence_id FROM evidence_events WHERE evidence_id = ?`, evidenceID).Scan(&existing); err == nil {
			return existing, nil
		}
	}
	event.EvidenceID = evidenceID
	event.Timestamp = time.Now()

	// Transactional Global Chain Head: lock the head row so sequence
	// allocation + prev_hash binding are serialized across processes.
	type previousEvent struct {
		currentHash string
		seq         int
	}
	var prev previousEvent
	err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(current_hash, ''), COALESCE(seq, 0) FROM evidence_events ORDER BY id DESC LIMIT 1 FOR UPDATE
	`).Scan(&prev.currentHash, &prev.seq)
	if err != nil && err != sql.ErrNoRows {
		return "", fmt.Errorf("evidencesvc: query previous hash: %w", err)
	}

	// prev_event_hash: "-" for the first event, otherwise the last event's current_hash.
	prevHash := prev.currentHash
	if prevHash == "" {
		prevHash = protocol.FirstEventPrevHash
	}
	event.PreviousHash = prevHash

	// Strictly monotonic sequence number, allocated under the head lock.
	nextSeq := int64(prev.seq + 1)
	event.Seq = nextSeq

	// Compute payload_hash via protocol.PayloadHash (canonical JSON).
	payloadHash, err := computePayloadHash(event.Data)
	if err != nil {
		return "", fmt.Errorf("evidencesvc: payload hash: %w", err)
	}

	// Compute event_hash. Use protocol 7-field formula when vehicle_id +
	// gateway_id are present; fall back to legacy 6-field formula otherwise.
	var eventHash string
	if event.VehicleID != "" && event.GatewayID != "" {
		eventHash = protocol.EventHash(
			protocol.ProtocolVersion,
			event.VehicleID,
			event.GatewayID,
			event.EventType,
			nextSeq,
			prevHash,
			payloadHash,
		)
	} else {
		eventHash = legacyEventHash(prevHash, event.EventType, event.EntityType,
			event.EntityID, event.Data, event.Timestamp)
	}
	event.CurrentHash = eventHash

	// Ensure data is valid JSON for the payload_json column.
	dataJSON := event.Data
	if dataJSON == "" {
		dataJSON = "{}"
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO evidence_events
			(event_id, seq, event_type, subject_id, risk_level,
			 event_hash, prev_event_hash, payload_json, anchor_status,
			 evidence_id, entity_type, entity_id, actor, data,
			 previous_hash, current_hash, timestamp, created_at,
			 vehicle_id, gateway_id, operation_id)
		VALUES (?, ?, ?, ?, ?,
		        ?, ?, ?, ?,
		        ?, ?, ?, ?, ?,
		        ?, ?, ?, NOW(),
		        ?, ?, ?)
	`, evidenceID, nextSeq, event.EventType, event.EntityID, "HIGH",
		eventHash, event.PreviousHash, dataJSON, "UPLOADED",
		event.EvidenceID, event.EntityType, event.EntityID,
		event.Actor, event.Data, event.PreviousHash, event.CurrentHash, event.Timestamp,
		event.VehicleID, event.GatewayID, event.OperationID,
	); err != nil {
		return "", fmt.Errorf("evidencesvc: insert event: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("evidencesvc: commit: %w", err)
	}
	return evidenceID, nil
}

// rejectCallerSupplied enforces CARD-02 STRICT: sequence/hash/anchor_status/
// evidence_id are owned by the canonical writer and must not be supplied by
// callers (previous behavior silently overwrote them).
func rejectCallerSupplied(event *evidence.EvidenceEvent) error {
	switch {
	case event.Seq != 0:
		return &CallerSuppliedFieldError{Field: "seq"}
	case event.CurrentHash != "":
		return &CallerSuppliedFieldError{Field: "current_hash"}
	case event.PreviousHash != "":
		return &CallerSuppliedFieldError{Field: "previous_hash"}
	case event.AnchorStatus != "":
		return &CallerSuppliedFieldError{Field: "anchor_status"}
	case event.EvidenceID != "":
		return &CallerSuppliedFieldError{Field: "evidence_id"}
	}
	return nil
}

// idempotentEvidenceID derives a deterministic evidence_id from producer
// identity + idempotency key (uuid5 of the logical request digest), so a
// retried logical request maps to the same row (CARD-02 idempotency).
func idempotentEvidenceID(producerID, idempotencyKey string) string {
	digest := sha256.Sum256([]byte(producerID + "\x00" + idempotencyKey))
	return uuid.NewSHA1(uuid.NameSpaceOID, digest[:]).String()
}

// computePayloadHash returns sha256_hex(canonical_json(payload)) per protocol
// §8.1. If data is a valid JSON string it is parsed and re-serialized
// canonically; otherwise the raw string is wrapped as a JSON string value so
// the hash is still deterministic.
func computePayloadHash(data string) (string, error) {
	if data == "" {
		return protocol.PayloadHash(map[string]interface{}{})
	}
	// Try to parse data as JSON; if it parses, canonicalize it.
	var parsed interface{}
	if err := json.Unmarshal([]byte(data), &parsed); err == nil {
		return protocol.PayloadHash(parsed)
	}
	// Not JSON — treat the raw string as a JSON string value.
	return protocol.PayloadHash(data)
}

// legacyEventHash computes the pre-protocol 6-field hash for backward
// compatibility with callers that don't supply vehicle_id/gateway_id.
// Do NOT use for new events — use protocol.EventHash instead.
func legacyEventHash(prevHash, eventType, entityType, entityID, data string, ts time.Time) string {
	payload := fmt.Sprintf("%s|%s|%s|%s|%s|%s",
		prevHash, eventType, entityType, entityID, data, ts.Format(time.RFC3339Nano),
	)
	return appcrypto.SHA256Hex([]byte(payload))
}

// VerifyChainResult holds the result of a chain integrity check.
type VerifyChainResult struct {
	Valid      bool
	Mismatches int
}

// VerifyChain validates the hash chain integrity of all evidence events.
// Returns (valid=true, mismatches=0) when the chain is intact, or
// (valid=false, mismatches=N) where N is the count of broken links.
//
// This function is protocol-aware: events with vehicle_id + gateway_id are
// verified using the protocol 7-field formula; legacy events (no identity
// fields) are verified using the pre-protocol 6-field formula. Old events
// are NOT re-hashed — each event is verified with the formula that was used
// when it was created.
func (s *EvidenceService) VerifyChain(ctx context.Context, db *sql.DB) (VerifyChainResult, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT evidence_id, event_type, entity_type, entity_id, data,
		       previous_hash, current_hash, timestamp,
		       COALESCE(vehicle_id, ''), COALESCE(gateway_id, ''), COALESCE(seq, 0)
		FROM evidence_events ORDER BY id ASC
	`)
	if err != nil {
		return VerifyChainResult{}, fmt.Errorf("evidencesvc: query events: %w", err)
	}
	defer rows.Close()

	var previousHash string
	mismatches := 0
	for rows.Next() {
		var ev evidence.EvidenceEvent
		if err := rows.Scan(
			&ev.EvidenceID, &ev.EventType, &ev.EntityType,
			&ev.EntityID, &ev.Data, &ev.PreviousHash, &ev.CurrentHash, &ev.Timestamp,
			&ev.VehicleID, &ev.GatewayID, &ev.Seq,
		); err != nil {
			return VerifyChainResult{}, fmt.Errorf("evidencesvc: scan event: %w", err)
		}

		var recomputedHash string
		if ev.VehicleID != "" && ev.GatewayID != "" {
			// Protocol 7-field formula.
			payloadHash, _ := computePayloadHash(ev.Data)
			recomputedHash = protocol.EventHash(
				protocol.ProtocolVersion,
				ev.VehicleID,
				ev.GatewayID,
				ev.EventType,
				ev.Seq,
				ev.PreviousHash,
				payloadHash,
			)
		} else {
			// Legacy 6-field formula.
			recomputedHash = legacyEventHash(ev.PreviousHash, ev.EventType, ev.EntityType,
				ev.EntityID, ev.Data, ev.Timestamp)
		}

		if ev.PreviousHash != previousHash && previousHash != "" {
			mismatches++
		}
		if ev.CurrentHash != recomputedHash {
			mismatches++
		}
		previousHash = ev.CurrentHash
	}
	if err := rows.Err(); err != nil {
		return VerifyChainResult{}, fmt.Errorf("evidencesvc: rows iteration: %w", err)
	}

	return VerifyChainResult{Valid: mismatches == 0, Mismatches: mismatches}, nil
}

// ListEvents returns all evidence events.
func (s *EvidenceService) ListEvents(ctx context.Context, db *sql.DB) ([]*evidence.EvidenceEvent, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, evidence_id, COALESCE(event_type,''), COALESCE(entity_type,''), COALESCE(entity_id,''),
		       COALESCE(actor,''), COALESCE(data,''), COALESCE(previous_hash,''), COALESCE(current_hash,''), timestamp, created_at,
		       COALESCE(anchor_status, 'pending') AS anchor_status,
		       COALESCE(tx_hash, ''), COALESCE(block_number, 0), COALESCE(block_hash, ''),
		       COALESCE(vehicle_id, ''), COALESCE(gateway_id, ''), COALESCE(seq, 0)
		FROM evidence_events ORDER BY id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("evidencesvc: list events: %w", err)
	}
	defer rows.Close()

	var events []*evidence.EvidenceEvent
	for rows.Next() {
		ev := &evidence.EvidenceEvent{}
		if err := rows.Scan(
			&ev.ID, &ev.EvidenceID, &ev.EventType, &ev.EntityType,
			&ev.EntityID, &ev.Actor, &ev.Data, &ev.PreviousHash,
			&ev.CurrentHash, &ev.Timestamp, &ev.CreatedAt,
			&ev.AnchorStatus, &ev.TxHash, &ev.BlockNumber, &ev.BlockHash,
			&ev.VehicleID, &ev.GatewayID, &ev.Seq,
		); err != nil {
			return nil, fmt.Errorf("evidencesvc: scan event: %w", err)
		}
		events = append(events, ev)
	}
	return events, rows.Err()
}

// EvidenceSequencer provides monotonic sequence numbers per gateway_id.
type EvidenceSequencer struct {
	mu sync.Mutex
}

// NewEvidenceSequencer creates a new EvidenceSequencer.
func NewEvidenceSequencer() *EvidenceSequencer {
	return &EvidenceSequencer{}
}

// NextSeq returns the next monotonically increasing seq for a gateway.
func (s *EvidenceSequencer) NextSeq(ctx context.Context, db *sql.DB) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var maxSeq int
	err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(seq), 0) FROM evidence_events`).Scan(&maxSeq)
	if err != nil {
		return 0, fmt.Errorf("evidencesvc: query max seq: %w", err)
	}
	return maxSeq + 1, nil
}

// GetEvent returns a single evidence event by its evidence ID.
func (s *EvidenceService) GetEvent(ctx context.Context, db *sql.DB, evidenceID string) (*evidence.EvidenceEvent, error) {
	ev := &evidence.EvidenceEvent{}
	err := db.QueryRowContext(ctx, `
		SELECT id, evidence_id, COALESCE(event_type,''), COALESCE(entity_type,''), COALESCE(entity_id,''),
		       COALESCE(actor,''), COALESCE(data,''), COALESCE(previous_hash,''), COALESCE(current_hash,''), timestamp, created_at,
		       COALESCE(anchor_status, 'pending') AS anchor_status,
		       COALESCE(tx_hash, ''), COALESCE(block_number, 0), COALESCE(block_hash, ''),
		       COALESCE(vehicle_id, ''), COALESCE(gateway_id, ''), COALESCE(seq, 0)
		FROM evidence_events WHERE evidence_id = ?
	`, evidenceID).Scan(
		&ev.ID, &ev.EvidenceID, &ev.EventType, &ev.EntityType,
		&ev.EntityID, &ev.Actor, &ev.Data, &ev.PreviousHash,
		&ev.CurrentHash, &ev.Timestamp, &ev.CreatedAt,
		&ev.AnchorStatus, &ev.TxHash, &ev.BlockNumber, &ev.BlockHash,
		&ev.VehicleID, &ev.GatewayID, &ev.Seq,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("evidencesvc: event %s not found", evidenceID)
		}
		return nil, fmt.Errorf("evidencesvc: get event: %w", err)
	}
	return ev, nil
}

// =============================================================================
// Merkle Tree batch integrity verification (Phase E1)
//
// These methods close the off-chain vs on-chain Merkle root verification loop:
//   - VerifyBatchIntegrity: load batch + events, recompute merkle_root / batch_root,
//     verify per-event proofs, optionally compare against on-chain anchored root.
//   - GetMerkleProof: return the stored leaf_hash + proof for a single event.
//   - VerifyEventProof: locally verify a single event's stored proof.
//
// Legacy batches (is_legacy_merkle=1 or merkle_root == batch_root or merkle_root
// is empty) skip Merkle proof verification and only recompute the legacy
// batch_root (concat-hash) for audit continuity.
// =============================================================================

// ChainBatchViewer is the on-chain read interface required for full root
// comparison. It is satisfied naturally by cloud-workers-go/internal/chain.Client
// (duck typing). When nil (chain view not configured), VerifyBatchIntegrity
// skips on-chain comparison and sets OnChainChecked=false.
type ChainBatchViewer interface {
	GetBatchOnChain(ctx context.Context, batchID string) (merkleRoot, prevRoot string, err error)
}

// BatchIntegrityReport is the full result of VerifyBatchIntegrity.
type BatchIntegrityReport struct {
	BatchID              string   `json:"batch_id"`
	IsLegacy             bool     `json:"is_legacy"`
	OffChainMerkleOK     bool     `json:"off_chain_merkle_ok"`
	OffChainLegacyOK     bool     `json:"off_chain_legacy_ok"`
	ProofsOK             bool     `json:"proofs_ok"`
	OnChainRootMatch     bool     `json:"on_chain_root_match"`
	OnChainChecked       bool     `json:"on_chain_checked"`
	EventCount           int      `json:"event_count"`
	RecomputedMerkleRoot string   `json:"recomputed_merkle_root"`
	RecomputedBatchRoot  string   `json:"recomputed_batch_root"`
	OnChainMerkleRoot    string   `json:"on_chain_merkle_root"`
	FailedEvents         []string `json:"failed_events"`
}

// MerkleProofResponse is the response of GetMerkleProof.
type MerkleProofResponse struct {
	BatchID    string               `json:"batch_id"`
	EvidenceID string               `json:"evidence_id"`
	LeafHash   string               `json:"leaf_hash"`
	LeafIndex  int                  `json:"leaf_index"`
	Proof      []protocol.ProofNode `json:"proof"`
	MerkleRoot string               `json:"merkle_root"`
	IsLegacy   bool                 `json:"is_legacy"`
}

// batchRow is the subset of evidence_batches columns needed for verification.
// BINDING CARD-02 / up45: batch_root and is_legacy_merkle are dropped;
// merkle_root is the ONLY integrity root.
type batchRow struct {
	BatchID    string
	MerkleRoot string
	Status     string
	EventCount int
}

// eventRow is the subset of evidence_events columns needed for verification.
type eventRow struct {
	EvidenceID   string
	EventHash    string
	Seq          int64
	LeafHash     sql.NullString
	MerkleIndex  sql.NullInt64
	MerkleProof  sql.NullString
}

// VerifyBatchIntegrity verifies a batch's integrity off-chain (and optionally
// on-chain). It is the main entry point for the verification closed loop.
//
// When chainView is nil, on-chain comparison is skipped (OnChainChecked=false).
// Use VerifyBatchIntegrityWithChain to inject a ChainBatchViewer.
func (s *EvidenceService) VerifyBatchIntegrity(ctx context.Context, db *sql.DB, batchID string) (*BatchIntegrityReport, error) {
	return s.VerifyBatchIntegrityWithChain(ctx, db, batchID, nil)
}

// VerifyBatchIntegrityWithChain is the chain-injectable variant. Callers that
// have a chain.Client can pass it (possibly wrapped) to enable on-chain root
// comparison. cloud-workers-go/internal/chain.Client.GetBatchOnChain naturally
// satisfies ChainBatchViewer.
func (s *EvidenceService) VerifyBatchIntegrityWithChain(ctx context.Context, db *sql.DB, batchID string, chainView ChainBatchViewer) (*BatchIntegrityReport, error) {
	batch, err := loadBatchRow(ctx, db, batchID)
	if err != nil {
		return nil, err
	}
	events, err := loadBatchEventRows(ctx, db, batchID)
	if err != nil {
		return nil, err
	}

	report := &BatchIntegrityReport{
		BatchID:     batchID,
		EventCount:  len(events),
		FailedEvents: []string{},
	}

	// Build hashEntries for recompute (sorted by seq ASC, id ASC — loadBatchEventRows
	// already orders by seq ASC, id ASC).
	entries := make([]protocol.EventHashEntry, 0, len(events))
	for _, ev := range events {
		entries = append(entries, protocol.EventHashEntry{
			SequenceNumber: ev.Seq,
			EventHash:      ev.EventHash,
		})
	}

	// Legacy detection (up45 dropped is_legacy_merkle): legacy = empty or
	// legacy-format merkle root.
	report.IsLegacy = protocol.IsLegacyBatch(batch.MerkleRoot)

	// Legacy batch_root recompute removed: the batch_root column was dropped
	// in up45 (BINDING CARD-02); merkle_root is the only integrity root and
	// legacy audit continuity no longer has a separate concat-hash column.

	if report.IsLegacy {
		// Legacy batches: only verify batch_root (concat-hash). No Merkle proofs.
		report.OffChainMerkleOK = false
		report.ProofsOK = false
	} else {
		// New batches: recompute merkle_root and verify per-event proofs.
		if len(entries) == 0 {
			return nil, fmt.Errorf("evidencesvc: batch %s has no events", batchID)
		}
		recomputedRoot, _, leafHashes, err := protocol.BuildMerkleTree(entries)
		if err != nil {
			return nil, fmt.Errorf("evidencesvc: recompute merkle tree: %w", err)
		}
		report.RecomputedMerkleRoot = recomputedRoot
		report.OffChainMerkleOK = (recomputedRoot == batch.MerkleRoot)

		// Verify each event's stored proof.
		allProofsOK := true
		for i, ev := range events {
			if !ev.LeafHash.Valid || !ev.MerkleProof.Valid {
				report.FailedEvents = append(report.FailedEvents, ev.EvidenceID)
				allProofsOK = false
				continue
			}
			// Cross-check stored leaf_hash matches recomputed leaf hash.
			if ev.LeafHash.String != leafHashes[i] {
				report.FailedEvents = append(report.FailedEvents, ev.EvidenceID)
				allProofsOK = false
				continue
			}
			var proof []protocol.ProofNode
			if err := json.Unmarshal([]byte(ev.MerkleProof.String), &proof); err != nil {
				report.FailedEvents = append(report.FailedEvents, ev.EvidenceID)
				allProofsOK = false
				continue
			}
			if !protocol.VerifyMerkleProof(ev.LeafHash.String, proof, batch.MerkleRoot) {
				report.FailedEvents = append(report.FailedEvents, ev.EvidenceID)
				allProofsOK = false
			}
		}
		report.ProofsOK = allProofsOK
	}

	// On-chain comparison (optional).
	if chainView != nil && batch.Status == "ANCHORED" {
		onChainRoot, _, err := chainView.GetBatchOnChain(ctx, batchID)
		if err != nil {
			// On-chain call failure does not fail the whole report; just mark unchecked.
			report.OnChainChecked = false
		} else if onChainRoot == "" {
			// Batch not found on chain (possibly pruned or never anchored).
			report.OnChainChecked = false
		} else {
			report.OnChainChecked = true
			report.OnChainMerkleRoot = onChainRoot
			// Compare against merkle_root (batch_root dropped in up45).
			// Legacy batches (empty/legacy merkle root) cannot be compared
			// on-chain anymore → match is UNKNOWN (false), never assumed.
			expectedOnChain := batch.MerkleRoot
			if report.IsLegacy {
				report.OnChainRootMatch = false
			} else {
				report.OnChainRootMatch = (onChainRoot == expectedOnChain)
			}
		}
	}

	return report, nil
}

// GetMerkleProof returns the stored Merkle proof for a single event.
// Legacy batches return an error (no Merkle proof stored).
func (s *EvidenceService) GetMerkleProof(ctx context.Context, db *sql.DB, batchID, evidenceID string) (*MerkleProofResponse, error) {
	batch, err := loadBatchRow(ctx, db, batchID)
	if err != nil {
		return nil, err
	}
	if protocol.IsLegacyBatch(batch.MerkleRoot) {
		return nil, fmt.Errorf("evidencesvc: legacy batch %s has no merkle proof", batchID)
	}
	ev, err := loadSingleEventRow(ctx, db, batchID, evidenceID)
	if err != nil {
		return nil, err
	}
	if !ev.LeafHash.Valid || !ev.MerkleProof.Valid {
		return nil, fmt.Errorf("evidencesvc: event %s in batch %s has no stored merkle proof", evidenceID, batchID)
	}
	var proof []protocol.ProofNode
	if err := json.Unmarshal([]byte(ev.MerkleProof.String), &proof); err != nil {
		return nil, fmt.Errorf("evidencesvc: unmarshal merkle proof for %s: %w", evidenceID, err)
	}
	leafIndex := 0
	if ev.MerkleIndex.Valid {
		leafIndex = int(ev.MerkleIndex.Int64)
	}
	return &MerkleProofResponse{
		BatchID:    batchID,
		EvidenceID: evidenceID,
		LeafHash:   ev.LeafHash.String,
		LeafIndex:  leafIndex,
		Proof:      proof,
		MerkleRoot: batch.MerkleRoot,
		IsLegacy:   false,
	}, nil
}

// VerifyEventProof locally verifies a single event's stored Merkle proof
// against the batch's stored merkle_root. Returns true if the proof is valid.
// Legacy batches return an error.
func (s *EvidenceService) VerifyEventProof(ctx context.Context, db *sql.DB, batchID, evidenceID string) (bool, error) {
	resp, err := s.GetMerkleProof(ctx, db, batchID, evidenceID)
	if err != nil {
		return false, err
	}
	return protocol.VerifyMerkleProof(resp.LeafHash, resp.Proof, resp.MerkleRoot), nil
}

// loadBatchRow loads the subset of evidence_batches columns needed for
// integrity verification.
func loadBatchRow(ctx context.Context, db *sql.DB, batchID string) (*batchRow, error) {
	var b batchRow
	var merkleRoot sql.NullString
	err := db.QueryRowContext(ctx, `
		SELECT batch_id, COALESCE(merkle_root, ''),
		       COALESCE(status, ''), COALESCE(event_count, 0)
		FROM evidence_batches WHERE batch_id = ?
	`, batchID).Scan(&b.BatchID, &merkleRoot, &b.Status, &b.EventCount)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("evidencesvc: batch %s not found", batchID)
		}
		return nil, fmt.Errorf("evidencesvc: load batch: %w", err)
	}
	b.MerkleRoot = merkleRoot.String
	return &b, nil
}

// loadBatchEventRows loads all events for a batch, ordered by seq ASC, id ASC
// (the canonical Merkle leaf order, matching evidence/worker.go ClaimBatch).
func loadBatchEventRows(ctx context.Context, db *sql.DB, batchID string) ([]eventRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT evidence_id,
		       COALESCE(NULLIF(current_hash, ''), NULLIF(event_hash, ''), evidence_id),
		       COALESCE(seq, 0),
		       leaf_hash, merkle_index, merkle_proof
		FROM evidence_events
		WHERE batch_id = ?
		ORDER BY seq ASC, id ASC
	`, batchID)
	if err != nil {
		return nil, fmt.Errorf("evidencesvc: query batch events: %w", err)
	}
	defer rows.Close()
	var events []eventRow
	for rows.Next() {
		var ev eventRow
		if err := rows.Scan(&ev.EvidenceID, &ev.EventHash, &ev.Seq, &ev.LeafHash, &ev.MerkleIndex, &ev.MerkleProof); err != nil {
			return nil, fmt.Errorf("evidencesvc: scan batch event: %w", err)
		}
		events = append(events, ev)
	}
	return events, rows.Err()
}

// loadSingleEventRow loads a single event's Merkle-related columns.
func loadSingleEventRow(ctx context.Context, db *sql.DB, batchID, evidenceID string) (*eventRow, error) {
	var ev eventRow
	err := db.QueryRowContext(ctx, `
		SELECT evidence_id,
		       COALESCE(NULLIF(current_hash, ''), NULLIF(event_hash, ''), evidence_id),
		       COALESCE(seq, 0),
		       leaf_hash, merkle_index, merkle_proof
		FROM evidence_events
		WHERE batch_id = ? AND evidence_id = ?
	`, batchID, evidenceID).Scan(&ev.EvidenceID, &ev.EventHash, &ev.Seq, &ev.LeafHash, &ev.MerkleIndex, &ev.MerkleProof)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("evidencesvc: event %s not found in batch %s", evidenceID, batchID)
		}
		return nil, fmt.Errorf("evidencesvc: load event: %w", err)
	}
	return &ev, nil
}
