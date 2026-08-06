//go:build integration

package soc

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// realDSN returns the integration-test MySQL DSN from the environment, or skips
// the test. The DSN targets the clean per-package test database on
// 127.0.0.1:33308 (created by the WP9 workflow; full migration chain 1..66).
func realDSN(t *testing.T) string {
	if v := os.Getenv("SOC_TEST_DSN"); v != "" {
		return v
	}
	t.Skip("SOC_TEST_DSN not set; integration test skipped")
	return ""
}

func openDB(t *testing.T, dsn string) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("ping mysql: %v", err)
	}
	return db
}

func truncate(t *testing.T, db *sql.DB, tables ...string) {
	t.Helper()
	for _, tb := range tables {
		if _, err := db.Exec("TRUNCATE TABLE " + tb); err != nil {
			t.Fatalf("truncate %s: %v", tb, err)
		}
	}
}
func TestEvidenceOutboxPendingAcrossRestart(t *testing.T) {
	db := openDB(t, realDSN(t))
	defer db.Close()
	ctx := context.Background()
	truncate(t, db, "evidence_outbox")
	defer truncate(t, db, "evidence_outbox")

	o := NewEvidenceOutbox(db)
	if _, err := o.Enqueue(ctx, "intent-1", "OTA_RECORD", "vehicle-1", "hash-a"); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if _, err := o.Enqueue(ctx, "intent-2", "DIGITAL_KEY", "vehicle-2", "hash-b"); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if pending, _ := o.CountPending(ctx); pending != 2 {
		t.Fatalf("expected 2 pending, got %d", pending)
	}

	// Worker A claims both but crashes before completing.
	claimed, err := o.ClaimBatch(ctx, "soc-worker-a", 10)
	if err != nil {
		t.Fatalf("claim workerA: %v", err)
	}
	if len(claimed) != 2 {
		t.Fatalf("expected workerA to claim 2, got %d", len(claimed))
	}

	// "Restart": a fresh consumer B recovers CLAIMED rows into PENDING and
	// takes them over. PENDING across restart is the acceptance target.
	//
	// A real crash leaves rows stuck at the instant of the claim, so we
	// backdate the claimed rows' updated_at to simulate a crash that happened
	// 600s ago, then recover with a compatible threshold. (RecoverStuck is age-
	// threshold based: a row is reclaimed only when updated_at is strictly older
	// than NOW() - threshold, so we age the rows materially beyond the threshold
	// to make the reclaim deterministic (mirrors the production staleness window).
	const crashAge = 2 * time.Minute
	if _, err := db.Exec(`UPDATE evidence_outbox SET updated_at = DATE_SUB(updated_at, INTERVAL 600 SECOND) WHERE status = ? AND worker_id = ?`, "CLAIMED", "soc-worker-a"); err != nil {
		t.Fatalf("backdate claimed rows to simulate crash: %v", err)
	}
	recovered, err := o.RecoverStuck(ctx, crashAge)
	if err != nil {
		t.Fatalf("recover stuck: %v", err)
	}
	if recovered < 2 {
		t.Fatalf("expected to recover >=2 stuck rows, got %d", recovered)
	}
	claimedByB, err := o.ClaimBatch(ctx, "soc-worker-b", 10)
	if err != nil {
		t.Fatalf("claim workerB: %v", err)
	}
	if len(claimedByB) != 2 {
		t.Fatalf("expected workerB to reclaim 2 after restart, got %d", len(claimedByB))
	}
	for _, e := range claimedByB {
		if err := o.Complete(ctx, e.IntentID, OutboxStatusAnchored, "0x"+strings.Repeat("ab", 32), int64(100)); err != nil {
			t.Fatalf("complete %s: %v", e.IntentID, err)
		}
	}
	if anchored, _ := o.CountByStatus(ctx, OutboxStatusAnchored); anchored != 2 {
		t.Fatalf("expected 2 anchored after restart recovery, got %d", anchored)
	}
}

func TestEvidenceOutboxEnqueueIdempotent(t *testing.T) {
	db := openDB(t, realDSN(t))
	defer db.Close()
	ctx := context.Background()
	truncate(t, db, "evidence_outbox")
	defer truncate(t, db, "evidence_outbox")

	o := NewEvidenceOutbox(db)
	if _, err := o.Enqueue(ctx, "idem-1", "OTA_RECORD", "vehicle-x", "hash-x"); err != nil {
		t.Fatalf("enqueue1: %v", err)
	}
	if _, err := o.Enqueue(ctx, "idem-2", "OTA_RECORD", "vehicle-x", "hash-x"); err != nil {
		t.Fatalf("enqueue2 (duplicate payload): %v", err)
	}
	if pending, _ := o.CountPending(ctx); pending != 1 {
		t.Fatalf("idempotent enqueue failed: expected 1 pending row, got %d", pending)
	}
}

func TestReconcilerObjectLossDiscoverable(t *testing.T) {
	db := openDB(t, realDSN(t))
	defer db.Close()
	ctx := context.Background()
	truncate(t, db, "anchor_reconcile_findings", "anchor_reconcile_runs", "chain_anchors", "evidence_batches")
	defer truncate(t, db, "anchor_reconcile_findings", "anchor_reconcile_runs", "chain_anchors", "evidence_batches")

	// Case 1: batch marked ANCHORED but NO chain_anchors record (lost on-chain object).
	_, _ = db.Exec(`INSERT INTO evidence_batches (batch_id, event_count, status, merkle_root, tx_hash, block_number) VALUES ('batch-lost', 1, 'ANCHORED', 'root1', '0xbeef', 5)`)
	// Case 2: batch with tx_hash but status != ANCHORED (tx_hash present does not imply ANCHORED).
	_, _ = db.Exec(`INSERT INTO evidence_batches (batch_id, event_count, status, merkle_root, tx_hash) VALUES ('batch-nohash-anchored', 1, 'PENDING_RECEIPT', 'root2', '0xcafe')`)

	r := NewReconciler(db)
	issues, err := r.Run(ctx)
	if err != nil {
		t.Fatalf("reconciler run: %v", err)
	}
	if issues < 2 {
		t.Fatalf("expected >=2 reconcile issues, got %d", issues)
	}
	findings, err := r.RecentFindings(ctx, 50)
	if err != nil {
		t.Fatalf("recent findings: %v", err)
	}
	var foundMissing, foundTxHash bool
	for _, f := range findings {
		if f.FindingType == FindingMissingChainAnchor && f.ObjectID == "batch-lost" {
			foundMissing = true
		}
		if f.FindingType == FindingTxWithoutAnchored && f.ObjectID == "batch-nohash-anchored" {
			foundTxHash = true
		}
	}
	if !foundMissing {
		t.Errorf("missing-chain-anchor issue not discovered for batch-lost")
	}
	if !foundTxHash {
		t.Errorf("tx_hash-not-anchored issue not discovered for batch-nohash-anchored")
	}
}
func TestAlertRouteTestable(t *testing.T) {
	db := openDB(t, realDSN(t))
	defer db.Close()
	ctx := context.Background()
	truncate(t, db, "alert_deliveries", "alert_routes", "alert_rules")
	defer truncate(t, db, "alert_deliveries")

	a := NewAlertManager(db)
	if err := a.AddRule(ctx, "rule-anchor-stall", "Anchor stalled", "OUTBOX_STALL", "HIGH"); err != nil {
		t.Fatalf("add rule: %v", err)
	}
	if err := a.AddRoute(ctx, "route-soc-log", "SOC log sink", "log", "file:///var/log/soc"); err != nil {
		t.Fatalf("add route: %v", err)
	}

	n, err := a.Dispatch(ctx, "rule-anchor-stall", "outbox.stall", "vehicle-9", "evidence outbox stalled")
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	if n < 1 {
		t.Fatalf("expected >=1 delivery from dispatch, got %d", n)
	}

	// Explicit route test: prove a single route fires end-to-end.
	deliveryID, err := a.TestRoute(ctx, "route-soc-log", "synthetic test ping")
	if err != nil {
		t.Fatalf("test route: %v", err)
	}
	if deliveryID <= 0 {
		t.Fatalf("test route returned invalid delivery id %d", deliveryID)
	}
	dels, err := a.RecentDeliveries(ctx, 20)
	if err != nil {
		t.Fatalf("recent deliveries: %v", err)
	}
	var sawTest bool
	for _, d := range dels {
		if d.DeliveryID == deliveryID {
			sawTest = true
			if d.Status != AlertDeliveryDelivered {
				t.Errorf("test delivery not DELIVERED, got %s", d.Status)
			}
		}
	}
	if !sawTest {
		t.Errorf("test delivery not present in delivery log")
	}
}

func TestIncidentCase(t *testing.T) {
	db := openDB(t, realDSN(t))
	defer db.Close()
	ctx := context.Background()
	truncate(t, db, "incident_cases")
	defer truncate(t, db, "incident_cases")

	m := NewIncidentManager(db)
	if err := m.OpenCase(ctx, "INC-001", "Evidence not anchored", "HIGH", "RECONCILE", "batch-lost", "evidence batch missing chain anchor", "soc-eng"); err != nil {
		t.Fatalf("open case: %v", err)
	}
	got, err := m.Get(ctx, "INC-001")
	if err != nil {
		t.Fatalf("get case: %v", err)
	}
	if got.Status != "OPEN" || got.Severity != "HIGH" || got.SourceID != "batch-lost" {
		t.Fatalf("unexpected case state: status=%s sev=%s src=%s", got.Status, got.Severity, got.SourceID)
	}
	if err := m.SetStatus(ctx, "INC-001", "CLOSED"); err != nil {
		t.Fatalf("close case: %v", err)
	}
	closed, _ := m.Get(ctx, "INC-001")
	if closed.Status != "CLOSED" {
		t.Fatalf("expected CLOSED, got %s", closed.Status)
	}
	if open, _ := m.ListOpen(ctx, 10); len(open) != 0 {
		t.Fatalf("expected no open incidents after close, got %d", len(open))
	}
}

func TestAuditExportBundleIndependentlyVerifiable(t *testing.T) {
	db := openDB(t, realDSN(t))
	defer db.Close()
	ctx := context.Background()
	truncate(t, db, "audit_export_bundles")
	defer truncate(t, db, "audit_export_bundles")

	w := NewExportWriter(db)
	records := []ExportRecord{
		{Kind: "device_provisioning", Subject: "vehicle-A", ObjectID: "ev-1", Evidence: "deadbeef", Payload: `{"ok":true}`, Seq: 1},
		{Kind: "ota_install", Subject: "vehicle-B", ObjectID: "ev-2", Evidence: "cafebabe", Payload: `{"ecu":"main"}`, Seq: 2},
		{Kind: "v2x_message", Subject: "vehicle-C", ObjectID: "ev-3", Evidence: "feedface", Seq: 3},
	}
	from := time.Now().Add(-24 * time.Hour)
	to := time.Now()
	bundleBytes, bundle, err := w.BuildBundle(ctx, "BUNDLE-1", "evidence", from, to, records, "signer-1", "signed.dummy")
	if err != nil {
		t.Fatalf("build bundle: %v", err)
	}
	if bundle.Count != 3 {
		t.Fatalf("bundle count: %d", bundle.Count)
	}

	// Independent verification — only the bytes, no DB.
	ok, verified, err := VerifyBundleBytes(bundleBytes)
	if err != nil || !ok {
		t.Fatalf("verify bundle failed: ok=%v err=%v", ok, err)
	}
	if verified.BundleID != "BUNDLE-1" || verified.Count != 3 {
		t.Fatalf("verified bundle fields wrong: id=%s count=%d", verified.BundleID, verified.Count)
	}

	// Tamper detection: corrupt one record and verification must fail.
	tampered := strings.Replace(string(bundleBytes), "vehicle-A", "vehicle-XXX", 1)
	if ok2, _, err2 := VerifyBundleBytes([]byte(tampered)); ok2 {
		t.Fatalf("tampered bundle verified as OK — integrity check broken")
	} else if err2 == nil {
		t.Fatalf("expected error on tampered bundle")
	}

	// Determinism: same input => same manifest digest.
	_, b2, err := w.BuildBundle(ctx, "BUNDLE-2", "evidence", from, to, records, "signer-1", "signed.dummy")
	if err != nil {
		t.Fatalf("build bundle2: %v", err)
	}
	if b2.Manifest.ManifestSHA256 != bundle.Manifest.ManifestSHA256 {
		t.Fatalf("manifest not deterministic: %s vs %s", bundle.Manifest.ManifestSHA256, b2.Manifest.ManifestSHA256)
	}
}

func TestSocSnapshotMetrics(t *testing.T) {
	db := openDB(t, realDSN(t))
	defer db.Close()
	ctx := context.Background()

	soc := New(db, nil)
	text, err := soc.Snapshot(ctx)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if !strings.Contains(text, "# TYPE aegisdrive_evidence_outbox_pending") {
		t.Errorf("metrics snapshot missing outbox pending metric; got:\n%s", text)
	}
	if !strings.Contains(text, "aegisdrive_reconcile_found_issues") {
		t.Errorf("metrics snapshot missing reconcile metric")
	}
	if !strings.Contains(text, "aegisdrive_incident_open") {
		t.Errorf("metrics snapshot missing incident metric")
	}
	fmt.Println(text)
}
