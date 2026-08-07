package trust

// antimanipulation_test.go — §69.5 anti-manipulation guard regression tests.

import (
	"strings"
	"testing"
)

// guardEvent builds a valid FINALIZED/PROVISIONAL TrustEvent with a unique
// 32-byte hex TrustEventID derived from idSeed (hx returns 0x + 64 hex digits).
func guardEvent(idSeed int, sev string, adverse bool, status TrustEventStatus, at uint64) *TrustEvent {
	return &TrustEvent{
		SchemaVersion:  1,
		TrustEventID:   hx(idSeed),
		TrustSubjectID: hx(9000000),
		EventType:      "SETTLEMENT_RESULT",
		Severity:       sev,
		Status:         status,
		EvidenceRoot:   hx(8500000),
		Adverse:        adverse,
		Confidence:     "HIGH",
		OccurredAt:     at,
		Seq:            at,
	}
}

func guardSrc(subj, binding, cap string) SourceIdentity {
	return SourceIdentity{SubjectID: subj, BindingID: binding, CapabilityID: cap}
}

func TestAntiManipulation_ProvisionalFloodGuard(t *testing.T) {
	pol := defaultGuardPolicy()
	pol.MaxProvisionalPerWindow = 3
	var inputs []*GuardInput
	src := guardSrc("subj", "b", "c")
	for i := 0; i < 6; i++ {
		ev := guardEvent(1000+i, "LOW", false, StatusProvisional, uint64(1000+i))
		inputs = append(inputs, &GuardInput{Event: ev, Source: src})
	}
	rep := Screen(inputs, pol)
	if !rep.ProvisionalFloodDetected {
		t.Fatal("expected ProvisionalFloodDetected when PROVISIONAL rows exceed the window limit")
	}
	accepted := 0
	for _, v := range rep.Verdicts {
		if v.Accept {
			accepted++
		}
	}
	if accepted > 3 {
		t.Fatalf("expected at most 3 accepted PROVISIONAL events (window cap), got %d", accepted)
	}
}

func TestAntiManipulation_DuplicateEventIdRejected(t *testing.T) {
	ev := guardEvent(2000, "LOW", false, StatusFinalized, 1000)
	src := guardSrc("s", "b", "c")
	inputs := []*GuardInput{{Event: ev, Source: src}, {Event: ev, Source: src}}
	rep := Screen(inputs, defaultGuardPolicy())
	if rep.Verdicts[0].Accept != true || rep.Verdicts[1].Accept != false {
		t.Fatalf("duplicate id must be accepted once and rejected once, got %+v", rep.Verdicts)
	}
	if !strings.Contains(rep.Verdicts[1].Reason, "Deduplicator") {
		t.Fatalf("reason should cite dedup, got %q", rep.Verdicts[1].Reason)
	}
}

func TestAntiManipulation_SourceNeedsIndependentIdentity(t *testing.T) {
	ev := guardEvent(3000, "LOW", false, StatusFinalized, 1000)
	rep := Screen([]*GuardInput{{Event: ev, Source: guardSrc("s", "", "")}}, defaultGuardPolicy())
	if rep.Verdicts[0].Accept {
		t.Fatal("source without independent Binding/Capability must be rejected")
	}
	if !strings.Contains(rep.Verdicts[0].Reason, "AuthorityVerifier") {
		t.Fatalf("reason should cite the authority verifier, got %q", rep.Verdicts[0].Reason)
	}
}

func TestAntiManipulation_CriticalNeedsHigherAuthority(t *testing.T) {
	ev := guardEvent(4000, "CRITICAL", true, StatusFinalized, 1000)
	rep := Screen([]*GuardInput{{Event: ev, Source: guardSrc("s", "b", "operator")}}, defaultGuardPolicy())
	if rep.Verdicts[0].Accept {
		t.Fatal("CRITICAL event from a non-governance source must be rejected")
	}
	if len(rep.HigherAuthorityMissing) != 1 {
		t.Fatalf("expected one HigherAuthorityMissing, got %v", rep.HigherAuthorityMissing)
	}
	ev2 := guardEvent(4001, "CRITICAL", true, StatusFinalized, 2000)
	rep2 := Screen([]*GuardInput{{Event: ev2, Source: guardSrc("s", "b", "multi-domain-approver")}}, defaultGuardPolicy())
	if !rep2.Verdicts[0].Accept {
		t.Fatal("CRITICAL event from a multi-domain-approver source should be accepted")
	}
}

func TestAntiManipulation_PositiveRateLimited(t *testing.T) {
	pol := defaultGuardPolicy()
	pol.MaxPositiveDeltaPerWindow = 5
	src := guardSrc("s", "b", "c")
	var inputs []*GuardInput
	for i := 0; i < 10; i++ {
		ev := guardEvent(5000+i, "LOW", false, StatusFinalized, uint64(1000+i))
		inputs = append(inputs, &GuardInput{Event: ev, Source: src})
	}
	rep := Screen(inputs, pol)
	if !rep.PositiveRateLimited {
		t.Fatal("expected PositiveRateLimited after one source exceeds the per-window positive cap")
	}
	if len(rep.CorrelatedSources) != 1 {
		t.Fatalf("expected the single farm source to be flagged correlated, got %v", rep.CorrelatedSources)
	}
	if !rep.CollusionSuspected {
		t.Fatal("correlated farming should set CollusionSuspected (CollusionInvestigationService)")
	}
}

func TestAntiManipulation_PoisoningDetected(t *testing.T) {
	pol := defaultGuardPolicy()
	pol.MaxNegativeDeltaPerEvent = 8 // CRITICAL exposure weight is 16 -> flagged
	ev := guardEvent(6000, "CRITICAL", true, StatusFinalized, 1000)
	rep := Screen([]*GuardInput{{Event: ev, Source: guardSrc("s", "b", "multi-domain-approver")}}, pol)
	if !rep.PoisoningFlagged {
		t.Fatal("expected PoisoningFlagged for an adverse event over the negative-delta ceiling")
	}
}

func TestAntiManipulation_IndependentSourcesAreAccepted(t *testing.T) {
	var inputs []*GuardInput
	for i := 0; i < 5; i++ {
		ev := guardEvent(7000+i, "LOW", false, StatusFinalized, uint64(1000+i))
		inputs = append(inputs, &GuardInput{Event: ev, Source: guardSrc(
			// distinct subject per source, unique binding/capability
			hx(700000+i), hx(710000+i), "c",
		)})
	}
	rep := Screen(inputs, defaultGuardPolicy())
	if rep.PositiveRateLimited || rep.CollusionSuspected {
		t.Fatalf("independent distinct sources must not be flagged correlated: %+v", rep)
	}
	for _, v := range rep.Verdicts {
		if !v.Accept {
			t.Fatalf("independent source event should be accepted, got %+v", v)
		}
	}
}
