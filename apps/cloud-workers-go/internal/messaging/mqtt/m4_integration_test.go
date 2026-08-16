//go:build m4integration

// M4 telemetry+presence real-environment tests (TASK-053).
// Requires: real Mosquitto (TLS 8883), real MySQL (33308). The script seeds a
// real KERI durable store with an icp event via the exported keri API.
package mqtt

import (
    "context"
    "crypto/ed25519"
    "crypto/rand"
    "database/sql"
    "encoding/json"
    "fmt"
    "testing"
    "time"

    _ "github.com/go-sql-driver/mysql"

    "aegisdrive/cloud-workers-go/internal/authority"
    "aegisdrive/cloud-workers-go/internal/keri"
    "aegisdrive/cloud-workers-go/internal/messaging/envelope"
    "aegisdrive/cloud-workers-go/internal/messaging/inbox"
    "aegisdrive/cloud-workers-go/internal/messaging/presence"
    "aegisdrive/cloud-workers-go/internal/messaging/telemetry"
)

const m4TestDSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"

const m4AID = "DAegisM4AID000000000000000000000000000000000000000001"

func m4KeyQB64(pub ed25519.PublicKey) string {
    const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
    var out []byte
    for i := 0; i < len(pub); i += 3 {
        var n uint32
        rem := len(pub) - i
        switch {
        case rem >= 3:
            n = uint32(pub[i])<<16 | uint32(pub[i+1])<<8 | uint32(pub[i+2])
            out = append(out, chars[n>>18&63], chars[n>>12&63], chars[n>>6&63], chars[n&63])
        case rem == 2:
            n = uint32(pub[i])<<16 | uint32(pub[i+1])<<8
            out = append(out, chars[n>>18&63], chars[n>>12&63], chars[n>>6&63])
        case rem == 1:
            n = uint32(pub[i]) << 16
            out = append(out, chars[n>>18&63], chars[n>>12&63])
        }
    }
    return "D" + string(out)
}

func m4SeedKERI(t *testing.T, db *sql.DB, pub ed25519.PublicKey) *keri.DurableKELStore {
    t.Helper()
    if _, err := db.Exec("DROP TABLE IF EXISTS kel_events, kel_slot_versions, kel_first_seen, kel_current_state, schema_metadata"); err != nil {
        t.Fatal(err)
    }
    store, err := keri.NewDurableKELStore(db)
    if err != nil { t.Fatal(err) }
    k := m4KeyQB64(pub)
    ev := map[string]interface{}{
        "v": "KERI10JSON0000fd_", "t": "icp",
        "d": "E" + string(make([]byte, 43)), "i": m4AID, "s": "0", "kt": "1",
        "k": []interface{}{k}, "nt": "1", "n": []interface{}{},
        "bt": "0", "b": []interface{}{}, "c": []interface{}{}, "a": []interface{}{},
    }
    d, err := keri.SAIDCompute(ev)
    if err != nil { t.Fatalf("SAIDCompute: %v", err) }
    ev["d"] = d
    raw, err := json.Marshal(ev)
    if err != nil { t.Fatal(err) }
    parsed, err := keri.ParseEvent(raw)
    if err != nil { t.Fatalf("ParseEvent: %v", err) }
    if _, err := store.ApplyInception(context.Background(), parsed, []int{0}); err != nil {
        t.Fatalf("ApplyInception: %v", err)
    }
    return store
}

func m4Env(t *testing.T, priv ed25519.PrivateKey, vehicleID, msgID string) *envelope.SignedEnvelopeV1 {
    t.Helper()
    now := time.Now().UTC()
    env := &envelope.SignedEnvelopeV1{
        Version: envelope.Version,
        MessageID: msgID, CorrelationID: "TELE-" + msgID,
        MessageType: "vehicle.telemetry", VehicleID: vehicleID,
        Issuer: envelope.Issuer{AID: m4AID, SubjectID: "sub-" + vehicleID},
        Authority: envelope.Authority{KELSequence: 0, KELEventDigest: "Eicp", ControlEpoch: 0, CapabilityID: "CAP-telemetry"},
        Freshness: envelope.Freshness{CreatedAt: now.Format(time.RFC3339), ExpiresAt: now.Add(86400 * time.Second).Format(time.RFC3339), Nonce: "n-" + msgID},
        Payload: json.RawMessage(`{"speed":42,"lat":31.2,"lon":121.4}`),
    }
    if _, err := envelope.Sign(env, priv, 0); err != nil { t.Fatal(err) }
    return env
}

func TestM4PresenceStateFlow(t *testing.T) {
    db := m4DB(t)
    defer db.Close()
    ctx := context.Background()
    if _, err := db.Exec("DROP TABLE IF EXISTS vehicle_presence"); err != nil { t.Fatal(err) }
    pstore, err := presence.NewStore(db)
    if err != nil { t.Fatal(err) }
    pub, _, _ := ed25519.GenerateKey(rand.Reader)
    _ = m4SeedKERI(t, db, pub)

    if err := pstore.Set(ctx, presence.Record{VehicleID: "VEH-001", State: presence.StateAuthenticated, MQTTClientID: "vehicle_VEH-001", KERIAID: m4AID}); err != nil { t.Fatal(err) }
    rec, err := pstore.Get(ctx, "VEH-001")
    if err != nil || rec.State != presence.StateAuthenticated { t.Fatalf("after auth: %v %v", rec.State, err) }
    if err := pstore.Set(ctx, presence.Record{VehicleID: "VEH-001", State: presence.StateAuthorized, MQTTClientID: "vehicle_VEH-001", KERIAID: m4AID}); err != nil { t.Fatal(err) }
    rec, _ = pstore.Get(ctx, "VEH-001")
    if rec.State != presence.StateAuthorized { t.Fatalf("after authz: %v", rec.State) }
    if err := pstore.Set(ctx, presence.Record{VehicleID: "VEH-001", State: presence.StateOffline, MQTTClientID: "vehicle_VEH-001", KERIAID: m4AID}); err != nil { t.Fatal(err) }
    rec, _ = pstore.Get(ctx, "VEH-001")
    if rec.State != presence.StateOffline { t.Fatalf("after offline: %v", rec.State) }
    fmt.Println("PRESENCE_FLOW_OK")
}

func TestM4TelemetryFastPathIngest(t *testing.T) {
    db := m4DB(t)
    defer db.Close()
    ctx := context.Background()
    for _, q := range []string{
        "DROP TABLE IF EXISTS message_inbox, telemetry_summaries, vehicle_gateway_bindings, gateways",
        "CREATE TABLE IF NOT EXISTS gateways (gateway_id VARCHAR(64) PRIMARY KEY, status VARCHAR(16) NOT NULL DEFAULT 'ACTIVE', last_seen_at DATETIME NULL)",
        "CREATE TABLE IF NOT EXISTS telemetry_summaries (id BIGINT AUTO_INCREMENT PRIMARY KEY, vehicle_id VARCHAR(64) NOT NULL, summary_date VARCHAR(16) NOT NULL, message_count INT NOT NULL DEFAULT 0, updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, UNIQUE KEY uk_ts_vehicle_day (vehicle_id, summary_date))",
        "CREATE TABLE IF NOT EXISTS vehicle_gateway_bindings (binding_id BIGINT AUTO_INCREMENT PRIMARY KEY, vehicle_id VARCHAR(64) NOT NULL, gateway_id VARCHAR(64) NOT NULL, status VARCHAR(16) NOT NULL DEFAULT 'ACTIVE', UNIQUE KEY uk_vgb (vehicle_id, gateway_id))",
        "INSERT INTO gateways (gateway_id) VALUES ('GW-001')",
        "INSERT INTO vehicle_gateway_bindings (vehicle_id, gateway_id) VALUES ('VEH-001', 'GW-001')",
    } {
        if _, err := db.Exec(q); err != nil { t.Fatal(err) }
    }

    ib, err := inbox.New(db)
    if err != nil { t.Fatal(err) }
    pub, priv, _ := ed25519.GenerateKey(rand.Reader)
    _ = m4SeedKERI(t, db, pub)

    keriProv := authority.NewKERIStoreProvider(m4StoreReopen(t, db))
    providers := authority.Providers{
        KERI:       keriProv,
        Governance: &m4Gov{state: "ACTIVE", epoch: 0},
        Binding:    &m4Bind{bound: true},
        Capability: &m4Cap{valid: true, scoped: true},
        Projection: &m4Proj{state: "FINALIZED"},
        ReplayCheck: func(_ context.Context, _ string) (bool, error) { return true, nil },
    }
    engine := authority.NewEngine(providers, nil)
    ing, err := telemetry.NewIngestor(db, ib, engine)
    if err != nil { t.Fatal(err) }

    env := m4Env(t, priv, "VEH-001", "01J-m4-tel-1")
    ingested, code, err := ing.Ingest(ctx, env, "aegisdrive/v1/vehicles/VEH-001/telemetry")
    if err != nil { t.Fatalf("ingest: %v", err) }
    if !ingested || code != authority.CodeAuthorized { t.Fatalf("valid telemetry: ingested=%v code=%s", ingested, code) }
    ingested, _, err = ing.Ingest(ctx, env, "aegisdrive/v1/vehicles/VEH-001/telemetry")
    if err != nil { t.Fatalf("dedup ingest: %v", err) }
    if ingested { t.Fatal("duplicate message_id must not re-ingest") }

    _, privWrong, _ := ed25519.GenerateKey(rand.Reader)
    forged := m4Env(t, privWrong, "VEH-001", "01J-m4-tel-2")
    ingested, code, err = ing.Ingest(ctx, forged, "aegisdrive/v1/vehicles/VEH-001/telemetry")
    if err != nil { t.Fatalf("forged ingest: %v", err) }
    if ingested || code != authority.CodeDenyKERIInvalid { t.Fatalf("forged: ingested=%v code=%s", ingested, code) }
    fmt.Println("TELEMETRY_FASTPATH_OK")
}

func m4DB(t *testing.T) *sql.DB {
    t.Helper()
    db, err := sql.Open("mysql", m4TestDSN)
    if err != nil { t.Fatalf("open: %v", err) }
    if err := db.Ping(); err != nil { t.Fatalf("mysql unreachable: %v", err) }
    return db
}

func m4StoreReopen(t *testing.T, db *sql.DB) *keri.DurableKELStore {
    t.Helper()
    s, err := keri.NewDurableKELStore(db)
    if err != nil { t.Fatal(err) }
    return s
}