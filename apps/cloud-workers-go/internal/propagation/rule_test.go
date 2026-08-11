package propagation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// defaultMatrix mirrors the seeded risk_propagation_rules from up93.
func defaultMatrix() []Rule {
	return []Rule{
		{RuleID: "prop-gw-fork-ota", SourceDomain: DomainGateway, SourceEventType: EventControlFork, TargetDomain: DomainOTA, TargetEffect: EffectFreeze, ScopeSelector: "*"},
		{RuleID: "prop-gw-fork-dk", SourceDomain: DomainGateway, SourceEventType: EventControlFork, TargetDomain: DomainDK, TargetEffect: EffectFreeze, ScopeSelector: "*"},
		{RuleID: "prop-gw-fork-v2x", SourceDomain: DomainGateway, SourceEventType: EventControlFork, TargetDomain: DomainV2X, TargetEffect: EffectFreeze, ScopeSelector: "*"},
		{RuleID: "prop-dk-comp-dk", SourceDomain: DomainDK, SourceEventType: EventDeviceCompromise, TargetDomain: DomainDK, TargetEffect: EffectFreeze, ScopeSelector: "*"},
		{RuleID: "prop-v2x-mal-v2x", SourceDomain: DomainV2X, SourceEventType: EventV2XMalicious, TargetDomain: DomainV2X, TargetEffect: EffectLowerTrust, ScopeSelector: "*"},
	}
}

func TestExpand_GatewayFork_ThreeDomains(t *testing.T) {
	ev := PropagationEvent{EventID: "ev-gw-1", SourceDomain: DomainGateway, SourceEventType: EventControlFork, AffectedObjectID: "gw-1"}
	got := Expand(ev, defaultMatrix())
	if len(got) != 3 {
		t.Fatalf("gateway fork must expand to 3 targets, got %d", len(got))
	}
	wantDomains := map[string]Effect{DomainOTA: EffectFreeze, DomainDK: EffectFreeze, DomainV2X: EffectFreeze}
	seen := map[string]Effect{}
	for _, r := range got {
		seen[r.TargetDomain] = r.TargetEffect
	}
	for d, eff := range wantDomains {
		if seen[d] != eff {
			t.Errorf("target domain %s effect = %v, want %v", d, seen[d], eff)
		}
	}
}

func TestExpand_DKCompromise_OnlyDK(t *testing.T) {
	ev := PropagationEvent{EventID: "ev-dk-1", SourceDomain: DomainDK, SourceEventType: EventDeviceCompromise, AffectedObjectID: "dev-1"}
	got := Expand(ev, defaultMatrix())
	if len(got) != 1 {
		t.Fatalf("DK compromise must expand to exactly 1 target (DK), got %d", len(got))
	}
	if got[0].TargetDomain != DomainDK || got[0].TargetEffect != EffectFreeze {
		t.Fatalf("DK compromise target = %s/%v, want DK/FREEZE (bounded: unrelated OTA/V2X unaffected)",
			got[0].TargetDomain, got[0].TargetEffect)
	}
}

func TestExpand_V2XMalicious_OnlyV2X(t *testing.T) {
	ev := PropagationEvent{EventID: "ev-v2x-1", SourceDomain: DomainV2X, SourceEventType: EventV2XMalicious, AffectedObjectID: "v2x-9"}
	got := Expand(ev, defaultMatrix())
	if len(got) != 1 {
		t.Fatalf("V2X malicious must expand to exactly 1 target (V2X), got %d", len(got))
	}
	if got[0].TargetDomain != DomainV2X || got[0].TargetEffect != EffectLowerTrust {
		t.Fatalf("V2X malicious target = %s/%v, want V2X/LOWER_TRUST (bounded: OTA supplier / DK owner unaffected)",
			got[0].TargetDomain, got[0].TargetEffect)
	}
}

func TestExpand_UnrelatedSourceProducesNothing(t *testing.T) {
	// An event type that has NO row in the matrix must generate nothing (fail
	// closed: never default to a universal reputation penalty).
	ev := PropagationEvent{EventID: "ev-x-1", SourceDomain: DomainV2X, SourceEventType: "UNKNOWN_EVENT", AffectedObjectID: "v2x"}
	if got := Expand(ev, defaultMatrix()); len(got) != 0 {
		t.Fatalf("undefined event must generate no requirement, got %d", len(got))
	}
}

func TestFreezeObject_DomainScoped(t *testing.T) {
	if got := freezeObject(DomainOTA, "gw-1"); got != "OTA:gw-1" {
		t.Fatalf("freezeObject(OTA, gw-1) = %q, want OTA:gw-1", got)
	}
	if got := freezeObject(DomainDK, "dev-1"); got != "DK:dev-1" {
		t.Fatalf("freezeObject(DK, dev-1) = %q, want DK:dev-1", got)
	}
}

// TestEngineSourceContainsNoDirectAuthoritativeUpdate is the codified
// "no-direct-update" acceptance (RTM R702 / RM2-D2 §75): the propagation engine
// must ONLY GENERATE TransitionRequirements and delegate to the 06B executor. It
// must not contain a raw UPDATE/DELETE against any authoritative OTA/DK/V2X
// table. The e2e/evidence also greps this; the test locks the invariant.
func TestEngineSourceContainsNoDirectAuthoritativeUpdate(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	engineSrc, err := os.ReadFile(filepath.Join(dir, "engine.go"))
	if err != nil {
		t.Fatalf("read engine.go: %v", err)
	}
	src := string(engineSrc)
	forbidden := []string{
		"UPDATE domain_capability_epochs",
		"DELETE FROM domain_capability_epochs",
		"UPDATE v2x_reputation",
		"DELETE FROM v2x_reputation",
		"UPDATE dk_",
		"UPDATE ota_",
		"UPDATE v2x_",
	}
	for _, f := range forbidden {
		if strings.Contains(src, f) {
			t.Errorf("engine.go must NOT contain a direct authoritative-state write %q (engine only GENERATES requirements; the 06B executor owns the transition)", f)
		}
	}
}
