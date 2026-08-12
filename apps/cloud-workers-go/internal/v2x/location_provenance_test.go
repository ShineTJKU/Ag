package v2x

import (
	"reflect"
	"strings"
	"testing"
)

// ---- Commit B tests: sensor_consistency_digest (FR-2) + provenance
// independence (INV-7 / FR-15, S3/S4 semantics).

func sampleGNSS(root string) SensorProvenance {
	return SensorProvenance{
		SourceType: SourceGNSS, ProviderID: "prov-gnss", TrustDomain: "td-" + root,
		SensorRoot: root, CollectionPath: "bus/gnss", DerivationRoot: "alg-gnss",
		AttestationState: string(AttestationSoftware), ObservedAt: "2026-08-12T00:00:00Z",
		Freshness: FreshnessFresh, Simulated: false,
	}
}

func sampleIMU(root string) SensorProvenance {
	return SensorProvenance{
		SourceType: SourceIMU, ProviderID: "prov-imu", TrustDomain: "td-" + root,
		SensorRoot: root, CollectionPath: "bus/imu", DerivationRoot: "alg-imu",
		AttestationState: string(AttestationSoftware), ObservedAt: "2026-08-12T00:00:00Z",
		Freshness: FreshnessFresh, Simulated: false,
	}
}

// TestConsistencyDigest_Deterministic — same inputs ⇒ same digest
// (restart/replay determinism, 12A-06 T12).
func TestConsistencyDigest_Deterministic(t *testing.T) {
	in := []SensorProvenance{sampleGNSS("R-A"), sampleIMU("R-B")}
	rules := []string{"CROSS_SENSOR_GNSS_IMU", "MAX_SPEED"}
	d1 := ConsistencyDigest(in, rules, LocationTrusted)
	d2 := ConsistencyDigest(in, rules, LocationTrusted)
	if d1 != d2 {
		t.Fatalf("digest must be deterministic: %s vs %s", d1, d2)
	}
	if len(d1) != 64 || !isHex(d1) {
		t.Fatalf("digest must be 64 hex chars, got %q", d1)
	}
	// Ordering of the provenance slice must not change the digest.
	reversed := []SensorProvenance{in[1], in[0]}
	if ConsistencyDigest(reversed, rules, LocationTrusted) != d1 {
		t.Fatal("digest must be canonical across slice order")
	}
}

// TestConsistencyDigest_DomainSeparated — a different state or a different
// rule set yields a different digest (the digest commits to what ran).
func TestConsistencyDigest_DomainSeparated(t *testing.T) {
	in := []SensorProvenance{sampleGNSS("R-A"), sampleIMU("R-B")}
	dTrusted := ConsistencyDigest(in, []string{"CROSS_SENSOR"}, LocationTrusted)
	dUntrusted := ConsistencyDigest(in, []string{"CROSS_SENSOR"}, LocationUntrusted)
	if dTrusted == dUntrusted {
		t.Fatal("state must be committed to the digest (domain separation)")
	}
	dOtherRules := ConsistencyDigest(in, []string{"CROSS_SENSOR", "EXTRA"}, LocationTrusted)
	if dTrusted == dOtherRules {
		t.Fatal("rule set must be committed to the digest")
	}
}

// TestConsistencyDigest_NoRawValues — the digest commits provenance metadata
// (roots, freshness, attestation) — never raw kinematic sample values. The
// observation contract carries no raw IMU/wheel/steering sample fields
// (structure assertion at the type level).
func TestConsistencyDigest_NoRawValues(t *testing.T) {
	// LocationObservation has NO field that could carry raw IMU/wheel/steering
	// samples: only the normalized kinematic summary + provenance + digests.
	// This is a compile-time-level contract check via reflection of exported
	// field names (privacy NFR / 12A-06 "摘要不可逆性").
	forbidden := []string{"imu", "wheel", "steering", "raw", "sample", "gyro", "accel"}
	// (acceleration_mps2 is a normalized summary field, allowed; the check is
	// for RAW sample collection fields.)
	allowlist := map[string]bool{"accelerationmps2": true}
	typ := reflect.TypeOf(LocationObservation{})
	for i := 0; i < typ.NumField(); i++ {
		f := strings.ToLower(typ.Field(i).Name)
		for _, bad := range forbidden {
			if strings.Contains(f, bad) && !allowlist[f] {
				t.Fatalf("LocationObservation must not expose raw sensor field %q (privacy: digest-only outbound)", typ.Field(i).Name)
			}
		}
	}
}

func isHex(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// TestProvenanceIndependence_S3_SameProviderFalsification — GNSS+IMU from the
// SAME sensor_root are ONE failure domain: internally consistent values are
// NOT independent corroboration (INV-7 / S3). This is the paper anchor:
// Sensor Consistency ≠ Sensor Independence.
func TestProvenanceIndependence_S3_SameProviderFalsification(t *testing.T) {
	same := []SensorProvenance{sampleGNSS("ROOT-1"), sampleIMU("ROOT-1")}
	res := AssessProvenanceIndependence(same)
	if res.DistinctFailureDomains != 1 {
		t.Fatalf("S3: same-root GNSS+IMU must be ONE failure domain, got %d", res.DistinctFailureDomains)
	}
	if res.PseudoIndependentSources != 1 {
		t.Fatalf("S3: one source must be flagged pseudo-independent, got %d", res.PseudoIndependentSources)
	}
	if IsPseudoIndependent(sampleGNSS("ROOT-1"), sampleIMU("ROOT-1")) != true {
		t.Fatal("same-root pair must be pseudo-independent")
	}
}

// TestProvenanceIndependence_IndependentDomains — GNSS (root A) + IMU (root B)
// are two independent domains (real cross-validation candidate).
func TestProvenanceIndependence_IndependentDomains(t *testing.T) {
	ind := []SensorProvenance{sampleGNSS("ROOT-A"), sampleIMU("ROOT-B")}
	res := AssessProvenanceIndependence(ind)
	if res.DistinctFailureDomains != 2 {
		t.Fatalf("independent roots must yield 2 failure domains, got %d", res.DistinctFailureDomains)
	}
	if res.PseudoIndependentSources != 0 {
		t.Fatalf("no pseudo-independence expected, got %d", res.PseudoIndependentSources)
	}
}

// TestProvenanceIndependence_S4_WholeProvider — all sources from one provider
// collapse to one failure domain even if values are internally consistent
// (whole-provider compromise cannot be masked by internal consistency).
func TestProvenanceIndependence_S4_WholeProvider(t *testing.T) {
	all := []SensorProvenance{
		sampleGNSS("ROOT-S4"), sampleIMU("ROOT-S4"),
		{SourceType: SourceWheelSpeed, ProviderID: "prov-s4", TrustDomain: "td-s4",
			SensorRoot: "ROOT-S4", CollectionPath: "bus/wheel", DerivationRoot: "alg-s4",
			AttestationState: string(AttestationSoftware), ObservedAt: "2026-08-12T00:00:00Z",
			Freshness: FreshnessFresh, Simulated: false},
		{SourceType: SourceYawRate, ProviderID: "prov-s4", TrustDomain: "td-s4",
			SensorRoot: "ROOT-S4", CollectionPath: "bus/yaw", DerivationRoot: "alg-s4",
			AttestationState: string(AttestationSoftware), ObservedAt: "2026-08-12T00:00:00Z",
			Freshness: FreshnessFresh, Simulated: false},
	}
	res := AssessProvenanceIndependence(all)
	if res.DistinctFailureDomains != 1 {
		t.Fatalf("S4: whole-provider set must be ONE failure domain, got %d", res.DistinctFailureDomains)
	}
	// Paper boundary: internal consistency cannot prove physical truth here.
	if res.DistinctFailureDomains >= res.SourceCount {
		t.Fatal("S4: internal consistency must NOT be represented as independence")
	}
}

// TestFailureDomainKey — the 12C evidence-graph sensor-dimension key is stable.
func TestFailureDomainKey(t *testing.T) {
	p := sampleGNSS("R-KEY")
	k := FailureDomainKey(p)
	for _, want := range []string{"sensor_root=R-KEY", "trust_domain=td-R-KEY", "derivation_root=alg-gnss"} {
		if !strings.Contains(k, want) {
			t.Fatalf("FailureDomainKey missing %q: %s", want, k)
		}
	}
}
