//go:build integration

// RM2-05A (task rm2-05a) production ContextualRisk RiskPort adapter real-DB
// verification. SQLRiskAdapter reads the domain's risk_policies metadata source,
// computes the baseline risk score/level, persists an append-only risk_snapshots
// row, and returns the RiskState input for AuthorizeTyped step 8 (never a
// fabricated LOW).
//
// Requires migration up84 in the test DB (run TestUp84RealDB first or rely on
// the persistent aegisdrive_rm2_test database already carrying the RM2 chain).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestSQLRiskAdapterRealDB ./internal/authorityruntime/
package authorityruntime

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/authorization"
)

func riskAdapterDSN() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func seedRiskPolicy(t *testing.T, db *sql.DB, policyID, domain string, version int64, enabled int, baseScore float64) {
	t.Helper()
	if _, err := db.Exec(`
INSERT INTO risk_policies (policy_id, domain, policy_version, engine, base_score, enabled)
VALUES (?, ?, ?, 'baseline', ?, ?)`,
		policyID, domain, version, baseScore, enabled); err != nil {
		t.Fatalf("seed risk_policy %s: %v", policyID, err)
	}
}

func countRiskSnapshots(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM risk_snapshots`).Scan(&n); err != nil {
		t.Fatalf("count risk_snapshots: %v", err)
	}
	return n
}

func TestSQLRiskAdapterRealDB(t *testing.T) {
	db, err := sql.Open("mysql", riskAdapterDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}

	// Fail-closed guardrail: the up84 tables must exist, or the test announces it
	// (never silently fabricate a pass against a missing schema).
	ctx := context.Background()
	if _, err := db.Exec(`SELECT 1 FROM risk_policies LIMIT 0`); err != nil {
		t.Fatalf("risk_policies missing (run migration up84 first): %v", err)
	}
	if _, err := db.Exec(`SELECT 1 FROM risk_snapshots LIMIT 0`); err != nil {
		t.Fatalf("risk_snapshots missing (run migration up84 first): %v", err)
	}
	if _, err := db.Exec(`DELETE FROM risk_snapshots`); err != nil {
		t.Fatalf("clear risk_snapshots: %v", err)
	}
	if _, err := db.Exec(`DELETE FROM risk_policies`); err != nil {
		t.Fatalf("clear risk_policies: %v", err)
	}

	adapter := &SQLRiskAdapter{DB: db}

	// 1. Fail-closed: a domain with NO risk policy -> ErrAuthorityUnavailable
	// (BLOCKED), NEVER default-LOW.
	if _, err := adapter.Evaluate(ctx, "actor-1", "ota", authorization.ActionOTAPermitIssue); !errors.Is(err, ErrAuthorityUnavailable) {
		t.Fatalf("no-policy domain must fail closed with ErrAuthorityUnavailable, got %v", err)
	}

	// 2. Fail-closed: a disabled policy -> ErrAuthorityUnavailable.
	seedRiskPolicy(t, db, "pol-disabled", "v2x", 1, 0, 0.0)
	if _, err := adapter.Evaluate(ctx, "actor-1", "v2x", authorization.ActionV2XAllocate); !errors.Is(err, ErrAuthorityUnavailable) {
		t.Fatalf("disabled policy must fail closed with ErrAuthorityUnavailable, got %v", err)
	}
	if _, err := db.Exec(`DELETE FROM risk_policies`); err != nil {
		t.Fatalf("clear risk_policies: %v", err)
	}

	// 3. Enabled OTA policy, base_score=0, default thresholds
	// (med=0.3333 high=0.6667 crit=0.9). OTA_RELEASE_PROPOSE tier=0.30
	// -> score 0.30 -> LOW. Proof the port returns a REAL scored input from a
	// REAL policy source and persists an append-only snapshot.
	seedRiskPolicy(t, db, "pol-ota", "ota", 1, 1, 0.0)
	before := countRiskSnapshots(t, db)
	st, err := adapter.Evaluate(ctx, "actor-ota", "ota", authorization.ActionOTAReleasePropose)
	if err != nil {
		t.Fatalf("ota evaluate: %v", err)
	}
	if st.Score < 0.29 || st.Score > 0.31 {
		t.Fatalf("ota score -> %.4f, want ~0.3000", st.Score)
	}
	if st.Policy == "" || st.Version != 1 {
		t.Fatalf("ota RiskState -> %+v, want non-empty policy + version 1", st)
	}
	after := countRiskSnapshots(t, db)
	if after != before+1 {
		t.Fatalf("append-only: expected %d risk_snapshot rows, got %d", before+1, after)
	}
	// The persisted row matches the returned level.
	var persistedLevel string
	var persistedScore float64
	if err := db.QueryRow(
		`SELECT level, score FROM risk_snapshots WHERE risk_snapshot_id = (SELECT MAX(risk_snapshot_id) FROM risk_snapshots)`).
		Scan(&persistedLevel, &persistedScore); err != nil {
		t.Fatalf("read persisted risk_snapshot: %v", err)
	}
	if persistedLevel != "LOW" {
		t.Fatalf("persisted level -> %s, want LOW", persistedLevel)
	}

	// 4. Level escalation across the shared engine: DK_OFFLINE_USE tier=0.70 and
	// CRITICAL tier=0.70 base=0.30 -> clamp 1.0 -> CRITICAL.
	seedRiskPolicy(t, db, "pol-dk", "digital_key", 1, 1, 0.0)
	stHigh, err := adapter.Evaluate(ctx, "actor-dk", "digital_key", authorization.ActionDKOfflineUse)
	if err != nil {
		t.Fatalf("dk evaluate: %v", err)
	}
	if levelFor(stHigh.Score, 0.3333, 0.6667, 0.9) != "HIGH" {
		t.Fatalf("dk_offline_use level -> %s, want HIGH", levelFor(stHigh.Score, 0.3333, 0.6667, 0.9))
	}
	seedRiskPolicy(t, db, "pol-dk2", "digital_key", 2, 1, 0.30)
	stCrit, err := adapter.Evaluate(ctx, "actor-dk", "digital_key", authorization.ActionDKOfflineUse)
	if err != nil {
		t.Fatalf("dk crit evaluate: %v", err)
	}
	if levelFor(stCrit.Score, 0.3333, 0.6667, 0.9) != "CRITICAL" {
		t.Fatalf("clamped score level -> %s, want CRITICAL", levelFor(stCrit.Score, 0.3333, 0.6667, 0.9))
	}

	// 5. Nil DB fails closed.
	if _, err := (&SQLRiskAdapter{DB: nil}).Evaluate(ctx, "x", "ota", authorization.ActionOTAPermitIssue); !errors.Is(err, ErrAuthorityUnavailable) {
		t.Fatalf("nil-DB adapter must fail closed with ErrAuthorityUnavailable, got %v", err)
	}
}
