package evidence

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"aegisdrive/cloud-workers-go/internal/bus"
)

// fakeIngestBus is a test double for bus.MessageBus. Consume returns the
// preset messages once (then nil) so a single ProcessBatch call drains them.
type fakeIngestBus struct {
	messages []bus.Message
	acked    []string
	dead     []deadEntry
}

type deadEntry struct {
	stream string
	id     string
	reason string
}

func (f *fakeIngestBus) EnsureGroup(context.Context, string, string) error { return nil }
func (f *fakeIngestBus) Consume(_ context.Context, _ string, _ string, _ string, _ int, _ time.Duration) ([]bus.Message, error) {
	msgs := f.messages
	f.messages = nil
	return msgs, nil
}
func (f *fakeIngestBus) Ack(_ context.Context, _ string, _ string, id string) error {
	f.acked = append(f.acked, id)
	return nil
}
func (f *fakeIngestBus) DeadLetter(_ context.Context, stream string, msg bus.Message, reason string) error {
	f.dead = append(f.dead, deadEntry{stream: stream, id: msg.ID, reason: reason})
	return nil
}
func (f *fakeIngestBus) Close() error { return nil }

// fakeInserter records every normalized event it is asked to persist.
type fakeInserter struct {
	inserts []*NormalizedEvent
	err     error
}

func (f *fakeInserter) insert(_ context.Context, _ *sql.DB, ev *NormalizedEvent) error {
	f.inserts = append(f.inserts, ev)
	return f.err
}

func newTestWorker(b *fakeIngestBus, inserter *fakeInserter) *IngestWorker {
	w := NewIngestWorker(IngestConfig{
		Stream:           "vehicle.evidence.raw",
		Group:            "evidence-ingest-group",
		Consumer:         "evidence-ingest-test",
		DeadLetterStream: "vehicle.evidence.dead_letter",
		BatchSize:        16,
		BlockTimeout:     100 * time.Millisecond,
	}, b, nil, "test-worker", nil)
	w.insertFn = inserter.insert
	// Tests use a nil DB; force the dedup path off so the mock insertFn is used
	// instead of the real InsertNormalizedEventWithDedup (which would dereference
	// the nil DB).
	w.insertWithDedupFn = nil
	return w
}

func validRawEvidenceJSON() string {
	raw := RawEvidence{
		VehicleID:      "VIN-TEST-001",
		GatewayID:      "GW-TEST-001",
		EventType:      "OTA_INSTALL_RESULT",
		EventHash:      "abc123def456",
		PrevEventHash:  "prev123prev456",
		PayloadHash:    "payload_hash_here",
		Payload:        `{"status":"SUCCESS","version":"v2.0.0"}`,
		Timestamp:      1700000000,
		Signature:      "sig-1",
		Domain:         "OTA",
		RiskLevel:      "HIGH",
		SequenceNumber: 42,
	}
	data, _ := json.Marshal(raw)
	return string(data)
}

func bodyMessage(id, body string) bus.Message {
	return bus.Message{ID: id, Stream: "vehicle.evidence.raw", Fields: map[string]string{"body": body, "message_id": id}}
}

// TestIngestWorkerNormalizeAndInsert verifies the happy path: a valid raw
// evidence message is normalized and inserted, and the message is ACKed.
func TestIngestWorkerNormalizeAndInsert(t *testing.T) {
	b := &fakeIngestBus{messages: []bus.Message{bodyMessage("1-0", validRawEvidenceJSON())}}
	inserter := &fakeInserter{}
	worker := newTestWorker(b, inserter)

	if err := worker.ProcessBatch(context.Background()); err != nil {
		t.Fatalf("ProcessBatch failed: %v", err)
	}

	if len(inserter.inserts) != 1 {
		t.Fatalf("expected 1 insert, got %d", len(inserter.inserts))
	}
	ev := inserter.inserts[0]
	if ev.EvidenceID == "" || ev.VehicleID != "VIN-TEST-001" || ev.EventType != "OTA_INSTALL_RESULT" {
		t.Fatalf("unexpected normalized event: %+v", ev)
	}
	if len(b.acked) != 1 || b.acked[0] != "1-0" {
		t.Fatalf("expected message 1-0 to be acked, got %v", b.acked)
	}
	if len(b.dead) != 0 {
		t.Fatalf("expected no dead-letter entries, got %d", len(b.dead))
	}
}

// TestIngestWorkerDedup verifies that a duplicate message (same dedup key) is
// ACKed but not inserted a second time.
func TestIngestWorkerDedup(t *testing.T) {
	body := validRawEvidenceJSON()
	b := &fakeIngestBus{messages: []bus.Message{
		bodyMessage("1-0", body),
		bodyMessage("1-1", body), // same dedup key
	}}
	inserter := &fakeInserter{}
	worker := newTestWorker(b, inserter)

	if err := worker.ProcessBatch(context.Background()); err != nil {
		t.Fatalf("ProcessBatch failed: %v", err)
	}

	if len(inserter.inserts) != 1 {
		t.Fatalf("expected 1 insert (second is duplicate), got %d", len(inserter.inserts))
	}
	if len(b.acked) != 2 {
		t.Fatalf("expected both messages acked, got %v", b.acked)
	}
	if len(b.dead) != 0 {
		t.Fatalf("duplicates must not be dead-lettered, got %d", len(b.dead))
	}
}

// TestIngestWorkerDeadLetter verifies that a message missing required fields
// (no vehicle_id/gateway_id/event_type) is routed to the dead-letter stream.
func TestIngestWorkerDeadLetter(t *testing.T) {
	// Missing vehicle_id, gateway_id, and event_type → NormalizeRawEvidence fails.
	badRaw := RawEvidence{Timestamp: 1700000000}
	badJSON, _ := json.Marshal(badRaw)
	b := &fakeIngestBus{messages: []bus.Message{bodyMessage("1-0", string(badJSON))}}
	inserter := &fakeInserter{}
	worker := newTestWorker(b, inserter)

	if err := worker.ProcessBatch(context.Background()); err != nil {
		t.Fatalf("ProcessBatch failed: %v", err)
	}

	if len(inserter.inserts) != 0 {
		t.Fatalf("expected 0 inserts for invalid message, got %d", len(inserter.inserts))
	}
	if len(b.dead) != 1 {
		t.Fatalf("expected 1 dead-letter entry, got %d", len(b.dead))
	}
	if b.dead[0].id != "1-0" {
		t.Fatalf("expected dead-letter id 1-0, got %s", b.dead[0].id)
	}
	if !strings.Contains(b.dead[0].reason, "normalizing") {
		t.Fatalf("expected reason to mention normalizing, got %q", b.dead[0].reason)
	}
	if len(b.acked) != 1 {
		t.Fatalf("expected failed message to still be acked, got %v", b.acked)
	}
}

// TestIngestWorkerEmptyMessage verifies that a message with no body/envelope
// is routed to the dead-letter stream.
func TestIngestWorkerEmptyMessage(t *testing.T) {
	b := &fakeIngestBus{messages: []bus.Message{
		{ID: "1-0", Stream: "vehicle.evidence.raw", Fields: map[string]string{}},
	}}
	inserter := &fakeInserter{}
	worker := newTestWorker(b, inserter)

	if err := worker.ProcessBatch(context.Background()); err != nil {
		t.Fatalf("ProcessBatch failed: %v", err)
	}

	if len(inserter.inserts) != 0 {
		t.Fatalf("expected 0 inserts for empty message, got %d", len(inserter.inserts))
	}
	if len(b.dead) != 1 {
		t.Fatalf("expected 1 dead-letter entry, got %d", len(b.dead))
	}
	if !strings.Contains(b.dead[0].reason, "empty body") {
		t.Fatalf("expected reason to mention empty body, got %q", b.dead[0].reason)
	}
	if len(b.acked) != 1 {
		t.Fatalf("expected empty message to be acked, got %v", b.acked)
	}
}

// TestIngestWorkerEnvelopeShape verifies that the real vehicle-ingress envelope
// wire format is also accepted (envelope field with nested payload).
func TestIngestWorkerEnvelopeShape(t *testing.T) {
	payload := RawEvidence{
		VehicleID:      "VIN-ENV-001",
		GatewayID:      "GW-ENV-001",
		EventType:      "EVIDENCE_EVENT",
		Domain:         "V2X",
		RiskLevel:      "MEDIUM",
		SequenceNumber: 7,
		Timestamp:      1700000001,
	}
	payloadJSON, _ := json.Marshal(payload)
	env := ingressEnvelope{
		EnvelopeVersion: "aegisdrive.vehicle.v1",
		VehicleID:       "VIN-ENV-001",
		GatewayID:       "GW-ENV-001",
		Seq:             7,
		Timestamp:       1700000001,
		EventType:       "EVIDENCE_EVENT",
		PayloadHash:     "phash-env",
		Signature:       "sig-env",
		Payload:         payloadJSON,
	}
	envJSON, _ := json.Marshal(env)

	b := &fakeIngestBus{messages: []bus.Message{
		{ID: "1-0", Stream: "vehicle.evidence.raw", Fields: map[string]string{"envelope": string(envJSON)}},
	}}
	inserter := &fakeInserter{}
	worker := newTestWorker(b, inserter)

	if err := worker.ProcessBatch(context.Background()); err != nil {
		t.Fatalf("ProcessBatch failed: %v", err)
	}

	if len(inserter.inserts) != 1 {
		t.Fatalf("expected 1 insert from envelope, got %d", len(inserter.inserts))
	}
	ev := inserter.inserts[0]
	if ev.VehicleID != "VIN-ENV-001" || ev.EventType != "EVIDENCE_EVENT" {
		t.Fatalf("unexpected normalized event from envelope: %+v", ev)
	}
	if len(b.acked) != 1 || len(b.dead) != 0 {
		t.Fatalf("expected ack and no dead-letter, got acked=%v dead=%d", b.acked, len(b.dead))
	}
}

// TestDedupCacheTTLExpiry verifies that an expired entry is treated as unseen.
func TestDedupCacheTTLExpiry(t *testing.T) {
	c := newDedupCache(5 * time.Millisecond)
	if c.seen("k") {
		t.Fatal("first seen should return false")
	}
	if !c.seen("k") {
		t.Fatal("second seen within TTL should return true")
	}
	time.Sleep(10 * time.Millisecond)
	if c.seen("k") {
		t.Fatal("seen after TTL expiry should return false")
	}
}
