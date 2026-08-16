// Package ingress routes vehicle→cloud MQTT messages to the business
// ingestors (M8 Deployable Vehicle-Cloud Connectivity Runtime). Shared by the
// mqtt-ingress process. Every message: Inbox dedup (in the ingestor) → envelope
// verify → Authority → business persistence.
package ingress

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"strings"

	"aegisdrive/cloud-workers-go/internal/authority"
	"aegisdrive/cloud-workers-go/internal/command"
	"aegisdrive/cloud-workers-go/internal/messaging/envelope"
	"aegisdrive/cloud-workers-go/internal/messaging/events"
	"aegisdrive/cloud-workers-go/internal/messaging/inbox"
	"aegisdrive/cloud-workers-go/internal/messaging/telemetry"
	"aegisdrive/cloud-workers-go/internal/ota"
	"aegisdrive/cloud-workers-go/internal/messaging/topics"
)

// Handler dispatches a received message by topic.
type Handler struct {
	db      *sql.DB
	inbox   *inbox.Inbox
	engine  *authority.Engine
	tele    *telemetry.Ingestor
	cmdRes  *command.ResultIngestor
	ota     *ota.OTAIngestor
	events  *events.Ingestor
	log     *log.Logger
}

// New builds the handler with all business ingestors.
func New(db *sql.DB, ib *inbox.Inbox, engine *authority.Engine, logger *log.Logger) (*Handler, error) {
	if logger == nil {
		logger = log.Default()
	}
	tele, err := telemetry.NewIngestor(db, ib, engine)
	if err != nil {
		return nil, err
	}
	cmdRes, err := command.NewResultIngestor(db, ib, engine)
	if err != nil {
		return nil, err
	}
	oi, err := ota.NewOTAIngestor(db, ib, engine)
	if err != nil {
		return nil, err
	}
	ev, err := events.NewIngestor(db, ib, engine)
	if err != nil {
		return nil, err
	}
	return &Handler{db: db, inbox: ib, engine: engine, tele: tele, cmdRes: cmdRes, ota: oi, events: ev, log: logger}, nil
}

// EnsureSchemas creates any tables the ingestors need (idempotent).
func (h *Handler) EnsureSchemas(ctx context.Context) error {
	if err := h.events.EnsureSchema(ctx); err != nil {
		return err
	}
	if err := h.ota.EnsureProgressSchema(ctx); err != nil {
		return err
	}
	return nil
}

// Handle processes one received MQTT message (topic + payload).
func (h *Handler) Handle(ctx context.Context, topic string, payload []byte) {
	env, err := envelope.UnmarshalJSON(payload)
	if err != nil {
		h.log.Printf("ingress: malformed envelope topic=%s err=%v", topic, err)
		return
	}
	// envelope vehicle_id must match topic vehicle_id (ADR-016 §3.1)
	topicVehicle, kind, err := topics.ParseVehicleTopic(topic)
	if err != nil {
		h.log.Printf("ingress: topic parse topic=%s err=%v", topic, err)
		return
	}
	if topicVehicle != env.VehicleID {
		h.log.Printf("ingress: topic vehicle %s != envelope vehicle %s (DROP)", topicVehicle, env.VehicleID)
		return
	}
	switch kind {
	case topics.KindTelemetry:
		_, code, err := h.tele.Ingest(ctx, env, topic)
		h.logRoute("telemetry", code, err)
	case topics.KindCommandResult:
		_, code, err := h.cmdRes.Ingest(ctx, env, topic)
		h.logRoute("command.result", code, err)
	case topics.KindOTAProgress:
		_, code, err := h.ota.IngestProgress(ctx, env, topic)
		h.logRoute("ota.progress", code, err)
	case topics.KindOTAResult:
		_, code, err := h.ota.IngestResult(ctx, env, topic)
		h.logRoute("ota.result", code, err)
	case topics.KindEventRisk:
		_, code, err := h.events.IngestRisk(ctx, env, topic, "risk_events")
		h.logRoute("events.risk", code, err)
	case topics.KindEventSecurity:
		_, code, err := h.events.IngestRisk(ctx, env, topic, "security_events")
		h.logRoute("events.security", code, err)
	case topics.KindV2XEvidence:
		_, code, err := h.events.IngestV2X(ctx, env, topic)
		h.logRoute("v2x.evidence", code, err)
	default:
		h.log.Printf("ingress: unhandled kind=%s topic=%s", kind, topic)
	}
}

func (h *Handler) logRoute(name string, code authority.DecisionCode, err error) {
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return
		}
		h.log.Printf("ingress: %s route error=%v", name, err)
		return
	}
	h.log.Printf("ingress: %s decision=%s", name, code)
}

// IsVehicleTopic reports whether a topic is in the vehicle→cloud namespace
// (used by the subscriber filter).
func IsVehicleTopic(topic string) bool {
	_, kind, err := topics.ParseVehicleTopic(topic)
	if err != nil {
		return false
	}
	return strings.HasPrefix(string(kind), "telemetry") ||
		strings.HasPrefix(string(kind), "presence") ||
		strings.HasPrefix(string(kind), "events/") ||
		strings.HasPrefix(string(kind), "v2x/") ||
		strings.HasPrefix(string(kind), "commands/result") ||
		strings.HasPrefix(string(kind), "ota/progress") ||
		strings.HasPrefix(string(kind), "ota/result")
}
