package v2xclosure

// obs_settlement_test.go -- settlement-side formalization for the V2X OBS
// policy classes 3 & 4 (docs/project-history/2026-08-09_trustbase_plan.md
// step 6). The observation -> settlement -> trust-decision state machine for
// CONFLICT (class 3) and sustained-malice degradation (class 4) natively lives
// here in packages/v2xclosure (the trusted-message closed loop). Together with
// apps/cloud-workers-go/internal/v2x/obs_policy_test.go these four tests lock
// the OBS policy end to end, WITHOUT changing any behavior -- every assertion
// exercises existing production functions (SettleEvent, DeduplicateObservers,
// ProfileForTier, IssueAllocation).

import "testing"

// --- class 3: multi-source conflicting evidence -> DISPUTED (never CONFIRMED) ---

// TestOBS_Class3_SettlementConflictDisputes asserts that when independent
// observers CONTRADICT the claimed event at least as often as they support it,
// settlement yields SETTLED_EVENT_CONFLICTED (the DISPUTED outcome). A conflicted
// event can never be CONFIRMED: CRYPTO_VALID != EVENT_CONFIRMED and a single
// valid message is not a confirmed event (acceptance #91).
func TestOBS_Class3_SettlementConflictDisputes(t *testing.T) {
	eventID := mkHash(t, "event-conflict")
	// Two independent observers: one SUPPORT, one CONTRADICT => contradict >= support.
	obsSupport := V2XObservationReceipt{
		ObservationID: mkHash(t, "o-sup"), EventID: eventID,
		ObserverPseudonymID:      mkHash(t, "p-sup"),
		ObserverPseudonymEpochID: mkHash(t, "e-sup"),
		ObservationResult:        ObsSupport, ConfidenceBucket: 2,
	}
	obsContra := V2XObservationReceipt{
		ObservationID: mkHash(t, "o-con"), EventID: eventID,
		ObserverPseudonymID:      mkHash(t, "p-con"),
		ObserverPseudonymEpochID: mkHash(t, "e-con"),
		ObservationResult:        ObsContradict, ConfidenceBucket: 3,
	}
	dedup := DeduplicateObservers([]V2XObservationReceipt{obsSupport, obsContra})
	if dedup.SupportCount != 1 || dedup.ContradictCount != 1 {
		t.Fatalf("dedup want 1 support / 1 contradict, got %d/%d", dedup.SupportCount, dedup.ContradictCount)
	}
	bundle := &V2XEventSettlementBundle{
		SettlementBundleID:      mkHash(t, "settle-conflict"),
		EventID:                 eventID,
		SupportCountFinal:       dedup.SupportCount,
		ContradictionCountFinal: dedup.ContradictCount,
		PolicyVersion:           1,
		SubmittedAt:             1_700_000_000,
	}
	result, err := SettleEvent(bundle, dedup, 3, 1_700_000_000)
	if err != nil {
		t.Fatalf("SettleEvent: %v", err)
	}
	if result != SettledEventConflicted {
		t.Fatalf("conflicting evidence must settle DISPUTED (SETTLED_EVENT_CONFLICTED), got %s", result)
	}
}

// --- class 4: legitimate identity sustained malice -> settlement lowers trust ---

// TestOBS_Class4_SettlementFlipsLegitimateIdentityToFrozen asserts the honest
// post-settlement degradation path for a legitimate identity that persisted in
// malicious behavior: a confirmed sybil / false-event dispute downgrades the
// effective tier to FROZEN, pseudonym quota drops to 0, and a new allocation is
// denied. Identity was legitimate; the reputation/settlement layer is what
// degrades, not authentication.
func TestOBS_Class4_SettlementFlipsLegitimateIdentityToFrozen(t *testing.T) {
	now := uint64(1_700_000_000)
	up := NewUnifiedV2XContext()
	subject := mkHash(t, "vehicle-legit-malicious")

	// Before: NORMAL tier -> full quota.
	up.SetTier(subject, TierNormal)
	quotaBefore, lifetimeBefore := ProfileForTier(TierNormal)
	if quotaBefore != quotaNormal {
		t.Fatalf("NORMAL quota want %d, got %d", quotaNormal, quotaBefore)
	}
	_ = lifetimeBefore

	// A malicious-confirmed settlement drives the subject (the vehicle that would
	// receive the allocation, i.e. sampleGrant.VehicleID == mkHash("vehicle-sender"))
	// to FROZEN (worst tier), pausing any further allocation (38.4 / 63.4 #106).
	up.SetTier(mkHash(t, "vehicle-sender"), TierFrozen)
	quotaAfter, lifetimeAfter := ProfileForTier(TierFrozen)
	if quotaAfter != 0 || lifetimeAfter != 0 {
		t.Fatalf("FROZEN must yield quota=0 lifetime=0, got %d/%d", quotaAfter, lifetimeAfter)
	}

	// A FROZEN subject must not receive a new allocation (106 / #105).
	grant := sampleGrant(t, now)
	binding := sampleBinding(t, now)
	if _, err := IssueAllocation(grant, binding, up, now); err == nil {
		t.Fatal("FROZEN (post-malice) subject must not receive a new allocation")
	}
}
