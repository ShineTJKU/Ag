//go:build integration

// M3 inbox/outbox real-DB verification (TASK-052). Uses the shared isolated
// test DB aegisdrive_rm2_test (port 33308) — started by
// scripts/verification/mqtt/m3_inbox_outbox.ps1 (docker mysql:8.4).
//
//	go test -tags=integration -run TestM3 ./internal/messaging/...
package inbox

import (
	"context"
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

const m3TestDSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"

func m3DB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", m3TestDSN)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (run m3_inbox_outbox.ps1 first): %v", err)
	}
	return db
}

func TestM3InboxDedup(t *testing.T) {
	db := m3DB(t)
	defer db.Close()
	ctx := context.Background()
	if _, err := db.Exec("DROP TABLE IF EXISTS message_inbox"); err != nil {
		t.Fatal(err)
	}
	ib, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	// first insert OK
	if err := ib.Insert(ctx, Message{MessageID: "01J-m3-dup-1", Topic: "t", VehicleID: "VEH-001", MessageType: "command.request", Payload: []byte("x"), PayloadHash: "h"}); err != nil {
		t.Fatalf("first insert: %v", err)
	}
	// duplicate message_id → ErrDuplicate (R10 dedup root)
	if err := ib.Insert(ctx, Message{MessageID: "01J-m3-dup-1", Topic: "t", VehicleID: "VEH-001", MessageType: "command.request", Payload: []byte("x"), PayloadHash: "h"}); err != ErrDuplicate {
		t.Fatalf("duplicate insert: want ErrDuplicate, got %v", err)
	}
	// lifecycle transitions
	if err := ib.MarkDecision(ctx, "01J-m3-dup-1", "AUTHORIZED"); err != nil {
		t.Fatal(err)
	}
	if err := ib.MarkProcessed(ctx, "01J-m3-dup-1"); err != nil {
		t.Fatal(err)
	}
	done, err := ib.HasProcessed(ctx, "01J-m3-dup-1")
	if err != nil || !done {
		t.Fatalf("HasProcessed: %v %v", done, err)
	}
	// rejected path
	if err := ib.Insert(ctx, Message{MessageID: "01J-m3-rej-1", Topic: "t", VehicleID: "VEH-001", MessageType: "command.request", Payload: []byte("y"), PayloadHash: "h2"}); err != nil {
		t.Fatal(err)
	}
	if err := ib.MarkRejected(ctx, "01J-m3-rej-1", "DENY_REPLAY"); err != nil {
		t.Fatal(err)
	}
}

func TestM3InboxProcessedNotReprocessed(t *testing.T) {
	db := m3DB(t)
	defer db.Close()
	ctx := context.Background()
	if _, err := db.Exec("DROP TABLE IF EXISTS message_inbox"); err != nil {
		t.Fatal(err)
	}
	ib, _ := New(db)
	// simulate consumer crash AFTER processed: redelivery of same id must
	// be rejected by Insert (unique key), so business cannot re-execute
	if err := ib.Insert(ctx, Message{MessageID: "01J-m3-crash-1", Topic: "t", VehicleID: "VEH-001", MessageType: "command.request", Payload: []byte("z"), PayloadHash: "h3"}); err != nil {
		t.Fatal(err)
	}
	if err := ib.MarkProcessed(ctx, "01J-m3-crash-1"); err != nil {
		t.Fatal(err)
	}
	if err := ib.Insert(ctx, Message{MessageID: "01J-m3-crash-1", Topic: "t", VehicleID: "VEH-001", MessageType: "command.request", Payload: []byte("z"), PayloadHash: "h3"}); err != ErrDuplicate {
		t.Fatalf("redelivery after processed: want ErrDuplicate, got %v", err)
	}
}
