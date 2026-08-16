package mqtt

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestTLSConfigRejectsBadCA ensures TLSConfig fails fast on a missing/invalid
// CA file (fail-closed configuration, no silent default).
func TestTLSConfigRejectsBadCA(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "missing-ca.pem")
	if _, err := TLSConfig(Config{CAFile: bad}); err == nil {
		t.Fatal("TLSConfig with missing CA must fail")
	}
	// invalid PEM content
	invalid := filepath.Join(dir, "invalid.pem")
	if err := os.WriteFile(invalid, []byte("not a cert"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := TLSConfig(Config{CAFile: invalid}); err == nil {
		t.Fatal("TLSConfig with non-PEM CA must fail")
	}
}

func TestTLSConfigOneWayTLS(t *testing.T) {
	dir := t.TempDir()
	// minimal self-signed CA for the config test
	ca := filepath.Join(dir, "ca.pem")
	writeSelfSignedCA(t, ca)
	cfg, err := TLSConfig(Config{CAFile: ca})
	if err != nil {
		t.Fatalf("TLSConfig: %v", err)
	}
	if cfg.MinVersion == 0 {
		t.Error("MinVersion must be set (TLS1.2 minimum)")
	}
	if len(cfg.Certificates) != 0 {
		t.Error("one-way TLS must not present client certificates")
	}
}

func TestNewRequiresFields(t *testing.T) {
	if _, err := New(Config{}); err == nil {
		t.Fatal("New with empty config must fail")
	}
}

func TestMetricsDefaults(t *testing.T) {
	c, err := New(Config{BrokerURL: "tls://127.0.0.1:8883", ClientID: "test", CAFile: "x"})
	if err != nil {
		t.Fatal(err)
	}
	connected, reconnects, pubs, subs, state, _, _ := c.Snapshot()
	if connected || reconnects != 0 || pubs != 0 || subs != 0 || state != StateDisconnected {
		t.Fatalf("unexpected initial metrics: connected=%v reconnects=%d pubs=%d subs=%d state=%s", connected, reconnects, pubs, subs, state)
	}
}

// TestConnectFailsClosedOnUnreachableBroker verifies Connect returns an error
// (not a silent success) when the broker is unreachable — the connect
// fail-closed behavior without a broker.
func TestConnectFailsClosedOnUnreachableBroker(t *testing.T) {
	c, err := New(Config{
		BrokerURL:     "tls://127.0.0.1:1", // nothing listens on port 1
		ClientID:      "fail-closed-test",
		CAFile:        "",                 // filled below
		ConnectTimeout: 2 * time.Second,
		ReconnectBase: 100 * time.Millisecond,
		ReconnectMax:  500 * time.Millisecond,
	})
	if err != nil {
		// CAFile required by New; construct directly instead
		c = nil
	}
	_ = c
	// Reconstruct via New with a real CA so config passes, broker still dead.
	dir := t.TempDir()
	ca := filepath.Join(dir, "ca.pem")
	writeSelfSignedCA(t, ca)
	c, err = New(Config{
		BrokerURL:      "tls://127.0.0.1:1",
		ClientID:       "fail-closed-test",
		CAFile:         ca,
		ConnectTimeout: 2 * time.Second,
		ReconnectBase:  100 * time.Millisecond,
		ReconnectMax:   500 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if err := c.Connect(ctx); err == nil {
		t.Fatal("Connect to unreachable broker must fail (fail-closed)")
	}
}
