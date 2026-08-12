package v2x

// location_integrity_test.go — RM2-12A Commit D: provider + hard gate
// (INV-3 / INV-7) unit tests.

import (
	"context"
	"testing"
	"time"
)

func locObs(prov []SensorProvenance, freshness string) LocationObservation {
	return LocationObservation{
		ObservationID: "OBS-1", SubjectID: "SUB-1", PseudonymID: "P-1",
		ProviderID: "synthetic-1", Timestamp: "2026-08-12T00:00:00Z",
		Latitude: 30.52, Longitude: 114.41, SpeedMPS: 15,
		HeadingDeg: 90, AccelerationMPS2: 0, YawRateRadPS: 0,
		UncertaintyM: 2, Freshness: freshness, Provenance: prov,
	}
}

func windowOK() []TrajectoryPoint {
	t0 := time.Date(2026, 8, 12, 10, 0, 0, 0, time.UTC)
	return []TrajectoryPoint{
		{Timestamp: t0, Latitude: 30.5200000, Longitude: 114.4100000, SpeedMPS: 15, HeadingDeg: 90},
		{Timestamp: t0.Add(1 * time.Second), Latitude: 30.5200100, Longitude: 114.4100120, SpeedMPS: 15, HeadingDeg: 90},
		{Timestamp: t0.Add(2 * time.Second), Latitude: 30.5200200, Longitude: 114.4100240, SpeedMPS: 15, HeadingDeg: 90},
	}
}

// INV-3 — UNTRUSTED observation must never become quorum-eligible: gate gives
// weight 0 and not countable.
func TestIntegrityGate_INV3_UntrustedNeverCountable(t *testing.T) {
	for _, risk := range []EventRiskClass{EventRiskR1Normal, EventRiskR2HighImpact} {
		g := ApplyIntegrityGate(LocationUntrusted, risk)
		if g.Countable || g.WeightFactor != 0 {
			t.Fatalf("INV-3: UNTRUSTED + %s must be DO_NOT_COUNT (weight 0, not countable), got %+v", risk, g)
		}
	}
	// Even a HIGH reputation can never override the hard gate (INV-4 is 12C,
	// but the gate contract already forbids counting).
	if g := ApplyIntegrityGate(LocationUntrusted, EventRiskR1Normal); g.WeightFactor != 0 {
		t.Fatalf("INV-3: weight must be 0, got %v", g.WeightFactor)
	}
}

// INV-7 — R2 high-impact event with DEGRADED/SUSPECT source: broadcastable
// (report) but NOT quorum-eligible (no influence on global fact).
func TestIntegrityGate_INV7_R2NotQuorum(t *testing.T) {
	for _, st := range []LocationIntegrityState{LocationDegraded, LocationSuspect} {
		g := ApplyIntegrityGate(st, EventRiskR2HighImpact)
		if g.Countable {
			t.Fatalf("INV-7: %s + R2 must NOT be quorum-eligible, got %+v", st, g)
		}
		// Broadcast still possible (weight > 0 for expression, not counting).
		if g.WeightFactor <= 0 {
			t.Fatalf("INV-7: %s + R2 should retain non-zero expression weight, got %+v", st, g)
		}
	}
	// R1 + DEGRADED: reduced but countable.
	g1 := ApplyIntegrityGate(LocationDegraded, EventRiskR1Normal)
	if !g1.Countable || g1.WeightFactor != 0.5 {
		t.Fatalf("R1+DEGRADED must be reduced countable, got %+v", g1)
	}
	// SUSPECT + R1: auxiliary only.
	g2 := ApplyIntegrityGate(LocationSuspect, EventRiskR1Normal)
	if g2.Countable || g2.WeightFactor != 0.25 {
		t.Fatalf("SUSPECT+R1 must be auxiliary-only, got %+v", g2)
	}
	// TRUSTED: full weight.
	g3 := ApplyIntegrityGate(LocationTrusted, EventRiskR1Normal)
	if !g3.Countable || g3.WeightFactor != 1.0 {
		t.Fatalf("TRUSTED must be full weight, got %+v", g3)
	}
}

// Provider: normal independent-source observation ⇒ TRUSTED (with honesty:
// synthetic provider labels Simulated=true).
func TestSyntheticProvider_NormalTrusted(t *testing.T) {
	prov := []SensorProvenance{sampleGNSS("ROOT-A"), sampleIMU("ROOT-B")}
	out, err := NewSyntheticProvider("synth-1").Evaluate(context.Background(), locObs(prov, FreshnessFresh), windowOK(), TrajectoryParams{})
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if !out.Simulated {
		t.Fatal("SYNTHETIC provider must label Simulated=true")
	}
	if out.State != LocationTrusted {
		t.Fatalf("independent domains + plausible trajectory must be TRUSTED, got %s (%v)", out.State, out.Reasons)
	}
	if out.DistinctFailureDomains != 2 {
		t.Fatalf("expected 2 failure domains, got %d", out.DistinctFailureDomains)
	}
	if len(out.SensorConsistencyDigest) != 64 || len(out.TrajectoryDigest) != 64 {
		t.Fatal("digests must be 64 hex")
	}
}

// Provider: expired freshness ⇒ UNTRUSTED (INV-3 upstream).
func TestSyntheticProvider_ExpiredUntrusted(t *testing.T) {
	prov := []SensorProvenance{sampleGNSS("ROOT-A"), sampleIMU("ROOT-B")}
	out, _ := NewSyntheticProvider("synth-1").Evaluate(context.Background(), locObs(prov, FreshnessExpired), windowOK(), TrajectoryParams{})
	if out.State != LocationUntrusted {
		t.Fatalf("expired freshness must be UNTRUSTED, got %s", out.State)
	}
	if g := ApplyIntegrityGate(out.State, EventRiskR2HighImpact); g.Countable {
		t.Fatal("expired source must not be countable")
	}
}

// Provider: S1 forged GNSS jump (trajectory implausible) ⇒ UNTRUSTED.
func TestSyntheticProvider_S1_GNSSJumpUntrusted(t *testing.T) {
	prov := []SensorProvenance{sampleGNSS("ROOT-A"), sampleIMU("ROOT-B")}
	w := windowOK()
	w[1].Latitude = 30.5300000 // forged 1.1km jump in 1s
	out, _ := NewSyntheticProvider("synth-1").Evaluate(context.Background(), locObs(prov, FreshnessFresh), w, TrajectoryParams{})
	if out.State != LocationUntrusted {
		t.Fatalf("S1 forged jump must be UNTRUSTED, got %s (%v)", out.State, out.Reasons)
	}
}

// Provider: S3 same-provider GNSS+IMU (internally consistent) ⇒ capped at
// SUSPECT — never TRUSTED from a single failure domain.
func TestSyntheticProvider_S3_SameProviderCap(t *testing.T) {
	prov := []SensorProvenance{sampleGNSS("ROOT-S3"), sampleIMU("ROOT-S3")}
	out, _ := NewSyntheticProvider("synth-1").Evaluate(context.Background(), locObs(prov, FreshnessFresh), windowOK(), TrajectoryParams{})
	if out.State == LocationTrusted {
		t.Fatalf("S3: single failure domain must never be TRUSTED, got %s (%v)", out.State, out.Reasons)
	}
	if out.DistinctFailureDomains != 1 {
		t.Fatalf("S3: expected 1 domain, got %d", out.DistinctFailureDomains)
	}
}

// Provider: S4 whole-provider compromise ⇒ capped at SUSPECT (internal
// consistency cannot prove physical truth).
func TestSyntheticProvider_S4_WholeProviderCap(t *testing.T) {
	all := []SensorProvenance{
		sampleGNSS("ROOT-S4"), sampleIMU("ROOT-S4"),
		{SourceType: SourceWheelSpeed, ProviderID: "prov-s4", TrustDomain: "td-s4",
			SensorRoot: "ROOT-S4", CollectionPath: "bus/wheel", DerivationRoot: "alg-s4",
			AttestationState: string(AttestationSoftware), ObservedAt: "2026-08-12T00:00:00Z",
			Freshness: FreshnessFresh, Simulated: false},
	}
	out, _ := NewSyntheticProvider("synth-1").Evaluate(context.Background(), locObs(all, FreshnessFresh), windowOK(), TrajectoryParams{})
	if out.State == LocationTrusted {
		t.Fatalf("S4: whole-provider must never be TRUSTED, got %s", out.State)
	}
	if out.DistinctFailureDomains != 1 {
		t.Fatalf("S4: expected 1 domain, got %d", out.DistinctFailureDomains)
	}
}

// Provider: no provenance at all ⇒ DEGRADED (not trusted, honest).
func TestSyntheticProvider_NoProvenanceDegraded(t *testing.T) {
	out, _ := NewSyntheticProvider("synth-1").Evaluate(context.Background(), locObs(nil, FreshnessFresh), windowOK(), TrajectoryParams{})
	if out.State != LocationDegraded {
		t.Fatalf("no provenance must be DEGRADED, got %s (%v)", out.State, out.Reasons)
	}
}
