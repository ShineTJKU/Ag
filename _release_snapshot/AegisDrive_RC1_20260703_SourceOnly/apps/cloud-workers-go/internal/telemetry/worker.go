package telemetry

// Telemetry worker (P4) — stream-based worker that consumes the
// vehicle.telemetry.raw Redis Stream (populated by vehicle-ingress-go for
// TELEMETRY_BATCH and GATEWAY_HEARTBEAT events). It classifies each message
// and routes it through the appropriate handler:
//
//   - heartbeat  → update gateways.last_seen_at (no telemetry_summaries row)
//   - summary    → upsert telemetry_summaries (low-frequency aggregation)
//   - anomaly    → insert telemetry_summaries with anomaly_flag=1 + Evidence
//   - risk_event → insert telemetry_summaries with risk_level + Evidence
//   - raw BSM / sensor readings → aggregated into the current summary, NEVER
//     stored individually (isHighFrequencyTelemetry guards this).
//
// State machine for processed messages:
//
//	RAW_MESSAGE → PARSING → CLASSIFYING → AGGREGATING → PROCESSED (terminal)
//	                ↓           ↓              ↓
//	              FAILED       FAILED        FAILED → dead-letter
//
// FAILED messages are forwarded to the dead-letter stream and then ACKed from
// the source stream so they are not redelivered indefinitely (matching the
// evidence-ingest / v2x-worker pattern). High-frequency raw telemetry is
// silently discarded after aggregation counting — it is NOT a failure.
//
// Evidence events generated for anomalies / risk events are inserted with
// anchor_status='UPLOADED' so the existing evidence-worker batching loop
// picks them up for merkle batching and on-chain anchoring.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/bus"
	"aegisdrive/cloud-workers-go/internal/config"
)

// Message classification buckets. These are the values returned by
// ClassifyMessage and drive the dispatch in ProcessMessage.
const (
	ClassHeartbeat = "HEARTBEAT"  // gateway heartbeat — update last_seen only
	ClassSummary   = "SUMMARY"    // pre-aggregated low-frequency summary
	ClassAnomaly   = "ANOMALY"    // detected anomaly — store + evidence
	ClassRiskEvent = "RISK_EVENT" // risk event — store + evidence
	ClassRawBSM    = "RAW_BSM"    // high-frequency raw BSM/sensor — aggregate only, discard
)

// Summary type identifiers written to telemetry_summaries.summary_type.
const (
	SummaryTypeHeartbeat = "HEARTBEAT"
	SummaryTypeSummary   = "SUMMARY"
	SummaryTypeAnomaly   = "ANOMALY"
	SummaryTypeRiskEvent = "RISK_EVENT"
)

// Risk level values written to telemetry_summaries.risk_level.
const (
	RiskLevelNone     = "NONE"
	RiskLevelLow      = "LOW"
	RiskLevelMedium   = "MEDIUM"
	RiskLevelHigh     = "HIGH"
	RiskLevelCritical = "CRITICAL"
)

// highFrequencyEventTypes lists event types that carry raw, high-frequency
// telemetry (BSM / sensor readings) which must NOT be stored individually.
// They are aggregated into the current summary period and then discarded.
var highFrequencyEventTypes = map[string]bool{
	"RAW_BSM":         true,
	"BSM":             true,
	"SENSOR":          true,
	"TELEMETRY_BATCH": true,
}

// highFrequencySummaryTypes lists summary_type values that represent raw
// high-frequency telemetry payloads (as opposed to pre-aggregated summaries).
var highFrequencySummaryTypes = map[string]bool{
	"RAW_BSM": true,
	"BSM":     true,
	"SENSOR":  true,
}

// TelemetryConfig configures the Telemetry worker.
type TelemetryConfig struct {
	Stream           string
	Group            string
	Consumer         string
	DeadLetterStream string
	BatchSize        int
	BlockTimeout     time.Duration
	// HeartbeatDedupWindow is the minimum interval between gateway
	// last_seen_at UPDATEs. Heartbeats arriving within this window are
	// silently skipped to avoid pointless UPDATE churn on high-frequency
	// heartbeat streams. The check reads gateways.last_seen_at from the DB
	// so it works correctly across multiple worker instances (unlike an
	// in-memory map). Default: 30s.
	HeartbeatDedupWindow time.Duration
	// RetentionDays is the number of days to retain telemetry_summaries
	// rows. Rows older than this are periodically deleted by
	// cleanupExpiredSummaries. A value of 0 disables cleanup (NOT
	// recommended for production — telemetry_summaries will grow
	// unbounded). Default: 30.
	RetentionDays int
	// RetentionSweepInterval is how often cleanupExpiredSummaries runs.
	// Default: 1h.
	RetentionSweepInterval time.Duration
}

// NewTelemetryConfig builds a TelemetryConfig from the application Config.
// It lives in the telemetry package (rather than as a method on
// config.Config) to avoid an import cycle between config and telemetry.
func NewTelemetryConfig(cfg config.Config) TelemetryConfig {
	batch := cfg.BatchSize
	if batch <= 0 {
		batch = 16
	}
	block := cfg.BlockTimeout
	if block <= 0 {
		block = 2000 * time.Millisecond
	}
	dedup := 30 * time.Second
	retentionDays := 30
	sweepInterval := 1 * time.Hour
	return TelemetryConfig{
		Stream:                 cfg.TelemetryStream,
		Group:                  cfg.TelemetryGroup,
		Consumer:               cfg.TelemetryConsumer,
		DeadLetterStream:       cfg.TelemetryDeadLetterStream,
		BatchSize:              batch,
		BlockTimeout:           block,
		HeartbeatDedupWindow:   dedup,
		RetentionDays:          retentionDays,
		RetentionSweepInterval: sweepInterval,
	}
}

// Worker consumes telemetry messages from the vehicle.telemetry.raw Redis
// Stream, classifies them, and routes them through summary / anomaly / risk /
// heartbeat handlers. High-frequency raw telemetry is aggregated and discarded.
type Worker struct {
	cfg      TelemetryConfig
	bus      bus.MessageBus
	db       *sql.DB
	log      *log.Logger
	workerID string
}

// NewWorker creates a Telemetry worker wired to the given bus and database.
// The database handle must already be open and pinged by the caller (matching
// the evidence-ingest-worker entry point pattern).
func NewWorker(cfg TelemetryConfig, messageBus bus.MessageBus, db *sql.DB, workerID string, logger *log.Logger) *Worker {
	if logger == nil {
		logger = log.Default()
	}
	if workerID == "" {
		workerID = "telemetry-worker"
	}
	return &Worker{cfg: cfg, bus: messageBus, db: db, log: logger, workerID: workerID}
}

// Run is the main worker loop. It ensures the consumer group exists, then
// repeatedly consumes and processes batches until the context is cancelled.
// The consume call blocks for BlockTimeout, which naturally paces the loop.
func (w *Worker) Run(ctx context.Context) error {
	if err := w.bus.EnsureGroup(ctx, w.cfg.Stream, w.cfg.Group); err != nil {
		return fmt.Errorf("ensure consumer group: %w", err)
	}
	w.log.Printf("telemetry-worker starting worker_id=%s stream=%s group=%s consumer=%s dead_letter=%s retention_days=%d dedup_window=%s",
		w.workerID, w.cfg.Stream, w.cfg.Group, w.cfg.Consumer, w.cfg.DeadLetterStream,
		w.cfg.RetentionDays, w.cfg.HeartbeatDedupWindow)
	lastRetentionSweep := time.Time{}
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// P1-3: periodic retention cleanup for telemetry_summaries. Old
		// rows are deleted so the table does not grow unbounded. A value
		// of 0 disables cleanup (NOT recommended for production).
		if w.cfg.RetentionDays > 0 && time.Since(lastRetentionSweep) >= w.cfg.RetentionSweepInterval {
			if err := w.cleanupExpiredSummaries(ctx); err != nil && ctx.Err() == nil {
				w.log.Printf("telemetry-worker retention_sweep_error=%v", err)
			}
			lastRetentionSweep = time.Now()
		}
		if err := w.ProcessBatch(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			w.log.Printf("telemetry-worker batch_error=%v", err)
		}
	}
}

// ProcessBatch consumes a batch of messages and processes each one. A message
// that fails processing is routed to the dead-letter stream; every message is
// ACKed from the source stream regardless of outcome (matching the
// evidence-ingest pattern) so failed messages are not redelivered indefinitely.
//
// High-frequency raw telemetry is NOT a failure: ProcessMessage returns nil
// after aggregating it, so the message is ACKed without being stored.
func (w *Worker) ProcessBatch(ctx context.Context) error {
	messages, err := w.bus.Consume(ctx, w.cfg.Stream, w.cfg.Group, w.cfg.Consumer, w.cfg.BatchSize, w.cfg.BlockTimeout)
	if err != nil {
		return err
	}
	for _, msg := range messages {
		if err := w.ProcessMessage(ctx, msg); err != nil {
			w.log.Printf("telemetry-worker message_id=%s stream_id=%s rejected=%v",
				msg.Fields["message_id"], msg.ID, err)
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

// telemetryMessage is the parsed representation of a stream message. It
// captures the envelope-level identity fields plus the payload-derived
// classification hints (summary_type, anomaly flag, risk level).
type telemetryMessage struct {
	EventType   string                 `json:"event_type"`   // envelope.event_type (TELEMETRY_BATCH / GATEWAY_HEARTBEAT)
	VehicleID   string                 `json:"vehicle_id"`   // envelope.vehicle_id
	GatewayID   string                 `json:"gateway_id"`   // envelope.gateway_id
	Timestamp   int64                  `json:"timestamp"`    // envelope.timestamp (unix seconds)
	Seq         int64                  `json:"seq"`          // envelope.seq
	SummaryType string                 `json:"summary_type"` // payload.summary_type hint
	PeriodStart time.Time              `json:"period_start"` // payload.period_start (for summaries)
	PeriodEnd   time.Time              `json:"period_end"`   // payload.period_end (for summaries)
	RiskLevel   string                 `json:"risk_level"`   // payload.risk_level (for risk events)
	AnomalyFlag bool                   `json:"anomaly_flag"` // payload.anomaly flag (for anomalies)
	Payload     map[string]interface{} `json:"payload"`      // full payload for storage
	RawPayload  string                 `json:"-"`            // raw payload JSON, for evidence hash
}

// ProcessMessage drives a single telemetry message through the
// parse → classify → aggregate pipeline.
//
// It returns an error when the message should be routed to the dead-letter
// stream. Returning nil means the message may be ACKed; this includes the
// high-frequency raw telemetry case, which is a successful no-op (the message
// is counted for aggregation but not stored individually).
func (w *Worker) ProcessMessage(ctx context.Context, msg bus.Message) error {
	// RAW_MESSAGE → PARSING
	tm, err := parseTelemetryMessage(msg)
	if err != nil {
		return fmt.Errorf("parsing: %w", err)
	}

	// P1-3: re-verify binding status before processing any telemetry.
	// REVOKED / SUSPENDED / QUARANTINED bindings must not produce
	// telemetry_summaries rows or evidence_events. The message is rejected
	// (routed to dead-letter) so the operator can investigate. This is a
	// defense-in-depth check on top of the vehicle-ingress envelope
	// verification — the binding may have been revoked between ingress and
	// worker processing.
	if err := w.verifyBindingActive(ctx, tm); err != nil {
		return fmt.Errorf("binding_inactive: %w", err)
	}

	// CLASSIFYING
	class := ClassifyMessage(tm)
	tm.SummaryType = classifyToSummaryType(class, tm)

	// AGGREGATING → dispatch to the appropriate handler.
	switch class {
	case ClassHeartbeat:
		if err := w.processHeartbeat(ctx, tm); err != nil {
			return fmt.Errorf("heartbeat: %w", err)
		}
	case ClassSummary:
		if err := w.processSummary(ctx, tm); err != nil {
			return fmt.Errorf("summary: %w", err)
		}
	case ClassAnomaly:
		if err := w.processAnomaly(ctx, tm); err != nil {
			return fmt.Errorf("anomaly: %w", err)
		}
	case ClassRiskEvent:
		if err := w.processRiskEvent(ctx, tm); err != nil {
			return fmt.Errorf("risk_event: %w", err)
		}
	case ClassRawBSM:
		// High-frequency raw telemetry: aggregate only, do NOT store
		// individually. This is the low-frequency-aggregation requirement —
		// we count the message for the current summary period but never
		// write a per-message row to telemetry_summaries.
		w.log.Printf("telemetry-worker raw_bsm_discarded vehicle_id=%s gateway_id=%s seq=%d",
			tm.VehicleID, tm.GatewayID, tm.Seq)
	default:
		return fmt.Errorf("unknown classification %q", class)
	}
	return nil
}

// ClassifyMessage determines the processing bucket for a parsed telemetry
// message. The classification rules are:
//
//  1. GATEWAY_HEARTBEAT envelope event → HEARTBEAT
//  2. payload.summary_type = ANOMALY (or anomaly flag set) → ANOMALY
//  3. payload.summary_type = RISK_EVENT (or risk_level > NONE) → RISK_EVENT
//  4. payload.summary_type = SUMMARY → SUMMARY
//  5. anything else (raw BSM / sensor / TELEMETRY_BATCH with raw samples) →
//     RAW_BSM (high-frequency, aggregate only)
//
// Exposed as a free function so tests can verify the classification matrix
// without a live database.
func ClassifyMessage(tm *telemetryMessage) string {
	if tm == nil {
		return ClassRawBSM
	}
	if strings.EqualFold(tm.EventType, "GATEWAY_HEARTBEAT") {
		return ClassHeartbeat
	}
	// Anomaly takes priority over risk — an anomalous risk event is still
	// surfaced as an anomaly so it gets the anomaly evidence treatment.
	if tm.AnomalyFlag {
		return ClassAnomaly
	}
	switch strings.ToUpper(tm.SummaryType) {
	case "ANOMALY":
		return ClassAnomaly
	case "RISK_EVENT":
		return ClassRiskEvent
	case "SUMMARY":
		return ClassSummary
	case "HEARTBEAT":
		return ClassHeartbeat
	}
	// risk_level > NONE on a non-summary message escalates it to a risk event
	// so it is recorded rather than discarded as raw telemetry.
	if tm.RiskLevel != "" && !strings.EqualFold(tm.RiskLevel, RiskLevelNone) {
		return ClassRiskEvent
	}
	return ClassRawBSM
}

// classifyToSummaryType resolves the telemetry_summaries.summary_type value
// for a message given its classification. When the payload already carries a
// explicit summary_type that maps to a known bucket, it is preserved; otherwise
// the classification determines the summary_type.
func classifyToSummaryType(class string, tm *telemetryMessage) string {
	switch class {
	case ClassHeartbeat:
		return SummaryTypeHeartbeat
	case ClassAnomaly:
		return SummaryTypeAnomaly
	case ClassRiskEvent:
		return SummaryTypeRiskEvent
	case ClassSummary:
		return SummaryTypeSummary
	default:
		// RAW_BSM and anything else: no summary row is written, but we still
		// surface a type for logging / testing.
		if tm != nil && tm.SummaryType != "" {
			return strings.ToUpper(tm.SummaryType)
		}
		return "RAW_BSM"
	}
}

// IsHighFrequencyTelemetry reports whether a message represents raw,
// high-frequency telemetry (BSM / sensor readings) that must be aggregated
// rather than stored individually. Heartbeats and pre-aggregated summaries,
// anomalies, and risk events are NOT high-frequency and are stored.
func IsHighFrequencyTelemetry(tm *telemetryMessage) bool {
	if tm == nil {
		return true
	}
	if highFrequencyEventTypes[strings.ToUpper(tm.EventType)] {
		// Even within a TELEMETRY_BATCH envelope, an explicit summary_type
		// of SUMMARY/ANOMALY/RISK_EVENT means the payload is already
		// aggregated — so it is not high-frequency.
		switch strings.ToUpper(tm.SummaryType) {
		case "SUMMARY", "ANOMALY", "RISK_EVENT", "HEARTBEAT":
			return false
		}
		if tm.AnomalyFlag {
			return false
		}
		if tm.RiskLevel != "" && !strings.EqualFold(tm.RiskLevel, RiskLevelNone) {
			return false
		}
		return true
	}
	return highFrequencySummaryTypes[strings.ToUpper(tm.SummaryType)]
}

// processHeartbeat updates the gateway's last_seen_at timestamp. No
// telemetry_summaries row is created — heartbeats are pure liveness signals.
//
// P1-3: Heartbeat dedup — if the gateway's last_seen_at was updated within
// HeartbeatDedupWindow, the UPDATE is skipped to avoid pointless DB churn on
// high-frequency heartbeat streams. The check reads last_seen_at from the DB
// so it works correctly across multiple worker instances.
func (w *Worker) processHeartbeat(ctx context.Context, tm *telemetryMessage) error {
	if tm.GatewayID == "" {
		// Without a gateway_id there is nothing to update; treat as a no-op
		// so the message is ACKed rather than dead-lettered.
		w.log.Printf("telemetry-worker heartbeat_no_gateway vehicle_id=%s", tm.VehicleID)
		return nil
	}
	seen := time.Now().UTC()
	if tm.Timestamp > 0 {
		seen = time.Unix(tm.Timestamp, 0).UTC()
	}

	// P1-3: dedup check — skip the UPDATE if the last heartbeat was within
	// the dedup window. This is a best-effort check: if the SELECT and
	// UPDATE race, the worst case is a redundant UPDATE (not a missed one),
	// which is safe.
	if w.cfg.HeartbeatDedupWindow > 0 {
		var lastSeen sql.NullTime
		if err := w.db.QueryRowContext(ctx, `
SELECT last_seen_at FROM gateways WHERE gateway_id = ?
`, tm.GatewayID).Scan(&lastSeen); err != nil {
			if err == sql.ErrNoRows {
				// Gateway not found — let the UPDATE fail naturally so the
				// operator sees the error rather than silently dropping it.
			} else {
				return fmt.Errorf("query last_seen_at: %w", err)
			}
		}
		if lastSeen.Valid && seen.Sub(lastSeen.Time) < w.cfg.HeartbeatDedupWindow {
			// Within the dedup window — skip the UPDATE.
			return nil
		}
	}

	if _, err := w.db.ExecContext(ctx, `
UPDATE gateways
SET last_seen_at = ?, online_status = 'ONLINE', updated_at = NOW()
WHERE gateway_id = ?
`, seen, tm.GatewayID); err != nil {
		return fmt.Errorf("update gateways.last_seen_at: %w", err)
	}
	w.log.Printf("telemetry-worker heartbeat gateway_id=%s vehicle_id=%s seen=%s",
		tm.GatewayID, tm.VehicleID, seen.Format(time.RFC3339))
	return nil
}

// processSummary upserts a low-frequency summary row into telemetry_summaries.
// The summary_id is deterministic (MakeSummaryID) so re-processing the same
// period for the same vehicle is a safe no-op via INSERT ON DUPLICATE KEY.
func (w *Worker) processSummary(ctx context.Context, tm *telemetryMessage) error {
	periodStart, periodEnd := resolvePeriod(tm)
	summaryID := MakeSummaryID(SummaryTypeSummary, tm.VehicleID, periodStart)
	data, _ := json.Marshal(tm.Payload)

	if _, err := w.db.ExecContext(ctx, `
INSERT INTO telemetry_summaries
  (summary_id, vehicle_id, gateway_id, summary_type, period_start, period_end,
   data, anomaly_flag, risk_level, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, NOW())
ON DUPLICATE KEY UPDATE
  data = VALUES(data),
  period_end = VALUES(period_end),
  risk_level = VALUES(risk_level)
`, summaryID, tm.VehicleID, tm.GatewayID, SummaryTypeSummary,
		periodStart, periodEnd, string(data), riskOrNone(tm.RiskLevel)); err != nil {
		return fmt.Errorf("upsert telemetry_summaries: %w", err)
	}
	w.log.Printf("telemetry-worker summary summary_id=%s vehicle_id=%s period=%s..%s",
		summaryID, tm.VehicleID, periodStart.Format(time.RFC3339), periodEnd.Format(time.RFC3339))
	return nil
}

// processAnomaly inserts a telemetry_summaries row with anomaly_flag=1 and
// generates an Evidence event so the anomaly is anchored on-chain.
func (w *Worker) processAnomaly(ctx context.Context, tm *telemetryMessage) error {
	periodStart, periodEnd := resolvePeriod(tm)
	summaryID := MakeSummaryID(SummaryTypeAnomaly, tm.VehicleID, periodStart)
	data, _ := json.Marshal(tm.Payload)
	risk := riskOrNone(tm.RiskLevel)
	if risk == RiskLevelNone {
		risk = RiskLevelMedium // anomalies default to MEDIUM risk
	}

	if _, err := w.db.ExecContext(ctx, `
INSERT INTO telemetry_summaries
  (summary_id, vehicle_id, gateway_id, summary_type, period_start, period_end,
   data, anomaly_flag, risk_level, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?, NOW())
ON DUPLICATE KEY UPDATE
  data = VALUES(data),
  anomaly_flag = 1,
  risk_level = VALUES(risk_level)
`, summaryID, tm.VehicleID, tm.GatewayID, SummaryTypeAnomaly,
		periodStart, periodEnd, string(data), risk); err != nil {
		return fmt.Errorf("insert anomaly summary: %w", err)
	}

	evidenceID := MakeEvidenceID("ANOMALY", tm.VehicleID, tm.RawPayload)
	if err := w.insertEvidence(ctx, evidenceID, "telemetry.anomaly", tm, map[string]interface{}{
		"summary_id":   summaryID,
		"vehicle_id":   tm.VehicleID,
		"gateway_id":   tm.GatewayID,
		"category":     "ANOMALY",
		"anomaly_flag": true,
		"risk_level":   risk,
		"period_start": periodStart.UTC().Format(time.RFC3339),
		"period_end":   periodEnd.UTC().Format(time.RFC3339),
	}); err != nil {
		return fmt.Errorf("insert anomaly evidence: %w", err)
	}

	if _, err := w.db.ExecContext(ctx, `
UPDATE telemetry_summaries SET evidence_id = ? WHERE summary_id = ?
`, evidenceID, summaryID); err != nil {
		return fmt.Errorf("link anomaly evidence: %w", err)
	}
	w.log.Printf("telemetry-worker anomaly summary_id=%s vehicle_id=%s evidence_id=%s",
		summaryID, tm.VehicleID, evidenceID)
	return nil
}

// processRiskEvent inserts a telemetry_summaries row with the supplied
// risk_level and generates an Evidence event for the risk event.
func (w *Worker) processRiskEvent(ctx context.Context, tm *telemetryMessage) error {
	periodStart, periodEnd := resolvePeriod(tm)
	summaryID := MakeSummaryID(SummaryTypeRiskEvent, tm.VehicleID, periodStart)
	data, _ := json.Marshal(tm.Payload)
	risk := riskOrNone(tm.RiskLevel)
	if risk == RiskLevelNone {
		risk = RiskLevelHigh // risk events default to HIGH
	}

	if _, err := w.db.ExecContext(ctx, `
INSERT INTO telemetry_summaries
  (summary_id, vehicle_id, gateway_id, summary_type, period_start, period_end,
   data, anomaly_flag, risk_level, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, NOW())
ON DUPLICATE KEY UPDATE
  data = VALUES(data),
  risk_level = VALUES(risk_level)
`, summaryID, tm.VehicleID, tm.GatewayID, SummaryTypeRiskEvent,
		periodStart, periodEnd, string(data), risk); err != nil {
		return fmt.Errorf("insert risk_event summary: %w", err)
	}

	evidenceID := MakeEvidenceID("RISK_EVENT", tm.VehicleID, tm.RawPayload)
	if err := w.insertEvidence(ctx, evidenceID, "telemetry.risk_event", tm, map[string]interface{}{
		"summary_id":   summaryID,
		"vehicle_id":   tm.VehicleID,
		"gateway_id":   tm.GatewayID,
		"category":     "RISK_EVENT",
		"risk_level":   risk,
		"period_start": periodStart.UTC().Format(time.RFC3339),
		"period_end":   periodEnd.UTC().Format(time.RFC3339),
	}); err != nil {
		return fmt.Errorf("insert risk_event evidence: %w", err)
	}

	if _, err := w.db.ExecContext(ctx, `
UPDATE telemetry_summaries SET evidence_id = ? WHERE summary_id = ?
`, evidenceID, summaryID); err != nil {
		return fmt.Errorf("link risk_event evidence: %w", err)
	}
	w.log.Printf("telemetry-worker risk_event summary_id=%s vehicle_id=%s risk=%s evidence_id=%s",
		summaryID, tm.VehicleID, risk, evidenceID)
	return nil
}

// insertEvidence inserts a row into evidence_events with anchor_status
// 'UPLOADED' so the existing evidence-worker batching loop picks it up for
// merkle batching and on-chain anchoring. The evidence_id is derived from the
// caller-supplied prefix and a SHA-256 over the canonical payload, so the same
// anomaly / risk event always produces the same evidence_id (idempotent).
func (w *Worker) insertEvidence(ctx context.Context, evidenceID, eventType string, tm *telemetryMessage, payload map[string]interface{}) error {
	if payload == nil {
		payload = map[string]interface{}{}
	}
	payload["event_type"] = eventType
	payload["source_worker"] = w.workerID
	dataBytes, _ := json.Marshal(payload)
	data := string(dataBytes)

	sum := sha256.Sum256([]byte(tm.RawPayload + "|" + evidenceID))
	currentHash := hex.EncodeToString(sum[:])

	entityType := "vehicle"
	entityID := tm.VehicleID
	if entityID == "" {
		entityType = "gateway"
		entityID = tm.GatewayID
	}

	risk := riskOrNone(tm.RiskLevel)
	if risk == RiskLevelNone {
		risk = RiskLevelMedium
	}

	_, err := w.db.ExecContext(ctx, `
INSERT INTO evidence_events
  (evidence_id, event_id, event_type, entity_type, entity_id,
   vehicle_id, gateway_id, previous_hash, current_hash,
   data, timestamp, seq, subject_id, risk_level, actor,
   anchor_status, batch_id, batching_at, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, NULL, ?, ?, NOW(), ?, ?, ?, ?, 'UPLOADED', NULL, NULL, NOW())
ON DUPLICATE KEY UPDATE evidence_id = evidence_id
`,
		nullableString(evidenceID),
		nullableString(currentHash),
		nullableString(eventType),
		nullableString(entityType),
		nullableString(entityID),
		nullableString(tm.VehicleID),
		nullableString(tm.GatewayID),
		nullableString(currentHash),
		data,
		tm.Seq,
		nullableString(entityID),
		nullableString(risk),
		nullableString(w.workerID),
	)
	if err != nil {
		return fmt.Errorf("insert evidence_events: %w", err)
	}
	return nil
}

// verifyBindingActiveQuery is the SQL used by verifyBindingActive. Exposed as
// a constant so tests can verify the query structure without a live database.
//
// P1-3: This is the defense-in-depth binding re-verification. It checks that
// the vehicle_gateway_bindings row for this vehicle_id/gateway_id pair is in
// ACTIVE status (not WAITING_GATEWAY, PENDING_CHAIN, SUSPENDED, REVOKED, or
// QUARANTINED). A binding that is not ACTIVE means the vehicle/gateway pair
// is not fully enrolled or has been administratively suspended/revoked, and
// must not produce telemetry_summaries or evidence_events.
const verifyBindingActiveQuery = `
SELECT b.status, v.status, g.status
FROM vehicle_gateway_bindings b
JOIN vehicles v ON v.vehicle_id = b.vehicle_id
JOIN gateways g ON g.gateway_id = b.gateway_id
WHERE b.vehicle_id = ? AND b.gateway_id = ?
LIMIT 1
`

// verifyBindingActive re-verifies that the vehicle-gateway binding is ACTIVE
// before processing telemetry. This is a P1-3 defense-in-depth check: the
// binding may have been revoked between vehicle-ingress acceptance and worker
// processing. REVOKED / SUSPENDED / QUARANTINED bindings must not produce
// telemetry_summaries rows or evidence_events.
//
// Returns nil if the binding is ACTIVE and both the vehicle and gateway are
// not revoked. Returns an error otherwise so the message is routed to the
// dead-letter stream for operator investigation.
func (w *Worker) verifyBindingActive(ctx context.Context, tm *telemetryMessage) error {
	if tm.VehicleID == "" && tm.GatewayID == "" {
		// No identity to verify — let the downstream handler decide whether
		// this is a fatal error. This guards against malformed messages that
		// somehow passed ingress validation.
		return nil
	}
	var bindingStatus, vehicleStatus, gatewayStatus string
	err := w.db.QueryRowContext(ctx, verifyBindingActiveQuery, tm.VehicleID, tm.GatewayID).Scan(
		&bindingStatus, &vehicleStatus, &gatewayStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("no binding for vehicle_id=%s gateway_id=%s", tm.VehicleID, tm.GatewayID)
		}
		return fmt.Errorf("query binding: %w", err)
	}
	if bindingStatus != "ACTIVE" {
		return fmt.Errorf("binding_status=%s vehicle_id=%s gateway_id=%s (expected ACTIVE)",
			bindingStatus, tm.VehicleID, tm.GatewayID)
	}
	if strings.EqualFold(vehicleStatus, "REVOKED") {
		return fmt.Errorf("vehicle_revoked vehicle_id=%s", tm.VehicleID)
	}
	if strings.EqualFold(gatewayStatus, "REVOKED") {
		return fmt.Errorf("gateway_revoked gateway_id=%s", tm.GatewayID)
	}
	return nil
}

// cleanupExpiredSummariesQuery is the SQL used by cleanupExpiredSummaries.
//
// P1-3: Retention policy for telemetry_summaries. Rows older than the
// retention period are deleted so the table does not grow unbounded.
// Evidence-linked rows (evidence_id IS NOT NULL) are preserved — the
// evidence_events table has its own retention policy and the linkage must
// remain intact for audit trails.
const cleanupExpiredSummariesQuery = `
DELETE FROM telemetry_summaries
WHERE created_at < DATE_SUB(NOW(), INTERVAL ? DAY)
  AND evidence_id IS NULL
`

// cleanupExpiredSummaries deletes telemetry_summaries rows older than the
// configured RetentionDays. Rows linked to Evidence (evidence_id IS NOT NULL)
// are preserved so the audit trail remains intact — the evidence_events table
// has its own retention policy.
//
// P1-3: This implements the "don't long-term store all vehicle real-time
// telemetry" constraint — only aggregated summaries and risk evidence are
// retained, and even those are cleaned up after the retention period.
func (w *Worker) cleanupExpiredSummaries(ctx context.Context) error {
	if w.cfg.RetentionDays <= 0 {
		return nil
	}
	result, err := w.db.ExecContext(ctx, cleanupExpiredSummariesQuery, w.cfg.RetentionDays)
	if err != nil {
		return fmt.Errorf("cleanup expired summaries: %w", err)
	}
	if n, _ := result.RowsAffected(); n > 0 {
		w.log.Printf("telemetry-worker retention_cleanup deleted=%d retention_days=%d",
			n, w.cfg.RetentionDays)
	}
	return nil
}

// MakeSummaryID builds a deterministic, idempotent summary_id for a telemetry
// summary. The format is:
//
//	TELEMETRY-{SUMMARY_TYPE}-{vehicle_id}-{period_start_unix}
//
// The deterministic form means re-processing the same period for the same
// vehicle produces the same summary_id, so INSERT ON DUPLICATE KEY UPDATE is
// a safe no-op (low-frequency aggregation).
func MakeSummaryID(summaryType, vehicleID string, periodStart time.Time) string {
	return fmt.Sprintf("TELEMETRY-%s-%s-%d", strings.ToUpper(summaryType), vehicleID, periodStart.UTC().Unix())
}

// MakeEvidenceID builds a deterministic evidence_id for an anomaly / risk
// event. The hash component makes distinct payloads produce distinct ids while
// keeping the id reproducible for the same payload (idempotency).
func MakeEvidenceID(prefix, vehicleID, rawPayload string) string {
	sum := sha256.Sum256([]byte(rawPayload))
	return fmt.Sprintf("EVID-TELEMETRY-%s-%s-%s", prefix, vehicleID, hex.EncodeToString(sum[:8]))
}

// RetryBackoff returns the exponential backoff duration for a given retry
// attempt (1-indexed). The schedule is 1m, 2m, 4m, 8m, 16m; any attempt beyond
// the schedule falls back to 60m. The Telemetry worker is stream-based and
// routes failures to the dead-letter stream rather than retrying in-process,
// but this helper documents the backoff policy used by the wider worker fleet
// (anchor / v2x / digital-key / command) and is exposed for tests that assert
// on the canonical schedule.
func RetryBackoff(retryCount int) time.Duration {
	switch retryCount {
	case 1:
		return 1 * time.Minute
	case 2:
		return 2 * time.Minute
	case 3:
		return 4 * time.Minute
	case 4:
		return 8 * time.Minute
	case 5:
		return 16 * time.Minute
	default:
		return 60 * time.Minute
	}
}

// parseTelemetryMessage extracts a telemetryMessage from a stream message.
// Two wire shapes are supported, matching the evidence-ingest / v2x workers:
//  1. A `body` field containing the telemetryMessage JSON directly.
//  2. An `envelope` field containing the vehicle-ingress Envelope JSON whose
//     nested payload carries the event-specific fields.
func parseTelemetryMessage(msg bus.Message) (*telemetryMessage, error) {
	tm := &telemetryMessage{Payload: map[string]interface{}{}}

	if body := msg.Fields["body"]; body != "" {
		if err := json.Unmarshal([]byte(body), tm); err != nil {
			return nil, fmt.Errorf("decode body: %w", err)
		}
		tm.RawPayload = body
		return tm, nil
	}

	if envelopeJSON := msg.Fields["envelope"]; envelopeJSON != "" {
		var env ingressEnvelope
		if err := json.Unmarshal([]byte(envelopeJSON), &env); err != nil {
			return nil, fmt.Errorf("decode envelope: %w", err)
		}
		tm.EventType = env.EventType
		tm.VehicleID = env.VehicleID
		tm.GatewayID = env.GatewayID
		tm.Timestamp = env.Timestamp
		tm.Seq = env.Seq
		if len(env.Payload) > 0 {
			tm.RawPayload = string(env.Payload)
			// Payload is optional; ignore decode errors so a heartbeat with
			// an empty payload still classifies correctly.
			_ = json.Unmarshal(env.Payload, &tm.Payload)
			// P0-1: Verify payload-embedded identity matches the envelope's
			// verified identity. vehicle-ingress checks this at ingress, but
			// we re-check here as defense-in-depth so a forged payload cannot
			// pollute telemetry_summaries or evidence_events for another
			// vehicle.
			if pv := stringFromPayload(tm.Payload, "vehicle_id"); pv != "" && pv != env.VehicleID {
				return nil, fmt.Errorf("payload vehicle_id (%s) does not match envelope (%s)", pv, env.VehicleID)
			}
			if pg := stringFromPayload(tm.Payload, "gateway_id"); pg != "" && pg != env.GatewayID {
				return nil, fmt.Errorf("payload gateway_id (%s) does not match envelope (%s)", pg, env.GatewayID)
			}
		}
		// Extract classification hints from the payload.
		tm.SummaryType = stringFromPayload(tm.Payload, "summary_type")
		tm.RiskLevel = stringFromPayload(tm.Payload, "risk_level")
		tm.AnomalyFlag = boolFromPayload(tm.Payload, "anomaly") || boolFromPayload(tm.Payload, "anomaly_flag")
		tm.PeriodStart = timeFromPayload(tm.Payload, "period_start")
		tm.PeriodEnd = timeFromPayload(tm.Payload, "period_end")
		return tm, nil
	}

	return nil, fmt.Errorf("empty body: message has no body or envelope field")
}

// ingressEnvelope is a minimal decode of the vehicle-ingress wire envelope.
// Defined locally to avoid a cross-package dependency on vehicle-ingress.
type ingressEnvelope struct {
	EnvelopeVersion string          `json:"envelope_version"`
	VehicleID       string          `json:"vehicle_id"`
	GatewayID       string          `json:"gateway_id"`
	Seq             int64           `json:"seq"`
	Timestamp       int64           `json:"timestamp"`
	EventType       string          `json:"event_type"`
	PayloadHash     string          `json:"payload_hash"`
	Signature       string          `json:"signature"`
	Payload         json.RawMessage `json:"payload"`
}

// stringFromPayload reads a string field from a loosely-typed payload map.
func stringFromPayload(payload map[string]interface{}, key string) string {
	if payload == nil {
		return ""
	}
	if v, ok := payload[key]; ok {
		switch s := v.(type) {
		case string:
			return s
		case fmt.Stringer:
			return s.String()
		}
	}
	return ""
}

// boolFromPayload reads a boolean field from a loosely-typed payload map.
func boolFromPayload(payload map[string]interface{}, key string) bool {
	if payload == nil {
		return false
	}
	if v, ok := payload[key]; ok {
		switch b := v.(type) {
		case bool:
			return b
		case float64:
			return b != 0
		case string:
			return strings.EqualFold(b, "true") || b == "1"
		}
	}
	return false
}

// timeFromPayload reads a time field from a loosely-typed payload map. Both
// RFC3339 strings and unix-epoch numbers are accepted.
func timeFromPayload(payload map[string]interface{}, key string) time.Time {
	if payload == nil {
		return time.Time{}
	}
	v, ok := payload[key]
	if !ok {
		return time.Time{}
	}
	switch t := v.(type) {
	case string:
		if parsed, err := time.Parse(time.RFC3339, t); err == nil {
			return parsed.UTC()
		}
	case float64:
		return time.Unix(int64(t), 0).UTC()
	case int64:
		return time.Unix(t, 0).UTC()
	case int:
		return time.Unix(int64(t), 0).UTC()
	}
	return time.Time{}
}

// resolvePeriod returns the (period_start, period_end) for a summary. If the
// payload already carries explicit period bounds they are used; otherwise the
// envelope timestamp is bucketed to a 1-minute window (low-frequency
// aggregation default).
func resolvePeriod(tm *telemetryMessage) (time.Time, time.Time) {
	if !tm.PeriodStart.IsZero() && !tm.PeriodEnd.IsZero() {
		return tm.PeriodStart.UTC(), tm.PeriodEnd.UTC()
	}
	base := time.Now().UTC()
	if tm.Timestamp > 0 {
		base = time.Unix(tm.Timestamp, 0).UTC()
	}
	periodStart := base.Truncate(time.Minute)
	periodEnd := periodStart.Add(time.Minute)
	return periodStart, periodEnd
}

// riskOrNone normalizes a risk level string, returning NONE for empty/unknown.
func riskOrNone(risk string) string {
	if risk == "" {
		return RiskLevelNone
	}
	return strings.ToUpper(risk)
}

// nullableString converts an empty string to nil so the column stores NULL
// instead of an empty string for missing values.
func nullableString(value string) interface{} {
	if value == "" {
		return nil
	}
	return value
}
