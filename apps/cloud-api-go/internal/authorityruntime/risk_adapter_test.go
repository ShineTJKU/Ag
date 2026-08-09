package authorityruntime

import (
	"testing"

	"aegisdrive/cloud-api-go/internal/authorization"
)

// Unit tests for the pure, deterministic helpers of the RM2-05A SQLRiskAdapter:
// the shared engine framework (inherentTier) and the level mapping contract
// (RM2-D2 §24 LOW/MEDIUM/HIGH/CRITICAL thresholds). These encode the frozen
// cross-domain engine parameters and the level boundaries so a score regression
// is caught without touching the database.

func TestInherentTierDeterministicAndBounded(t *testing.T) {
	actions := []authorization.ActionType{
		authorization.ActionOTAReleasePropose, authorization.ActionOTAReleaseApprove,
		authorization.ActionOTAPermitIssue, authorization.ActionOTAGatewayAccept,
		authorization.ActionOTAFIrstIrreversibleStep, authorization.ActionOTAKeyGrant,
		authorization.ActionDKIssue, authorization.ActionDKUnlock,
		authorization.ActionDKControl, authorization.ActionDKOfflineUse,
		authorization.ActionDKReconcile,
		authorization.ActionV2XAllocate, authorization.ActionV2XPublish,
		authorization.ActionV2XConfirm, authorization.ActionV2XReputationTransition,
	}
	seen := map[float64]bool{}
	for _, a := range actions {
		tier := inherentTier(a)
		if tier < 0 || tier > 1 {
			t.Fatalf("inherentTier(%s) = %f out of [0,1]", a, tier)
		}
		if seen[tier] {
			// Duplicate tier across actions is allowed (shared framework tiers).
			continue
		}
		seen[tier] = true
		// Determinism: calling twice yields the same value.
		if inherentTier(a) != tier {
			t.Fatalf("inherentTier(%s) not deterministic", a)
		}
	}
	if !seen[0.70] {
		t.Fatalf("DK_OFFLINE_USE must carry the highest offline tier 0.70 (found %v)", seen)
	}
}

func TestClampScore(t *testing.T) {
	cases := []struct {
		in, want float64
	}{
		{-0.5, 0}, {0, 0}, {0.5, 0.5}, {1.0, 1.0}, {1.5, 1.0},
	}
	for _, c := range cases {
		if got := clampScore(c.in); got != c.want {
			t.Fatalf("clampScore(%f) = %f, want %f", c.in, got, c.want)
		}
	}
}

func TestLevelFor(t *testing.T) {
	med, high, crit := 0.3333, 0.6667, 0.9
	cases := []struct {
		score float64
		want  string
	}{
		{0.0, "LOW"},
		{0.30, "LOW"},
		{0.3333, "MEDIUM"}, // bound inclusive
		{0.5, "MEDIUM"},
		{0.6667, "HIGH"}, // bound inclusive
		{0.80, "HIGH"},
		{0.9, "CRITICAL"}, // bound inclusive
		{1.0, "CRITICAL"},
	}
	for _, c := range cases {
		if got := levelFor(c.score, med, high, crit); got != c.want {
			t.Fatalf("levelFor(%.4f) = %s, want %s", c.score, got, c.want)
		}
	}
}
