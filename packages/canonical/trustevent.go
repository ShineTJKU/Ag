package canonical

import (
	"fmt"
)

// TrustEvent is the canonical in-memory representation of a TrustEvent as
// defined by schemas/trust-event.schema.json. Only fields defined in the
// schema's required set are mandatory; optional fields (e.g. occurred_at,
// effective_block, confidence, approval_root, related_subject_root, ...) are
// encoded only when present. A present-but-empty value must be set explicitly
// and, because the schema forbids empty strings for the 0x-hashed bytes fields,
// the encoder rejects empty byte fields when present.
type TrustEvent struct {
	SchemaVersion   uint32 // required, const 1
	TrustEventID    string // required 0x64
	TrustSubjectID  string // required 0x64
	EventType       string // required string
	Severity        string // required enum
	Status          string // required enum
	EvidenceRoot    string // required 0x64

	// optional fields
	RelatedSubjectRoot   string
	RelationshipScopeHash string
	SourceOperationID    string
	SourceSettlementID   string
	SourceDisputeID      string
	Confidence           string
	OccurredAt           *uint64
	EffectiveBlock       *uint64
	ApprovalRoot         string
}

// Encode renders the TrustEvent to canonical CBOR bytes. Field emission order
// is irrelevant because Object canonical-sorts keys (V-CANON-002).
func (e *TrustEvent) Encode() ([]byte, error) {
	if e.SchemaVersion != 1 {
		return nil, fmt.Errorf("canonical: TrustEvent schema_version %d != 1 (rejected, V-CANON-006)", e.SchemaVersion)
	}

	// Validate required hex fields are 32-byte when present.
	for name, v := range map[string]string{
		"trust_event_id":  e.TrustEventID,
		"trust_subject_id": e.TrustSubjectID,
		"evidence_root":   e.EvidenceRoot,
	} {
		if v == "" {
			return nil, fmt.Errorf("canonical: TrustEvent missing required field %s", name)
		}
		b, err := HexToBytes(v)
		if err != nil {
			return nil, fmt.Errorf("canonical: TrustEvent field %s: %w", name, err)
		}
		if len(b) != 32 {
			return nil, fmt.Errorf("canonical: TrustEvent field %s must be 32 bytes, got %d", name, len(b))
		}
	}

	sev, err := CheckEnum("severity", e.Severity)
	if err != nil {
		return nil, err
	}
	status, err := CheckEnum("status", e.Status)
	if err != nil {
		return nil, err
	}

	fields := map[string][]byte{
		"evidence_root":      EncodeBytes32(e.EvidenceRoot),
		"event_type":         EncodeText(e.EventType),
		"schema_version":     EncodeUint(uint64(e.SchemaVersion)),
		"severity":           EncodeUint(uint64(sev)),
		"status":             EncodeUint(uint64(status)),
		"trust_event_id":     EncodeBytes32(e.TrustEventID),
		"trust_subject_id":   EncodeBytes32(e.TrustSubjectID),
	}

	emitHex := func(key, v string) error {
		if v == "" {
			return nil // absent: not emitted
		}
		b, err := HexToBytes(v)
		if err != nil {
			return fmt.Errorf("canonical: TrustEvent optional field %s: %w", key, err)
		}
		if len(b) != 32 {
			return fmt.Errorf("canonical: TrustEvent optional field %s must be 32 bytes, got %d", key, len(b))
		}
		fields[key] = EncodeBytes(b)
		return nil
	}
	if err := emitHex("related_subject_root", e.RelatedSubjectRoot); err != nil {
		return nil, err
	}
	if err := emitHex("relationship_scope_hash", e.RelationshipScopeHash); err != nil {
		return nil, err
	}
	if err := emitHex("source_operation_id", e.SourceOperationID); err != nil {
		return nil, err
	}
	if err := emitHex("source_settlement_id", e.SourceSettlementID); err != nil {
		return nil, err
	}
	if err := emitHex("source_dispute_id", e.SourceDisputeID); err != nil {
		return nil, err
	}
	if err := emitHex("approval_root", e.ApprovalRoot); err != nil {
		return nil, err
	}

	if e.Confidence != "" {
		c, err := CheckEnum("confidence", e.Confidence)
		if err != nil {
			return nil, err
		}
		fields["confidence"] = EncodeUint(uint64(c))
	}
	if e.OccurredAt != nil {
		fields["occurred_at"] = EncodeUint(*e.OccurredAt)
	}
	if e.EffectiveBlock != nil {
		fields["effective_block"] = EncodeUint(*e.EffectiveBlock)
	}

	return Object(fields), nil
}

// EncodeBytes32 hex-decodes a 0x-prefixed byte string of exactly 32 bytes.
func EncodeBytes32(hexStr string) []byte {
	b, _ := HexToBytes(hexStr)
	return EncodeBytes(b)
}

// Hash returns the HashEnvelope digest of the canonical encoding under the
// TrustEvent envelope parameters (V-CANON envelope rule 10).
func (e *TrustEvent) Hash() (string, []byte, error) {
	payload, err := e.Encode()
	if err != nil {
		return "", nil, err
	}
	params, err := TrustEventParams(e.SchemaVersion)
	if err != nil {
		return "", nil, err
	}
	return params.DigestHex(payload), payload, nil
}
