package execution

import (
	"context"
	"testing"

	protocol "aegisdrive/authorityprotocol"
)

func TestStandardExecutorsAllDomains(t *testing.T) {
	execs := StandardExecutors()
	wantDomains := map[string]bool{
		protocol.DomainOTA:        true,
		protocol.DomainDigitalKey: true,
		protocol.DomainV2X:        true,
	}
	// standard set must register all three domains
	for d := range wantDomains {
		if _, ok := execs[d]; !ok {
			t.Fatalf("standard executors missing domain %q", d)
		}
	}
	for d := range wantDomains {
		env := testEnv(d)
		res, err := Run(context.Background(), execs, env, fixedNow())
		if err != nil {
			t.Fatalf("domain %s Run error: %v", d, err)
		}
		if res.State != protocol.StateExecuted {
			t.Errorf("domain %s state=%v want EXECUTED", d, res.State)
		}
		if ev, ok := res.ExecutionEvidence["provider"]; !ok || ev != ExecutionProviderSimulated {
			t.Errorf("domain %s evidence provider=%v want SIMULATED", d, ev)
		}
		if err := EnforceOperationIDPassthrough(res, env.OperationID); err != nil {
			t.Errorf("domain %s operation passthrough violated: %v", d, err)
		}
		if !res.VerifiedCanTransitionTo(protocol.StateEvidenced) {
			t.Errorf("domain %s EXECUTED must transition to EVIDENCED", d)
		}
	}
}

func TestExecutorRejectsEmptyOperation(t *testing.T) {
	execs := StandardExecutors()
	env := testEnv(protocol.DomainOTA)
	env.OperationID = ""
	if _, err := Run(context.Background(), execs, env, fixedNow()); err == nil {
		t.Fatal("empty operation_id must fail closed even with standard executors")
	}
}
