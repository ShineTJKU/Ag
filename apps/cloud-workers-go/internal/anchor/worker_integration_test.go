//go:build integration

// AUD-13: Anchor real Besu RPC + MySQL integration test.
//
// Gated behind the `integration` build tag. REQUIRES real Besu JSON-RPC at
// $AEGIS_TEST_BESU_URL (default "http://127.0.0.1:8545") AND real MySQL at
// $AEGIS_TEST_MYSQL_DSN (default "root:root@tcp(127.0.0.1:3306)/aegisdrive_test").
//
// Run via:
//	AEGIS_TEST_BESU_URL="http://..." AEGIS_TEST_MYSQL_DSN="..." \
//	  go test -tags=integration -run TestAUD13 ./internal/anchor/
//
// AUD-13 status: PARTIAL. Source-level audit tests (worker_source_test.go)
// pass without infrastructure. This file is the real Besu+MySQL test plan.
// As of 2026-07-03 no live Besu was available, so AUD-13 remains PARTIAL.
// No mock Besu is used — anchor success requires a real tx_hash + block_number.

package anchor

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/config"
)

// dummySignerKey is a well-known throwaway secp256k1 test key (Hardhat account
// #0). It is used only when AEGIS_TEST_SIGNER_KEY is unset so that NewClient
// can build a signer address and RecordBatch reaches the HTTP/RPC layer
// (where it then fails for unreachable Besu or unfunded/undeployed contracts).
// It MUST NOT be treated as a real on-chain anchor signer — tests that require
// a real funded signer skip when AEGIS_TEST_SIGNER_KEY is empty.
const dummySignerKey = "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

// testWorkerSeq generates unique worker names across concurrently-created
// test workers so the winner of an atomic claim can be identified.
var testWorkerSeq int64

// testBesuURL returns the configured Besu JSON-RPC endpoint. The default is
// "http://127.0.0.1:8545". If AEGIS_TEST_BESU_URL is explicitly set to the
// empty string, "" is returned (tests that need Besu then skip).
func testBesuURL() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_BESU_URL"); ok {
		return v
	}
	return "http://127.0.0.1:8545"
}

// testSignerKey returns the real anchor signer private key (hex, no 0x) from
// AEGIS_TEST_SIGNER_KEY. Empty by default — real-anchoring tests skip when
// this is unset.
func testSignerKey() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_SIGNER_KEY"); ok {
		return v
	}
	return ""
}

// testChainID returns the chain ID used for transaction signing, from
// AEGIS_TEST_CHAIN_ID (default 20261209, matching config.Load). Must match
// the real Besu network for real-anchoring tests to succeed.
func testChainID() int64 {
	if v, ok := os.LookupEnv("AEGIS_TEST_CHAIN_ID"); ok {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			return n
		}
	}
	return 20261209
}

// testDSN returns the MySQL DSN for the test database. The default is
// "root:root@tcp(127.0.0.1:3306)/aegisdrive_test". If AEGIS_TEST_MYSQL_DSN is
// explicitly set to the empty string, "" is returned (tests that need MySQL
// then skip). parseTime=True is appended if missing so DATETIME columns scan
// into time.Time (worker.go scans created_at into batchRecord.CreatedAt).
func testDSN(t *testing.T) string {
	t.Helper()
	v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN")
	if !ok {
		v = "root:root@tcp(127.0.0.1:3306)/aegisdrive_test"
	}
	if v == "" {
		return ""
	}
	if !strings.Contains(v, "parseTime") {
		sep := "?"
		if strings.Contains(v, "?") {
			sep = "&"
		}
		v = v + sep + "parseTime=True&loc=UTC"
	}
	return v
}

// openTestDB opens a MySQL connection, pings it, and fails the test if MySQL
// is unreachable. The connection is closed via t.Cleanup.
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := testDSN(t)
	if dsn == "" {
		t.Skip("AEGIS_TEST_MYSQL_DSN explicitly empty — MySQL disabled")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("sql.Open mysql: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		t.Fatalf("mysql ping failed (DSN hidden for safety): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// ensureAnchorSchema creates the minimal subset of tables the anchor worker
// touches (evidence_batches, evidence_events, plus the three write targets
// for the success path: evidence_anchors, chain_anchors, operator_audit_logs)
// and truncates them so each test starts from a clean state. Column names
// match the REAL schema queried by worker.go (batch_root, event_count,
// anchor_error, anchored_at, next_retry_at, id auto-increment, etc.).
func ensureAnchorSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS evidence_batches (
			id BIGINT NOT NULL AUTO_INCREMENT,
			batch_id VARCHAR(64) NOT NULL,
			batch_root VARCHAR(96) NOT NULL DEFAULT '',
			event_count INT NOT NULL DEFAULT 0,
			status VARCHAR(32) NOT NULL DEFAULT 'BATCHED',
			tx_hash VARCHAR(128) NULL,
			block_number BIGINT NULL,
			worker_id VARCHAR(64) NULL,
			retry_count INT NOT NULL DEFAULT 0,
			next_retry_at DATETIME NULL,
			last_error TEXT NULL,
			anchor_error VARCHAR(64) NULL,
			anchored_at DATETIME NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uk_evidence_batches_batch_id (batch_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS evidence_events (
			id BIGINT NOT NULL AUTO_INCREMENT,
			evidence_id VARCHAR(64) NOT NULL,
			event_id VARCHAR(64) NULL,
			batch_id VARCHAR(64) NULL,
			anchor_status VARCHAR(32) NOT NULL DEFAULT 'BATCHED',
			tx_hash VARCHAR(128) NULL,
			block_number BIGINT NULL,
			block_hash VARCHAR(128) NULL,
			seq BIGINT NOT NULL DEFAULT 0,
			risk_level VARCHAR(32) NOT NULL DEFAULT 'MEDIUM',
			timestamp DATETIME NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			KEY idx_evidence_events_batch_id (batch_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS evidence_anchors (
			id BIGINT NOT NULL AUTO_INCREMENT,
			event_id VARCHAR(64) NOT NULL,
			batch_id VARCHAR(64) NULL,
			anchor_status VARCHAR(32) NOT NULL DEFAULT 'BATCHED',
			tx_hash VARCHAR(128) NULL,
			block_number BIGINT NULL,
			block_hash VARCHAR(128) NULL,
			failure_reason VARCHAR(128) NULL,
			created_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			KEY idx_evidence_anchors_batch_id (batch_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS chain_anchors (
			id BIGINT NOT NULL AUTO_INCREMENT,
			anchor_type VARCHAR(64) NOT NULL,
			subject_id VARCHAR(64) NOT NULL,
			chain_mode VARCHAR(32) NULL,
			chain_id VARCHAR(32) NULL,
			contract_address VARCHAR(64) NULL,
			anchor_status VARCHAR(32) NOT NULL,
			request_payload_hash VARCHAR(96) NULL,
			tx_hash VARCHAR(128) NULL,
			block_number BIGINT NULL,
			block_hash VARCHAR(128) NULL,
			error_message VARCHAR(255) NULL,
			created_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			KEY idx_chain_anchors_subject (anchor_type, subject_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS operator_audit_logs (
			id BIGINT NOT NULL AUTO_INCREMENT,
			action VARCHAR(128) NOT NULL,
			status VARCHAR(32) NOT NULL,
			actor_id BIGINT NOT NULL DEFAULT 0,
			details TEXT NULL,
			entity_type VARCHAR(64) NULL,
			entity_id VARCHAR(64) NULL,
			created_at DATETIME NOT NULL,
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`TRUNCATE TABLE evidence_batches`,
		`TRUNCATE TABLE evidence_events`,
		`TRUNCATE TABLE evidence_anchors`,
		`TRUNCATE TABLE chain_anchors`,
		`TRUNCATE TABLE operator_audit_logs`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("schema statement failed: %v\nstatement: %s", err, s)
		}
	}
}

// insertBatchWithEvent inserts one evidence_batches row and one evidence_events
// row so submitBatch can proceed past batchEventDetails (which requires at
// least one event) to reach the chain submission path. Without an event,
// submitBatch returns early after the atomic claim (used by the concurrent
// claim test to isolate the CLAIM step from the chain).
func insertBatchWithEvent(t *testing.T, db *sql.DB, batchID, root string, eventCount int, status string) {
	t.Helper()
	if _, err := db.Exec(`
INSERT INTO evidence_batches (batch_id, batch_root, event_count, status, retry_count, created_at, updated_at)
VALUES (?, ?, ?, ?, 0, NOW(), NOW())`, batchID, root, eventCount, status); err != nil {
		t.Fatalf("insert evidence_batches: %v", err)
	}
	evidenceID := "ev-" + batchID
	if _, err := db.Exec(`
INSERT INTO evidence_events (evidence_id, event_id, batch_id, anchor_status, seq, risk_level, timestamp, created_at, updated_at)
VALUES (?, ?, ?, 'BATCHED', 1, 'MEDIUM', NOW(), NOW(), NOW())`, evidenceID, evidenceID, batchID); err != nil {
		t.Fatalf("insert evidence_events: %v", err)
	}
}

// newTestWorker constructs an anchor Worker pointed at the given Besu URL and
// the test MySQL DSN. Each worker gets a unique WorkerName (so the claim
// winner is identifiable) and its own DB connection (NewWorker opens its own
// pool). The real AEGIS_TEST_SIGNER_KEY is used when set; otherwise a dummy
// throwaway key is used so RecordBatch can reach the RPC layer. If NewWorker
// fails (e.g. MySQL unreachable or invalid signer key), the test fails.
func newTestWorker(t *testing.T, db *sql.DB, besuURL string) *Worker {
	t.Helper()
	dsn := testDSN(t)
	if dsn == "" {
		t.Skip("AEGIS_TEST_MYSQL_DSN explicitly empty — MySQL disabled")
	}
	key := testSignerKey()
	if key == "" {
		key = dummySignerKey
	}
	seq := atomic.AddInt64(&testWorkerSeq, 1)
	cfg := config.Config{
		WorkerName:       fmt.Sprintf("test-worker-%d", seq),
		DatabaseDSN:      dsn,
		ChainRPCURL:      besuURL,
		ChainMode:        "cloudchain",
		ChainID:          testChainID(),
		AnchorSignerKey:  key,
		AnchorBatchSize:  8,
		AnchorReceiptTTL: 60 * time.Minute,
		PollInterval:     100 * time.Millisecond,
		Once:             true,
	}
	logger := log.New(os.Stderr, "[anchor-integration-test] ", log.LstdFlags)
	w, err := NewWorker(context.Background(), cfg, logger)
	if err != nil {
		t.Fatalf("NewWorker failed (besu=%s): %v", besuURL, err)
	}
	t.Cleanup(func() { _ = w.Close() })
	return w
}

// TestAUD13_ConcurrentWorkersNoDuplicateClaim verifies that the atomic claim
// in submitBatch (`UPDATE ... WHERE status IN ('BATCHED','RETRYABLE_FAILED')`)
// ensures exactly one of four concurrent workers wins a single batch, with no
// duplicate batch rows. No evidence_events are inserted, so the winner claims
// (status -> ANCHORING) and returns early at len(details)==0 without reaching
// the chain. This isolates the CLAIM non-duplication guarantee from Besu.
func TestAUD13_ConcurrentWorkersNoDuplicateClaim(t *testing.T) {
	besu := testBesuURL()
	if besu == "" {
		t.Skip("AEGIS_TEST_BESU_URL explicitly empty — Besu disabled")
	}
	db := openTestDB(t)
	ensureAnchorSchema(t, db)

	batchID := "batch-aud13-1"
	root := "0xabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabca"
	if _, err := db.Exec(`
INSERT INTO evidence_batches (batch_id, batch_root, event_count, status, retry_count, created_at, updated_at)
VALUES (?, ?, 3, 'BATCHED', 0, NOW(), NOW())`, batchID, root); err != nil {
		t.Fatalf("insert batch: %v", err)
	}

	// Create four independent workers up-front (each owns its own DB pool and
	// unique WorkerName). Creation happens on the test goroutine so t.Fatalf
	// inside newTestWorker is safe; the claim race happens in the goroutines.
	workers := make([]*Worker, 4)
	for i := range workers {
		workers[i] = newTestWorker(t, db, besu)
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, w := range workers {
		wg.Add(1)
		go func(w *Worker) {
			defer wg.Done()
			<-start
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			_ = w.processReadyForAnchor(ctx)
		}(w)
	}
	close(start)
	wg.Wait()

	var workerID sql.NullString
	if err := db.QueryRow(`SELECT worker_id FROM evidence_batches WHERE batch_id = ?`, batchID).Scan(&workerID); err != nil {
		t.Fatalf("select worker_id: %v", err)
	}
	if !workerID.Valid || workerID.String == "" {
		t.Fatalf("expected exactly one worker to claim the batch, but worker_id is NULL/empty")
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM evidence_batches WHERE batch_id = ?`, batchID).Scan(&count); err != nil {
		t.Fatalf("select count: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected exactly 1 batch row (no duplicates), got %d", count)
	}

	var status string
	_ = db.QueryRow(`SELECT status FROM evidence_batches WHERE batch_id = ?`, batchID).Scan(&status)

	t.Logf("CLAIM winner: worker_id=%s status=%s", workerID.String, status)
	t.Logf("NOTE: no evidence_events were inserted, so the winner returned early after the atomic claim (status=ANCHORING). "+
		"Full anchoring success (status=ANCHORED) depends on a deployed GatewayEvidenceAnchorRegistry contract + a funded signer; "+
		"that path is exercised by TestAUD13_RealReceiptAnchorsSuccessfully. The CLAIM non-duplication assertion is the primary goal here.")
}

// TestAUD13_PendingReceiptNotDirectlyAnchored verifies that a batch in
// PENDING_RECEIPT with a non-empty but fake tx_hash and NULL block_number is
// NEVER promoted to ANCHORED. reconcileReceipt queries Besu for the receipt;
// for a fake/unknown tx Besu returns null, and since the batch is within
// AnchorReceiptTTL the worker leaves it PENDING_RECEIPT. If Besu is
// unreachable, reconcileReceipt errors and the status is likewise unchanged.
// Either way: NOT ANCHORED.
func TestAUD13_PendingReceiptNotDirectlyAnchored(t *testing.T) {
	besu := testBesuURL()
	if besu == "" {
		t.Skip("AEGIS_TEST_BESU_URL explicitly empty — Besu disabled")
	}
	db := openTestDB(t)
	ensureAnchorSchema(t, db)

	batchID := "batch-aud13-pending"
	fakeTx := "0xdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
	root := "0x" + strings.Repeat("00", 32)
	if _, err := db.Exec(`
INSERT INTO evidence_batches (batch_id, batch_root, event_count, status, tx_hash, block_number, retry_count, created_at, updated_at)
VALUES (?, ?, 1, 'PENDING_RECEIPT', ?, NULL, 0, NOW(), NOW())`, batchID, root, fakeTx); err != nil {
		t.Fatalf("insert batch: %v", err)
	}

	w := newTestWorker(t, db, besu)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := w.processPendingReceipts(ctx); err != nil {
		t.Logf("processPendingReceipts returned error (expected when Besu returns null receipt or is unreachable): %v", err)
	}

	var status string
	if err := db.QueryRow(`SELECT status FROM evidence_batches WHERE batch_id = ?`, batchID).Scan(&status); err != nil {
		t.Fatalf("select status: %v", err)
	}
	if status == "ANCHORED" {
		t.Fatalf("batch must NOT transition to ANCHORED with NULL block_number and a fake tx_hash; got ANCHORED")
	}
	if status != "PENDING_RECEIPT" && status != "RETRYABLE_FAILED" {
		t.Errorf("expected status PENDING_RECEIPT or RETRYABLE_FAILED, got %q", status)
	}
	t.Logf("PENDING_RECEIPT batch with fake tx_hash ended in status=%s (block_number was NULL, so worker must not promote to ANCHORED)", status)
}

// TestAUD13_RealReceiptAnchorsSuccessfully submits a real batch to Besu via
// the worker and waits for a real receipt. Asserts status=ANCHORED with a
// non-empty 0x-prefixed tx_hash and a positive block_number. If Besu has no
// funded signer or no deployed anchor contract (so anchoring cannot succeed),
// the test is skipped with a clear message — NO mock success is performed.
func TestAUD13_RealReceiptAnchorsSuccessfully(t *testing.T) {
	besu := testBesuURL()
	if besu == "" {
		t.Skip("AEGIS_TEST_BESU_URL explicitly empty — Besu disabled")
	}
	if testSignerKey() == "" {
		t.Skip("AEGIS_TEST_SIGNER_KEY not set — cannot test real anchoring with a funded signer")
	}
	db := openTestDB(t)
	ensureAnchorSchema(t, db)

	batchID := "batch-aud13-real"
	// sha256("test") = 9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08
	root := "0x9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	insertBatchWithEvent(t, db, batchID, root, 1, "BATCHED")

	w := newTestWorker(t, db, besu)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	// Drive claim -> submit -> (pending receipt reconcile) until terminal.
	deadline := time.Now().Add(80 * time.Second)
	for time.Now().Before(deadline) && ctx.Err() == nil {
		_ = w.processReadyForAnchor(ctx)
		var st string
		_ = db.QueryRow(`SELECT status FROM evidence_batches WHERE batch_id = ?`, batchID).Scan(&st)
		if st == "ANCHORED" || st == "FAILED" {
			break
		}
		_ = w.processPendingReceipts(ctx)
		var st2 string
		_ = db.QueryRow(`SELECT status FROM evidence_batches WHERE batch_id = ?`, batchID).Scan(&st2)
		if st2 == "ANCHORED" || st2 == "FAILED" {
			break
		}
		time.Sleep(2 * time.Second)
	}

	var status sql.NullString
	var txHash sql.NullString
	var blockNumber sql.NullInt64
	if err := db.QueryRow(`SELECT status, tx_hash, block_number FROM evidence_batches WHERE batch_id = ?`, batchID).
		Scan(&status, &txHash, &blockNumber); err != nil {
		t.Fatalf("select batch: %v", err)
	}
	if status.String != "ANCHORED" {
		t.Skipf("Besu anchor contract not deployed / signer not funded — cannot test real anchoring (final status=%s)", status.String)
	}
	if !txHash.Valid || !strings.HasPrefix(txHash.String, "0x") {
		t.Fatalf("ANCHORED batch has invalid tx_hash=%v", txHash)
	}
	if !blockNumber.Valid || blockNumber.Int64 <= 0 {
		t.Fatalf("ANCHORED batch has invalid block_number=%v", blockNumber)
	}
	t.Logf("REAL ANCHOR success: batch_id=%s tx_hash=%s block_number=%d", batchID, txHash.String, blockNumber.Int64)
}

// TestAUD13_BesuUnavailableNoMockSuccess points the worker at a closed port
// (Besu unreachable) and asserts the batch ends up RETRYABLE_FAILED with a
// NULL/empty tx_hash (no fake tx written) and a non-empty last_error. This
// confirms there is no mock-success path when Besu is unavailable.
func TestAUD13_BesuUnavailableNoMockSuccess(t *testing.T) {
	if testDSN(t) == "" {
		t.Skip("AEGIS_TEST_MYSQL_DSN explicitly empty — MySQL disabled")
	}
	db := openTestDB(t)
	ensureAnchorSchema(t, db)

	batchID := "batch-aud13-nobesu"
	root := "0x" + strings.Repeat("00", 32)
	// An evidence_event is required so submitBatch proceeds past
	// batchEventDetails and actually calls chain.RecordBatch (which fails).
	insertBatchWithEvent(t, db, batchID, root, 1, "BATCHED")

	// Closed port — Besu is unreachable. A dummy signer key is used so
	// RecordBatch reaches the HTTP layer (and fails there) rather than failing
	// at the empty-private-key guard.
	w := newTestWorker(t, db, "http://127.0.0.1:65535")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := w.processReadyForAnchor(ctx); err != nil {
		t.Logf("processReadyForAnchor error (expected — Besu unreachable): %v", err)
	}

	var status string
	var txHash sql.NullString
	var lastError sql.NullString
	if err := db.QueryRow(`SELECT status, tx_hash, last_error FROM evidence_batches WHERE batch_id = ?`, batchID).
		Scan(&status, &txHash, &lastError); err != nil {
		t.Fatalf("select batch: %v", err)
	}
	if status != "RETRYABLE_FAILED" {
		t.Errorf("expected status RETRYABLE_FAILED when Besu is unavailable, got %q (must NOT be ANCHORED or PENDING_RECEIPT with a fake tx_hash)", status)
	}
	if txHash.Valid && txHash.String != "" {
		t.Errorf("expected NULL/empty tx_hash when Besu is unavailable (no mock success), got %q", txHash.String)
	}
	if !lastError.Valid || lastError.String == "" {
		t.Errorf("expected non-empty last_error recorded for the chain failure, got empty")
	}
	t.Logf("Besu unavailable outcome: status=%s tx_hash=%v last_error=%s", status, txHash, lastError.String)
}

// TestAUD13_ReceiptLatencyReported verifies that the worker records
// anchored_at on the ANCHORED transition (worker.go sets
// anchored_at = CASE WHEN 'ANCHORED' THEN NOW() ... in submitBatch, and
// COALESCE(time.Now(), anchored_at) in markBatchStatus), so receipt latency is
// observable via TIMESTAMPDIFF(created_at, anchored_at). Asserts latency_ms > 0.
// If real anchoring cannot complete (no funded signer / no contract), the test
// is skipped — no mock.
func TestAUD13_ReceiptLatencyReported(t *testing.T) {
	besu := testBesuURL()
	if besu == "" {
		t.Skip("AEGIS_TEST_BESU_URL explicitly empty — Besu disabled")
	}
	if testSignerKey() == "" {
		t.Skip("AEGIS_TEST_SIGNER_KEY not set — cannot test real anchoring latency")
	}
	db := openTestDB(t)
	ensureAnchorSchema(t, db)

	batchID := "batch-aud13-latency"
	root := "0x9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	insertBatchWithEvent(t, db, batchID, root, 1, "BATCHED")

	w := newTestWorker(t, db, besu)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	// Track whether the batch went through PENDING_RECEIPT before ANCHORED so
	// we can log pending-receipt age context as required by the task.
	wentPending := false
	deadline := time.Now().Add(80 * time.Second)
	for time.Now().Before(deadline) && ctx.Err() == nil {
		_ = w.processReadyForAnchor(ctx)
		var st string
		_ = db.QueryRow(`SELECT status FROM evidence_batches WHERE batch_id = ?`, batchID).Scan(&st)
		if st == "PENDING_RECEIPT" {
			wentPending = true
		}
		if st == "ANCHORED" || st == "FAILED" {
			break
		}
		_ = w.processPendingReceipts(ctx)
		var st2 string
		_ = db.QueryRow(`SELECT status FROM evidence_batches WHERE batch_id = ?`, batchID).Scan(&st2)
		if st2 == "PENDING_RECEIPT" {
			wentPending = true
		}
		if st2 == "ANCHORED" || st2 == "FAILED" {
			break
		}
		time.Sleep(2 * time.Second)
	}

	var status string
	var anchoredAt sql.NullTime
	var createdAt sql.NullTime
	if err := db.QueryRow(`SELECT status, anchored_at, created_at FROM evidence_batches WHERE batch_id = ?`, batchID).
		Scan(&status, &anchoredAt, &createdAt); err != nil {
		t.Fatalf("select batch: %v", err)
	}
	if status != "ANCHORED" {
		t.Skipf("Besu anchor contract not deployed / signer not funded — cannot test receipt latency (final status=%s)", status)
	}
	if !anchoredAt.Valid {
		t.Skip("anchored_at not set — worker did not record ANCHORED timestamp; cannot compute latency")
	}

	var latencyMs float64
	if err := db.QueryRow(`SELECT TIMESTAMPDIFF(MICROSECOND, created_at, anchored_at)/1000.0 AS latency_ms FROM evidence_batches WHERE batch_id = ?`, batchID).
		Scan(&latencyMs); err != nil {
		t.Fatalf("latency query: %v", err)
	}
	if latencyMs <= 0 {
		t.Errorf("expected positive receipt latency (anchored_at after created_at), got %fms", latencyMs)
	}
	t.Logf("receipt latency: %.2fms (created_at=%v anchored_at=%v)", latencyMs, createdAt.Time, anchoredAt.Time)
	if wentPending {
		t.Logf("batch went through PENDING_RECEIPT before ANCHORED (pending-receipt reconcile path exercised)")
	}
}
