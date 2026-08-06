package trustevent

import "testing"

func TestTrustEventStatusTransitions(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{
		{StatusProvisional, StatusValidated, true},
		{StatusProvisional, StatusRejected, true},
		{StatusValidated, StatusFinalized, true},
		{StatusValidated, StatusRejected, true},
		{StatusFinalized, StatusReversed, true},
		// illegal
		{StatusFinalized, StatusProvisional, false}, // cannot regress a finalized event
		{StatusProvisional, StatusFinalized, false}, // skip validation: must pass VALIDATED
		{StatusFinalized, StatusValidated, false},
		{StatusRejected, StatusFinalized, false}, // rejected is terminal
		{StatusReversed, StatusFinalized, false}, // reversed is terminal
		{StatusReversed, StatusValidated, false},
		{"UNKNOWN", StatusValidated, false}, // fail-closed
		{"", StatusFinalized, false},
	}
	for _, c := range cases {
		if got := IsValidEventStatusTransition(c.from, c.to); got != c.want {
			t.Errorf("IsValidEventStatusTransition(%s->%s) = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestIsTerminalEventStatus(t *testing.T) {
	if !IsTerminalEventStatus(StatusRejected) {
		t.Error("REJECTED must be terminal")
	}
	if !IsTerminalEventStatus(StatusReversed) {
		t.Error("REVERSED must be terminal")
	}
	if IsTerminalEventStatus(StatusProvisional) {
		t.Error("PROVISIONAL must not be terminal")
	}
	if IsTerminalEventStatus("NOPE") {
		t.Error("unknown status must not be terminal")
	}
}

func TestRestrictionTransitions(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{
		{RestrictionNone, RestrictionRestricted, true},
		{RestrictionNone, RestrictionRevoked, true},
		{RestrictionRestricted, RestrictionProbation, true}, // via remediation
		{RestrictionRestricted, RestrictionRevoked, true},
		{RestrictionProbation, RestrictionNone, true}, // after interval + remediation
		{RestrictionProbation, RestrictionRevoked, true},
		{RestrictionRevoked, RestrictionProbation, true}, // governance remediation only
		{RestrictionRevoked, RestrictionNone, false},     // REVOKED cannot jump to NONE
		{RestrictionRevoked, RestrictionRestricted, false},
		{RestrictionNone, RestrictionNone, false}, // no self-transition
		{"BOGUS", RestrictionNone, false},
	}
	for _, c := range cases {
		if got := IsValidRestrictionTransition(c.from, c.to); got != c.want {
			t.Errorf("restriction %s->%s = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestAllowedTrustEventTargets(t *testing.T) {
	f := AllowedTrustEventTargets(StatusProvisional)
	found := false
	for _, s := range f {
		if s == StatusValidated {
			found = true
		}
	}
	if !found {
		t.Error("PROVISIONAL allowed targets must include VALIDATED")
	}
}
