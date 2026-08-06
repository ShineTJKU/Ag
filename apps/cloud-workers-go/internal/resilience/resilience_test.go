package resilience

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// RPO / RTO targets (§73.1)
// ---------------------------------------------------------------------------

func TestRPOTargetsFrozen(t *testing.T) {
	targets := RPOTargets()
	// All components in the §73.1 table must be present.
	want := []ComponentID{ComponentIdentityAPI, ComponentChain, ComponentMysql,
		ComponentMinIO, ComponentCheckpoint, ComponentKeyDelivery, ComponentGatewayLocal}
	if len(targets) != len(want) {
		t.Fatalf("RPO target count = %d, want %d", len(targets), len(want))
	}
	for _, c := range want {
		if _, ok := TargetFor(c); !ok {
			t.Fatalf("missing RPO/RTO target for component %s", c)
		}
	}
	// Chain RPO must be 0 finalized blocks (no finalized-block loss tolerated).
	chainT, _ := TargetFor(ComponentChain)
	if chainT.RPO != 0 {
		t.Fatalf("chain RPO = %v, want 0 (0个终局区块)", chainT.RPO)
	}
	// Key delivery RPO must be 0 confirmed KeyGrant.
	keyT, _ := TargetFor(ComponentKeyDelivery)
	if keyT.RPO != 0 {
		t.Fatalf("key-delivery RPO = %v, want 0", keyT.RPO)
	}
}

// ---------------------------------------------------------------------------
// Health state machine admission (07 §3)
// ---------------------------------------------------------------------------

func TestAdmissionPolicyFailClosed(t *testing.T) {
	// FROZEN: only admin maintenance.
	if AdmissionPolicy(StateFrozen, OpNewAuthorization) {
		t.Fatal("FROZEN must deny new authorization")
	}
	if !AdmissionPolicy(StateFrozen, OpAdminMaintenance) {
		t.Fatal("FROZEN must allow admin maintenance")
	}
	// READ_ONLY: no new authorization / offline credentials.
	if AdmissionPolicy(StateReadOnly, OpNewAuthorization) {
		t.Fatal("READ_ONLY must deny new authorization")
	}
	if AdmissionPolicy(StateReadOnly, OpOfflineUse) {
		t.Fatal("READ_ONLY must deny offline credential use (no finality to replay)")
	}
	if !AdmissionPolicy(StateReadOnly, OpQuerySettle) {
		t.Fatal("READ_ONLY must allow query/settle")
	}
	// DEGRADED: offline credentials + query allowed, new auth denied.
	if !AdmissionPolicy(StateDegraded, OpOfflineUse) {
		t.Fatal("DEGRADED must allow offline credential use")
	}
	if AdmissionPolicy(StateDegraded, OpNewAuthorization) {
		t.Fatal("DEGRADED must deny new authorization")
	}
	// RECOVERY: query + maintenance only, never normal business.
	if !AdmissionPolicy(StateRecovery, OpQuerySettle) {
		t.Fatal("RECOVERY must allow query/settle for read-only reconcile")
	}
	if AdmissionPolicy(StateRecovery, OpNewAuthorization) {
		t.Fatal("RECOVERY must deny new authorization")
	}
	// Unknown state -> deny everything.
	if AdmissionPolicy(HealthState("MADE_UP"), OpQuerySettle) {
		t.Fatal("unknown state must deny all operations")
	}
}

// ---------------------------------------------------------------------------
// Chain quorum-loss / validator-loss (§73.2, V-RESILIENCE 失去法定人数 / 单节点)
// ---------------------------------------------------------------------------

func TestChainQuorumGuardDetectsFinalityStall(t *testing.T) {
	probe := &fakeBlockProbe{block: 100}
	g, err := NewChainQuorumGuard(probe, 30*time.Second)
	if err != nil {
		t.Fatalf("NewChainQuorumGuard: %v", err)
	}
	now := time.Now().UTC()
	// First observation seeds the baseline.
	ok, err := g.Observe(now)
	if err != nil || !ok {
		t.Fatalf("initial observe: healthy=%v err=%v, want healthy", ok, err)
	}
	// Chain advances -> still healthy.
	probe.block = 101
	ok, _ = g.Observe(now.Add(5 * time.Second))
	if !ok {
		t.Fatal("advancing block must be healthy")
	}
	// Chain stalls (single validator loss / quorum loss): block stops advancing.
	// Within the window it's still tolerated (not yet latched).
	ok, _ = g.Observe(now.Add(10 * time.Second))
	if !ok {
		t.Fatal("stall below window must not yet be declared")
	}
	// Past the window -> quorum/finality loss declared.
	ok, _ = g.Observe(now.Add(40 * time.Second))
	if ok {
		t.Fatal("stall past window must declare unhealthy (quorum/validator loss)")
	}
	if !g.IsStalled() {
		t.Fatal("stall must be latched")
	}
	// DeriveHealthState -> READ_ONLY (no new authorization).
	if s := DeriveHealthState(false); s != StateReadOnly {
		t.Fatalf("derived state = %s, want READ_ONLY", s)
	}
	// Reset clears the latched stall; chain resumes advancing.
	g.Reset()
	probe.block = 200
	ok, _ = g.Observe(now.Add(60 * time.Second))
	if !ok {
		t.Fatal("after reset + advancing block the chain must be healthy again")
	}
}

func TestChainQuorumGuardProbeErrorIsFailure(t *testing.T) {
	probe := &fakeBlockProbe{err: errors.New("rpc timeout")}
	g, _ := NewChainQuorumGuard(probe, 10*time.Second)
	now := time.Now().UTC()
	ok, err := g.Observe(now)
	if err == nil {
		t.Fatal("probe error must be surfaced as an error")
	}
	if ok {
		t.Fatal("probe error must be treated as unhealthy (fail-closed)")
	}
	if !g.IsStalled() {
		t.Fatal("probe error must latch the stall")
	}
}

// ---------------------------------------------------------------------------
// KMS outage (§73.3, V-RESILIENCE KMS中断)
// ---------------------------------------------------------------------------

func TestKMSGuardFailClosedOnUnknownAndUnavailable(t *testing.T) {
	g := NewKMSGuard()
	now := time.Now().UTC()
	// Starts UNKNOWN -> no new KeyGrant.
	if g.CanIssueKeyGrant() {
		t.Fatal("UNKNOWN KMS status must deny new KeyGrant (fail-closed)")
	}
	// Mark unavailable -> still denied and refuses cached plaintext CEK.
	g.SetStatus(KMSStatusUnavailable, now)
	if g.CanIssueKeyGrant() {
		t.Fatal("unavailable KMS must deny new KeyGrant")
	}
	if _, err := g.GetPlaintextCEK(); err == nil {
		t.Fatal("must refuse cached plaintext CEK while KMS unavailable")
	}
	if g.CacheMisses() != 1 {
		t.Fatalf("cache misses = %d, want 1 (refused CEK), the KEY_SERVICE_UNAVAILABLE path", g.CacheMisses())
	}
	if g.UnavailableDuration(now.Add(5*time.Minute)) != 5*time.Minute {
		t.Fatal("unavailable duration must track outage time")
	}
	// Healthy -> new KeyGrant allowed again; misses reset.
	g.SetStatus(KMSStatusHealthy, now.Add(10*time.Minute))
	if !g.CanIssueKeyGrant() {
		t.Fatal("healthy KMS must allow new KeyGrant")
	}
	if g.CacheMisses() != 0 {
		t.Fatal("cache miss counter must reset after recovery")
	}
}

// ---------------------------------------------------------------------------
// Clock rollback (§81.3 T-14, V-RESILIENCE 时钟回拨)
// ---------------------------------------------------------------------------

func TestClockGuardDetectsRollback(t *testing.T) {
	g := NewClockGuard(2*time.Second, 0, nil) // max skew 2s
	now := time.Now().UTC()
	if d, _ := g.Observe(now, now); d != ClockOK {
		t.Fatal("first observation must be OK (cold start baseline)")
	}
	// Small backwards within skew -> OK (NTP re-align).
	if d, _ := g.Observe(now.Add(-1*time.Second), now); d != ClockOK {
		t.Fatal("a within-skew backward correction must be OK")
	}
	// Large backward jump -> ROLLBACK (clock rollback attack / bug).
	if d, err := g.Observe(now.Add(-10*time.Second), now); d != ClockRollback || err == nil {
		t.Fatalf("large backward jump must be detected as rollback (decision=%d err=%v)", d, err)
	}
}

func TestClockGuardDetectsForwardSkew(t *testing.T) {
	g := NewClockGuard(2*time.Second, 10*time.Second, nil)
	now := time.Now().UTC()
	g.Observe(now, now)
	if d, _ := g.Observe(now.Add(30*time.Second), now); d != ClockSkewForward {
		t.Fatal("suspicious forward jump must be detected as skew")
	}
}

// ---------------------------------------------------------------------------
// Recovery staging (§73.4, V-RESILIENCE MySQL恢复 / MinIO对象丢失)
// ---------------------------------------------------------------------------

func TestRecoveryPlanNeedsEvidenceAndReplaysAllStages(t *testing.T) {
	// Without preserved evidence the replay must fail closed (never fabricate).
	noEv, _ := NewRecoveryPlan("MYSQL_PROJECTION", "vehicle-projection", false)
	if _, err := noEv.Advance(); err == nil {
		t.Fatal("recovery without preserved evidence must fail closed")
	}
	if noEv.Status != RecoveryFailed {
		t.Fatal("status must be FAILED when evidence is not preserved")
	}
	// With evidence preserved the plan advances through all 7 stages and ends DONE.
	plan, _ := NewRecoveryPlan("MINIO_OBJECT", "evidence-obj-1", true)
	steps := 0
	for !plan.IsDone() {
		if _, err := plan.Advance(); err != nil {
			t.Fatalf("advance at step %d: %v", steps, err)
		}
		steps++
		if steps > 20 {
			t.Fatal("plan should terminate after 7 stages")
		}
	}
	// 7 stages -> plan DONE, all stages replayed.
	if steps != 7 {
		t.Fatalf("advanced %d stages, want 7", steps)
	}
	if len(plan.StagesDone) != 7 {
		t.Fatalf("stages done = %d, want 7", len(plan.StagesDone))
	}
}

func TestProjectionRootGate(t *testing.T) {
	// Restored root that does NOT match the authoritative chain/evidence root
	// must be rejected (MySQL不能覆盖链上权威).
	if ProjectionRootVerification("0xrestored-root", "0xAUTHoritative") {
		t.Fatal("mismatched projection root must NOT verify")
	}
	if !ProjectionRootVerification("0xabc123", "0xabc123") {
		t.Fatal("matching projection root must verify")
	}
}

// ---------------------------------------------------------------------------
// DR drill registry (§73.5)
// ---------------------------------------------------------------------------

func TestDrillScenariosCoverAllNineAcceptanceItems(t *testing.T) {
	sc := DrillScenarios()
	if len(sc) != 9 {
		t.Fatalf("drill scenario count = %d, want 9", len(sc))
	}
	// Every acceptance item from 06 V-RESILIENCE must be mapped (the task
	// acceptance table).
	want := []string{"Besu单节点丢失", "链失法定人数", "MySQL恢复", "MinIO对象丢失",
		"Indexer重建", "KMS不可用", "Gateway断电", "outbox重复消费", "Checkpoint服务停止"}
	seen := map[string]bool{}
	for _, s := range sc {
		seen[s.AcceptanceID] = true
	}
	for _, w := range want {
		if !seen[w] {
			t.Fatalf("missing DR drill for V-RESILIENCE acceptance item %q", w)
		}
	}
}

// ---------------------------------------------------------------------------
// Breach response (§82.6)
// ---------------------------------------------------------------------------

func TestBreachResponsePipelineOrder(t *testing.T) {
	b := NewBreachResponse()
	now := time.Now().UTC()
	inc, err := b.Open("breach-001", "soc-operator", now)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	// Walk through all 8 phases: DETECT(reached in Open) -> CONTAIN..REMEDIATE,
	// then close. From DETECT, 7 advances reach REMEDIATE; one more advance closes.
	for i := 1; i <= 8; i++ {
		if _, err := b.AdvancePhase("breach-001", "soc-operator", now.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatalf("advance %d: %v", i, err)
		}
	}
	if inc.Status != BreachClosed {
		t.Fatalf("incident must be CLOSED after the final remediation phase, got %s", inc.Status)
	}
	if len(inc.PhaseLog) != 8 {
		t.Fatalf("phase log = %d entries, want 8 (detect..remediate)", len(inc.PhaseLog))
	}
	// Cannot re-advance a closed incident.
	if _, err := b.AdvancePhase("breach-001", "soc-operator", now.Add(9*time.Minute)); err == nil {
		t.Fatal("advancing a closed incident must fail")
	}
}

// Compile-time safety: OperationKind / HealthState used by callers
// ---------------------------------------------------------------------------

func TestOperationKindsAndStateStrings(t *testing.T) {
	for _, s := range []HealthState{StateReady, StateDegraded, StateReadOnly, StateFrozen, StateRecovery} {
		if !validHealthState(s) {
			t.Fatalf("health state %q must be valid", s)
		}
	}
	_ = fmt.Sprintf("%s", OpOnchainWrite) // silence unused compile lint
}
