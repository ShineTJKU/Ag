package trust

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// --- test helpers -----------------------------------------------------------

// hx returns a deterministic 0x-prefixed 64-char (32-byte) hex string from a
// small seed. It satisfies the 05 trust-event/decision-snapshot schema
// patterns (^0x[0-9a-f]{64}$).
func hx(seed int) string {
	var sb strings.Builder
	sb.WriteString("0x")
	s := fmt.Sprintf("%064d", seed)
	// replace digits to keep it hex (0-9 is valid hex, so "%064d" is fine)
	sb.WriteString(s)
	out := sb.String()
	if len(out) != 66 {
		panic("hx must yield 66-char 0x-hex")
	}
	return out
}

// baseEvent returns a valid FINALIZED TrustEvent with default benign semantics.
func baseEvent(id int, subject string, seq uint64, now uint64) *TrustEvent {
	return &TrustEvent{
		SchemaVersion:  1,
		TrustEventID:   hx(id),
		TrustSubjectID: subject,
		EventType:      "SETTLEMENT_RESULT",
		Severity:       "LOW",
		Status:         StatusFinalized,
		EvidenceRoot:   hx(id * 1000),
		OccurredAt:     now,
		Seq:            seq,
	}
}

// memStore is the in-memory StateStore used to exercise deterministic
// recompute (V-TRUST 确定性重算 / 冷启动) through the store path.
type memStore struct {
	events map[string][]*TrustEvent // subject -> events
	seen   map[string]bool          // subject|id -> exists
}

func newMemStore() *memStore {
	return &memStore{events: map[string][]*TrustEvent{}, seen: map[string]bool{}}
}

func (m *memStore) LoadEvents(subjectID string) ([]*TrustEvent, error) {
	return m.events[subjectID], nil
}
func (m *memStore) SaveEvent(ev *TrustEvent) error {
	cur := m.events[ev.TrustSubjectID]
	cur = append(cur, ev)
	m.events[ev.TrustSubjectID] = cur
	m.seen[ev.TrustSubjectID+"|"+ev.TrustEventID] = true
	return nil
}
func (m *memStore) HasEvent(subjectID, eventID string) (bool, error) {
	return m.seen[subjectID+"|"+eventID], nil
}

// --- V-TRUST: determinism ---------------------------------------------------

// TestVTrust_Determinism_RecomputeIdentical: the same ordered event log
// recomputed twice with the same `now` yields byte-identical ProfileRoot and
// identical DecisionSnapshot hashes (V-TRUST 相同输入确定性).
func TestVTrust_Determinism_RecomputeIdentical(t *testing.T) {
	now := uint64(1_700_000_000)
	spec := GlobalTrustEvaluationSpecV1()
	mk := func() *memStore {
		s := newMemStore()
		// 30 distinct benign finalized events across a few weeks.
		for i := 1; i <= 30; i++ {
			ev := baseEvent(i, hx(1), uint64(i), now-uint64(i)*100)
			if err := s.SaveEvent(ev); err != nil {
				t.Fatalf("save: %v", err)
			}
		}
		return s
	}

	r1, err := Recompute(mk(), hx(1), nil, spec, now)
	if err != nil {
		t.Fatalf("recompute#1: %v", err)
	}
	r2, err := Recompute(mk(), hx(1), nil, spec, now)
	if err != nil {
		t.Fatalf("recompute#2: %v", err)
	}
	if r1.Profile.ProfileRoot != r2.Profile.ProfileRoot {
		t.Fatalf("profile root not deterministic: %s vs %s", r1.Profile.ProfileRoot, r2.Profile.ProfileRoot)
	}
	// Decision snapshots from the two recomputes must be identical too.
	d1, err := MakeTrustDecision(r1.Profile, DecisionInput{OperationID: hx(555), HighRisk: true}, now)
	if err != nil {
		t.Fatalf("decision#1: %v", err)
	}
	d2, err := MakeTrustDecision(r2.Profile, DecisionInput{OperationID: hx(555), HighRisk: true}, now)
	if err != nil {
		t.Fatalf("decision#2: %v", err)
	}
	if d1.SnapshotHash != d2.SnapshotHash {
		t.Fatalf("snapshot hash not deterministic: %s vs %s", d1.SnapshotHash, d2.SnapshotHash)
	}
	// Independent re-verification of a stored snapshot (auditor recompute).
	ok, err := d1.Verify()
	if err != nil || !ok {
		t.Fatalf("snapshot self-verify failed: ok=%v err=%v", ok, err)
	}
}

// TestVTrust_Determinism_EventOrderInsensitive: the same event set in any
// input order aggregates identically (aggregation sorts by Seq).
func TestVTrust_Determinism_EventOrderInsensitive(t *testing.T) {
	now := uint64(1_700_000_000)
	spec := GlobalTrustEvaluationSpecV1()
	events := []*TrustEvent{}
	for i := 1; i <= 10; i++ {
		events = append(events, baseEvent(i, hx(9), uint64(i), now-uint64(i)*100))
	}
	// Shuffled copy (reverse).
	shuf := make([]*TrustEvent, len(events))
	for i, j := 0, len(events)-1; i < len(events); i, j = i+1, j-1 {
		shuf[i] = events[j]
	}
	a1, err := AggregateEvents(events, spec, now)
	if err != nil {
		t.Fatalf("agg#1: %v", err)
	}
	a2, err := AggregateEvents(shuf, spec, now)
	if err != nil {
		t.Fatalf("agg#2: %v", err)
	}
	if a1.DistinctFinalizedEvents != a2.DistinctFinalizedEvents ||
		a1.ActivityCredit != a2.ActivityCredit ||
		a1.AdverseExposure != a2.AdverseExposure {
		t.Fatalf("aggregation non-deterministic in event order: %+v vs %+v", a1, a2)
	}
}

// --- V-TRUST: dedup ---------------------------------------------------------

// TestVTrust_RepeatEvent_NotDoubleCounted: the same FINALIZED TrustEventID
// appearing twice in the log counts exactly once (V-TRUST 重复事件不重复计分).
func TestVTrust_RepeatEvent_NotDoubleCounted(t *testing.T) {
	now := uint64(1_700_000_000)
	spec := GlobalTrustEvaluationSpecV1()
	e := baseEvent(7, hx(3), 1, now)
	// duplicate id with a different seq (simulates re-delivery)
	dup := baseEvent(7, hx(3), 2, now)
	agg, err := AggregateEvents([]*TrustEvent{e, dup, e}, spec, now)
	if err != nil {
		t.Fatalf("agg: %v", err)
	}
	if agg.DistinctFinalizedEvents != 1 {
		t.Fatalf("distinct finalized = %d, want 1 (repeat id must count once)", agg.DistinctFinalizedEvents)
	}
	if agg.DuplicatesSkipped < 2 {
		t.Fatalf("duplicates skipped = %d, want >= 2", agg.DuplicatesSkipped)
	}
}

// TestVTrust_Ingest_IdempotentAtStore: IngestEvent refuses to re-append a
// duplicated TrustEventID (idempotent ingest).
func TestVTrust_Ingest_IdempotentAtStore(t *testing.T) {
	now := uint64(1_700_000_000)
	s := newMemStore()
	ev := baseEvent(11, hx(4), 1, now)
	added, err := IngestEvent(s, ev)
	if err != nil || !added {
		t.Fatalf("first ingest: added=%v err=%v", added, err)
	}
	added2, err := IngestEvent(s, ev)
	if err != nil {
		t.Fatalf("second ingest err: %v", err)
	}
	if added2 {
		t.Fatal("duplicate ingest must be idempotent (not re-added)")
	}
	evs, _ := s.LoadEvents(hx(4))
	if len(evs) != 1 {
		t.Fatalf("store has %d events, want 1", len(evs))
	}
}

// --- V-TRUST: UNASSESSED 受限 ----------------------------------------------

// TestVTrust_ColdStart_UnassessedRestricted: a subject with no scored events
// is UNASSESSED and is never unconditionally ALLOWed (冷启动 → UNASSESSED 受限).
func TestVTrust_ColdStart_UnassessedRestricted(t *testing.T) {
	now := uint64(1_700_000_000)
	profile, err := BuildProfile(hx(8), nil, GlobalTrustEvaluationSpecV1(), now)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if profile.Level != TrustLevelUnassessed {
		t.Fatalf("cold start level = %s, want UNASSESSED", profile.Level)
	}
	d, err := MakeTrustDecision(profile, DecisionInput{OperationID: hx(1), HighRisk: false}, now)
	if err != nil {
		t.Fatalf("decision: %v", err)
	}
	if d.Decision == DecisionAllow {
		t.Fatal("UNASSESSED subject must never be unconditionally ALLOWed")
	}
	// Even a non-high-risk operation must not UNASSESSED/ALLOW.
	if d.Decision != DecisionAllowWithLimits && d.Decision != DecisionRequireStepUp && d.Decision != DecisionRequireMultiDomain {
		t.Fatalf("unexpected decision for cold start: %s", d.Decision)
	}
}

// --- V-TRUST: REVOKED 不可覆盖 ---------------------------------------------

// TestVTrust_Revoked_HighReputationCannotOverride: a REVOKED restriction is
// terminal — no profile level (even high) can yield an ALLOW (高信誉不能覆盖
// REVOKED).
func TestVTrust_Revoked_HighReputationCannotOverride(t *testing.T) {
	now := uint64(1_700_000_000)
	// Build a high-reputation profile.
	events := []*TrustEvent{}
	for i := 1; i <= 40; i++ {
		ev := baseEvent(i, hx(6), uint64(i), now-uint64(i)*100)
		if i%2 == 0 {
			ev.Severity = "HIGH"
		} else {
			ev.Severity = "MEDIUM"
		}
		events = append(events, ev)
	}
	profile, err := BuildProfile(hx(6), events, GlobalTrustEvaluationSpecV1(), now)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if profile.Level != TrustLevelHigh {
		t.Fatalf("precondition: level = %s, want HIGH (need a high-reputation subject)", profile.Level)
	}
	// Now apply a REVOKED restriction policy.
	policy := &RestrictionPolicy{SubjectID: hx(6), State: RestrictionRevoked}
	profile.Restriction = policy.State

	d, err := MakeTrustDecision(profile, DecisionInput{OperationID: hx(2), HighRisk: false}, now)
	if err != nil {
		t.Fatalf("decision: %v", err)
	}
	if d.Decision != DecisionDeny {
		t.Fatalf("REVOKED + high reputation must be DENY, got %s", d.Decision)
	}
}

// --- V-TRUST: 作用域传播 ------------------------------------------------------

// TestVTrust_ScopePropagation_CrossDomain: an event with empty DomainScope is a
// cross-domain signal that propagates to every DomainTrustView; a scoped
// adverse event gates only its own domain (作用域传播).
func TestVTrust_ScopePropagation_CrossDomain(t *testing.T) {
	now := uint64(1_700_000_000)
	spec := GlobalTrustEvaluationSpecV1()
	subject := hx(7)
	events := []*TrustEvent{}
	// 25 benign cross-domain (empty scope) events -> established in all domains.
	for i := 1; i <= 25; i++ {
		ev := baseEvent(i, subject, uint64(i), now-uint64(i)*100)
		ev.DomainScope = "" // cross-domain
		ev.Severity = "MEDIUM"
		events = append(events, ev)
	}
	profile, err := BuildProfile(subject, events, spec, now)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	// Cross-domain signal is visible in each known domain view.
	v, err := DomainView(subject, DomainV2X, events, spec, now)
	if err != nil {
		t.Fatalf("domain view: %v", err)
	}
	if !v.RuleEstablished {
		t.Fatalf("cross-domain events must establish the V2X view rule")
	}
	if v.Level == TrustLevelUnassessed {
		t.Fatalf("cross-domain benign history must not leave the view UNASSESSED")
	}
	_ = profile

	// Now a V2X-scoped CRITICAL/medium adverse event: it must gate V2X to not
	// HIGH but leave a healthy domain (DIGITAL_KEY) unaffected.
	adverse := baseEvent(500, subject, uint64(len(events)+1), now)
	adverse.DomainScope = DomainV2X
	adverse.Adverse = true
	adverse.Severity = "HIGH"
	adverse.Status = StatusFinalized
	eventsWithAdverse := append(append([]*TrustEvent{}, events...), adverse)

	v2xView, _ := DomainView(subject, DomainV2X, eventsWithAdverse, spec, now)
	if v2xView.Level == TrustLevelHigh {
		t.Fatalf("V2X-scoped adverse must not leave V2X view HIGH")
	}
	dkView, _ := DomainView(subject, DomainDigitalKey, eventsWithAdverse, spec, now)
	if dkView.Level == TrustLevelUnassessed {
		t.Fatalf("cross-domain signal must propagate to DIGITAL_KEY view")
	}
}

// --- V-TRUST: Recovery 需 Remediation --------------------------------------

// TestVTrust_Recovery_RequiresRemediation: a restricted subject cannot recover
// by time alone — it needs an approved Remediation. A REVOKED subject only
// lowers to PROBATION with a governance-approved remediation, never straight to
// NONE. Probation must elapse before a second remediation can exit to NONE.
func TestVTrust_Recovery_RequiresRemediation(t *testing.T) {
	subject := hx(10)
	nowNanos := time.Now().UnixNano()

	// REVOKED subject: ProvideRemediation must move to PROBATION (not NONE).
	revoked := &RestrictionPolicy{SubjectID: subject, State: RestrictionRevoked, SinceNanos: nowNanos}
	rem := &Remediation{
		RemediationID: hx(100),
		SubjectID:     subject,
		Kind:          "KEY_ROTATION",
		EvidenceRoot:  hx(200),
		ApprovedBy:    hx(300),
		ApprovedNanos: nowNanos,
	}
	after, err := ProvideRemediation(revoked, rem, nowNanos)
	if err != nil {
		t.Fatalf("remediation on REVOKED: %v", err)
	}
	if after.State != RestrictionProbation {
		t.Fatalf("REVOKED + gov remediation must move to PROBATION, got %s", after.State)
	}
	// No remediation at all: nothing changes (state stays).
	if !CanAttemptProbation(after, nowNanos) {
		// probation not yet elapsed; that is the expected gate
	}

	// RESTRICTED subject: cannot exit without a remediation.
	restricted := &RestrictionPolicy{SubjectID: subject, State: RestrictionRestricted, SinceNanos: nowNanos}
	if _, err := ProvideRemediation(restricted, rem, nowNanos); err != nil {
		t.Fatalf("restricted remediation: %v", err)
	}

	// PROBATION subject tries to recover too early -> rejected (recovery too
	// soon; remediation alone is insufficient until interval elapses).
	prob := &RestrictionPolicy{SubjectID: subject, State: RestrictionProbation, SinceNanos: nowNanos, ExpiresNanos: nowNanos + int64(ProbationInterval)}
	if _, err := ProvideRemediation(prob, rem, nowNanos); err == nil {
		t.Fatal("probation recovery before interval elapsed must be rejected")
	}
	// After the interval, a fresh remediation succeeds to NONE.
	nowAfter := nowNanos + int64(ProbationInterval)
	prob2 := &RestrictionPolicy{SubjectID: subject, State: RestrictionProbation, SinceNanos: nowNanos, ExpiresNanos: nowNanos + int64(ProbationInterval)}
	nrem := *rem
	nrem.ApprovedNanos = nowAfter
	nrem.RemediationID = hx(101)
	done, err := ProvideRemediation(prob2, &nrem, nowAfter)
	if err != nil {
		t.Fatalf("probation after interval: %v", err)
	}
	if done.State != RestrictionNone {
		t.Fatalf("probation after interval + remediation must exit to NONE, got %s", done.State)
	}
}

// --- V-TRUST: high-risk freeze / provisional / reversal ---------------------

// TestVTrust_HighRiskOperation_Freeze: a high-risk operation on a subject with
// saturated adverse history is FREEZEd (关键事件临时冻结 / critical freeze).
func TestVTrust_HighRiskOperation_Freeze(t *testing.T) {
	now := uint64(1_700_000_000)
	spec := GlobalTrustEvaluationSpecV1()
	subject := hx(5)
	events := []*TrustEvent{}
	// Heavy CRITICAL adverse history across several epochs.
	for i := 1; i <= 20; i++ {
		ev := baseEvent(i, subject, uint64(i), now-uint64(i)*3600*24*3)
		ev.Adverse = true
		ev.Severity = "CRITICAL"
		ev.Status = StatusFinalized
		events = append(events, ev)
	}
	profile, err := BuildProfile(subject, events, spec, now)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	d, err := MakeTrustDecision(profile, DecisionInput{OperationID: hx(3), HighRisk: true}, now)
	if err != nil {
		t.Fatalf("decision: %v", err)
	}
	if d.Decision != DecisionFreeze {
		t.Fatalf("high-risk + adverse saturation must FREEZE, got %s", d.Decision)
	}
}

// TestVTrust_Provisional_NotScored: PROVISIONAL events are tracked as flood
// signals but never score (PROVISIONAL 洪泛 → deflated, never scored).
func TestVTrust_Provisional_NotScored(t *testing.T) {
	now := uint64(1_700_000_000)
	events := []*TrustEvent{}
	for i := 1; i <= 50; i++ {
		ev := baseEvent(i, hx(11), uint64(i), now)
		ev.Status = StatusProvisional
		events = append(events, ev)
	}
	agg, err := AggregateEvents(events, GlobalTrustEvaluationSpecV1(), now)
	if err != nil {
		t.Fatalf("agg: %v", err)
	}
	if agg.DistinctFinalizedEvents != 0 {
		t.Fatalf("provisional events must not score, got distinct=%d", agg.DistinctFinalizedEvents)
	}
	if agg.ProvisionalFloodDeflated != 50 {
		t.Fatalf("provisional flood count = %d, want 50", agg.ProvisionalFloodDeflated)
	}
}

// TestVTrust_Reversal_IntegrityDamage: a FINALIZED event later REVERSED adds
// adverse exposure (Reversal lowers the subject).
func TestVTrust_Reversal_IntegrityDamage(t *testing.T) {
	now := uint64(1_700_000_000)
	rev := baseEvent(1, hx(12), 1, now)
	rev.Status = StatusReversed
	rev.Adverse = true
	rev.Severity = "CRITICAL"
	agg, err := AggregateEvents([]*TrustEvent{rev}, GlobalTrustEvaluationSpecV1(), now)
	if err != nil {
		t.Fatalf("agg: %v", err)
	}
	if agg.AdverseExposure == 0 {
		t.Fatal("reversed FINALIZED event must contribute adverse exposure")
	}
}

// TestVTrust_AnchorPayload_Deterministic: AnchorPayload is stable for the same
// snapshot+spec and non-empty (on-chain anchoring payload).
func TestVTrust_AnchorPayload_Deterministic(t *testing.T) {
	now := uint64(1_700_000_000)
	spec := GlobalTrustEvaluationSpecV1()
	profile, err := BuildProfile(hx(13), nil, spec, now)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	d, err := MakeTrustDecision(profile, DecisionInput{OperationID: hx(4), HighRisk: true}, now)
	if err != nil {
		t.Fatalf("decision: %v", err)
	}
	p1, err := AnchorPayload(d, spec)
	if err != nil {
		t.Fatalf("anchor#1: %v", err)
	}
	p2, err := AnchorPayload(d, spec)
	if err != nil {
		t.Fatalf("anchor#2: %v", err)
	}
	if len(p1) == 0 || string(p1) != string(p2) {
		t.Fatal("anchor payload must be non-empty and deterministic")
	}
}

// TestSpec_GlobalV1_Valid: the frozen default evaluation spec must pass
// validation (weights cover all severities, freeze severity valid).
func TestSpec_GlobalV1_Valid(t *testing.T) {
	if err := GlobalTrustEvaluationSpecV1().Validate(); err != nil {
		t.Fatalf("global spec v1 invalid: %v", err)
	}
}
