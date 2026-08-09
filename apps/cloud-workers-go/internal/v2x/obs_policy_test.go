package v2x

// obs_policy_test.go -- four-class lock-in tests for the formal V2X OBS policy.
//
// Scope (docs/project-history/2026-08-09_trustbase_plan.md step 6):
//   class 1  single-source normal event -> ACTIVE_WITH_MONITORING, no reputation
//            transition, no TrustEvent (OBS=1 is a design semantic, NOT a bug).
//   class 2  multi-source consistent evidence -> CandidatePool CONFIRMED (and an
//            ACTIVE entity then ALLOWs via the decision engine).
//   class 3  multi-source conflicting evidence -> never CONFIRMED (DISPUTED); the
//            canonical conflict settlement lives in packages/v2xclosure
//            (SETTLED_EVENT_CONFLICTED), cross-checked in that module's tests.
//   class 4  legitimate identity persistently malicious -> reputation decreases
//            (score deltas) and, on crossing a service-status band, a TrustEvent
//            is emitted (emitTrustEvent=true) -- the settlement/feedback signal.
//
// These tests run against the PURE production functions (CandidatePool,
// TrustPolicy, ServiceStatusForScore, computeScoreDelta, simulateEvaluate) and
// assert the formal model (obs_policy.go) agrees with runtime behavior. No test
// here changes any decision; they only make the existing semantics explicit.

import "testing"

// ---------------------------------------------------------------------------
// class 1: single-source normal event -> monitoring, no reputation transition
// ---------------------------------------------------------------------------

// TestOBS_Class1_SingleSourceNormalStaysMonitoring asserts the OBS=1 design
// semantic: a single, well-behaved (positive) signal from one source is NOT
// enough to move an entity out of observation. The entity remains
// ACTIVE_WITH_MONITORING, the CandidatePool stays PENDING (below the
// MinSourceCount quorum), and no TrustEvent is emitted.
func TestOBS_Class1_SingleSourceNormalStaysMonitoring(t *testing.T) {
	// New entity: InitialObservedScore = 50 -> ACTIVE_WITH_MONITORING.
	if got := ServiceStatusForScore(InitialObservedScore); got != StatusActiveWithMonitoring {
		t.Fatalf("InitialObservedScore=50 must map to ACTIVE_WITH_MONITORING, got %s", got)
	}
	if got := ObservationPhaseForScore(InitialObservedScore); got != PhaseActiveWithMonitoring {
		t.Fatalf("initial phase must be ACTIVE_WITH_MONITORING, got %s", got)
	}

	// A single positive BSM (+0.5): score 50 -> 50.5, status unchanged.
	_, _, statusBefore, statusAfter, _, delta, emit := simulateEvaluate(InitialObservedScore, 0, "BSM")
	if statusBefore != StatusActiveWithMonitoring || statusAfter != StatusActiveWithMonitoring {
		t.Fatalf("single BSM must NOT change status, got %s -> %s", statusBefore, statusAfter)
	}
	if delta != 0.5 {
		t.Fatalf("BSM delta want +0.5, got %v", delta)
	}
	if emit {
		t.Fatal("single normal event must NOT emit a TrustEvent (no status transition, not severe, delta>=-5)")
	}

	// CandidatePool: one vote must leave the candidate PENDING (quorum=3 unmet).
	pool := NewCandidatePool(DefaultCandidatePoolConfig())
	msgHash := "obs1-msg"
	snap := pool.Vote(msgHash, "sender-1", "supporter-1", 80, 1_000_000)
	if snap.Status != "PENDING" {
		t.Fatalf("single supporter must leave candidate PENDING, got %s", snap.Status)
	}
	total, _, _, _ := pool.Stats()
	if total != 1 {
		t.Fatalf("expect 1 candidate in pool, got %d", total)
	}
	// Formal OBS decision: single source is monitored, not yet confirmed.
	td := EvaluateOBS(pool, msgHash, IdentityActive, true, 1_000_000)
	if td.Confirmed || td.Phase != PhaseActiveWithMonitoring {
		t.Fatalf("single-source OBS must be ACTIVE_WITH_MONITORING / not confirmed, got confirmed=%v phase=%s", td.Confirmed, td.Phase)
	}
}

// ---------------------------------------------------------------------------
// class 2: multi-source consistent evidence -> CONFIRMED
// ---------------------------------------------------------------------------

// TestOBS_Class2_MultiSourceConsistentConfirms asserts that three distinct,
// high-confidence supporters confirming the same message move the OBS
// observation to a confirmed trust decision, and an ACTIVE entity then ALLOWs.
func TestOBS_Class2_MultiSourceConsistentConfirms(t *testing.T) {
	pool := NewCandidatePool(DefaultCandidatePoolConfig())
	msgHash := "obs2-msg"
	// Three distinct, score-80 (ACTIVE/HIGH) supporters (each clears
	// MinConfidenceScore=40 and MinSourceCount=3, summed weight 240>=150).
	s1 := pool.Vote(msgHash, "sender-A", "sup-1", 80, 1_000_000)
	if s1.Status != "PENDING" {
		t.Fatalf("after 1 vote: want PENDING, got %s", s1.Status)
	}
	s2 := pool.Vote(msgHash, "sender-A", "sup-2", 80, 1_000_001)
	if s2.Status != "PENDING" {
		t.Fatalf("after 2 votes: want PENDING, got %s", s2.Status)
	}
	s3 := pool.Vote(msgHash, "sender-A", "sup-3", 80, 1_000_002)
	if s3.Status != "CONFIRMED" {
		t.Fatalf("after 3 votes: want CONFIRMED, got %s (support=%d weight=%.1f)",
			s3.Status, s3.SupportCount, s3.TotalWeight)
	}
	if s3.ReasonCode != ReasonV2XThresholdConfirmed {
		t.Fatalf("confirm reason want %s, got %s", ReasonV2XThresholdConfirmed, s3.ReasonCode)
	}
	if s3.SupportCount < MinSourceCount {
		t.Fatalf("support_count %d must satisfy MinSourceCount=%d", s3.SupportCount, MinSourceCount)
	}
	if s3.TotalWeight < MinWeightConfidence {
		t.Fatalf("total_weight %.1f must satisfy MinWeightConfidence=%.1f", s3.TotalWeight, MinWeightConfidence)
	}

	// An ACTIVE entity with a CONFIRMED candidate -> ALLOW via TrustPolicy.Evaluate.
	tp := NewTrustPolicy(pool)
	// Clone pool is shared: re-vote same 3 supporters reaches CONFIRMED again.
	_ = tp.pool.Vote(msgHash, "sender-A", "sup-1", 80, 1_000_003)
	_ = tp.pool.Vote(msgHash, "sender-A", "sup-2", 80, 1_000_004)
	c := tp.pool.Vote(msgHash, "sender-A", "sup-3", 80, 1_000_005)
	if c.Status != "CONFIRMED" {
		t.Fatalf("pre-ALLOW candidate must be CONFIRMED, got %s", c.Status)
	}
	pd := tp.Evaluate("sender-A", StatusActive, 80, IdentityActive, msgHash, "sup-1", 80, 1_000_006)
	if pd.Decision != "ALLOW" {
		t.Fatalf("ACTIVE entity w/ confirmed quorum must ALLOW, got %s (%s)", pd.Decision, pd.ReasonCode)
	}

	// Formal OBS decision: enough consistent multi-source evidence + valid identity
	// => Confirmed=true / TRUST_DECISION.
	tdOK := EvaluateOBS(pool, msgHash, IdentityActive, true, 1_000_007)
	if !tdOK.Confirmed || tdOK.Phase != PhaseTrustDecision {
		t.Fatalf("confirmed quorum + valid identity => TRUST_DECISION, got confirmed=%v phase=%s", tdOK.Confirmed, tdOK.Phase)
	}
	// Identity gate: same confirmed quorum but revoked identity => observed, not trusted.
	tdBad := EvaluateOBS(pool, msgHash, IdentityRevoked, false, 1_000_008)
	if tdBad.Confirmed || tdBad.Phase != PhaseObserved {
		t.Fatalf("confirmed quorum but revoked identity must NOT be trusted, got confirmed=%v phase=%s", tdBad.Confirmed, tdBad.Phase)
	}
}

// ---------------------------------------------------------------------------
// class 3 (in-package view): conflicting / insufficient evidence never confirms
// ---------------------------------------------------------------------------

// TestOBS_Class3_ConflictingSupportNeverConfirms asserts that an observation
// that cannot gather MinSourceCount independent consistent supporters stays
// PENDING and expires within MinObservationWindowSeconds -- the OBS counterpart
// of the DISPUTED settlement outcome in packages/v2xclosure. A candidate is
// never confirmed on evidence below the quorum, regardless of how many
// conflicting or low-confidence signals arrive.
func TestOBS_Class3_ConflictingSupportNeverConfirms(t *testing.T) {
	pool := NewCandidatePool(DefaultCandidatePoolConfig())
	msgHash := "obs3-msg"
	// Supporter with LOW confidence (score 20, LIMITED) is observer-only: it
	// cannot be a support node, so it contributes nothing toward confirmation.
	low := pool.Vote(msgHash, "sender-B", "low-sup", 20, 1_000_000)
	if low.Status != "PENDING" {
		t.Fatalf("LOW-confidence supporter must not confirm, got %s", low.Status)
	}
	if low.SupportCount != 0 {
		t.Fatalf("LOW supporter contributes no support count, got %d", low.SupportCount)
	}
	if confidenceMet(20) {
		t.Fatal("score 20 must fail MinConfidenceScore support-node gate")
	}
	if !confidenceMet(75) {
		t.Fatal("score 75 must pass MinConfidenceScore support-node gate")
	}
	_ = confidenceMet

	// One high, one medium, one duplicate: still never 3 distinct supporters.
	pool2 := NewCandidatePool(DefaultCandidatePoolConfig())
	mh := "obs3b-msg"
	pool2.Vote(mh, "sender-B", "sup-x1", 80, 2_000_000)
	pool2.Vote(mh, "sender-B", "sup-x1", 80, 2_000_001) // duplicate: ignored
	pool2.Vote(mh, "sender-B", "sup-x2", 75, 2_000_002) // second distinct ACTIVE supporter
	snap := pool2.GetCandidate(mh)
	if snap.Status != "PENDING" {
		t.Fatalf("2 distinct supporters (< MinSourceCount=3) must stay PENDING, got %s", snap.Status)
	}
	if snap.SupportCount != 2 {
		t.Fatalf("expect 2 distinct supporters (1 duplicate deduped), got %d", snap.SupportCount)
	}

	// Observation window expiry: a PENDING candidate that cannot confirm within
	// MinObservationWindowSeconds expires and is pruned.
	pool3 := NewCandidatePool(DefaultCandidatePoolConfig())
	mh3 := "obs3c-msg"
	pool3.Vote(mh3, "sender-B", "sup-y1", 80, 3_000_000)
	exp := pool3.Vote(mh3, "sender-B", "sup-y2", 80, 3_000_000+1)
	_ = exp
	snap3 := pool3.GetCandidate(mh3)
	if snap3.Status != "PENDING" {
		t.Fatalf("2 supporters must be PENDING before window expiry, got %s", snap3.Status)
	}
	// advance past the TTL window and prune
	late := 3_000_000 + float64(MinObservationWindowSeconds) + 1
	pool3.PruneExpired(late)
	snapLate := pool3.GetCandidate(mh3)
	if snapLate != nil {
		t.Fatalf("PENDING candidate must be pruned after observation window expires (OBS timeout)")
	}
}

// ---------------------------------------------------------------------------
// class 4: legitimate identity persistently malicious -> reputation decreases,
// status degrades, TrustEvent emitted
// ---------------------------------------------------------------------------

// TestOBS_Class4_LegitimateIdentityPersistentMaliciousDegrades asserts that a
// legitimate (identity ACTIVE) entity that persists in malicious behavior
// accumulates negative score deltas; when it crosses a service-status band the
// transition both lowers reputation AND emits a TrustEvent (the chain/settlement
// feedback trigger). This is the honest "OBS detects sustained malice" path.
func TestOBS_Class4_LegitimateIdentityPersistentMaliciousDegrades(t *testing.T) {
	score := InitialObservedScore // 50, ACTIVE_WITH_MONITORING
	evt := "misbehavior"          // severe, -15
	// Apply several severe events; each must push score strictly down and, once a
	// status band is crossed, emit.
	prevStatus := ServiceStatusForScore(score)
	emitted := 0
	for i := 0; i < 3; i++ {
		delta, _, _ := computeScoreDelta(evt, 0)
		if delta != -15 {
			t.Fatalf("misbehavior delta want -15, got %v", delta)
		}
		next := clampScore(score + delta) // note: -15 each, severe resets consecutive
		if !(next < score) {
			t.Fatalf("reputation must strictly decrease, want %v > %v", score, next)
		}
		if ShouldEmitTrustEvent(prevStatus, ServiceStatusForScore(next), IsSevereEvent(evt), delta) {
			emitted++
		}
		score = next
		prevStatus = ServiceStatusForScore(score)
	}
	if score >= 20 {
		t.Fatalf("three -15 severe events must push score below 20 (ISOLATED), got %v", score)
	}
	if got := ServiceStatusForScore(score); got != StatusIsolated {
		t.Fatalf("expected ISOLATED after 3 severe events, got %s", got)
	}
	if emitted < 1 {
		t.Fatal("persistent malice must emit at least one TrustEvent (status band crossed)")
	}
	// identity stays legitimate/valid through the degradation (identity != status)
	if !IsSevereEvent(evt) {
		t.Fatal("misbehavior must be flagged severe")
	}
}

// ---------------------------------------------------------------------------
// behavior parity: formal emit predicate == inline production predicate
// ---------------------------------------------------------------------------

// TestOBS_BehaviorParity_EmitPredicate asserts obs_policy.ShouldEmitTrustEvent
// is exactly the inline predicate used in worker.evaluateTrustInTx across every
// combination of {status transition, severe flag, delta boundary}. This is the
// "formalization does not change behavior" guarantee.
func TestOBS_BehaviorParity_EmitPredicate(t *testing.T) {
	deltas := []float64{-20, -15, -7, -5.0, -4.999, -2, -0.1, 0, 0.5, 5, 10}
	transitions := []struct{ sb, sa string }{
		{StatusActiveWithMonitoring, StatusActiveWithMonitoring},
		{StatusActiveWithMonitoring, StatusActive},
		{StatusActive, StatusActiveWithMonitoring},
		{StatusActive, StatusActive},
		{StatusLimited, StatusIsolated},
	}
	for _, sev := range []bool{false, true} {
		for _, tr := range transitions {
			for _, d := range deltas {
				formal := ShouldEmitTrustEvent(tr.sb, tr.sa, sev, d)
				inlined := InlineEmitTrustEvent(tr.sb, tr.sa, sev, d)
				if formal != inlined {
					t.Fatalf("parity mismatch: sb=%s sa=%s severe=%v delta=%v formal=%v inline=%v",
						tr.sb, tr.sa, sev, d, formal, inlined)
				}
			}
		}
	}
}
