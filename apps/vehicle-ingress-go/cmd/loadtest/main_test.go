package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

// TestSignatureFormat verifies the loadtest signer produces signatures that
// match the format expected by the ingress protocol layer.
func TestSignatureFormat(t *testing.T) {
	e := envelope{
		EnvelopeVersion: envelopeVersion,
		MessageID:       "msg-1",
		IdempotencyKey:  "idem-1",
		FlowID:          "flow-1",
		RequestID:       "req-1",
		CorrelationID:   "corr-1",
		VehicleID:       "VEHICLE_001",
		GatewayID:       "GATEWAY_001",
		BootID:          "boot-1",
		Seq:             1,
		Nonce:           "nonce-1",
		Timestamp:       1700000000,
		EventType:       "TELEMETRY_BATCH",
		PayloadHash:     "sha256:abc",
		KeyVersion:      "kv-1",
	}
	secret := "test-secret"
	sig := signEnvelope(e, secret)

	if !strings.HasPrefix(sig, "hmac-sha256:") {
		t.Fatalf("signature must have 'hmac-sha256:' prefix, got %q", sig)
	}

	// Verify the signature matches the canonical signing base format.
	expectedBase := strings.Join([]string{
		e.EnvelopeVersion, e.MessageID, e.IdempotencyKey, e.FlowID,
		e.RequestID, e.CorrelationID, e.VehicleID, e.GatewayID,
		"1", e.Nonce, "1700000000", e.EventType, e.PayloadHash, e.KeyVersion,
	}, "|")
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(expectedBase))
	expected := "hmac-sha256:" + hex.EncodeToString(mac.Sum(nil))
	if sig != expected {
		t.Fatalf("signature mismatch:\n  got=%s\n  exp=%s", sig, expected)
	}
}

// TestPayloadHashFormat verifies the payload hash uses the sha256: prefix.
func TestPayloadHashFormat(t *testing.T) {
	payload, _ := json.Marshal(map[string]interface{}{"vehicle_id": "V1"})
	hash := "sha256:" + hashHex(payload)
	if !strings.HasPrefix(hash, "sha256:") {
		t.Fatalf("payload hash must have 'sha256:' prefix, got %q", hash)
	}
	// Verify the hash is 64 hex chars after the prefix.
	hexPart := strings.TrimPrefix(hash, "sha256:")
	if len(hexPart) != 64 {
		t.Fatalf("sha256 hex digest must be 64 chars, got %d", len(hexPart))
	}
}

// TestBuildEnvelopeProducesValidSignature verifies that buildEnvelope creates
// an envelope whose signature matches the canonical signing base.
func TestBuildEnvelopeProducesValidSignature(t *testing.T) {
	e := buildEnvelope("GATEWAY_001", "VEHICLE_001", "kv-1", 42, "secret")
	if e.Signature == "" {
		t.Fatal("buildEnvelope must populate Signature")
	}
	if e.Signature != signEnvelope(e, "secret") {
		t.Fatal("buildEnvelope signature must match signEnvelope")
	}
	if e.PayloadHash == "" {
		t.Fatal("buildEnvelope must populate PayloadHash")
	}
	if e.MessageID == "" || e.IdempotencyKey == "" || e.Nonce == "" {
		t.Fatal("buildEnvelope must populate MessageID, IdempotencyKey, Nonce")
	}
}

// TestEnvelopeJSONSerialization verifies the envelope serializes with the
// expected JSON tags so the ingress server can decode it.
func TestEnvelopeJSONSerialization(t *testing.T) {
	e := buildEnvelope("GATEWAY_001", "VEHICLE_001", "kv-1", 1, "secret")
	data, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}
	jsonStr := string(data)
	requiredFields := []string{
		`"envelope_version"`,
		`"message_id"`,
		`"idempotency_key"`,
		`"vehicle_id"`,
		`"gateway_id"`,
		`"seq"`,
		`"nonce"`,
		`"timestamp"`,
		`"event_type"`,
		`"payload_hash"`,
		`"signature"`,
		`"key_version"`,
		`"payload"`,
	}
	for _, field := range requiredFields {
		if !strings.Contains(jsonStr, field) {
			t.Fatalf("envelope JSON must contain %s, got: %s", field, jsonStr)
		}
	}
}
