package protocol

import (
	"encoding/json"
	"testing"
)

// TestVerifyPayloadIdentity_EmptyPayload verifies that an empty payload
// passes identity verification (heartbeats with no payload body).
func TestVerifyPayloadIdentity_EmptyPayload(t *testing.T) {
	env := &Envelope{VehicleID: "VEH_001", GatewayID: "GW_001", Payload: nil}
	if err := VerifyPayloadIdentity(env); err != nil {
		t.Fatalf("empty payload should pass: %v", err)
	}
}

// TestVerifyPayloadIdentity_NoIdentityFields verifies that a payload
// without vehicle_id/gateway_id/source_id passes (e.g. a pure telemetry
// reading that does not carry identity).
func TestVerifyPayloadIdentity_NoIdentityFields(t *testing.T) {
	payload, _ := json.Marshal(map[string]interface{}{
		"temperature": 42.5,
		"rpm":         3000,
	})
	env := &Envelope{VehicleID: "VEH_001", GatewayID: "GW_001", Payload: payload}
	if err := VerifyPayloadIdentity(env); err != nil {
		t.Fatalf("payload without identity fields should pass: %v", err)
	}
}

// TestVerifyPayloadIdentity_MatchingIdentity verifies that a payload
// whose vehicle_id/gateway_id/source_id all match the envelope passes.
func TestVerifyPayloadIdentity_MatchingIdentity(t *testing.T) {
	payload, _ := json.Marshal(map[string]interface{}{
		"vehicle_id": "VEH_001",
		"gateway_id": "GW_001",
		"source_id":  "VEH_001",
		"event_type": "V2X_DECISION",
	})
	env := &Envelope{VehicleID: "VEH_001", GatewayID: "GW_001", Payload: payload}
	if err := VerifyPayloadIdentity(env); err != nil {
		t.Fatalf("matching identity should pass: %v", err)
	}
}

// TestVerifyPayloadIdentity_VehicleIDMismatch verifies that a payload
// vehicle_id differing from the envelope is rejected. This is the core
// P0-1 defense against cross-vehicle evidence/reputation pollution.
func TestVerifyPayloadIdentity_VehicleIDMismatch(t *testing.T) {
	payload, _ := json.Marshal(map[string]interface{}{
		"vehicle_id": "VEH_OTHER",
	})
	env := &Envelope{VehicleID: "VEH_001", GatewayID: "GW_001", Payload: payload}
	err := VerifyPayloadIdentity(env)
	if err == nil {
		t.Fatal("vehicle_id mismatch should be rejected")
	}
	imErr, ok := err.(IdentityMismatchError)
	if !ok {
		t.Fatalf("expected IdentityMismatchError, got %T", err)
	}
	if imErr.Field != "vehicle_id" {
		t.Errorf("expected field vehicle_id, got %s", imErr.Field)
	}
}

// TestVerifyPayloadIdentity_GatewayIDMismatch verifies that a payload
// gateway_id differing from the envelope is rejected.
func TestVerifyPayloadIdentity_GatewayIDMismatch(t *testing.T) {
	payload, _ := json.Marshal(map[string]interface{}{
		"gateway_id": "GW_OTHER",
	})
	env := &Envelope{VehicleID: "VEH_001", GatewayID: "GW_001", Payload: payload}
	err := VerifyPayloadIdentity(env)
	if err == nil {
		t.Fatal("gateway_id mismatch should be rejected")
	}
	imErr, ok := err.(IdentityMismatchError)
	if !ok {
		t.Fatalf("expected IdentityMismatchError, got %T", err)
	}
	if imErr.Field != "gateway_id" {
		t.Errorf("expected field gateway_id, got %s", imErr.Field)
	}
}

// TestVerifyPayloadIdentity_SourceIDSpoof verifies that a payload
// source_id differing from the envelope vehicle_id is rejected. This
// closes the V2X reputation pollution vector where a malicious gateway
// injects another vehicle's source_id.
func TestVerifyPayloadIdentity_SourceIDSpoof(t *testing.T) {
	payload, _ := json.Marshal(map[string]interface{}{
		"source_id": "VEH_OTHER",
	})
	env := &Envelope{VehicleID: "VEH_001", GatewayID: "GW_001", Payload: payload}
	err := VerifyPayloadIdentity(env)
	if err == nil {
		t.Fatal("source_id spoof should be rejected")
	}
	imErr, ok := err.(IdentityMismatchError)
	if !ok {
		t.Fatalf("expected IdentityMismatchError, got %T", err)
	}
	if imErr.Field != "source_id" {
		t.Errorf("expected field source_id, got %s", imErr.Field)
	}
}

// TestVerifyPayloadIdentity_PartialIdentityFields verifies that a
// payload carrying only some identity fields (e.g. vehicle_id but not
// gateway_id) still validates the present fields correctly.
func TestVerifyPayloadIdentity_PartialIdentityFields(t *testing.T) {
	// Only vehicle_id present, matching — should pass.
	payload, _ := json.Marshal(map[string]interface{}{
		"vehicle_id": "VEH_001",
	})
	env := &Envelope{VehicleID: "VEH_001", GatewayID: "GW_001", Payload: payload}
	if err := VerifyPayloadIdentity(env); err != nil {
		t.Fatalf("partial matching identity should pass: %v", err)
	}

	// Only source_id present, mismatching — should fail.
	payload2, _ := json.Marshal(map[string]interface{}{
		"source_id": "VEH_OTHER",
	})
	env2 := &Envelope{VehicleID: "VEH_001", GatewayID: "GW_001", Payload: payload2}
	if err := VerifyPayloadIdentity(env2); err == nil {
		t.Fatal("partial mismatching source_id should be rejected")
	}
}

// TestVerifyPayloadIdentity_NonJSONPayload verifies that a non-JSON
// payload is silently skipped (identity check only applies to JSON
// payloads that carry identity fields).
func TestVerifyPayloadIdentity_NonJSONPayload(t *testing.T) {
	env := &Envelope{
		VehicleID: "VEH_001",
		GatewayID: "GW_001",
		Payload:   json.RawMessage(`"just a string"`),
	}
	if err := VerifyPayloadIdentity(env); err != nil {
		t.Fatalf("non-object JSON payload should pass: %v", err)
	}
}
