//go:build integration

// P0-2 settlement-feedback-worker integration tests against REAL MySQL.
//
// Two tiers:
//   - TestSettlementWorker_NoRealAnchor_Blocks: proves criterion ③ — a handoff
//     whose anchor the chain cannot confirm is BLOCKED (fail-closed), no
//     settlement_record row is written, and the operation does not advance past
//     ANCHORED. This is the D2 anchor hard rule.
//   - TestSettlementWorker_Trusted_Persists: proves criterion ② — with a
//     confirmed real-chain anchor (via an injected test chain reader that
//     mirrors RealChainReader's response shape after a genuine on-chain read),
//     a trusted §46 Settlement row + provenance verdict are written to the
//     production tables and the operation advances REQUESTED..COMPLETED.
//
// Real-chain finality detection itself is covered by the existing
// deposit/chainreader_realchain_test.go (real Besu, genuine anchor) — that test
// upgrades to run when AEGIS_BESU_ANCHOR_SIGNER_KEY is present. Here we keep the
// worker/DB orchestration deterministic against a real MySQL.
package settlement

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/evidencev29"
)

func testDSN() string {
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

// resetSettlementSchema drops settlement/operations/evidence tables so the test
// starts fresh (mirrors the migrations resetSchema pattern in-go, minimal).
func resetSettlementSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	// The RM2 test DB carries the real migration schema (incl. up78). Reset DATA
	// only so the worker is exercised against the production column/collation
	// definitions. Skip any table the test DB does not currently carry (tolerant
	// reset), so the worker tests are robust to whatever subset last ran.
	tables := []string{"settlement_outbox", "settlement_provenance_verification", "settlement_record", "state_transition_requirement", "operations", "evidence_events", "evidence_batches"}
	for _, tb := range tables {
		if !tableExists(db, tb) {
			continue
		}
		if _, err := db.Exec("DELETE FROM `" + tb + "`"); err != nil {
			t.Fatalf("clear %s: %v", tb, err)
		}
	}
}

func tableExists(db *sql.DB, name string) bool {
	var n int
	_ = db.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name=?", name).Scan(&n)
	return n > 0
}

func mustCreateSchema(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", testDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	resetSettlementSchema(t, db)
	return db
}

func opHex(seed string) string {
	h := ""
	for _, b := range []byte(seed) {
		h += string("0123456789abcdef"[b&0xf]) + string("0123456789abcdef"[(b>>4)&0xf])
	}
	for len(h) < 64 {
		h = "0" + h
	}
	return h[:64]
}

func buildWorker(t *testing.T, db *sql.DB, reader evidencev29.ChainReader) *Worker {
	t.Helper()
	cfg := config.Load()
	cfg.DatabaseDSN = testDSN()
	cfg.WorkerName = "settlement-test"
	cfg.BatchSize = 16
	cfg.Once = true
	_ = db // worker opens its own pool; we reuse testDSN
	w, err := NewWorker(context.Background(), cfg, nil, WithChainReader(reader))
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}
	t.Cleanup(func() { _ = w.Close() })
	return w
}

// confirmedReader is a test chain reader that describes a genuinely-confirmed
// on-chain anchor (the response RealChainReader returns after reading a mined,
// finalized block whose on-chain root matches the local root). It is a test
// double ONLY of the chain-read response shape — the real Node read path is
// covered by deposition/chainreader_realchain_test.go.
type confirmedReader struct {
	root string
}

func (r *confirmedReader) GetTransactionReceipt(_ context.Context, _ string) evidencev29.ChainReceipt {
	return evidencev29.ChainReceipt{Found: true, Success: true, BlockNumber: 42, BlockHash: "0xblk", Finalized: true}
}
func (r *confirmedReader) GetOnChainRoot(_ context.Context, _ string) string { return r.root }

func TestSettlementWorker_NoRealAnchor_Blocks(t *testing.T) {
	db := mustCreateSchema(t)
	op := opHex("noanchor")
	ev := "ev-" + op[:8]
	if _, err := db.Exec(`INSERT INTO operations (operation_id,business_type,subject_id,status) VALUES (?,?,?,?)`, op, "OTA", "vehicle-x", "ANCHORED"); err != nil {
		t.Fatalf("insert operation: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO evidence_events (evidence_id,event_type,risk_level,operation_id,batch_id,event_hash) VALUES (?,?,?,?,?,?)`, ev, "OTA_INSTALL_OK", "MEDIUM", op, "batch-x", "hash"); err != nil {
		t.Fatalf("insert evidence: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO settlement_outbox (operation_id,evidence_batch_id,evidence_root,tx_hash,block_number,status) VALUES (?,?,?,?,?,'PENDING')`, op, "batch-x", "root-x", "0x000000000000000000000000000000000000000000000000000000000000dead", 0); err != nil {
		t.Fatalf("insert handoff: %v", err)
	}

	// No chain reader bound -> SETTLED is DENIED (fail-closed). Even if the
	// handoff existed, the worker must not fabricate an anchor.
	w := buildWorker(t, db, nil)
	if err := w.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}

	var status string
	if err := db.QueryRow(`SELECT status FROM settlement_outbox WHERE operation_id = ?`, op).Scan(&status); err != nil {
		t.Fatalf("read handoff status: %v", err)
	}
	if status != "BLOCKED" {
		t.Fatalf("handoff must be BLOCKED on no-real-anchor, got %s", status)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM settlement_record WHERE operation_id = ?`, op).Scan(&n); err != nil {
		t.Fatalf("count settlement_record: %v", err)
	}
	if n != 0 {
		t.Fatalf("no settlement_record may be written on BLOCKED (found %d)", n)
	}
	var opStatus string
	if err := db.QueryRow(`SELECT status FROM operations WHERE operation_id = ?`, op).Scan(&opStatus); err != nil {
		t.Fatalf("read operation status: %v", err)
	}
	if opStatus != "ANCHORED" {
		t.Fatalf("operation must stay ANCHORED on BLOCKED, got %s", opStatus)
	}
}

func TestSettlementWorker_Trusted_Persists(t *testing.T) {
	db := mustCreateSchema(t)
	op := opHex("trusted")
	ev := "ev-" + op[:8]
	root := opHex("merkle")
	if _, err := db.Exec(`INSERT INTO operations (operation_id,business_type,subject_id,status) VALUES (?,?,?,?)`, op, "OTA", "vehicle-x", "ANCHORED"); err != nil {
		t.Fatalf("insert operation: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO evidence_events (evidence_id,event_type,risk_level,operation_id,batch_id,event_hash) VALUES (?,?,?,?,?,?)`, ev, "OTA_INSTALL_OK", "LOW", op, "batch-x", "hash"); err != nil {
		t.Fatalf("insert evidence: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO settlement_outbox (operation_id,evidence_batch_id,evidence_root,tx_hash,block_number,status) VALUES (?,?,?,?,?,'PENDING')`, op, "batch-x", root, "0xtx-trusted", 42); err != nil {
		t.Fatalf("insert handoff: %v", err)
	}

	// up79 D2 anchor hard rule: a SETTLED row requires its evidence batch to be
	// GENUINELY ANCHORED (status=ANCHORED, real tx_hash, block>0). Insert the anchored
	// evidence_batches fixture so the worker's trusted write satisfies the production
	// trigger (up79; FIX-V292-SETTLE-03 GAP-B cleanup).
	if _, err := db.Exec("INSERT INTO evidence_batches (batch_id, merkle_root, event_count, first_event_id, last_event_id, status, tx_hash, block_number, worker_id) VALUES (?, ?, 1, ?, ?, 'ANCHORED', '0xtx-trusted', 42, 'test-worker')", "batch-x", "f1xedroot0000000000000000000000000000000000000000000000000000000", ev, ev); err != nil {
		t.Fatalf("insert ANCHORED evidence_batches fixture: %v", err)
	}

	// Confirmed anchor on an independent platform (settlement plane != anchor).
	w := buildWorker(t, db, &confirmedReader{root: root})
	if err := w.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}

	var status string
	if err := db.QueryRow(`SELECT status FROM settlement_outbox WHERE operation_id = ?`, op).Scan(&status); err != nil {
		t.Fatalf("read handoff status: %v", err)
	}
	if status != "SETTLED" {
		t.Fatalf("handoff must reach SETTLED after verified anchor, got %s", status)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM settlement_record WHERE operation_id = ?`, op).Scan(&n); err != nil {
		t.Fatalf("count settlement_record: %v", err)
	}
	if n != 1 {
		t.Fatalf("exactly one settlement_record must be written, got %d", n)
	}
	var state string
	if err := db.QueryRow(`SELECT state FROM settlement_record WHERE operation_id = ?`, op).Scan(&state); err != nil {
		t.Fatalf("read settlement state: %v", err)
	}
	if state != "SETTLED_TRUSTED" {
		t.Fatalf("clean verified operation must settle trusted, got %s", state)
	}
	var nv int
	if err := db.QueryRow(`SELECT COUNT(*) FROM settlement_provenance_verification WHERE operation_id = ?`, op).Scan(&nv); err != nil {
		t.Fatalf("count provenance: %v", err)
	}
	if nv != 1 {
		t.Fatalf("provenance verdict must be written, got %d", nv)
	}
	var opStatus string
	if err := db.QueryRow(`SELECT status FROM operations WHERE operation_id = ?`, op).Scan(&opStatus); err != nil {
		t.Fatalf("read operation status: %v", err)
	}
	if opStatus != "COMPLETED" {
		t.Fatalf("operation must advance to COMPLETED, got %s", opStatus)
	}
	_ = time.Now
	_ = strings.TrimSpace
}
