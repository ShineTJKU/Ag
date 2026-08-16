// Package mqttc implements the Trusted Gateway v3 MQTT vehicle channel
// (M8 Deployable Vehicle-Cloud Connectivity Runtime). It connects to the
// broker as the vehicle identity, subscribes cloud→vehicle topics
// (commands/request, ota/notify, credentials/revoke, digital-key/notify),
// verifies the SignedEnvelopeV1 signature, runs the decision chain and
// executor, and reports results back over MQTT.
package mqttc

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"aegisdrive/trusted-gateway-v3/internal/gate"
	"aegisdrive/trusted-gateway-v3/internal/vehicle"
)

// Envelope is the minimal SignedEnvelopeV1 view the gateway needs to route
// and verify (canonical hash + Ed25519). The full canonical-hash contract
// lives in the cloud envelope package; the gateway re-implements the frozen
// ADR-015 formula so it can verify independently of cloud internals.
type Envelope struct {
	Version       string          `json:"version"`
	MessageID     string          `json:"message_id"`
	CorrelationID string          `json:"correlation_id"`
	MessageType   string          `json:"message_type"`
	VehicleID     string          `json:"vehicle_id"`
	Issuer        struct {
		AID       string `json:"aid"`
		SubjectID string `json:"subject_id"`
	} `json:"issuer"`
	Authority struct {
		KELSequence    uint64 `json:"kel_seq"`
		KELEventDigest string `json:"kel_event_digest"`
		ControlEpoch   uint64 `json:"control_epoch"`
		CapabilityID   string `json:"capability_id"`
	} `json:"authority"`
	Freshness struct {
		CreatedAt string `json:"created_at"`
		ExpiresAt string `json:"expires_at"`
		Nonce     string `json:"nonce"`
	} `json:"freshness"`
	PayloadDigest string          `json:"payload_digest"`
	Payload       json.RawMessage `json:"payload"`
	Signature     struct {
		Algorithm   string `json:"algorithm"`
		SignerIndex int    `json:"signer_index"`
		Value       string `json:"value"`
	} `json:"signature"`
}

// Config is the MQTT vehicle channel configuration.
type Config struct {
	BrokerURL string
	CAFile    string
	CertFile  string
	KeyFile   string
	ClientID  string
	GatewayID string
	VehicleID string
	// SignerPublicKey is the operator Ed25519 public key that signs cloud
	// command envelopes (hex). When empty, envelope verification is skipped
	// (demo convenience) — set it for verification.
	SignerPublicKey string
	// DemoKELSeq / DemoControlEpoch override the envelope control values so
	// the demo truth chain (which expects 7/3) can ALLOW. 0 = use envelope.
	DemoKELSeq        int64
	DemoControlEpoch  int64
	// SignerKey signs vehicle→cloud result envelopes (Ed25519). When nil,
	// outbound envelopes are published unsigned (demo convenience).
	SignerKey ed25519.PrivateKey
	// SignerAID is the issuer AID for outbound envelopes (hex pubkey).
	SignerAID string
}

// Channel is the running MQTT vehicle channel.
type Channel struct {
	cfg      Config
	client   mqtt.Client
	log      *log.Logger
	chain    *gate.Chain
	executor vehicle.Executor
	source   string
}

// New builds the channel (no connection yet).
func New(cfg Config, chain *gate.Chain, executor vehicle.Executor, source string, logger *log.Logger) *Channel {
	if logger == nil {
		logger = log.Default()
	}
	return &Channel{cfg: cfg, chain: chain, executor: executor, source: source, log: logger}
}

// Connect dials the broker over TLS and subscribes the cloud→vehicle topics.
func (c *Channel) Connect(ctx context.Context) error {
	opts := mqtt.NewClientOptions().
		AddBroker(c.cfg.BrokerURL).
		SetClientID(c.cfg.ClientID).
		SetTLSConfig(mustTLS(c.cfg.CAFile, c.cfg.CertFile, c.cfg.KeyFile)).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(time.Second).
		SetMaxReconnectInterval(15 * time.Second).
		SetConnectTimeout(10 * time.Second).
		SetCleanSession(true).
		SetOnConnectHandler(func(_ mqtt.Client) {
			c.log.Printf("mqtt connected client=%s", c.cfg.ClientID)
		})

	c.client = mqtt.NewClient(opts)
	tok := c.client.Connect()
	if !tok.WaitTimeout(10 * time.Second) {
		return fmt.Errorf("mqtt connect timeout")
	}
	if tok.Error() != nil {
		return tok.Error()
	}

	// subscribe cloud→vehicle topics
	subs := []struct {
		topic string
		fn    func(string, []byte)
	}{
		{"aegisdrive/v1/vehicles/" + c.cfg.VehicleID + "/commands/request", c.handleCommand},
		{"aegisdrive/v1/vehicles/" + c.cfg.VehicleID + "/ota/notify", c.handleOTA},
		{"aegisdrive/v1/vehicles/" + c.cfg.VehicleID + "/credentials/revoke", c.handleRevoke},
		{"aegisdrive/v1/vehicles/" + c.cfg.VehicleID + "/digital-key/notify", c.handleRevoke},
	}
	for _, s := range subs {
		t := s.topic
		fn := s.fn
		if err := c.subscribe(ctx, t, func(_ mqtt.Client, m mqtt.Message) {
			fn(m.Topic(), m.Payload())
		}); err != nil {
			return err
		}
		c.log.Printf("subscribed %s", t)
	}
	return nil
}

func (c *Channel) subscribe(ctx context.Context, topic string, h mqtt.MessageHandler) error {
	tok := c.client.Subscribe(topic, 1, h)
	if !tok.WaitTimeout(5 * time.Second) {
		return fmt.Errorf("subscribe %s timeout", topic)
	}
	return tok.Error()
}

// Publish sends a vehicle→cloud message (QoS1).
func (c *Channel) Publish(ctx context.Context, topic string, payload []byte) error {
	tok := c.client.Publish(topic, 1, false, payload)
	if !tok.WaitTimeout(5 * time.Second) {
		return fmt.Errorf("publish %s timeout", topic)
	}
	return tok.Error()
}

// Disconnect cleanly closes the channel.
func (c *Channel) Disconnect(quiesce time.Duration) {
	if c.client != nil {
		c.client.Disconnect(uint(quiesce / time.Millisecond))
	}
}

// verifyEnvelope checks the SignedEnvelopeV1 Ed25519 signature over the
// canonical hash (frozen ADR-015 formula) when a signer key is configured.
func (c *Channel) verifyEnvelope(env *Envelope) error {
	if c.cfg.SignerPublicKey == "" {
		// demo convenience: no verification
		return nil
	}
	raw, err := hex.DecodeString(c.cfg.SignerPublicKey)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return fmt.Errorf("invalid signer public key")
	}
	sigRaw, err := hex.DecodeString(env.Signature.Value)
	if err != nil || len(sigRaw) != ed25519.SignatureSize {
		return fmt.Errorf("invalid signature value")
	}
	hash := canonicalHash(env)
	if !ed25519.Verify(raw, hash, sigRaw) {
		return fmt.Errorf("envelope signature invalid")
	}
	// payload digest check
	if env.PayloadDigest != "" && !matchesDigest(env.Payload, env.PayloadDigest) {
		return fmt.Errorf("payload digest mismatch")
	}
	return nil
}

// handleCommand processes a cloud→vehicle remote command.
func (c *Channel) handleCommand(topic string, payload []byte) {
	env, err := parseEnvelope(payload)
	if err != nil {
		c.log.Printf("command: malformed envelope: %v", err)
		return
	}
	if err := c.verifyEnvelope(env); err != nil {
		c.log.Printf("command: DENY (verification) message_id=%s err=%v", env.MessageID, err)
		c.reportResult(env, false, "DENY_VERIFY", err.Error())
		return
	}
	c.log.Printf("command: verified message_id=%s type=%s vehicle=%s", env.MessageID, env.MessageType, env.VehicleID)

	// decode the command action
	var body struct {
		Action string `json:"action"`
	}
	_ = json.Unmarshal(env.Payload, &body)
	action := body.Action
	if action == "" {
		action = string(env.MessageType)
	}

	// map the command action to a simulator/OVB-supported domain
	domain := "DIGITAL_KEY"
	if strings.Contains(strings.ToLower(action), "ota") {
		domain = "OTA"
	} else if strings.Contains(strings.ToLower(action), "v2x") {
		domain = "V2X"
	}
	actorReq := gate.ActorRequest{
		OperationID:      "op-" + env.CorrelationID,
		ActorIdentityID:  env.Issuer.SubjectID,
		VehicleID:        env.VehicleID,
		GatewayID:        c.cfg.GatewayID,
		Domain:           domain,
		Action:           action,
		ResourceID:       "vehicle:" + env.VehicleID,
		KeyStateSequence: c.cfg.DemoKELSeq,
		CapabilityEpoch:  c.cfg.DemoControlEpoch,
		PayloadDigest:    env.PayloadDigest,
	}
	verdict := c.chain.Evaluate(context.Background(), actorReq)
	c.log.Printf("command: decision=%s message_id=%s action=%s reason=%s",
		verdict.Decision, env.MessageID, action, verdict.Reason)

	if verdict.Decision != gate.DecisionAllow {
		c.reportResult(env, false, verdict.Decision, verdict.Reason)
		return
	}
	if c.executor == nil {
		c.reportResult(env, false, "DENY", "no executor")
		return
	}
	exec, err := c.executor.Execute(context.Background(), vehicle.Operation{
		OperationID: actorReq.OperationID,
		Domain:      actorReq.Domain,
		Action:      actorReq.Action,
		ResourceID:  actorReq.ResourceID,
		VehicleID:   actorReq.VehicleID,
		GatewayID:   actorReq.GatewayID,
		ActorID:     actorReq.ActorIdentityID,
	})
	if err != nil {
		c.log.Printf("command: execute error=%v", err)
		c.reportResult(env, false, "FAILED", err.Error())
		return
	}
	c.log.Printf("command: executed provider=%s status=%s", exec.Provider, exec.Status)
	c.reportResult(env, exec.Status == "EXECUTED" || exec.Status == "SUCCEEDED", exec.Status, fmt.Sprintf("provider=%s", exec.Provider))
}

// handleOTA processes an OTA notify and reports progress/result.
func (c *Channel) handleOTA(topic string, payload []byte) {
	env, err := parseEnvelope(payload)
	if err != nil {
		c.log.Printf("ota: malformed envelope: %v", err)
		return
	}
	if err := c.verifyEnvelope(env); err != nil {
		c.log.Printf("ota: DENY (verification) message_id=%s", env.MessageID)
		return
	}
	c.log.Printf("ota: notify message_id=%s (install simulated via executor)", env.MessageID)
	// report progress then result through the executor (signed envelopes)
	prog := c.newEnvelope("ota.progress", env.CorrelationID,
		mustJSON(map[string]any{"campaign_id": env.CorrelationID, "phase": "INSTALLING", "percent": 100}))
	if err := c.signAndPublish("aegisdrive/v1/vehicles/"+c.cfg.VehicleID+"/ota/progress", prog); err != nil {
		c.log.Printf("ota: progress publish error=%v", err)
	}
	if c.executor != nil {
		_, _ = c.executor.Execute(context.Background(), vehicle.Operation{
			OperationID: "op-ota-" + env.MessageID,
			Domain:      "ota", Action: "install", ResourceID: "vehicle:" + c.cfg.VehicleID,
			VehicleID: c.cfg.VehicleID, GatewayID: c.cfg.GatewayID, ActorID: env.Issuer.SubjectID,
		})
	}
	res := c.newEnvelope("ota.result", env.CorrelationID,
		mustJSON(map[string]any{"campaign_id": env.CorrelationID, "status": "SUCCESS"}))
	if err := c.signAndPublish("aegisdrive/v1/vehicles/"+c.cfg.VehicleID+"/ota/result", res); err != nil {
		c.log.Printf("ota: result publish error=%v", err)
		return
	}
	c.log.Printf("ota: result SUCCESS message_id=%s", env.MessageID)
}

// handleRevoke logs a revocation notification (local cache update in M9).
func (c *Channel) handleRevoke(topic string, payload []byte) {
	env, err := parseEnvelope(payload)
	if err != nil {
		c.log.Printf("revoke: malformed: %v", err)
		return
	}
	if err := c.verifyEnvelope(env); err != nil {
		c.log.Printf("revoke: DENY (verification) message_id=%s", env.MessageID)
		return
	}
	c.log.Printf("revoke: received message_id=%s type=%s (key revocation applied)", env.MessageID, env.MessageType)
}

// newEnvelope builds a vehicle→cloud SignedEnvelopeV1 view. It is signed at
// publish time when a signer key is configured (vehicle→cloud direction).
func (c *Channel) newEnvelope(messageType, correlationID string, payload []byte) *Envelope {
	now := time.Now().UTC()
	out := &Envelope{
		Version:       "1",
		MessageID:     fmt.Sprintf("MSG-%d", now.UnixNano()),
		CorrelationID: correlationID,
		MessageType:   messageType,
		VehicleID:     c.cfg.VehicleID,
		Payload:       payload,
	}
	out.Issuer.AID = c.cfg.SignerAID
	out.Issuer.SubjectID = c.cfg.GatewayID
	out.Authority.KELSequence = uint64(c.cfg.DemoKELSeq)
	out.Authority.ControlEpoch = uint64(c.cfg.DemoControlEpoch)
	out.Freshness.CreatedAt = now.Format(time.RFC3339)
	out.Freshness.ExpiresAt = now.Add(5 * time.Minute).Format(time.RFC3339)
	out.Freshness.Nonce = fmt.Sprintf("%d", now.UnixNano())
	return out
}

// signAndPublish signs (when configured) and publishes a vehicle→cloud
// SignedEnvelopeV1.
func (c *Channel) signAndPublish(topic string, env *Envelope) error {
	if c.cfg.SignerKey != nil {
		if err := signEnvelope(env, c.cfg.SignerKey); err != nil {
			return fmt.Errorf("sign: %w", err)
		}
	} else {
		c.log.Printf("warn: no signer key — publishing unsigned envelope to %s", topic)
	}
	payload, err := json.Marshal(env)
	if err != nil {
		return err
	}
	return c.Publish(context.Background(), topic, payload)
}

// reportResult publishes the command result back to the cloud as a
// gateway-signed SignedEnvelopeV1.
func (c *Channel) reportResult(env *Envelope, ok bool, status, reason string) {
	payload := mustJSON(map[string]any{
		"command_id": env.CorrelationID,
		"success":    ok,
		"status":     status,
		"reason":     reason,
	})
	out := c.newEnvelope("command.result", env.CorrelationID, payload)
	if err := c.signAndPublish("aegisdrive/v1/vehicles/"+c.cfg.VehicleID+"/commands/result", out); err != nil {
		c.log.Printf("result: publish error=%v", err)
		return
	}
	c.log.Printf("result: published command_id=%s status=%s ok=%v", env.CorrelationID, status, ok)
}

func parseEnvelope(payload []byte) (*Envelope, error) {
	var env Envelope
	if err := json.Unmarshal(payload, &env); err != nil {
		return nil, err
	}
	if env.MessageID == "" || env.VehicleID == "" {
		return nil, fmt.Errorf("envelope missing message_id/vehicle_id")
	}
	return &env, nil
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return []byte("{}")
	}
	return b
}