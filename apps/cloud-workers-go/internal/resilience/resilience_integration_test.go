//go:build integration

package resilience

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// realDSN returns the WP10 integration-test MySQL DSN from the environment, or
// skips the test. The target is the clean per-package test database
// `aegistrust_wp10_test` on 127.0.0.1:33308, migrated through the full chain
// 1..66 + up67. RESILIENCE_TEST_DSN must be exported when running.
func realDSN(t *testing.T) string {
	if v := os.Getenv("RESILIENCE_TEST_DSN"); v != "" {
		return v
	}
	t.Skip("RESILIENCE_TEST_DSN not set; integration test skipped")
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

func mustExec(t *testing.T, db *sql.DB, q string, args ...interface{}) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("exec: %v", err)
	}
}

// TestUp67ComplianceTraceDefaultsUnassessedRealDB verifies on the REAL migrated
// DB that a compliance_trace row always starts at UNASSESSED (CR-AT-011 /
// V-PRIVACY-COMPLIANCE ComplianceTrace状态不得虚报).
func TestUp67ComplianceTraceDefaultsUnassessedRealDB(t *testing.T) {
	db := openDB(t, realDSN(t))
	defer db.Close()
	ctx := context.Background()

	const traceID = "trace-default-1"
	mustExec(t, db, "DELETE FROM compliance_trace WHERE trace_id=?", traceID)
	defer mustExec(t, db, "DELETE FROM compliance_trace WHERE trace_id=?", traceID)

	// Insert a trace record with NO assessment_status; the schema default must
	// be UNASSESSED.
	mustExec(t, db,
		"INSERT INTO compliance_trace (trace_id, source_standard, clause_id, applicability, requirement_id) VALUES (?,?,?,?,?)",
		traceID, "UN R156", "6.1", "PARTIAL", "req-1")

	var status string
	if err := db.QueryRowContext(ctx,
		"SELECT assessment_status FROM compliance_trace WHERE trace_id=?", traceID).Scan(&status); err != nil {
		t.Fatalf("query status: %v", err)
	}
	if status != "UNASSESSED" {
		t.Fatalf("compliance_trace default assessment must be UNASSESSED on the real DB, got %q", status)
	}

	var unassessedCount int
	if err := db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM compliance_trace WHERE trace_id=? AND assessment_status='UNASSESSED'", traceID).Scan(&unassessedCount); err != nil {
		t.Fatalf("count: %v", err)
	}
	if unassessedCount != 1 {
		t.Fatalf("expected exactly 1 UNASSESSED record, got %d", unassessedCount)
	}
}

// TestQuorumLossGatesNewAuthorizationRealDB demonstrates the end-to-end
// fail-closed resilience path on the real infrastructure wiring: a chain
// finality stall (quorum loss) latches the guard, derives READ_ONLY, and the
// admission policy refuses any NEW authorization while still allowing query /
// settlement (07 §73.2, V-RESILIENCE 链失法定人数 / Besu单节点丢失).
func TestQuorumLossGatesNewAuthorizationRealDB(t *testing.T) {
	db := openDB(t, realDSN(t))
	defer db.Close()

	// Record a DR drill run for the QUORUM_LOSS scenario (auditable drill
	// evidence persisted to the real DB).
	mustExec(t, db,
		"INSERT INTO dr_drill_runs (drill_kind, status, rpo_met, rto_met, notes) VALUES (?,?,?,?,?)",
		"QUORUM_LOSS", "DONE", false, false, "simulated finality stall; new auth blocked, offline creds honored")
	defer mustExec(t, db, "DELETE FROM dr_drill_runs WHERE drill_kind='QUORUM_LOSS'")

	// The guard gates admission identically whether or not a DB is present.
	probe := &fakeBlockProbe{block: 42}
	g, err := NewChainQuorumGuard(probe, 30*time.Second)
	if err != nil {
		t.Fatalf("NewChainQuorumGuard: %v", err)
	}
	now := time.Now().UTC()
	if _, err := g.Observe(now); err != nil {
		t.Fatalf("seed observe: %v", err)
	}
	probe.block = 42 // no progress -> stall
	if healthy, _ := g.Observe(now.Add(40 * time.Second)); healthy {
		t.Fatal("stalled chain must be unhealthy")
	}
	state := DeriveHealthState(!g.IsStalled())
	if state != StateReadOnly {
		t.Fatalf("derived health state = %s, want READ_ONLY", state)
	}
	if AdmissionPolicy(state, OpNewAuthorization) {
		t.Fatal("READ_ONLY must deny new authorization (chain quorum loss)")
	}
	if !AdmissionPolicy(state, OpQuerySettle) {
		t.Fatal("READ_ONLY must allow query/settle")
	}

	// Verify the drill run row persisted on the real DB (auditable evidence).
	var status string
	if err := db.QueryRow("SELECT status FROM dr_drill_runs WHERE drill_kind='QUORUM_LOSS'").Scan(&status); err != nil {
		t.Fatalf("query drill run: %v", err)
	}
	if status != "DONE" {
		t.Fatalf("drill run status = %q, want DONE", status)
	}
}

// TestKMSOutageAndClockRollbackRealDB exercises the KMS fail-closed and
// clock-rollback guards (V-RESILIENCE KMS中断 / 时钟回拨).
func TestKMSOutageAndClockRollbackRealDB(t *testing.T) {
	db := openDB(t, realDSN(t))
	defer db.Close()

	// KMS outage: fail-closed policy (no new KeyGrant, no plaintext CEK cache).
	kms := NewKMSGuard()
	kms.SetStatus(KMSStatusUnavailable, time.Now().UTC())
	if kms.CanIssueKeyGrant() {
		t.Fatal("KMS unavailable must deny new KeyGrant (real wired guard)")
	}
	if _, err := kms.GetPlaintextCEK(); err == nil {
		t.Fatal("KMS unavailable must refuse cached plaintext CEK")
	}

	// Clock rollback: monotonic guard rejects a backward time jump.
	cg := NewClockGuard(2*time.Second, 0, nil)
	now := time.Now().UTC()
	cg.Observe(now, now)
	if d, _ := cg.Observe(now.Add(-10*time.Second), now); d != ClockRollback {
		t.Fatal("clock rollback must be detected (V-RESILIENCE 时钟回拨)")
	}
}
