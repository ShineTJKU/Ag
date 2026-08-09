package ingress

import (
	"context"
	"encoding/json"
	"fmt"

	"aegisdrive/cloud-workers-go/internal/bus"
)

const (
	// DecisionStream is the canonical V2X decision stream every adapter must
	// target. Matches vehicle-ingress protocol.StreamForEvent("V2X_DECISION").
	DecisionStream = "vehicle.v2x.decision"

	// EventTypeV2XDecision is the canonical event_type for V2X decision
	// input accepted by vehicle-ingress and the v2x-worker.
	EventTypeV2XDecision = "V2X_DECISION"
)

// V2XMessage is the normalized in-port representation of a V2X decision
// observation, independent of the transport (HTTP envelope vs Replay trace).
// It carries every field the upper pipeline needs to make its security
// decision, plus the identity binding that vehicle-ingress enforces for the
// HTTP path. The Replay adapter builds it from the standardized trace; the
// HTTP adapter builds it from an already-validated ingress envelope.
type V2XMessage struct {
	// Timestamp (Unix seconds) of the observation on the sender's clock.
	Timestamp int64 `json:"timestamp"`
	// SenderID is the V2X sender identity (source_id of the observation).
	SenderID string `json:"sender_id"`
	// MessageType is the V2X message class (e.g. BSM / SPaT / CAM / DENM).
	MessageType string `json:"message_type"`
	// Payload is the raw observation body (opaque to the boundary).
	Payload string `json:"payload"`
	// Signature is the sender's signature over the canonical observation.
	// Adapters MUST NOT fabricate a signature for a live decision; they carry
	// the signed payload recorded at capture time.
	Signature string `json:"signature"`
	// Position is the sender's reported geo-position (optional).
	Position string `json:"position"`

	// SigVerified reports whether the transport actually authenticated the
	// signature before handing the message to the port. The HTTP adapter (and
	// only it) sets this true after vehicle-ingress verification; the Replay
	// adapter always leaves it false because it carries a captured signature
	// and must flow through the same downstream signature/replay gate as
	// production. A false value is fail-closed: the envelope still carries the
	// recorded signature and the worker's existing verification is the
	// authority.
	SigVerified bool `json:"-"`

	// Identity binding fields required to produce the canonical stream
	// envelope shape (matches vehicle-ingress protocol.Envelope fields).
	MessageID      string `json:"message_id,omitempty"`
	VehicleID      string `json:"vehicle_id,omitempty"`
	GatewayID      string `json:"gateway_id,omitempty"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
	PayloadHash    string `json:"payload_hash,omitempty"`
	Seq            int64  `json:"seq,omitempty"`
	Nonce          string `json:"nonce,omitempty"`
}

// ErrNotSupported is returned by adapters that represent an external boundary
// (e.g. PC5/802.11p) that this cloud process does not implement. It is
// fail-closed: the port emits nothing and no decision is made on a transport
// the process cannot authenticate.
var ErrNotSupported = fmt.Errorf("ingress: transport not supported by this boundary")

// V2XIngressPort is the seam between transport adapters and the V2X decision
// pipeline. Each adapter (Http / Replay / FuturePC5) normalizes its input into
// one or more *V2XMessage and hands them to the port. The port converts them
// into the canonical vehicle.v2x.decision wire shape via ToStreamMessage and
// forwards it.
type V2XIngressPort interface {
	// Ingest normalizes and forwards a V2X observation to the decision
	// pipeline. Implementations must be safe for concurrent use.
	Ingest(ctx context.Context, msg *V2XMessage) error
}

// Normalize performs admission validation on a V2XMessage before it is
// admitted to the port. It enforces the fields the boundary contract requires
// and enforces the fail-closed signature rule: an adapter that claims to have
// verified a live signature (adapterCanVerify=true) may set SigVerified, but
// an adapter that cannot verify must not.
func Normalize(raw *V2XMessage, adapterCanVerify bool) (*V2XMessage, error) {
	if raw == nil {
		return nil, fmt.Errorf("normalize: nil observation")
	}
	if raw.Timestamp <= 0 {
		return nil, fmt.Errorf("normalize: timestamp is required (positive unix seconds)")
	}
	if raw.SenderID == "" {
		return nil, fmt.Errorf("normalize: sender_id is required")
	}
	if raw.MessageType == "" {
		return nil, fmt.Errorf("normalize: message_type is required")
	}
	if raw.Payload == "" {
		return nil, fmt.Errorf("normalize: payload is required")
	}
	if raw.SigVerified && !adapterCanVerify {
		return nil, fmt.Errorf("normalize: SigVerified set but adapter cannot verify (possible replay bypass)")
	}
	return raw, nil
}

// ToEnvelopeMap renders a normalized V2XMessage into the canonical
// vehicle-ingress envelope object (protocol.Envelope shape, V2X_DECISION) that
// the v2x-worker's parseV2XEvent envelope branch reads. The payload is a
// nested object carrying the six canonical observation fields. No new fields
// are invented beyond what production already transmits; the recorded
// signature is carried verbatim so the worker's own signature/replay handling
// is authoritative regardless of transport.
func ToEnvelopeMap(m *V2XMessage) (map[string]interface{}, error) {
	if m == nil {
		return nil, fmt.Errorf("ToEnvelope: nil message")
	}
	if m.SenderID == "" || m.MessageType == "" || m.Payload == "" {
		return nil, fmt.Errorf("ToEnvelope: sender_id/message_type/payload required")
	}
	payload := map[string]interface{}{
		"source_id":    m.SenderID,
		"message_type": m.MessageType,
		"event_type":   EventTypeV2XDecision,
		"payload":      m.Payload,
		"timestamp":    m.Timestamp,
	}
	if m.Position != "" {
		payload["position"] = m.Position
	}
	if m.Signature != "" {
		payload["signature"] = m.Signature
	}

	return map[string]interface{}{
		"envelope_version": "aegisdrive.vehicle.v1",
		"message_id":       m.MessageID,
		"idempotency_key":  m.IdempotencyKey,
		"flow_id":          m.IdempotencyKey,
		"request_id":       m.MessageID,
		"correlation_id":   m.MessageID,
		"vehicle_id":       m.VehicleID,
		"gateway_id":       m.GatewayID,
		"seq":              m.Seq,
		"nonce":            m.Nonce,
		"timestamp":        m.Timestamp,
		"event_type":       EventTypeV2XDecision,
		"payload_hash":     m.PayloadHash,
		"signature":        m.Signature,
		"key_version":      "v1",
		"payload":          payload, // nested object, not a stringified body
	}, nil
}

// ToStreamMessage renders a normalized V2XMessage into the exact
// vehicle.v2x.decision bus.Message shape published by vehicle-ingress-go
// (server.processEnvelope): a bus.Message whose Fields map is the envelope
// stream record. The v2x-worker consumes this unchanged, so the upper
// security closed loop never needs to change when a new ingress adapter is
// added.
func ToStreamMessage(m *V2XMessage) (bus.Message, error) {
	env, err := ToEnvelopeMap(m)
	if err != nil {
		return bus.Message{}, err
	}
	if m.MessageID == "" {
		return bus.Message{}, fmt.Errorf("message_id is required to emit stream message")
	}
	if m.VehicleID == "" {
		return bus.Message{}, fmt.Errorf("vehicle_id is required to emit stream message")
	}
	if m.GatewayID == "" {
		return bus.Message{}, fmt.Errorf("gateway_id is required to emit stream message")
	}
	envJSON, err := json.Marshal(env)
	if err != nil {
		return bus.Message{}, fmt.Errorf("envelope marshal: %w", err)
	}
	return bus.Message{
		Stream: DecisionStream,
		Fields: map[string]string{
			"envelope":        string(envJSON),
			"message_id":      m.MessageID,
			"idempotency_key": m.IdempotencyKey,
			"event_type":      EventTypeV2XDecision,
			"gateway_id":      m.GatewayID,
			"vehicle_id":      m.VehicleID,
			"flow_id":         m.IdempotencyKey,
			"request_id":      m.MessageID,
			"correlation_id":  m.MessageID,
			"payload_hash":    m.PayloadHash,
		},
	}, nil
}

// Publisher is the narrow publish seam the in-memory ingester needs. The
// concrete bus.RedisStreamsBus satisfies it (it exposes Publish with exactly
// this signature); a test double can satisfy it without Redis.
type Publisher interface {
	Publish(ctx context.Context, stream string, fields map[string]string) (string, error)
}

// GenericIngester adapts a Publisher into a V2XIngressPort that publishes
// normalized messages to the V2X decision stream. It is the shared
// implementation for both the HTTP and Replay simulation adapters.
type GenericIngester struct {
	// P is the publish transport (real bus.RedisStreamsBus or a test double).
	P Publisher
	// Stream is the target Redis stream. Defaults to DecisionStream when
	// empty. Overridable so verification/replay harnesses can write to a
	// dedicated throwaway stream (never polluting production).
	Stream string
}

// NewGenericIngester constructs a V2XIngressPort bound to a Publisher.
func NewGenericIngester(p Publisher) *GenericIngester {
	return &GenericIngester{P: p}
}

// target returns the effective stream (DecisionStream by default).
func (g *GenericIngester) target() string {
	if g.Stream != "" {
		return g.Stream
	}
	return DecisionStream
}

// Ingest implements V2XIngressPort.
func (g *GenericIngester) Ingest(ctx context.Context, m *V2XMessage) error {
	if g.P == nil {
		return fmt.Errorf("ingest: nil publisher")
	}
	if _, err := Normalize(m, m.SigVerified); err != nil {
		return fmt.Errorf("ingest: %w", err)
	}
	streamMsg, err := ToStreamMessage(m)
	if err != nil {
		return fmt.Errorf("ingest: %w", err)
	}
	if _, err := g.P.Publish(ctx, g.target(), streamMsg.Fields); err != nil {
		return fmt.Errorf("ingest: publish: %w", err)
	}
	return nil
}
