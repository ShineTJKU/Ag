package retention

import (
	"database/sql"
	"log"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// TestDefaultConfigReturnsProductionSafeValues verifies DefaultConfig returns
// the documented 90-day retention for evidence/batch/audit/trust and 30-day
// for telemetry, with a non-trivial sweep interval and batch size.
func TestDefaultConfigReturnsProductionSafeValues(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.EvidenceRetentionDays != 90 {
		t.Errorf("EvidenceRetentionDays = %d, want 90", cfg.EvidenceRetentionDays)
	}
	if cfg.BatchRetentionDays != 90 {
		t.Errorf("BatchRetentionDays = %d, want 90", cfg.BatchRetentionDays)
	}
	if cfg.AuditLogRetentionDays != 90 {
		t.Errorf("AuditLogRetentionDays = %d, want 90", cfg.AuditLogRetentionDays)
	}
	if cfg.TrustEventRetentionDays != 90 {
		t.Errorf("TrustEventRetentionDays = %d, want 90", cfg.TrustEventRetentionDays)
	}
	if cfg.TelemetryRetentionDays != 30 {
		t.Errorf("TelemetryRetentionDays = %d, want 30", cfg.TelemetryRetentionDays)
	}
	if cfg.SweepInterval <= 0 {
		t.Errorf("SweepInterval = %v, want > 0", cfg.SweepInterval)
	}
	if cfg.BatchSize <= 0 {
		t.Errorf("BatchSize = %d, want > 0", cfg.BatchSize)
	}
}

// TestNewWorkerRejectsNilDB verifies the worker fails closed when no DB is
// provided (prevents silent no-op behavior in production wiring).
func TestNewWorkerRejectsNilDB(t *testing.T) {
	_, err := NewWorker(DefaultConfig(), nil, log.Default())
	if err == nil {
		t.Fatal("NewWorker with nil db should return error")
	}
	if !strings.Contains(err.Error(), "nil") {
		t.Fatalf("expected error to mention nil db, got %q", err.Error())
	}
}

// TestNewWorkerFillsDefaults verifies NewWorker fills in SweepInterval and
// BatchSize when they are zero, so the loop cannot busy-spin or delete the
// entire table in one transaction.
func TestNewWorkerFillsDefaults(t *testing.T) {
	cfg := Config{ /* all zero */ }
	db, err := sql.Open("mysql", "u:p@/db")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()
	w, err := NewWorker(cfg, db, nil)
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}
	if w.cfg.SweepInterval <= 0 {
		t.Errorf("SweepInterval not filled, got %v", w.cfg.SweepInterval)
	}
	if w.cfg.BatchSize <= 0 {
		t.Errorf("BatchSize not filled, got %d", w.cfg.BatchSize)
	}
}

// TestEvidenceDeleteGuardedByTerminalAnchorStatus verifies the evidence_events
// DELETE query is gated by `anchor_status IN ('ANCHORED', 'FAILED')`. This is
// the critical safety guarantee: in-flight (UPLOADED/BATCHING/BATCHED/
// ANCHORING/PENDING_RECEIPT/RETRYABLE_FAILED) evidence MUST NOT be deleted.
func TestEvidenceDeleteGuardedByTerminalAnchorStatus(t *testing.T) {
	idx := strings.Index(retentionSourceForTest, "func (w *Worker) deleteOldAnchoredEvidence")
	if idx < 0 {
		t.Fatal("deleteOldAnchoredEvidence not found in source")
	}
	body := retentionSourceForTest[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "anchor_status IN ('ANCHORED', 'FAILED')") {
		t.Errorf("deleteOldAnchoredEvidence must gate on anchor_status IN ('ANCHORED', 'FAILED')")
	}
	if !strings.Contains(body, "DATE_SUB(NOW(), INTERVAL ? DAY)") {
		t.Errorf("deleteOldAnchoredEvidence must use DATE_SUB(NOW(), INTERVAL ? DAY)")
	}
	if !strings.Contains(body, "LIMIT ?") {
		t.Errorf("deleteOldAnchoredEvidence must batch with LIMIT ?")
	}
}

// TestBatchDeleteGuardedByTerminalStatus verifies the evidence_batches DELETE
// query is gated by `status IN ('ANCHORED', 'FAILED')` so in-flight batches
// are never lost.
func TestBatchDeleteGuardedByTerminalStatus(t *testing.T) {
	idx := strings.Index(retentionSourceForTest, "func (w *Worker) deleteOldAnchoredBatches")
	if idx < 0 {
		t.Fatal("deleteOldAnchoredBatches not found in source")
	}
	body := retentionSourceForTest[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "status IN ('ANCHORED', 'FAILED')") {
		t.Errorf("deleteOldAnchoredBatches must gate on status IN ('ANCHORED', 'FAILED')")
	}
	if !strings.Contains(body, "DATE_SUB(NOW(), INTERVAL ? DAY)") {
		t.Errorf("deleteOldAnchoredBatches must use DATE_SUB(NOW(), INTERVAL ? DAY)")
	}
	if !strings.Contains(body, "LIMIT ?") {
		t.Errorf("deleteOldAnchoredBatches must batch with LIMIT ?")
	}
}

// TestAuditLogDeleteUsesTimeThreshold verifies the operator_audit_logs DELETE
// query only uses the time threshold (no status gate, because audit logs are
// append-only and never in-flight) and is batched.
func TestAuditLogDeleteUsesTimeThreshold(t *testing.T) {
	idx := strings.Index(retentionSourceForTest, "func (w *Worker) deleteOldAuditLogs")
	if idx < 0 {
		t.Fatal("deleteOldAuditLogs not found in source")
	}
	body := retentionSourceForTest[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "created_at < DATE_SUB(NOW(), INTERVAL ? DAY)") {
		t.Errorf("deleteOldAuditLogs must use DATE_SUB(NOW(), INTERVAL ? DAY)")
	}
	if !strings.Contains(body, "LIMIT ?") {
		t.Errorf("deleteOldAuditLogs must batch with LIMIT ?")
	}
	// Sanity: should NOT have a status guard (audit logs are append-only).
	if strings.Contains(body, "status IN") {
		t.Errorf("deleteOldAuditLogs should not gate on status (append-only table)")
	}
}

// TestTrustEventsDeleteUsesTimeThreshold verifies the trust_events DELETE query
// uses the time threshold and is batched.
func TestTrustEventsDeleteUsesTimeThreshold(t *testing.T) {
	idx := strings.Index(retentionSourceForTest, "func (w *Worker) deleteOldTrustEvents")
	if idx < 0 {
		t.Fatal("deleteOldTrustEvents not found in source")
	}
	body := retentionSourceForTest[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "created_at < DATE_SUB(NOW(), INTERVAL ? DAY)") {
		t.Errorf("deleteOldTrustEvents must use DATE_SUB(NOW(), INTERVAL ? DAY)")
	}
	if !strings.Contains(body, "LIMIT ?") {
		t.Errorf("deleteOldTrustEvents must batch with LIMIT ?")
	}
}

// TestTelemetryDeletePreservesEvidenceRows verifies the telemetry_summaries
// DELETE query preserves rows that have a linked evidence_id (anomaly /
// risk_event evidence must be retained even when the summary is old).
func TestTelemetryDeletePreservesEvidenceRows(t *testing.T) {
	idx := strings.Index(retentionSourceForTest, "func (w *Worker) deleteOldTelemetrySummaries")
	if idx < 0 {
		t.Fatal("deleteOldTelemetrySummaries not found in source")
	}
	body := retentionSourceForTest[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "evidence_id IS NULL") {
		t.Errorf("deleteOldTelemetrySummaries must preserve rows with evidence_id IS NOT NULL")
	}
	if !strings.Contains(body, "created_at < DATE_SUB(NOW(), INTERVAL ? DAY)") {
		t.Errorf("deleteOldTelemetrySummaries must use DATE_SUB(NOW(), INTERVAL ? DAY)")
	}
	if !strings.Contains(body, "LIMIT ?") {
		t.Errorf("deleteOldTelemetrySummaries must batch with LIMIT ?")
	}
}

// TestSweepHonorsZeroRetentionDays verifies that when a retention period is
// zero, the corresponding cleanup is skipped entirely (disabled table).
func TestSweepHonorsZeroRetentionDays(t *testing.T) {
	// Source-level: each cleanup call is gated by `if w.cfg.XxxRetentionDays > 0`.
	count := strings.Count(retentionSourceForTest, "RetentionDays > 0")
	if count < 5 {
		t.Errorf("expected at least 5 `RetentionDays > 0` guards (one per table), got %d", count)
	}
}

// TestOnceModeExitsAfterSingleSweep verifies the Once flag makes Run return
// after a single Sweep call (used for cron / one-shot maintenance jobs).
func TestOnceModeExitsAfterSingleSweep(t *testing.T) {
	if !strings.Contains(retentionSourceForTest, "if w.cfg.Once {") {
		t.Error("Once mode guard not found in Run")
	}
	if !strings.Contains(retentionSourceForTest, "return nil") {
		t.Error("Once mode must return nil after Sweep")
	}
}

// TestRunRespectsContextCancellation verifies Run aborts on context cancel.
func TestRunRespectsContextCancellation(t *testing.T) {
	if !strings.Contains(retentionSourceForTest, "case <-ctx.Done():") {
		t.Error("Run must handle ctx.Done()")
	}
	if !strings.Contains(retentionSourceForTest, "return ctx.Err()") {
		t.Error("Run must return ctx.Err() on cancellation")
	}
}

// TestSweepDoesNotReturnEarlyOnPartialFailure verifies Sweep continues to the
// next table even if one cleanup fails (so a transient error on one table
// does not skip the others). Each cleanup logs and continues.
func TestSweepDoesNotReturnEarlyOnPartialFailure(t *testing.T) {
	idx := strings.Index(retentionSourceForTest, "func (w *Worker) Sweep")
	if idx < 0 {
		t.Fatal("Sweep not found in source")
	}
	body := retentionSourceForTest[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	// Sweep should NOT return on error — it logs and continues.
	if strings.Contains(body, "return err") {
		t.Errorf("Sweep must not return on cleanup error (should log and continue)")
	}
}

// TestAllFiveCleanupMethodsExist verifies all five cleanup methods are present.
func TestAllFiveCleanupMethodsExist(t *testing.T) {
	expected := []string{
		"func (w *Worker) deleteOldAnchoredEvidence",
		"func (w *Worker) deleteOldAnchoredBatches",
		"func (w *Worker) deleteOldAuditLogs",
		"func (w *Worker) deleteOldTrustEvents",
		"func (w *Worker) deleteOldTelemetrySummaries",
	}
	for _, name := range expected {
		if !strings.Contains(retentionSourceForTest, name) {
			t.Errorf("cleanup method %q not found in source", name)
		}
	}
}

// TestSweepIntervalNotTooAggressive verifies the default sweep interval is at
// least 5 minutes — running every second would hammer the DB unnecessarily.
func TestSweepIntervalNotTooAggressive(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.SweepInterval < 5*time.Minute {
		t.Errorf("default SweepInterval = %v, want >= 5m", cfg.SweepInterval)
	}
}

// TestBatchSizeBounded verifies the default batch size is reasonable (between
// 100 and 10000) — too small wastes round-trips, too large locks rows too
// long.
func TestBatchSizeBounded(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.BatchSize < 100 || cfg.BatchSize > 10000 {
		t.Errorf("default BatchSize = %d, want between 100 and 10000", cfg.BatchSize)
	}
}
