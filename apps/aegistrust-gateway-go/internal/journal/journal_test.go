package journal

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	protocol "aegisdrive/authorityprotocol"
)

func testEnvelope(nonce string) protocol.SignedOperationEnvelope {
	return protocol.SignedOperationEnvelope{ProtocolVersion: "v1", OperationID: "00000000000000000000000000000000000000000000000000000000000000a1", ActorIdentityID: "actor-1", VehicleID: "vehicle-1", GatewayID: "gateway-1", BusinessDomain: protocol.DomainOTA, Action: "install", ResourceID: "release-1", IssuedAt: time.Now().Unix(), ExpiresAt: time.Now().Add(time.Hour).Unix(), Nonce: nonce, PayloadDigest: "0x0000000000000000000000000000000000000000000000000000000000000000"}
}

func TestNonceReplayIsRejectedAndRecoveryPersists(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "gateway.db")
	j, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	env := testEnvelope("nonce-1")
	if err := j.RecordReceived(ctx, env, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if err := j.RecordReceived(ctx, env, time.Now().UTC()); !errors.Is(err, ErrNonceReplay) {
		t.Fatalf("expected replay, got %v", err)
	}
	if err := j.Transition(ctx, env.OperationID, protocol.StateAuthorizing, "begin authority", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if err := j.Close(); err != nil {
		t.Fatal(err)
	}
	j2, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer j2.Close()
	op, err := j2.Get(ctx, env.OperationID)
	if err != nil {
		t.Fatal(err)
	}
	if op.State != protocol.StateAuthorizing {
		t.Fatalf("state not recovered: %s", op.State)
	}
	if err := j2.Integrity(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestIllegalTransitionDoesNotMutateState(t *testing.T) {
	ctx := context.Background()
	j, err := Open(ctx, filepath.Join(t.TempDir(), "gateway.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	env := testEnvelope("nonce-2")
	if err := j.RecordReceived(ctx, env, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if err := j.Transition(ctx, env.OperationID, protocol.StateCompleted, "invalid", time.Now().UTC()); err == nil {
		t.Fatal("illegal transition accepted")
	}
	op, err := j.Get(ctx, env.OperationID)
	if err != nil {
		t.Fatal(err)
	}
	if op.State != protocol.StateReceived {
		t.Fatalf("illegal transition mutated state: %s", op.State)
	}
}
