package ingress

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"aegisdrive/vehicle-ingress-go/internal/bus"
	"aegisdrive/vehicle-ingress-go/internal/config"
	"aegisdrive/vehicle-ingress-go/internal/protocol"
	"aegisdrive/vehicle-ingress-go/internal/registry"
)

type collectingBus struct {
	streams map[string][]bus.Message
}

func newCollectingBus() *collectingBus {
	return &collectingBus{streams: make(map[string][]bus.Message)}
}

func (b *collectingBus) Publish(_ context.Context, stream string, message bus.Message) (string, error) {
	b.streams[stream] = append(b.streams[stream], message)
	return stream + "-acceptance-id", nil
}

func (b *collectingBus) Ping(context.Context) error {
	return nil
}

func (b *collectingBus) Close() error {
	return nil
}

func (b *collectingBus) StreamLen(stream string) int {
	return len(b.streams[stream])
}

func (b *collectingBus) Last(stream string) bus.Message {
	messages := b.streams[stream]
	if len(messages) == 0 {
		return nil
	}
	return messages[len(messages)-1]
}

type iotAcceptanceCase struct {
	CaseID          string                 `json:"case_id"`
	Scenario        string                 `json:"scenario"`
	AttackVector    string                 `json:"attack_vector"`
	ExpectedHTTP    int                    `json:"expected_http"`
	ActualHTTP      int                    `json:"actual_http"`
	ExpectedCode    string                 `json:"expected_code"`
	ActualCode      string                 `json:"actual_code"`
	ExpectedStream  string                 `json:"expected_stream"`
	AcceptedStream  string                 `json:"accepted_stream,omitempty"`
	RejectedCount   int                    `json:"rejected_count"`
	RejectedMessage map[string]string      `json:"rejected_message,omitempty"`
	Response         map[string]interface{} `json:"response"`
	Result           string                 `json:"result"`
}

func TestAcceptanceIoTAttackInterceptionChain(t *testing.T) {
	cases := []iotAcceptanceCase{
		runIoTCase(t, "IOT-NORMAL-001", "合法 Gateway 心跳被接入层接收并发布到 telemetry stream", "valid signed envelope", nil, http.StatusOK, protocol.CodeOK, "vehicle.telemetry.raw"),
		runIoTCase(t, "IOT-ATTACK-001", "伪造 HMAC 签名被拒绝", "signature forged with a different secret", func(env *protocol.Envelope) {
			env.Signature = "hmac-sha256:0000000000000000000000000000000000000000000000000000000000000000"
		}, http.StatusUnauthorized, protocol.CodeInvalidSignature, "vehicle.ingress.rejected"),
		runIoTCase(t, "IOT-ATTACK-002", "payload_hash 与载荷不一致被拒绝", "payload tampering after hash/signature creation", func(env *protocol.Envelope) {
			env.PayloadHash = "sha256:bad"
		}, http.StatusBadRequest, protocol.CodeInvalidPayloadHash, "vehicle.ingress.rejected"),
		runReplayCase(t),
		runSeqRollbackCase(t),
		runScopeMismatchCase(t),
		runIoTCase(t, "IOT-ATTACK-006", "payload source_id 伪装其它车辆被拒绝", "payload identity mismatch under a valid envelope HMAC", func(env *protocol.Envelope) {
			env.Payload = mustJSONRaw(t, map[string]interface{}{"source_id": "VEHICLE_OTHER", "gateway_id": env.GatewayID})
			env.PayloadHash = mustPayloadHash(t, env.Payload)
			env.Signature = protocol.HMACSignature(*env, "test-secret")
		}, http.StatusForbidden, protocol.CodeIdentityMismatch, "vehicle.ingress.rejected"),
		runIoTCase(t, "IOT-ATTACK-007", "vehicle_id 与 Gateway 绑定关系不一致被拒绝", "foreign vehicle id in authenticated envelope", func(env *protocol.Envelope) {
			env.VehicleID = "VEHICLE_OTHER"
			env.Signature = protocol.HMACSignature(*env, "test-secret")
		}, http.StatusForbidden, protocol.CodeForbidden, "vehicle.ingress.rejected"),
	}

	for _, c := range cases {
		if c.Result != "PASS" {
			t.Fatalf("%s failed: HTTP %d code %s response=%v", c.CaseID, c.ActualHTTP, c.ActualCode, c.Response)
		}
	}
	writeIoTAcceptanceArtifact(t, cases)
}

func runIoTCase(t *testing.T, caseID, scenario, vector string, mutate func(*protocol.Envelope), expectedHTTP int, expectedCode, expectedStream string) iotAcceptanceCase {
	t.Helper()
	bus := newCollectingBus()
	handler := acceptanceServer(t, bus, []string{"*"})
	env := acceptanceEnvelope(t, caseID, 10, "nonce-"+caseID, "GATEWAY_HEARTBEAT", map[string]interface{}{
		"vehicle_id": "VEHICLE_001",
		"gateway_id": "GATEWAY_001",
		"heartbeat":  "ok",
	})
	if mutate != nil {
		mutate(&env)
	}
	return postIoTCase(t, handler, bus, caseID, scenario, vector, env, expectedHTTP, expectedCode, expectedStream)
}

func runReplayCase(t *testing.T) iotAcceptanceCase {
	t.Helper()
	bus := newCollectingBus()
	handler := acceptanceServer(t, bus, []string{"*"})
	first := acceptanceEnvelope(t, "IOT-ATTACK-003-A", 20, "nonce-replay", "GATEWAY_HEARTBEAT", map[string]interface{}{"gateway_id": "GATEWAY_001"})
	if res := postEnvelope(handler, first); res.Code != http.StatusOK {
		t.Fatalf("replay precondition failed: %d %s", res.Code, res.Body.String())
	}
	second := acceptanceEnvelope(t, "IOT-ATTACK-003-B", 21, "nonce-replay", "GATEWAY_HEARTBEAT", map[string]interface{}{"gateway_id": "GATEWAY_001"})
	return postIoTCase(t, handler, bus, "IOT-ATTACK-003", "nonce 重放请求被拒绝", "same gateway nonce reused after a successful request", second, http.StatusConflict, protocol.CodeReplayDetected, "vehicle.ingress.rejected")
}

func runSeqRollbackCase(t *testing.T) iotAcceptanceCase {
	t.Helper()
	bus := newCollectingBus()
	handler := acceptanceServer(t, bus, []string{"*"})
	first := acceptanceEnvelope(t, "IOT-ATTACK-004-A", 30, "nonce-seq-first", "GATEWAY_HEARTBEAT", map[string]interface{}{"gateway_id": "GATEWAY_001"})
	if res := postEnvelope(handler, first); res.Code != http.StatusOK {
		t.Fatalf("seq rollback precondition failed: %d %s", res.Code, res.Body.String())
	}
	second := acceptanceEnvelope(t, "IOT-ATTACK-004-B", 29, "nonce-seq-rollback", "GATEWAY_HEARTBEAT", map[string]interface{}{"gateway_id": "GATEWAY_001"})
	return postIoTCase(t, handler, bus, "IOT-ATTACK-004", "seq 回退/乱序请求被拒绝", "sequence number lower than last accepted seq for the boot id", second, http.StatusConflict, protocol.CodeSeqRollback, "vehicle.ingress.rejected")
}

func runScopeMismatchCase(t *testing.T) iotAcceptanceCase {
	t.Helper()
	bus := newCollectingBus()
	handler := acceptanceServer(t, bus, []string{"TELEMETRY_BATCH"})
	env := acceptanceEnvelope(t, "IOT-ATTACK-005", 40, "nonce-scope", "OTA_INSTALL_RESULT", map[string]interface{}{
		"vehicle_id":  "VEHICLE_001",
		"gateway_id":  "GATEWAY_001",
		"release_id":  "REL-ATTACK",
		"install_ok":  false,
	})
	return postIoTCase(t, handler, bus, "IOT-ATTACK-005", "未授权 event_type/scope 被拒绝", "gateway scope TELEMETRY_BATCH cannot submit OTA_INSTALL_RESULT", env, http.StatusForbidden, protocol.CodeScopeMismatch, "vehicle.ingress.rejected")
}

func postIoTCase(t *testing.T, handler http.Handler, bus *collectingBus, caseID, scenario, vector string, env protocol.Envelope, expectedHTTP int, expectedCode, expectedStream string) iotAcceptanceCase {
	t.Helper()
	res := postEnvelope(handler, env)
	var response map[string]interface{}
	if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response for %s: %v", caseID, err)
	}
	actualCode, _ := response["code"].(string)
	result := "FAIL"
	if res.Code == expectedHTTP && actualCode == expectedCode {
		if expectedStream == "vehicle.ingress.rejected" {
			if bus.StreamLen(expectedStream) > 0 {
				result = "PASS"
			}
		} else if bus.StreamLen(expectedStream) > 0 {
			result = "PASS"
		}
	}
	rejected := bus.Last("vehicle.ingress.rejected")
	return iotAcceptanceCase{
		CaseID:          caseID,
		Scenario:        scenario,
		AttackVector:    vector,
		ExpectedHTTP:    expectedHTTP,
		ActualHTTP:      res.Code,
		ExpectedCode:    expectedCode,
		ActualCode:      actualCode,
		ExpectedStream:  expectedStream,
		AcceptedStream:  acceptedStream(bus),
		RejectedCount:   bus.StreamLen("vehicle.ingress.rejected"),
		RejectedMessage: rejected,
		Response:         response,
		Result:           result,
	}
}

func acceptedStream(bus *collectingBus) string {
	for _, stream := range []string{"vehicle.telemetry.raw", "vehicle.ota.result", "vehicle.v2x.decision", "vehicle.digital_key.audit", "vehicle.evidence.raw", "vehicle.command.ack"} {
		if bus.StreamLen(stream) > 0 {
			return stream
		}
	}
	return ""
}

func acceptanceServer(t *testing.T, messageBus *collectingBus, scopes []string) http.Handler {
	t.Helper()
	rawRegistry := `{"gateways":[{"gateway_id":"GATEWAY_001","vehicle_id":"VEHICLE_001","status":"ACTIVE","key_status":"ACTIVE","auth_scopes":` + mustJSONString(scopes) + `,"hmac_secrets":{"kv-1":"test-secret"}}]}`
	store, err := registry.LoadStaticStore("", rawRegistry, scopes, "test-secret")
	if err != nil {
		t.Fatal(err)
	}
	return NewServer(config.Config{
		ServerPort:         "0",
		DefaultHMACSecret:  "test-secret",
		DefaultAuthScopes:  []string{"*"},
		MessageBusMode:     "memory",
		TimestampSkew:      5 * time.Minute,
		MaxBodyBytes:       1048576,
		RateLimitPerMinute: 600,
		PolicyVersion:      "acceptance",
	}, store, messageBus, slog.Default())
}

func acceptanceEnvelope(t *testing.T, caseID string, seq int64, nonce, eventType string, payload interface{}) protocol.Envelope {
	t.Helper()
	env := protocol.Envelope{
		EnvelopeVersion: protocol.EnvelopeVersion,
		MessageID:       "msg-" + caseID,
		IdempotencyKey:  "idem-" + caseID,
		FlowID:          "flow-iot-acceptance",
		RequestID:       "req-" + caseID,
		CorrelationID:   "corr-iot-acceptance",
		VehicleID:       "VEHICLE_001",
		GatewayID:       "GATEWAY_001",
		BootID:          "boot-iot-acceptance",
		Seq:             seq,
		Nonce:           nonce,
		Timestamp:       time.Now().UTC().Unix(),
		EventType:       eventType,
		KeyVersion:      "kv-1",
		PolicyVersion:   "acceptance",
		Payload:         mustJSONRaw(t, payload),
	}
	env.PayloadHash = mustPayloadHash(t, env.Payload)
	env.Signature = protocol.HMACSignature(env, "test-secret")
	return env
}

func postEnvelope(handler http.Handler, env protocol.Envelope) *httptest.ResponseRecorder {
	data, _ := json.Marshal(env)
	req := httptest.NewRequest(http.MethodPost, "/vehicle/session/hello", bytes.NewReader(data))
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res
}

func mustJSONRaw(t *testing.T, value interface{}) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func writeIoTAcceptanceArtifact(t *testing.T, cases []iotAcceptanceCase) {
	t.Helper()
	root := findRepoRoot(t)
	out := filepath.Join(root, "AegisDrive_Final_Acceptance", "artifacts")
	if err := os.MkdirAll(out, 0755); err != nil {
		t.Fatal(err)
	}
	payload := map[string]interface{}{
		"run_at":          time.Now().UTC().Format(time.RFC3339),
		"service":         "vehicle-ingress",
		"evidence_stream": "vehicle.ingress.rejected",
		"source_files": []string{
			"apps/vehicle-ingress-go/internal/ingress/server.go",
			"apps/vehicle-ingress-go/internal/protocol/protocol.go",
			"apps/vehicle-ingress-go/internal/registry/store.go",
		},
		"summary": map[string]interface{}{
			"total": len(cases),
			"pass":  countIoTResults(cases, "PASS"),
			"fail":  countIoTResults(cases, "FAIL"),
		},
		"cases": cases,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "iot_attack_interception_chain.json"), data, 0644); err != nil {
		t.Fatal(err)
	}
}

func countIoTResults(cases []iotAcceptanceCase, result string) int {
	count := 0
	for _, c := range cases {
		if c.Result == result {
			count++
		}
	}
	return count
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "AegisDrive_Final_Acceptance")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("could not locate repo root from %s", dir)
		}
		dir = parent
	}
}
