package authority

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	protocol "aegisdrive/authorityprotocol"
)

type controlState struct {
	state ControlState
}

func (c controlState) Resolve(context.Context, string, int64) (ControlState, error) {
	return c.state, nil
}

type rechecker struct{ err error }

func (r rechecker) Recheck(context.Context, protocol.AuthorityPermit) error { return r.err }

func keyPEM(t *testing.T, pub *ecdsa.PublicKey) string {
	t.Helper()
	b, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: b}))
}

func testEnvelopeAndPermit(t *testing.T, priv *ecdsa.PrivateKey) (protocol.SignedOperationEnvelope, protocol.AuthorityPermit) {
	t.Helper()
	now := time.Now().UTC()
	env := protocol.SignedOperationEnvelope{
		ProtocolVersion: "v1", OperationID: "00000000000000000000000000000000000000000000000000000000000000d1",
		ActorIdentityID: "aid-1", VehicleID: "vehicle-1", GatewayID: "gateway-1", BusinessDomain: protocol.DomainOTA,
		Action: "install", ResourceID: "release-1", IssuedAt: now.Add(-time.Minute).Unix(), ExpiresAt: now.Add(2 * time.Minute).Unix(),
		Nonce: "nonce-authority", PayloadDigest: "0x0000000000000000000000000000000000000000000000000000000000000000",
		KeyStateSequence: 7, CapabilityEpoch: 3, Algorithm: protocol.AlgorithmP256,
	}
	if err := env.Sign(priv); err != nil {
		t.Fatal(err)
	}
	permit := protocol.AuthorityPermit{
		PermitID: "permit-authority-1", OperationID: env.OperationID, DecisionID: "decision-1", AuthoritySnapshotDigest: "0xroot",
		ActorIdentityID: env.ActorIdentityID, VehicleID: env.VehicleID, GatewayID: env.GatewayID, Domain: env.BusinessDomain,
		Action: env.Action, ResourceID: env.ResourceID, ControlStateDigest: "0xcontrol", KeyStateSequence: 7,
		CapabilityEpoch: 3, Decision: "ALLOW", IssuedAt: env.IssuedAt, ExpiresAt: env.ExpiresAt, PolicyVersion: "v1", SignerKeyID: "cloud-key",
	}
	return env, permit
}

func TestVerifyAndConsumeBindsPermitAndRejectsReplay(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "authority.db")
	cloud, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	actor, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	v, err := New(ctx, path, keyPEM(t, &cloud.PublicKey), controlState{state: ControlState{Status: "ACTIVE", KeyStateSeq: 7}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	env, permit := testEnvelopeAndPermit(t, cloud)
	if err := env.Sign(actor); err != nil {
		t.Fatal(err)
	}
	if err := permit.Sign(cloud); err != nil {
		t.Fatal(err)
	}
	if err := v.VerifyAndConsume(ctx, env, permit); err != nil {
		t.Fatalf("first permit use: %v", err)
	}
	if err := v.VerifyAndConsume(ctx, env, permit); !errors.Is(err, ErrPermitReplay) {
		t.Fatalf("expected replay, got %v", err)
	}
}

func TestVerifyRejectsSequenceEpochAndControlState(t *testing.T) {
	ctx := context.Background()
	cloud, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	v, err := NewWithDependencies(openTestDB(t), &cloud.PublicKey, controlState{state: ControlState{Status: "ACTIVE", KeyStateSeq: 6}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	env, permit := testEnvelopeAndPermit(t, cloud)
	if err := permit.Sign(cloud); err != nil {
		t.Fatal(err)
	}
	if err := v.Verify(ctx, env, permit); !errors.Is(err, ErrControlRejected) {
		t.Fatalf("expected stale control rejection, got %v", err)
	}
	permit.KeyStateSequence = 6
	if err := permit.Sign(cloud); err != nil {
		t.Fatal(err)
	}
	if err := v.Verify(ctx, env, permit); !errors.Is(err, ErrPermitBinding) {
		t.Fatalf("expected sequence binding rejection, got %v", err)
	}
}

func TestVerifyRejectsBindingRecheck(t *testing.T) {
	ctx := context.Background()
	cloud, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	v, err := NewWithDependencies(openTestDB(t), &cloud.PublicKey, controlState{state: ControlState{Status: "ACTIVE", KeyStateSeq: 7}}, rechecker{err: errors.New("binding stale")})
	if err != nil {
		t.Fatal(err)
	}
	env, permit := testEnvelopeAndPermit(t, cloud)
	if err := permit.Sign(cloud); err != nil {
		t.Fatal(err)
	}
	if err := v.Verify(ctx, env, permit); !errors.Is(err, ErrPermitBinding) {
		t.Fatalf("expected binding rejection, got %v", err)
	}
}

func TestHTTPControlStateFailClosedAndActive(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/aids/aid-1/state" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"status":"ACTIVE","seq":7}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	state, err := (HTTPControlState{BaseURL: server.URL}).Resolve(context.Background(), "aid-1", 7)
	if err != nil || state.Status != "ACTIVE" || state.KeyStateSeq != 7 {
		t.Fatalf("active control state mismatch: %+v %v", state, err)
	}
	if _, err := (HTTPControlState{BaseURL: server.URL}).Resolve(context.Background(), "missing", 7); err == nil {
		t.Fatal("missing control state must fail closed")
	}
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "authority.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}
