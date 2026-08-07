package digitalkeyv29

import (
	"testing"

	"aegisdrive/trust"
)

// makeExpiredActiveLease returns an ACTIVE lease whose SlotEnd is behind the
// given clock epoch, so every offline reservation against it is expired.
func makeExpiredActiveLease(clockSec uint64) *OfflineAccessLease {
	l := makeLease()
	l.SlotEpoch = 1
	l.SlotStart = 500
	l.SlotEnd = uint32(clockSec) - 1 // slot window already ended
	l.ValidFrom = 500
	l.ValidUntil = uint64(clockSec) - 1 // validity already ended
	l.Status = LeaseStatusActive
	l.TrustDecision = trust.DecisionAllow
	return l
}

// TestGap1_ReserveSlotRejectsExpiredLease asserts an expired lease can no longer
// reserve an offline use slot (GAP-1, fail-closed: reached ValidUntil/SlotEnd).
func TestGap1_ReserveSlotRejectsExpiredLease(t *testing.T) {
	reg := NewMemRegistry()
	clock := uint64(3000)
	e := NewEngine(reg, fixedClock(clock))

	g := makeUnlockGrant()
	if err := e.RequestGrant(g); err != nil {
		t.Fatalf("request grant: %v", err)
	}
	if err := e.ApproveGrant(g.GrantID, allocView(trust.DecisionAllow, false)); err != nil {
		t.Fatalf("approve grant: %v", err)
	}
	l := makeExpiredActiveLease(clock)
	if err := reg.SaveLease(l); err != nil {
		t.Fatalf("save expired lease: %v", err)
	}

	sl := makeSlot(l.LeaseID, 0)
	if err := e.ReserveSlot(sl); err == nil {
		t.Fatalf("ReserveSlot on an expired lease must be refused (GAP-1)")
	} else if !contains(err.Error(), "expired") {
		t.Fatalf("expiry rejection must be explicit; got: %v", err)
	}
}

// TestGap1_AuthorizeLeaseFinalRejectsExpiredLease asserts an expired lease cannot
// be finalized for offline use (GAP-1).
func TestGap1_AuthorizeLeaseFinalRejectsExpiredLease(t *testing.T) {
	reg := NewMemRegistry()
	clock := uint64(3000)
	e := NewEngine(reg, fixedClock(clock))

	g := makeUnlockGrant()
	_ = e.RequestGrant(g)
	_ = e.ApproveGrant(g.GrantID, allocView(trust.DecisionAllow, false))

	l := makeExpiredActiveLease(clock)
	l.Status = LeaseStatusInstalled
	if err := reg.SaveLease(l); err != nil {
		t.Fatalf("save expired installed lease: %v", err)
	}
	err := e.AuthorizeLeaseFinal(l.LeaseID, allocView(trust.DecisionAllow, false))
	if err == nil {
		t.Fatalf("AuthorizeLeaseFinal on an expired lease must be refused (GAP-1)")
	} else if !contains(err.Error(), "expired") {
		t.Fatalf("expiry rejection must be explicit; got: %v", err)
	}
}

// TestGap1_InstallLeaseRejectsExpiredLease asserts an already-expired lease cannot
// be installed (fail-closed consistency with ReserveSlot / AuthorizeLeaseFinal).
func TestGap1_InstallLeaseRejectsExpiredLease(t *testing.T) {
	reg := NewMemRegistry()
	clock := uint64(3000)
	e := NewEngine(reg, fixedClock(clock))
	g := makeUnlockGrant()
	_ = e.RequestGrant(g)
	_ = e.ApproveGrant(g.GrantID, allocView(trust.DecisionAllow, false))
	l := makeExpiredActiveLease(clock)
	l.Status = LeaseStatusProposed
	if err := reg.SaveLease(l); err != nil {
		t.Fatalf("save expired proposed lease: %v", err)
	}
	if err := e.InstallLease(l.LeaseID, allocView(trust.DecisionAllow, false)); err == nil {
		t.Fatalf("InstallLease on an expired lease must be refused (GAP-1)")
	}
}

// activeLeaseWithEpochs returns an ACTIVE lease (not expired) carrying the given
// slot epoch, for the stale-epoch guard tests (clock pinned inside window).
func activeLeaseWithEpochs(slotEpoch uint64) *OfflineAccessLease {
	l := makeLease()
	l.SlotEpoch = slotEpoch
	l.Status = LeaseStatusActive
	l.TrustDecision = trust.DecisionAllow
	return l
}

// TestGap2_ReserveSlotRejectsStaleSlotEpoch asserts a slot whose SlotEpoch is
// older than the current lease epoch is refused (GAP-2 stale-epoch guard).
func TestGap2_ReserveSlotRejectsStaleSlotEpoch(t *testing.T) {
	reg := NewMemRegistry()
	e := NewEngine(reg, fixedClock(1100)) // inside slot window [1000,2000]
	g := makeUnlockGrant()
	g.GrantEpoch = 1
	if err := e.RequestGrant(g); err != nil {
		t.Fatalf("request grant: %v", err)
	}
	if err := e.ApproveGrant(g.GrantID, allocView(trust.DecisionAllow, false)); err != nil {
		t.Fatalf("approve grant: %v", err)
	}
	l := activeLeaseWithEpochs(5) // current lease slot epoch = 5
	if err := reg.SaveLease(l); err != nil {
		t.Fatalf("save lease: %v", err)
	}
	sl := makeSlot(l.LeaseID, 0)
	sl.CapabilityEpoch = 2
	sl.SlotEpoch = 3 // stale (older than lease 5)
	if err := e.ReserveSlot(sl); err == nil {
		t.Fatalf("ReserveSlot of a stale slot epoch must be refused (GAP-2)")
	} else if !contains(err.Error(), "STALE_CHECKPOINT_USE") && !contains(err.Error(), "stale") {
		t.Fatalf("stale rejection must be explicit; got: %v", err)
	}
}

// TestGap2_ReserveSlotRejectsStaleCapabilityEpoch asserts a slot whose
// CapabilityEpoch is older than the grant's current epoch is refused (GAP-2).
func TestGap2_ReserveSlotRejectsStaleCapabilityEpoch(t *testing.T) {
	reg := NewMemRegistry()
	e := NewEngine(reg, fixedClock(1100))
	g := makeUnlockGrant()
	g.GrantEpoch = 10 // current capability epoch advanced
	if err := e.RequestGrant(g); err != nil {
		t.Fatalf("request grant: %v", err)
	}
	if err := e.ApproveGrant(g.GrantID, allocView(trust.DecisionAllow, false)); err != nil {
		t.Fatalf("approve grant: %v", err)
	}
	l := activeLeaseWithEpochs(1)
	if err := reg.SaveLease(l); err != nil {
		t.Fatalf("save lease: %v", err)
	}
	sl := makeSlot(l.LeaseID, 0)
	sl.CapabilityEpoch = 3 // stale (older than grant 10)
	sl.SlotEpoch = 1
	if err := e.ReserveSlot(sl); err == nil {
		t.Fatalf("ReserveSlot of a stale capability epoch must be refused (GAP-2)")
	} else if !contains(err.Error(), "STALE_CHECKPOINT_USE") && !contains(err.Error(), "stale") {
		t.Fatalf("stale rejection must be explicit; got: %v", err)
	}
}

// TestGap2_SettleStaleCheckpointWhenLeaseRevoked asserts a slot consumed under a
// lease that is later revoked settles as STALE_CHECKPOINT_USE, never SETTLED_VALID
// (GAP-2 terminal state SettlementStaleCheckpoint is now produced).
func TestGap2_SettleStaleCheckpointWhenLeaseRevoked(t *testing.T) {
	e, reg := newClosedLoopReg(t)
	view := allocView(trust.DecisionAllow, false)
	_, leaseID := seedGrantedLease(t, e, view)
	l, _ := reg.GetLease(leaseID)

	sl := makeSlot(leaseID, 0)
	if err := e.ReserveSlot(sl); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if err := e.PresentSlot(sl.SlotID, "pn1", "pe"); err != nil {
		t.Fatalf("present: %v", err)
	}
	if err := e.AcceptSlot(sl.SlotID, "0xcar", "vn1", "ve"); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if err := e.ExecuteSlot(sl.SlotID, ResultSuccess); err != nil {
		t.Fatalf("execute: %v", err)
	}
	mobile := &MobileUseReceipt{ReceiptID: "0xmrec", SessionID: sl.SessionID, GrantID: sl.GrantID,
		LeaseID: sl.LeaseID, SlotID: sl.SlotID, DeviceBindingID: sl.DeviceBindingID, VehicleID: sl.VehicleID,
		RequestedAction: ActionUnlock, FinalActionContextHash: "0xctx", ResultSeen: ResultSuccess}
	vehicle := &VehicleUseReceipt{ReceiptID: "0xvrec", SessionID: sl.SessionID, GrantID: sl.GrantID,
		LeaseID: sl.LeaseID, SlotID: sl.SlotID, DeviceBindingID: sl.DeviceBindingID, VehicleID: sl.VehicleID,
		GatewayBindingID: sl.GatewayBindingID, ApprovedAction: ActionUnlock, ActualAction: ActionUnlock,
		ExecutionResult: ResultSuccess, ProximityResult: "PASS"}
	_ = e.SubmitMobileReceipt(mobile)
	_ = e.SubmitVehicleReceipt(vehicle)

	// The lease is revoked before settlement -> the use is a stale checkpoint.
	l.Status = LeaseStatusRevoked
	_ = reg.SaveLease(l)

	st, err := e.Settle(sl.SlotID)
	if err != nil {
		t.Fatalf("settle: %v", err)
	}
	if st.FinalState != SettlementStaleCheckpoint {
		t.Fatalf("revoked-lease use must settle STALE_CHECKPOINT_USE, got %s (%s)", st.FinalState, st.Detail)
	}
}

// TestGap2_SettleStaleCheckpointFromStaleSlot asserts a slot that carries an epoch
// older than its governing lease (injected directly, as if it slipped in before the
// guard) settles as STALE_CHECKPOINT_USE, never SETTLED_VALID.
func TestGap2_SettleStaleCheckpointFromStaleSlot(t *testing.T) {
	e, reg := newClosedLoopReg(t)
	view := allocView(trust.DecisionAllow, false)
	gid, leaseID := seedGrantedLease(t, e, view)
	_ = gid

	l, _ := reg.GetLease(leaseID)
	l.SlotEpoch = 9 // current lease slot epoch advanced
	reg.SaveLease(l)

	// Inject a fully consumed slot that carried an old epoch + dual receipts.
	leaked := makeSlot(leaseID, 0)
	leaked.SlotEpoch = 1 // older than lease 9 -> stale at settle
	leaked.PhoneState = PhoneUsed
	leaked.VehicleState = VehicleExecuted
	leaked.SessionID = "0xsess"
	if err := reg.SaveSlot(leaked); err != nil {
		t.Fatalf("save leaked slot: %v", err)
	}
	mobile := &MobileUseReceipt{ReceiptID: "0xmrec", SessionID: leaked.SessionID, GrantID: leaked.GrantID,
		LeaseID: leaked.LeaseID, SlotID: leaked.SlotID, DeviceBindingID: leaked.DeviceBindingID, VehicleID: leaked.VehicleID,
		RequestedAction: ActionUnlock, FinalActionContextHash: "0xctx", ResultSeen: ResultSuccess}
	vehicle := &VehicleUseReceipt{ReceiptID: "0xvrec", SessionID: leaked.SessionID, GrantID: leaked.GrantID,
		LeaseID: leaked.LeaseID, SlotID: leaked.SlotID, DeviceBindingID: leaked.DeviceBindingID, VehicleID: leaked.VehicleID,
		GatewayBindingID: leaked.GatewayBindingID, ApprovedAction: ActionUnlock, ActualAction: ActionUnlock,
		ExecutionResult: ResultSuccess, ProximityResult: "PASS"}
	_ = e.SubmitMobileReceipt(mobile)
	_ = e.SubmitVehicleReceipt(vehicle)

	st, err := e.Settle(leaked.SlotID)
	if err != nil {
		t.Fatalf("settle: %v", err)
	}
	if st.FinalState != SettlementStaleCheckpoint {
		t.Fatalf("stale-epoch use must settle STALE_CHECKPOINT_USE, got %s (%s)", st.FinalState, st.Detail)
	}
}

// TestGap3_PresentSlotRejectsDuplicatePhoneNonce asserts a phone nonce is
// single-use: resubmitting the same nonce on a reserved slot is refused (GAP-3).
func TestGap3_PresentSlotRejectsDuplicatePhoneNonce(t *testing.T) {
	e, reg := newClosedLoopReg(t)
	view := allocView(trust.DecisionAllow, false)
	_, leaseID := seedGrantedLease(t, e, view)
	sl := makeSlot(leaseID, 0)
	if err := e.ReserveSlot(sl); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	// Back the slot to RESERVED with the nonce already seen, as if a previous
	// presentation recorded it, so the nonce guard (not the state machine) fires.
	stored, _ := reg.GetSlot(sl.SlotID)
	stored.PhoneState = PhoneReserved
	stored.PhoneNoncesSeen = []string{"pnonce"}
	reg.SaveSlot(stored)

	err := e.PresentSlot(sl.SlotID, "pnonce", "peph")
	if err == nil {
		t.Fatalf("re-submitting an already-used phone nonce must be refused (GAP-3)")
	} else if !contains(err.Error(), "nonce replay") {
		t.Fatalf("nonce-replay rejection must be explicit; got: %v", err)
	}
}

// TestGap3_AcceptSlotRejectsDuplicateVehicleNonce asserts a vehicle nonce is
// single-use: resubmitting the same nonce on a slot is refused (GAP-3).
func TestGap3_AcceptSlotRejectsDuplicateVehicleNonce(t *testing.T) {
	e, reg := newClosedLoopReg(t)
	view := allocView(trust.DecisionAllow, false)
	_, leaseID := seedGrantedLease(t, e, view)
	sl := makeSlot(leaseID, 0)
	if err := e.ReserveSlot(sl); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if err := e.PresentSlot(sl.SlotID, "pn1", "pe"); err != nil {
		t.Fatalf("present: %v", err)
	}
	// Seed the vehicle-nonce history as already consumed so the guard fires while
	// the vehicle end is still UNSEEN (independent of the ordering state machine).
	stored, _ := reg.GetSlot(sl.SlotID)
	stored.VehicleState = VehicleUnseen
	stored.VehicleNoncesSeen = []string{"vnonce"}
	reg.SaveSlot(stored)

	err := e.AcceptSlot(sl.SlotID, "0xcar", "vnonce", "veph2")
	if err == nil {
		t.Fatalf("re-submitting an already-used vehicle nonce must be refused (GAP-3)")
	} else if !contains(err.Error(), "nonce replay") {
		t.Fatalf("nonce-replay rejection must be explicit; got: %v", err)
	}
}
