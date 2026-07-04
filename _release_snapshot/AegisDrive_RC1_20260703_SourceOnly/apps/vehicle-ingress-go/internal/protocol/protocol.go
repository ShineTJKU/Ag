package protocol

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const EnvelopeVersion = "aegisdrive.vehicle.v1"

const (
	CodeOK                 = "OK"
	CodeSchemaError        = "SCHEMA_ERROR"
	CodeUnauthorized       = "UNAUTHORIZED"
	CodeForbidden          = "FORBIDDEN"
	CodeRevoked            = "REVOKED"
	CodeReplayDetected     = "REPLAY_DETECTED"
	CodeSeqRollback        = "SEQ_ROLLBACK"
	CodeInvalidPayloadHash = "INVALID_PAYLOAD_HASH"
	CodeInvalidSignature   = "INVALID_SIGNATURE"
	CodeDuplicate          = "DUPLICATE"
	CodeRateLimited        = "RATE_LIMITED"
	CodeScopeMismatch      = "SCOPE_MISMATCH"
	CodeInternalError      = "INTERNAL_ERROR"
	CodeIdentityMismatch   = "IDENTITY_MISMATCH"
	CodeVehicleMismatch    = "VEHICLE_ID_MISMATCH"
	CodeGatewayMismatch    = "GATEWAY_ID_MISMATCH"
)

var AllowedEventTypes = map[string]struct{}{
	"TELEMETRY_BATCH":        {},
	"OTA_INSTALL_RESULT":     {},
	"OTA_VERIFY_RESULT":      {},
	"OTA_KEY_GRANT_AUDIT":    {},
	"V2X_DECISION":           {},
	"DIGITAL_KEY_AUDIT":      {},
	"EVIDENCE_EVENT":         {},
	"EVIDENCE_BATCH":         {},
	"GATEWAY_HEARTBEAT":      {},
	"GATEWAY_SECURITY_ALERT": {},
	"OFFLINE_RECOVERY_BATCH": {},
	"COMMAND_ACK":            {},
}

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

type Response struct {
	OK            bool        `json:"ok"`
	Code          string      `json:"code"`
	Message       string      `json:"message,omitempty"`
	Detail        interface{} `json:"detail,omitempty"`
	Data          interface{} `json:"data,omitempty"`
	FlowID        string      `json:"flow_id,omitempty"`
	RequestID     string      `json:"request_id"`
	CorrelationID string      `json:"correlation_id,omitempty"`
	Timestamp     int64       `json:"timestamp"`
}

func StreamForEvent(eventType string) string {
	switch eventType {
	case "TELEMETRY_BATCH", "GATEWAY_HEARTBEAT":
		return "vehicle.telemetry.raw"
	case "OTA_INSTALL_RESULT", "OTA_VERIFY_RESULT", "OTA_KEY_GRANT_AUDIT":
		return "vehicle.ota.result"
	case "V2X_DECISION":
		return "vehicle.v2x.decision"
	case "DIGITAL_KEY_AUDIT":
		return "vehicle.digital_key.audit"
	case "EVIDENCE_EVENT", "EVIDENCE_BATCH", "GATEWAY_SECURITY_ALERT", "OFFLINE_RECOVERY_BATCH":
		return "vehicle.evidence.raw"
	case "COMMAND_ACK":
		return "vehicle.command.ack"
	default:
		return "vehicle.dead_letter"
	}
}

func CanonicalPayloadHash(raw json.RawMessage) (string, error) {
	var compacted bytes.Buffer
	if err := json.Compact(&compacted, raw); err != nil {
		return "", err
	}
	sum := sha256.Sum256(compacted.Bytes())
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func SigningBase(e Envelope) string {
	return strings.Join([]string{
		e.EnvelopeVersion,
		e.MessageID,
		e.IdempotencyKey,
		e.FlowID,
		e.RequestID,
		e.CorrelationID,
		e.VehicleID,
		e.GatewayID,
		strconv.FormatInt(e.Seq, 10),
		e.Nonce,
		strconv.FormatInt(e.Timestamp, 10),
		e.EventType,
		e.PayloadHash,
		e.KeyVersion,
	}, "|")
}

func HMACSignature(e Envelope, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(SigningBase(e)))
	return "hmac-sha256:" + hex.EncodeToString(mac.Sum(nil))
}

func VerifyHMAC(e Envelope, secret string) bool {
	if secret == "" || e.Signature == "" {
		return false
	}
	expected := HMACSignature(e, secret)
	return hmac.Equal([]byte(expected), []byte(e.Signature))
}

// payloadIdentity is a minimal projection of the payload fields that carry
// identity. Payloads may carry any subset of these fields; only non-empty
// fields are compared against the envelope identity. This prevents a gateway
// from impersonating another vehicle/gateway by injecting a foreign identity
// into the signed payload.
type payloadIdentity struct {
	VehicleID string `json:"vehicle_id"`
	GatewayID string `json:"gateway_id"`
	SourceID  string `json:"source_id"`
}

// VerifyPayloadIdentity decodes the envelope payload and asserts that any
// identity fields present in the payload (vehicle_id, gateway_id, source_id)
// are consistent with the envelope's verified identity.
//
// Rationale (P0-1): vehicle-ingress verifies the envelope HMAC and the
// envelope-level vehicle_id<->gateway_id binding, but without this check the
// payload-embedded identity is forwarded verbatim to downstream workers. A
// gateway with a valid HMAC could inject source_id="VEH_OTHER" into the
// payload to pollute another vehicle's reputation/evidence. This function
// closes that gap.
//
// source_id is compared against envelope.VehicleID because V2X reputation
// uses source_id as the entity key; it must not differ from the authenticated
// vehicle identity.
//
// Returns nil if the payload is empty or carries no identity fields.
func VerifyPayloadIdentity(env *Envelope) error {
	if len(env.Payload) == 0 {
		return nil
	}
	var pid payloadIdentity
	if err := json.Unmarshal(env.Payload, &pid); err != nil {
		// Payload is not JSON or does not carry identity fields; allow
		// downstream classification to handle malformed payloads.
		return nil
	}
	if pid.VehicleID != "" && pid.VehicleID != env.VehicleID {
		return IdentityMismatchError{Field: "vehicle_id", Expected: env.VehicleID, Actual: pid.VehicleID}
	}
	if pid.GatewayID != "" && pid.GatewayID != env.GatewayID {
		return IdentityMismatchError{Field: "gateway_id", Expected: env.GatewayID, Actual: pid.GatewayID}
	}
	if pid.SourceID != "" && pid.SourceID != env.VehicleID {
		return IdentityMismatchError{Field: "source_id", Expected: env.VehicleID, Actual: pid.SourceID}
	}
	return nil
}

// IdentityMismatchError describes a payload-vs-envelope identity conflict.
type IdentityMismatchError struct {
	Field    string
	Expected string
	Actual   string
}

func (e IdentityMismatchError) Error() string {
	return "payload " + e.Field + " (" + e.Actual + ") does not match envelope identity (" + e.Expected + ")"
}

func WriteSuccess(w http.ResponseWriter, e *Envelope, data interface{}) {
	reqID, flowID, corrID := IDs(e)
	writeJSON(w, http.StatusOK, Response{
		OK:            true,
		Code:          CodeOK,
		Message:       "ok",
		Data:          data,
		FlowID:        flowID,
		RequestID:     reqID,
		CorrelationID: corrID,
		Timestamp:     time.Now().UTC().Unix(),
	})
}

func WriteError(w http.ResponseWriter, e *Envelope, status int, code, message string, detail interface{}) {
	reqID, flowID, corrID := IDs(e)
	writeJSON(w, status, Response{
		OK:            false,
		Code:          code,
		Message:       message,
		Detail:        detail,
		FlowID:        flowID,
		RequestID:     reqID,
		CorrelationID: corrID,
		Timestamp:     time.Now().UTC().Unix(),
	})
}

func IDs(e *Envelope) (requestID, flowID, correlationID string) {
	if e != nil {
		requestID = e.RequestID
		flowID = e.FlowID
		correlationID = e.CorrelationID
	}
	if requestID == "" {
		requestID = newID()
	}
	return requestID, flowID, correlationID
}

func RequestIDFromContext(ctx context.Context) string {
	if id, _ := ctx.Value("request_id").(string); id != "" {
		return id
	}
	return newID()
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
