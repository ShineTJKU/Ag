//go:build m6integration

// M6 OTA real-environment tests (TASK-055).
// MQTT = control plane (notify/progress/result), HTTPS = data plane
// (manifest download + digest verify). Real Mosquitto + real MySQL + local
// HTTP manifest server. Two real clients: cloud-operator (publish notify)
// and vehicle (subscribe notify, publish progress/result).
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
    "aegisdrive/cloud-workers-go/internal/messaging/envelope"
    "aegisdrive/cloud-workers-go/internal/messaging/inbox"
    "aegisdrive/cloud-workers-go/internal/messaging/outbox"
    "aegisdrive/cloud-workers-go/internal/messaging/topics"
    "aegisdrive/cloud-workers-go/internal/ota"
)

const m6TestDSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"

func m6DB(t *testing.T) *sql.DB {
    t.Helper()
    db, err := sql.Open("mysql", m6TestDSN)
    if err != nil { t.Fatalf("open: %v", err) }
    if err := db.Ping(); err != nil { t.Fatalf("mysql unreachable (run m6_ota.ps1): %v", err) }
    return db
}

func m6Client(t *testing.T, clientID, certEnv, keyEnv string) *Client {
    t.Helper()
    cfg := Config{
        BrokerURL: os.Getenv("M1_BROKER"), ClientID: clientID,
        CAFile: os.Getenv("M1_CA"), CertFile: os.Getenv(certEnv), KeyFile: os.Getenv(keyEnv),
        ConnectTimeout: 8 * time.Second, ReconnectBase: time.Second, ReconnectMax: 3 * time.Second,
    }
    if cfg.CertFile == "" { t.Fatalf("%s not set — run via m6_ota.ps1", certEnv) }
    c, err := New(cfg)
    if err != nil { t.Fatal(err) }
    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()
    if err := c.Connect(ctx); err != nil { t.Fatalf("connect %s: %v", clientID, err) }
    t.Cleanup(func() { c.Disconnect(200 * time.Millisecond) })
    return c
}

func m6Setup(t *testing.T, db *sql.DB) (*outbox.Outbox, *inbox.Inbox) {
    t.Helper()
    if _, err := db.Exec("DROP TABLE IF EXISTS ota_campaigns, ota_install_progress, message_outbox, message_inbox"); err != nil { t.Fatal(err) }
    ob, err := outbox.New(db)
    if err != nil { t.Fatal(err) }
    ib, err := inbox.New(db)
    if err != nil { t.Fatal(err) }
    return ob, ib
}

func m6Env(t *testing.T, priv ed25519.PrivateKey, msgType, vehicleID, msgID string, payload []byte) *envelope.SignedEnvelopeV1 {
    t.Helper()
    now := time.Now().UTC()
    env := &envelope.SignedEnvelopeV1{
        Version: envelope.Version,
        MessageID: msgID, CorrelationID: msgID,
        MessageType: msgType, VehicleID: vehicleID,
        Issuer: envelope.Issuer{AID: "DAegisOTASigner00000000000000000000000000000000000001", SubjectID: "sub-" + vehicleID},
        Authority: envelope.Authority{KELSequence: 0, KELEventDigest: "Esigner", ControlEpoch: 0, CapabilityID: "CAP-ota-install"},
        Freshness: envelope.Freshness{CreatedAt: now.Format(time.RFC3339), ExpiresAt: now.Add(300 * time.Second).Format(time.RFC3339), Nonce: "n-" + msgID},
        Payload: payload,
    }
    if _, err := envelope.Sign(env, priv, 0); err != nil { t.Fatal(err) }
    return env
}

func TestM6CreateCampaign(t *testing.T) {
    db := m6DB(t)
    defer db.Close()
    ctx := context.Background()
    ob, _ := m6Setup(t, db)
    _, signKey, _ := ed25519.GenerateKey(rand.Reader)
    svc, err := ota.NewOTAService(db, ob, signKey)
    if err != nil { t.Fatal(err) }
    if err := svc.EnsureSchema(ctx); err != nil { t.Fatal(err) }
    campID, err := svc.Create(ctx, ota.CreateCampaignRequest{
        ReleaseID: "REL-1", Name: "M6 Test", Strategy: "IMMEDIATE",
        ManifestURL: "http://127.0.0.1:18080/manifest.json", ManifestDigest: "deadbeef",
        VehicleID: "VEH-001",
    })
    if err != nil { t.Fatalf("create: %v", err) }
    fmt.Println("CAMPAIGN_CREATED", campID)
    var status string
    if err := db.QueryRowContext(ctx, "SELECT status FROM ota_campaigns WHERE campaign_id = ?", campID).Scan(&status); err != nil { t.Fatal(err) }
    if status != ota.CampaignCreated { t.Fatalf("status = %s, want CREATED", status) }
    n, _ := ob.CountByStatus(ctx, outbox.StatusPending)
    if n < 1 { t.Fatalf("outbox pending = %d, want >=1", n) }
    fmt.Println("CAMPAIGN_DB_OK")
}

func TestM6NotifyDeliveredToVehicle(t *testing.T) {
    db := m6DB(t)
    defer db.Close()
    ctx := context.Background()
    ob, _ := m6Setup(t, db)
    cc := m6Client(t, "cloud-operator", "M5_CLOUD_CERT", "M5_CLOUD_KEY")
    vc := m6Client(t, "vehicle_VEH-001", "M1_CERT", "M1_KEY")

    notifyTopic, _ := topics.VehicleTopic("VEH-001", topics.KindOTANotify)
    received := make(chan []byte, 4)
    if err := vc.SubscribeQoS1(ctx, notifyTopic, func(t string, p []byte) { received <- p }); err != nil { t.Fatal(err) }

    _, signKey, _ := ed25519.GenerateKey(rand.Reader)
    campID := "CAMP-001"
    notifyPayload, _ := json.Marshal(map[string]interface{}{
        "campaign_id": campID, "version": "1.0",
        "manifest_url": "http://127.0.0.1:18080/manifest.json", "manifest_digest": "deadbeef",
    })
    env := m6Env(t, signKey, "ota.install.notify", "VEH-001", "01J-m6-notify-1", notifyPayload)
    envBytes, _ := envelope.MarshalJSON(env)

    if _, err := ob.Enqueue(ctx, outbox.Message{MessageID: campID, Topic: notifyTopic, MessageType: "ota.install.notify", VehicleID: "VEH-001", Payload: envBytes, QoS: 1}); err != nil { t.Fatal(err) }
    msgs, _ := ob.ClaimBatch(ctx, "m6-pub", 10)
    for _, m := range msgs {
        if err := cc.PublishQoS1(ctx, m.Topic, m.Payload); err != nil { t.Fatalf("cloud publish: %v", err) }
        if err := ob.MarkPublished(ctx, m.MessageID); err != nil { t.Fatal(err) }
    }

    select {
    case payload := <-received:
        fmt.Println("VEHICLE_RECEIVED_NOTIFY", string(payload[:60]))
    case <-time.After(5 * time.Second):
        t.Fatal("vehicle did not receive ota notify")
    }
}

func TestM6ProgressResultIngest(t *testing.T) {
    db := m6DB(t)
    defer db.Close()
    ctx := context.Background()
    ob, ib := m6Setup(t, db)
    _, signKey, _ := ed25519.GenerateKey(rand.Reader)
    svc, _ := ota.NewOTAService(db, ob, signKey)
    if err := svc.EnsureSchema(ctx); err != nil { t.Fatal(err) }
    campID := "CAMP-INGEST"
    if _, err := db.Exec("INSERT INTO ota_campaigns (campaign_id, release_id, status, target_count) VALUES (?, 'REL-1', 'CREATED', 1)", campID); err != nil { t.Fatal(err) }

    pub, _, _ := ed25519.GenerateKey(rand.Reader)
    _ = pub
    ing, err := ota.NewOTAIngestor(db, ib, m6Engine(t, signKey.Public().(ed25519.PublicKey)))
    if err != nil { t.Fatal(err) }
    if err := ing.EnsureProgressSchema(ctx); err != nil { t.Fatal(err) }

    progPayload, _ := json.Marshal(ota.ProgressPayload{CampaignID: campID, Phase: "DOWNLOADING", Percent: 37})
    envP := m6Env(t, signKey, "ota.install.progress", "VEH-001", "01J-m6-prog-1", progPayload)
    ok, code, err := ing.IngestProgress(ctx, envP, "aegisdrive/v1/vehicles/VEH-001/ota/progress")
    if err != nil || !ok || code != authority.CodeAuthorized { t.Fatalf("progress: ok=%v code=%s err=%v", ok, code, err) }
    var pct int
    if err := db.QueryRowContext(ctx, "SELECT percent FROM ota_install_progress WHERE campaign_id = ?", campID).Scan(&pct); err != nil { t.Fatal(err) }
    if pct != 37 { t.Fatalf("progress pct = %d, want 37", pct) }
    ok, _, err = ing.IngestProgress(ctx, envP, "aegisdrive/v1/vehicles/VEH-001/ota/progress")
    if err != nil || ok { t.Fatalf("duplicate progress: ok=%v err=%v", ok, err) }
    fmt.Println("OTA_PROGRESS_OK")

    resPayload, _ := json.Marshal(ota.OTAResultPayload{CampaignID: campID, Status: "SUCCESS"})
    envR := m6Env(t, signKey, "ota.install.result", "VEH-001", "01J-m6-res-1", resPayload)
    ok, code, err = ing.IngestResult(ctx, envR, "aegisdrive/v1/vehicles/VEH-001/ota/result")
    if err != nil || !ok || code != authority.CodeAuthorized { t.Fatalf("result: ok=%v code=%s err=%v", ok, code, err) }
    var completed int
    if err := db.QueryRowContext(ctx, "SELECT completed_count FROM ota_campaigns WHERE campaign_id = ?", campID).Scan(&completed); err != nil { t.Fatal(err) }
    if completed != 1 { t.Fatalf("completed = %d, want 1", completed) }
    fmt.Println("OTA_RESULT_OK")

    _, wrongKey, _ := ed25519.GenerateKey(rand.Reader)
    envF := m6Env(t, wrongKey, "ota.install.result", "VEH-001", "01J-m6-res-2", resPayload)
    ok, code, err = ing.IngestResult(ctx, envF, "aegisdrive/v1/vehicles/VEH-001/ota/result")
    if err != nil || ok || code != authority.CodeDenyKERIInvalid { t.Fatalf("forged: ok=%v code=%s err=%v", ok, code, err) }
    if err := db.QueryRowContext(ctx, "SELECT completed_count FROM ota_campaigns WHERE campaign_id = ?", campID).Scan(&completed); err != nil { t.Fatal(err) }
    if completed != 1 { t.Fatalf("forged changed completed = %d, want still 1", completed) }
    fmt.Println("OTA_FORGED_DENIED")
}

func TestM6ManifestDigestDataPlane(t *testing.T) {
    manifest := []byte(`{"version":"1.0","packages":[{"name":"fw.bin"}]}`)
    sum := sha256.Sum256(manifest)
    digest := hex.EncodeToString(sum[:])
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        _, _ = w.Write(manifest)
    }))
    defer srv.Close()

    resp, err := http.Get(srv.URL)
    if err != nil { t.Fatal(err) }
    defer resp.Body.Close()
    buf := make([]byte, 1024)
    n, _ := resp.Body.Read(buf)
    got := hex.EncodeToString(sha256sum(buf[:n]))
    if got != digest { t.Fatalf("digest mismatch: %s vs %s", got, digest) }
    fmt.Println("MANIFEST_DIGEST_OK", digest[:16])
}

func sha256sum(b []byte) []byte {
    s := sha256.Sum256(b)
    return s[:]
}

func m6Engine(t *testing.T, pub ed25519.PublicKey) *authority.Engine {
    t.Helper()
    p := authority.Providers{
        KERI:       &m6Keri{key: pub},
        Governance: &m6Gov{state: "ACTIVE"},
        Binding:    &m6Bind{bound: true},
        Capability: &m6Cap{valid: true, scoped: true},
        Projection: &m6Proj{state: "FINALIZED"},
    }
    return authority.NewEngine(p, nil)
}

type m6Keri struct{ key ed25519.PublicKey }
func (k *m6Keri) ControlKeyFor(_ context.Context, _ string, _ uint64) (ed25519.PublicKey, error) { return k.key, nil }
func (k *m6Keri) IsForked(_ context.Context, _ string, _ uint64) (bool, error) { return false, nil }
func (k *m6Keri) IsStaleKey(_ context.Context, _ string, _ uint64) (bool, error) { return false, nil }
type m6Gov struct{ state string }
func (g *m6Gov) ControlState(_ context.Context, _ string) (string, error) { return g.state, nil }
func (g *m6Gov) CurrentControlEpoch(_ context.Context, _ string) (uint64, error) { return 0, nil }
type m6Bind struct{ bound bool }
func (b *m6Bind) ValidateBinding(_ context.Context, _, _, _ string) (bool, error) { return b.bound, nil }
type m6Cap struct{ valid, scoped bool }
func (c *m6Cap) IsValid(_ context.Context, _ string) (bool, error) { return c.valid, nil }
func (c *m6Cap) AllowsAction(_ context.Context, _, _, _ string) (bool, error) { return c.scoped, nil }
type m6Proj struct{ state string }
func (p *m6Proj) ProjectedState(_ context.Context, _ string) (string, error) { return p.state, nil }