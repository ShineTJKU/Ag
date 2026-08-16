package gate

import (
	"context"
	"errors"
	"testing"
)

type staticKeri struct {
	st  KeriState
	err error
}
type staticGov struct {
	h   ChainHead
	err error
}
type staticBinding struct {
	bf  BindingFacts
	err error
}
type staticTrust struct {
	tf  TrustFacts
	err error
}
type staticPolicy struct {
	pf  PolicyFacts
	err error
}

func (s staticKeri) ResolveKeri(context.Context, string, int64) (KeriState, error) {
	return s.st, s.err
}
func (s staticGov) ResolveGovernance(context.Context, string, int64) (ChainHead, error) {
	return s.h, s.err
}
func (s staticBinding) ResolveBinding(context.Context, string, string) (BindingFacts, error) {
	return s.bf, s.err
}
func (s staticTrust) ResolveTrust(context.Context, string, string, string) (TrustFacts, error) {
	return s.tf, s.err
}
func (s staticPolicy) ResolvePolicy(context.Context, string, string, string, string) (PolicyFacts, error) {
	return s.pf, s.err
}

func happyProviders() Providers {
	return Providers{
		Keri: staticKeri{st: KeriState{
			AIDKnown: true, Status: "ACTIVE", Sequence: 7,
			EventDigest: "0xkel", CurrentKeyDigest: "0xkey",
		}},
		Governance: staticGov{h: ChainHead{
			Status: "ACTIVE", ControlEpoch: 3, Sequence: 7, EventSaidRef: "0xkel", TxHash: "0xtx",
			ReceiptStatus: "SUCCESS",
		}},
		Binding: staticBinding{bf: BindingFacts{ExpectedGatewayID: "gw-01", ActorBound: true}},
		Trust:   staticTrust{tf: TrustFacts{Score: 92, Required: 80}},
		Policy:  staticPolicy{pf: PolicyFacts{Permitted: true}},
	}
}

func happyRequest(gwID string) ActorRequest {
	return ActorRequest{
		OperationID: "op-1", ActorIdentityID: "aid-1", VehicleID: "vehicle-01",
		GatewayID: gwID, Domain: "OTA", Action: "install", ResourceID: "release-1",
		KeyStateSequence: 7, CapabilityEpoch: 3, PayloadDigest: "0x00",
	}
}

func TestHappyPathAllows(t *testing.T) {
	c := New(happyProviders(), "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Decision != DecisionAllow {
		t.Fatalf("expected ALLOW, got %s (%s) gates=%+v", v.Decision, v.Reason, v.Gates)
	}
	if len(v.Gates) != 6 {
		t.Fatalf("expected 6 gate results, got %d", len(v.Gates))
	}
	for _, g := range v.Gates {
		if g.Status != "PASS" {
			t.Fatalf("gate %s not PASS: %+v", g.Gate, g)
		}
	}
}

func TestGovernanceRevokedDenies(t *testing.T) {
	p := happyProviders()
	p.Governance = staticGov{h: ChainHead{Status: "SUSPENDED", ControlEpoch: 3, Sequence: 7}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Decision != DecisionDeny || v.Reason != "CHAIN_GOVERNANCE_SUSPENDED" {
		t.Fatalf("expected DENY CHAIN_GOVERNANCE_SUSPENDED, got %s %s", v.Decision, v.Reason)
	}
	// The governance gate must be the terminal FAIL.
	last := v.Gates[len(v.Gates)-1]
	if last.Gate != GateGovernance || last.Status != "FAIL" {
		t.Fatalf("terminal gate mismatch: %+v", last)
	}
}

func TestKeriStaleDenies(t *testing.T) {
	p := happyProviders()
	p.Keri = staticKeri{st: KeriState{AIDKnown: true, Status: "REVOKED", Sequence: 7, EventDigest: "0xkel", CurrentKeyDigest: "0xkey"}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Decision != DecisionDeny || v.Reason != "KERI_REVOKED" {
		t.Fatalf("expected DENY KERI_REVOKED, got %s %s", v.Decision, v.Reason)
	}
}

func TestKeriForkFreezes(t *testing.T) {
	p := happyProviders()
	p.Keri = staticKeri{st: KeriState{AIDKnown: true, Status: "ACTIVE", Sequence: 7, Fork: true, EventDigest: "0xkel", CurrentKeyDigest: "0xkey"}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Decision != DecisionFreeze || v.Reason != "KERI_FORKED" {
		t.Fatalf("expected FREEZE KERI_FORKED, got %s %s", v.Decision, v.Reason)
	}
}

func TestKeriSequenceMismatchDenies(t *testing.T) {
	p := happyProviders()
	p.Keri = staticKeri{st: KeriState{AIDKnown: true, Status: "ACTIVE", Sequence: 6, EventDigest: "0xkel", CurrentKeyDigest: "0xkey"}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Decision != DecisionDeny || v.Reason != "KERI_SEQUENCE_MISMATCH" {
		t.Fatalf("expected DENY KERI_SEQUENCE_MISMATCH, got %s %s", v.Decision, v.Reason)
	}
}

func TestChainSequenceMismatchDenies(t *testing.T) {
	p := happyProviders()
	p.Governance = staticGov{h: ChainHead{Status: "ACTIVE", ControlEpoch: 3, Sequence: 6}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Decision != DecisionDeny || v.Reason != "CHAIN_SEQUENCE_MISMATCH" {
		t.Fatalf("expected DENY CHAIN_SEQUENCE_MISMATCH, got %s %s", v.Decision, v.Reason)
	}
}

func TestChainEpochMismatchDenies(t *testing.T) {
	p := happyProviders()
	p.Governance = staticGov{h: ChainHead{Status: "ACTIVE", ControlEpoch: 2, Sequence: 7}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Decision != DecisionDeny || v.Reason != "CHAIN_EPOCH_MISMATCH" {
		t.Fatalf("expected DENY CHAIN_EPOCH_MISMATCH, got %s %s", v.Decision, v.Reason)
	}
}

func TestChainSaidMismatchDenies(t *testing.T) {
	p := happyProviders()
	p.Governance = staticGov{h: ChainHead{Status: "ACTIVE", ControlEpoch: 3, Sequence: 7, EventSaidRef: "0xother"}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Decision != DecisionDeny || v.Reason != "CHAIN_SAID_MISMATCH" {
		t.Fatalf("expected DENY CHAIN_SAID_MISMATCH, got %s %s", v.Decision, v.Reason)
	}
}

func TestIllegalGatewayBindingDenies(t *testing.T) {
	c := New(happyProviders(), "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-02"))
	if v.Decision != DecisionDeny || v.Reason != "GATEWAY_BINDING_MISMATCH" {
		t.Fatalf("expected DENY GATEWAY_BINDING_MISMATCH, got %s %s", v.Decision, v.Reason)
	}
}

func TestLowTrustDenies(t *testing.T) {
	p := happyProviders()
	p.Trust = staticTrust{tf: TrustFacts{Score: 60, Required: 80}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Decision != DecisionDeny || v.Reason != "TRUST_THRESHOLD_VIOLATION" {
		t.Fatalf("expected DENY TRUST_THRESHOLD_VIOLATION, got %s %s", v.Decision, v.Reason)
	}
}

func TestPolicyDenied(t *testing.T) {
	p := happyProviders()
	p.Policy = staticPolicy{pf: PolicyFacts{Permitted: false}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Decision != DecisionDeny || v.Reason != "POLICY_DENIED" {
		t.Fatalf("expected DENY POLICY_DENIED, got %s %s", v.Decision, v.Reason)
	}
}

func TestUnavailableKeriBlocks(t *testing.T) {
	p := happyProviders()
	p.Keri = staticKeri{err: errors.New("connection refused")}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Decision != DecisionBlocked || v.Reason != "KERI_UNAVAILABLE" {
		t.Fatalf("expected BLOCKED KERI_UNAVAILABLE, got %s %s", v.Decision, v.Reason)
	}
}

func TestNilGovernanceProviderBlocksNoOptimisticAllow(t *testing.T) {
	p := happyProviders()
	p.Governance = nil
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Decision != DecisionBlocked || v.Reason != "CHAIN_GOVERNANCE_UNAVAILABLE" {
		t.Fatalf("expected BLOCKED CHAIN_GOVERNANCE_UNAVAILABLE, got %s %s", v.Decision, v.Reason)
	}
}

func TestIncompleteEnvelopeFails(t *testing.T) {
	c := New(happyProviders(), "cloud")
	req := happyRequest("gw-01")
	req.Domain = ""
	v := c.Evaluate(context.Background(), req)
	if v.Decision != DecisionDeny || v.Reason != "ENVELOPE_BINDING_INCOMPLETE" {
		t.Fatalf("expected DENY ENVELOPE_BINDING_INCOMPLETE, got %s %s", v.Decision, v.Reason)
	}
}

// --- sub-step (trust-chain) precision tests ---------------------------------

func keriGateSteps(t *testing.T, v Verdict) []StepResult {
	t.Helper()
	for _, g := range v.Gates {
		if g.Gate == GateKeri {
			return g.Steps
		}
	}
	t.Fatalf("no keri gate in verdict gates: %+v", v.Gates)
	return nil
}

func govGateSteps(t *testing.T, v Verdict) []StepResult {
	t.Helper()
	for _, g := range v.Gates {
		if g.Gate == GateGovernance {
			return g.Steps
		}
	}
	t.Fatalf("no governance gate in verdict gates: %+v", v.Gates)
	return nil
}

// TestKeriStepsPinpointIdentityFailure: an unknown AID fails exactly at
// identity_resolution, before any other KERI link.
func TestKeriStepsPinpointIdentityFailure(t *testing.T) {
	p := happyProviders()
	p.Keri = staticKeri{st: KeriState{
		AIDKnown: false, Status: "ACTIVE", Sequence: 7,
		EventDigest: "0xkel", CurrentKeyDigest: "0xkey",
	}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	steps := keriGateSteps(t, v)
	if len(steps) != 1 || steps[0].Step != StepKeriIdentity || steps[0].Status != "FAIL" {
		t.Fatalf("identity failure must be the only step: %+v", steps)
	}
	if v.Reason != "KERI_IDENTITY_UNKNOWN" {
		t.Fatalf("reason mismatch: %s", v.Reason)
	}
}

// TestKeriStepsPinpointSequenceFailure: sequence mismatch fails at
// sequence_match with expected/actual in evidence; earlier links PASS.
func TestKeriStepsPinpointSequenceFailure(t *testing.T) {
	p := happyProviders()
	p.Keri = staticKeri{st: KeriState{
		AIDKnown: true, Status: "ACTIVE", Sequence: 6,
		EventDigest: "0xkel", CurrentKeyDigest: "0xkey",
	}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	steps := keriGateSteps(t, v)
	if len(steps) != 4 {
		t.Fatalf("expected 4 steps (identity/fork/kel_head/sequence), got %d: %+v", len(steps), steps)
	}
	for _, s := range steps[:3] {
		if s.Status != "PASS" {
			t.Fatalf("earlier step must PASS: %+v", s)
		}
	}
	last := steps[3]
	if last.Step != StepKeriSequence || last.Status != "FAIL" {
		t.Fatalf("sequence step must FAIL: %+v", last)
	}
	if last.Evidence == "" {
		t.Fatalf("sequence failure must carry expected/actual evidence")
	}
}

// TestKeriForkStepFreezes: fork fails at fork_check and FREEZEs (strictest).
func TestKeriForkStepFreezes(t *testing.T) {
	p := happyProviders()
	p.Keri = staticKeri{st: KeriState{
		AIDKnown: true, Status: "ACTIVE", Sequence: 7, Fork: true,
		EventDigest: "0xkel", CurrentKeyDigest: "0xkey",
	}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Decision != DecisionFreeze || v.Reason != "KERI_FORKED" {
		t.Fatalf("expected FREEZE KERI_FORKED, got %s %s", v.Decision, v.Reason)
	}
	steps := keriGateSteps(t, v)
	last := steps[len(steps)-1]
	if last.Step != StepKeriFork || last.Status != "FAIL" {
		t.Fatalf("fork step must FAIL: %+v", last)
	}
}

// TestGovStepsPinpointReceiptFailure: a FAILED receipt fails at
// chain_receipt, with all earlier governance links PASS.
func TestGovStepsPinpointReceiptFailure(t *testing.T) {
	p := happyProviders()
	p.Governance = staticGov{h: ChainHead{
		Status: "ACTIVE", ControlEpoch: 3, Sequence: 7,
		EventSaidRef: "0xkel", TxHash: "0xtx", ReceiptStatus: "FAILED",
	}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Reason != "CHAIN_RECEIPT_FAILED" {
		t.Fatalf("reason mismatch: %s", v.Reason)
	}
	steps := govGateSteps(t, v)
	last := steps[len(steps)-1]
	if last.Step != StepGovReceipt || last.Status != "FAIL" {
		t.Fatalf("receipt step must FAIL: %+v", last)
	}
	if last.Evidence == "" {
		t.Fatalf("receipt failure must carry receipt_status evidence")
	}
	// All prior governance links passed (reachability, status, seq, epoch, said).
	for _, s := range steps[:len(steps)-1] {
		if s.Status != "PASS" {
			t.Fatalf("earlier governance step must PASS: %+v", s)
		}
	}
}

// TestGovStepsPinpointEpochMismatch: epoch mismatch fails at chain_epoch.
func TestGovStepsPinpointEpochMismatch(t *testing.T) {
	p := happyProviders()
	p.Governance = staticGov{h: ChainHead{
		Status: "ACTIVE", ControlEpoch: 2, Sequence: 7, EventSaidRef: "0xkel",
		TxHash: "0xtx", ReceiptStatus: "SUCCESS",
	}}
	c := New(p, "cloud")
	v := c.Evaluate(context.Background(), happyRequest("gw-01"))
	if v.Reason != "CHAIN_EPOCH_MISMATCH" {
		t.Fatalf("reason mismatch: %s", v.Reason)
	}
	steps := govGateSteps(t, v)
	last := steps[len(steps)-1]
	if last.Step != StepGovEpoch || last.Status != "FAIL" {
		t.Fatalf("epoch step must FAIL: %+v", last)
	}
}
