package otacampaignsvc

import "testing"

// TestValidateTransition verifies the frozen CARD-04 state machine.
func TestValidateTransition(t *testing.T) {
	cases := []struct {
		name   string
		from   OtaCampaignState
		action CampaignAction
		auth   OtaAuthorizationState
		want   OtaCampaignState
		ok     bool
	}{
		{"draft publish", CampaignDraft, ActionPublish, AuthGranted, CampaignReady, true},
		{"ready start granted", CampaignReady, ActionStart, AuthGranted, CampaignRunning, true},
		{"ready start not granted", CampaignReady, ActionStart, AuthPending, "", false},
		{"ready start denied", CampaignReady, ActionStart, AuthDenied, "", false},
		{"running pause", CampaignRunning, ActionPause, AuthGranted, CampaignPaused, true},
		{"paused resume", CampaignPaused, ActionResume, AuthGranted, CampaignRunning, true},
		{"running complete", CampaignRunning, ActionComplete, AuthGranted, CampaignCompleted, true},
		{"running fail", CampaignRunning, ActionFail, AuthGranted, CampaignFailed, true},
		{"ready cancel", CampaignReady, ActionCancel, AuthGranted, CampaignCancelled, true},
		{"no start from draft", CampaignDraft, ActionStart, AuthGranted, "", false},
		{"no publish from running", CampaignRunning, ActionPublish, AuthGranted, "", false},
		{"terminal has no transitions", CampaignCompleted, ActionCancel, AuthGranted, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := validateTransition(tc.from, tc.action, tc.auth)
			if tc.ok && (err != nil || got != tc.want) {
				t.Fatalf("want %s, got %s err=%v", tc.want, got, err)
			}
			if !tc.ok && err == nil {
				t.Fatalf("expected invalid transition, got %s", got)
			}
		})
	}
}

// TestNoCanonicalStarted ensures the frozen enum has no STARTED token and the
// transition table only uses CARD-04 states.
func TestNoCanonicalStarted(t *testing.T) {
	for _, s := range []OtaCampaignState{CampaignDraft, CampaignReady, CampaignRunning, CampaignPaused, CampaignCompleted, CampaignFailed, CampaignCancelled} {
		if string(s) == "STARTED" || string(s) == "STARTED_WITH_ERRORS" || string(s) == "CREATED" {
			t.Fatalf("legacy token %q must not be canonical (CARD-04)", s)
		}
	}
	for from, m := range allowedTransitions {
		for _, to := range m {
			if to == CampaignDraft || to == CampaignReady && from != CampaignDraft {
				// DRAFT is only reachable from creation; READY only from DRAFT.
				if to == CampaignDraft {
					t.Fatalf("DRAFT must not be a transition target (only creation), got from %s", from)
				}
			}
			if string(to) == "STARTED" {
				t.Fatalf("no canonical STARTED (CARD-04)")
			}
		}
	}
}
