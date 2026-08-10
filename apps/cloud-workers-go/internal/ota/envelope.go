package ota

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

const EnvelopeVersion = "aegisdrive.vehicle.v1"

type Envelope struct {
	EnvelopeVersion string          `json:"envelope_version"`
	MessageID       string          `json:"message_id"`
	IdempotencyKey  string          `json:"idempotency_key"`
	FlowID          string          `json:"flow_id"`
	RequestID       string          `json:"request_id"`
	CorrelationID   string          `json:"correlation_id"`
	VehicleID       string          `json:"vehicle_id"`
	GatewayID       string          `json:"gateway_id"`
	BootID          string          `json:"boot_id"`
	Seq             int64           `json:"seq"`
	Nonce           string          `json:"nonce"`
	Timestamp       int64           `json:"timestamp"`
	EventType       string          `json:"event_type"`
	PayloadHash     string          `json:"payload_hash"`
	Signature       string          `json:"signature"`
	KeyVersion      string          `json:"key_version"`
	PolicyVersion   string          `json:"policy_version"`
	Payload         json.RawMessage `json:"payload"`
}

type InstallPayload struct {
	EventType       string          `json:"event_type"`
	Domain          string          `json:"domain"`
	RiskLevel       string          `json:"risk_level"`
	Decision        string          `json:"decision"`
	ReasonCode      string          `json:"reason_code"`
	SimulatorResult string          `json:"simulator_result"`
	ReleaseID       string          `json:"release_id"`
	PolicyID        string          `json:"policy_id"`
	VehicleID       string          `json:"vehicle_id"`
	GatewayID       string          `json:"gateway_id"`
	PayloadSummary  json.RawMessage `json:"payload_summary"`
	Timestamp       string          `json:"timestamp"`
}

func DecodeEnvelope(raw string) (Envelope, InstallPayload, error) {
	var env Envelope
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		return env, InstallPayload{}, fmt.Errorf("decode envelope: %w", err)
	}
	if env.EnvelopeVersion != EnvelopeVersion {
		return env, InstallPayload{}, fmt.Errorf("unsupported envelope_version %q", env.EnvelopeVersion)
	}
	if env.EventType != "OTA_INSTALL_RESULT" && env.EventType != "OTA_VERIFY_RESULT" && env.EventType != "OTA_KEY_GRANT_AUDIT" && env.EventType != "OTA_ACCEPT_REQUEST" && env.EventType != "OTA_FIRST_STEP_REQUEST" {
		return env, InstallPayload{}, fmt.Errorf("unsupported ota event_type %q", env.EventType)
	}
	actualHash, err := CanonicalPayloadHash(env.Payload)
	if err != nil {
		return env, InstallPayload{}, fmt.Errorf("payload hash failed: %w", err)
	}
	if env.PayloadHash != actualHash {
		return env, InstallPayload{}, fmt.Errorf("payload_hash mismatch")
	}
	var payload InstallPayload
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return env, payload, fmt.Errorf("decode ota payload: %w", err)
	}
	if payload.VehicleID == "" {
		payload.VehicleID = env.VehicleID
	}
	if payload.GatewayID == "" {
		payload.GatewayID = env.GatewayID
	}
	if payload.EventType == "" {
		payload.EventType = env.EventType
	}
	if payload.VehicleID != env.VehicleID || payload.GatewayID != env.GatewayID {
		return env, payload, fmt.Errorf("payload identity does not match envelope")
	}
	return env, payload, nil
}

func CanonicalPayloadHash(raw json.RawMessage) (string, error) {
	var compacted bytes.Buffer
	if err := json.Compact(&compacted, raw); err != nil {
		return "", err
	}
	sum := sha256.Sum256(compacted.Bytes())
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}
