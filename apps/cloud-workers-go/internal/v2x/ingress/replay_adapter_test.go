package ingress

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func replayTrace() []byte {
	return []byte(`[
		{"timestamp":1785900300,"sender_id":"veh-x","message_type":"BSM","payload":"{\"speed\":30}","signature":"s1","position":"30,120","vehicle_id":"veh-x","gateway_id":"gw-x"},
		{"timestamp":1785900301,"sender_id":"veh-y","message_type":"BSM","payload":"{\"speed\":40}","signature":"s2","position":"","vehicle_id":"veh-y","gateway_id":"gw-y"}
	]`)
}

func TestReplayAdapterReplays(t *testing.T) {
	port := &recordingPort{}
	adapter := NewReplayVXAdapter(port)
	n, err := adapter.Replay(context.Background(), replayTrace(), "case-1")
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}
	if n != 2 {
		t.Fatalf("want 2 entries replayed, got %d", n)
	}
	if port.count() != 2 {
		t.Fatalf("port received %d, want 2", port.count())
	}
	for _, m := range port.msgs {
		if m.SigVerified {
			t.Fatalf("replayed message must not be SigVerified: %+v", m)
		}
		if !strings.HasPrefix(m.MessageID, "case-1-") {
			t.Fatalf("message id %q lacks replay prefix", m.MessageID)
		}
	}
}

func TestReplayAdapterFailClosed(t *testing.T) {
	port := &recordingPort{}
	adapter := NewReplayVXAdapter(port)
	bad := []byte(`[
		{"timestamp":1,"sender_id":"a","message_type":"BSM","payload":"p","vehicle_id":"v","gateway_id":"g"}
	]`)
	if _, err := adapter.Replay(context.Background(), bad, "x"); err == nil {
		t.Fatal("expected malformed trace to be rejected")
	}
	if port.count() != 0 {
		t.Fatalf("no message should reach port on malformed trace, got %d", port.count())
	}
}

func TestReplayAdapterNilPortFailClosed(t *testing.T) {
	adapter := NewReplayVXAdapter(nil)
	if _, err := adapter.Replay(context.Background(), replayTrace(), "x"); err == nil {
		t.Fatal("expected nil port error")
	}
}

func TestReplayAdapterCarriesTraceThroughToWire(t *testing.T) {
	rec := &recordingPublisher{}
	port := NewGenericIngester(rec)
	adapter := NewReplayVXAdapter(port)
	if _, err := adapter.Replay(context.Background(), replayTrace(), "case-2"); err != nil {
		t.Fatalf("Replay: %v", err)
	}
	if rec.len() != 2 {
		t.Fatalf("want 2 published, got %d", rec.len())
	}
	first := rec.first()
	if first.stream != DecisionStream {
		t.Fatalf("published stream %q", first.stream)
	}
	var env workerEnvelope
	if err := json.Unmarshal([]byte(first.fields["envelope"]), &env); err != nil {
		t.Fatalf("envelope decode: %v", err)
	}
	if env.Timestamp != 1785900300 || env.Signature != "s1" {
		t.Fatalf("envelope timestamp/signature not carried: %+v", env)
	}
	var p workerEventPayload
	if err := json.Unmarshal(env.Payload, &p); err != nil {
		t.Fatalf("payload decode: %v", err)
	}
	if p.SourceID != "veh-x" || p.MessageType != "BSM" || p.Payload != `{"speed":30}` ||
		p.Signature != "s1" || p.Position != "30,120" {
		t.Fatalf("six canonical fields not carried to wire: %+v", p)
	}
	if p.SourceID != env.VehicleID {
		t.Fatalf("payload source_id %q != envelope vehicle_id %q", p.SourceID, env.VehicleID)
	}
}
