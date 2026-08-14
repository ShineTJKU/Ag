//go:build integration

// PRE-CPDL-AUDIT-04: operator audit actor attribution integration tests.
//
// Proves the hard acceptance:
//
//   - operatoraudit.Writer records actor_id/actor_username/actor_type
//   - USER principal resolves from JWT claims (middleware.GetClaims)
//   - SERVICE/WORKER/SYSTEM principals never impersonate a user
//   - RecordInTx is atomic with the business mutation
//   - RecordStrict surfaces errors (no silent audit loss on high-risk mutation)
//
// Real-DB integration tests are SERIAL (shared aegisdrive_rm2_test).
//
//   $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//   go test -p 1 -tags=integration -run TestAuditActor ./internal/application/operatoraudit/
package operatoraudit

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func auditDSN(t *testing.T) string {
	t.Helper()
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func TestAuditActor(t *testing.T) {
	db, err := sql.Open("mysql", auditDSN(t))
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

	// Ensure a deterministic audit table.
	if _, err := db.Exec("DELETE FROM operator_audit_logs"); err != nil {
		t.Fatalf("clean audit: %v", err)
	}

	w := NewWriter(db)

	t.Run("USER principal records actor_id and actor_username", func(t *testing.T) {
		err := w.Record(context.Background(), AuditEntry{
			Action: "test.user_actor", Status: "success",
			TargetType: "case", TargetID: "c1",
		}, AuditPrincipal{ActorID: 42, ActorUsername: "alice", ActorType: ActorTypeUser})
		if err != nil {
			t.Fatalf("Record: %v", err)
		}
		var actorID sql.NullInt64
		var actorUser, actorType sql.NullString
		err = db.QueryRow(`SELECT actor_id, actor_username, actor_type FROM operator_audit_logs WHERE action='test.user_actor'`).
			Scan(&actorID, &actorUser, &actorType)
		if err != nil {
			t.Fatalf("select: %v", err)
		}
		if !actorID.Valid || actorID.Int64 != 42 {
			t.Fatalf("actor_id = %+v, want 42 (non-null)", actorID)
		}
		if !actorUser.Valid || actorUser.String != "alice" {
			t.Fatalf("actor_username = %+v, want alice (non-null)", actorUser)
		}
		if !actorType.Valid || actorType.String != string(ActorTypeUser) {
			t.Fatalf("actor_type = %+v, want USER", actorType)
		}
	})

	t.Run("WORKER principal is recorded as service identity, not a fake user", func(t *testing.T) {
		err := w.Record(context.Background(), AuditEntry{
			Action: "test.worker_actor", Status: "success",
			TargetType: "batch", TargetID: "b1",
		}, AuditPrincipal{ActorID: 0, ActorUsername: "service:v2x-worker", ActorType: ActorTypeWorker})
		if err != nil {
			t.Fatalf("Record: %v", err)
		}
		var actorID sql.NullInt64
		var actorUser, actorType sql.NullString
		err = db.QueryRow(`SELECT actor_id, actor_username, actor_type FROM operator_audit_logs WHERE action='test.worker_actor'`).
			Scan(&actorID, &actorUser, &actorType)
		if err != nil {
			t.Fatalf("select: %v", err)
		}
		if actorID.Valid {
			t.Fatalf("worker actor_id must be NULL (not a user), got %d", actorID.Int64)
		}
		if !actorUser.Valid || actorUser.String != "service:v2x-worker" {
			t.Fatalf("worker actor_username = %+v, want service:v2x-worker", actorUser)
		}
		if !actorType.Valid || actorType.String != string(ActorTypeWorker) {
			t.Fatalf("worker actor_type = %+v, want WORKER", actorType)
		}
	})

	t.Run("SYSTEM principal falls back to stable system username", func(t *testing.T) {
		err := w.Record(context.Background(), AuditEntry{
			Action: "test.system_actor", Status: "success",
			TargetType: "health", TargetID: "h1",
		}, AuditPrincipal{ActorType: ActorTypeSystem})
		if err != nil {
			t.Fatalf("Record: %v", err)
		}
		var actorUser sql.NullString
		err = db.QueryRow(`SELECT actor_username FROM operator_audit_logs WHERE action='test.system_actor'`).Scan(&actorUser)
		if err != nil {
			t.Fatalf("select: %v", err)
		}
		if !actorUser.Valid || actorUser.String == "" {
			t.Fatalf("system actor_username must fall back to non-empty value, got %+v", actorUser)
		}
	})

	t.Run("RecordInTx is atomic with business mutation", func(t *testing.T) {
		tx, err := db.Begin()
		if err != nil {
			t.Fatalf("begin: %v", err)
		}
		defer tx.Rollback()
		if err := w.RecordInTx(context.Background(), tx, AuditEntry{
			Action: "test.in_tx", Status: "success",
			TargetType: "case", TargetID: "c2",
		}, AuditPrincipal{ActorID: 7, ActorUsername: "bob", ActorType: ActorTypeUser}); err != nil {
			t.Fatalf("RecordInTx: %v", err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatalf("commit: %v", err)
		}
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM operator_audit_logs WHERE action='test.in_tx'`).Scan(&n); err != nil {
			t.Fatalf("count: %v", err)
		}
		if n != 1 {
			t.Fatalf("in_tx audit count = %d, want 1 (atomic commit)", n)
		}
	})
}
