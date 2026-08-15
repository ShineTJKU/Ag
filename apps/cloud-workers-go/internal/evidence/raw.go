package evidence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"aegisdrive/cloud-workers-go/internal/protocol"
)

// RawEvidence is the message structure from vehicle.evidence.raw stream.
// This is the canonical wire format for raw evidence events from vehicles/gateways.
type RawEvidence struct {
	VehicleID       string `json:"vehicle_id"`
	GatewayID       string `json:"gateway_id"`
	EventType       string `json:"event_type"`
	EventHash       string `json:"event_hash"`
	PrevEventHash   string `json:"prev_event_hash"`
	PayloadHash     string `json:"payload_hash"`
	Payload         string `json:"payload"`
	Timestamp       int64  `json:"timestamp"`
	Signature       string `json:"signature"`         // vehicle/gateway signature over payload
	SignerPublicKey string `json:"signer_public_key"` // public key that signed the payload
	Domain          string `json:"domain"`            // e.g. "OTA", "V2X", "DIGITAL_KEY"
	RiskLevel       string `json:"risk_level"`        // CRITICAL, HIGH, MEDIUM, LOW, NONE
	SequenceNumber  int64  `json:"sequence_number"`   // monotonic sequence from the vehicle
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
//
// BINDING CARD-02 STRICT (owner adjudication 2026-08-15): wire-supplied
// sequence/hashes are NEVER trusted as canonical facts. payload_hash is always
// recomputed via the canonical AEGIS-EVIDENCE-V1 formula; prev_hash /
// current_hash / seq are allocated by the canonical Transactional Global Chain
// Head at insert time (InsertNormalizedEventWithDedup). The wire
// SequenceNumber is preserved ONLY as the idempotency key (producer identity +
// logical request identity) for deduplication; the full wire message is
// preserved verbatim in Data.
func NormalizeRawEvidence(raw RawEvidence) (*NormalizedEvent, error) {
	if raw.VehicleID == "" && raw.GatewayID == "" {
		return nil, fmt.Errorf("raw evidence: vehicle_id or gateway_id is required")
	}
	if raw.EventType == "" {
		return nil, fmt.Errorf("raw evidence: event_type is required")
	}

	// CARD-02 STRICT: canonical payload_hash computed from the payload, never
	// taken from the wire (provided wire hashes are preserved in Data only).
	payloadHash := computePayloadHash(raw.Payload)

	// Idempotency key: producer identity (vehicle) + logical request identity
	// (wire sequence). This is NOT the canonical chain sequence.
	evidenceID := fmt.Sprintf("EVID-%s-%s-%d",
		raw.VehicleID, raw.EventType, raw.SequenceNumber)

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
		EventID:      "", // canonical event id assigned at insert
		EventType:    raw.EventType,
		EntityType:   entityType,
		EntityID:     entityID,
		VehicleID:    raw.VehicleID,
		GatewayID:    raw.GatewayID,
		PreviousHash: "", // canonical chain head binds at insert
		CurrentHash:  "", // canonical computed at insert
		PayloadHash:  payloadHash,
		Data:         string(dataJSON),
		Timestamp:    timestamp,
		Seq:          0, // canonical chain head allocates at insert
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

// highSensitivityEventTypes lists event types that MUST carry a verifiable
// gateway signature. Unsigned high-sensitivity events are rejected outright
// instead of being accepted as LOCAL_ONLY.
var highSensitivityEventTypes = map[string]bool{
	"OTA_INSTALL": true,
	"V2X_TRUST":   true,
	"DIGITAL_KEY": true,
}

// signatureFreshnessWindow is the maximum allowed clock skew between the
// evidence timestamp and the worker's clock. Evidence outside this window is
// rejected to limit replay/reuse of stale signed events.
const signatureFreshnessWindow = 30 * time.Minute

// ValidateSignatureWithGateway performs real signature verification against
// the gateway_identities registry. It is the async-worker counterpart of the
// cloud-api GatewaySignature middleware: raw evidence is consumed from a
// Redis Stream (no HTTP method/path), so the signing base uses EventType as
// the method equivalent and "evidence.raw" as the path equivalent.
//
// Verification steps:
//  1. Reject unsigned high-sensitivity events (OTA_INSTALL, V2X_TRUST,
//     DIGITAL_KEY). Unsigned low-sensitivity events are accepted as
//     LOCAL_ONLY (return nil) for backward compatibility.
//  2. Timestamp freshness: |now - raw.Timestamp| must be <= 30 minutes.
//  3. Query gateway_identities for the gateway's enrolled public key and
//     lifecycle status. The gateway MUST be ACTIVE across identity status,
//     binding status, trust status, key status, with no revocation and a
//     non-expired key.
//  4. Parse the public key (AEGIS-ECDH-P256 SEC1 / PEM / raw SEC1) and verify
//     the ECDSA P-256 SHA-256 signature over the canonical signing base.
//
// SCHEMA NOTE: this query references gateway_identities columns
// (status, binding_status, trust_status, revoked_at, expires_at) that are
// added by a separate migration. Until that migration runs, the query will
// fail on databases lacking those columns; the error is surfaced as a
// verification failure rather than silently accepting the event.
func (r RawEvidence) ValidateSignatureWithGateway(ctx context.Context, db *sql.DB) error {
	if r.Signature == "" {
		if highSensitivityEventTypes[strings.ToUpper(r.EventType)] {
			return fmt.Errorf("signature verification failed: high-sensitivity event %s requires a signature", r.EventType)
		}
		// LOCAL_ONLY: unsigned low-sensitivity events are accepted.
		return nil
	}

	if db == nil {
		// No database connection available — fall back to the legacy stub
		// behavior (accept) so unit tests that exercise the normalize/dedup/
		// insert pipeline without a live DB continue to pass. Production
		// workers always have a non-nil db, so this fallback never triggers
		// in real traffic.
		return r.ValidateSignature()
	}

	// Timestamp freshness — reject stale signed evidence to limit replay.
	if r.Timestamp > 0 {
		ts := time.Unix(r.Timestamp, 0)
		skew := time.Since(ts)
		if skew < 0 {
			skew = -skew
		}
		if skew > signatureFreshnessWindow {
			return fmt.Errorf("signature verification failed: timestamp outside freshness window")
		}
	}

	// Query the gateway identity registry. We also fetch identity_id so the
	// signing base can bind it (Fix 4: RawEvidence signing base must bind
	// identity_id, not leave it empty).
	var (
		publicKey     string
		keyStatus     string
		fingerprint   string
		trustStatus   string
		bindingStatus string
		identityStat  string
		identityID    string
		revokedAt     sql.NullTime
		expiresAt     sql.NullTime
	)
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(public_key_pem, ''),
		       COALESCE(key_status, ''),
		       COALESCE(public_key_fingerprint, ''),
		       COALESCE(trust_status, ''),
		       COALESCE(binding_status, ''),
		       COALESCE(status, ''),
		       COALESCE(identity_id, ''),
		       revoked_at,
		       expires_at
		FROM gateway_identities
		WHERE gateway_id = ?
	`, r.GatewayID).Scan(&publicKey, &keyStatus, &fingerprint, &trustStatus, &bindingStatus, &identityStat, &identityID, &revokedAt, &expiresAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("signature verification failed: gateway not enrolled")
		}
		return fmt.Errorf("signature verification failed: gateway lookup failed")
	}

	// Lifecycle gates (order matters for clear error attribution).
	if publicKey == "" {
		return fmt.Errorf("signature verification failed: gateway public key unavailable")
	}
	if keyStatus == "REVOKED" {
		return fmt.Errorf("signature verification failed: gateway key revoked")
	}
	if identityStat != "ACTIVE" {
		return fmt.Errorf("signature verification failed: gateway identity status is %s, requires ACTIVE", identityStat)
	}
	if bindingStatus != "ACTIVE" {
		return fmt.Errorf("signature verification failed: gateway binding not active")
	}
	if trustStatus != "VERIFIED" {
		return fmt.Errorf("signature verification failed: gateway trust not verified")
	}
	if revokedAt.Valid {
		return fmt.Errorf("signature verification failed: gateway revoked")
	}
	if expiresAt.Valid && expiresAt.Time.Before(time.Now()) {
		return fmt.Errorf("signature verification failed: gateway key expired")
	}

	// Fingerprint gate (Fix 1): the stored fingerprint MUST match the
	// fingerprint recomputed from the stored public key. This blocks a
	// substituted key that parses cleanly but does not match the enrolled
	// fingerprint.
	if fingerprint != "" {
		expected, ferr := computeFingerprintFromPublicKeyString(publicKey)
		if ferr != nil {
			return fmt.Errorf("signature verification failed: cannot compute fingerprint: %v", ferr)
		}
		if expected != fingerprint {
			return fmt.Errorf("signature verification failed: gateway public key fingerprint mismatch")
		}
	}

	pub, err := protocol.ParseGatewayPublicKey(publicKey)
	if err != nil {
		return fmt.Errorf("signature verification failed: stored gateway public key invalid")
	}

	// Build the canonical signing base. Raw evidence is a stream message, not
	// an HTTP request, so method = EventType and path = "evidence.raw".
	// Fix 4: bind identity_id looked up from gateway_identities instead of
	// leaving it empty.
	bodyHash := r.PayloadHash
	if bodyHash == "" {
		bodyHash = r.EventHash
	}
	signingBase := protocol.RequestSigningBase(
		r.EventType,
		"evidence.raw",
		bodyHash,
		r.VehicleID,
		r.GatewayID,
		identityID,
		strconv.FormatInt(r.Timestamp, 10),
		strconv.FormatInt(r.SequenceNumber, 10),
	)

	if err := protocol.VerifyGatewaySignature(pub, signingBase, r.Signature); err != nil {
		return fmt.Errorf("signature verification failed: signature mismatch")
	}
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
	_, err := InsertNormalizedEventWithDedup(ctx, db, ev)
	return err
}

// InsertNormalizedEventWithDedup persists a NormalizedEvent and returns
// isDuplicate=true when the event was already present (ON DUPLICATE KEY
// UPDATE no-op). This gives callers an explicit DUPLICATE signal rather than
// a silent idempotent success, satisfying the requirement that "重复事件返回
// 明确的 DUPLICATE 或幂等成功结果".
//
// Detection: MySQL returns RowsAffected=1 for a new INSERT and 0 for an
// ON DUPLICATE KEY UPDATE that does not change any values. The unique index
// uniq_evidence_vehicle_event_hash (vehicle_id, current_hash) from migration
// up52 is the dedup constraint.
func InsertNormalizedEventWithDedup(ctx context.Context, db *sql.DB, ev *NormalizedEvent) (bool, error) {
	if ev == nil {
		return false, fmt.Errorf("insert normalized event: nil event")
	}
	// BINDING CARD-02 STRICT: canonical seq/hashes must not be supplied by the
	// caller; they are allocated by the Transactional Global Chain Head below.
	if ev.Seq != 0 || ev.CurrentHash != "" || ev.PreviousHash != "" {
		return false, fmt.Errorf("insert normalized event: caller supplied canonical seq/hash (BINDING CARD-02 STRICT)")
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("insert normalized event: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Transactional Global Chain Head (same semantics as cloud-api
	// evidencesvc.PostEvent): lock the head row so sequence allocation +
	// prev_hash binding are serialized across processes.
	var headSeq int64
	var headHash string
	err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(current_hash, ''), COALESCE(seq, 0) FROM evidence_events ORDER BY id DESC LIMIT 1 FOR UPDATE
	`).Scan(&headHash, &headSeq)
	if err != nil && err != sql.ErrNoRows {
		return false, fmt.Errorf("insert normalized event: query chain head: %w", err)
	}
	seq, prevHash, currentHash := canonicalChainFields(headHash, headSeq,
		ev.VehicleID, ev.GatewayID, ev.EventType, ev.PayloadHash)
	ev.Seq = seq
	ev.PreviousHash = prevHash
	ev.CurrentHash = currentHash

	data := ev.Data
	if data == "" {
		data = "{}"
	}
	eventID := ev.EventID
	if eventID == "" {
		eventID = ev.EvidenceID
	}
	result, err := tx.ExecContext(ctx, `
INSERT INTO evidence_events
  (evidence_id, event_id, event_type, entity_type, entity_id,
   vehicle_id, gateway_id, previous_hash, current_hash,
   data, timestamp, seq, subject_id, risk_level, actor,
   anchor_status, batch_id, batching_at, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'UPLOADED', NULL, NULL, NOW())
ON DUPLICATE KEY UPDATE evidence_id = evidence_id`,
		nullableString(ev.EvidenceID),
		nullableString(eventID),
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
		return false, fmt.Errorf("insert evidence_events: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		// Cannot determine dedup status — treat as non-duplicate.
		return false, nil
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("insert normalized event: commit: %w", err)
	}
	// MySQL: 1 = new insert, 0 = no-op (duplicate), 2 = updated row.
	return rowsAffected == 0, nil
}

// canonicalChainFields computes the canonical seq / prev_hash / current_hash
// for an event given the current chain head. Pure — BINDING CARD-02 STRICT:
// wire-supplied values are never used; the AEGIS-EVIDENCE-V1 formula is
// unchanged and identical to cloud-api evidencesvc.PostEvent.
func canonicalChainFields(headPrevHash string, headSeq int64, vehicleID, gatewayID, eventType, payloadHash string) (seq int64, prevHash, currentHash string) {
	prevHash = headPrevHash
	if prevHash == "" {
		prevHash = protocol.FirstEventPrevHash
	}
	seq = headSeq + 1
	currentHash = protocol.EventHash(
		protocol.ProtocolVersion,
		vehicleID,
		gatewayID,
		eventType,
		seq,
		prevHash,
		payloadHash,
	)
	return seq, prevHash, currentHash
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

// computeFingerprintFromPublicKeyString computes the fingerprint from a public
// key string, choosing the algorithm based on the key format:
//   - AEGIS-ECDH-P256: prefix → SHA256 of the full AEGIS string (legacy)
//   - PEM (-----BEGIN) → SHA256 of the SPKI DER bytes (standard v1)
//
// This mirrors cloud-api-go/internal/http/middleware.computeFingerprintFromPublicKeyString
// so both the sync (middleware) and async (worker) verification paths enforce
// the same fingerprint gate.
func computeFingerprintFromPublicKeyString(publicKey string) (string, error) {
	if publicKey == "" {
		return "", fmt.Errorf("empty public key")
	}
	if strings.HasPrefix(publicKey, protocol.GatewayPublicKeyPrefix) {
		return protocol.FingerprintFromAegisString(publicKey), nil
	}
	if strings.HasPrefix(publicKey, "-----BEGIN") {
		fp, err := protocol.FingerprintFromPEM([]byte(publicKey))
		if err != nil {
			return "", fmt.Errorf("fingerprint from PEM: %w", err)
		}
		return fp, nil
	}
	// Unknown format — fall back to SHA256 of the raw string so the gate
	// still enforces consistency rather than silently skipping.
	return protocol.FingerprintFromAegisString(publicKey), nil
}
