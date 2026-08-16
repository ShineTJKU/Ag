// Package mqtt wraps the Eclipse Paho MQTT 5 client for the AegisDrive
// vehicle-cloud message plane (ADR-014, CR-16, TASK-050 M1).
//
// Responsibilities (M1 scope):
//   - TLS client connection (ca/cert/key files, client_id identity binding)
//   - automatic reconnect with exponential backoff
//   - QoS1 publish / subscribe
//   - connection state callbacks (for presence / metrics)
//
// OUT OF SCOPE for M1 (arrive in later milestones):
//   - SignedEnvelopeV1 encode/verify (M2)
//   - Inbox/Outbox persistence (M3)
//   - business message routing (M4+)
//
// The package MUST NOT touch business tables or perform business decisions;
// it is a transport adapter only (ADR-014 R1).
package mqtt

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// State is the observable connection state of the client.
type State string

const (
	StateDisconnected  State = "disconnected"
	StateConnecting    State = "connecting"
	StateConnected     State = "connected"
	StateReconnecting  State = "reconnecting"
)

// Config is the frozen M1 client configuration.
type Config struct {
	// BrokerURL is the TLS endpoint, e.g. tls://127.0.0.1:8883.
	BrokerURL string
	// ClientID is the MQTT client identity (bound to vehicle via
	// VehicleMessagingIdentity; for cloud-side clients a service name).
	ClientID string

	// CAFile / CertFile / KeyFile are PEM paths for TLS. KeyFile MUST NOT be
	// committed; it is provided at runtime (deploy/runtime-v1/secrets/).
	CAFile   string
	CertFile string
	KeyFile  string

	// ReconnectBase is the initial reconnect delay; ReconnectMax caps the
	// exponential backoff.
	ReconnectBase time.Duration
	ReconnectMax  time.Duration

	// ConnectTimeout bounds the initial connection attempt.
	ConnectTimeout time.Duration
}

// Metrics are atomic counters exposed by the client (M1 health/metrics).
type Metrics struct {
	mu           sync.Mutex
	Connected    bool
	Reconnects   int64
	Publishes    int64
	Subscribes   int64
	LastState    State
	LastError    string
	LastStateAt  time.Time
}

func (m *Metrics) snapshot() (connected bool, reconnects, publishes, subscribes int64, lastState State, lastErr string, at time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Connected, m.Reconnects, m.Publishes, m.Subscribes, m.LastState, m.LastError, m.LastStateAt
}

// Client is a thin transport adapter over Paho.
type Client struct {
	cfg    Config
	client mqtt.Client
	metrics *Metrics
	mu     sync.Mutex
}

// TLSConfig builds the mTLS configuration from PEM files. An empty CertFile
// yields a one-way TLS client (certificate-less); when CertFile is set the
// client presents it (mutual TLS).
func TLSConfig(cfg Config) (*tls.Config, error) {
	pool := x509.NewCertPool()
	ca, err := os.ReadFile(cfg.CAFile)
	if err != nil {
		return nil, fmt.Errorf("mqtt: read CA file: %w", err)
	}
	if !pool.AppendCertsFromPEM(ca) {
		return nil, fmt.Errorf("mqtt: CA file contains no valid PEM certificates")
	}
	tc := &tls.Config{
		RootCAs:    pool,
		MinVersion: tls.VersionTLS12,
	}
	if cfg.CertFile != "" && cfg.KeyFile != "" {
		cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("mqtt: load client cert/key: %w", err)
		}
		tc.Certificates = []tls.Certificate{cert}
	}
	return tc, nil
}

// New creates the client (no connection yet). Connect() must be called.
func New(cfg Config) (*Client, error) {
	if cfg.BrokerURL == "" || cfg.ClientID == "" || cfg.CAFile == "" {
		return nil, fmt.Errorf("mqtt: broker_url, client_id and ca_file are required")
	}
	if cfg.ReconnectBase <= 0 {
		cfg.ReconnectBase = time.Second
	}
	if cfg.ReconnectMax <= 0 {
		cfg.ReconnectMax = 30 * time.Second
	}
	if cfg.ConnectTimeout <= 0 {
		cfg.ConnectTimeout = 10 * time.Second
	}
	return &Client{cfg: cfg, metrics: &Metrics{LastState: StateDisconnected, LastStateAt: time.Now().UTC()}}, nil
}

// Connect establishes the TLS connection and starts the Paho auto-reconnect
// loop. It returns once the initial connection succeeds (or the connect
// timeout expires).
func (c *Client) Connect(ctx context.Context) error {
	tlsCfg, err := TLSConfig(c.cfg)
	if err != nil {
		return err
	}
	c.metrics.mu.Lock()
	c.metrics.LastState = StateConnecting
	c.metrics.LastStateAt = time.Now().UTC()
	c.metrics.mu.Unlock()

	opts := mqtt.NewClientOptions().
		AddBroker(c.cfg.BrokerURL).
		SetClientID(c.cfg.ClientID).
		SetTLSConfig(tlsCfg).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(c.cfg.ReconnectBase).
		SetMaxReconnectInterval(c.cfg.ReconnectMax).
		SetConnectTimeout(c.cfg.ConnectTimeout).
		SetCleanSession(true).
		SetOnConnectHandler(func(_ mqtt.Client) {
			c.metrics.mu.Lock()
			c.metrics.Connected = true
			c.metrics.LastState = StateConnected
			c.metrics.LastStateAt = time.Now().UTC()
			c.metrics.mu.Unlock()
		}).
		SetConnectionLostHandler(func(_ mqtt.Client, err error) {
			c.metrics.mu.Lock()
			c.metrics.Connected = false
			c.metrics.LastState = StateReconnecting
			c.metrics.Reconnects++
			c.metrics.LastError = err.Error()
			c.metrics.LastStateAt = time.Now().UTC()
			c.metrics.mu.Unlock()
		})

	c.mu.Lock()
	c.client = mqtt.NewClient(opts)
	c.mu.Unlock()

	token := c.client.Connect()
	select {
	case <-token.Done():
		if token.Error() != nil {
			c.metrics.mu.Lock()
			c.metrics.LastError = token.Error().Error()
			c.metrics.mu.Unlock()
			return token.Error()
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// PublishQoS1 publishes a payload with QoS 1 (at least once). It blocks until
// the PUBACK completes or the context expires. Callers must handle duplicates
// at the business layer via Inbox/message_id (ADR-014 R8/R10).
func (c *Client) PublishQoS1(ctx context.Context, topic string, payload []byte) error {
	c.mu.Lock()
	cl := c.client
	c.mu.Unlock()
	if cl == nil || !cl.IsConnected() {
		return fmt.Errorf("mqtt: not connected")
	}
	token := cl.Publish(topic, 1, false, payload)
	select {
	case <-token.Done():
		c.metrics.mu.Lock()
		c.metrics.Publishes++
		c.metrics.mu.Unlock()
		return token.Error()
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SubscribeQoS1 subscribes to a topic with QoS 1 and installs the message
// handler. It blocks until SUBACK completes.
func (c *Client) SubscribeQoS1(ctx context.Context, topic string, handler func(topic string, payload []byte)) error {
	c.mu.Lock()
	cl := c.client
	c.mu.Unlock()
	if cl == nil {
		return fmt.Errorf("mqtt: client not created")
	}
	token := cl.Subscribe(topic, 1, func(_ mqtt.Client, msg mqtt.Message) {
		handler(msg.Topic(), msg.Payload())
	})
	select {
	case <-token.Done():
		c.metrics.mu.Lock()
		c.metrics.Subscribes++
		c.metrics.mu.Unlock()
		return token.Error()
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Disconnect disconnects cleanly. Use for graceful shutdown only.
func (c *Client) Disconnect(quiesce time.Duration) {
	c.mu.Lock()
	cl := c.client
	c.mu.Unlock()
	if cl != nil {
		cl.Disconnect(uint(quiesce / time.Millisecond))
	}
	c.metrics.mu.Lock()
	c.metrics.Connected = false
	c.metrics.LastState = StateDisconnected
	c.metrics.LastStateAt = time.Now().UTC()
	c.metrics.mu.Unlock()
}

// Snapshot returns a copy of the current metrics.
func (c *Client) Snapshot() (connected bool, reconnects, publishes, subscribes int64, lastState State, lastErr string, at time.Time) {
	return c.metrics.snapshot()
}
