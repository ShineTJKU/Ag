package execution

import (
	"context"
	"errors"
	"testing"
	"time"

	protocol "aegisdrive/authorityprotocol"
)

func testEnv(domain string) protocol.SignedOperationEnvelope {
	return protocol.SignedOperationEnvelope{
		ProtocolVersion: "v1",
		OperationID:     "00000000000000000000000000000000000000000000000000000000000000aa",
		ActorIdentityID: "actor-1",
		VehicleID:       "vehicle-1",
		GatewayID:       "gateway-1",
		BusinessDomain:  domain,
		Action:          "install",
		ResourceID:      "release-1",
		Algorithm:       protocol.AlgorithmP256,
	}
}

func okExecutor() DomainExecutor {
	return executorFunc(func(ctx context.Context, env protocol.SignedOperationEnvelope, action string) (string, map[string]interface{}, error) {
		return "INSTALLED", map[string]interface{}{"slot": "B", "verified": true}, nil
	})
}

func failExecutor() DomainExecutor {
	return executorFunc(func(ctx context.Context, env protocol.SignedOperationEnvelope, action string) (string, map[string]interface{}, error) {
		return "", nil, errors.New("simulated ECU write rejected")
	})
}

type executorFunc func(context.Context, protocol.SignedOperationEnvelope, string) (string, map[string]interface{}, error)

func (f executorFunc) Execute(ctx context.Context, env protocol.SignedOperationEnvelope, action string) (string, map[string]interface{}, error) {
	return f(ctx, env, action)
}

func fixedNow() func() time.Time { return func() time.Time { return time.Unix(1754000000, 0).UTC() } }

func TestRunExecuted(t *testing.T) {
	env := testEnv(protocol.DomainOTA)
	res, err := Run(context.Background(), map[string]DomainExecutor{string(env.BusinessDomain): okExecutor()}, env, fixedNow())
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if res.OperationID != env.OperationID {
		t.Errorf("operation_id not passed through: got %q want %q", res.OperationID, env.OperationID)
	}
	if res.State != protocol.StateExecuted {
		t.Errorf("state=%v want EXECUTED", res.State)
	}
	if res.ExecutionProvider != ExecutionProviderSimulated {
		t.Errorf("provider=%v want SIMULATED", res.ExecutionProvider)
	}
	if err := res.Validate(); err != nil {
		t.Errorf("result invalid: %v", err)
	}
	if !res.VerifiedCanTransitionTo(protocol.StateEvidenced) {
		t.Error("EXECUTED should legally transition to EVIDENCED")
	}
	if res.VerifiedCanTransitionTo(protocol.StateSettled) {
		t.Error("EXECUTED must NOT jump directly to SETTLED (skips evidence)")
	}
	if !VerifyExecuted(res) {
		t.Error("VerifyExecuted should be true")
	}
}

func TestRunFailedOnExecutorError(t *testing.T) {
	env := testEnv(protocol.DomainV2X)
	res, err := Run(context.Background(), map[string]DomainExecutor{string(env.BusinessDomain): failExecutor()}, env, fixedNow())
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if res.State != protocol.StateFailed {
		t.Errorf("state=%v want FAILED", res.State)
	}
	if res.OperationID != env.OperationID {
		t.Errorf("operation_id not passed through on failure: got %q", res.OperationID)
	}
	if err := res.Validate(); err != nil {
		t.Errorf("FAILED result should still be a valid envelope: %v", err)
	}
	if VerifyExecuted(res) {
		t.Error("VerifyExecuted must be false for FAILED")
	}
}

func TestRunMissingExecutorFailsClosed(t *testing.T) {
	env := testEnv(protocol.DomainDigitalKey)
	// no executor registered for DigitalKey -> must fail, never fabricate EXECUTED
	if _, err := Run(context.Background(), map[string]DomainExecutor{}, env, fixedNow()); err == nil {
		t.Fatal("expected error for missing executor")
	}
}

func TestRunEmptyOperationIDFailsClosed(t *testing.T) {
	env := testEnv(protocol.DomainOTA)
	env.OperationID = ""
	if _, err := Run(context.Background(), map[string]DomainExecutor{string(env.BusinessDomain): okExecutor()}, env, fixedNow()); err == nil {
		t.Fatal("expected error for empty operation_id")
	}
}

func TestEnforceOperationIDPassthrough(t *testing.T) {
	env := testEnv(protocol.DomainOTA)
	res, err := Run(context.Background(), map[string]DomainExecutor{string(env.BusinessDomain): okExecutor()}, env, fixedNow())
	if err != nil {
		t.Fatal(err)
	}
	if err := EnforceOperationIDPassthrough(res, env.OperationID); err != nil {
		t.Errorf("same id should pass: %v", err)
	}
	if err := EnforceOperationIDPassthrough(res, "00000000000000000000000000000000000000000000000000000000000000ff"); err == nil {
		t.Error("mismatched authorized id must fail")
	}
}

func TestGatewayExecutionResultValidateTerminalRequired(t *testing.T) {
	env := testEnv(protocol.DomainOTA)
	res := GatewayExecutionResult{
		OperationID: env.OperationID,
		Domain:      string(env.BusinessDomain),
		State:       protocol.StateAuthorized, // not terminal
		ExecutedAt:  time.Now(),
	}
	if err := res.Validate(); err == nil {
		t.Error("Validate must reject a non-terminal state")
	}
}
