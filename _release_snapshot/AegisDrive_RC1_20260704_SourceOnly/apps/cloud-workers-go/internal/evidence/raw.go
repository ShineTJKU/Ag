package evidence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"aegisdrive/cloud-workers-go/internal/protocol"
)

// RawEvidence is the message structure from vehicle.evidence.raw stream.
// This is the canonical wire format for raw evidence events from vehicles/gateways.
type RawEvidence struct {
	VehicleID      string `json:"vehicle_id"`
	GatewayID      string `json:"gateway_id"`
	EventType      string `json:"event_type"`
	EventHash      string `json:"event_hash"`
	PrevEventHash  string `json:"prev_event_hash"`
	PayloadHash    string `json:"payload_hash"`
	Payload        string `json:"payload"`
	Timestamp      int64  `json:"timestamp"`
	Signature      string `json:"signature"`       // vehicle/gateway signature over payload
	SignerPublicKey string `json:"signer_public_key"` // public key that signed the payload
	Domain         string `json:"domain"`          // e.g. "OTA", "V2X", "DIGITAL_KEY"
	RiskLevel      string `json:"risk_level"`      // CRITICAL, HIGH, MEDIUM, LOW, NONE
	SequenceNumber int64  `json:"sequence_number"` // monotonic sequence from the vehicle
}

// NormalizedEvent is the canonical form that maps to evidence_events rows.
type NormalizedEvent struct {
	EvidenceID   string
	EventID      string
	EventType    string
	EntityType   string
	EntityID     string
	VehicleID    string
	GatewayID    string
	PreviousHash string
	CurrentHash  string
	PayloadHash  string
	Data         string
	Timestamp    time.Time
	Seq          int64
	SubjectID    string
	RiskLevel    string
	Actor        string
	Domain       string
	Signature    string
}

// NormalizeRawEvidence converts a RawEvidence message into a NormalizedEvent
// suitable for insertion into evidence_events table.
func NormalizeRawEvidence(raw RawEvidence) (*NormalizedEvent, error) {
	if raw.VehicleID == "" && raw.GatewayID == "" {
		return nil, fmt.Errorf("raw evidence: vehicle_id or gateway_id is required")
	}
	if raw.EventType == "" {
		return nil, fmt.Errorf("raw evidence: event_type is required")
	}

	// Derive canonical hash fields
	prevHash := raw.PrevEventHash
	if prevHash == "" && raw.EventHash != "" {
		// If prev_event_hash is not explicitly set, use event_hash as fallback
		prevHash = ""
	}

	// payload_hash: use provided value (backward compat) or compute via protocol.
	// Old events that already carry payload_hash are NOT re-hashed.
	payloadHash := raw.PayloadHash
	if payloadHash == "" {
		// Compute payload_hash via Protocol Contract v1 §8.1:
		//   sha256_hex(canonical_json(payload))
		// If the payload is a JSON string, parse it first so canonical JSON
		// sorts object keys. Otherwise hash the string literal.
		payloadHash = computePayloadHash(raw.Payload)
	}

	// event_hash (current_hash): use provided value (backward compat) or compute
	// via Protocol Contract v1 §8.1 7-field formula. Old events that already
	// carry event_hash are NOT re-hashed.
	currentHash := raw.EventHash
	if currentHash == "" {
		prevForHash := prevHash
		if prevForHash == "" {
			prevForHash = protocol.FirstEventPrevHash
		}
		currentHash = protocol.EventHash(
			protocol.ProtocolVersion,
			raw.VehicleID,
			raw.GatewayID,
			raw.EventType,
			raw.SequenceNumber,
			prevForHash,
			payloadHash,
		)
	}

	evidenceID := fmt.Sprintf("EVID-%s-%s-%d",
		raw.VehicleID, raw.EventType, raw.SequenceNumber)
	eventID := raw.EventHash
	if eventID == "" {
		eventID = currentHash
	}

	timestamp := time.Unix(raw.Timestamp, 0)
	if raw.Timestamp == 0 {
		timestamp = time.Now().UTC()
	}

	dataJSON, _ := json.Marshal(raw)

	entityType := "vehicle"
	entityID := raw.VehicleID
	if raw.VehicleID == "" {
		entityType = "gateway"
		entityID = raw.GatewayID
	}

	riskLevel := strings.ToUpper(raw.RiskLevel)
	if riskLevel == "" {
		riskLevel = "MEDIUM"
	}

	return &NormalizedEvent{
		EvidenceID:   evidenceID,
		EventID:      eventID,
		EventType:    raw.EventType,
		EntityType:   entityType,
		EntityID:     entityID,
		VehicleID:    raw.VehicleID,
		GatewayID:    raw.GatewayID,
		PreviousHash: prevHash,
		CurrentHash:  currentHash,
		PayloadHash:  payloadHash,
		Data:         string(dataJSON),
		Timestamp:    timestamp,
		Seq:          raw.SequenceNumber,
		SubjectID:    entityID,
		RiskLevel:    riskLevel,
		Actor:        raw.GatewayID,
		Domain:       raw.Domain,
		Signature:    raw.Signature,
	}, nil
}

// DedupKey returns a unique key for deduplication.
// Evidence is deduplicated by (vehicle_id, event_type, sequence_number) tuple.
func (r RawEvidence) DedupKey() string {
	return fmt.Sprintf("%s:%s:%d", r.VehicleID, r.EventType, r.SequenceNumber)
}

// ValidateSignature checks if the raw evidence has a valid signature.
// PARTIAL: Signature verification boundary is defined but implementation
// requires integration with the vehicle/gateway key registry.
// Currently accepts events without signatures as LOCAL_ONLY trust level.
func (r RawEvidence) ValidateSignature() error {
	if r.Signature == "" {
		return nil // LOCAL_ONLY events don't require signature
	}
	// PARTIAL: Full signature verification pending key registry integration.
	// Current boundary: signature presence is recorded, verification is deferred.
	return nil
}

// InsertNormalizedEvent writes a NormalizedEvent into the evidence_events table.
//
// Idempotency: the INSERT uses ON DUPLICATE KEY UPDATE against the unique
// evidence_id index, so reprocessing the same raw evidence (which derives a
// deterministic evidence_id) is a safe no-op.
//
// The event is stored with anchor_status = 'UPLOADED' and batch_id = NULL so
// the existing evidence-worker batching loop picks it up for merkle batching
// and on-chain anchoring.
//
// Note: the evidence_events table does not carry dedicated columns for
// payload_hash, domain, or signature (see migrations.go). These values are
// preserved verbatim inside the `data` JSON column, which holds the full
// serialized RawEvidence wire message.
func InsertNormalizedEvent(ctx context.Context, db *sql.DB, ev *NormalizedEvent) error {
	if ev == nil {
		return fmt.Errorf("insert normalized event: nil event")
	}
	data := ev.Data
	if data == "" {
		data = "{}"
	}
	_, err := db.ExecContext(ctx, `
INSERT INTO evidence_events
  (evidence_id, event_id, event_type, entity_type, entity_id,
   vehicle_id, gateway_id, previous_hash, current_hash,
   data, timestamp, seq, subject_id, risk_level, actor,
   anchor_status, batch_id, batching_at, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'UPLOADED', NULL, NULL, NOW())
ON DUPLICATE KEY UPDATE evidence_id = evidence_id`,
		nullableString(ev.EvidenceID),
		nullableString(ev.EventID),
		nullableString(ev.EventType),
		nullableString(ev.EntityType),
		nullableString(ev.EntityID),
		nullableString(ev.VehicleID),
		nullableString(ev.GatewayID),
		nullableString(ev.PreviousHash),
		nullableString(ev.CurrentHash),
		data,
		ev.Timestamp.UTC(),
		ev.Seq,
		nullableString(ev.SubjectID),
		nullableString(ev.RiskLevel),
		nullableString(ev.Actor),
	)
	if err != nil {
		return fmt.Errorf("insert evidence_events: %w", err)
	}
	return nil
}

// nullableString converts an empty string to nil so the column stores NULL
// instead of an empty string for missing values.
func nullableString(value string) interface{} {
	if value == "" {
		return nil
	}
	return value
}

// computePayloadHash computes sha256_hex(canonical_json(payload)) per Protocol
// Contract v1 §8.1. If payload is a JSON string, it is parsed first so object
// keys are sorted by the canonical JSON serializer. Non-JSON payloads are
// hashed as JSON string literals (the canonical form of a bare string).
func computePayloadHash(payload string) string {
	if payload == "" {
		// Empty payload hashes as canonical JSON "null" so the hash is
		// deterministic and matches the C++ side which treats empty as null.
		h, _ := protocol.PayloadHash(nil)
		return h
	}
	var parsed interface{}
	if err := json.Unmarshal([]byte(payload), &parsed); err == nil {
		h, _ := protocol.PayloadHash(parsed)
		return h
	}
	// Non-JSON payload: hash as canonical JSON string literal.
	h, _ := protocol.PayloadHash(payload)
	return h
}
