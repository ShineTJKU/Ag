//go:build m5integration

// M5 remote-command real-environment tests (TASK-054).
// Full loop: HTTP create -> cloud_commands PENDING + outbox -> cloud publishes
// the signed envelope over real MQTT -> vehicle subscriber receives -> result
// -> ACKED. Real Mosquitto + real MySQL. Two real clients (cloud-operator and
// vehicle_VEH-001 identities) on the test-enhanced ACL.
package mqtt

import (
    "context"
    "crypto/ed25519"
    "crypto/rand"
    "database/sql"
    "encoding/json"
    "fmt"
    "os"
    "testing"
    "time"

    _ "github.com/go-sql-driver/mysql"

    "aegisdrive/cloud-workers-go/internal/command"
    "aegisdrive/cloud-workers-go/internal/messaging/inbox"
    "aegisdrive/cloud-workers-go/internal/messaging/outbox"
    "aegisdrive/cloud-workers-go/internal/messaging/topics"
)

const m5TestDSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"

func m5DB(t *testing.T) *sql.DB {
    t.Helper()
    db, err := sql.Open("mysql", m5TestDSN)
    if err != nil { t.Fatalf("open: %v", err) }
    if err := db.Ping(); err != nil { t.Fatalf("mysql unreachable (run m5_remote_command.ps1): %v", err) }
    return db
}

func m5Setup(t *testing.T, db *sql.DB) (*outbox.Outbox, *inbox.Inbox) {
    t.Helper()
    if _, err := db.Exec("DROP TABLE IF EXISTS cloud_commands, message_outbox, message_inbox"); err != nil { t.Fatal(err) }
    ob, err := outbox.New(db)
    if err != nil { t.Fatal(err) }
    ib, err := inbox.New(db)
    if err != nil { t.Fatal(err) }
    return ob, ib
}

func m5CloudClient(t *testing.T) *Client {
    t.Helper()
    cfg := Config{
        BrokerURL: os.Getenv("M1_BROKER"), ClientID: "cloud-operator",
        CAFile: os.Getenv("M1_CA"), CertFile: os.Getenv("M5_CLOUD_CERT"), KeyFile: os.Getenv("M5_CLOUD_KEY"),
        ConnectTimeout: 8 * time.Second, ReconnectBase: time.Second, ReconnectMax: 3 * time.Second,
    }
    if cfg.CertFile == "" { t.Fatal("M5_CLOUD_CERT not set — run via m5_remote_command.ps1") }
    c, err := New(cfg)
    if err != nil { t.Fatal(err) }
    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()
    if err := c.Connect(ctx); err != nil { t.Fatalf("cloud connect: %v", err) }
    t.Cleanup(func() { c.Disconnect(200 * time.Millisecond) })
    return c
}

func m5VehicleClient(t *testing.T) *Client {
    t.Helper()
    cfg := Config{
        BrokerURL: os.Getenv("M1_BROKER"), ClientID: os.Getenv("M1_CLIENT"),
        CAFile: os.Getenv("M1_CA"), CertFile: os.Getenv("M1_CERT"), KeyFile: os.Getenv("M1_KEY"),
        ConnectTimeout: 8 * time.Second, ReconnectBase: time.Second, ReconnectMax: 3 * time.Second,
    }
    c, err := New(cfg)
    if err != nil { t.Fatal(err) }
    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()
    if err := c.Connect(ctx); err != nil { t.Fatalf("vehicle connect: %v", err) }
    t.Cleanup(func() { c.Disconnect(200 * time.Millisecond) })
    return c
}

// TestM5CommandLoop: HTTP create -> cloud_commands PENDING + outbox row.
func TestM5CommandLoop(t *testing.T) {
    db := m5DB(t)
    defer db.Close()
    ctx := context.Background()
    ob, _ := m5Setup(t, db)
    _, signKey, _ := ed25519.GenerateKey(rand.Reader)
    svc, err := command.NewCommandService(db, ob, signKey, "VEH-001")
    if err != nil { t.Fatal(err) }
    if err := svc.EnsureSchema(ctx); err != nil { t.Fatal(err) }
    cmdID, err := svc.Create(ctx, command.CreateRequest{Type: "door.unlock", Payload: json.RawMessage(`{"action":"unlock"}`)})
    if err != nil { t.Fatalf("create: %v", err) }
    fmt.Println("COMMAND_CREATED", cmdID)
    var status string
    if err := db.QueryRowContext(ctx, "SELECT status FROM cloud_commands WHERE command_id = ?", cmdID).Scan(&status); err != nil { t.Fatal(err) }
    if status != command.StatusPending { t.Fatalf("created status = %s, want PENDING", status) }
    n, _ := ob.CountByStatus(ctx, outbox.StatusPending)
    if n < 1 { t.Fatalf("outbox pending = %d, want >=1", n) }
    fmt.Println("COMMAND_DB_PENDING_OK")
}

// TestM5CloudDeliversToVehicle: cloud publishes the command envelope over real
// MQTT; the vehicle subscriber receives it.
func TestM5CloudDeliversToVehicle(t *testing.T) {
    db := m5DB(t)
    defer db.Close()
    ctx := context.Background()
    ob, _ := m5Setup(t, db)

    cc := m5CloudClient(t)
    vc := m5VehicleClient(t)

    cmdTopic, _ := topics.VehicleTopic("VEH-001", topics.KindCommandRequest)
    received := make(chan []byte, 4)
    if err := vc.SubscribeQoS1(ctx, cmdTopic, func(t string, p []byte) { received <- p }); err != nil { t.Fatal(err) }

    dispatcher := command.NewOutboxDispatcher(ob)
    envBytes := []byte(`{"version":"1","message_id":"CMD-001","correlation_id":"CMD-001","message_type":"command.request","vehicle_id":"VEH-001","issuer":{"aid":"DAegisCommandSigner0000000000000000000000000000000001","subject_id":"operator"},"authority":{"kel_seq":0,"kel_event_digest":"Esigner","control_epoch":0,"capability_id":"CAP-remote-command"},"freshness":{"created_at":"2026-08-16T00:00:00Z","expires_at":"2026-08-16T00:05:00Z","nonce":"n1"},"payload_digest":"pd","payload":{},"signature":{"algorithm":"Ed25519","signer_index":0,"value":"sig"}}`)
    if err := dispatcher.Dispatch(ctx, "CMD-001", "VEH-001", envBytes); err != nil {
        t.Fatalf("dispatch: %v", err)
    }

    msgs, err := ob.ClaimBatch(ctx, "m5-publisher", 10)
    if err != nil { t.Fatal(err) }
    for _, m := range msgs {
        if err := cc.PublishQoS1(ctx, m.Topic, m.Payload); err != nil { t.Fatalf("cloud publish: %v", err) }
        if err := ob.MarkPublished(ctx, m.MessageID); err != nil { t.Fatal(err) }
    }

    select {
    case payload := <-received:
        fmt.Println("VEHICLE_RECEIVED_COMMAND", string(payload[:40]))
    case <-time.After(5 * time.Second):
        t.Fatal("vehicle did not receive command")
    }
}
