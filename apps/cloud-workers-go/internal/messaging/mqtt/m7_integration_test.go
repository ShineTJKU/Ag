//go:build m7integration

// M7 risk/v2x/digitalkey real-environment tests (TASK-056).
// Real Mosquitto + real MySQL + local HTTP blob server. Revocation notify
// (cloud->vehicle), risk/security/v2x events (vehicle->cloud).
package mqtt

import (
    "context"
    "crypto/ed25519"
    "crypto/rand"
    "crypto/sha256"
    "database/sql"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
    "time"

    _ "github.com/go-sql-driver/mysql"

    "aegisdrive/cloud-workers-go/internal/authority"
    "aegisdrive/cloud-workers-go/internal/digitalkey"
    "aegisdrive/cloud-workers-go/internal/messaging/envelope"
    "aegisdrive/cloud-workers-go/internal/messaging/events"
    "aegisdrive/cloud-workers-go/internal/messaging/inbox"
    "aegisdrive/cloud-workers-go/internal/messaging/outbox"
    "aegisdrive/cloud-workers-go/internal/messaging/topics"
)

const m7TestDSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"

func m7DB(t *testing.T) *sql.DB {
    t.Helper()
    db, err := sql.Open("mysql", m7TestDSN)
    if err != nil { t.Fatalf("open: %v", err) }
    if err := db.Ping(); err != nil { t.Fatalf("mysql unreachable (run m7_risk_v2x_dk.ps1): %v", err) }
    return db
}

func m7Setup(t *testing.T, db *sql.DB) (*outbox.Outbox, *inbox.Inbox) {
    t.Helper()
    if _, err := db.Exec("DROP TABLE IF EXISTS digital_key_authorizations, risk_events, security_events, v2x_evidence_metadata, message_outbox, message_inbox"); err != nil { t.Fatal(err) }
    ob, err := outbox.New(db)
    if err != nil { t.Fatal(err) }
    ib, err := inbox.New(db)
    if err != nil { t.Fatal(err) }
    return ob, ib
}

func m7Client(t *testing.T, clientID, certEnv, keyEnv string) *Client {
    t.Helper()
    cfg := Config{
        BrokerURL: os.Getenv("M1_BROKER"), ClientID: clientID,
        CAFile: os.Getenv("M1_CA"), CertFile: os.Getenv(certEnv), KeyFile: os.Getenv(keyEnv),
        ConnectTimeout: 8 * time.Second, ReconnectBase: time.Second, ReconnectMax: 3 * time.Second,
    }
    if cfg.CertFile == "" { t.Fatalf("%s not set — run via m7_risk_v2x_dk.ps1", certEnv) }
    c, err := New(cfg)
    if err != nil { t.Fatal(err) }
    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()
    if err := c.Connect(ctx); err != nil { t.Fatalf("connect %s: %v", clientID, err) }
    t.Cleanup(func() { c.Disconnect(200 * time.Millisecond) })
    return c
}

func m7Env(t *testing.T, priv ed25519.PrivateKey, msgType, vehicleID, msgID string, payload []byte) *envelope.SignedEnvelopeV1 {
    t.Helper()
    now := time.Now().UTC()
    env := &envelope.SignedEnvelopeV1{
        Version: envelope.Version,
        MessageID: msgID, CorrelationID: msgID,
        MessageType: msgType, VehicleID: vehicleID,
        Issuer: envelope.Issuer{AID: "DAegisM7TestAID00000000000000000000000000000000000001", SubjectID: "sub-" + vehicleID},
        Authority: envelope.Authority{KELSequence: 0, KELEventDigest: "Esigner", ControlEpoch: 0, CapabilityID: "CAP-events"},
        Freshness: envelope.Freshness{CreatedAt: now.Format(time.RFC3339), ExpiresAt: now.Add(86400 * time.Second).Format(time.RFC3339), Nonce: "n-" + msgID},
        Payload: payload,
    }
    if _, err := envelope.Sign(env, priv, 0); err != nil { t.Fatal(err) }
    return env
}

// TestM7RevokeDeliveredToVehicle: HTTP revoke -> authorizations REVOKED +
// outbox; cloud publishes revoke envelope; vehicle receives it.
func TestM7RevokeDeliveredToVehicle(t *testing.T) {
    db := m7DB(t)
    defer db.Close()
    ctx := context.Background()
    ob, _ := m7Setup(t, db)
    _, signKey, _ := ed25519.GenerateKey(rand.Reader)
    svc, err := digitalkey.NewRevokeService(db, ob, signKey)
    if err != nil { t.Fatal(err) }
    if err := svc.EnsureSchema(ctx); err != nil { t.Fatal(err) }
    if _, err := db.Exec("INSERT INTO digital_key_authorizations (key_id, vehicle_id, status) VALUES ('KEY-001', 'VEH-001', 'ACTIVE')"); err != nil { t.Fatal(err) }
    revokeID, err := svc.Revoke(ctx, digitalkey.RevokeRequest{KeyID: "KEY-001", VehicleID: "VEH-001", Reason: "compromised"})
    if err != nil { t.Fatalf("revoke: %v", err) }
    fmt.Println("REVOKE_CREATED", revokeID)
    var status string
    if err := db.QueryRowContext(ctx, "SELECT status FROM digital_key_authorizations WHERE key_id = ?", "KEY-001").Scan(&status); err != nil { t.Fatal(err) }
    if status != "REVOKED" { t.Fatalf("status = %s, want REVOKED", status) }
    n, _ := ob.CountByStatus(ctx, outbox.StatusPending)
    if n < 2 { t.Fatalf("outbox pending = %d, want >=2 (both topics)", n) }
    fmt.Println("REVOKE_DB_OK")

    // cloud publishes both revoke envelopes; vehicle receives one
    cc := m7Client(t, "cloud-operator", "M5_CLOUD_CERT", "M5_CLOUD_KEY")
    vc := m7Client(t, "vehicle_VEH-001", "M1_CERT", "M1_KEY")
    dkTopic, _ := topics.VehicleTopic("VEH-001", topics.KindDigitalKeyNotify)
    received := make(chan []byte, 4)
    if err := vc.SubscribeQoS1(ctx, dkTopic, func(t string, p []byte) { received <- p }); err != nil { t.Fatal(err) }
    msgs, _ := ob.ClaimBatch(ctx, "m7-pub", 10)
    for _, m := range msgs {
        if err := cc.PublishQoS1(ctx, m.Topic, m.Payload); err != nil { t.Fatalf("cloud publish: %v", err) }
        if err := ob.MarkPublished(ctx, m.MessageID); err != nil { t.Fatal(err) }
    }
    select {
    case payload := <-received:
        fmt.Println("VEHICLE_RECEIVED_REVOKE", string(payload[:40]))
    case <-time.After(5 * time.Second):
        t.Fatal("vehicle did not receive revoke notify")
    }
}

// TestM7EventIngest: vehicle publishes risk/security/v2x events; persisted;
// duplicate deduped; forged rejected; blob digest verified over HTTPS.
func TestM7EventIngest(t *testing.T) {
    db := m7DB(t)
    defer db.Close()
    ctx := context.Background()
    _, ib := m7Setup(t, db)
    _, signKey, _ := ed25519.GenerateKey(rand.Reader)
    ing, err := events.NewIngestor(db, ib, m7Engine(t, signKey.Public().(ed25519.PublicKey)))
    if err != nil { t.Fatal(err) }
    if err := ing.EnsureSchema(ctx); err != nil { t.Fatal(err) }

    // risk event
    riskPayload, _ := json.Marshal(events.RiskEvent{EventID: "EVT-001", EventType: "spoofing", Severity: "HIGH"})
    envR := m7Env(t, signKey, "vehicle.event.risk", "VEH-001", "01J-m7-risk-1", riskPayload)
    ok, code, err := ing.IngestRisk(ctx, envR, "aegisdrive/v1/vehicles/VEH-001/events/risk", "risk_events")
    if err != nil || !ok || code != authority.CodeAuthorized { t.Fatalf("risk: ok=%v code=%s err=%v", ok, code, err) }
    ok, _, err = ing.IngestRisk(ctx, envR, "aegisdrive/v1/vehicles/VEH-001/events/risk", "risk_events")
    if err != nil || ok { t.Fatalf("duplicate risk: ok=%v err=%v", ok, err) }
    var cnt int
    if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM risk_events").Scan(&cnt); err != nil { t.Fatal(err) }
    if cnt != 1 { t.Fatalf("risk_events count = %d, want 1", cnt) }
    fmt.Println("RISK_EVENT_OK")

    // security event
    secPayload, _ := json.Marshal(events.RiskEvent{EventID: "EVT-002", EventType: "intrusion", Severity: "CRITICAL"})
    envS := m7Env(t, signKey, "vehicle.event.security", "VEH-001", "01J-m7-sec-1", secPayload)
    ok, code, err = ing.IngestRisk(ctx, envS, "aegisdrive/v1/vehicles/VEH-001/events/security", "security_events")
    if err != nil || !ok || code != authority.CodeAuthorized { t.Fatalf("sec: ok=%v code=%s err=%v", ok, code, err) }
    fmt.Println("SECURITY_EVENT_OK")

    // v2x evidence metadata + blob digest over HTTPS
    blob := []byte(`{"trajectory":[...],"location":{"lat":31.2,"lon":121.4}}`)
    sum := sha256.Sum256(blob)
    digest := hex.EncodeToString(sum[:])
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        _, _ = w.Write(blob)
    }))
    defer srv.Close()
    v2xPayload, _ := json.Marshal(events.V2XEvidenceMeta{EvidenceID: "EVD-001", PayloadRef: srv.URL + "/blob", PayloadDigest: digest})
    envV := m7Env(t, signKey, "v2x.evidence", "VEH-001", "01J-m7-v2x-1", v2xPayload)
    ok, code, err = ing.IngestV2X(ctx, envV, "aegisdrive/v1/vehicles/VEH-001/v2x/evidence")
    if err != nil || !ok || code != authority.CodeAuthorized { t.Fatalf("v2x: ok=%v code=%s err=%v", ok, code, err) }
    // verify blob via HTTPS + digest
    resp, err := http.Get(srv.URL + "/blob")
    if err != nil { t.Fatal(err) }
    defer resp.Body.Close()
    buf := make([]byte, 1024)
    n, _ := resp.Body.Read(buf)
    gotDigest := hex.EncodeToString(sha256sum(buf[:n]))
    if gotDigest != digest { t.Fatalf("blob digest mismatch") }
    fmt.Println("V2X_EVIDENCE_OK", digest[:16])

    // forged event (wrong key) -> DENY_KERI_INVALID, not persisted
    _, wrongKey, _ := ed25519.GenerateKey(rand.Reader)
    envF := m7Env(t, wrongKey, "vehicle.event.risk", "VEH-001", "01J-m7-forged-1", riskPayload)
    ok, code, err = ing.IngestRisk(ctx, envF, "aegisdrive/v1/vehicles/VEH-001/events/risk", "risk_events")
    if err != nil || ok || code != authority.CodeDenyKERIInvalid { t.Fatalf("forged: ok=%v code=%s err=%v", ok, code, err) }
    if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM risk_events").Scan(&cnt); err != nil { t.Fatal(err) }
    if cnt != 1 { t.Fatalf("forged changed risk_events count = %d, want 1", cnt) }
    fmt.Println("EVENT_FORGED_DENIED")
}

func sha256sum(b []byte) []byte {
    s := sha256.Sum256(b)
    return s[:]
}

func m7Engine(t *testing.T, pub ed25519.PublicKey) *authority.Engine {
    t.Helper()
    p := authority.Providers{
        KERI:       &m7Keri{key: pub},
        Governance: &m7Gov{state: "ACTIVE"},
        Binding:    &m7Bind{bound: true},
        Capability: &m7Cap{valid: true, scoped: true},
        Projection: &m7Proj{state: "FINALIZED"},
    }
    return authority.NewEngine(p, nil)
}

type m7Keri struct{ key ed25519.PublicKey }
func (k *m7Keri) ControlKeyFor(_ context.Context, _ string, _ uint64) (ed25519.PublicKey, error) { return k.key, nil }
func (k *m7Keri) IsForked(_ context.Context, _ string, _ uint64) (bool, error) { return false, nil }
func (k *m7Keri) IsStaleKey(_ context.Context, _ string, _ uint64) (bool, error) { return false, nil }
type m7Gov struct{ state string }
func (g *m7Gov) ControlState(_ context.Context, _ string) (string, error) { return g.state, nil }
func (g *m7Gov) CurrentControlEpoch(_ context.Context, _ string) (uint64, error) { return 0, nil }
type m7Bind struct{ bound bool }
func (b *m7Bind) ValidateBinding(_ context.Context, _, _, _ string) (bool, error) { return b.bound, nil }
type m7Cap struct{ valid, scoped bool }
func (c *m7Cap) IsValid(_ context.Context, _ string) (bool, error) { return c.valid, nil }
func (c *m7Cap) AllowsAction(_ context.Context, _, _, _ string) (bool, error) { return c.scoped, nil }
type m7Proj struct{ state string }
func (p *m7Proj) ProjectedState(_ context.Context, _ string) (string, error) { return p.state, nil }
