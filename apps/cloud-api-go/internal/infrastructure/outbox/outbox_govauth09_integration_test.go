//go:build integration

// PRE-CPDL-GOVAUTH-09 (TASK-09): the outbox worker's SubjectAuthorization
// writeback promotes governance_authorization_grants to ACTIVE ONLY on a
// real ANCHORED receipt; a failed receipt marks FAILED; anything else keeps
// the grant PENDING_CHAIN (never ACTIVE).
package outbox

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/infrastructure/besu"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func t9OutboxDSN() string {
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func t9SeedGrant(t *testing.T, db *sql.DB, grantID string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO governance_authorization_grants
		(grant_id, subject_type, subject_id, domain, state, chain_status, granted_at)
		VALUES (?, 'publisher', 'veh-x', 'publisher', 'PENDING_CHAIN', 'PENDING', NOW())`, grantID); err != nil {
		t.Fatalf("seed grant: %v", err)
	}
}

func TestGovernanceGrant_AnchoredReceipt_PromotesActive(t *testing.T) {
	db, err := sql.Open("mysql", t9OutboxDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	_, _ = db.Exec("DELETE FROM governance_authorization_grants")
	_, _ = db.Exec("DELETE FROM governance_anchor_outbox")

	w := &Worker{db: db}
	ctx := context.Background()

	// ANCHORED receipt -> ACTIVE with tx_hash + block_number
	g1 := "GOV-PUB-anchored"
	t9SeedGrant(t, db, g1)
	w.writebackBusinessState(ctx, Entry{SubjectType: SubjectAuthorization, SubjectID: g1},
		StatusAnchored, &besu.TxReceipt{Hash: "0xREAL", BlockNumber: "0x64"})
	var state, cs, tx string
	var bn sql.NullInt64
	if err := db.QueryRowContext(ctx, "SELECT state, chain_status, COALESCE(chain_tx_hash,''), chain_block_number FROM governance_authorization_grants WHERE grant_id = ?", g1).Scan(&state, &cs, &tx, &bn); err != nil {
		t.Fatalf("read grant: %v", err)
	}
	if state != "ACTIVE" || cs != "ANCHORED" || tx != "0xREAL" || !bn.Valid || bn.Int64 <= 0 {
		t.Fatalf("anchored grant must be ACTIVE/ANCHORED with tx+block, got %s/%s/%s/%v", state, cs, tx, bn)
	}

	// FAILED receipt -> FAILED (never ACTIVE)
	g2 := "GOV-PUB-failed"
	t9SeedGrant(t, db, g2)
	w.writebackBusinessState(ctx, Entry{SubjectType: SubjectAuthorization, SubjectID: g2},
		StatusFailed, &besu.TxReceipt{Hash: "0xREVERT"})
	if err := db.QueryRowContext(ctx, "SELECT state FROM governance_authorization_grants WHERE grant_id = ?", g2).Scan(&state); err != nil {
		t.Fatalf("read grant2: %v", err)
	}
	if state != "FAILED" {
		t.Fatalf("failed receipt must mark FAILED, got %s", state)
	}

	// PENDING_RECEIPT -> state stays PENDING_CHAIN (never ACTIVE)
	g3 := "GOV-PUB-pending"
	t9SeedGrant(t, db, g3)
	w.writebackBusinessState(ctx, Entry{SubjectType: SubjectAuthorization, SubjectID: g3},
		StatusPendingReceipt, nil)
	if err := db.QueryRowContext(ctx, "SELECT state FROM governance_authorization_grants WHERE grant_id = ?", g3).Scan(&state); err != nil {
		t.Fatalf("read grant3: %v", err)
	}
	if state != "PENDING_CHAIN" {
		t.Fatalf("pending receipt must keep PENDING_CHAIN, got %s", state)
	}
}