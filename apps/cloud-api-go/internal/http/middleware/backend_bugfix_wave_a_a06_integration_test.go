//go:build integration

// BACKEND-BUGFIX-WAVE-A A06 (GOV-AUTHZ-03): JWT revocation must be DURABLE —
// a revoked token stays revoked after a process restart. The durable store
// (revoked_tokens, migration 109) is wired via InitTokenRevocationStore; the
// in-memory cache is write-through only, so a fresh process (empty cache) falls
// back to the DB read.
//
// Real MySQL (aegisdrive_rm2_test). SERIAL (-p 1).
package middleware

import (
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func a06DSN() string {
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func TestA06TokenRevocationPersistsAcrossRestart_RealDB(t *testing.T) {
	db, err := sql.Open("mysql", a06DSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (aegisdrive-rm2-mysql :33308): %v", err)
	}
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	// Ensure migration 109 exists (revoked_tokens table).
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'revoked_tokens'").Scan(&n); err != nil {
		t.Fatalf("check revoked_tokens table: %v", err)
	}
	if n != 1 {
		t.Fatalf("migration 109 must create revoked_tokens table")
	}

	_, _ = db.Exec("DELETE FROM revoked_tokens")
	t.Cleanup(func() { _, _ = db.Exec("DELETE FROM revoked_tokens") })

	// Wire the durable store (production startup path).
	InitTokenRevocationStore(db)

	// Revoke a jti valid for another hour.
	revokedJTI := "a06-revoked-jti"
	future := time.Now().Add(time.Hour)
	RevokeToken(revokedJTI, future)

	// 1. Revoked and still within validity -> true.
	if !IsTokenRevoked(revokedJTI) {
		t.Fatal("revoked jti must be reported revoked")
	}
	// 2. A never-revoked jti -> false.
	if IsTokenRevoked("a06-never-revoked") {
		t.Fatal("never-revoked jti must not be reported revoked")
	}
	// 3. The row is actually persisted in MySQL.
	var rowCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM revoked_tokens WHERE jti = ?", revokedJTI).Scan(&rowCount); err != nil {
		t.Fatalf("read persisted row: %v", err)
	}
	if rowCount != 1 {
		t.Fatal("revoked jti must be persisted in revoked_tokens")
	}

	// 4. Simulate a process restart: the in-memory cache is empty again, only
	// the DB survives. IsTokenRevoked must STILL return true (durable read).
	revokedTokensMu.Lock()
	revokedTokens = make(map[string]time.Time)
	revokedTokensMu.Unlock()

	if !IsTokenRevoked(revokedJTI) {
		t.Fatal("revoked jti must survive a restart (durable DB read)")
	}

	// 5. Re-init (as a restarted process would) and confirm again.
	InitTokenRevocationStore(db)
	if !IsTokenRevoked(revokedJTI) {
		t.Fatal("revoked jti must still be revoked after re-init")
	}

	// 6. An already-expired revocation is not reported as revoked (natural
	// expiry dominates; JWT validation would reject the token anyway).
	pastJTI := "a06-expired-jti"
	RevokeToken(pastJTI, time.Now().Add(-time.Minute))
	if IsTokenRevoked(pastJTI) {
		t.Fatal("expired revocation must not be reported revoked")
	}
}
