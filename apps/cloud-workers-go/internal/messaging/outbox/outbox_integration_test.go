//go:build integration

// M3 outbox real-DB verification (TASK-052). Uses the shared isolated test DB
// (port 33308) started by m3_inbox_outbox.ps1.
package outbox

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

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

func TestM3OutboxEnqueueIdempotent(t *testing.T) {
	db := m3DB(t)
	defer db.Close()
	ctx := context.Background()
	if _, err := db.Exec("DROP TABLE IF EXISTS message_outbox"); err != nil {
		t.Fatal(err)
	}
	o, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	msg := Message{MessageID: "01J-m3-ob-1", Topic: "aegisdrive/v1/vehicles/VEH-001/ota/notify", MessageType: "ota.install.notify", VehicleID: "VEH-001", Payload: []byte("p"), QoS: 1}
	id1, err := o.Enqueue(ctx, msg)
	if err != nil {
		t.Fatal(err)
	}
	id2, err := o.Enqueue(ctx, msg) // duplicate → same row
	if err != nil {
		t.Fatal(err)
	}
	if id1 != id2 {
		t.Fatalf("duplicate enqueue must return same id: %d vs %d", id1, id2)
	}
	n, _ := o.CountByStatus(ctx, StatusPending)
	if n != 1 {
		t.Fatalf("pending count = %d, want 1", n)
	}
}

func TestM3OutboxPublishFlow(t *testing.T) {
	db := m3DB(t)
	defer db.Close()
	ctx := context.Background()
	if _, err := db.Exec("DROP TABLE IF EXISTS message_outbox"); err != nil {
		t.Fatal(err)
	}
	o, _ := New(db)
	for i := 0; i < 3; i++ {
		if _, err := o.Enqueue(ctx, Message{MessageID: "01J-m3-pub-" + string(rune('a'+i)), Topic: "t", MessageType: "x", VehicleID: "VEH-001", Payload: []byte("p"), QoS: 1}); err != nil {
			t.Fatal(err)
		}
	}
	// publish adapter: count publishes; mark all published
	published := 0
	pub := func(_ context.Context, _ string, _ []byte) error {
		published++
		return nil
	}
	p := NewPublisher(o, pub, "worker-1")
	if err := p.drainOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if published != 3 {
		t.Fatalf("published = %d, want 3", published)
	}
	n, _ := o.CountByStatus(ctx, StatusPublished)
	if n != 3 {
		t.Fatalf("published rows = %d, want 3", n)
	}
	// second drain: nothing left to publish (PUBLISHED not reclaimed)
	if err := p.drainOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if published != 3 {
		t.Fatalf("second drain must not republish: published = %d", published)
	}
}

func TestM3OutboxBrokerDownRetry(t *testing.T) {
	db := m3DB(t)
	defer db.Close()
	ctx := context.Background()
	if _, err := db.Exec("DROP TABLE IF EXISTS message_outbox"); err != nil {
		t.Fatal(err)
	}
	o, _ := New(db)
	if _, err := o.Enqueue(ctx, Message{MessageID: "01J-m3-down-1", Topic: "t", MessageType: "x", VehicleID: "VEH-001", Payload: []byte("p"), QoS: 1}); err != nil {
		t.Fatal(err)
	}
	// publish adapter fails (broker down) then succeeds (broker back)
	attempts := 0
	pub := func(_ context.Context, _ string, _ []byte) error {
		attempts++
		if attempts == 1 {
			return errors.New("broker down")
		}
		return nil
	}
	p := NewPublisher(o, pub, "worker-1")
	// first drain: publish fails → row stays claimed-PENDING (not lost, not FAILED)
	_ = p.drainOnce(ctx)
	// simulate broker recovery + stuck reclaim (worker lease expired)
	if _, err := o.RecoverStuck(ctx, 0*time.Second); err != nil {
		t.Fatal(err)
	}
	// second drain: publishes OK
	if err := p.drainOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if attempts != 2 {
		t.Fatalf("attempts = %d, want 2 (retry after broker recovery)", attempts)
	}
	n, _ := o.CountByStatus(ctx, StatusPublished)
	if n != 1 {
		t.Fatalf("published = %d, want 1", n)
	}
	nf, _ := o.CountByStatus(ctx, StatusFailed)
	if nf != 0 {
		t.Fatalf("failed = %d, want 0 (transient broker error must not FAIL)", nf)
	}
}
