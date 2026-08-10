package service

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"aegisdrive/aegistrust-gateway/internal/config"
	"aegisdrive/aegistrust-gateway/internal/journal"
	protocol "aegisdrive/authorityprotocol"
)

func TestReadyAndSignedIngress(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "gateway.db")
	j, err := journal.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	cloudKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	controlServer := activeControlServer()
	defer controlServer.Close()
	cfg := config.Config{ListenAddr: "127.0.0.1:0", DatabasePath: path, GatewayID: "gateway-1", AuthorityTrustAnchor: publicKeyPEM(t, &cloudKey.PublicKey), KeriVerifierURL: controlServer.URL, VehicleAdapter: "simulator", KeyProvider: "file-explicit"}
	g, err := New(cfg, j)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	ready := httptest.NewRecorder()
	g.Handler().ServeHTTP(ready, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if ready.Code != http.StatusOK {
		t.Fatalf("ready=%d body=%s", ready.Code, ready.Body.String())
	}

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	env := protocol.SignedOperationEnvelope{ProtocolVersion: "v1", OperationID: "00000000000000000000000000000000000000000000000000000000000000b1", ActorIdentityID: "actor-1", VehicleID: "vehicle-1", GatewayID: "gateway-1", BusinessDomain: protocol.DomainOTA, Action: "install", ResourceID: "release-1", IssuedAt: time.Now().Add(-time.Minute).Unix(), ExpiresAt: time.Now().Add(time.Hour).Unix(), Nonce: "nonce-http", PayloadDigest: "0x0000000000000000000000000000000000000000000000000000000000000000", KeyStateSequence: 7, CapabilityEpoch: 3, Algorithm: protocol.AlgorithmP256}
	if err := env.Sign(priv); err != nil {
		t.Fatal(err)
	}
	permit := protocol.AuthorityPermit{PermitID: "permit-http", OperationID: env.OperationID, DecisionID: "decision-http", AuthoritySnapshotDigest: "0xroot", ActorIdentityID: env.ActorIdentityID, VehicleID: env.VehicleID, GatewayID: env.GatewayID, Domain: env.BusinessDomain, Action: env.Action, ResourceID: env.ResourceID, ControlStateDigest: "0xcontrol", KeyStateSequence: 7, CapabilityEpoch: 3, Decision: "ALLOW", IssuedAt: env.IssuedAt, ExpiresAt: env.ExpiresAt, PolicyVersion: "v1", SignerKeyID: "cloud-key"}
	if err := permit.Sign(cloudKey); err != nil {
		t.Fatal(err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	request := OperationRequest{Envelope: env, Permit: &permit, PublicKeyPEM: string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER}))}
	body, _ := json.Marshal(request)
	accepted := httptest.NewRecorder()
	g.Handler().ServeHTTP(accepted, httptest.NewRequest(http.MethodPost, "/api/v2/gateway/operations", bytes.NewReader(body)))
	if accepted.Code != http.StatusAccepted {
		t.Fatalf("accepted=%d body=%s", accepted.Code, accepted.Body.String())
	}
	replay := httptest.NewRecorder()
	g.Handler().ServeHTTP(replay, httptest.NewRequest(http.MethodPost, "/api/v2/gateway/operations", bytes.NewReader(body)))
	if replay.Code != http.StatusConflict {
		t.Fatalf("replay=%d body=%s", replay.Code, replay.Body.String())
	}
}

func TestUnsignedIngressDenied(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "gateway.db")
	j, err := journal.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	cloudKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	controlServer := activeControlServer()
	defer controlServer.Close()
	cfg := config.Config{DatabasePath: path, GatewayID: "gateway-1", AuthorityTrustAnchor: publicKeyPEM(t, &cloudKey.PublicKey), KeriVerifierURL: controlServer.URL, VehicleAdapter: "simulator", KeyProvider: "file-explicit"}
	g, _ := New(cfg, j)
	defer g.Close()
	request := OperationRequest{Envelope: protocol.SignedOperationEnvelope{ProtocolVersion: "v1", OperationID: "00000000000000000000000000000000000000000000000000000000000000c1"}}
	body, _ := json.Marshal(request)
	resp := httptest.NewRecorder()
	g.Handler().ServeHTTP(resp, httptest.NewRequest(http.MethodPost, "/api/v2/gateway/operations", bytes.NewReader(body)))
	if resp.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unsigned malformed ingress=%d", resp.Code)
	}
}

func TestSnapshotReturnsGatewayV2Contract(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "gateway.db")
	j, err := journal.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	cloudKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	controlServer := activeControlServer()
	defer controlServer.Close()
	cfg := config.Config{
		DatabasePath:         path,
		GatewayID:            "gateway-snapshot-1",
		AuthorityTrustAnchor: publicKeyPEM(t, &cloudKey.PublicKey),
		KeriVerifierURL:      controlServer.URL,
		VehicleAdapter:       "simulator",
		KeyProvider:          "file-explicit",
	}
	g, err := New(cfg, j)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()

	resp := httptest.NewRecorder()
	g.Handler().ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/api/v2/gateway/presentation/snapshot", nil))
	if resp.Code != http.StatusOK {
		t.Fatalf("snapshot status=%d body=%s", resp.Code, resp.Body.String())
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("snapshot json: %v", err)
	}
	for _, field := range []string{"gateway_id", "source", "observed_at", "connectivity", "signals", "events", "interactive", "terminal_verified"} {
		if _, ok := payload[field]; !ok {
			t.Fatalf("snapshot missing %q: %s", field, resp.Body.String())
		}
	}
	if _, legacy := payload["gateway_state"]; legacy {
		t.Fatalf("snapshot returned legacy gateway_state: %s", resp.Body.String())
	}
	var source string
	if err := json.Unmarshal(payload["source"], &source); err != nil || source != "gateway-v2" {
		t.Fatalf("snapshot source=%q err=%v", source, err)
	}
	var observedAt int64
	if err := json.Unmarshal(payload["observed_at"], &observedAt); err != nil || observedAt <= 0 {
		t.Fatalf("snapshot observed_at=%d err=%v", observedAt, err)
	}
	var signals struct {
		Gear string `json:"gear"`
	}
	if err := json.Unmarshal(payload["signals"], &signals); err != nil || signals.Gear != "UNKNOWN" {
		t.Fatalf("snapshot signals=%+v err=%v", signals, err)
	}
	var interactive bool
	if err := json.Unmarshal(payload["interactive"], &interactive); err != nil || interactive {
		t.Fatalf("snapshot must be non-interactive until vehicle signals are available: %v", err)
	}
}

func publicKeyPEM(t *testing.T, pub *ecdsa.PublicKey) string {
	t.Helper()
	b, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: b}))
}

func activeControlServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/aids/actor-1/state" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprint(w, `{"status":"ACTIVE","seq":7}`)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
}
