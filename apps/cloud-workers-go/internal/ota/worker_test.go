package ota

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"aegisdrive/cloud-workers-go/internal/bus"
	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/otaupgrade"
)

// hx2 builds a 0x-prefixed 64-hex index for gate inputs.
func hx2(v int) string { return "0x" + strings.Repeat("ff", 32) }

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

// --- G3-WIRING / §100.1: OTA worker AuthorityRuntime UpgradePort wiring ---
// Proves the worker exposes the §20.2 recheck via the AuthorityRuntime adapter
// and is fail-closed when the worker has no authority inputs (never fabricates
// an allow).

func TestWorker_RecheckOnAccept_WiresAuthorityRuntime(t *testing.T) {
	store := &memoryStore{}
	w := NewWorker(config.Config{}, nil, store, nil)
	// Default worker must be wired with the otaupgrade-backed adapter.
	if w.upgrade == nil {
		t.Fatal("expected default AuthorityRuntime UpgradePort on worker")
	}
	// Fail-closed: a nil recheck input returns an error, never an allow.
	if _, err := w.RecheckOnAccept(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil recheck input (fail-closed)")
	}
}

func TestWorker_RecheckOnAccept_AllowsHealthyPermit(t *testing.T) {
	store := &memoryStore{}
	w := NewWorker(config.Config{}, nil, store, nil)
	perm := &otaupgrade.UpgradePermit{
		PermitID:               "P-1",
		GatewayBindingID:       "GW-B",
		Status:                 otaupgrade.PermitIssued,
		ReleaseID:              "REL-T1",
		ManifestHash:           "sha256:" + hx2(1),
		LegitimacySnapshotRoot: hx2(0),
		ValidUntil:             1_000_000 + 3600,
	}
	in := &otaupgrade.AcceptRecheckInput{
		Permit:                  perm,
		Now:                     1_000_000,
		LatestPermitStatus:      otaupgrade.PermitIssued,
		CurrentGatewayBindingID: "GW-B",
		GatewayBindingActive:    true,
		Identity:                &otaupgrade.IdentitySnapshot{LegitimacySnapshotID: hx2(0), TrustEventRoot: hx2(1)},
	}
	got, err := w.RecheckOnAccept(context.Background(), in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Allow {
		t.Fatalf("expected §20.2 ALLOW for healthy permit, got %+v", got)
	}
}

func TestWorker_RecheckOnAccept_DeniesReplacedBinding(t *testing.T) {
	store := &memoryStore{}
	w := NewWorker(config.Config{}, nil, store, nil)
	perm := &otaupgrade.UpgradePermit{
		PermitID:               "P-1",
		GatewayBindingID:       "GW-B",
		Status:                 otaupgrade.PermitIssued,
		ReleaseID:              "REL-T1",
		ManifestHash:           "sha256:" + hx2(1),
		LegitimacySnapshotRoot: hx2(0),
		ValidUntil:             1_000_000 + 3600,
	}
	in := &otaupgrade.AcceptRecheckInput{
		Permit:                  perm,
		Now:                     1_000_000,
		LatestPermitStatus:      otaupgrade.PermitIssued,
		CurrentGatewayBindingID: "GW-C", // binding replaced
		GatewayBindingActive:    true,
		Identity:                &otaupgrade.IdentitySnapshot{LegitimacySnapshotID: hx2(0), TrustEventRoot: hx2(1)},
	}
	got, err := w.RecheckOnAccept(context.Background(), in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Allow {
		t.Fatalf("expected deny for replaced binding, got ALLOW: %+v", got)
	}
}

// --- P0-5 unit coverage: Worker.CheckGatewayAccept fail-closed (no DB needed) ---

func TestWorker_CheckGatewayAccept_FailClosedNoAuthority(t *testing.T) {
	w := NewWorker(config.Config{}, nil, &memoryStore{}, nil) // no WithAcceptAuthority
	dec, err := w.CheckGatewayAccept(context.Background(), GatewayAcceptRequest{
		GrantID: "grant-1", ReleaseID: "rel-1", VehicleID: "veh-1", GatewayID: "gw-1",
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if dec.Allow {
		t.Fatalf("expected fail-closed DENY when no accept authority bound, got ALLOW")
	}
	if !strings.Contains(dec.Reason, "fail-closed") {
		t.Fatalf("fail-closed denial should say so, got: %s", dec.Reason)
	}
}

func TestWorker_CheckGatewayAccept_RejectsIncompleteRequest(t *testing.T) {
	w := NewWorker(config.Config{}, nil, &memoryStore{}, nil)
	// Missing grant / release / vehicle / gateway identity must deny, never allow.
	for _, req := range []GatewayAcceptRequest{
		{GrantID: "g", ReleaseID: "r", VehicleID: "v"},    // no gateway
		{ReleaseID: "r", VehicleID: "v", GatewayID: "gw"}, // no grant
		{GrantID: "g", VehicleID: "v", GatewayID: "gw"},   // no release
		{GrantID: "g", ReleaseID: "r", GatewayID: "gw"},   // no vehicle
	} {
		dec, err := w.CheckGatewayAccept(context.Background(), req)
		if err != nil {
			t.Fatalf("unexpected err for %+v: %v", req, err)
		}
		if dec.Allow {
			t.Fatalf("incomplete accept request %+v must deny, got ALLOW", req)
		}
	}
}
