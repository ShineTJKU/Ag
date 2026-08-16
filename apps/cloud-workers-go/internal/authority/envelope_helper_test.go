package authority

import (
    "crypto/ed25519"
    "crypto/rand"
    "encoding/json"
    "time"

    "aegisdrive/cloud-workers-go/internal/messaging/envelope"
)

// newTestEnvelope builds a signed envelope and returns the private key so the
// test can install its public key into the fake KERI provider at kel_seq 18
// (the engine must resolve the same key to verify).
func newTestEnvelope() (*envelope.SignedEnvelopeV1, ed25519.PrivateKey) {
    pub, priv, _ := ed25519.GenerateKey(rand.Reader)
    _ = pub
    now := time.Now().UTC()
    env := &envelope.SignedEnvelopeV1{
        Version: envelope.Version,
        MessageID: "01J-msg-001", CorrelationID: "CMD-001",
        MessageType: "command.request", VehicleID: "VEH-001",
        Issuer: envelope.Issuer{AID: "DAegisDriveTestAID0001", SubjectID: "sub-VEH-001"},
        Authority: envelope.Authority{KELSequence: 18, KELEventDigest: "Eabc123", ControlEpoch: 42, CapabilityID: "CAP-remote-command"},
        Freshness: envelope.Freshness{CreatedAt: now.Format(time.RFC3339), ExpiresAt: now.Add(300 * time.Second).Format(time.RFC3339), Nonce: "n1"},
        Payload: json.RawMessage(`{"action":"door.unlock"}`),
    }
    if _, err := envelope.Sign(env, priv, 0); err != nil {
        panic(err)
    }
    return env, priv
}
