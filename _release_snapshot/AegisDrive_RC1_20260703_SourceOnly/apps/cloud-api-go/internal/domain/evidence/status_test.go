package evidence

import "testing"

// TestBindingStatusConstants (P1-4) verifies that all expected binding status
// values are defined, including the new SUSPENDED status.
func TestBindingStatusConstants(t *testing.T) {
	tests := []struct {
		name string
		got  BindingStatus
		want string
	}{
		{"WAITING_GATEWAY", BindingStatusWaitingGateway, "WAITING_GATEWAY"},
		{"PENDING_CHAIN", BindingStatusPendingChain, "PENDING_CHAIN"},
		{"PENDING_RECEIPT", BindingStatusPendingReceipt, "PENDING_RECEIPT"},
		{"ACTIVE", BindingStatusActive, "ACTIVE"},
		{"SUSPENDED", BindingStatusSuspended, "SUSPENDED"},
		{"FAILED", BindingStatusFailed, "FAILED"},
		{"REVOKED", BindingStatusRevoked, "REVOKED"},
		{"CHAIN_UNAVAILABLE", BindingStatusChainUnavailable, "CHAIN_UNAVAILABLE"},
		{"PROFILE_STALE", BindingStatusProfileStale, "PROFILE_STALE"},
		{"CLOUD_PROFILE_UNAVAILABLE", BindingStatusCloudProfileUnavailable, "CLOUD_PROFILE_UNAVAILABLE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.got) != tt.want {
				t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
			}
		})
	}
}

// TestBindingStatusIsTerminal (P1-4) verifies that only REVOKED and FAILED are
// terminal states — all other statuses allow outgoing transitions.
func TestBindingStatusIsTerminal(t *testing.T) {
	terminal := []BindingStatus{BindingStatusRevoked, BindingStatusFailed}
	nonTerminal := []BindingStatus{
		BindingStatusWaitingGateway, BindingStatusPendingChain,
		BindingStatusPendingReceipt, BindingStatusActive,
		BindingStatusSuspended, BindingStatusChainUnavailable,
		BindingStatusProfileStale, BindingStatusCloudProfileUnavailable,
	}
	for _, s := range terminal {
		if !s.IsTerminal() {
			t.Errorf("%s should be terminal", s)
		}
	}
	for _, s := range nonTerminal {
		if s.IsTerminal() {
			t.Errorf("%s should NOT be terminal", s)
		}
	}
}

// TestBindingStatusIsActive (P1-4) verifies that only ACTIVE returns true for
// IsActive(). This is the gate for evidence / telemetry / v2x / digital-key
// traffic — a revoked or suspended binding must not pass traffic.
func TestBindingStatusIsActive(t *testing.T) {
	if !BindingStatusActive.IsActive() {
		t.Error("ACTIVE should be active")
	}
	notActive := []BindingStatus{
		BindingStatusWaitingGateway, BindingStatusPendingChain,
		BindingStatusSuspended, BindingStatusRevoked, BindingStatusFailed,
	}
	for _, s := range notActive {
		if s.IsActive() {
			t.Errorf("%s should NOT be active", s)
		}
	}
}

// TestIsValidBindingTransition (P1-4) verifies the binding lifecycle state
// machine: which transitions are allowed and which are rejected.
//
//	WAITING_GATEWAY -> PENDING_CHAIN -> ACTIVE -> SUSPENDED -> REVOKED
//	                                  \-> FAILED      \-> REVOKED
//	SUSPENDED -> ACTIVE (recovery)
//
// Terminal states (REVOKED, FAILED) must have no outgoing transitions.
func TestIsValidBindingTransition(t *testing.T) {
	valid := []struct {
		from, to BindingStatus
	}{
		{BindingStatusWaitingGateway, BindingStatusPendingChain},
		{BindingStatusWaitingGateway, BindingStatusFailed},
		{BindingStatusPendingChain, BindingStatusActive},
		{BindingStatusPendingChain, BindingStatusPendingReceipt},
		{BindingStatusPendingChain, BindingStatusChainUnavailable},
		{BindingStatusPendingChain, BindingStatusFailed},
		{BindingStatusPendingReceipt, BindingStatusActive},
		{BindingStatusPendingReceipt, BindingStatusFailed},
		{BindingStatusChainUnavailable, BindingStatusPendingChain},
		{BindingStatusChainUnavailable, BindingStatusFailed},
		{BindingStatusActive, BindingStatusSuspended},
		{BindingStatusActive, BindingStatusRevoked},
		{BindingStatusSuspended, BindingStatusActive},
		{BindingStatusSuspended, BindingStatusRevoked},
		{BindingStatusProfileStale, BindingStatusActive},
		{BindingStatusProfileStale, BindingStatusSuspended},
		{BindingStatusProfileStale, BindingStatusRevoked},
		{BindingStatusCloudProfileUnavailable, BindingStatusActive},
		{BindingStatusCloudProfileUnavailable, BindingStatusRevoked},
	}
	for _, tt := range valid {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			if !IsValidBindingTransition(tt.from, tt.to) {
				t.Errorf("transition %s -> %s should be valid", tt.from, tt.to)
			}
		})
	}

	invalid := []struct {
		from, to BindingStatus
	}{
		// Terminal states have no outgoing transitions
		{BindingStatusRevoked, BindingStatusActive},
		{BindingStatusRevoked, BindingStatusSuspended},
		{BindingStatusFailed, BindingStatusActive},
		{BindingStatusFailed, BindingStatusRevoked},
		// Cannot skip states (no shortcuts)
		{BindingStatusWaitingGateway, BindingStatusActive},
		{BindingStatusWaitingGateway, BindingStatusRevoked},
		{BindingStatusWaitingGateway, BindingStatusSuspended},
		// Cannot go backwards except SUSPENDED -> ACTIVE
		{BindingStatusActive, BindingStatusPendingChain},
		{BindingStatusActive, BindingStatusWaitingGateway},
		{BindingStatusSuspended, BindingStatusPendingChain},
		// Cannot go from non-active to SUSPENDED (except recovery states)
		{BindingStatusPendingChain, BindingStatusSuspended},
		// Same-state is not a transition
		{BindingStatusActive, BindingStatusActive},
		{BindingStatusRevoked, BindingStatusRevoked},
	}
	for _, tt := range invalid {
		t.Run("INVALID_"+string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			if IsValidBindingTransition(tt.from, tt.to) {
				t.Errorf("transition %s -> %s should be INVALID", tt.from, tt.to)
			}
		})
	}
}

// TestBindingRevokedCannotTransition (P1-4) verifies that a REVOKED binding
// cannot transition to any state — it is terminal. This is the core
// invariant: a revoked binding cannot send evidence / telemetry / v2x /
// digital-key traffic, and cannot be "un-revoked" by transitioning back
// to ACTIVE.
func TestBindingRevokedCannotTransition(t *testing.T) {
	if !BindingStatusRevoked.IsTerminal() {
		t.Fatal("REVOKED must be terminal")
	}
	allStates := []BindingStatus{
		BindingStatusWaitingGateway, BindingStatusPendingChain,
		BindingStatusPendingReceipt, BindingStatusActive,
		BindingStatusSuspended, BindingStatusFailed,
		BindingStatusChainUnavailable, BindingStatusProfileStale,
		BindingStatusCloudProfileUnavailable,
	}
	for _, to := range allStates {
		if IsValidBindingTransition(BindingStatusRevoked, to) {
			t.Errorf("REVOKED -> %s must be invalid (REVOKED is terminal)", to)
		}
	}
}
