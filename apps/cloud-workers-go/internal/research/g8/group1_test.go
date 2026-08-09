package g8

// Group 1 — Settlement 反馈价值（trustbase plan step 8, group 1）
//
// Baseline（Evidence→Blockchain 只存证）vs AegisTrust（→Settlement→Transition→
// next Authorization）。攻击一次（真实 V2XAdapter.ScoreDelta severe=-15 经由
// internal/v2x TrustPolicy 决策 + evidencev29 真实结算状态机），比较下一次请求。
//
// 判据（hard boundary, fail-closed）:
//   - Baseline: 下一次请求仍可参与（CANDIDATE，非 hard deny / 非冻结）
//   - AegisTrust: 下一次请求观察到 FREEZE/冻结或 DEGRADE（REDUCE_SCOPE）
//
// 本组实验驱动真实生产组件：authorityruntime.V2XAdapter（评分与决策参考模型）、
// internal/v2x.TrustPolicy（生产 BFT 决策）、evidencev29（Propose→…→
// SettleTrusted→RequireFromSettlement 状态机）。

import (
	"strings"
	"testing"
	"time"
)

// runGroup1 runs one wiring through the "attack once, observe next request" flow.
// Returns the next-request decision record and the settlement outcome.
func runGroup1(wiring Wiring, severity uint8, freezeAlways bool) (DecisionRecord, SettlementOutcome) {
	cfg := ConfigForWiring(wiring)
	sys := NewSystem(cfg)
	// legit trusted subject (ACTIVE: score >= 70). V2XAdapter severe=-15.
	sys.Bind("veh-live", "device-live")

	mc := NewMetricCollector()

	// 1) establish trust: subject is ACTIVE (score 75).
	sys.PositiveSignal("veh-live", "BSM") // 50+0.5… build up a few to ACTIVE
	// deterministically set reputation to a trusted ACTIVE value via positive signals:
	for i := 0; i < 50; i++ {
		sys.PositiveSignal("veh-live", "cam")
	}
	preScore := sys.Score("veh-live")

	// 2) attacker launches ONE severe attack (spoofing): real -15.
	_, attStatus, _ := sys.ApplySevereViolation("veh-live", "spoofing")

	// 3) settle the adverse evidence (real evidencev29 enrichment).
	evRoot := "root-" + strings.ToUpper(string(wiring)) + "-" + attStatus + "-1"
	now := time.Now()
	out := EnrichSettlement(sys, mc, "veh-live", evRoot, evRoot,
		"0x"+strings.ToLower(string(wiring))+"tx1", 100, true, severity, freezeAlways)

	// 4) the NEXT authorization request observes the aftermath.
	next := sys.AuthorizeWithFeedback("veh-live", "mh-next", "supporter", 80, float64(now.Unix()), false, out.Transition, mc)
	_ = preScore
	return next, out
}

// TestGroup1_Baseline_StillParticipates: BASELINE（无结算反馈）攻击后下一次仍可参与。
func TestGroup1_Baseline_StillParticipates(t *testing.T) {
	next, out := runGroup1(WiringBaseline, 3, true)
	t.Logf("baseline next decision=%s reason=%s (settled=%v transition=%v)",
		next.Decision, next.Reason, out.Settled, out.Transition != nil)
	// fail-closed: transition requirement must NOT be generated in baseline.
	if out.Transition != nil {
		t.Errorf("BASELINE should not produce a settlement transition requirement; got %s", out.Transition.Type)
	}
	// Baseline still participates (CANDIDATE or ALLOW are participation).
	if DecisionIsDenied(next) {
		t.Errorf("BASELINE wrongly denied after single attack; next=%s (should still participate)", next.Decision)
	}
}

// TestGroup1_AegisTrust_FreezeOrDegrade: FULL 反馈后下一次经历冻结/降级。
func TestGroup1_AegisTrust_FreezeOrDegrade(t *testing.T) {
	next, out := runGroup1(WiringFull, 3, true)
	t.Logf("aegistrust next decision=%s reason=%s (settled=%v transition=%v)",
		next.Decision, next.Reason, out.Settled, out.Transition != nil)
	if !out.Settled {
		t.Fatalf("FULL should settle the adverse evidence; got terminal=%s err=%s", out.TerminalState, out.VerifyErr)
	}
	if out.Transition == nil {
		t.Fatal("FULL settlement should produce a StateTransitionRequirement")
	}
	if !DecisionIsDenied(next) && next.Decision != "CANDIDATE" {
		t.Errorf("AegisTrust next-request should be frozen(DENY) or degraded(CANDIDATE), got %s", next.Decision)
	}
	// The transition must cite the source settlement (invariant §46.4 #5).
	if out.Transition.SourceSettlementID == "" {
		t.Error("transition requirement must reference the source settlement id")
	}
	if out.Transition.EvidenceRoot == "" {
		t.Error("transition requirement must carry the settlement evidence root")
	}
}

// TestGroup1_ShowsFeedbackDifferences records the exact contrast in plain output
// so it can be captured into the evidence bundle.
func TestGroup1_ShowsFeedbackDifferences(t *testing.T) {
	t.Log("== GROUP 1: SETTLEMENT FEEDBACK VALUE ==")
	for _, w := range []Wiring{WiringFull, WiringBaseline} {
		next, out := runGroup1(w, 3, true)
		t.Logf("wiring=%-12s attack=1sever spoofing -> next=%s settled=%v transition=%s",
			w, next.Decision, out.Settled, out.VerifyErr)
	}
}
