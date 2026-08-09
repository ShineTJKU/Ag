//go:build integration

// V2X-INGRESS real-Redis integration test (trustbase step 7).
//
// REQUIRES a real Redis at $AEGIS_TEST_REDIS_URL (default
// "redis://127.0.0.1:6379/0"). It verifies the replay ingress path end to end
// over the REAL transport:
//   ReplayVXAdapter --(normalized trace)--> GenericIngester --(canonical
//   vehicle.v2x.decision wire shape)--> real Redis Stream
//
// To keep from polluting the PRODUCTION vehicle.v2x.decision stream that the
// live v2x-worker consumes, the port is pointed at a dedicated throwaway
// stream (vehicle.v2x.ingress.verify.<ts>) via GenericIngester.Stream.
//
// Run via:
//   AEGIS_TEST_REDIS_URL="redis://127.0.0.1:6379/0" \
//     go test -tags=integration -run TestIngressReplayRealRedis ./internal/v2x/ingress/

package ingress

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"aegisdrive/cloud-workers-go/internal/bus"
)

func realRedisURL(t *testing.T) string {
	t.Helper()
	if v, ok := os.LookupEnv("AEGIS_TEST_REDIS_URL"); ok {
		if v == "" {
			t.Skip("AEGIS_TEST_REDIS_URL explicitly empty: no real Redis available")
		}
		return v
	}
	return "redis://127.0.0.1:6379/0"
}

func TestIngressReplayRealRedis(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pub, err := bus.NewRedisStreamsBus(realRedisURL(t))
	if err != nil {
		t.Fatalf("NewRedisStreamsBus: %v", err)
	}
	defer pub.Close()

	verifyStream := fmt.Sprintf("vehicle.v2x.ingress.verify.%d", time.Now().UnixNano())

	port := &GenericIngester{P: pub, Stream: verifyStream}
	adapter := NewReplayVXAdapter(port)

	trace := []byte(`[
		{"timestamp":1785900500,"sender_id":"veh-live","message_type":"BSM","payload":"{\"speed\":55}","signature":"captured-sig-1","position":"31.2304,121.4737","vehicle_id":"veh-live","gateway_id":"gw-live"},
		{"timestamp":1785900501,"sender_id":"veh-live-2","message_type":"SPAT","payload":"{\"phase\":\"G\"}","signature":"","position":"","vehicle_id":"veh-live-2","gateway_id":"gw-live-2"}
	]`)

	n, err := adapter.Replay(ctx, trace, "live")
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}
	if n != 2 {
		t.Fatalf("replayed %d, want 2", n)
	}

	group := fmt.Sprintf("verify-%d", time.Now().UnixNano())
	if err := pub.EnsureGroup(ctx, verifyStream, group); err != nil {
		t.Fatalf("EnsureGroup: %v", err)
	}

	msgs, err := pub.Consume(ctx, verifyStream, group, "verifier", 10, 2*time.Second)
	if err != nil {
		t.Fatalf("Consume: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("consumed %d, want 2 (may need retry: stream back-pressure)", len(msgs))
	}

	for _, m := range msgs {
		envJSON, ok := m.Fields["envelope"]
		if !ok {
			t.Fatalf("stream record missing envelope field")
		}
		var env workerEnvelope
		if err := json.Unmarshal([]byte(envJSON), &env); err != nil {
			t.Fatalf("envelope decode: %v", err)
		}
		if env.EventType != EventTypeV2XDecision {
			t.Fatalf("event_type = %q", env.EventType)
		}
		if env.Signature == "" && env.Payload == nil {
			t.Fatalf("empty record: %+v", env)
		}
		var p workerEventPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			t.Fatalf("envelope payload decode: %v", err)
		}
		if p.SourceID == "" || p.MessageType == "" || p.Payload == "" {
			t.Fatalf("six-field integrity lost: %+v", p)
		}
		if p.SourceID != env.VehicleID {
			t.Fatalf("payload source_id %q != envelope vehicle_id %q", p.SourceID, env.VehicleID)
		}
		t.Logf("verified stream record msg_id=%s message_type=%s source=%s", m.ID, p.MessageType, p.SourceID)
	}
}
