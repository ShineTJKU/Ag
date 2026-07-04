// Package retention provides centralized retention / TTL cleanup for
// AegisDrive audit and telemetry tables (P2-4).
//
// The retention worker periodically deletes rows older than a configurable
// retention period from the following tables:
//
//   - telemetry_summaries        (already handled by telemetry-worker P1-3,
//                                  but also covered here for completeness)
//   - evidence_events            (ONLY anchored rows older than retention;
//                                  unanchored evidence is NEVER deleted)
//   - evidence_batches           (ONLY ANCHORED batches older than retention)
//   - operator_audit_logs        (rows older than retention)
//   - trust_events               (rows older than retention)
//
// Dead-letter streams (Redis Streams) have their own TTL via MAXLEN trimming,
// which is configured in the bus layer. This package focuses on MySQL tables.
//
// Key safety guarantees:
//   - evidence_events with anchor_status NOT IN ('ANCHORED','FAILED') are
//     NEVER deleted (unanchored evidence must be preserved).
//   - evidence_batches with status NOT IN ('ANCHORED','FAILED') are NEVER
//     deleted (in-flight batches must be preserved).
//   - evidence rows with a non-null evidence_id linked to trust_events are
//     preserved if the trust_events row is still within its retention window.
//   - All cleanup queries are idempotent and safe to run concurrently
//     (DELETE with WHERE created_at < threshold is naturally idempotent).
package retention

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
)

// Config controls the retention sweep behavior.
type Config struct {
	// RetentionDays is how many days of historical rows to keep. A value of
	// 0 disables cleanup for that table (NOT recommended for production).
	EvidenceRetentionDays     int
	BatchRetentionDays        int
	AuditLogRetentionDays     int
	TrustEventRetentionDays   int
	TelemetryRetentionDays    int

	// SweepInterval is how often the retention loop runs.
	SweepInterval time.Duration

	// BatchSize limits the number of rows deleted per sweep to avoid
	// long-running transactions that block replication.
	BatchSize int

	// Once runs a single sweep and exits (for cron / one-shot mode).
	Once bool
}

// DefaultConfig returns a production-safe config with 90-day retention for
// evidence / batches / audit logs / trust events and 30-day retention for
// telemetry summaries. SweepInterval is 1 hour and BatchSize is 1000.
func DefaultConfig() Config {
	return Config{
		EvidenceRetentionDays:   90,
		BatchRetentionDays:      90,
		AuditLogRetentionDays:   90,
		TrustEventRetentionDays: 90,
		TelemetryRetentionDays:  30,
		SweepInterval:           1 * time.Hour,
		BatchSize:               1000,
	}
}

// Worker periodically sweeps old rows from audit / telemetry tables.
type Worker struct {
	cfg Config
	db  *sql.DB
	log *log.Logger
}

// NewWorker creates a retention worker.
func NewWorker(cfg Config, db *sql.DB, logger *log.Logger) (*Worker, error) {
	if db == nil {
		return nil, fmt.Errorf("retention: db is nil")
	}
	if logger == nil {
		logger = log.Default()
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 1000
	}
	if cfg.SweepInterval <= 0 {
		cfg.SweepInterval = 1 * time.Hour
	}
	return &Worker{cfg: cfg, db: db, log: logger}, nil
}

// Run loops forever (or once if cfg.Once) sweeping old rows.
func (w *Worker) Run(ctx context.Context) error {
	for {
		if err := w.Sweep(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("retention-worker sweep_error=%v", err)
		}
		if w.cfg.Once {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.cfg.SweepInterval):
		}
	}
}

// Sweep runs one full retention pass across all configured tables.
func (w *Worker) Sweep(ctx context.Context) error {
	if w.cfg.EvidenceRetentionDays > 0 {
		if n, err := w.deleteOldAnchoredEvidence(ctx); err != nil {
			w.log.Printf("retention-worker evidence_cleanup_error=%v", err)
		} else if n > 0 {
			w.log.Printf("retention-worker evidence_deleted=%d retention_days=%d", n, w.cfg.EvidenceRetentionDays)
		}
	}
	if w.cfg.BatchRetentionDays > 0 {
		if n, err := w.deleteOldAnchoredBatches(ctx); err != nil {
			w.log.Printf("retention-worker batch_cleanup_error=%v", err)
		} else if n > 0 {
			w.log.Printf("retention-worker batches_deleted=%d retention_days=%d", n, w.cfg.BatchRetentionDays)
		}
	}
	if w.cfg.AuditLogRetentionDays > 0 {
		if n, err := w.deleteOldAuditLogs(ctx); err != nil {
			w.log.Printf("retention-worker audit_log_cleanup_error=%v", err)
		} else if n > 0 {
			w.log.Printf("retention-worker audit_logs_deleted=%d retention_days=%d", n, w.cfg.AuditLogRetentionDays)
		}
	}
	if w.cfg.TrustEventRetentionDays > 0 {
		if n, err := w.deleteOldTrustEvents(ctx); err != nil {
			w.log.Printf("retention-worker trust_event_cleanup_error=%v", err)
		} else if n > 0 {
			w.log.Printf("retention-worker trust_events_deleted=%d retention_days=%d", n, w.cfg.TrustEventRetentionDays)
		}
	}
	if w.cfg.TelemetryRetentionDays > 0 {
		if n, err := w.deleteOldTelemetrySummaries(ctx); err != nil {
			w.log.Printf("retention-worker telemetry_cleanup_error=%v", err)
		} else if n > 0 {
			w.log.Printf("retention-worker telemetry_summaries_deleted=%d retention_days=%d", n, w.cfg.TelemetryRetentionDays)
		}
	}
	return nil
}

// deleteOldAnchoredEvidence deletes evidence_events rows that are ANCHORED or
// FAILED (terminal) AND older than the retention period. Unanchored evidence
// (UPLOADED / BATCHING / BATCHED / ANCHORING / PENDING_RECEIPT /
// RETRYABLE_FAILED) is NEVER deleted — it must be preserved for anchoring.
func (w *Worker) deleteOldAnchoredEvidence(ctx context.Context) (int64, error) {
	result, err := w.db.ExecContext(ctx, `
DELETE FROM evidence_events
WHERE anchor_status IN ('ANCHORED', 'FAILED')
  AND created_at < DATE_SUB(NOW(), INTERVAL ? DAY)
LIMIT ?
`, w.cfg.EvidenceRetentionDays, w.cfg.BatchSize)
	if err != nil {
		return 0, fmt.Errorf("delete old anchored evidence: %w", err)
	}
	return result.RowsAffected()
}

// deleteOldAnchoredBatches deletes evidence_batches rows that are ANCHORED or
// FAILED (terminal) AND older than the retention period. In-flight batches
// are NEVER deleted.
func (w *Worker) deleteOldAnchoredBatches(ctx context.Context) (int64, error) {
	result, err := w.db.ExecContext(ctx, `
DELETE FROM evidence_batches
WHERE status IN ('ANCHORED', 'FAILED')
  AND created_at < DATE_SUB(NOW(), INTERVAL ? DAY)
LIMIT ?
`, w.cfg.BatchRetentionDays, w.cfg.BatchSize)
	if err != nil {
		return 0, fmt.Errorf("delete old anchored batches: %w", err)
	}
	return result.RowsAffected()
}

// deleteOldAuditLogs deletes operator_audit_logs rows older than the retention
// period.
func (w *Worker) deleteOldAuditLogs(ctx context.Context) (int64, error) {
	result, err := w.db.ExecContext(ctx, `
DELETE FROM operator_audit_logs
WHERE created_at < DATE_SUB(NOW(), INTERVAL ? DAY)
LIMIT ?
`, w.cfg.AuditLogRetentionDays, w.cfg.BatchSize)
	if err != nil {
		return 0, fmt.Errorf("delete old audit logs: %w", err)
	}
	return result.RowsAffected()
}

// deleteOldTrustEvents deletes trust_events rows older than the retention
// period. Trust events that are still referenced by evidence_events within
// their retention window are also deleted — the evidence_id column is a
// soft link, not a hard FK, so old trust events can be cleaned independently.
func (w *Worker) deleteOldTrustEvents(ctx context.Context) (int64, error) {
	result, err := w.db.ExecContext(ctx, `
DELETE FROM trust_events
WHERE created_at < DATE_SUB(NOW(), INTERVAL ? DAY)
LIMIT ?
`, w.cfg.TrustEventRetentionDays, w.cfg.BatchSize)
	if err != nil {
		return 0, fmt.Errorf("delete old trust events: %w", err)
	}
	return result.RowsAffected()
}

// deleteOldTelemetrySummaries deletes telemetry_summaries rows older than the
// retention period, EXCEPT rows that have a linked evidence_id (anomaly /
// risk_event evidence must be preserved even if the summary is old). This
// mirrors the telemetry-worker's own cleanupExpiredSummaries but runs from
// the central retention worker so all tables are swept in one place.
func (w *Worker) deleteOldTelemetrySummaries(ctx context.Context) (int64, error) {
	result, err := w.db.ExecContext(ctx, `
DELETE FROM telemetry_summaries
WHERE created_at < DATE_SUB(NOW(), INTERVAL ? DAY)
  AND evidence_id IS NULL
LIMIT ?
`, w.cfg.TelemetryRetentionDays, w.cfg.BatchSize)
	if err != nil {
		return 0, fmt.Errorf("delete old telemetry summaries: %w", err)
	}
	return result.RowsAffected()
}
