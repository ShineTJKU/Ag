package ingress

import (
	"context"
	"encoding/json"
	"testing"
)

func sampleMsg() *V2XMessage {
	return &V2XMessage{
		Timestamp: 1785900200, SenderID: "veh-003", MessageType: "BSM",
		Payload: `{"speed":20}`, Signature: "somesig", Position: "31.2,121.5",
		MessageID: "m-001", VehicleID: "veh-003", GatewayID: "gw-003",
		IdempotencyKey: "m-001", Seq: 1, Nonce: "n1", PayloadHash: "ph1",
		SigVerified: true,
	}
}

func TestNormalizeRules(t *testing.T) {
	good := sampleMsg()
	if _, err := Normalize(good, true); err != nil {
		t.Fatalf("valid message rejected: %v", err)
	}
	if _, err := Normalize(nil, true); err == nil {
		t.Fatal("nil accepted")
	}
	for _, field := range []string{"SenderID", "MessageType", "Payload"} {
		c := *good
		switch field {
		case "SenderID":
			c.SenderID = ""
		case "MessageType":
			c.MessageType = ""
		case "Payload":
			c.Payload = ""
		}
		if _, err := Normalize(&c, true); err == nil {
			t.Fatalf("%s empty should be rejected", field)
		}
	}
	c := *good
	c.Timestamp = 0
	if _, err := Normalize(&c, true); err == nil {
		t.Fatal("zero timestamp accepted")
	}
	bypass := *good
	bypass.SigVerified = true
	if _, err := Normalize(&bypass, false); err == nil {
		t.Fatal("SigVerified with non-verifying adapter accepted (replay bypass)")
	}
	replay := *good
	replay.SigVerified = false
	if _, err := Normalize(&replay, false); err != nil {
		t.Fatalf("replay-style message rejected: %v", err)
	}
}

func TestToStreamMessageCanonicalShape(t *testing.T) {
	sm, err := ToStreamMessage(sampleMsg())
	if err != nil {
		t.Fatalf("ToStreamMessage: %v", err)
	}
	if sm.Stream != DecisionStream {
		t.Fatalf("stream = %q, want %q", sm.Stream, DecisionStream)
	}
	expectedKeys := []string{
		"envelope", "message_id", "idempotency_key", "event_type",
		"gateway_id", "vehicle_id", "flow_id", "request_id",
		"correlation_id", "payload_hash",
	}
	for _, k := range expectedKeys {
		if _, ok := sm.Fields[k]; !ok {
			t.Fatalf("missing canonical stream key %q", k)
		}
	}
	if sm.Fields["event_type"] != EventTypeV2XDecision {
		t.Fatalf("event_type = %q, want V2X_DECISION", sm.Fields["event_type"])
	}
	if sm.Fields["vehicle_id"] != "veh-003" || sm.Fields["gateway_id"] != "gw-003" {
		t.Fatalf("identity binding not in stream fields: %+v", sm.Fields)
	}
}

type workerEnvelope struct {
	EnvelopeVersion string          `json:"envelope_version"`
	VehicleID       string          `json:"vehicle_id"`
	GatewayID       string          `json:"gateway_id"`
	Seq             int64           `json:"seq"`
	Timestamp       int64           `json:"timestamp"`
	EventType       string          `json:"event_type"`
	PayloadHash     string          `json:"payload_hash"`
	Signature       string          `json:"signature"`
	Payload         json.RawMessage `json:"payload"`
}

type workerEventPayload struct {
	SourceID    string `json:"source_id"`
	EventType   string `json:"event_type"`
	MessageType string `json:"message_type"`
	Payload     string `json:"payload"`
	Signature   string `json:"signature"`
	Position    string `json:"position"`
}

func TestWorkerParseEquivalence(t *testing.T) {
	sm, err := ToStreamMessage(sampleMsg())
	if err != nil {
		t.Fatalf("ToStreamMessage: %v", err)
	}
	var env workerEnvelope
	if err := json.Unmarshal([]byte(sm.Fields["envelope"]), &env); err != nil {
		t.Fatalf("worker envelope decode: %v", err)
	}
	if env.VehicleID != "veh-003" || env.GatewayID != "gw-003" {
		t.Fatalf("worker envelope identity doesn't match: %+v", env)
	}
	if env.EventType != EventTypeV2XDecision {
		t.Fatalf("worker envelope event_type = %q", env.EventType)
	}
	if env.Signature != "somesig" {
		t.Fatalf("worker envelope signature not carried verbatim: %+v", env)
	}
	var p workerEventPayload
	if err := json.Unmarshal(env.Payload, &p); err != nil {
		t.Fatalf("worker envelope payload decode: %v", err)
	}
	if p.SourceID != "veh-003" || p.MessageType != "BSM" || p.Payload != `{"speed":20}` ||
		p.Signature != "somesig" || p.Position != "31.2,121.5" {
		t.Fatalf("worker payload fields not carried: %+v", p)
	}
	if p.SourceID != env.VehicleID {
		t.Fatalf("payload source_id %q != envelope vehicle_id %q (identity binding broken)", p.SourceID, env.VehicleID)
	}
}

func TestGenericIngesterPublishes(t *testing.T) {
	rec := &recordingPublisher{}
	port := NewGenericIngester(rec)
	if err := port.Ingest(context.Background(), sampleMsg()); err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	if rec.len() != 1 {
		t.Fatalf("expected 1 publish, got %d", rec.len())
	}
	call := rec.first()
	if call.stream != DecisionStream {
		t.Fatalf("published stream = %q", call.stream)
	}
	if call.fields["event_type"] != EventTypeV2XDecision {
		t.Fatalf("published event_type = %q", call.fields["event_type"])
	}
}

func TestGenericIngesterFailClosed(t *testing.T) {
	intErr := &errorPublisher{}
	port := NewGenericIngester(intErr)
	if err := port.Ingest(context.Background(), sampleMsg()); err == nil {
		t.Fatal("expected publish error to propagate")
	}
	rec2 := &recordingPublisher{}
	port2 := NewGenericIngester(rec2)
	bad := sampleMsg()
	bad.SenderID = ""
	if err := port2.Ingest(context.Background(), bad); err == nil {
		t.Fatal("expected normalize failure to propagate")
	}
	if rec2.len() != 0 {
		t.Fatalf("nothing should be published on normalize failure, got %d", rec2.len())
	}
	if err := (&GenericIngester{}).Ingest(context.Background(), sampleMsg()); err == nil {
		t.Fatal("nil publisher should fail")
	}
}

type errorPublisher struct{}

func (errorPublisher) Publish(_ context.Context, _ string, _ map[string]string) (string, error) {
	return "", errStub
}
