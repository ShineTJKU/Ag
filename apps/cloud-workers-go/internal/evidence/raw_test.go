package evidence

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// TestNormalizeRawEvidence verifies raw evidence normalization.
func TestNormalizeRawEvidence(t *testing.T) {
	raw := RawEvidence{
		VehicleID:      "VIN-TEST-001",
		GatewayID:      "GW-TEST-001",
		EventType:      "OTA_INSTALL_RESULT",
		EventHash:      "abc123def456",
		PrevEventHash:  "prev123prev456",
		PayloadHash:    "payload_hash_here",
		Payload:        `{"status":"SUCCESS","version":"v2.0.0"}`,
		Timestamp:      time.Now().Unix(),
		Signature:      "",
		SignerPublicKey: "",
		Domain:         "OTA",
		RiskLevel:      "HIGH",
		SequenceNumber: 42,
	}

	normalized, err := NormalizeRawEvidence(raw)
	if err != nil {
		t.Fatalf("NormalizeRawEvidence failed: %v", err)
	}

	// Verify required fields
	if normalized.EvidenceID == "" {
		t.Error("EvidenceID should not be empty")
	}
	if normalized.VehicleID != "VIN-TEST-001" {
		t.Errorf("VehicleID = %s, want VIN-TEST-001", normalized.VehicleID)
	}
	if normalized.GatewayID != "GW-TEST-001" {
		t.Errorf("GatewayID = %s, want GW-TEST-001", normalized.GatewayID)
	}
	if normalized.EventType != "OTA_INSTALL_RESULT" {
		t.Errorf("EventType = %s, want OTA_INSTALL_RESULT", normalized.EventType)
	}
	if normalized.RiskLevel != "HIGH" {
		t.Errorf("RiskLevel = %s, want HIGH", normalized.RiskLevel)
	}
	// BINDING CARD-02 STRICT: canonical seq/hashes are allocated at insert by
	// the Transactional Global Chain Head — never taken from the wire.
	if normalized.Seq != 0 {
		t.Errorf("Seq = %d, want 0 (canonical seq allocated at insert)", normalized.Seq)
	}
	if normalized.PreviousHash != "" {
		t.Errorf("PreviousHash = %s, want empty (canonical prev bound at insert)", normalized.PreviousHash)
	}
	if normalized.CurrentHash != "" {
		t.Errorf("CurrentHash = %s, want empty (canonical hash computed at insert)", normalized.CurrentHash)
	}
	if normalized.Domain != "OTA" {
		t.Errorf("Domain = %s, want OTA", normalized.Domain)
	}

	// Verify entity type
	if normalized.EntityType != "vehicle" {
		t.Errorf("EntityType = %s, want vehicle", normalized.EntityType)
	}
	if normalized.EntityID != "VIN-TEST-001" {
		t.Errorf("EntityID = %s, want VIN-TEST-001", normalized.EntityID)
	}

	t.Logf("Normalized event: %+v", normalized)
}

// TestNormalizeRawEvidenceGatewayOnly verifies gateway-only raw evidence.
func TestNormalizeRawEvidenceGatewayOnly(t *testing.T) {
	raw := RawEvidence{
		GatewayID:      "GW-TEST-002",
		EventType:      "HEARTBEAT",
		Timestamp:      time.Now().Unix(),
		SequenceNumber: 1,
	}

	normalized, err := NormalizeRawEvidence(raw)
	if err != nil {
		t.Fatalf("NormalizeRawEvidence failed: %v", err)
	}

	if normalized.EntityType != "gateway" {
		t.Errorf("EntityType = %s, want gateway (gateway-only ev)", normalized.EntityType)
	}
	if normalized.EntityID != "GW-TEST-002" {
		t.Errorf("EntityID = %s, want GW-TEST-002", normalized.EntityID)
	}
	if normalized.RiskLevel != "MEDIUM" {
		t.Errorf("RiskLevel = %s, want MEDIUM (default)", normalized.RiskLevel)
	}
}

// TestNormalizeRawEvidenceMissingRequired verifies validation.
func TestNormalizeRawEvidenceMissingRequired(t *testing.T) {
	raw := RawEvidence{
		// No vehicle_id, no gateway_id, no event_type
		Timestamp: time.Now().Unix(),
	}
	_, err := NormalizeRawEvidence(raw)
	if err == nil {
		t.Fatal("expected error for missing required fields")
	}
	t.Logf("Expected error: %v", err)
}

// TestDedupKey verifies deduplication key generation.
func TestDedupKey(t *testing.T) {
	raw1 := RawEvidence{
		VehicleID:      "VIN-001",
		EventType:      "OTA_INSTALL",
		SequenceNumber: 5,
	}
	raw2 := RawEvidence{
		VehicleID:      "VIN-001",
		EventType:      "OTA_INSTALL",
		SequenceNumber: 5,
	}
	raw3 := RawEvidence{
		VehicleID:      "VIN-001",
		EventType:      "OTA_INSTALL",
		SequenceNumber: 6,
	}

	key1 := raw1.DedupKey()
	key2 := raw2.DedupKey()
	key3 := raw3.DedupKey()

	if key1 != key2 {
		t.Errorf("same evidence should have same dedup key: %s != %s", key1, key2)
	}
	if key1 == key3 {
		t.Errorf("different sequence should have different dedup key: %s == %s", key1, key3)
	}

	t.Logf("Dedup keys: %s, %s, %s", key1, key2, key3)
}

// TestValidateSignatureLocalOnly verifies that unsigned events pass signature check.
func TestValidateSignatureLocalOnly(t *testing.T) {
	raw := RawEvidence{
		VehicleID: "VIN-001",
		EventType: "TEST",
		Signature: "", // empty = LOCAL_ONLY
	}
	if err := raw.ValidateSignature(); err != nil {
		t.Errorf("LOCAL_ONLY events should pass signature validation: %v", err)
	}
}

// TestRawEvidenceJSONRoundTrip verifies JSON serialization.
func TestRawEvidenceJSONRoundTrip(t *testing.T) {
	raw := RawEvidence{
		VehicleID:      "VIN-JSON-001",
		GatewayID:      "GW-JSON-001",
		EventType:      "DOOR_UNLOCK",
		EventHash:      "hash123",
		PrevEventHash:  "prev456",
		PayloadHash:    "payload789",
		Payload:        "{}",
		Timestamp:      1700000000,
		Signature:      "sig",
		SignerPublicKey: "pubkey",
		Domain:         "DIGITAL_KEY",
		RiskLevel:      "LOW",
		SequenceNumber: 100,
	}

	data, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}

	var decoded RawEvidence
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}

	if decoded.VehicleID != raw.VehicleID {
		t.Error("JSON round-trip failed")
	}
	if decoded.SequenceNumber != raw.SequenceNumber {
		t.Error("JSON round-trip sequence_number mismatch")
	}
}

// TestRiskLevelDefault verifies default risk level behavior.
func TestRiskLevelDefault(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", "MEDIUM"},
		{"CRITICAL", "CRITICAL"},
		{"high", "HIGH"},
		{"Low", "LOW"},
		{"none", "NONE"},
	}

	for _, tt := range tests {
		raw := RawEvidence{
			VehicleID: "VIN-001",
			EventType: "TEST",
			RiskLevel: tt.input,
		}
		normalized, err := NormalizeRawEvidence(raw)
		if err != nil {
			t.Fatal(err)
		}
		expected := tt.expected
		if tt.input != "" {
			expected = strings.ToUpper(tt.input)
		}
		if normalized.RiskLevel != expected {
			t.Errorf("RiskLevel(%q) = %s, want %s", tt.input, normalized.RiskLevel, expected)
		}
	}
}
