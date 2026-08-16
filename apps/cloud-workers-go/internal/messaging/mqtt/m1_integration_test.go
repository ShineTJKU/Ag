//go:build m1integration

// Real-environment M1 acceptance tests (TASK-050).
// These tests require a RUNNING Mosquitto broker with TLS + ACL and the
// M1 test PKI; run via scripts/verification/mqtt/m1_transport.ps1 which
// starts the real broker and sets M1_* env vars. They are NOT run by
// plain `go test` (build tag m1integration). No fake broker, no simulated
// TLS — every assertion is against the real broker.
package mqtt

import (
    "context"
    "fmt"
    "os"
    "testing"
    "time"

    "aegisdrive/cloud-workers-go/internal/messaging/topics"
)

func m1ConfigFromEnv(t *testing.T) Config {
    t.Helper()
    cfg := Config{
        BrokerURL:      os.Getenv("M1_BROKER"),
        ClientID:       os.Getenv("M1_CLIENT"),
        CAFile:         os.Getenv("M1_CA"),
        CertFile:       os.Getenv("M1_CERT"),
        KeyFile:        os.Getenv("M1_KEY"),
        ConnectTimeout: 8 * time.Second,
        ReconnectBase:  1 * time.Second,
        ReconnectMax:   3 * time.Second,
    }
    if cfg.BrokerURL == "" || cfg.CAFile == "" || cfg.CertFile == "" || cfg.KeyFile == "" {
        t.Fatal("M1_* env vars not set — run via m1_transport.ps1")
    }
    return cfg
}

// TestRealTLSConnectPublishSubscribe: valid cert → CONNECT, QoS1 publish on
// own telemetry topic, QoS1 subscribe on own commands/request topic, state
// metrics connected.
func TestRealTLSConnectPublishSubscribe(t *testing.T) {
    c, err := New(m1ConfigFromEnv(t))
    if err != nil { t.Fatalf("New: %v", err) }
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := c.Connect(ctx); err != nil {
        t.Fatalf("CONNECT_FAIL (real broker, valid cert): %v", err)
    }
    defer c.Disconnect(200 * time.Millisecond)

    tp, err := topics.VehicleTopic("VEH-001", topics.KindTelemetry)
    if err != nil { t.Fatal(err) }
    if err := c.PublishQoS1(ctx, tp, []byte(`{"seq":1}`)); err != nil {
        t.Fatalf("PUBLISH_FAIL: %v", err)
    }

    cmdTopic, err := topics.VehicleTopic("VEH-001", topics.KindCommandRequest)
    if err != nil { t.Fatal(err) }
    if err := c.SubscribeQoS1(ctx, cmdTopic, func(t string, p []byte) {}); err != nil {
        t.Fatalf("SUBSCRIBE_FAIL: %v", err)
    }

    connected, reconnects, _, _, state, _, _ := c.Snapshot()
    if !connected || state != StateConnected {
        t.Fatalf("STATE_FAIL connected=%v reconnects=%d state=%s", connected, reconnects, state)
    }
    t.Logf("STATE_OK connected=%v reconnects=%d state=%s", connected, reconnects, state)
}

// TestWrongCertDenied: a certificate NOT signed by the broker CA must be
// rejected by the REAL TLS handshake (Connect must fail).
func TestWrongCertDenied(t *testing.T) {
    c, err := New(m1ConfigFromEnv(t))
    if err != nil { t.Fatalf("New: %v", err) }
    ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
    defer cancel()
    if err := c.Connect(ctx); err == nil {
        t.Fatal("wrong CA cert MUST be rejected by TLS handshake (got CONNECT_OK)")
    } else {
        t.Logf("wrong-cert-denied: %v", err)
    }
}

// TestWrongTopicACLDenied triggers a cross-vehicle publish so the REAL broker
// ACL evaluates it. Mosquitto rejects it with "Denied PUBLISH" + PUBACK
// rc135 (Not authorized) WITHOUT dropping the connection; paho v1.4.3 does
// not surface the PUBACK reason code, so the authoritative denial evidence
// is the broker's Denied PUBLISH log line, asserted by the acceptance script.
func TestWrongTopicACLDenied(t *testing.T) {
    c, err := New(m1ConfigFromEnv(t))
    if err != nil { t.Fatalf("New: %v", err) }
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := c.Connect(ctx); err != nil {
        t.Fatalf("CONNECT_FAIL: %v", err)
    }
    defer c.Disconnect(200 * time.Millisecond)

    // Cross-vehicle publish (ACL must deny). Transport layer may return nil
    // (PUBACK rc135); broker-side denial asserted from mosquitto logs by script.
    if err := c.PublishQoS1(ctx, "aegisdrive/v1/vehicles/VEH-002/telemetry", []byte("{}")); err != nil {
        t.Logf("publish error (broker-side deny expected): %v", err)
    } else {
        t.Log("publish transport-acked; broker Denied PUBLISH asserted from logs by script")
    }
    time.Sleep(1 * time.Second)
}

// TestReconnectOnBrokerRestart: the client must auto-reconnect after the
// REAL broker restarts. The script restarts the broker ~6s after starting
// this test; we poll until reconnects >= 1 and state is connected.
func TestReconnectOnBrokerRestart(t *testing.T) {
    c, err := New(m1ConfigFromEnv(t))
    if err != nil { t.Fatalf("New: %v", err) }
    ctx := context.Background()
    if err := c.Connect(ctx); err != nil {
        t.Fatalf("CONNECT_FAIL: %v", err)
    }
    defer c.Disconnect(200 * time.Millisecond)

    deadline := time.Now().Add(45 * time.Second)
    for time.Now().Before(deadline) {
        connected, reconnects, _, _, state, _, _ := c.Snapshot()
        if connected && reconnects >= 1 && state == StateConnected {
            t.Logf("RECONNECT_OK reconnects=%d state=%s", reconnects, state)
            return
        }
        time.Sleep(500 * time.Millisecond)
    }
    connected, reconnects, _, _, state, lastErr, _ := c.Snapshot()
    t.Fatalf("RECONNECT_TIMEOUT connected=%v reconnects=%d state=%s err=%s",
        connected, reconnects, state, lastErr)
}

func init() {
    // ensure unused import check passes if fmt is dropped later
    _ = fmt.Sprintf
}
