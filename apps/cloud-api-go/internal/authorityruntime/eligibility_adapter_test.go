package authorityruntime

import (
	"testing"

	"aegisdrive/cloud-api-go/internal/authorization"
)

// Unit tests for the pure, deterministic helpers of the RM2-03A
// SQLEligibilityAdapter: the action→domain mapping (eligibilityDomainFor,
// RM2-00B §1 per-domain rows) and the §3.3 status→runtime-enum mapping
// (eligibilityStatus). These encode the frozen cross-domain surface and the
// fail-closed status contract so a mapping regression is caught without DB.

func TestEligibilityDomainForAllActions(t *testing.T) {
	ota := []authorization.ActionType{
		authorization.ActionOTAReleasePropose, authorization.ActionOTAReleaseApprove,
		authorization.ActionOTAPermitIssue, authorization.ActionOTAGatewayAccept,
		authorization.ActionOTAFIrstIrreversibleStep, authorization.ActionOTAKeyGrant,
	}
	dk := []authorization.ActionType{
		authorization.ActionDKIssue, authorization.ActionDKUnlock,
		authorization.ActionDKControl, authorization.ActionDKOfflineUse,
		authorization.ActionDKReconcile,
	}
	v2x := []authorization.ActionType{
		authorization.ActionV2XAllocate, authorization.ActionV2XPublish,
		authorization.ActionV2XConfirm, authorization.ActionV2XReputationTransition,
	}
	for _, a := range ota {
		if d, ok := eligibilityDomainFor(a); !ok || d != "ota" {
			t.Fatalf("eligibilityDomainFor(%s) = %q,%v want ota,true", a, d, ok)
		}
	}
	for _, a := range dk {
		if d, ok := eligibilityDomainFor(a); !ok || d != "digital_key" {
			t.Fatalf("eligibilityDomainFor(%s) = %q,%v want digital_key,true", a, d, ok)
		}
	}
	for _, a := range v2x {
		if d, ok := eligibilityDomainFor(a); !ok || d != "v2x" {
			t.Fatalf("eligibilityDomainFor(%s) = %q,%v want v2x,true", a, d, ok)
		}
	}
	// A malformed/unknown action must fail closed (no domain -> BLOCKED).
	if d, ok := eligibilityDomainFor(authorization.ActionType("BOGUS")); ok || d != "" {
		t.Fatalf("eligibilityDomainFor(BOGUS) = %q,%v want \"\",false", d, ok)
	}
}

func TestEligibilityStatusMapping(t *testing.T) {
	cases := []struct {
		in   string
		want Status
	}{
		{"ACTIVE", StatusActive},
		{"RESTRICTED", StatusRestricted},
		{"PROBATION", StatusProbation},
		{"SUSPENDED", StatusSuspended},
		{"REVOKED", StatusRevoked},
		{"EXPIRED", StatusExpired},
		{"", StatusUnavailable},
		{"UNKNOWN", StatusUnavailable}, // fail-closed: unrecognised -> BLOCKED, never ACTIVE
	}
	for _, c := range cases {
		if got := eligibilityStatus(c.in); got != c.want {
			t.Fatalf("eligibilityStatus(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
