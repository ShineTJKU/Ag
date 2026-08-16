// Package envelope implements SignedEnvelopeV1 — the frozen vehicle-cloud
// message envelope (ADR-015, CR-16, TASK-051 M2).
//
// Canonical hash V1 (frozen, ADR-015 §2): SHA-256 over the length-prefixed
// concatenation of 14 fields in fixed order. Signing NEVER covers the
// signature field or raw JSON — only the canonical hash.
package envelope

import (
    "bytes"
    "crypto/ed25519"
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "errors"
    "fmt"
    "strings"
    "time"
)

// Version is the frozen envelope version.
const Version = "1"

// AuthorityMode is the authority evaluation mode (ADR-015 §3).
type AuthorityMode string

const (
    ModeCurrent    AuthorityMode = "CURRENT"
    ModeHistorical AuthorityMode = "HISTORICAL"
)

// Direction of a message flow (ADR-016 §2).
type Direction string

const (
    DirVehicleToCloud Direction = "vehicle_to_cloud"
    DirCloudToVehicle Direction = "cloud_to_vehicle"
)

// Issuer identifies the signing party.
type Issuer struct {
    AID       string `json:"aid"`
    SubjectID string `json:"subject_id"`
}

// Authority is the signing-time KERI/Besu authority snapshot.
type Authority struct {
    KELSequence    uint64 `json:"kel_seq"`
    KELEventDigest string `json:"kel_event_digest"`
    ControlEpoch   uint64 `json:"control_epoch"`
    CapabilityID   string `json:"capability_id"`
}

// Freshness carries the TTL window and anti-replay nonce.
type Freshness struct {
    CreatedAt string `json:"created_at"`
    ExpiresAt string `json:"expires_at"`
    Nonce     string `json:"nonce"`
}

// Signature is the Ed25519 signature over the canonical hash.
type Signature struct {
    Algorithm   string `json:"algorithm"`
    SignerIndex int    `json:"signer_index"`
    Value       string `json:"value"`
}

// SignedEnvelopeV1 is the frozen envelope (ADR-015 §1).
type SignedEnvelopeV1 struct {
    Version       string    `json:"version"`
    MessageID     string    `json:"message_id"`
    CorrelationID string    `json:"correlation_id"`
    MessageType   string    `json:"message_type"`
    VehicleID     string    `json:"vehicle_id"`
    Issuer        Issuer    `json:"issuer"`
    Authority     Authority `json:"authority"`
    Freshness     Freshness `json:"freshness"`
    PayloadDigest string    `json:"payload_digest"`
    Payload       json.RawMessage `json:"payload"`
    Signature     Signature `json:"signature"`
}

// canonicalFields returns the 14 canonical-hash field strings in frozen
// order (ADR-015 §2).
func canonicalFields(e *SignedEnvelopeV1) []string {
    return []string{
        e.Version,
        e.MessageID,
        e.CorrelationID,
        e.MessageType,
        e.VehicleID,
        e.Issuer.AID,
        fmt.Sprintf("%d", e.Authority.KELSequence),
        e.Authority.KELEventDigest,
        fmt.Sprintf("%d", e.Authority.ControlEpoch),
        e.Authority.CapabilityID,
        e.Freshness.CreatedAt,
        e.Freshness.ExpiresAt,
        e.Freshness.Nonce,
        e.PayloadDigest,
    }
}

// CanonicalHashV1 computes the frozen canonical hash (SHA-256 over
// length-prefixed UTF-8 fields in fixed order).
func CanonicalHashV1(e *SignedEnvelopeV1) ([]byte, error) {
    if err := validateFields(e); err != nil {
        return nil, err
    }
    h := sha256.New()
    for _, f := range canonicalFields(e) {
        // length prefix (8 bytes big-endian) + field bytes: unambiguous
        // concatenation — field boundaries cannot be confused.
        var lb [8]byte
        b := []byte(f)
        n := uint64(len(b))
        for i := 0; i < 8; i++ {
            lb[7-i] = byte(n >> (8 * i))
        }
        h.Write(lb[:])
        h.Write(b)
    }
    return h.Sum(nil), nil
}

// CanonicalHashHex returns the hex-encoded canonical hash.
func CanonicalHashHex(e *SignedEnvelopeV1) (string, error) {
    b, err := CanonicalHashV1(e)
    if err != nil {
        return "", err
    }
    return hex.EncodeToString(b), nil
}

// validateFields rejects envelopes with empty required fields — signing or
// verifying a malformed envelope fails closed.
func validateFields(e *SignedEnvelopeV1) error {
    if e.Version != Version {
        return fmt.Errorf("envelope: unsupported version %q", e.Version)
    }
    if e.MessageID == "" || e.MessageType == "" || e.VehicleID == "" {
        return errors.New("envelope: message_id/message_type/vehicle_id required")
    }
    if e.Issuer.AID == "" {
        return errors.New("envelope: issuer.aid required")
    }
    if e.Freshness.CreatedAt == "" || e.Freshness.ExpiresAt == "" {
        return errors.New("envelope: freshness.created_at/expires_at required")
    }
    if len(e.Payload) == 0 {
        return errors.New("envelope: payload required")
    }
    return nil
}

// HashPayload computes the payload digest (SHA-256 hex) — the value that
// must appear in PayloadDigest.
func HashPayload(payload []byte) string {
    h := sha256.Sum256(payload)
    return hex.EncodeToString(h[:])
}

// Sign signs the envelope with the KERI control key (Ed25519) and fills
// e.Signature. It returns the raw 64-byte signature.
func Sign(e *SignedEnvelopeV1, key ed25519.PrivateKey, signerIndex int) ([]byte, error) {
    if len(key) != ed25519.PrivateKeySize {
        return nil, errors.New("envelope: invalid ed25519 private key")
    }
    // Canonicalize the payload bytes BEFORE hashing: json.Marshal compacts a
    // RawMessage on encode, so the digest must cover exactly the bytes that
    // will be transmitted. Without this, whitespace/newline-formatted
    // payloads produce a digest that never matches on the receiver.
    if len(e.Payload) > 0 {
        var buf bytes.Buffer
        if err := json.Compact(&buf, e.Payload); err == nil {
            e.Payload = buf.Bytes()
        }
    }
    if e.PayloadDigest == "" {
        e.PayloadDigest = HashPayload(e.Payload)
    }
    h, err := CanonicalHashV1(e)
    if err != nil {
        return nil, err
    }
    sig := ed25519.Sign(key, h)
    e.Signature = Signature{
        Algorithm:   "Ed25519",
        SignerIndex: signerIndex,
        Value:       hex.EncodeToString(sig),
    }
    return sig, nil
}

// Verify checks the Ed25519 signature over the canonical hash AND the
// payload digest. It does NOT evaluate authority (KEL/epoch/capability) —
// that is the Authority Engine's job (ADR-017).
func Verify(e *SignedEnvelopeV1, pub ed25519.PublicKey) error {
    if len(pub) != ed25519.PublicKeySize {
        return errors.New("envelope: invalid ed25519 public key")
    }
    if e.Signature.Value == "" {
        return errors.New("envelope: missing signature")
    }
    // payload digest must match (tamper detection)
    if e.PayloadDigest != HashPayload(e.Payload) {
        return errors.New("envelope: payload digest mismatch (tampered)")
    }
    sig, err := hex.DecodeString(e.Signature.Value)
    if err != nil || len(sig) != ed25519.SignatureSize {
        return errors.New("envelope: malformed signature value")
    }
    h, err := CanonicalHashV1(e)
    if err != nil {
        return err
    }
    if !ed25519.Verify(pub, h, sig) {
        return errors.New("envelope: signature verification failed")
    }
    return nil
}

// MarshalJSON encodes the envelope to its frozen JSON form.
func MarshalJSON(e *SignedEnvelopeV1) ([]byte, error) {
    return json.Marshal(e)
}

// UnmarshalJSON decodes and validates the frozen JSON form.
func UnmarshalJSON(data []byte) (*SignedEnvelopeV1, error) {
    var e SignedEnvelopeV1
    if err := json.Unmarshal(data, &e); err != nil {
        return nil, fmt.Errorf("envelope: %w", err)
    }
    if err := validateFields(&e); err != nil {
        return nil, err
    }
    return &e, nil
}

// ParseRFC3339 parses the frozen freshness timestamps (UTC RFC3339).
func ParseRFC3339(s string) (time.Time, error) {
    t, err := time.Parse(time.RFC3339, s)
    if err != nil {
        return time.Time{}, fmt.Errorf("envelope: invalid timestamp %q: %w", s, err)
    }
    return t, nil
}

// IsExpired reports whether the envelope is outside its TTL window (now
// after ExpiresAt or before CreatedAt).
func IsExpired(e *SignedEnvelopeV1, now time.Time) (bool, error) {
    created, err := ParseRFC3339(e.Freshness.CreatedAt)
    if err != nil {
        return false, err
    }
    expires, err := ParseRFC3339(e.Freshness.ExpiresAt)
    if err != nil {
        return false, err
    }
    if now.After(expires) {
        return true, nil
    }
    if now.Before(created) {
        return true, nil // future timestamp
    }
    return false, nil
}

// MessageTypePolicy is the per-message-type authority policy (ADR-015 §3).
type MessageTypePolicy struct {
    MessageType       string
    AuthorityMode     AuthorityMode
    TTL               time.Duration
    ReplayPolicy      string // allow_once | windowed | none
    RequiredCapability string
    AllowedDirection  Direction
}

// Registry is the frozen MessageTypePolicy table (TASK-051 initial set).
var Registry = []MessageTypePolicy{
    // CURRENT — remote control / real-time commands
    {MessageType: "command.request", AuthorityMode: ModeCurrent, TTL: 300 * time.Second, ReplayPolicy: "allow_once", RequiredCapability: "remote_command", AllowedDirection: DirCloudToVehicle},
    {MessageType: "ota.install.notify", AuthorityMode: ModeCurrent, TTL: 300 * time.Second, ReplayPolicy: "allow_once", RequiredCapability: "ota_install", AllowedDirection: DirCloudToVehicle},
    {MessageType: "policy.update", AuthorityMode: ModeCurrent, TTL: 300 * time.Second, ReplayPolicy: "allow_once", RequiredCapability: "policy_update", AllowedDirection: DirCloudToVehicle},
    {MessageType: "credentials.revoke", AuthorityMode: ModeCurrent, TTL: 300 * time.Second, ReplayPolicy: "allow_once", RequiredCapability: "credential_revoke", AllowedDirection: DirCloudToVehicle},
    {MessageType: "digital-key.notify", AuthorityMode: ModeCurrent, TTL: 300 * time.Second, ReplayPolicy: "allow_once", RequiredCapability: "digital_key", AllowedDirection: DirCloudToVehicle},
    // HISTORICAL — evidence / observations / results (offline backfill allowed)
    {MessageType: "v2x.evidence", AuthorityMode: ModeHistorical, TTL: 86400 * time.Second, ReplayPolicy: "windowed", RequiredCapability: "v2x_evidence", AllowedDirection: DirVehicleToCloud},
    {MessageType: "vehicle.event.security", AuthorityMode: ModeHistorical, TTL: 86400 * time.Second, ReplayPolicy: "windowed", RequiredCapability: "security_event", AllowedDirection: DirVehicleToCloud},
    {MessageType: "vehicle.event.risk", AuthorityMode: ModeHistorical, TTL: 86400 * time.Second, ReplayPolicy: "windowed", RequiredCapability: "risk_event", AllowedDirection: DirVehicleToCloud},
    {MessageType: "ota.install.result", AuthorityMode: ModeHistorical, TTL: 86400 * time.Second, ReplayPolicy: "windowed", RequiredCapability: "ota_result", AllowedDirection: DirVehicleToCloud},
    {MessageType: "command.result", AuthorityMode: ModeHistorical, TTL: 86400 * time.Second, ReplayPolicy: "windowed", RequiredCapability: "command_result", AllowedDirection: DirVehicleToCloud},
    {MessageType: "vehicle.telemetry", AuthorityMode: ModeHistorical, TTL: 86400 * time.Second, ReplayPolicy: "windowed", RequiredCapability: "telemetry", AllowedDirection: DirVehicleToCloud},
    {MessageType: "vehicle.presence", AuthorityMode: ModeHistorical, TTL: 86400 * time.Second, ReplayPolicy: "windowed", RequiredCapability: "presence", AllowedDirection: DirVehicleToCloud},
}

// PolicyFor returns the frozen policy for a message type.
func PolicyFor(messageType string) (MessageTypePolicy, error) {
    for _, p := range Registry {
        if p.MessageType == messageType {
            return p, nil
        }
    }
    return MessageTypePolicy{}, fmt.Errorf("envelope: message_type %q not registered (register in ADR-015 registry first)", messageType)
}

// IsKnownMessageType reports whether a message type is registered.
func IsKnownMessageType(messageType string) bool {
    _, err := PolicyFor(messageType)
    return err == nil
}

// TopicMatchesDirection verifies the topic kind direction agrees with the
// message type's allowed direction (ADR-016 §3.2).
func TopicMatchesDirection(topic string, messageType string) (bool, error) {
    p, err := PolicyFor(messageType)
    if err != nil {
        return false, err
    }
    // topic direction derived from the last segment family
    lower := strings.ToLower(topic)
    switch p.AllowedDirection {
    case DirVehicleToCloud:
        // vehicle→cloud topics: telemetry/presence/events/v2x/commands/result/ota/progress/ota/result
        return !strings.Contains(lower, "/commands/request") &&
            !strings.Contains(lower, "/ota/notify") &&
            !strings.Contains(lower, "/policy/update") &&
            !strings.Contains(lower, "/credentials/revoke") &&
            !strings.Contains(lower, "/digital-key/notify"), nil
    case DirCloudToVehicle:
        return strings.Contains(lower, "/commands/request") ||
            strings.Contains(lower, "/ota/notify") ||
            strings.Contains(lower, "/policy/update") ||
            strings.Contains(lower, "/credentials/revoke") ||
            strings.Contains(lower, "/digital-key/notify"), nil
    }
    return false, fmt.Errorf("envelope: unknown direction %q", p.AllowedDirection)
}
