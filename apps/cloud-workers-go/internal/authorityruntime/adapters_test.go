package authorityruntime

// Tests for the AuthorityRuntime ports/adapters (G3-WIRING / §100.1·§100.2·§100.3).
// The OTA adapter tests prove the §20 gates are forwarded to the
// packages/otaupgrade spec library and that the adapter is fail-closed on
// missing authority inputs. The V2X / Trust adapter tests freeze the canonical
// (post-DEG-1) evaluation bands so any regressions are caught at the boundary.

import (
	"strings"
	"testing"

	"aegisdrive/otaupgrade"
)

func hx(v int) string { return "0x" + strings.Repeat("ff", 32) }

// testPermit2 builds a minimal ISSUED permit bound to a gateway with a frozen
// identity snapshot and a manifest commit so the §20.2/§20.3 gates can ALLOW
// when all checks hold.
func testPermit2(t *testing.T, permitID, gatewayBindingID string, now uint64) *otaupgrade.UpgradePermit {
	t.Helper()
	return &otaupgrade.UpgradePermit{
		PermitID:               permitID,
		GatewayBindingID:       gatewayBindingID,
		Status:                 otaupgrade.PermitIssued,
		ReleaseID:              "REL-TEST-1",
		ManifestHash:           "sha256:" + hx(1),
		LegitimacySnapshotRoot: hx(0),
		ValidUntil:             now + 3600,
	}
}

func TestUpgradeAdapter_VerifyAcceptPreconditions_Forwards_AllowsHealthyPermit(t *testing.T) {
	a := NewUpgradeAdapter()
	now := uint64(1_000_000)
	perm := testPermit2(t, "P-1", "GW-B", now)
	per := otaupgrade.AcceptRecheckInput{
		Permit:                  perm,
		Now:                     now,
		LatestPermitStatus:      otaupgrade.PermitIssued,
		CurrentGatewayBindingID: "GW-B",
		GatewayBindingActive:    true,
		Identity:                &otaupgrade.IdentitySnapshot{LegitimacySnapshotID: hx(0), TrustEventRoot: hx(1)},
	}
	got, err := a.VerifyAcceptPreconditions(&per)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if !got.Allow {
		t.Fatalf("expected §20.2 ALLOW for healthy permit, got %+v", got)
	}
}

func TestUpgradeAdapter_VerifyAcceptPreconditions_DeniesReplacedBinding(t *testing.T) {
	a := NewUpgradeAdapter()
	now := uint64(1_000_000)
	perm := testPermit2(t, "P-1", "GW-B", now)
	per := otaupgrade.AcceptRecheckInput{
		Permit:                  perm,
		Now:                     now,
		LatestPermitStatus:      otaupgrade.PermitIssued,
		CurrentGatewayBindingID: "GW-C",
		GatewayBindingActive:    true,
		Identity:                &otaupgrade.IdentitySnapshot{LegitimacySnapshotID: hx(0), TrustEventRoot: hx(1)},
	}
	got, err := a.VerifyAcceptPreconditions(&per)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if got.Allow {
		t.Fatalf("expected deny for replaced gateway binding, got ALLOW: %+v", got)
	}
}

func TestUpgradeAdapter_VerifyAcceptPreconditions_FailClosed_NoPermit(t *testing.T) {
	a := NewUpgradeAdapter()
	if _, err := a.VerifyAcceptPreconditions(nil); err == nil {
		t.Fatalf("expected error for nil input (fail-closed)")
	}
	if _, err := a.VerifyAcceptPreconditions(&otaupgrade.AcceptRecheckInput{Now: 1}); err == nil {
		t.Fatalf("expected error for missing permit (fail-closed)")
	}
}

func TestUpgradeAdapter_VerifyAcceptPreconditions_FailClosed_NoClock(t *testing.T) {
	a := NewUpgradeAdapter()
	perm := testPermit2(t, "P-1", "GW-B", 1_000_000)
	if _, err := a.VerifyAcceptPreconditions(&otaupgrade.AcceptRecheckInput{
		Permit:                  perm,
		Now:                     0,
		LatestPermitStatus:      otaupgrade.PermitIssued,
		CurrentGatewayBindingID: "GW-B",
	}); err == nil {
		t.Fatalf("expected error when Now clock is zero (fail-closed)")
	}
}

func TestUpgradeAdapter_VerifyPreFirstIrreversibleStep_AllowsAllSeven(t *testing.T) {
	a := NewUpgradeAdapter()
	now := uint64(1_000_000)
	perm := testPermit2(t, "P-1", "GW-B", now)
	per := otaupgrade.PreFlashRecheckInput{
		Permit:                  perm,
		Campaign:                &otaupgrade.UpgradeCampaign{CampaignID: "C-1", ReleaseID: "REL-TEST-1", Status: otaupgrade.CampaignActive},
		Identity:                &otaupgrade.IdentitySnapshot{LegitimacySnapshotID: hx(0), TrustEventRoot: hx(1)},
		CurrentGatewayBindingID: "GW-B",
		EcuBindingUnchanged:     true,
		CurrentPackageSHA256:    perm.ManifestHash,
		PriorStateSatisfied:     true,
		CapabilityEpochUsable:   true,
	}
	got, err := a.VerifyPreFirstIrreversibleStep(&per)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if !got.Allow {
		t.Fatalf("expected §20.3 ALLOW when all seven checks hold, got %+v", got)
	}
}

func TestUpgradeAdapter_VerifyPreFirstIrreversibleStep_DeniesPausedCampaign(t *testing.T) {
	a := NewUpgradeAdapter()
	now := uint64(1_000_000)
	perm := testPermit2(t, "P-1", "GW-B", now)
	per := otaupgrade.PreFlashRecheckInput{
		Permit:                  perm,
		Campaign:                &otaupgrade.UpgradeCampaign{CampaignID: "C-1", ReleaseID: "REL-TEST-1", Status: otaupgrade.CampaignPaused},
		Identity:                &otaupgrade.IdentitySnapshot{LegitimacySnapshotID: hx(0)},
		CurrentGatewayBindingID: "GW-B",
		EcuBindingUnchanged:     true,
		CurrentPackageSHA256:    perm.ManifestHash,
		PriorStateSatisfied:     true,
		CapabilityEpochUsable:   true,
	}
	got, err := a.VerifyPreFirstIrreversibleStep(&per)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if got.Allow {
		t.Fatalf("expected DENY for paused campaign, got ALLOW: %+v", got)
	}
	if got.Reason == "" {
		t.Fatalf("expected a named check reason on deny")
	}
}

func TestUpgradeAdapter_VerifyPreFirstIrreversibleStep_FailClosed_NoPermit(t *testing.T) {
	a := NewUpgradeAdapter()
	if _, err := a.VerifyPreFirstIrreversibleStep(nil); err == nil {
		t.Fatalf("expected error for nil pre-flash input (fail-closed)")
	}
}

func TestV2XAdapter_ReputationBands_Canonical(t *testing.T) {
	a := NewV2XAdapter()
	cases := []struct {
		score         float64
		status, level string
	}{
		{100, "ACTIVE", "HIGH"},
		{70, "ACTIVE", "HIGH"},
		{69, "ACTIVE_WITH_MONITORING", "MEDIUM"},
		{40, "ACTIVE_WITH_MONITORING", "MEDIUM"},
		{39, "LIMITED", "LOW"},
		{20, "LIMITED", "LOW"},
		{19, "ISOLATED", "LOW"},
		{1, "ISOLATED", "LOW"},
		{0, "BANNED", "LOW"},
		{-5, "BANNED", "LOW"},
	}
	for _, c := range cases {
		if got := a.ServiceStatusForScore(c.score); got != c.status {
			t.Errorf("ServiceStatusForScore(%v)=%q want %q", c.score, got, c.status)
		}
		if got := a.LevelForScore(c.score); got != c.level {
			t.Errorf("LevelForScore(%v)=%q want %q", c.score, got, c.level)
		}
	}
}

func TestV2XAdapter_ScoreDelta_Canonical(t *testing.T) {
	a := NewV2XAdapter()
	if d, n, _ := a.ScoreDelta("BSM", 0); d != 0.5 || n != 0 {
		t.Errorf("positive delta: got %v/%v want 0.5/0", d, n)
	}
	if d, n, _ := a.ScoreDelta("spoofing", 2); d != -15.0 || n != 0 {
		t.Errorf("severe delta: got %v/%v want -15/0", d, n)
	}
	// Mirror the worker's original computeScoreDelta: at newCount 3 (rejected 2→3)
	// the monitoring penalty (-2) is applied, so delta = -2 -2 = -4.
	if d, n, _ := a.ScoreDelta("v2x_rejected", 2); d != -4.0 || n != 3 {
		t.Errorf("rejected(2): got %v/%v want -4/3", d, n)
	}
	if d, n, _ := a.ScoreDelta("v2x_rejected", 3); d != -4.0 || n != 4 {
		t.Errorf("rejected(3): got %v/%v want -4/4", d, n)
	}
	// At newCount 6 (rejected 5) the limited penalty (extra -5) applies: -2-5 = -7.
	if d, n, _ := a.ScoreDelta("v2x_rejected", 5); d != -7.0 || n != 6 {
		t.Errorf("rejected(5): got %v/%v want -7/6", d, n)
	}
	if d, n, _ := a.ScoreDelta("unknown_x", 1); d != -0.1 || n != 1 {
		t.Errorf("unknown: got %v/%v want -0.1/1", d, n)
	}
}

func TestV2XAdapter_DecisionForStatus_Canonical(t *testing.T) {
	a := NewV2XAdapter()
	for status, want := range map[string]string{
		"BANNED": "DENY", "ISOLATED": "DENY",
		"LIMITED": "CANDIDATE", "ACTIVE_WITH_MONITORING": "CANDIDATE",
		"ACTIVE": "ALLOW",
	} {
		if got := a.DecisionForStatus(status); got != want {
			t.Errorf("DecisionForStatus(%q)=%q want %q", status, got, want)
		}
	}
}

func TestTrustAdapter_Evaluate_CanonicalBands(t *testing.T) {
	a := NewTrustAdapter()
	cases := []struct {
		score        float64
		level, state string
	}{
		{85, "HIGH", "ACTIVE"},
		{70, "HIGH", "ACTIVE"},
		{50, "MEDIUM", "ACTIVE_WITH_MONITORING"},
		{40, "MEDIUM", "ACTIVE_WITH_MONITORING"},
		{25, "LOW", "RESTRICTED"},
		{20, "LOW", "RESTRICTED"},
		{10, "CRITICAL", "SUSPENDED"},
		{-1, "CRITICAL", "SUSPENDED"},
	}
	for _, c := range cases {
		lvl, st := a.Evaluate(c.score)
		if lvl != c.level || st != c.state {
			t.Errorf("Evaluate(%v)=(%q,%q) want (%q,%q)", c.score, lvl, st, c.level, c.state)
		}
	}
}
