package ota

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"aegisdrive/cloud-workers-go/internal/bus"
	"aegisdrive/cloud-workers-go/internal/config"
)

type fakeBus struct {
	messages []bus.Message
	acked    []string
	dead     []string
}

func (f *fakeBus) EnsureGroup(context.Context, string, string) error { return nil }
func (f *fakeBus) Consume(context.Context, string, string, string, int, time.Duration) ([]bus.Message, error) {
	return nil, nil
}
func (f *fakeBus) Ack(_ context.Context, _ string, _ string, id string) error {
	f.acked = append(f.acked, id)
	return nil
}
func (f *fakeBus) DeadLetter(_ context.Context, _ string, msg bus.Message, reason string) error {
	f.dead = append(f.dead, msg.ID+":"+reason)
	return nil
}
func (f *fakeBus) Close() error { return nil }

type memoryStore struct {
	results []Result
}

func (s *memoryStore) Save(_ context.Context, result Result) error {
	s.results = append(s.results, result)
	return nil
}
func (s *memoryStore) Close() error { return nil }

func TestBuildResultFromValidEnvelope(t *testing.T) {
	payload := json.RawMessage(`{"event_type":"OTA_INSTALL_RESULT","domain":"OTA","decision":"ALLOW","reason_code":"INSTALL_OK","simulator_result":"INSTALLED","release_id":"rel-1","vehicle_id":"veh-1","gateway_id":"gw-1","payload_summary":{"install_status":"INSTALLED","tx_hash":"0xabc","block_number":12}}`)
	hash, err := CanonicalPayloadHash(payload)
	if err != nil {
		t.Fatal(err)
	}
	env := Envelope{
		EnvelopeVersion: EnvelopeVersion,
		MessageID:       "msg-1",
		IdempotencyKey:  "idem-1",
		FlowID:          "flow-1",
		RequestID:       "req-1",
		CorrelationID:   "corr-1",
		VehicleID:       "veh-1",
		GatewayID:       "gw-1",
		EventType:       "OTA_INSTALL_RESULT",
		PayloadHash:     hash,
		Payload:         payload,
	}
	raw, _ := json.Marshal(env)
	decoded, install, err := DecodeEnvelope(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	result, err := BuildResult(bus.Message{ID: "1-0", Stream: "vehicle.ota.result"}, decoded, install)
	if err != nil {
		t.Fatal(err)
	}
	if result.ReleaseID != "rel-1" || result.InstallStatus != "INSTALLED" || result.TxHash != "0xabc" || result.BlockNumber != "12" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestProcessMessageDeadLetterIsCallerConcern(t *testing.T) {
	store := &memoryStore{}
	worker := NewWorker(config.Config{}, nil, store, nil)
	err := worker.ProcessMessage(context.Background(), bus.Message{ID: "1-0", Fields: map[string]string{}})
	if err == nil {
		t.Fatal("expected missing envelope error")
	}
	if len(store.results) != 0 {
		t.Fatalf("expected no saved results, got %d", len(store.results))
	}
}
