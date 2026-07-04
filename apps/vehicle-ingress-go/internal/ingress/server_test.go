package ingress

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"aegisdrive/vehicle-ingress-go/internal/bus"
	"aegisdrive/vehicle-ingress-go/internal/config"
	"aegisdrive/vehicle-ingress-go/internal/protocol"
	"aegisdrive/vehicle-ingress-go/internal/registry"
)

func TestValidEnvelopeIsPublished(t *testing.T) {
	memBus := bus.NewMemoryBus()
	handler := testServer(memBus)
	env := signedEnvelope(t, 1, "nonce-1", map[string]interface{}{"speed": 42})

	res := postJSON(handler, "/vehicle/session/hello", env)
	if res.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", res.Code, res.Body.String())
	}
	if got := memBus.StreamLen("vehicle.telemetry.raw"); got != 1 {
		t.Fatalf("expected telemetry stream length 1, got %d", got)
	}
}

func TestPayloadHashMismatchIsRejected(t *testing.T) {
	memBus := bus.NewMemoryBus()
	handler := testServer(memBus)
	env := signedEnvelope(t, 1, "nonce-1", map[string]interface{}{"speed": 42})
	env.PayloadHash = "sha256:bad"

	res := postJSON(handler, "/vehicle/session/hello", env)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", res.Code)
	}
	if got := memBus.StreamLen("vehicle.ingress.rejected"); got != 1 {
		t.Fatalf("expected rejected stream length 1, got %d", got)
	}
}

func TestNonceReplayIsRejected(t *testing.T) {
	memBus := bus.NewMemoryBus()
	handler := testServer(memBus)
	first := signedEnvelope(t, 1, "nonce-1", map[string]interface{}{"speed": 42})
	second := signedEnvelope(t, 2, "nonce-1", map[string]interface{}{"speed": 43})

	if res := postJSON(handler, "/vehicle/session/hello", first); res.Code != http.StatusOK {
		t.Fatalf("first request failed: %d", res.Code)
	}
	if res := postJSON(handler, "/vehicle/session/hello", second); res.Code != http.StatusConflict {
		t.Fatalf("expected replay conflict, got %d", res.Code)
	}
}

func TestSeqRollbackIsRejected(t *testing.T) {
	memBus := bus.NewMemoryBus()
	handler := testServer(memBus)
	first := signedEnvelope(t, 3, "nonce-1", map[string]interface{}{"speed": 42})
	second := signedEnvelope(t, 2, "nonce-2", map[string]interface{}{"speed": 43})

	if res := postJSON(handler, "/vehicle/session/hello", first); res.Code != http.StatusOK {
		t.Fatalf("first request failed: %d", res.Code)
	}
	if res := postJSON(handler, "/vehicle/session/hello", second); res.Code != http.StatusConflict {
		t.Fatalf("expected seq conflict, got %d", res.Code)
	}
}

func TestScopeMismatchIsRejected(t *testing.T) {
	memBus := bus.NewMemoryBus()
	handler := testServerWithScopes(memBus, []string{"TELEMETRY_BATCH"})
	env := signedEnvelope(t, 1, "nonce-1", map[string]interface{}{"release_id": "REL-1"})
	env.EventType = "OTA_INSTALL_RESULT"
	env.PayloadHash = mustPayloadHash(t, env.Payload)
	env.Signature = protocol.HMACSignature(env, "test-secret")

	res := postJSON(handler, "/vehicle/session/hello", env)
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected forbidden, got %d", res.Code)
	}
}

func TestRateLimitIsRejected(t *testing.T) {
	memBus := bus.NewMemoryBus()
	cfg := testConfig()
	cfg.RateLimitPerMinute = 1
	handler := newTestServerWithConfig(memBus, cfg, []string{"*"})

	first := signedEnvelope(t, 1, "nonce-1", map[string]interface{}{"speed": 42})
	second := signedEnvelope(t, 2, "nonce-2", map[string]interface{}{"speed": 43})
	if res := postJSON(handler, "/vehicle/session/hello", first); res.Code != http.StatusOK {
		t.Fatalf("first request failed: %d", res.Code)
	}
	if res := postJSON(handler, "/vehicle/session/hello", second); res.Code != http.StatusTooManyRequests {
		t.Fatalf("expected rate limited, got %d", res.Code)
	}
}

func testServer(memBus *bus.MemoryBus) http.Handler {
	return testServerWithScopes(memBus, []string{"*"})
}

func testServerWithScopes(memBus *bus.MemoryBus, scopes []string) http.Handler {
	return newTestServerWithConfig(memBus, testConfig(), scopes)
}

func newTestServerWithConfig(memBus *bus.MemoryBus, cfg config.Config, scopes []string) http.Handler {
	rawRegistry := `{"gateways":[{"gateway_id":"GATEWAY_001","vehicle_id":"VEHICLE_001","status":"ACTIVE","auth_scopes":` + mustJSONString(scopes) + `,"hmac_secrets":{"kv-1":"test-secret"}}]}`
	store, err := registry.LoadStaticStore("", rawRegistry, scopes, "test-secret")
	if err != nil {
		panic(err)
	}
	return NewServer(cfg, store, memBus, slog.Default())
}

func testConfig() config.Config {
	return config.Config{
		ServerPort:         "0",
		DefaultHMACSecret:  "test-secret",
		DefaultAuthScopes:  []string{"*"},
		MessageBusMode:     "memory",
		TimestampSkew:      5 * time.Minute,
		MaxBodyBytes:       1048576,
		RateLimitPerMinute: 600,
		PolicyVersion:      "test",
	}
}

func signedEnvelope(t *testing.T, seq int64, nonce string, payload interface{}) protocol.Envelope {
	t.Helper()
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	env := protocol.Envelope{
		EnvelopeVersion: protocol.EnvelopeVersion,
		MessageID:       "msg-" + nonce,
		IdempotencyKey:  "idem-" + nonce,
		FlowID:          "flow-1",
		RequestID:       "req-" + nonce,
		CorrelationID:   "corr-1",
		VehicleID:       "VEHICLE_001",
		GatewayID:       "GATEWAY_001",
		BootID:          "boot-1",
		Seq:             seq,
		Nonce:           nonce,
		Timestamp:       time.Now().UTC().Unix(),
		EventType:       "GATEWAY_HEARTBEAT",
		KeyVersion:      "kv-1",
		PolicyVersion:   "test",
		Payload:         payloadBytes,
	}
	env.PayloadHash = mustPayloadHash(t, env.Payload)
	env.Signature = protocol.HMACSignature(env, "test-secret")
	return env
}

func mustPayloadHash(t *testing.T, payload json.RawMessage) string {
	t.Helper()
	hash, err := protocol.CanonicalPayloadHash(payload)
	if err != nil {
		t.Fatal(err)
	}
	return hash
}

func postJSON(handler http.Handler, path string, body interface{}) *httptest.ResponseRecorder {
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(data))
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res
}

func mustJSONString(value interface{}) string {
	data, _ := json.Marshal(value)
	return string(data)
}

// TestCommandsPollSurfacesPlannedSemantics (P0-5) verifies that the
// commandsPoll stub does NOT disguise itself as a normal "no command
// available" completion (NO_COMMAND). It must surface PLANNED semantics
// so dashboards/callers cannot mistake the stub for a working command
// delivery capability. Do NOT relax this assertion without implementing
// the full command dispatcher (INSERT INTO cloud_commands path).
func TestCommandsPollSurfacesPlannedSemantics(t *testing.T) {
	handler := testServer(bus.NewMemoryBus())

	req := httptest.NewRequest(http.MethodGet,
		"/vehicle/commands/poll?gateway_id=GATEWAY_001&vehicle_id=VEHICLE_001", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", res.Code, res.Body.String())
	}
	body := res.Body.String()
	if !strings.Contains(body, `"poll_status":"PLANNED"`) {
		t.Fatalf("commandsPoll must surface poll_status=PLANNED, not NO_COMMAND; body=%s", body)
	}
	if !strings.Contains(body, `"capability":"planned"`) {
		t.Fatalf("commandsPoll must surface capability=planned; body=%s", body)
	}
	if strings.Contains(body, `"poll_status":"NO_COMMAND"`) {
		t.Fatalf("commandsPoll must NOT disguise the stub as NO_COMMAND; body=%s", body)
	}
}
