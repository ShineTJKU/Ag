//go:build integration

// RM2-08F Reconnect Reconciliation worker — real-DB integration test.
//
// Proves the Go/Cloud-side reconciliation (R610 / D2 §65) against the real
// operation ledger `offline_dk_use_slots` / `offline_dk_leases` (up90):
//   - a matched dual-receipt pair is persisted RECONCILED and the consumed budget
//     is credited to the lease (remaining_use_count decreases);
//   - a conflicting / forged pair is persisted INVALID (the DISPUTED seed) and is
//     NEVER credited / NEVER auto-setled;
//   - a non-ACTIVE / missing lease rejects the whole batch;
//   - a duplicate re-submit is not double-credited; a lower-counter re-submit is a
//     rollback reject;
//   - exhausting the reconciled budget flips the lease to EXHAUSTED.
//
// The migrations run ONCE (single top-level test), then each scenario is a subtest
// that truncates only the two offline tables so scenarios are isolated without the
// expensive / racy full-schema reset between every one.
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestReconcileOfflineDKRealDB ./internal/application/digitalkeyofflinereconciler/
package digitalkeyofflinereconciler

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/application/digitalkeyoffline"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func reconcileTestDSN() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func resetSchemaR(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatalf("disable fk: %v", err)
	}
	rows, err := db.Query("SHOW TABLES")
	if err != nil {
		t.Fatalf("SHOW TABLES: %v", err)
	}
	var tables []string
	for rows.Next() {
		var tn string
		if err := rows.Scan(&tn); err != nil {
			t.Fatalf("scan table: %v", err)
		}
		tables = append(tables, tn)
	}
	rows.Close()
	for _, tn := range tables {
		if _, err := db.Exec("DROP TABLE IF EXISTS `" + tn + "`"); err != nil {
			t.Fatalf("drop table %s: %v", tn, err)
		}
	}
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=1"); err != nil {
		t.Fatalf("enable fk: %v", err)
	}
}

// resetOfflineTables truncates only the two offline DK tables so a subsequent
// scenario starts clean without a full re-migration.
func resetOfflineTables(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatalf("disable fk: %v", err)
	}
	for _, tbl := range []string{"offline_dk_use_slots", "offline_dk_leases"} {
		if _, err := db.Exec("TRUNCATE TABLE `" + tbl + "`"); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=1"); err != nil {
		t.Fatalf("enable fk: %v", err)
	}
}

func openR(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", reconcileTestDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (aegisdrive-rm2-mysql must be up): %v", err)
	}
	return db
}

func TestReconcileOfflineDKRealDB(t *testing.T) {
	db := openR(t)
	// Full reset + single migration once for the whole package-test.
	resetSchemaR(t, db)
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	t.Run("MatchedPairPersistsReconciled", func(t *testing.T) { scenarioMatched(t, db) })
	t.Run("ConflictingFactsIsInvalidNeverCredit", func(t *testing.T) { scenarioConflict(t, db) })
	t.Run("ForgedDeviceReceiptFailsClosed", func(t *testing.T) { scenarioForged(t, db) })
	t.Run("UnresolvedKeyFailsClosed", func(t *testing.T) { scenarioUnresolvedKey(t, db) })
	t.Run("MissingReceiptRejected", func(t *testing.T) { scenarioMissing(t, db) })
	t.Run("NonActiveLeaseRejectsWholeBatch", func(t *testing.T) { scenarioNonActive(t, db) })
	t.Run("ExhaustsBudgetFlipsLeaseExhausted", func(t *testing.T) { scenarioExhaust(t, db) })
	t.Run("DuplicateSubmitNotDoubleCredited", func(t *testing.T) { scenarioDuplicate(t, db) })
	t.Run("LowerCounterRollbackRejected", func(t *testing.T) { scenarioRollback(t, db) })
}

// insertLease inserts an ACTIVE offline lease and returns the reference Lease
// mirror + a signed-use request fixture.
func insertLease(t *testing.T, db *sql.DB, maxUses int, seqNo uint32, counter uint64) (*ecdsa.PrivateKey, string, digitalkeyoffline.Verdict, digitalkeyoffline.Lease, digitalkeyoffline.OfflineUseRequest) {
	t.Helper()
	now := time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)
	devKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("gen key: %v", err)
	}
	checkpointHex := strings.Repeat("ab", 32)
	leaseID := "L-08F-IT-1"
	binding := sha256.Sum256([]byte("AEGIS-OFFLINE-DK-LEASE\nDEV-1\nVEH-1\nGW-1\n" + checkpointHex))
	bindingHex := hex.EncodeToString(binding[:])
	if _, err := db.Exec(`
		INSERT INTO offline_dk_leases
			(lease_id, device_id, vehicle_id, gateway_id, binding_digest,
			 authority_checkpoint_id, allowed_actions, validity_start, validity_end,
			 remaining_use_count, max_use_count, capability_epoch_at_issue,
			 trust_epoch_at_issue, status)
		VALUES (?, ?, ?, ?, ?, UNHEX(?), '["UNLOCK","LOCK"]',
		        ?, ?, ?, ?, 42, 7, 'ACTIVE')`,
		leaseID, "DEV-1", "VEH-1", "GW-1", "0x"+bindingHex, checkpointHex,
		now.Add(-time.Hour), now.Add(time.Hour), maxUses, maxUses); err != nil {
		t.Fatalf("insert lease: %v", err)
	}
	lease := digitalkeyoffline.Lease{
		LeaseID: leaseID, DeviceID: "DEV-1", VehicleID: "VEH-1", GatewayID: "GW-1",
		BindingDigest: "0x" + bindingHex, AuthorityCheckpointID: "0x" + checkpointHex,
		AllowedActions: []string{"UNLOCK", "LOCK"}, ValidityStart: now.Add(-time.Hour),
		ValidityEnd: now.Add(time.Hour), RemainingUseCount: maxUses, MaxUseCount: maxUses,
		Status: "ACTIVE",
	}
	req := digitalkeyoffline.OfflineUseRequest{
		ProtocolVersion: digitalkeyoffline.ReferenceProtocolVersion, RequestID: "REQ-08F",
		LeaseID: leaseID, SequenceNo: seqNo, Counter: counter,
		DeviceID: "DEV-1", VehicleID: "VEH-1", GatewayID: "GW-1", Action: "UNLOCK",
		Nonce: "nonce-08f", AuthorityCheckpointID: "0x" + checkpointHex,
		PayloadDigest: "0x" + strings.Repeat("cd", 32), RequestedAt: now,
	}
	verdict := digitalkeyoffline.Verdict{Allow: true, ReasonCode: digitalkeyoffline.ReasonOK, LeaseID: leaseID, VerifiedAt: now.Unix()}
	return devKey, leaseID, verdict, lease, req
}

func buildDualReceipt(t *testing.T, devKey *ecdsa.PrivateKey, lease *digitalkeyoffline.Lease, req *digitalkeyoffline.OfflineUseRequest, verdict digitalkeyoffline.Verdict) (*digitalkeyoffline.DeviceReceipt, *digitalkeyoffline.GatewayReceipt) {
	t.Helper()
	dev := &digitalkeyoffline.DeviceReceipt{
		DeviceID: lease.DeviceID, LeaseID: lease.LeaseID, VehicleID: lease.VehicleID,
		GatewayID: lease.GatewayID, Action: req.Action, SequenceNo: req.SequenceNo,
		Counter: req.Counter, Status: "ALLOW", VerifiedAtUnix: verdict.VerifiedAt,
	}
	if err := digitalkeyoffline.SignDeviceReceipt(devKey, dev); err != nil {
		t.Fatalf("sign device receipt: %v", err)
	}
	gw := digitalkeyoffline.GenerateGatewayReceipt(lease.GatewayID, lease, req, verdict)
	return dev, &gw
}

func keyResolver(devKey *ecdsa.PrivateKey) digitalkeyoffline.KeyResolver {
	return func(deviceID string) (*ecdsa.PublicKey, bool) {
		if deviceID == "DEV-1" {
			return &devKey.PublicKey, true
		}
		return nil, false
	}
}

func slotStatus(t *testing.T, db *sql.DB, slotID string) string {
	t.Helper()
	var st string
	if err := db.QueryRow(`SELECT status FROM offline_dk_use_slots WHERE slot_id = ?`, slotID).Scan(&st); err != nil {
		t.Fatalf("read slot status: %v", err)
	}
	return st
}

func leaseState(t *testing.T, db *sql.DB, leaseID string) (int, string) {
	t.Helper()
	var rem int
	var st string
	if err := db.QueryRow(`SELECT remaining_use_count, status FROM offline_dk_leases WHERE lease_id = ?`, leaseID).Scan(&rem, &st); err != nil {
		t.Fatalf("read lease: %v", err)
	}
	return rem, st
}

func now2026() time.Time { return time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC) }

func scenarioMatched(t *testing.T, db *sql.DB) {
	resetOfflineTables(t, db)
	devKey, leaseID, verdict, lease, req := insertLease(t, db, 2, 1, 1)
	dev, gw := buildDualReceipt(t, devKey, &lease, &req, verdict)
	rec := NewWithClock(keyResolver(devKey), now2026)
	res, err := rec.Reconcile(context.Background(), db, ReconcileInput{LeaseID: leaseID, Now: now2026(),
		Slots: []SlotReceipt{{SlotID: "S-08F-1", SequenceNo: req.SequenceNo, Counter: req.Counter,
			RequestedAction: req.Action, DeviceReceipt: dev, GatewayReceipt: gw}}})
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if res.Reconciled != 1 || res.Invalid != 0 {
		t.Fatalf("expected 1 reconciled / 0 invalid, got rec=%d inv=%d", res.Reconciled, res.Invalid)
	}
	if res.Slots[0].Reason != ReasonReconciledMatched {
		t.Fatalf("expected RECONCILED_MATCHED, got %s (%s)", res.Slots[0].Reason, res.Slots[0].Detail)
	}
	if got := slotStatus(t, db, "S-08F-1"); got != "RECONCILED" {
		t.Fatalf("slot status = %s, want RECONCILED", got)
	}
	rem, st := leaseState(t, db, leaseID)
	if rem != 1 || st != "ACTIVE" {
		t.Fatalf("lease rem=%d status=%s, want rem=1 ACTIVE", rem, st)
	}
}

func scenarioConflict(t *testing.T, db *sql.DB) {
	resetOfflineTables(t, db)
	devKey, leaseID, verdict, lease, req := insertLease(t, db, 2, 1, 1)
	dev, _ := buildDualReceipt(t, devKey, &lease, &req, verdict)
	conflictReq := req
	conflictReq.Counter++
	gwConflict := digitalkeyoffline.GenerateGatewayReceipt(lease.GatewayID, &lease, &conflictReq, verdict)
	rec := NewWithClock(keyResolver(devKey), now2026)
	res, err := rec.Reconcile(context.Background(), db, ReconcileInput{LeaseID: leaseID, Now: now2026(),
		Slots: []SlotReceipt{{SlotID: "S-08F-C", SequenceNo: req.SequenceNo, Counter: req.Counter,
			RequestedAction: req.Action, DeviceReceipt: dev, GatewayReceipt: &gwConflict}}})
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if res.Reconciled != 0 || res.Invalid != 1 {
		t.Fatalf("expected 0 rec / 1 inv, got rec=%d inv=%d", res.Reconciled, res.Invalid)
	}
	if res.Slots[0].Reason != ReasonInvalidFactsConflict {
		t.Fatalf("expected INVALID_RECEIPT_FACTS_CONFLICT, got %s", res.Slots[0].Reason)
	}
	if got := slotStatus(t, db, "S-08F-C"); got != "INVALID" {
		t.Fatalf("slot status = %s, want INVALID", got)
	}
	rem, st := leaseState(t, db, leaseID)
	if rem != 2 || st != "ACTIVE" {
		t.Fatalf("dispute must not credit: rem=%d status=%s, want 2 ACTIVE", rem, st)
	}
}

func scenarioForged(t *testing.T, db *sql.DB) {
	resetOfflineTables(t, db)
	devKey, leaseID, verdict, lease, req := insertLease(t, db, 2, 1, 1)
	otherKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	dev, gw := buildDualReceipt(t, otherKey, &lease, &req, verdict) // wrong key
	rec := NewWithClock(keyResolver(devKey), now2026)
	res, err := rec.Reconcile(context.Background(), db, ReconcileInput{LeaseID: leaseID, Now: now2026(),
		Slots: []SlotReceipt{{SlotID: "S-08F-F", SequenceNo: req.SequenceNo, Counter: req.Counter,
			RequestedAction: req.Action, DeviceReceipt: dev, GatewayReceipt: gw}}})
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if res.Invalid != 1 || res.Slots[0].Reason != ReasonInvalidDeviceBad {
		t.Fatalf("expected INVALID_DEVICE_RECEIPT_BAD, got %s", res.Slots[0].Reason)
	}
	if got := slotStatus(t, db, "S-08F-F"); got != "INVALID" {
		t.Fatalf("slot status = %s, want INVALID", got)
	}
}

func scenarioUnresolvedKey(t *testing.T, db *sql.DB) {
	resetOfflineTables(t, db)
	_, leaseID, verdict, lease, req := insertLease(t, db, 2, 1, 1)
	skipKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	dev, gw := buildDualReceipt(t, skipKey, &lease, &req, verdict)
	noResolve := func(string) (*ecdsa.PublicKey, bool) { return nil, false }
	rec := NewWithClock(noResolve, now2026)
	res, err := rec.Reconcile(context.Background(), db, ReconcileInput{LeaseID: leaseID, Now: now2026(),
		Slots: []SlotReceipt{{SlotID: "S-08F-K", SequenceNo: req.SequenceNo, Counter: req.Counter,
			RequestedAction: req.Action, DeviceReceipt: dev, GatewayReceipt: gw}}})
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if res.Invalid != 1 || res.Slots[0].Reason != ReasonInvalidKeyUnresolved {
		t.Fatalf("expected INVALID_DEVICE_KEY_UNRESOLVED, got %s", res.Slots[0].Reason)
	}
	rem, _ := leaseState(t, db, leaseID)
	if rem != 2 {
		t.Fatalf("unresolved key must not credit: rem=%d", rem)
	}
}

func scenarioMissing(t *testing.T, db *sql.DB) {
	resetOfflineTables(t, db)
	_, leaseID, verdict, lease, req := insertLease(t, db, 2, 1, 1)
	_ = verdict
	_ = lease
	_ = req
	// nil resolver is fine here because the missing-receipt check fires before the
	// resolver is consulted (fail-closed ordering in reconcileSlot).
	rec := NewWithClock(nil, now2026)
	res, err := rec.Reconcile(context.Background(), db, ReconcileInput{LeaseID: leaseID, Now: now2026(),
		Slots: []SlotReceipt{{SlotID: "S-08F-M", SequenceNo: req.SequenceNo, Counter: req.Counter,
			RequestedAction: req.Action, DeviceReceipt: nil, GatewayReceipt: nil}}})
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if res.Invalid != 1 || res.Slots[0].Reason != ReasonInvalidReceiptMissing {
		t.Fatalf("expected INVALID_RECEIPT_MISSING, got %s", res.Slots[0].Reason)
	}
}

func scenarioNonActive(t *testing.T, db *sql.DB) {
	resetOfflineTables(t, db)
	devKey, leaseID, verdict, lease, req := insertLease(t, db, 2, 1, 1)
	dev, gw := buildDualReceipt(t, devKey, &lease, &req, verdict)
	if _, err := db.Exec(`UPDATE offline_dk_leases SET status='REVOKED' WHERE lease_id = ?`, leaseID); err != nil {
		t.Fatalf("revoke lease: %v", err)
	}
	rec := NewWithClock(keyResolver(devKey), now2026)
	res, err := rec.Reconcile(context.Background(), db, ReconcileInput{LeaseID: leaseID, Now: now2026(),
		Slots: []SlotReceipt{{SlotID: "S-08F-R", SequenceNo: req.SequenceNo, Counter: req.Counter,
			RequestedAction: req.Action, DeviceReceipt: dev, GatewayReceipt: gw}}})
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if res.Invalid != 1 || res.Slots[0].Reason != ReasonInvalidSlotRejected {
		t.Fatalf("expected INVALID_SLOT_REJECTED, got %s", res.Slots[0].Reason)
	}
	if got := slotStatus(t, db, "S-08F-R"); got != "INVALID" {
		t.Fatalf("slot status = %s, want INVALID", got)
	}
}

func scenarioExhaust(t *testing.T, db *sql.DB) {
	resetOfflineTables(t, db)
	devKey, leaseID, verdict, lease, req := insertLease(t, db, 1, 1, 1)
	dev, gw := buildDualReceipt(t, devKey, &lease, &req, verdict)
	rec := NewWithClock(keyResolver(devKey), now2026)
	res, err := rec.Reconcile(context.Background(), db, ReconcileInput{LeaseID: leaseID, Now: now2026(),
		Slots: []SlotReceipt{{SlotID: "S-08F-X", SequenceNo: req.SequenceNo, Counter: req.Counter,
			RequestedAction: req.Action, DeviceReceipt: dev, GatewayReceipt: gw}}})
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if res.Reconciled != 1 || res.LeaseStatus != "EXHAUSTED" || res.RemainingUses != 0 {
		t.Fatalf("expected EXHAUSTED rem=0, got status=%s rem=%d", res.LeaseStatus, res.RemainingUses)
	}
}

func scenarioDuplicate(t *testing.T, db *sql.DB) {
	resetOfflineTables(t, db)
	devKey, leaseID, verdict, lease, req := insertLease(t, db, 2, 1, 1)
	dev, gw := buildDualReceipt(t, devKey, &lease, &req, verdict)
	rec := NewWithClock(keyResolver(devKey), now2026)
	batch := ReconcileInput{LeaseID: leaseID, Now: now2026(), Slots: []SlotReceipt{{SlotID: "S-08F-DD",
		SequenceNo: req.SequenceNo, Counter: req.Counter, RequestedAction: req.Action,
		DeviceReceipt: dev, GatewayReceipt: gw}}}
	res1, err := rec.Reconcile(context.Background(), db, batch)
	if err != nil {
		t.Fatalf("reconcile1: %v", err)
	}
	if res1.Reconciled != 1 {
		t.Fatalf("first submit expected 1 credited, got %d", res1.Reconciled)
	}
	rem1, _ := leaseState(t, db, leaseID)
	res2, err := rec.Reconcile(context.Background(), db, batch)
	if err != nil {
		t.Fatalf("reconcile2: %v", err)
	}
	if res2.Reconciled > 0 {
		t.Fatalf("duplicate re-submit must not double credit, got %d", res2.Reconciled)
	}
	rem2, _ := leaseState(t, db, leaseID)
	if rem2 != rem1 {
		t.Fatalf("remaining changed on duplicate: rem1=%d rem2=%d", rem1, rem2)
	}
}

func scenarioRollback(t *testing.T, db *sql.DB) {
	resetOfflineTables(t, db)
	devKey, leaseID, verdict, lease, req := insertLease(t, db, 3, 1, 1)
	dev1, gw1 := buildDualReceipt(t, devKey, &lease, &req, verdict)
	rec := NewWithClock(keyResolver(devKey), now2026)
	if _, err := rec.Reconcile(context.Background(), db, ReconcileInput{LeaseID: leaseID, Now: now2026(),
		Slots: []SlotReceipt{{SlotID: "S-08F-1", SequenceNo: 1, Counter: 1, RequestedAction: "UNLOCK",
			DeviceReceipt: dev1, GatewayReceipt: gw1}}}); err != nil {
		t.Fatalf("reconcile slot1: %v", err)
	}
	req2 := req
	req2.SequenceNo = 2
	dev2, gw2 := buildDualReceipt(t, devKey, &lease, &req2, verdict) // counter still 1
	res2, err := rec.Reconcile(context.Background(), db, ReconcileInput{LeaseID: leaseID, Now: now2026(),
		Slots: []SlotReceipt{{SlotID: "S-08F-2", SequenceNo: 2, Counter: 1, RequestedAction: "UNLOCK",
			DeviceReceipt: dev2, GatewayReceipt: gw2}}})
	if err != nil {
		t.Fatalf("reconcile slot2: %v", err)
	}
	if res2.Slots[0].Reason != ReasonInvalidSlotRejected {
		t.Fatalf("expected slot-level reject for lower/equal counter, got %s", res2.Slots[0].Reason)
	}
	rem, _ := leaseState(t, db, leaseID)
	if rem != 2 {
		t.Fatalf("rollback slot must not credit: rem=%d want 2", rem)
	}
}
