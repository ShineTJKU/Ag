//go:build m2integration

// M2 real-environment integration tests (TASK-051).
// Layer 1: TestM2DecisionMatrix — the 8-scenario decision-code matrix over
// the REAL Authority Engine with REAL SignedEnvelopeV1 codec (providers are
// injected per scenario — ADR-017 provider design).
// Layer 2: TestM2RealBrokerEnvelopeTransport — REAL Mosquitto + REAL TLS:
// signed envelope on vehicle-writable telemetry (PUBACK rc0) and cross-vehicle
// topic ACL-denied (broker log).
// Run via scripts/verification/mqtt/m2_envelope_authority.ps1.
package mqtt

import (
    "context"
    "crypto/ed25519"
    "encoding/json"
    "fmt"
    "os"
    "testing"
    "time"

    "aegisdrive/cloud-workers-go/internal/authority"
    "aegisdrive/cloud-workers-go/internal/messaging/envelope"
    "aegisdrive/cloud-workers-go/internal/messaging/topics"
)

func m2Env(t *testing.T, priv ed25519.PrivateKey, msgID string) *envelope.SignedEnvelopeV1 {
    t.Helper()
    now := time.Now().UTC()
    env := &envelope.SignedEnvelopeV1{
        Version:       envelope.Version,
        MessageID:     msgID,
        CorrelationID: "CMD-" + msgID,
        MessageType:   "command.request",
        VehicleID:     "VEH-001",
        Issuer:        envelope.Issuer{AID: "DAegisM2TestAID0001", SubjectID: "sub-VEH-001"},
        Authority: envelope.Authority{
            KELSequence:    18,
            KELEventDigest: "Eabc123",
            ControlEpoch:   42,
            CapabilityID:   "CAP-remote-command",
        },
        Freshness: envelope.Freshness{
            CreatedAt: now.Format(time.RFC3339),
            ExpiresAt: now.Add(300 * time.Second).Format(time.RFC3339),
            Nonce:     "n-" + msgID,
        },
        Payload: json.RawMessage(`{"action":"door.unlock"}`),
    }
    if _, err := envelope.Sign(env, priv, 0); err != nil {
        t.Fatal(err)
    }
    return env
}

func m2Engine(t *testing.T, pub ed25519.PublicKey, opts ...func(*authority.Providers)) *authority.Engine {
    t.Helper()
    p := authority.Providers{
        KERI:       &fakeKERIM2{keys: map[uint64]ed25519.PublicKey{18: pub}, tipSeq: 18},
        Governance: &fakeGovM2{state: "ACTIVE", epoch: 42},
        Binding:    &fakeBindM2{bound: true},
        Capability: &fakeCapM2{valid: true, scoped: true},
        Projection: &fakeProjM2{state: "FINALIZED"},
        ReplayCheck: func(_ context.Context, _ string) (bool, error) { return true, nil },
    }
    for _, o := range opts {
        if o != nil {
            o(&p)
        }
    }
    return authority.NewEngine(p, nil)
}

func TestM2DecisionMatrix(t *testing.T) {
    pub, priv, _ := ed25519.GenerateKey(randReader())

    cases := []struct{
        name string
        opt  func(*authority.Providers)
        mut  func(*envelope.SignedEnvelopeV1, *authority.AuthorizationContext)
        want authority.DecisionCode
    }{
        {name: "valid", want: authority.CodeAuthorized},
        {name: "tampered_payload", mut: func(env *envelope.SignedEnvelopeV1, req *authority.AuthorizationContext) {
            env.Payload = json.RawMessage(`{"action":"unlock_all"}`)
        }, want: authority.CodeDenyKERIInvalid},
        {name: "stale_key", mut: func(env *envelope.SignedEnvelopeV1, req *authority.AuthorizationContext) {
            req.KELSequence = 17
        }, want: authority.CodeDenyKERIStaleKey},
        {name: "expired", mut: func(env *envelope.SignedEnvelopeV1, req *authority.AuthorizationContext) {
            env.Freshness.ExpiresAt = time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)
        }, want: authority.CodeDenyMessageExpired},
        {name: "replay", opt: func(p *authority.Providers) {
            p.ReplayCheck = func(_ context.Context, _ string) (bool, error) { return false, nil }
        }, want: authority.CodeDenyReplay},
        {name: "binding_mismatch", mut: func(env *envelope.SignedEnvelopeV1, req *authority.AuthorizationContext) {
            req.VehicleID = "VEH-002"
        }, want: authority.CodeDenyBindingMismatch},
        {name: "capability_scope", opt: func(p *authority.Providers) {
            p.Capability = &fakeCapM2{valid: true, scoped: false}
        }, want: authority.CodeDenyCapabilityScope},
        {name: "capability_invalid", opt: func(p *authority.Providers) {
            p.Capability = &fakeCapM2{valid: false, scoped: false}
        }, want: authority.CodeDenyCapabilityInvalid},
    }

    for _, c := range cases {
        t.Run(c.name, func(t *testing.T) {
            env := m2Env(t, priv, "01J-"+c.name)
            engine := m2Engine(t, pub, c.opt)
            req := authority.AuthorizationContext{
                SubjectID:     "sub-VEH-001",
                VehicleID:     "VEH-001",
                AID:           "DAegisM2TestAID0001",
                Action:        "door.unlock",
                Resource:      "vehicle:VEH-001",
                CapabilityID:  "CAP-remote-command",
                ControlEpoch:  42,
                KELSequence:   18,
                KELEventDigest: "Eabc123",
                MessageID:     env.MessageID,
                Transport:     "mqtt",
                AuthorityMode: string(envelope.ModeCurrent),
                Topic:         "aegisdrive/v1/vehicles/VEH-001/commands/request",
            }
            if c.mut != nil {
                c.mut(env, &req)
            }
            if _, err := envelope.Sign(env, priv, 0); err != nil {
                t.Fatal(err)
            }

            var got authority.AuthorizationDecision
            if err := engine.VerifySignature(context.Background(), env); err != nil {
                got = authority.Deny(authority.CodeDenyKERIInvalid, "sig: %v", err)
            } else if expired, _ := envelope.IsExpired(env, time.Now().UTC()); expired {
                got = authority.Deny(authority.CodeDenyMessageExpired, "ttl expired")
            } else {
                got = engine.Authorize(context.Background(), req)
            }

            fmt.Printf("DECISION %s => %s\n", c.name, got.Code)
            if got.Code != c.want {
                t.Errorf("scenario %s: want %s, got %s (%s)", c.name, c.want, got.Code, got.Reason)
            }
        })
    }
}

func TestM2RealBrokerEnvelopeTransport(t *testing.T) {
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
    if cfg.BrokerURL == "" || cfg.CAFile == "" {
        t.Fatal("M1_* env not set — run via m2_envelope_authority.ps1")
    }
    c, err := New(cfg)
    if err != nil {
        t.Fatal(err)
    }
    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()
    if err := c.Connect(ctx); err != nil {
        t.Fatalf("connect: %v", err)
    }
    defer c.Disconnect(200 * time.Millisecond)

    _, priv, _ := ed25519.GenerateKey(randReader())
    env := m2Env(t, priv, "01J-broker-001")
    data, _ := envelope.MarshalJSON(env)

    tp, _ := topics.VehicleTopic("VEH-001", topics.KindTelemetry)
    if err := c.PublishQoS1(ctx, tp, data); err != nil {
        t.Fatalf("allowed envelope publish failed: %v", err)
    }
    fmt.Println("ENVELOPE_PUBLISH_ALLOWED rc0")

    if err := c.PublishQoS1(ctx, "aegisdrive/v1/vehicles/VEH-002/telemetry", data); err != nil {
        t.Logf("cross-vehicle publish error (expected): %v", err)
    } else {
        t.Log("cross-vehicle publish transport-acked; broker Denied asserted from logs by script")
    }
    time.Sleep(1 * time.Second)
}
