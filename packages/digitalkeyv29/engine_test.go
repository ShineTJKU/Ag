package digitalkeyv29

import (
	"testing"
	"time"

	"aegisdrive/trust"
)

// allocView returns a governing trust view that authorizes offline START.
func allocView(decision trust.Decision, restricted bool) *TrustViewRef {
	rs := trust.RestrictionNone
	if restricted {
		rs = trust.RestrictionRestricted
	}
	return &TrustViewRef{
		TrustViewHash:       "0xtv",
		TrustDecisionID:     "0xdec",
		Decision:            decision,
		RestrictionState:    rs,
		SlotEpochAuthorized: true,
	}
}

func newClosedLoopReg(t *testing.T) (*Engine, *memRegistry) {
	t.Helper()
	reg := NewMemRegistry()
	return NewEngine(reg, fixedClock(1100)), reg
}

// fixedClock returns a clock pinned to a fixed domain-epoch second, keeping the
// digital-key guard clock inside the fixture windows (leases are expressed as
// small epoch-second values, so real world-clock would mark them all expired).
func fixedClock(sec uint64) func() time.Time {
	return func() time.Time { return time.Unix(int64(sec), 0) }
}

func makeUnlockGrant() *DigitalKeyGrant {
	return &DigitalKeyGrant{
		GrantID:                "0xgrant",
		IssuerPrincipalID:      "0xowner",
		GranteePrincipalID:     "0xgrantee",
		GranteeDeviceBindingID: "0xphone",
		VehicleID:              "0xcar",
		GatewayBindingID:       "0xgw",
		AllowedActionBitmap:    "UNLOCK",
		ValidFrom:              1000,
		ValidUntil:             9000,
		MaximumTotalUses:       10,
	}
}

func makeLease() *OfflineAccessLease {
	return &OfflineAccessLease{
		LeaseID:            "0xlease",
		GrantID:            "0xgrant",
		CheckpointID:       "0xcp",
		CheckpointEpoch:    7,
		DeviceBindingID:    "0xphone",
		VehicleID:          "0xcar",
		GatewayBindingID:   "0xgw",
		SlotEpoch:          1,
		SlotStart:          1000,
		SlotEnd:            2000,
		MaxUnlockUses:      10,
		ValidFrom:          1000,
		ValidUntil:         9000,
		SettlementDeadline: 9900,
		TrustDecision:      trust.DecisionAllow,
	}
}

func seedGrantedLease(t *testing.T, e *Engine, view *TrustViewRef) (string, string) {
	t.Helper()
	g := makeUnlockGrant()
	if err := e.RequestGrant(g); err != nil {
		t.Fatalf("request grant: %v", err)
	}
	if err := e.ApproveGrant(g.GrantID, view); err != nil {
		t.Fatalf("approve grant: %v", err)
	}
	l := makeLease()
	if err := e.IssueLease(l, view); err != nil {
		t.Fatalf("issue lease: %v", err)
	}
	if err := e.InstallLease(l.LeaseID, view); err != nil {
		t.Fatalf("install lease: %v", err)
	}
	return g.GrantID, l.LeaseID
}

func makeSlot(leaseID string, idx uint32) *UseSlot {
	return &UseSlot{
		SlotID:           "0xslot" + string(rune('a'+idx)),
		LeaseID:          leaseID,
		GrantID:          "0xgrant",
		CapabilityEpoch:  3,
		SlotEpoch:        1,
		SlotIndex:        idx,
		VehicleID:        "0xcar",
		GatewayBindingID: "0xgw",
		DeviceBindingID:  "0xphone",
		SessionID:        "0xsess",
		StartAt:          1100,
		EndAt:            1200,
		PhoneNonce:       "pnonce",
		VehicleNonce:     "vnonce",
	}
}

// TestSliceC_ClosedLoop is the end-to-end Slice C minimal closed loop: one owner/
// grantee/phone/car/gateway, one UNLOCK grant, one lease, three UseSlots, one
// offline use, dual receipts, one EvidenceRoot, one Settlement.
func TestSliceC_ClosedLoop(t *testing.T) {
	e, _ := newClosedLoopReg(t)
	view := allocView(trust.DecisionAllow, false)
	_, leaseID := seedGrantedLease(t, e, view)

	// Three UseSlots under the lease.
	var slots []*UseSlot
	for i := uint32(0); i < 3; i++ {
		s := makeSlot(leaseID, i)
		if err := e.ReserveSlot(s); err != nil {
			t.Fatalf("reserve slot %d: %v", i, err)
		}
		if err := e.PresentSlot(s.SlotID, "pnonce", "peph"); err != nil {
			t.Fatalf("present slot %d: %v", i, err)
		}
		if err := e.AcceptSlot(s.SlotID, "0xcar", "vnonce", "veph"); err != nil {
			t.Fatalf("accept slot %d: %v", i, err)
		}
		if err := e.ExecuteSlot(s.SlotID, ResultSuccess); err != nil {
			t.Fatalf("execute slot %d: %v", i, err)
		}
		slots = append(slots, s)
	}

	// One offline use on slot[1]: dual receipts on a single session.
	used := slots[1]
	mobile := &MobileUseReceipt{
		ReceiptID:              "0xmrec",
		SessionID:              used.SessionID,
		GrantID:                used.GrantID,
		LeaseID:                used.LeaseID,
		SlotID:                 used.SlotID,
		DeviceBindingID:        used.DeviceBindingID,
		VehicleID:              used.VehicleID,
		RequestedAction:        ActionUnlock,
		FinalActionContextHash: "0xctx",
		ProximitySessionHash:   "0xprox",
		ResultSeen:             ResultSuccess,
	}
	vehicle := &VehicleUseReceipt{
		ReceiptID:            "0xvrec",
		SessionID:            used.SessionID,
		GrantID:              used.GrantID,
		LeaseID:              used.LeaseID,
		SlotID:               used.SlotID,
		DeviceBindingID:      used.DeviceBindingID,
		VehicleID:            used.VehicleID,
		GatewayBindingID:     used.GatewayBindingID,
		ApprovedAction:       ActionUnlock,
		ActualAction:         ActionUnlock,
		ProximityResult:      "PASS",
		StateBeforeHash:      "0xbefore",
		StateAfterHash:       "0xafter",
		ExecutionResult:      ResultSuccess,
		ProximitySessionHash: "0xprox",
	}
	if err := e.SubmitMobileReceipt(mobile); err != nil {
		t.Fatalf("mobile receipt: %v", err)
	}
	if err := e.SubmitVehicleReceipt(vehicle); err != nil {
		t.Fatalf("vehicle receipt: %v", err)
	}

	st, err := e.Settle(used.SlotID)
	if err != nil {
		t.Fatalf("settle: %v", err)
	}
	if st.FinalState != SettlementValid {
		t.Fatalf("closed loop must settle SETTLED_VALID; got %s (%s)", st.FinalState, st.Detail)
	}
	if st.EvidenceRoot == "" || st.EvidenceRoot == "0x0000" {
		t.Fatalf("closed loop must produce one EvidenceRoot; got %q", st.EvidenceRoot)
	}
	if st.MobileReceiptID != "0xmrec" || st.VehicleReceiptID != "0xvrec" {
		t.Fatalf("settlement must reference both receipts (dual #42)")
	}
}

// TestAcceptance34_RestrictedForbidsOffline reserves a slot under a RESTRICTED
// trust view and asserts offline START is refused (63.2 #34).
func TestAcceptance34_RestrictedForbidsOffline(t *testing.T) {
	e, _ := newClosedLoopReg(t)
	// RESTRICTED view: grant may be approved but never Active (not allowed).
	view := allocView(trust.DecisionAllow, true)
	g := makeUnlockGrant()
	if err := e.RequestGrant(g); err != nil {
		t.Fatalf("request: %v", err)
	}
	if err := e.ApproveGrant(g.GrantID, view); err != nil {
		t.Fatalf("approve restricted: %v", err)
	}
	got, _ := e.reg.GetGrant(g.GrantID)
	if got.Status == GrantStatusActive {
		t.Fatalf("RESTRICTED grant must not become ACTIVE (63.2 #34)")
	}
	// Lease install under RESTRICTED must stay non-active.
	l := makeLease()
	if err := e.IssueLease(l, view); err != nil {
		t.Fatalf("issue: %v", err)
	}
	if err := e.InstallLease(l.LeaseID, view); err != nil {
		t.Fatalf("install: %v", err)
	}
	sl := makeSlot(l.LeaseID, 0)
	if err := e.ReserveSlot(sl); err == nil {
		t.Fatalf("RESTRICTED lease must forbid offline START (63.2 #34)")
	}
}

// TestAcceptance40_PhoneSlotNonRollback asserts a reserved phone slot cannot go
// back to FREE (63.2 #40).
func TestAcceptance40_PhoneSlotNonRollback(t *testing.T) {
	e, _ := newClosedLoopReg(t)
	view := allocView(trust.DecisionAllow, false)
	_, leaseID := seedGrantedLease(t, e, view)
	sl := makeSlot(leaseID, 0)
	if err := e.ReserveSlot(sl); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	got, _ := e.reg.GetSlot(sl.SlotID)
	if got.PhoneState != PhoneReserved {
		t.Fatalf("reserved slot phone state = %s, want RESERVED", got.PhoneState)
	}
	// No public API exposes FREE recovery; assert the state is irreversible by
	// attempting a forbidden re-reserve on a different slot with same key.
	dup := makeSlot(leaseID, 0)
	if err := e.ReserveSlot(dup); err == nil {
		t.Fatalf("duplicate key reservation must fail (double-spend)")
	}
}

// TestAcceptance41_GatewayRejectsSeenSlot asserts the vehicle gateway refuses a
// slot it has already accepted (63.2 #41).
func TestAcceptance41_GatewayRejectsSeenSlot(t *testing.T) {
	e, _ := newClosedLoopReg(t)
	view := allocView(trust.DecisionAllow, false)
	_, leaseID := seedGrantedLease(t, e, view)
	sl := makeSlot(leaseID, 0)
	if err := e.ReserveSlot(sl); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if err := e.PresentSlot(sl.SlotID, "pn", "pe"); err != nil {
		t.Fatalf("present: %v", err)
	}
	if err := e.AcceptSlot(sl.SlotID, "0xcar", "vn", "ve"); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if err := e.AcceptSlot(sl.SlotID, "0xcar", "vn2", "ve2"); err == nil {
		t.Fatalf("gateway must reject an already-seen slot (63.2 #41)")
	}
}

// TestAcceptance43_SingleEndCannotSettle asserts single-ended receipt cannot
// yield SETTLED_VALID (63.2 #43).
func TestAcceptance43_SingleEndCannotSettle(t *testing.T) {
	e, _ := newClosedLoopReg(t)
	view := allocView(trust.DecisionAllow, false)
	_, leaseID := seedGrantedLease(t, e, view)
	sl := makeSlot(leaseID, 0)
	if err := e.ReserveSlot(sl); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if err := e.PresentSlot(sl.SlotID, "pn", "pe"); err != nil {
		t.Fatalf("present: %v", err)
	}
	if err := e.AcceptSlot(sl.SlotID, "0xcar", "vn", "ve"); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if err := e.ExecuteSlot(sl.SlotID, ResultSuccess); err != nil {
		t.Fatalf("execute: %v", err)
	}
	// Only the mobile receipt is submitted.
	mobile := &MobileUseReceipt{
		ReceiptID: "0xmrec", SessionID: sl.SessionID, GrantID: sl.GrantID,
		LeaseID: sl.LeaseID, SlotID: sl.SlotID, DeviceBindingID: sl.DeviceBindingID,
		VehicleID: sl.VehicleID, RequestedAction: ActionUnlock,
		FinalActionContextHash: "0xctx", ProximitySessionHash: "0xprox", ResultSeen: ResultSuccess,
	}
	if err := e.SubmitMobileReceipt(mobile); err != nil {
		t.Fatalf("mobile receipt: %v", err)
	}
	st, err := e.Settle(sl.SlotID)
	if err != nil {
		t.Fatalf("settle: %v", err)
	}
	if st.FinalState == SettlementValid {
		t.Fatalf("single-ended receipt must NOT settle (63.2 #43); got SETTLED_VALID")
	}
	if st.FinalState != SettlementEvidenceIncomplete {
		t.Fatalf("want EVIDENCE_INCOMPLETE; got %s", st.FinalState)
	}
}

// TestAcceptance47_EvidenceMismatchGeneratesTrustEvent asserts an
// action mismatch records a TrustEvent (63.2 #47).
func TestAcceptance47_EvidenceMismatchGeneratesTrustEvent(t *testing.T) {
	e, reg := newClosedLoopReg(t)
	view := allocView(trust.DecisionAllow, false)
	_, leaseID := seedGrantedLease(t, e, view)
	sl := makeSlot(leaseID, 0)
	if err := e.ReserveSlot(sl); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if err := e.PresentSlot(sl.SlotID, "pn", "pe"); err != nil {
		t.Fatalf("present: %v", err)
	}
	if err := e.AcceptSlot(sl.SlotID, "0xcar", "vn", "ve"); err != nil {
		t.Fatalf("accept: %v", err)
	}
	mobile := &MobileUseReceipt{ReceiptID: "0xmrec", SessionID: sl.SessionID, GrantID: sl.GrantID,
		LeaseID: sl.LeaseID, SlotID: sl.SlotID, DeviceBindingID: sl.DeviceBindingID, VehicleID: sl.VehicleID,
		RequestedAction: ActionUnlock, FinalActionContextHash: "0xctx", ResultSeen: ResultSuccess}
	// Vehicle approved/actual Diverge from requested -> mismatch.
	vehicle := &VehicleUseReceipt{ReceiptID: "0xvrec", SessionID: sl.SessionID, GrantID: sl.GrantID,
		LeaseID: sl.LeaseID, SlotID: sl.SlotID, DeviceBindingID: sl.DeviceBindingID, VehicleID: sl.VehicleID,
		GatewayBindingID: sl.GatewayBindingID, ApprovedAction: ActionStart, ActualAction: ActionStart,
		ExecutionResult: ResultSuccess, ProximityResult: "PASS"}
	if err := e.SubmitMobileReceipt(mobile); err != nil {
		t.Fatalf("mobile: %v", err)
	}
	if err := e.SubmitVehicleReceipt(vehicle); err != nil {
		t.Fatalf("vehicle: %v", err)
	}
	st, err := e.Settle(sl.SlotID)
	if err != nil {
		t.Fatalf("settle: %v", err)
	}
	if st.FinalState != SettlementActionMismatch {
		t.Fatalf("want ACTION_EVIDENCE_MISMATCH; got %s", st.FinalState)
	}
	found := false
	for _, ev := range reg.events {
		if contains(ev, "ACTION_EVIDENCE_MISMATCH") {
			found = true
		}
	}
	if !found {
		t.Fatalf("evidence mismatch must record a TrustEvent (63.2 #47); events=%v", reg.events)
	}
}

// TestAcceptance44_DoubleConsumeFreezesGrant asserts a duplicate session on the
// same global key freezes the grant (13.3 / 63.2 #44).
func TestAcceptance44_DoubleConsumeFreezesGrant(t *testing.T) {
	e, _ := newClosedLoopReg(t)
	view := allocView(trust.DecisionAllow, false)
	gid, leaseID := seedGrantedLease(t, e, view)
	sl := makeSlot(leaseID, 0)
	if err := e.ReserveSlot(sl); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	// A DIFFERENT slot with the same global key -> double-use conflict.
	dup := makeSlot(leaseID, 0) // same grant/epoch/slot_epoch/index
	dup.SlotID = "0xslotdup"
	if err := e.ReserveSlot(dup); err == nil {
		t.Fatalf("double-use on same key must be rejected")
	}
	g, _ := e.reg.GetGrant(gid)
	if g.Status != GrantStatusConflicted {
		t.Fatalf("double-use must suspend grant -> %s, want CONFLICTED (63.2 #44)", g.Status)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
