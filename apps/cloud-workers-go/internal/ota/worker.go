package ota

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"aegisdrive/cloud-workers-go/internal/authorityruntime"
	"aegisdrive/cloud-workers-go/internal/bus"
	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/otaupgrade"
)

type Worker struct {
	cfg        config.Config
	bus        bus.MessageBus
	store      Store
	log        *log.Logger
	upgrade    authorityruntime.UpgradePort
	acceptAuth AcceptAuthorityReader // P0-5 §20.2 gateway-accept authoritative re-read (nil => fail-closed)
}

func NewWorker(cfg config.Config, messageBus bus.MessageBus, store Store, logger *log.Logger) *Worker {
	if logger == nil {
		logger = log.Default()
	}
	return &Worker{cfg: cfg, bus: messageBus, store: store, log: logger, upgrade: authorityruntime.NewUpgradeAdapter()}
}

func (w *Worker) Run(ctx context.Context) error {
	if err := w.bus.EnsureGroup(ctx, w.cfg.Stream, w.cfg.Group); err != nil {
		return fmt.Errorf("ensure consumer group: %w", err)
	}
	for {
		if err := w.ProcessBatch(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			w.log.Printf("ota-worker batch_error=%v", err)
		}
		if w.cfg.Once {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.cfg.PollInterval):
		}
	}
}

func (w *Worker) ProcessBatch(ctx context.Context) error {
	messages, err := w.bus.Consume(ctx, w.cfg.Stream, w.cfg.Group, w.cfg.Consumer, w.cfg.BatchSize, w.cfg.BlockTimeout)
	if err != nil {
		return err
	}
	for _, msg := range messages {
		if err := w.ProcessMessage(ctx, msg); err != nil {
			w.log.Printf("ota-worker message_id=%s stream_id=%s rejected=%v", msg.Fields["message_id"], msg.ID, err)
			if dlqErr := w.bus.DeadLetter(ctx, w.cfg.DeadLetterStream, msg, err.Error()); dlqErr != nil {
				return fmt.Errorf("dead-letter %s: %w", msg.ID, dlqErr)
			}
		}
		if err := w.bus.Ack(ctx, w.cfg.Stream, w.cfg.Group, msg.ID); err != nil {
			return fmt.Errorf("ack %s: %w", msg.ID, err)
		}
	}
	return nil
}

func (w *Worker) ProcessMessage(ctx context.Context, msg bus.Message) error {
	rawEnvelope := msg.Fields["envelope"]
	if rawEnvelope == "" {
		return fmt.Errorf("envelope field is required")
	}
	env, payload, err := DecodeEnvelope(rawEnvelope)
	if err != nil {
		return err
	}
	result, err := BuildResult(msg, env, payload)
	if err != nil {
		return err
	}
	if err := w.store.Save(ctx, result); err != nil {
		return fmt.Errorf("save ota result: %w", err)
	}
	w.log.Printf("ota-worker persisted stream_id=%s event_type=%s flow_id=%s vehicle_id=%s release_id=%s install_status=%s",
		msg.ID, result.EventType, result.FlowID, result.VehicleID, result.ReleaseID, result.InstallStatus)
	return nil
}

func BuildResult(msg bus.Message, env Envelope, payload InstallPayload) (Result, error) {
	if payload.ReleaseID == "" {
		return Result{}, fmt.Errorf("release_id is required")
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return Result{}, err
	}
	envelopeJSON, err := json.Marshal(env)
	if err != nil {
		return Result{}, err
	}
	summary := map[string]interface{}{}
	if len(payload.PayloadSummary) > 0 {
		_ = json.Unmarshal(payload.PayloadSummary, &summary)
	}
	installStatus := firstNonEmpty(
		payload.SimulatorResult,
		stringFromMap(summary, "install_status"),
		stringFromMap(summary, "simulator_result"),
		"REPORTED",
	)
	return Result{
		StreamID:       msg.ID,
		MessageID:      env.MessageID,
		IdempotencyKey: env.IdempotencyKey,
		FlowID:         env.FlowID,
		RequestID:      env.RequestID,
		CorrelationID:  env.CorrelationID,
		VehicleID:      env.VehicleID,
		GatewayID:      env.GatewayID,
		EventType:      env.EventType,
		ReleaseID:      payload.ReleaseID,
		Decision:       firstNonEmpty(payload.Decision, "REPORTED"),
		ReasonCode:     firstNonEmpty(payload.ReasonCode, "NOT_PROVIDED"),
		InstallStatus:  installStatus,
		PayloadHash:    env.PayloadHash,
		EvidenceID:     stringFromMap(summary, "evidence_id"),
		AnchorStatus:   stringFromMap(summary, "anchor_status"),
		TxHash:         firstNonEmpty(stringFromMap(summary, "tx_hash"), stringFromMap(summary, "anchor_tx_hash")),
		BlockNumber:    firstNonEmpty(stringFromMap(summary, "block_number"), stringFromMap(summary, "anchor_block_number")),
		EnvelopeJSON:   envelopeJSON,
		PayloadJSON:    payloadJSON,
		ReceivedAt:     time.Now().UTC(),
	}, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func stringFromMap(values map[string]interface{}, key string) string {
	value, ok := values[key]
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return typed
	case float64:
		return fmt.Sprintf("%.0f", typed)
	case json.Number:
		return typed.String()
	default:
		return fmt.Sprintf("%v", typed)
	}
}

// WithUpgradeAuthority wires an explicit AuthorityRuntime UpgradePort on the
// worker (G3-WIRING / §100.1). Defaults to the otaupgrade-backed adapter, so
// the OTA path always has a fail-closed authority to consult.
func (w *Worker) WithUpgradeAuthority(up authorityruntime.UpgradePort) *Worker {
	if up != nil {
		w.upgrade = up
	}
	return w
}

// RecheckOnAccept evaluates the §20.2 gateway-accept recheck (O13) via the
// AuthorityRuntime UpgradePort. It is the production OTA call-point into
// packages/otaupgrade: the caller re-reads the authoritative latest permit /
// binding / identity state immediately before a gateway accepts a permit. The
// gate is fail-closed — a nil authority or missing authoritative inputs deny
// rather than fabricate an allow.
//
// The worker's installed InstallResult path does not itself carry permit /
// binding / identity state (those re-reads live at the cloud-api authorize /
// accept stage), so this method is deliberately exposed for the caller that
// holds that state; it returns the otaupgrade gate decision unchanged.
func (w *Worker) RecheckOnAccept(ctx context.Context, in *otaupgrade.AcceptRecheckInput) (*otaupgrade.GateDecision, error) {
	return w.upgrade.VerifyAcceptPreconditions(in)
}
