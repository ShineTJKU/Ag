//go:build integration

// AUD-12: Telemetry real Redis Stream + MySQL integration test.
//
// Gated behind the `integration` build tag. REQUIRES real Redis at
// $AEGIS_TEST_REDIS_URL (default "redis://127.0.0.1:6379/0") AND real MySQL at
// $AEGIS_TEST_MYSQL_DSN (default "root:root@tcp(127.0.0.1:3306)/aegisdrive_test").
//
// Run via:
//	AEGIS_TEST_REDIS_URL="redis://..." AEGIS_TEST_MYSQL_DSN="..." \
//	  go test -tags=integration -run TestAUD12 ./internal/telemetry/
//
// AUD-12 status: PARTIAL. Source-level audit tests (worker_audit_test.go) pass
// without infrastructure. This file is the real Redis+MySQL test plan. As of
// 2026-07-03 no live Redis/MySQL was available, so AUD-12 remains PARTIAL.

package telemetry

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/bus"
)

// testRedisURL reads AEGIS_TEST_REDIS_URL. Returns the default
// "redis://127.0.0.1:6379/0" if unset. Returns "" if explicitly empty so the
// caller can skip tests when no real Redis is available.
func testRedisURL(t *testing.T) string {
	t.Helper()
	if v, ok := os.LookupEnv("AEGIS_TEST_REDIS_URL"); ok {
		if v == "" {
			return ""
		}
		return v
	}
	return "redis://127.0.0.1:6379/0"
}

// testDSN reads AEGIS_TEST_MYSQL_DSN. Returns the default DSN if unset.
// Returns "" if explicitly empty so the caller can skip tests when no real
// MySQL is available.
func testDSN(t *testing.T) string {
	t.Helper()
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		if v == "" {
			return ""
		}
		return v
	}
	return "root:root@tcp(127.0.0.1:3306)/aegisdrive_test"
}

// openTestDB opens the MySQL connection used by the test, pings it with a 2s
// timeout, and registers cleanup with t.Cleanup. Fails the test on any error.
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := testDSN(t)
	if dsn == "" {
		t.Fatal("AEGIS_TEST_MYSQL_DSN explicitly empty; cannot open DB")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		t.Fatalf("MySQL unreachable at %s: %v", dsn, err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db
}

// openTestBus constructs a bus.RedisStreamsBus against the provided URL and
// registers Close() cleanup. Fails the test on any constructor error.
func openTestBus(t *testing.T, redisURL string) bus.MessageBus {
	t.Helper()
	b, err := bus.NewRedisStreamsBus(redisURL)
	if err != nil {
		t.Fatalf("bus.NewRedisStreamsBus(%q): %v", redisURL, err)
	}
	t.Cleanup(func() {
		_ = b.Close()
	})
	return b
}

// ensureTelemetrySchema creates the minimal subset of tables the Telemetry
// worker touches (matching the REAL column names used in worker.go) and
// truncates them so each test starts from a clean state.
//
// Tables (from worker.go source audit):
//   - vehicle_gateway_bindings — verifyBindingActiveQuery JOIN target
//   - vehicles                 — verifyBindingActiveQuery JOIN target
//   - gateways                 — verifyBindingActiveQuery JOIN + processHeartbeat UPDATE
//   - telemetry_summaries      — processSummary/Anomaly/RiskEvent INSERT +
//     cleanupExpiredSummaries DELETE
//   - evidence_events          — insertEvidence INSERT
//
// IMPORTANT: worker.go uses `telemetry_summaries` (NOT `telemetry_events`) and
// `created_at < DATE_SUB(NOW(), INTERVAL ? DAY)` for retention (NOT
// `expires_at`). The schema below matches the real queries in worker.go.
func ensureTelemetrySchema(t *testing.T, db *sql.DB) {
	t.Helper()
	ctx := context.Background()
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS vehicle_gateway_bindings (
			binding_id VARCHAR(64) PRIMARY KEY,
			vehicle_id VARCHAR(64) NOT NULL,
			gateway_id VARCHAR(64) NOT NULL,
			status VARCHAR(32) NOT NULL,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS vehicles (
			vehicle_id VARCHAR(64) PRIMARY KEY,
			status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS gateways (
			gateway_id VARCHAR(64) PRIMARY KEY,
			status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
			last_seen_at DATETIME NULL,
			online_status VARCHAR(32) NOT NULL DEFAULT 'OFFLINE',
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS telemetry_summaries (
			summary_id VARCHAR(128) PRIMARY KEY,
			vehicle_id VARCHAR(64) NOT NULL,
			gateway_id VARCHAR(64) NOT NULL,
			summary_type VARCHAR(64) NOT NULL,
			period_start DATETIME NULL,
			period_end DATETIME NULL,
			data JSON NULL,
			anomaly_flag TINYINT NOT NULL DEFAULT 0,
			risk_level VARCHAR(32) NOT NULL DEFAULT 'NONE',
			evidence_id VARCHAR(128) NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS evidence_events (
			evidence_id VARCHAR(128) PRIMARY KEY,
			event_id VARCHAR(128) NULL,
			event_type VARCHAR(64) NULL,
			entity_type VARCHAR(32) NULL,
			entity_id VARCHAR(64) NULL,
			vehicle_id VARCHAR(64) NULL,
			gateway_id VARCHAR(64) NULL,
			previous_hash VARCHAR(128) NULL,
			current_hash VARCHAR(128) NULL,
			data JSON NULL,
			timestamp DATETIME NULL,
			seq BIGINT NOT NULL DEFAULT 0,
			subject_id VARCHAR(64) NULL,
			risk_level VARCHAR(32) NULL,
			actor VARCHAR(64) NULL,
			anchor_status VARCHAR(32) NOT NULL DEFAULT 'UPLOADED',
			batch_id VARCHAR(64) NULL,
			batching_at DATETIME NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	for _, s := range stmts {
		if _, err := db.ExecContext(ctx, s); err != nil {
			t.Fatalf("create schema: %v\nsql: %s", err, s)
		}
	}
	for _, tbl := range []string{"telemetry_summaries", "evidence_events", "vehicle_gateway_bindings", "vehicles", "gateways"} {
		if _, err := db.ExecContext(ctx, fmt.Sprintf("TRUNCATE TABLE %s", tbl)); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
}

// newTestWorker builds a Worker wired to the test bus + DB with a short block
// timeout so ProcessBatch returns quickly when the stream is empty.
// RetentionDays=1 so retention tests can use rows 2 days old.
func newTestWorker(t *testing.T, db *sql.DB, busInstance bus.MessageBus, workerID string) *Worker {
	t.Helper()
	cfg := TelemetryConfig{
		Stream:                 "vehicle.telemetry.raw.aud12",
		Group:                  "telemetry-worker-aud12",
		Consumer:               workerID,
		DeadLetterStream:       "vehicle.telemetry.dead_letter.aud12",
		BatchSize:              16,
		BlockTimeout:           200 * time.Millisecond,
		HeartbeatDedupWindow:   30 * time.Second,
		RetentionDays:          1,
		RetentionSweepInterval: 1 * time.Hour,
	}
	return NewWorker(cfg, busInstance, db, workerID, log.New(os.Stderr, "[aud12-telemetry] ", log.LstdFlags|log.Lmicroseconds))
}

// publishTelemetryBody publishes a telemetry message whose `body` field is the
// JSON-marshaled telemetryMessage. parseTelemetryMessage (worker.go) reads the
// `body` field and unmarshals it directly, then sets tm.RawPayload = body so
// MakeEvidenceID derives a deterministic hash from the same body bytes.
//
// Type-asserts to *bus.RedisStreamsBus because the MessageBus interface does
// not expose Publish (only the concrete Redis implementation does).
func publishTelemetryBody(t *testing.T, b bus.MessageBus, stream string, tm telemetryMessage) string {
	t.Helper()
	body, err := json.Marshal(tm)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	rsb, ok := b.(*bus.RedisStreamsBus)
	if !ok {
		t.Fatalf("publish requires *bus.RedisStreamsBus, got %T", b)
	}
	id, err := rsb.Publish(context.Background(), stream, map[string]string{"body": string(body)})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	return id
}

// countRows returns the integer COUNT(*) for the given query.
func countRows(t *testing.T, db *sql.DB, query string, args ...interface{}) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count query: %v\nsql: %s args=%v", err, query, args)
	}
	return n
}

// TestAUD12_RevokedBindingRejected verifies that a telemetry message bound to
// a REVOKED vehicle_gateway_bindings row is rejected — no telemetry_summaries
// row and no evidence_events row are written. The message is routed to the
// dead-letter stream and ACKed from the source stream (per ProcessBatch).
//
// worker.go verifyBindingActive rejects any binding whose status != "ACTIVE"
// (exact match). The test inserts a REVOKED binding with both vehicle and
// gateway ACTIVE, so the ONLY reason for rejection is the binding status —
// matching the P1-3 defense-in-depth check.
func TestAUD12_RevokedBindingRejected(t *testing.T) {
	redisURL := testRedisURL(t)
	dsn := testDSN(t)
	if redisURL == "" || dsn == "" {
		t.Skip("AUD-12: skipping — AEGIS_TEST_REDIS_URL or AEGIS_TEST_MYSQL_DSN explicitly empty")
	}
	db := openTestDB(t)
	busInstance := openTestBus(t, redisURL)
	ensureTelemetrySchema(t, db)
	w := newTestWorker(t, db, busInstance, "aud12-revoked")

	ctx := context.Background()
	// REVOKED binding. Vehicle + gateway are ACTIVE so the only rejection
	// reason is binding_status='REVOKED' (verifyBindingActive returns
	// "binding_status=REVOKED ... (expected ACTIVE)").
	if _, err := db.ExecContext(ctx, `
INSERT INTO vehicle_gateway_bindings (binding_id, vehicle_id, gateway_id, status, updated_at)
VALUES ('bnd-aud12-revoked', 'veh-aud12-1', 'gw-aud12-1', 'REVOKED', NOW())
`); err != nil {
		t.Fatalf("insert binding: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO vehicles (vehicle_id, status) VALUES ('veh-aud12-1', 'ACTIVE')`); err != nil {
		t.Fatalf("insert vehicle: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO gateways (gateway_id, status) VALUES ('gw-aud12-1', 'ACTIVE')`); err != nil {
		t.Fatalf("insert gateway: %v", err)
	}

	// Publish an ANOMALY message. Without the binding check this WOULD
	// produce both a telemetry_summaries row and an evidence_events row —
	// so the zero-count assertion proves the binding check blocked BOTH.
	tm := telemetryMessage{
		EventType:   "TELEMETRY_BATCH",
		VehicleID:   "veh-aud12-1",
		GatewayID:   "gw-aud12-1",
		Timestamp:   time.Now().Unix(),
		Seq:         1,
		SummaryType: "ANOMALY",
		AnomalyFlag: true,
		Payload:     map[string]interface{}{"speed": 120.5, "summary_type": "ANOMALY"},
	}
	publishTelemetryBody(t, busInstance, w.cfg.Stream, tm)

	if err := busInstance.EnsureGroup(ctx, w.cfg.Stream, w.cfg.Group); err != nil {
		t.Fatalf("EnsureGroup: %v", err)
	}
	// ProcessBatch consumes one batch and ACKs every message regardless of
	// process outcome (failed messages are dead-lettered then ACKed).
	if err := w.ProcessBatch(ctx); err != nil {
		t.Fatalf("ProcessBatch: %v", err)
	}

	summaryCount := countRows(t, db, `SELECT COUNT(*) FROM telemetry_summaries WHERE vehicle_id = ?`, "veh-aud12-1")
	if summaryCount != 0 {
		t.Errorf("REVOKED binding should produce 0 telemetry_summaries rows; got %d", summaryCount)
	}
	evidenceCount := countRows(t, db, `SELECT COUNT(*) FROM evidence_events WHERE entity_id = ?`, "veh-aud12-1")
	if evidenceCount != 0 {
		t.Errorf("REVOKED binding should produce 0 evidence_events rows; got %d", evidenceCount)
	}
	t.Logf("AUD-12 revoked binding: summary_count=%d evidence_count=%d (both expected 0)",
		summaryCount, evidenceCount)
}

// TestAUD12_HeartbeatDedup verifies the heartbeat dedup behavior.
//
// worker.go processHeartbeat:
//  1. NEVER writes a telemetry_summaries row — heartbeats only UPDATE
//     gateways.last_seen_at (pure liveness signal, per the worker doc).
//  2. Skips the UPDATE if the gateway's last_seen_at was set within
//     HeartbeatDedupWindow (30s default) — read from DB so it works across
//     worker instances.
//
// So 5 identical heartbeats (same timestamp) produce:
//   - 0 telemetry_summaries rows (heartbeats never write summaries)
//   - 1 gateways.last_seen_at UPDATE (messages 2–5 are dedup-suppressed)
//
// The assertion is summary_count == 0. This matches the "0 if the worker
// fully suppresses dedup heartbeats" branch in the test plan — the actual
// reason is that heartbeats NEVER write summaries, dedup or not. The dedup
// mechanism acts on the gateways UPDATE, not on a summary insert.
func TestAUD12_HeartbeatDedup(t *testing.T) {
	redisURL := testRedisURL(t)
	dsn := testDSN(t)
	if redisURL == "" || dsn == "" {
		t.Skip("AUD-12: skipping — AEGIS_TEST_REDIS_URL or AEGIS_TEST_MYSQL_DSN explicitly empty")
	}
	db := openTestDB(t)
	busInstance := openTestBus(t, redisURL)
	ensureTelemetrySchema(t, db)
	w := newTestWorker(t, db, busInstance, "aud12-heartbeat")

	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `
INSERT INTO vehicle_gateway_bindings (binding_id, vehicle_id, gateway_id, status, updated_at)
VALUES ('bnd-aud12-heartbeat', 'veh-aud12-2', 'gw-aud12-2', 'ACTIVE', NOW())
`); err != nil {
		t.Fatalf("insert binding: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO vehicles (vehicle_id, status) VALUES ('veh-aud12-2', 'ACTIVE')`); err != nil {
		t.Fatalf("insert vehicle: %v", err)
	}
	// last_seen_at starts NULL so the first heartbeat's dedup check finds
	// lastSeen.Valid == false and proceeds with the UPDATE.
	if _, err := db.ExecContext(ctx, `INSERT INTO gateways (gateway_id, status, last_seen_at) VALUES ('gw-aud12-2', 'ACTIVE', NULL)`); err != nil {
		t.Fatalf("insert gateway: %v", err)
	}

	// Publish the SAME heartbeat 5 times. Same Timestamp → same `seen` →
	// after the first UPDATE, messages 2–5 read last_seen_at = seen and
	// seen.Sub(lastSeen.Time) == 0 < HeartbeatDedupWindow → skip UPDATE.
	ts := time.Now().Unix()
	for i := 0; i < 5; i++ {
		tm := telemetryMessage{
			EventType: "GATEWAY_HEARTBEAT",
			VehicleID: "veh-aud12-2",
			GatewayID: "gw-aud12-2",
			Timestamp: ts,
			Seq:       int64(i),
			Payload:   map[string]interface{}{},
		}
		publishTelemetryBody(t, busInstance, w.cfg.Stream, tm)
	}

	if err := busInstance.EnsureGroup(ctx, w.cfg.Stream, w.cfg.Group); err != nil {
		t.Fatalf("EnsureGroup: %v", err)
	}
	// BatchSize=16 → all 5 consumed in one ProcessBatch call.
	if err := w.ProcessBatch(ctx); err != nil {
		t.Fatalf("ProcessBatch: %v", err)
	}

	summaryCount := countRows(t, db, `SELECT COUNT(*) FROM telemetry_summaries WHERE vehicle_id = ?`, "veh-aud12-2")
	if summaryCount != 0 {
		t.Errorf("heartbeats should produce 0 telemetry_summaries rows; got %d", summaryCount)
	}

	// Verify the first heartbeat DID set last_seen_at — proves the
	// heartbeats were processed at all (and dedup only suppressed the
	// redundant UPDATEs, not the first one).
	var lastSeen sql.NullTime
	if err := db.QueryRowContext(ctx, `SELECT last_seen_at FROM gateways WHERE gateway_id = ?`, "gw-aud12-2").Scan(&lastSeen); err != nil {
		t.Fatalf("select last_seen_at: %v", err)
	}
	if !lastSeen.Valid {
		t.Error("gateways.last_seen_at should be set by the first heartbeat; got NULL")
	}
	t.Logf("AUD-12 heartbeat dedup: 5 messages published, summary_count=%d (expected 0 — heartbeats never write summaries), last_seen_at=%v",
		summaryCount, lastSeen.Time.Format(time.RFC3339))
}

// TestAUD12_RetentionCleanupPreservesEvidenceLinkedRows verifies that
// cleanupExpiredSummaries deletes expired telemetry_summaries rows
// (created_at older than RetentionDays) but PRESERVES rows linked to
// evidence_events via evidence_id IS NOT NULL.
//
// The real query in worker.go (cleanupExpiredSummariesQuery):
//
//	DELETE FROM telemetry_summaries
//	WHERE created_at < DATE_SUB(NOW(), INTERVAL ? DAY)
//	  AND evidence_id IS NULL
//
// NOTE: worker.go uses `created_at` + `RetentionDays` (NOT `expires_at`). The
// aspirational test plan mentioned `expires_at = NOW() - INTERVAL 1 HOUR` but
// the actual code uses `created_at < NOW() - INTERVAL RetentionDays DAY`. This
// test matches the REAL behavior: RetentionDays=1, rows with
// created_at = NOW() - INTERVAL 2 DAY are expired.
func TestAUD12_RetentionCleanupPreservesEvidenceLinkedRows(t *testing.T) {
	redisURL := testRedisURL(t)
	dsn := testDSN(t)
	if redisURL == "" || dsn == "" {
		t.Skip("AUD-12: skipping — AEGIS_TEST_REDIS_URL or AEGIS_TEST_MYSQL_DSN explicitly empty")
	}
	db := openTestDB(t)
	busInstance := openTestBus(t, redisURL)
	ensureTelemetrySchema(t, db)
	// newTestWorker sets RetentionDays=1.
	w := newTestWorker(t, db, busInstance, "aud12-retention")

	ctx := context.Background()

	// Three expired telemetry_summaries rows for veh-aud12-3:
	//   A: evidence_id=NULL  → should be DELETED
	//   B: evidence_id='ev-aud12-linked' → should be PRESERVED
	//   C: evidence_id=NULL  → should be DELETED
	if _, err := db.ExecContext(ctx, `
INSERT INTO telemetry_summaries
  (summary_id, vehicle_id, gateway_id, summary_type, period_start, period_end,
   data, anomaly_flag, risk_level, evidence_id, created_at)
VALUES
  ('sm-aud12-A', 'veh-aud12-3', 'gw-aud12-3', 'SUMMARY', NULL, NULL, NULL, 0, 'NONE',   NULL,              DATE_SUB(NOW(), INTERVAL 2 DAY)),
  ('sm-aud12-B', 'veh-aud12-3', 'gw-aud12-3', 'ANOMALY', NULL, NULL, NULL, 1, 'MEDIUM', 'ev-aud12-linked', DATE_SUB(NOW(), INTERVAL 2 DAY)),
  ('sm-aud12-C', 'veh-aud12-3', 'gw-aud12-3', 'SUMMARY', NULL, NULL, NULL, 0, 'NONE',   NULL,              DATE_SUB(NOW(), INTERVAL 2 DAY))
`); err != nil {
		t.Fatalf("insert summaries: %v", err)
	}

	// Matching evidence_events row for the linked summary — proves the
	// evidence trail remains intact after retention cleanup.
	if _, err := db.ExecContext(ctx, `
INSERT INTO evidence_events
  (evidence_id, event_id, event_type, entity_type, entity_id, vehicle_id,
   gateway_id, current_hash, data, timestamp, seq, risk_level, actor,
   anchor_status, created_at)
VALUES ('ev-aud12-linked', 'evt-aud12-linked', 'telemetry.anomaly', 'vehicle',
        'veh-aud12-3', 'veh-aud12-3', 'gw-aud12-3', 'hash-aud12', '{}', NOW(),
        1, 'MEDIUM', 'aud12-retention', 'UPLOADED', DATE_SUB(NOW(), INTERVAL 2 DAY))
`); err != nil {
		t.Fatalf("insert evidence: %v", err)
	}

	pre := countRows(t, db, `SELECT COUNT(*) FROM telemetry_summaries WHERE vehicle_id = ?`, "veh-aud12-3")
	if pre != 3 {
		t.Fatalf("pre-cleanup count = %d, want 3", pre)
	}

	// Trigger retention cleanup directly (same-package access to the
	// unexported method).
	if err := w.cleanupExpiredSummaries(ctx); err != nil {
		t.Fatalf("cleanupExpiredSummaries: %v", err)
	}

	post := countRows(t, db, `SELECT COUNT(*) FROM telemetry_summaries WHERE vehicle_id = ?`, "veh-aud12-3")
	if post != 1 {
		t.Errorf("post-cleanup count = %d, want 1 (only evidence-linked row B should remain)", post)
	}

	// Verify WHICH row survived — must be row B (evidence-linked).
	var survivingID, survivingEvidenceID string
	if err := db.QueryRowContext(ctx, `
SELECT summary_id, COALESCE(evidence_id, '') FROM telemetry_summaries WHERE vehicle_id = ?
`, "veh-aud12-3").Scan(&survivingID, &survivingEvidenceID); err != nil {
		t.Fatalf("select survivor: %v", err)
	}
	if survivingID != "sm-aud12-B" {
		t.Errorf("surviving row = %s, want sm-aud12-B (evidence-linked)", survivingID)
	}
	if survivingEvidenceID != "ev-aud12-linked" {
		t.Errorf("surviving evidence_id = %s, want ev-aud12-linked", survivingEvidenceID)
	}

	t.Logf("AUD-12 retention: pre=%d post=%d; row A (evidence_id=NULL) DELETED, row C (evidence_id=NULL) DELETED, row B (evidence_id=%s) PRESERVED",
		pre, post, survivingEvidenceID)
}

// TestAUD12_RedisRedeliveryNoDuplicateEvidence verifies that re-processing the
// SAME anomaly message (simulating Redis redelivery — e.g. the worker crashed
// before XACK) does NOT produce a duplicate evidence_events row.
//
// Idempotency in worker.go comes from TWO places:
//  1. MakeEvidenceID is deterministic — same RawPayload → same evidence_id.
//  2. insertEvidence uses `INSERT INTO evidence_events ... ON DUPLICATE KEY
//     UPDATE evidence_id = evidence_id` — a no-op when the evidence_id
//     already exists.
//
// Additionally, telemetry_summaries INSERT uses `ON DUPLICATE KEY UPDATE` on
// summary_id (the PRIMARY KEY), and MakeSummaryID is deterministic for the
// same (summaryType, vehicleID, periodStart). So the redelivered message is a
// safe no-op on BOTH tables.
//
// The test asserts evidence_events count for veh-aud12-4 remains 1 after a
// second ProcessMessage call with the same payload.
func TestAUD12_RedisRedeliveryNoDuplicateEvidence(t *testing.T) {
	redisURL := testRedisURL(t)
	dsn := testDSN(t)
	if redisURL == "" || dsn == "" {
		t.Skip("AUD-12: skipping — AEGIS_TEST_REDIS_URL or AEGIS_TEST_MYSQL_DSN explicitly empty")
	}
	db := openTestDB(t)
	busInstance := openTestBus(t, redisURL)
	ensureTelemetrySchema(t, db)
	w := newTestWorker(t, db, busInstance, "aud12-redelivery")

	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `
INSERT INTO vehicle_gateway_bindings (binding_id, vehicle_id, gateway_id, status, updated_at)
VALUES ('bnd-aud12-redelivery', 'veh-aud12-4', 'gw-aud12-4', 'ACTIVE', NOW())
`); err != nil {
		t.Fatalf("insert binding: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO vehicles (vehicle_id, status) VALUES ('veh-aud12-4', 'ACTIVE')`); err != nil {
		t.Fatalf("insert vehicle: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO gateways (gateway_id, status) VALUES ('gw-aud12-4', 'ACTIVE')`); err != nil {
		t.Fatalf("insert gateway: %v", err)
	}

	// ANOMALY message — produces both a telemetry_summaries row and an
	// evidence_events row. The `body` field is the JSON-marshaled
	// telemetryMessage; parseTelemetryMessage sets tm.RawPayload = body, so
	// MakeEvidenceID hashes the SAME body bytes on both deliveries → same
	// evidence_id → second insert is a no-op.
	tm := telemetryMessage{
		EventType:   "TELEMETRY_BATCH",
		VehicleID:   "veh-aud12-4",
		GatewayID:   "gw-aud12-4",
		Timestamp:   time.Now().Unix(),
		Seq:         1,
		SummaryType: "ANOMALY",
		AnomalyFlag: true,
		Payload:     map[string]interface{}{"speed": 130.0, "summary_type": "ANOMALY"},
	}

	// --- First delivery (normal processing) ---
	publishTelemetryBody(t, busInstance, w.cfg.Stream, tm)
	if err := busInstance.EnsureGroup(ctx, w.cfg.Stream, w.cfg.Group); err != nil {
		t.Fatalf("EnsureGroup: %v", err)
	}
	if err := w.ProcessBatch(ctx); err != nil {
		t.Fatalf("ProcessBatch (1st delivery): %v", err)
	}

	firstCount := countRows(t, db, `SELECT COUNT(*) FROM evidence_events WHERE entity_id = ?`, "veh-aud12-4")
	if firstCount != 1 {
		t.Fatalf("after 1st delivery: evidence_events count = %d, want 1", firstCount)
	}

	// --- Second delivery (simulated Redis redelivery) ---
	// Re-publish the SAME message. Redis assigns a new stream ID, but the
	// body content is byte-identical (json.Marshal is deterministic for
	// map[string]interface{} — keys are sorted). Because the first message
	// was ACKed, the consumer group treats this as a fresh delivery and
	// the worker processes it again. Idempotency is at the DB layer.
	publishTelemetryBody(t, busInstance, w.cfg.Stream, tm)
	if err := w.ProcessBatch(ctx); err != nil {
		t.Fatalf("ProcessBatch (2nd delivery): %v", err)
	}

	secondCount := countRows(t, db, `SELECT COUNT(*) FROM evidence_events WHERE entity_id = ?`, "veh-aud12-4")
	if secondCount != 1 {
		t.Errorf("after 2nd delivery (redelivery): evidence_events count = %d, want 1 (idempotent via ON DUPLICATE KEY UPDATE + deterministic MakeEvidenceID)", secondCount)
	}

	// telemetry_summaries should also be 1 (deterministic summary_id +
	// ON DUPLICATE KEY UPDATE).
	summaryCount := countRows(t, db, `SELECT COUNT(*) FROM telemetry_summaries WHERE vehicle_id = ?`, "veh-aud12-4")
	if summaryCount != 1 {
		t.Errorf("telemetry_summaries count after redelivery = %d, want 1 (idempotent via deterministic summary_id)", summaryCount)
	}

	t.Logf("AUD-12 redelivery: evidence_events 1st=%d 2nd=%d (idempotent — ON DUPLICATE KEY UPDATE on evidence_id); telemetry_summaries=%d (idempotent — ON DUPLICATE KEY UPDATE on summary_id)",
		firstCount, secondCount, summaryCount)
}
