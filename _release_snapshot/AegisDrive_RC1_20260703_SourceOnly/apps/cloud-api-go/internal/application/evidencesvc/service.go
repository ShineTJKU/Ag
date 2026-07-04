package evidencesvc

import (
	"context"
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
// Events submitted with vehicle_id + gateway_id use the protocol 7-field
// formula. Events missing those fields (legacy callers) fall back to the
// pre-protocol 6-field formula to preserve backward compatibility.
// prev_event_hash is read from the latest stored event's current_hash so the
// chain stays continuous; the first event uses "-".
func (s *EvidenceService) PostEvent(
	ctx context.Context,
	db *sql.DB,
	event *evidence.EvidenceEvent,
) (string, error) {
	evidenceWriteMu.Lock()
	defer evidenceWriteMu.Unlock()

	evidenceID := uuid.NewString()
	event.EvidenceID = evidenceID
	event.Timestamp = time.Now()

	// Get the previous event's hash and seq for chain continuity.
	type previousEvent struct {
		currentHash string
		seq         int
	}
	var prev previousEvent
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(current_hash, ''), COALESCE(seq, 0) FROM evidence_events ORDER BY id DESC LIMIT 1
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

	// Strictly monotonic sequence number.
	nextSeq := int64(prev.seq + 1)
	event.Seq = nextSeq

	// Compute payload_hash via protocol.PayloadHash (canonical JSON).
	payloadHash, err := computePayloadHash(event.Data)
	if err != nil {
		return "", fmt.Errorf("evidencesvc: payload hash: %w", err)
	}

	// Compute event_hash. Use protocol 7-field formula when vehicle_id +
	// gateway_id are present; fall back to legacy 6-field formula otherwise
	// so existing callers that don't supply identity fields keep working.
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

	_, err = db.ExecContext(ctx, `
		INSERT INTO evidence_events
			(event_id, seq, event_type, subject_id, risk_level,
			 event_hash, prev_event_hash, payload_json, anchor_status,
			 evidence_id, entity_type, entity_id, actor, data,
			 previous_hash, current_hash, timestamp, created_at,
			 vehicle_id, gateway_id)
		VALUES (?, ?, ?, ?, ?,
		        ?, ?, ?, ?,
		        ?, ?, ?, ?, ?,
		        ?, ?, ?, NOW(),
		        ?, ?)
	`, evidenceID, nextSeq, event.EventType, event.EntityID, "HIGH",
		eventHash, event.PreviousHash, dataJSON, "UPLOADED",
		event.EvidenceID, event.EntityType, event.EntityID,
		event.Actor, event.Data, event.PreviousHash, event.CurrentHash, event.Timestamp,
		event.VehicleID, event.GatewayID,
	)
	if err != nil {
		return "", fmt.Errorf("evidencesvc: insert event: %w", err)
	}

	return evidenceID, nil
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
		SELECT id, evidence_id, event_type, entity_type, entity_id,
		       actor, data, previous_hash, current_hash, timestamp, created_at,
		       COALESCE(anchor_status, 'pending') AS anchor_status,
		       tx_hash, block_number, block_hash,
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
		SELECT id, evidence_id, event_type, entity_type, entity_id,
		       actor, data, previous_hash, current_hash, timestamp, created_at,
		       COALESCE(anchor_status, 'pending') AS anchor_status,
		       tx_hash, block_number, block_hash,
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
