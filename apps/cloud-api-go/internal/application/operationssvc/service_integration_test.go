//go:build integration

package operationssvc

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

const defaultTestDSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"

func testDSN() string {
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return defaultTestDSN
}

// TestOperationsServiceRealDB proves the operations ledger (Create -> legal
// transitions -> GetByID with stage refs) works against a real MySQL.
func TestOperationsServiceRealDB(t *testing.T) {
	db, err := sql.Open("mysql", testDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}

	// Reset schema + run the full migration chain so operations exists.
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatalf("disable fk checks: %v", err)
	}
	rows, err := db.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE()")
	if err != nil {
		t.Fatalf("list tables: %v", err)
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
		if _, err := db.Exec("DROP TABLE IF EXISTS " + tn); err != nil {
			t.Fatalf("drop %s: %v", tn, err)
		}
	}
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=1"); err != nil {
		t.Fatalf("re-enable fk checks: %v", err)
	}
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	svc := NewService()
	ctx := context.Background()
	opID := "0000000000000000000000000000000000000000000000000000000000000021"

	if err := svc.Create(ctx, db, opID, "OTA", "vehicle-v1"); err != nil {
		t.Fatalf("create: %v", err)
	}
	op, _, err := svc.GetByID(ctx, db, opID)
	if err != nil {
		t.Fatalf("get after create: %v", err)
	}
	if op.Status != StatusRequested {
		t.Fatalf("expected REQUESTED, got %s", op.Status)
	}

	for _, s := range []string{StatusExecuting, StatusEvidenced, StatusCompleted} {
		if err := svc.Transition(ctx, db, opID, s); err != nil {
			t.Fatalf("transition to %s: %v", s, err)
		}
	}
	op, _, err = svc.GetByID(ctx, db, opID)
	if err != nil {
		t.Fatalf("get after transitions: %v", err)
	}
	if op.Status != StatusCompleted {
		t.Fatalf("expected COMPLETED, got %s", op.Status)
	}
	if op.TerminalAt == nil {
		t.Fatal("terminal operation must have terminal_at set")
	}

	if err := svc.Transition(ctx, db, opID, StatusRequested); err == nil {
		t.Fatal("backward transition must be rejected fail-closed")
	}

	if _, _, err := svc.GetByID(ctx, db, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err == nil {
		t.Fatal("expected ErrNotFound for unknown operation_id")
	}
}