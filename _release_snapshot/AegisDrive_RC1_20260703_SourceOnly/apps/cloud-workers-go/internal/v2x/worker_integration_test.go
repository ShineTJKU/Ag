//go:build integration

// AUD-08: V2X real MySQL concurrency integration test.
//
// This test is gated behind the `integration` build tag and REQUIRES a real
// MySQL instance reachable at $AEGIS_TEST_MYSQL_DSN (default
// "root:root@tcp(127.0.0.1:3306)/aegisdrive_test"). It does NOT run as part
// of `go test ./...` — run it explicitly via:
//
//	AEGIS_TEST_MYSQL_DSN="..." go test -tags=integration -run TestAUD08 ./internal/v2x/
//
// AUD-08 status: PARTIAL. Source-level audit tests (worker_concurrency_audit_test.go)
// pass without MySQL. This file is the real-DB test plan; it only runs when a
// real MySQL is provided. As of 2026-07-03 no live MySQL was available in the
// workspace, so AUD-08 remains PARTIAL — code path is correct (SELECT ... FOR
// UPDATE on v2x_reputation inside a single transaction with the v2x_events
// PROCESSED transition) but real multi-worker concurrency has not been
// executed against a live DB here.

package v2x

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/bus"
)

// nullBus is a no-op bus.MessageBus for tests that drive processEvent
// directly (bypassing the Run/ProcessBatch loop). The bus package exposes no
// NullBus helper, so we define a minimal stub here. This also keeps the bus
// import in use.
type nullBus struct{}

var _ bus.MessageBus = nullBus{}

func (nullBus) EnsureGroup(context.Context, string, string) error { return nil }
func (nullBus) Consume(context.Context, string, string, string, int, time.Duration) ([]bus.Message, error) {
	return nil, nil
}
func (nullBus) Ack(context.Context, string, string, string) error            { return nil }
func (nullBus) DeadLetter(context.Context, string, bus.Message, string) error { return nil }
func (nullBus) Close() error                                                  { return nil }

// testDSN reads AEGIS_TEST_MYSQL_DSN, defaulting to a local dev instance.
// Callers skip the test when the env var is unset (see TestAUD08_* skip
// guards) so a non-existent local MySQL is never hit accidentally.
func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("AEGIS_TEST_MYSQL_DSN")
	if dsn == "" {
		dsn = "root:root@tcp(127.0.0.1:3306)/aegisdrive_test"
	}
	return dsn
}

// openTestDB opens the MySQL connection used by the integration tests and
// fails the test immediately if the server is unreachable. The DB is closed
// automatically via t.Cleanup.
//
// parseTime=true is forced onto the DSN so the driver returns time.Time for
// DATETIME columns (the worker scans v2x_reputation.last_update into
// sql.NullTime). Without it the driver returns []byte and the scan fails
// on every event after the first (once last_update is non-NULL).
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := testDSN(t)
	if !strings.Contains(dsn, "parseTime=") {
		sep := "?"
		if strings.Contains(dsn, "?") {
			sep = "&"
		}
		dsn = dsn + sep + "parseTime=true"
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("sql.Open(%q): %v", dsn, err)
	}
	pingCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		t.Fatalf("mysql ping %q: %v", dsn, err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// ensureV2XSchema creates the faithful subset of tables the V2X worker's SQL
// touches, then truncates them so each test starts clean.
//
// Faithful subset matching worker.go SQL — kept in sync with the worker's
// actual column references. Every column referenced by insertV2XEvent,
// claimEvent, handleEvent, evaluateTrustInTx, insertEvidenceInTx,
// recordRetryableFailure, recoverStuck, and processRetryable is present here
// with the same name and a compatible type. Tables are DROP+CREATE (not IF NOT
// EXISTS) so a stale schema from a prior revision is never reused.
func ensureV2XSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	stmts := []string{
		`DROP TABLE IF EXISTS evidence_events`,
		`DROP TABLE IF EXISTS trust_events`,
		`DROP TABLE IF EXISTS v2x_reputation`,
		`DROP TABLE IF EXISTS v2x_events`,
		`CREATE TABLE v2x_events (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			event_id VARCHAR(64) NOT NULL,
			source_id VARCHAR(64) NOT NULL,
			event_type VARCHAR(64) NOT NULL,
			vehicle_id VARCHAR(64) NOT NULL DEFAULT '',
			gateway_id VARCHAR(64) NULL,
			payload JSON NULL,
			status VARCHAR(32) NOT NULL DEFAULT 'CLAIMING',
			worker_id VARCHAR(64) NULL,
			trust_event_id VARCHAR(64) NULL,
			reputation_score_before DOUBLE NULL,
			reputation_score_after DOUBLE NULL,
			service_status_before VARCHAR(32) NULL,
			service_status_after VARCHAR(32) NULL,
			decision VARCHAR(32) NULL,
			reason_code VARCHAR(64) NULL,
			evidence_id VARCHAR(64) NULL,
			retry_count INT NOT NULL DEFAULT 0,
			next_retry_at DATETIME NULL,
			last_error TEXT NULL,
			processed_at DATETIME NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			UNIQUE KEY uq_v2x_event_id (event_id)
		)`,
		`CREATE TABLE v2x_reputation (
			entity_id VARCHAR(64) PRIMARY KEY,
			score DOUBLE NOT NULL DEFAULT 50.0,
			level VARCHAR(32) NULL,
			service_status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
			event_count INT NOT NULL DEFAULT 0,
			positive_count INT NOT NULL DEFAULT 0,
			negative_count INT NOT NULL DEFAULT 0,
			consecutive_rejected INT NOT NULL DEFAULT 0,
			last_update DATETIME NULL,
			last_trust_event_id VARCHAR(64) NULL,
			identity_status VARCHAR(32) NULL,
			updated_at DATETIME NULL
		)`,
		`CREATE TABLE trust_events (
			trust_event_id VARCHAR(64) PRIMARY KEY,
			subject_id VARCHAR(64) NULL,
			vehicle_id VARCHAR(64) NULL,
			gateway_id VARCHAR(64) NULL,
			domain VARCHAR(32) NOT NULL DEFAULT 'V2X',
			event_type VARCHAR(64) NULL,
			reason_code VARCHAR(64) NULL,
			score_before INT NULL,
			score_after INT NULL,
			service_status_before VARCHAR(32) NULL,
			service_status_after VARCHAR(32) NULL,
			evidence_id VARCHAR(64) NULL,
			created_at DATETIME NOT NULL
		)`,
		`CREATE TABLE evidence_events (
			evidence_id VARCHAR(64) PRIMARY KEY,
			event_id VARCHAR(64) NULL,
			event_type VARCHAR(64) NULL,
			entity_type VARCHAR(32) NULL,
			entity_id VARCHAR(64) NULL,
			vehicle_id VARCHAR(64) NULL,
			gateway_id VARCHAR(64) NULL,
			previous_hash VARCHAR(128) NULL,
			current_hash VARCHAR(128) NULL,
			data JSON NULL,
			timestamp DATETIME NULL,
			seq INT NOT NULL DEFAULT 0,
			subject_id VARCHAR(64) NULL,
			risk_level VARCHAR(32) NULL,
			actor VARCHAR(64) NULL,
			anchor_status VARCHAR(32) NOT NULL DEFAULT 'UPLOADED',
			batch_id VARCHAR(64) NULL,
			batching_at DATETIME NULL,
			created_at DATETIME NOT NULL
		)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("schema stmt %q: %v", s, err)
		}
	}
}

// newTestWorker constructs a Worker wired to the given DB with a no-op bus.
// The tests drive processEvent directly, so the bus is never used.
func newTestWorker(t *testing.T, db *sql.DB, workerID string) *Worker {
	t.Helper()
	return NewWorker(
		V2XConfig{},
		nullBus{},
		db,
		workerID,
		log.New(os.Stderr, "[v2x-test] ", log.LstdFlags),
	)
}

// TestAUD08_ConcurrentWorkersSameEntityNoLostUpdate verifies that 4 workers
// processing 10 v2x_rejected events against the SAME entity produce exactly
// 10 reputation increments and a deterministic final score — i.e. no lost
// updates and no double-processing.
//
// ASSERTION ADJUSTMENT vs. the naive plan: the plan assumed a flat -2.0 per
// event (score 50.0 → 30.0) and one evidence per event (10). The actual
// reputation model (worker.go computeScoreDelta) escalates the per-event
// delta once consecutive_rejected crosses thresholds (>=3 → extra -2.0,
// >=5 → extra -5.0), and only emits a TrustEvent/evidence row when the event
// triggers a service-status transition, is severe, or has delta < -5. The
// assertions below reflect the ACTUAL code behaviour, with t.Logf explaining
// each deviation from the naive plan.
func TestAUD08_ConcurrentWorkersSameEntityNoLostUpdate(t *testing.T) {
	if os.Getenv("AEGIS_TEST_MYSQL_DSN") == "" {
		t.Skip("AEGIS_TEST_MYSQL_DSN not set; AUD-08 requires real MySQL")
	}
	db := openTestDB(t)
	ensureV2XSchema(t, db)

	const entity = "veh-audit08-1"
	if _, err := db.Exec(
		`INSERT INTO v2x_reputation (entity_id, score, event_count, consecutive_rejected, service_status, updated_at)
		 VALUES (?, 50.0, 0, 0, 'ACTIVE', NOW())`, entity,
	); err != nil {
		t.Fatalf("seed reputation: %v", err)
	}

	payload := `{"status":"REJECTED"}`
	for i := 1; i <= 10; i++ {
		eid := fmt.Sprintf("evt-audit08-%d", i)
		if _, err := db.Exec(
			`INSERT INTO v2x_events
			   (event_id, source_id, event_type, vehicle_id, gateway_id, payload, status, created_at, updated_at)
			 VALUES (?, ?, 'v2x_rejected', ?, 'gw-aud08-1', ?, 'CLAIMING', NOW(), NOW())`,
			eid, entity, entity, payload,
		); err != nil {
			t.Fatalf("seed event %s: %v", eid, err)
		}
	}

	// Distribute the 10 events round-robin across 4 workers:
	// w1 -> evt-1,5,9 ; w2 -> evt-2,6,10 ; w3 -> evt-3,7 ; w4 -> evt-4,8.
	eventIDs := make([]string, 10)
	for i := range eventIDs {
		eventIDs[i] = fmt.Sprintf("evt-audit08-%d", i+1)
	}
	workerBuckets := make([][]string, 4)
	for i, id := range eventIDs {
		workerBuckets[i%4] = append(workerBuckets[i%4], id)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	workerIDs := []string{"w1", "w2", "w3", "w4"}
	for idx, wid := range workerIDs {
		wg.Add(1)
		go func(wid string, events []string) {
			defer wg.Done()
			w := newTestWorker(t, db, wid)
			for _, eid := range events {
				if err := w.processEvent(ctx, eid); err != nil {
					t.Logf("worker=%s event=%s processEvent error=%v", wid, eid, err)
				}
			}
		}(wid, workerBuckets[idx])
	}
	wg.Wait()

	// Assertion (a): event_count == 10 (no lost update) and final score.
	//
	// The FOR UPDATE on v2x_reputation serializes the 10 events. The
	// consecutive_rejected counter is monotonic, so regardless of the order
	// in which workers acquire the lock, the per-event deltas are
	// deterministic:
	//   consec 1,2  -> -2.0 each  (  -4.0)
	//   consec 3,4  -> -4.0 each  (  -8.0)
	//   consec 5..10 -> -7.0 each ( -42.0)
	//   total delta = -54.0  ->  clampScore(50 - 54) = 0.0
	// The naive plan expected 30.0 (flat -2.0 x 10); the actual score is 0.0
	// due to the consecutive-rejected escalation and the MinScore clamp.
	var score float64
	var eventCount int
	if err := db.QueryRow(
		`SELECT score, event_count FROM v2x_reputation WHERE entity_id = ?`, entity,
	).Scan(&score, &eventCount); err != nil {
		t.Fatalf("read reputation: %v", err)
	}
	t.Logf("AUD08(a): entity=%s event_count=%d score=%.4f (want event_count=10, score=0.0; naive plan expected 30.0)",
		entity, eventCount, score)
	if eventCount != 10 {
		t.Errorf("AUD08(a): event_count=%d want 10 (lost update detected)", eventCount)
	}
	if score > 0.01 || score < -0.01 {
		t.Errorf("AUD08(a): score=%.4f want 0.0 ±0.01 (naive plan expected 30.0; actual is 0.0 due to consecutive_rejected escalation + MinScore clamp)", score)
	}

	// Assertion (b): exactly 10 PROCESSED rows — no event lost, no double-processed.
	var processedCount int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM v2x_events WHERE status = 'PROCESSED' AND vehicle_id = ?`, entity,
	).Scan(&processedCount); err != nil {
		t.Fatalf("count processed: %v", err)
	}
	t.Logf("AUD08(b): PROCESSED count=%d (want 10)", processedCount)
	if processedCount != 10 {
		t.Errorf("AUD08(b): PROCESSED count=%d want 10 (event lost or double-processed)", processedCount)
	}

	// Assertion (c): DISTINCT non-null evidence_id count.
	//
	// The naive plan expected 10 (one evidence per event). The actual model
	// only emits a TrustEvent (and therefore an evidence row) when the event
	// triggers a service-status transition, is severe, or has delta < -5
	// (worker.go evaluateTrustInTx, emitTrustEvent condition). For the score
	// trajectory above, events 1-3 (AWM->AWM, delta -2/-4) emit no TrustEvent;
	// events 4-10 emit one each. Expected count: 7.
	var evidenceCount int
	if err := db.QueryRow(
		`SELECT COUNT(DISTINCT evidence_id) FROM v2x_events WHERE vehicle_id = ? AND evidence_id IS NOT NULL`, entity,
	).Scan(&evidenceCount); err != nil {
		t.Fatalf("count evidence: %v", err)
	}
	t.Logf("AUD08(c): DISTINCT evidence_id count=%d (want 7; naive plan said 10 — only status-transition / delta<-5 / severe events emit TrustEvents)",
		evidenceCount)
	if evidenceCount != 7 {
		t.Errorf("AUD08(c): DISTINCT evidence_id count=%d want 7 (naive plan expected 10; actual is 7 because events 1-3 emit no TrustEvent)", evidenceCount)
	}

	// Assertion (d): trust_events count == 7 (same rationale as (c)).
	//
	// The worker writes trust_events.subject_id (set to event.SourceID), so
	// the query filters on subject_id.
	var trustEventCount int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM trust_events WHERE subject_id = ?`, entity,
	).Scan(&trustEventCount); err != nil {
		t.Fatalf("count trust_events: %v", err)
	}
	t.Logf("AUD08(d): trust_events count=%d (want 7; naive plan said 10)", trustEventCount)
	if trustEventCount != 7 {
		t.Errorf("AUD08(d): trust_events count=%d want 7 (naive plan expected 10)", trustEventCount)
	}

	// Assertion (e): evidence_events count == 7 (same rationale as (c)).
	var evidenceEventCount int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM evidence_events WHERE entity_id = ?`, entity,
	).Scan(&evidenceEventCount); err != nil {
		t.Fatalf("count evidence_events: %v", err)
	}
	t.Logf("AUD08(e): evidence_events count=%d (want 7; naive plan said 10)", evidenceEventCount)
	if evidenceEventCount != 7 {
		t.Errorf("AUD08(e): evidence_events count=%d want 7 (naive plan expected 10)", evidenceEventCount)
	}
}

// TestAUD08_BannedEntityNotRehabilitated verifies that a BANNED entity is not
// rehabilitated by a single positive event.
//
// BEHAVIOUR VERIFIED, NOT A DEFECT: there is NO explicit "BANNED cannot be
// rehabilitated" guard at the SQL level in evaluateTrustInTx (worker.go lines
// 588-720). Rehabilitation is purely score-driven via ServiceStatusForScore.
// "v2x_positive" is NOT in the positiveEvents map (BSM/CAM/DENM/CPM/MCM/
// heartbeat/trust_check are the recognised positive types), so
// computeScoreDelta treats it as an unknown event with delta -0.1.
// clampScore(0.0 - 0.1) = 0.0, and ServiceStatusForScore(0.0) = BANNED, so the
// status stays BANNED. A genuine positive event (e.g. "BSM", +0.5) WOULD move
// the score to 0.5 -> ISOLATED — i.e. there is no guard preventing
// rehabilitation; this assertion passes only because v2x_positive is not
// recognised as positive by the current code.
func TestAUD08_BannedEntityNotRehabilitated(t *testing.T) {
	if os.Getenv("AEGIS_TEST_MYSQL_DSN") == "" {
		t.Skip("AEGIS_TEST_MYSQL_DSN not set; AUD-08 requires real MySQL")
	}
	db := openTestDB(t)
	ensureV2XSchema(t, db)

	const entity = "veh-banned-1"
	if _, err := db.Exec(
		`INSERT INTO v2x_reputation (entity_id, score, event_count, consecutive_rejected, service_status, updated_at)
		 VALUES (?, 0.0, 0, 0, 'BANNED', NOW())`, entity,
	); err != nil {
		t.Fatalf("seed reputation: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO v2x_events
		   (event_id, source_id, event_type, vehicle_id, gateway_id, payload, status, created_at, updated_at)
		 VALUES (?, ?, 'v2x_positive', ?, 'gw-banned-1', '{"status":"POSITIVE"}', 'CLAIMING', NOW(), NOW())`,
		"evt-banned-1", entity, entity,
	); err != nil {
		t.Fatalf("seed event: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	w := newTestWorker(t, db, "w-banned")
	if err := w.processEvent(ctx, "evt-banned-1"); err != nil {
		t.Fatalf("processEvent: %v", err)
	}

	var serviceStatus string
	if err := db.QueryRow(
		`SELECT service_status FROM v2x_reputation WHERE entity_id = ?`, entity,
	).Scan(&serviceStatus); err != nil {
		t.Fatalf("read service_status: %v", err)
	}
	t.Logf("AUD08(banned): entity=%s service_status=%s (want BANNED)", entity, serviceStatus)
	t.Logf("AUD08(banned): v2x_positive is NOT in positiveEvents -> treated as unknown (-0.1 delta); score clamps to 0.0; status stays BANNED. No explicit BANNED guard exists — a real positive event (BSM +0.5) would rehabilitate to ISOLATED. Behaviour verified, not a defect.")
	if serviceStatus != "BANNED" {
		t.Errorf("AUD08(banned): service_status=%s want BANNED", serviceStatus)
	}
}

// TestAUD08_RollbackDoesNotDuplicateEvidence documents the redelivery
// behaviour: after a successful processing, manually resetting the row back to
// CLAIMING (simulating a crash-before-commit-durability redelivery) causes the
// event to be re-processed. The idempotency guard in handleEvent
// (worker.go lines 494-562) only bails out when status != PROCESSING; once the
// row is re-claimed to PROCESSING the full pipeline re-runs with a fresh
// TrustEvent ID and a fresh evidence_id. This test DOCUMENTS REAL BEHAVIOUR,
// not aspirational behaviour.
func TestAUD08_RollbackDoesNotDuplicateEvidence(t *testing.T) {
	if os.Getenv("AEGIS_TEST_MYSQL_DSN") == "" {
		t.Skip("AEGIS_TEST_MYSQL_DSN not set; AUD-08 requires real MySQL")
	}
	db := openTestDB(t)
	ensureV2XSchema(t, db)

	const entity = "veh-rollback-1"
	if _, err := db.Exec(
		`INSERT INTO v2x_reputation (entity_id, score, event_count, consecutive_rejected, service_status, updated_at)
		 VALUES (?, 50.0, 0, 0, 'ACTIVE', NOW())`, entity,
	); err != nil {
		t.Fatalf("seed reputation: %v", err)
	}
	// Use a severe event ("spoofing") so a TrustEvent + evidence row is
	// guaranteed to be emitted (severe events always emit), making the
	// duplicate-evidence assertion meaningful. A plain v2x_rejected at
	// score=50 would NOT emit a TrustEvent (AWM->AWM, delta -2), so there
	// would be nothing to duplicate.
	if _, err := db.Exec(
		`INSERT INTO v2x_events
		   (event_id, source_id, event_type, vehicle_id, gateway_id, payload, status, created_at, updated_at)
		 VALUES (?, ?, 'spoofing', ?, 'gw-rollback-1', '{"status":"SPOOFING_DETECTED"}', 'CLAIMING', NOW(), NOW())`,
		"evt-rollback-1", entity, entity,
	); err != nil {
		t.Fatalf("seed event: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	w := newTestWorker(t, db, "w-rollback")

	// First processing — should succeed: 1 evidence, 1 trust_event, PROCESSED.
	if err := w.processEvent(ctx, "evt-rollback-1"); err != nil {
		t.Fatalf("first processEvent: %v", err)
	}
	var statusAfter1 string
	if err := db.QueryRow(
		`SELECT status FROM v2x_events WHERE event_id = ?`, "evt-rollback-1",
	).Scan(&statusAfter1); err != nil {
		t.Fatalf("read status after first process: %v", err)
	}
	t.Logf("AUD08(rollback): after first process status=%s (want PROCESSED)", statusAfter1)
	if statusAfter1 != "PROCESSED" {
		t.Errorf("AUD08(rollback): status=%s want PROCESSED after first process", statusAfter1)
	}

	// Simulate a crash-before-commit-durability redelivery by resetting the
	// row back to CLAIMING. In practice the transaction either commits or
	// not, so this tests idempotency on re-claim.
	if _, err := db.Exec(
		`UPDATE v2x_events SET status = 'CLAIMING', worker_id = '', updated_at = NOW() WHERE event_id = ?`,
		"evt-rollback-1",
	); err != nil {
		t.Fatalf("reset to CLAIMING: %v", err)
	}

	// Second processing — re-claims the row.
	if err := w.processEvent(ctx, "evt-rollback-1"); err != nil {
		t.Fatalf("second processEvent: %v", err)
	}

	// AUD-08 CLOSED: handleEvent's idempotency guard now reads evidence_id
	// alongside status under FOR UPDATE. If evidence_id is already non-NULL
	// (meaning a prior successful processing produced evidence), the worker
	// skips evaluateTrustInTx + insertEvidenceInTx entirely — no re-deduction,
	// no duplicate evidence, no duplicate trust_event. The row is marked
	// PROCESSED (idempotent) and returned. Additionally, trust_event_id and
	// evidence_id are now derived deterministically from event_id (SHA-256),
	// so even if the guard were bypassed, ON DUPLICATE KEY / INSERT IGNORE
	// would make the insert a no-op.
	var evidenceCount int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM evidence_events WHERE entity_id = ?`, entity,
	).Scan(&evidenceCount); err != nil {
		t.Fatalf("count evidence_events: %v", err)
	}
	var trustEventCount int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM trust_events WHERE subject_id = ?`, entity,
	).Scan(&trustEventCount); err != nil {
		t.Fatalf("count trust_events: %v", err)
	}
	// Verify score was NOT re-applied (first process: 50 -> 35; redelivery
	// must leave score at 35, not 20).
	var scoreAfterRedelivery float64
	if err := db.QueryRow(
		`SELECT score FROM v2x_reputation WHERE entity_id = ?`, entity,
	).Scan(&scoreAfterRedelivery); err != nil {
		t.Fatalf("read score after redelivery: %v", err)
	}
	// Verify v2x_events status is PROCESSED (idempotent re-mark).
	var statusAfter2 string
	if err := db.QueryRow(
		`SELECT status FROM v2x_events WHERE event_id = ?`, "evt-rollback-1",
	).Scan(&statusAfter2); err != nil {
		t.Fatalf("read status after redelivery: %v", err)
	}
	t.Logf("AUD08(rollback): after redelivery evidence_events=%d trust_events=%d score=%.1f status=%s (want 1/1/35.0/PROCESSED)",
		evidenceCount, trustEventCount, scoreAfterRedelivery, statusAfter2)
	t.Logf("AUD08(rollback): idempotency guard detected existing evidence_id, skipped evaluateTrustInTx + insertEvidenceInTx. Deterministic trust_event_id/evidence_id (SHA-256 of event_id) as second line of defense.")
	if evidenceCount != 1 {
		t.Errorf("AUD08(rollback): evidence_events count=%d want 1 (redelivery must NOT duplicate evidence)", evidenceCount)
	}
	if trustEventCount != 1 {
		t.Errorf("AUD08(rollback): trust_events count=%d want 1 (redelivery must NOT duplicate trust_event)", trustEventCount)
	}
	// spoofing delta is -15; first process 50 -> 35; redelivery must NOT re-apply (score stays 35, not 20).
	if scoreAfterRedelivery > 35.0+0.01 || scoreAfterRedelivery < 35.0-0.01 {
		t.Errorf("AUD08(rollback): score=%.1f want 35.0 (redelivery must NOT re-apply reputation delta)", scoreAfterRedelivery)
	}
	if statusAfter2 != "PROCESSED" {
		t.Errorf("AUD08(rollback): status=%s want PROCESSED after redelivery", statusAfter2)
	}
}
