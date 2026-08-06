package digitalkey

// V-DIGITAL-KEY acceptance tests (WP5 backend-dev implementation).
//
// Mapping to 06 doc V-DIGITAL-KEY items:
//   - Grant/Lease 分离            -> TestVDigitalKey001_GrantLeaseSeparation
//   - 手机先验车 / 车辆验手机        -> TestVDigitalKey002_PhoneFirstThenVehicle
//   - UseSlot 双端消费             -> covered by 002
//   - 同槽双花                    -> TestVDigitalKey003_SameSlotDoubleSpend
//   - 单端回执                    -> TestVDigitalKey004_SingleEndedReceiptNoSettle
//   - 双回执结算                  -> covered by 004 (both receipts => SETTLED)
//   - RESTRICTED 禁离线 START     -> TestVDigitalKey005_RestrictedNoOfflineStart
//   - 换机不复制私钥/槽            -> TestVDigitalKey006_DeviceChangeNoCopy
//   - Lost/Stolen (丢失策略)      -> TestVDigitalKey007_ReportLost
//   - Rental/Valet/Maintenance   -> TestVDigitalKey008_Profiles
//   - Ownership Transfer (边界)   -> TestVDigitalKey009_OwnershipTransferBoundary

import (
	"testing"
	"time"

	"aegisdrive/trust"
)

func hx(seed int) string {
	// deterministic 0x-prefixed 64-hex id (matches project hx helper).
	b := [32]byte{}
	for i := 0; i < 32; i++ {
		b[i] = byte((seed*31 + i*7) & 0xFF)
	}
	return "0x" + hexEncode(b[:])
}

func hexEncode(b []byte) string {
	const hexc = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, v := range b {
		out[i*2] = hexc[v>>4]
		out[i*2+1] = hexc[v&0x0F]
	}
	return string(out)
}

// nowU is a fixed reference time for determinism.
func nowT() time.Time { return time.Date(2026, 8, 6, 0, 0, 0, 0, time.UTC) }

// makeDecision builds a frozen TrustDecisionSnapshot via the exported trust
// engine. restrictions:
//
//	"allow"  -> unrestricted high profile => ALLOW
//	"deny"   -> REVOKED restriction      => DENY
//	"restricted" -> RESTRICTED restriction => REQUIRE_STEP_UP (no offline START)
func makeDecision(t *testing.T, tag string, restriction trust.RestrictionState) *trust.TrustDecisionSnapshot {
	t.Helper()
	agg := &trust.Aggregate{
		DistinctFinalizedEvents: 30,
		ActivityCredit:          35_000_000,
		AdverseExposure:         0,
	}
	profile := &trust.UnifiedTrustProfile{
		TrustSubjectID: hx(9),
		SpecVersion:    1,
		Aggregate:      agg,
		Level:          trust.TrustLevelHigh,
		Restriction:    restriction,
		ProfileRoot:    hx(88),
	}
	op := "DIGITAL_KEY_OFFLINE_START_" + tag
	d, err := trust.MakeTrustDecision(profile, trust.DecisionInput{OperationID: hx(111), HighRisk: false}, uint64(nowT().Unix()))
	if err != nil {
		t.Fatalf("build decision %s: %v", tag, err)
	}
	_ = op
	return d
}

func newTestEngine() (*Engine, *memRegistry) {
	reg := NewMemRegistry()
	e := NewEngine(reg, nowT)
	return e, reg
}

const (
	vehA    = "0xvehAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	vehB    = "0xvehBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"
	devP1   = "0xdevP1111111111111111111111111111111111111111111111111111111111"
	devP2   = "0xdevP2222222222222222222222222222222222222222222222222222222222"
	ownerO  = "0xownerOlddddddddddddddddddddddddddddddddddddddddddddddddddddddd"
)

func seedGrant(t *testing.T, e *Engine, grantID, deviceID, vehicleID string, p Profile) {
	t.Helper()
	if err := e.IssueGrant(&Grant{
		GrantID: grantID, VehicleID: vehicleID, OwnerID: ownerO,
		GranteeDeviceID: deviceID, Profile: p,
		ValidFrom: nowT(), ValidUntil: nowT().Add(24 * time.Hour),
	}); err != nil {
		t.Fatalf("seed grant: %v", err)
	}
}

func seedLease(t *testing.T, e *Engine, d *trust.TrustDecisionSnapshot, leaseID, grantID, deviceID, vehicleID string) {
	t.Helper()
	if err := e.IssueLease(d, &Lease{
		LeaseID: leaseID, GrantID: grantID, VehicleID: vehicleID,
		DeviceBindingID: deviceID, GatewayBindingID: hx(5),
		Profile: ProfileRental, AllowedActionBitmap: "START",
		SlotStart: 100, SlotEnd: 200, ValidFrom: uint64(nowT().Unix()), ValidUntil: uint64(nowT().Unix())+3600,
	}); err != nil {
		t.Fatalf("seed lease: %v", err)
	}
}

// --- 1) Grant/Lease 分离 -----------------------------------------------------
func TestVDigitalKey001_GrantLeaseSeparation(t *testing.T) {
	e, _ := newTestEngine()
	allow := makeDecision(t, "g1", trust.RestrictionNone)
	if allow.Decision != trust.DecisionAllow {
		t.Fatalf("expected ALLOW decision, got %s", allow.Decision)
	}
	// A grant alone does not carry a decision and is not sufficient for offline.
	seedGrant(t, e, "grant-g1", devP1, vehA, ProfileOwner)
	g, _ := e.reg.GetGrant("grant-g1")
	if g == nil || g.Status != GrantStatusActive {
		t.Fatalf("grant should be active")
	}
	// Attach a lease referencing the ALLOW decision.
	seedLease(t, e, allow, "lease-g1", "grant-g1", devP1, vehA)
	ls, _ := e.reg.GetLease("lease-g1")
	if ls == nil {
		t.Fatalf("lease missing")
	}
	if ls.Status != LeaseStatusActive {
		t.Fatalf("ALLOW-backed lease should be active, got %s", ls.Status)
	}
	if ls.TrustDecisionSnapshotID != allow.TrustDecisionID {
		t.Fatalf("lease does not reference the decision: %s != %s", ls.TrustDecisionSnapshotID, allow.TrustDecisionID)
	}
}

// --- 2)+3) 手机先验车 / 车辆验手机 / 同槽双花 ---------------------------------
func TestVDigitalKey002_PhoneFirstThenVehicle(t *testing.T) {
	e, _ := newTestEngine()
	allow := makeDecision(t, "p", trust.RestrictionNone)
	seedGrant(t, e, "grant-p", devP1, vehA, ProfileRental)
	seedLease(t, e, allow, "lease-p", "grant-p", devP1, vehA)

	// First consumption (phone opens slot).
	s := &Slot{SlotID: hx(201), LeaseID: "lease-p", VehicleID: vehA, DeviceID: devP1, StartAt: 100, EndAt: 150}
	claimed, err := e.StartUse(s, vehA)
	if err != nil {
		t.Fatalf("StartUse: %v", err)
	}
	if claimed.Status != SlotStatusStarted {
		t.Fatalf("expected STARTED after dual-end consumption, got %s", claimed.Status)
	}
	if !claimed.PhoneIssued || !claimed.VehicleSeen {
		t.Fatalf("both ends must be consumed")
	}
}

func TestVDigitalKey003_SameSlotDoubleSpend(t *testing.T) {
	e, _ := newTestEngine()
	allow := makeDecision(t, "ds", trust.RestrictionNone)
	seedGrant(t, e, "grant-ds", devP1, vehA, ProfileRental)
	seedLease(t, e, allow, "lease-ds", "grant-ds", devP1, vehA)

	slot := &Slot{SlotID: hx(301), LeaseID: "lease-ds", VehicleID: vehA, DeviceID: devP1, StartAt: 100, EndAt: 150}
	if _, err := e.StartUse(slot, vehA); err != nil {
		t.Fatalf("first use: %v", err)
	}
	// Re-open same slot => double-spend rejected.
	if err := e.openSlot(&Slot{SlotID: hx(301), LeaseID: "lease-ds", VehicleID: vehA, DeviceID: devP1, StartAt: 100, EndAt: 150}); err == nil {
		t.Fatalf("same-slot re-open must be rejected as double-spend")
	}
	// Claim again => rejected (already VehicleSeen).
	if _, err := e.claimSlot(hx(301), vehA); err == nil {
		t.Fatalf("vehicle double-claim must be rejected")
	}
	// Wrong vehicle cannot claim.
	if _, err := e.claimSlot(hx(301), vehB); err == nil {
		t.Fatalf("wrong-vehicle claim must be rejected")
	}
}

// --- 4) 单端回执不结算 / 双回执结算 --------------------------------------------
func TestVDigitalKey004_SingleEndedReceiptNoSettle(t *testing.T) {
	e, _ := newTestEngine()
	allow := makeDecision(t, "rc", trust.RestrictionNone)
	seedGrant(t, e, "grant-rc", devP1, vehA, ProfileRental)
	seedLease(t, e, allow, "lease-rc", "grant-rc", devP1, vehA)

	if _, err := e.StartUse(&Slot{SlotID: hx(401), LeaseID: "lease-rc", VehicleID: vehA, DeviceID: devP1, StartAt: 100, EndAt: 150}, vehA); err != nil {
		t.Fatalf("start: %v", err)
	}
	// Submit only the START receipt.
	slot, err := e.SubmitStartReceipt("rcpt-start-1", hx(401), devP1)
	if err != nil {
		t.Fatalf("start receipt: %v", err)
	}
	if slot.Status != SlotStatusPending {
		t.Fatalf("single-ended receipt must leave slot PENDING (not settlement), got %s", slot.Status)
	}
	// Now submit the END receipt => both present => SETTLED.
	slot, err = e.SubmitEndReceipt("rcpt-end-1", hx(401), devP1)
	if err != nil {
		t.Fatalf("end receipt: %v", err)
	}
	if slot.Status != SlotStatusSettled {
		t.Fatalf("dual receipts must settle the slot, got %s", slot.Status)
	}
	// Duplicate start receipt rejected.
	if _, err := e.SubmitStartReceipt("rcpt-start-dup", hx(401), devP1); err == nil {
		t.Fatalf("duplicate start receipt must be rejected")
	}
}

// --- 5) RESTRICTED 禁离线 START ----------------------------------------------
func TestVDigitalKey005_RestrictedNoOfflineStart(t *testing.T) {
	e, _ := newTestEngine()
	restricted := makeDecision(t, "r5", trust.RestrictionRestricted)
	// RESTRICTED should yield REQUIRE_STEP_UP (never ALLOW).
	if restricted.Decision != trust.DecisionRequireStepUp && restricted.Decision != trust.DecisionRequireMultiDomain {
		t.Fatalf("restricted decision should be step-up gated, got %s", restricted.Decision)
	}
	seedGrant(t, e, "grant-r5", devP1, vehA, ProfileRental)
	seedLease(t, e, restricted, "lease-r5", "grant-r5", devP1, vehA)
	ls, _ := e.reg.GetLease("lease-r5")
	if ls.Status != LeaseStatusPending {
		t.Fatalf("non-ALLOW decision must put lease in PENDING/RESTRICTED, got %s", ls.Status)
	}
	// Offline START must be forbidden.
	if _, err := e.StartUse(&Slot{SlotID: hx(501), LeaseID: "lease-r5", VehicleID: vehA, DeviceID: devP1, StartAt: 100, EndAt: 150}, vehA); err == nil {
		t.Fatalf("RESTRICTED lease must forbid offline START")
	}
	// DENY decision => lease pending and offline blocked.
	deny := makeDecision(t, "deny", trust.RestrictionRevoked)
	if deny.Decision != trust.DecisionDeny {
		t.Fatalf("revoked should DENY, got %s", deny.Decision)
	}
	seedGrant(t, e, "grant-deny", devP1, vehA, ProfileRental)
	seedLease(t, e, deny, "lease-deny", "grant-deny", devP1, vehA)
	if _, err := e.StartUse(&Slot{SlotID: hx(502), LeaseID: "lease-deny", VehicleID: vehA, DeviceID: devP1, StartAt: 100, EndAt: 150}, vehA); err == nil {
		t.Fatalf("DENY decision must forbid offline START")
	}
}

// --- 6) 换机不复制私钥/槽 ------------------------------------------------------
func TestVDigitalKey006_DeviceChangeNoCopy(t *testing.T) {
	e, _ := newTestEngine()
	allow := makeDecision(t, "dc", trust.RestrictionNone)
	seedGrant(t, e, "grant-dc", devP1, vehA, ProfileRental)
	seedLease(t, e, allow, "lease-dc", "grant-dc", devP1, vehA)

	// Device P1 uses the slot.
	if _, err := e.StartUse(&Slot{SlotID: hx(601), LeaseID: "lease-dc", VehicleID: vehA, DeviceID: devP1, StartAt: 100, EndAt: 150}, vehA); err != nil {
		t.Fatalf("P1 use: %v", err)
	}
	// A second (new) device P2 must NOT be able to reuse P1's consumed slot.
	if err := e.openSlot(&Slot{SlotID: hx(601), LeaseID: "lease-dc", VehicleID: vehA, DeviceID: devP2, StartAt: 100, EndAt: 150}); err == nil {
		t.Fatalf("new device must not reuse already-consumed slot (换机不复制槽)")
	}
	// P2 has no lease on this vehicle, so cannot open a slot at all.
	if _, err := e.StartUse(&Slot{SlotID: hx(602), LeaseID: "lease-dc", VehicleID: vehA, DeviceID: devP2, StartAt: 100, EndAt: 150}, vehA); err == nil {
		t.Fatalf("unbound new device must not open a slot (换机不复制私钥)")
	}
}

// --- 7) Lost / Stolen (丢失策略) ----------------------------------------------
func TestVDigitalKey007_ReportLost(t *testing.T) {
	e, _ := newTestEngine()
	allow := makeDecision(t, "lost", trust.RestrictionNone)
	seedGrant(t, e, "grant-lost", devP1, vehA, ProfileRental)
	seedLease(t, e, allow, "lease-lost", "grant-lost", devP1, vehA)
	// Open an in-progress slot.
	if _, err := e.StartUse(&Slot{SlotID: hx(701), LeaseID: "lease-lost", VehicleID: vehA, DeviceID: devP1, StartAt: 100, EndAt: 150}, vehA); err != nil {
		t.Fatalf("pre-lost use: %v", err)
	}
	if err := e.ReportLost(devP1, vehA, "phone stolen"); err != nil {
		t.Fatalf("report lost: %v", err)
	}
	ls, _ := e.reg.GetLease("lease-lost")
	if ls.Status != LeaseStatusTerminated {
		t.Fatalf("lost lease must be terminated, got %s", ls.Status)
	}
	slot, _ := e.reg.GetSlot(hx(701))
	if slot.Status != SlotStatusAborted {
		t.Fatalf("open slot must be aborted on lost, got %s", slot.Status)
	}
	// A lost lease must not authorize START.
	if _, err := e.StartUse(&Slot{SlotID: hx(702), LeaseID: "lease-lost", VehicleID: vehA, DeviceID: devP1, StartAt: 100, EndAt: 150}, vehA); err == nil {
		t.Fatalf("lost lease must forbid offline START")
	}
}

// --- 8) Rental / Valet / Maintenance profile ---------------------------------
func TestVDigitalKey008_Profiles(t *testing.T) {
	e, _ := newTestEngine()
	allow := makeDecision(t, "prof", trust.RestrictionNone)
	profiles := []Profile{ProfileOwner, ProfileRental, ProfileValet, ProfileMaintenance}
	for i, p := range profiles {
		grantID := hx(8000 + i)
		seedGrant(t, e, grantID, devP1, vehA, p)
		lsID := hx(8100 + i)
		seedLease(t, e, allow, lsID, grantID, devP1, vehA)
		g, _ := e.reg.GetGrant(grantID)
		if g.Profile != p {
			t.Fatalf("grant profile mismatch: %s != %s", g.Profile, p)
		}
	}
	// Invalid profile rejected fail-closed.
	if err := e.IssueGrant(&Grant{GrantID: hx(99), VehicleID: vehA, OwnerID: ownerO, GranteeDeviceID: devP1, Profile: Profile("ADMIN")}); err == nil {
		t.Fatalf("invalid profile must be rejected")
	}
}

// --- 9) Ownership Transfer 边界 (旧 Lease 离线边界诚实处理) --------------------
func TestVDigitalKey009_OwnershipTransferBoundary(t *testing.T) {
	e, _ := newTestEngine()
	allow := makeDecision(t, "xfer", trust.RestrictionNone)
	seedGrant(t, e, "grant-xfer", devP1, vehA, ProfileRental)
	seedLease(t, e, allow, "lease-xfer", "grant-xfer", devP1, vehA)
	// A slot in progress.
	if _, err := e.StartUse(&Slot{SlotID: hx(901), LeaseID: "lease-xfer", VehicleID: vehA, DeviceID: devP1, StartAt: 100, EndAt: 200}, vehA); err != nil {
		t.Fatalf("pre-transfer use: %v", err)
	}
	boundary := nowT().Add(30 * time.Minute)
	if err := e.TransferHandler(ownerO, vehA, boundary); err != nil {
		t.Fatalf("transfer handler: %v", err)
	}
	ls, _ := e.reg.GetLease("lease-xfer")
	if ls.Status != LeaseStatusTerminated {
		t.Fatalf("old-owner lease must terminate at transfer boundary, got %s", ls.Status)
	}
	slot, _ := e.reg.GetSlot(hx(901))
	if slot.Status != SlotStatusAborted {
		t.Fatalf("old-owner open slot must abort at transfer, got %s", slot.Status)
	}
	// Old lease must not authorize START after transfer.
	if _, err := e.StartUse(&Slot{SlotID: hx(902), LeaseID: "lease-xfer", VehicleID: vehA, DeviceID: devP1, StartAt: 100, EndAt: 200}, vehA); err == nil {
		t.Fatalf("transferred-away lease must forbid offline START")
	}
}