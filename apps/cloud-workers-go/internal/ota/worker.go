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
	// RM2-07E production wiring: an OTA_ACCEPT_REQUEST is the pre-KeyGrant /
	// pre-download accept stage. It MUST run the composed §20.2 + RM2 permit-chain
	// accept recheck (CheckGatewayAcceptProduction) and refuse the KeyGrant when
	// the chain is revoked/suspended/stale (fail-closed). The decision is
	// persisted with an auditable reason_code to ota_install_tasks.
	if env.EventType == "OTA_ACCEPT_REQUEST" {
		dec, aerr := w.ProcessAccept(ctx, msg)
		if aerr != nil {
			return fmt.Errorf("ota accept recheck dead-lettered: %w", aerr)
		}
		w.log.Printf("ota-worker accept stream_id=%s operation=%s allow=%v reason=%s",
			msg.ID, stringFromMap(map[string]interface{}{"o": dec.PermitID}, "o"), dec.Allow, truncateForLog(dec.Reason, 200))
		if !dec.Allow {
			// Fail-closed: the Gateway must NOT proceed to KeyGrant / download.
			// Signal the refusal as an error after the decision is persisted so
			// the batch caller can act (dead-letter on an unrecorded accept).
			return fmt.Errorf("OTA accept REFUSED for operation %s: %s", dec.PermitID, dec.Reason)
		}
		return nil
	}
	// RM2-07F production wiring: an OTA_FIRST_STEP_REQUEST reaches the worker
	// immediately before the first irreversible step (writing the inactive slot /
	// changing the boot partition). It MUST re-run the RM2 permit-authority
	// recheck FRESH (CheckFirstIrreversibleStepProduction) — never reuse the old
	// Accept AuthorizationDecision or a cached permit — and refuse the install
	// step (FROZEN, slot not written) when the chain drifted or expired after
	// accept (fail-closed).
	if env.EventType == "OTA_FIRST_STEP_REQUEST" {
		dec, ferr := w.ProcessFirstIrreversibleStep(ctx, msg)
		if ferr != nil {
			return fmt.Errorf("ota first-step recheck dead-lettered: %w", ferr)
		}
		w.log.Printf("ota-worker first-step stream_id=%s operation=%s allow=%v slot_written=%v reason=%s",
			msg.ID, dec.OperationID, dec.Allow, dec.SlotWritten, truncateForLog(dec.Reason, 200))
		if !dec.Allow {
			// Fail-closed: the first irreversible write must NOT proceed. The
			// decision is already persisted (FROZEN + reason_code); surface the
			// refusal so the batch caller can dead-letter an unrecorded gate.
			return fmt.Errorf("OTA first irreversible step REFUSED for operation %s: %s (slot NOT written)", dec.OperationID, dec.Reason)
		}
		return nil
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

// ProcessAccept is the RM2-07E production accept call-point (closes CA F-03:
//
//	CheckGatewayAccept had only test callers). It is invoked from the worker's
//
// real message path when the worker consumes an OTA accept request — i.e.
// BEFORE the KeyGrant / download proceeds. It:
//
//  1. decodes the accept request context (grant/release/vehicle/gateway +
//     the RM2 operation context the cloud-authority provisioned),
//  2. runs the composed §20.2 + RM2 permit-chain accept recheck
//     (CheckGatewayAcceptProduction) — Supplier / Capability / Binding /
//     Control re-read from the authoritative tables,
//  3. PERSISTS the decision to ota_install_tasks (reason_code auditable),
//  4. returns Allow=false (fail-closed) on any revoked/suspended/stale chain
//     member so the caller refuses the KeyGrant / download.
//
// This is the production wiring: it is reachable on the deployed OTA worker via
// ProcessMessage for an OTA_ACCEPT_REQUEST message, not a test-only orchestrator.
type AcceptRequest struct {
	// GrantID / ReleaseID / VehicleID / GatewayID are the legacy §20.2 accept
	// identity (the grant being accepted by the gateway).
	GrantID   string `json:"grant_id"`
	ReleaseID string `json:"release_id"`
	VehicleID string `json:"vehicle_id"`
	GatewayID string `json:"gateway_id"`
	// OperationID is the RM2 operation whose OTAPermit is being accepted
	// (the audit root). MANDATORY for the RM2 chain re-read (fail-closed if empty).
	OperationID string `json:"operation_id"`
	// PermitID optionally names the specific permit.
	PermitID string `json:"permit_id"`
	// SupplierID / TargetECU are the permit-bound supplier + target the RM2
	// recheck re-reads; they MUST be supplied (the worker does not invent them).
	SupplierID string `json:"supplier_id"`
	TargetECU  string `json:"target_ecu_id"`
	// CapabilityDomain / CapabilityType address the capability-head read.
	CapabilityDomain string `json:"capability_domain"`
	CapabilityType   string `json:"capability_type"`
	// ControlCheckpointRef is the KERI control checkpoint the permit binds.
	ControlCheckpointRef string `json:"control_checkpoint_ref"`
}

// ProcessAccept decodes an OTA accept-request message and runs the production
// RM2 accept recheck, persisting the decision. It returns an error only when the
// message is malformed or the recheck/persistence cannot complete (the caller
// dead-letters then). A revoked/suspended/stale chain yields a DENY decision
// (Allow=false), not an error — the caller must refuse the KeyGrant.
func (w *Worker) ProcessAccept(ctx context.Context, msg bus.Message) (*AcceptDecision, error) {
	rawEnvelope := msg.Fields["envelope"]
	if rawEnvelope == "" {
		return nil, fmt.Errorf("envelope field is required for OTA accept request")
	}
	env, payload, err := DecodeEnvelope(rawEnvelope)
	if err != nil {
		return nil, err
	}
	if env.EventType != "OTA_ACCEPT_REQUEST" {
		return nil, fmt.Errorf("unexpected event type %q for accept recheck (want OTA_ACCEPT_REQUEST)", env.EventType)
	}
	var req AcceptRequest
	if err := json.Unmarshal(payload.PayloadSummary, &req); err != nil {
		return nil, fmt.Errorf("decode OTA accept request context: %w", err)
	}
	if req.OperationID == "" || req.SupplierID == "" {
		return nil, fmt.Errorf("OTA accept request missing operation_id/supplier_id (fail-closed)")
	}
	dec, err := w.CheckGatewayAcceptProduction(ctx, GatewayAcceptRequest{
		GrantID:   req.GrantID,
		ReleaseID: req.ReleaseID,
		VehicleID: req.VehicleID,
		GatewayID: req.GatewayID,
	}, RM2AcceptContext{
		OperationID:          req.OperationID,
		PermitID:             req.PermitID,
		SupplierID:           req.SupplierID,
		TargetECU:            req.TargetECU,
		CapabilityDomain:     req.CapabilityDomain,
		CapabilityType:       req.CapabilityType,
		ControlCheckpointRef: req.ControlCheckpointRef,
	})
	if err != nil {
		return nil, fmt.Errorf("OTA accept recheck failed (fail-closed): %w", err)
	}
	return dec, nil
}

// FirstStepRequest carries the OTA first-irreversible-step context the worker
// holds immediately before writing the inactive slot / changing the boot
// partition. It repeats the RM2 operation context (operation_id / permit_id /
// supplier / target / capability / control checkpoint) and ALSO the permit's
// issued freshness values (key_state_sequence / binding_versions) captured at
// Accept time, so Gate C (RM2-07F) can prove the permit is still the SAME permit
// the worker accepted. Every field is fail-closed: an empty mandatory field
// refuses the install step rather than assuming "no change".
type FirstStepRequest struct {
	// GrantID / ReleaseID / VehicleID / GatewayID are the legacy §20.2 accept
	// identity (same shape as the accept request).
	GrantID   string `json:"grant_id"`
	ReleaseID string `json:"release_id"`
	VehicleID string `json:"vehicle_id"`
	GatewayID string `json:"gateway_id"`
	// OperationID is the RM2 operation whose permit governs this install step
	// (the audit root). MANDATORY (fail-closed if empty).
	OperationID string `json:"operation_id"`
	// PermitID optionally names the specific permit.
	PermitID string `json:"permit_id"`
	// SupplierID / TargetECU / CapabilityDomain / CapabilityType /
	// ControlCheckpointRef mirror the RM2AcceptContext the accept recheck used.
	SupplierID           string `json:"supplier_id"`
	TargetECU            string `json:"target_ecu_id"`
	CapabilityDomain     string `json:"capability_domain"`
	CapabilityType       string `json:"capability_type"`
	ControlCheckpointRef string `json:"control_checkpoint_ref"`
	// ExpectedKeyStateSequence / ExpectedBindingVersions are the freshness values
	// the permit was issued with (captured at Accept time). Gate C re-reads the
	// authoritative row FRESH and DENIES on any drift.
	ExpectedKeyStateSequence int64  `json:"expected_key_state_sequence"`
	ExpectedBindingVersions  string `json:"expected_binding_versions"`
}

// ProcessFirstIrreversibleStep decodes an OTA first-step-request message and
// runs the RM2-07F production Gate C (CheckFirstIrreversibleStepProduction),
// persisting the decision. It returns an error only when the message is
// malformed or the recheck/persistence cannot complete (the caller dead-letters
// then). A drifted/expired/revoked chain yields a DENY decision (Allow=false,
// SlotWritten=false), NOT an error — the caller must refuse the first
// irreversible write and freeze the operation.
func (w *Worker) ProcessFirstIrreversibleStep(ctx context.Context, msg bus.Message) (*FirstStepDecision, error) {
	rawEnvelope := msg.Fields["envelope"]
	if rawEnvelope == "" {
		return nil, fmt.Errorf("envelope field is required for OTA first-step request")
	}
	env, payload, err := DecodeEnvelope(rawEnvelope)
	if err != nil {
		return nil, err
	}
	if env.EventType != "OTA_FIRST_STEP_REQUEST" {
		return nil, fmt.Errorf("unexpected event type %q for first-step recheck (want OTA_FIRST_STEP_REQUEST)", env.EventType)
	}
	var req FirstStepRequest
	if err := json.Unmarshal(payload.PayloadSummary, &req); err != nil {
		return nil, fmt.Errorf("decode OTA first-step request context: %w", err)
	}
	if req.OperationID == "" || req.SupplierID == "" {
		return nil, fmt.Errorf("OTA first-step request missing operation_id/supplier_id (fail-closed)")
	}
	dec, err := w.CheckFirstIrreversibleStepProduction(ctx, GatewayAcceptRequest{
		GrantID:   req.GrantID,
		ReleaseID: req.ReleaseID,
		VehicleID: req.VehicleID,
		GatewayID: req.GatewayID,
	}, RM2AcceptContext{
		OperationID:          req.OperationID,
		PermitID:             req.PermitID,
		SupplierID:           req.SupplierID,
		TargetECU:            req.TargetECU,
		CapabilityDomain:     req.CapabilityDomain,
		CapabilityType:       req.CapabilityType,
		ControlCheckpointRef: req.ControlCheckpointRef,
	}, RM2FirstStepExpected{
		PermitID:           req.PermitID,
		KeyStateSequence:   req.ExpectedKeyStateSequence,
		BindingVersions:    req.ExpectedBindingVersions,
	})
	if err != nil {
		return nil, fmt.Errorf("OTA first-step recheck failed (fail-closed): %w", err)
	}
	return dec, nil
}

// truncateForLog caps a long reason string for the worker log line.
func truncateForLog(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
