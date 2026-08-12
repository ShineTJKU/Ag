package v2x

// diversity_settlement_test.go — RM2-12C Commit 1 tests: hard gates (INV-4),
// event state lattice (FR-9), diversity quorum (INV-5).

import "testing"

func saValid() SourceAssessment {
	return SourceAssessment{CredentialValid: true, LocationIntegrityState: LocationTrusted,
		PhysicalRootResolved: true}
}

// INV-4 — a HIGH reputation can never override a hard gate failure.
func TestSettle_INV4_HardGateBeatsHighReputation(t *testing.T) {
	// Credential INVALID but max soft evidence (reputation 1.0).
	srcs := []SourceAssessment{{CredentialValid: false, LocationIntegrityState: LocationTrusted, PhysicalRootResolved: true}}
	soft := []SoftEvidence{{BehavioralReputation: 1.0, EventConsistency: 1.0, ContextualConfidence: 1.0}}
	res := SettleEvent("E-1", srcs, soft, []string{"root:A"}, false, 0.5)
	if res.State != EventUnverified {
		t.Fatalf("INV-4: credential-invalid must DROP (no quorum), got %s", res.State)
	}
	if len(res.HardGateFailures) != 1 || res.HardGateFailures[0] != "CREDENTIAL_INVALID_DROP" {
		t.Fatalf("INV-4: expected CREDENTIAL_INVALID_DROP, got %v", res.HardGateFailures)
	}
	// Location UNTRUSTED with high reputation — still DO_NOT_COUNT.
	srcs2 := []SourceAssessment{{CredentialValid: true, LocationIntegrityState: LocationUntrusted, PhysicalRootResolved: true}}
	res2 := SettleEvent("E-2", srcs2, soft, []string{"root:A"}, false, 0.5)
	if res2.State != EventUnverified {
		t.Fatalf("INV-4: UNTRUSTED must DO_NOT_COUNT regardless of reputation, got %s", res2.State)
	}
	if res2.HardGateFailures[0] != "INV3_LOCATION_UNTRUSTED_DO_NOT_COUNT" {
		t.Fatalf("expected INV3_LOCATION_UNTRUSTED_DO_NOT_COUNT, got %v", res2.HardGateFailures)
	}
}

// INV-5 — one failure domain cannot independently confirm an event.
func TestSettle_INV5_SingleDomainCannotConfirm(t *testing.T) {
	srcs := []SourceAssessment{saValid(), saValid()} // two sources, ONE domain key
	soft := []SoftEvidence{{BehavioralReputation: 0.9, EventConsistency: 0.9, ContextualConfidence: 0.9},
		{BehavioralReputation: 0.9, EventConsistency: 0.9, ContextualConfidence: 0.9}}
	res := SettleEvent("E-1", srcs, soft, []string{"sensor_root:S1", "sensor_root:S1"}, false, 0.5)
	if res.State != EventTentative {
		t.Fatalf("INV-5: same-domain sources must stay TENTATIVE, got %s", res.State)
	}
	if res.DistinctFailureDomains != 1 {
		t.Fatalf("INV-5: expected 1 domain, got %d", res.DistinctFailureDomains)
	}
}

// FR-8 — two failure-domain-separated sources with enough soft weight confirm.
func TestSettle_FR8_TwoDomainsConfirm(t *testing.T) {
	srcs := []SourceAssessment{saValid(), saValid()}
	soft := []SoftEvidence{{BehavioralReputation: 0.8, EventConsistency: 0.8, ContextualConfidence: 0.8},
		{BehavioralReputation: 0.8, EventConsistency: 0.8, ContextualConfidence: 0.8}}
	res := SettleEvent("E-1", srcs, soft, []string{"sensor_root:S1", "sensor_root:S2"}, false, 0.5)
	if res.State != EventConfirmed {
		t.Fatalf("FR-8: 2 domains + high soft weight must CONFIRM, got %s (%v)", res.State, res.Reasons)
	}
	if res.DistinctFailureDomains != 2 {
		t.Fatalf("expected 2 domains, got %d", res.DistinctFailureDomains)
	}
}

// FR-9 — compatible mapping from legacy decisions.
func TestSettle_FR9_LegacyMapping(t *testing.T) {
	cases := map[string]EventState{
		"CONFIRMED": EventConfirmed, "CANDIDATE": EventTentative,
		"EXPIRED": EventDisputed, "DENY": EventDisputed, "REJECTED": EventDisputed,
		"WEIRD": EventUnverified,
	}
	for legacy, want := range cases {
		if got := MapLegacyDecisionToEventState(legacy); got != want {
			t.Fatalf("legacy %q must map to %s, got %s", legacy, want, got)
		}
	}
}

// FR-12 — data-centric conflict ⇒ DISPUTED even with passing sources.
func TestSettle_FR12_DataConflictDisputed(t *testing.T) {
	srcs := []SourceAssessment{saValid(), saValid()}
	soft := []SoftEvidence{{BehavioralReputation: 0.9, EventConsistency: 0.1, ContextualConfidence: 0.5},
		{BehavioralReputation: 0.9, EventConsistency: 0.1, ContextualConfidence: 0.5}}
	res := SettleEvent("E-1", srcs, soft, []string{"sensor_root:S1", "sensor_root:S2"}, true, 0.5)
	if res.State != EventDisputed {
		t.Fatalf("FR-12: data conflict must DISPUTE, got %s", res.State)
	}
}

// Hard gate: suspended root → DO_NOT_COUNT even when credential valid.
func TestSettle_RootSuspendedDoNotCount(t *testing.T) {
	srcs := []SourceAssessment{saValid(), {CredentialValid: true, LocationIntegrityState: LocationTrusted,
		PhysicalRootResolved: true, PhysicalRootSuspended: true}}
	res := SettleEvent("E-1", srcs, []SoftEvidence{{BehavioralReputation: 0.9, EventConsistency: 0.9, ContextualConfidence: 0.9},
		{BehavioralReputation: 0.9, EventConsistency: 0.9, ContextualConfidence: 0.9}},
		[]string{"root:A", "root:A"}, false, 0.5)
	if res.State != EventTentative {
		t.Fatalf("suspended root source must not count (single domain left), got %s", res.State)
	}
}
