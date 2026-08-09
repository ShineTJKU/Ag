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
	cfg := config.Config{ListenAddr: "127.0.0.1:0", DatabasePath: path, GatewayID: "gateway-1", AuthorityTrustAnchor: "anchor-1", VehicleAdapter: "simulator", KeyProvider: "file-explicit"}
	g, err := New(cfg, j)
	if err != nil {
		t.Fatal(err)
	}
	ready := httptest.NewRecorder()
	g.Handler().ServeHTTP(ready, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if ready.Code != http.StatusOK {
		t.Fatalf("ready=%d body=%s", ready.Code, ready.Body.String())
	}

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	env := protocol.SignedOperationEnvelope{ProtocolVersion: "v1", OperationID: "00000000000000000000000000000000000000000000000000000000000000b1", ActorIdentityID: "actor-1", VehicleID: "vehicle-1", GatewayID: "gateway-1", BusinessDomain: protocol.DomainOTA, Action: "install", ResourceID: "release-1", IssuedAt: time.Now().Add(-time.Minute).Unix(), ExpiresAt: time.Now().Add(time.Hour).Unix(), Nonce: "nonce-http", PayloadDigest: "0x0000000000000000000000000000000000000000000000000000000000000000", Algorithm: protocol.AlgorithmP256}
	if err := env.Sign(priv); err != nil {
		t.Fatal(err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	request := OperationRequest{Envelope: env, PublicKeyPEM: string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER}))}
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
	cfg := config.Config{DatabasePath: path, GatewayID: "gateway-1", AuthorityTrustAnchor: "anchor-1", VehicleAdapter: "simulator", KeyProvider: "file-explicit"}
	g, _ := New(cfg, j)
	request := OperationRequest{Envelope: protocol.SignedOperationEnvelope{ProtocolVersion: "v1", OperationID: "00000000000000000000000000000000000000000000000000000000000000c1"}}
	body, _ := json.Marshal(request)
	resp := httptest.NewRecorder()
	g.Handler().ServeHTTP(resp, httptest.NewRequest(http.MethodPost, "/api/v2/gateway/operations", bytes.NewReader(body)))
	if resp.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unsigned malformed ingress=%d", resp.Code)
	}
}
