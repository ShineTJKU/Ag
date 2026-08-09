package evidence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"aegisdrive/cloud-workers-go/internal/bus"
	"aegisdrive/cloud-workers-go/internal/config"
)

// IngestConfig configures the raw-evidence ingest worker.
type IngestConfig struct {
	Stream           string
	Group            string
	Consumer         string
	DeadLetterStream string
	BatchSize        int
	BlockTimeout     time.Duration
}

// NewIngestConfig builds an IngestConfig from the application Config.
// It lives in the evidence package (rather than as a method on config.Config)
// to avoid an import cycle between config and evidence.
func NewIngestConfig(cfg config.Config) IngestConfig {
	return IngestConfig{
		Stream:           cfg.EvidenceStream,
		Group:            cfg.EvidenceGroup,
		Consumer:         cfg.EvidenceConsumer,
		DeadLetterStream: cfg.EvidenceDeadLetterStream,
		BatchSize:        cfg.BatchSize,
		BlockTimeout:     cfg.BlockTimeout,
	}
}

// IngestWorker consumes raw evidence messages from the vehicle.evidence.raw
// Redis Stream, normalizes them, deduplicates them, and persists them to the
// evidence_events table with anchor_status = 'UPLOADED' so the existing
// evidence-worker batching loop can pick them up.
//
// State machine for ingested events:
//
//	RAW_MESSAGE → NORMALIZING → VALIDATING → DEDUP_CHECK → INSERTING → INGESTED
//	    ↓               ↓             ↓              ↓
//	  FAILED          FAILED     DUPLICATE_SKIPPED   FAILED
//
// FAILED messages are forwarded to the dead-letter stream and then ACKed from
// the source stream so they are not redelivered. DUPLICATE_SKIPPED messages
// are ACKed without insertion (the in-memory dedup cache short-circuits them).
type IngestWorker struct {
	cfg        IngestConfig
	bus        bus.MessageBus
	db         *sql.DB
	workerID   string
	dedupCache *dedupCache
	log        *log.Logger
	// insertFn persists a NormalizedEvent. It defaults to InsertNormalizedEvent
	// and is overridden in tests to avoid requiring a live database.
	insertFn func(ctx context.Context, db *sql.DB, ev *NormalizedEvent) error
	// insertWithDedupFn persists a NormalizedEvent and returns isDuplicate.
	// It is used by ProcessMessage for explicit DUPLICATE logging. When nil,
	// ProcessMessage falls back to insertFn.
	insertWithDedupFn func(ctx context.Context, db *sql.DB, ev *NormalizedEvent) (bool, error)
}

// NewIngestWorker creates an IngestWorker wired to the given bus and database.
func NewIngestWorker(cfg IngestConfig, messageBus bus.MessageBus, db *sql.DB, workerID string, logger *log.Logger) *IngestWorker {
	if logger == nil {
		logger = log.Default()
	}
	return &IngestWorker{
		cfg:               cfg,
		bus:               messageBus,
		db:                db,
		workerID:          workerID,
		dedupCache:        newDedupCache(10 * time.Minute),
		log:               logger,
		insertFn:          InsertNormalizedEvent,
		insertWithDedupFn: InsertNormalizedEventWithDedup,
	}
}

// Run is the main worker loop. It ensures the consumer group exists, then
// repeatedly consumes and processes batches until the context is cancelled.
// The consume call blocks for BlockTimeout, which naturally paces the loop.
func (w *IngestWorker) Run(ctx context.Context) error {
	if err := w.bus.EnsureGroup(ctx, w.cfg.Stream, w.cfg.Group); err != nil {
		return fmt.Errorf("ensure consumer group: %w", err)
	}
	w.log.Printf("evidence-ingest-worker starting worker_id=%s stream=%s group=%s consumer=%s dead_letter=%s",
		w.workerID, w.cfg.Stream, w.cfg.Group, w.cfg.Consumer, w.cfg.DeadLetterStream)
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := w.ProcessBatch(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			w.log.Printf("evidence-ingest-worker batch_error=%v", err)
		}
	}
}

// ProcessBatch consumes a batch of messages and processes each one. A message
// that fails processing is routed to the dead-letter stream; every message is
// ACKed from the source stream regardless of outcome (matching the ota-worker
// pattern) so failed messages are not redelivered indefinitely.
func (w *IngestWorker) ProcessBatch(ctx context.Context) error {
	messages, err := w.bus.Consume(ctx, w.cfg.Stream, w.cfg.Group, w.cfg.Consumer, w.cfg.BatchSize, w.cfg.BlockTimeout)
	if err != nil {
		return err
	}
	for _, msg := range messages {
		if err := w.ProcessMessage(ctx, msg); err != nil {
			w.log.Printf("evidence-ingest-worker message_id=%s stream_id=%s rejected=%v",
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

// ProcessMessage drives a single raw-evidence message through the
// normalize → validate → dedup → insert pipeline.
//
// It returns an error when the message should be routed to the dead-letter
// stream. Returning nil means the message may be ACKed; this includes the
// duplicate-skip case, which is a successful no-op rather than a failure.
func (w *IngestWorker) ProcessMessage(ctx context.Context, msg bus.Message) error {
	// RAW_MESSAGE → NORMALIZING
	raw, err := parseRawEvidence(msg)
	if err != nil {
		return fmt.Errorf("normalizing: %w", err)
	}
	normalized, err := NormalizeRawEvidence(raw)
	if err != nil {
		return fmt.Errorf("normalizing: %w", err)
	}

	// VALIDATING
	if err := raw.ValidateSignatureWithGateway(ctx, w.db); err != nil {
		return fmt.Errorf("validating: %w", err)
	}

	// DEDUP_CHECK
	if w.dedupCache.seen(raw.DedupKey()) {
		w.log.Printf("evidence-ingest-worker duplicate_skipped stream_id=%s dedup_key=%s",
			msg.ID, raw.DedupKey())
		return nil
	}

	// INSERTING — use dedup-aware insert for explicit DUPLICATE logging.
	if w.insertWithDedupFn != nil {
		isDuplicate, err := w.insertWithDedupFn(ctx, w.db, normalized)
		if err != nil {
			return fmt.Errorf("inserting: %w", err)
		}
		if isDuplicate {
			w.log.Printf("evidence-ingest-worker DUPLICATE stream_id=%s evidence_id=%s vehicle_id=%s event_hash=%s",
				msg.ID, normalized.EvidenceID, normalized.VehicleID, normalized.CurrentHash)
			return nil
		}
	} else {
		if err := w.insertFn(ctx, w.db, normalized); err != nil {
			return fmt.Errorf("inserting: %w", err)
		}
	}

	w.log.Printf("evidence-ingest-worker ingested stream_id=%s evidence_id=%s event_type=%s vehicle_id=%s",
		msg.ID, normalized.EvidenceID, normalized.EventType, normalized.VehicleID)
	return nil
}

// parseRawEvidence extracts a RawEvidence value from a stream message.
//
// Two wire shapes are supported:
//  1. A `body` field containing the RawEvidence JSON directly (used by tests
//     and direct publishers).
//  2. An `envelope` field containing the vehicle-ingress Envelope JSON, whose
//     payload carries the event-specific fields. Envelope-level identity
//     fields overlay the payload-derived values when the payload omits them.
//
// An empty message (neither field present) yields an error so the caller can
// route it to the dead-letter stream.
func parseRawEvidence(msg bus.Message) (RawEvidence, error) {
	var raw RawEvidence

	if body := msg.Fields["body"]; body != "" {
		if err := json.Unmarshal([]byte(body), &raw); err != nil {
			return raw, fmt.Errorf("decode body: %w", err)
		}
		return raw, nil
	}

	if envelopeJSON := msg.Fields["envelope"]; envelopeJSON != "" {
		var env ingressEnvelope
		if err := json.Unmarshal([]byte(envelopeJSON), &env); err != nil {
			return raw, fmt.Errorf("decode envelope: %w", err)
		}
		if len(env.Payload) > 0 {
			if err := json.Unmarshal(env.Payload, &raw); err != nil {
				return raw, fmt.Errorf("decode envelope payload: %w", err)
			}
		}
		if raw.VehicleID == "" {
			raw.VehicleID = env.VehicleID
		}
		if raw.GatewayID == "" {
			raw.GatewayID = env.GatewayID
		}
		if raw.EventType == "" {
			raw.EventType = env.EventType
		}
		if raw.Timestamp == 0 {
			raw.Timestamp = env.Timestamp
		}
		if raw.SequenceNumber == 0 {
			raw.SequenceNumber = env.Seq
		}
		if raw.PayloadHash == "" {
			raw.PayloadHash = env.PayloadHash
		}
		if raw.Signature == "" {
			raw.Signature = env.Signature
		}
		if raw.Payload == "" {
			raw.Payload = string(env.Payload)
		}
		return raw, nil
	}

	return raw, fmt.Errorf("empty body: message has no body or envelope field")
}

// ingressEnvelope is a minimal decode of the vehicle-ingress wire envelope.
// It is defined locally to avoid a cross-package dependency on the ota or
// vehicle-ingress modules.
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

// dedupCache is a simple TTL-based deduplication cache. It is not a true LRU:
// entries expire lazily on access and a bounded sweep keeps the map from
// growing without bound.
type dedupCache struct {
	mu    sync.Mutex
	items map[string]time.Time
	ttl   time.Duration
}

func newDedupCache(ttl time.Duration) *dedupCache {
	return &dedupCache{
		items: make(map[string]time.Time),
		ttl:   ttl,
	}
}

// seen reports whether key has been recorded within the TTL window. A new (or
// expired) key is recorded and seen returns false; a live key returns true.
func (c *dedupCache) seen(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	if at, ok := c.items[key]; ok && now.Sub(at) < c.ttl {
		return true
	}
	c.items[key] = now
	// Bound memory: periodically purge expired entries once the map grows.
	if len(c.items) > 4096 {
		for k, at := range c.items {
			if now.Sub(at) >= c.ttl {
				delete(c.items, k)
			}
		}
	}
	return false
}
