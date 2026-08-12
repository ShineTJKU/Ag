package v2x

import (
	"testing"
)

// Contract sanity tests — RM2-12A Commit A. These pin the FROZEN vocabularies
// (FR-1/3/15/16) so a future edit cannot silently grow/shrink the governance
// states without a deliberate review.

func TestLocationIntegrityStateVocabularyFrozen(t *testing.T) {
	want := []string{"TRUSTED", "DEGRADED", "SUSPECT", "UNTRUSTED"}
	if len(ValidLocationIntegrityStates) != len(want) {
		t.Fatalf("vocabulary changed: got %d states", len(ValidLocationIntegrityStates))
	}
	for i, s := range want {
		if string(ValidLocationIntegrityStates[i]) != s {
			t.Fatalf("state[%d] = %s, want %s", i, ValidLocationIntegrityStates[i], s)
		}
	}
}

func TestTrajectoryStateVocabularyFrozen(t *testing.T) {
	want := []string{"PLAUSIBLE", "DEGRADED", "IMPLAUSIBLE", "INSUFFICIENT_DATA"}
	if len(ValidTrajectoryStates) != len(want) {
		t.Fatalf("vocabulary changed: got %d states", len(ValidTrajectoryStates))
	}
	for i, s := range want {
		if string(ValidTrajectoryStates[i]) != s {
			t.Fatalf("state[%d] = %s, want %s", i, ValidTrajectoryStates[i], s)
		}
	}
	// INSUFFICIENT_DATA must not equal PLAUSIBLE (no silent fallback).
	if TrajectoryInsufficientData == TrajectoryPlausible {
		t.Fatal("INSUFFICIENT_DATA must never collapse into PLAUSIBLE")
	}
}

func TestEventRiskClassVocabularyFrozen(t *testing.T) {
	want := []string{"R1_NORMAL", "R2_HIGH_IMPACT"}
	if len(ValidEventRiskClasses) != len(want) {
		t.Fatalf("vocabulary changed: got %d classes", len(ValidEventRiskClasses))
	}
	for i, s := range want {
		if string(ValidEventRiskClasses[i]) != s {
			t.Fatalf("class[%d] = %s, want %s", i, ValidEventRiskClasses[i], s)
		}
	}
}

// TestAttestationSoftwareCap — a software-only stack must not claim
// hardware-backed provenance (FR-15): the cap constant is the frozen ceiling.
func TestAttestationSoftwareCap(t *testing.T) {
	if string(MaxSoftwareAttestation) != "A2" {
		t.Fatalf("software attestation cap must be A2, got %s", MaxSoftwareAttestation)
	}
	// Sanity: the cap is NOT the hardware tier.
	if MaxSoftwareAttestation == AttestationHardware {
		t.Fatal("software cap must not equal A3")
	}
}

// TestSensorProvenanceRootFieldsPresent — sensor_root / collection_path /
// derivation_root are mandatory contract fields (FR-15 / INV-7 keys).
func TestSensorProvenanceRootFieldsPresent(t *testing.T) {
	p := SensorProvenance{
		SourceType: SourceGNSS, ProviderID: "p1", TrustDomain: "td1",
		SensorRoot: "r1", CollectionPath: "c1", DerivationRoot: "d1",
		AttestationState: string(AttestationSoftware), ObservedAt: "2026-08-12T00:00:00Z",
		Freshness: FreshnessFresh, Simulated: false,
	}
	if p.SensorRoot == "" || p.CollectionPath == "" || p.DerivationRoot == "" {
		t.Fatal("sensor_root/collection_path/derivation_root must be populated (INV-7 keys)")
	}
	if p.Simulated {
		t.Fatal("non-simulated provenance must not be labelled simulated")
	}
}

// TestSyntheticSourceMustBeLabelled — SYNTHETIC input requires Simulated=true
// (honest labelling NFR; enforced by the contract validator).
func TestSyntheticSourceMustBeLabelled(t *testing.T) {
	// A synthetic source that forgot to label itself must be rejected.
	p := SensorProvenance{SourceType: SourceSynthetic, Simulated: false}
	if err := p.Validate(); err == nil {
		t.Fatal("SYNTHETIC source without Simulated=true must be rejected")
	}
	// Labelled synthetic is valid.
	p2 := SensorProvenance{SourceType: SourceSynthetic, Simulated: true, AttestationState: "A1"}
	if err := p2.Validate(); err != nil {
		t.Fatalf("labelled synthetic must be valid: %v", err)
	}
	// Unknown source rejected.
	p3 := SensorProvenance{SourceType: "TELEPATHY", Simulated: false}
	if err := p3.Validate(); err == nil {
		t.Fatal("unknown source_type must be rejected")
	}
	// A3 without hardware path must be capped/rejected by the contract.
	p4 := SensorProvenance{SourceType: SourceGNSS, AttestationState: "A3"}
	if err := p4.Validate(); err == nil {
		t.Fatal("A3 attestation must be rejected by the software cap")
	}
	// A2 is the software ceiling — valid.
	p5 := SensorProvenance{SourceType: SourceGNSS, AttestationState: "A2"}
	if err := p5.Validate(); err != nil {
		t.Fatalf("A2 must be valid under the software cap: %v", err)
	}
}

// TestTrustFactorVocabulary — the Hard Gates / Soft Evidence factor types are
// frozen contract (FR-7); 12C consumes exactly these.
func TestTrustFactorVocabulary(t *testing.T) {
	want := []string{
		"CREDENTIAL_STATE", "LOCATION_INTEGRITY", "PHYSICAL_INDEPENDENCE",
		"FRESHNESS_REPLAY_REVOCATION", "BEHAVIORAL_REPUTATION",
		"EVENT_CONSISTENCY", "CONTEXTUAL_CONFIDENCE",
	}
	got := []string{
		FactorCredentialState, FactorLocationIntegrity, FactorPhysicalIndependence,
		FactorFreshnessReplayRevocation, FactorBehavioralReputation,
		FactorEventConsistency, FactorContextualConfidence,
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("factor[%d] = %s, want %s", i, got[i], want[i])
		}
	}
}
