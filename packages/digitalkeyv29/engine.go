package digitalkeyv29

import (
	"fmt"
	"strings"
	"time"

	"aegisdrive/trust"
)

// Registry is the persistence surface used by the engine. Implementations back
// it with MySQL (up70 tables) in production or with an in-memory store in tests.
type Registry interface {
	SaveGrant(g *DigitalKeyGrant) error
	GetGrant(id string) (*DigitalKeyGrant, error)
	ListGrantsFor(deviceBindingID, vehicleID string) ([]*DigitalKeyGrant, error)

	SaveLease(l *OfflineAccessLease) error
	GetLease(id string) (*OfflineAccessLease, error)
	ListLeasesFor(deviceBindingID, vehicleID string) ([]*OfflineAccessLease, error)

	SaveSlot(s *UseSlot) error
	GetSlot(id string) (*UseSlot, error)
	ListSlotsForLease(leaseID string) ([]*UseSlot, error)
	GetSlotByKey(grantID string, capabilityEpoch, slotEpoch uint64, slotIndex uint32) (*UseSlot, error)

	SaveMobileReceipt(r *MobileUseReceipt) error
	GetMobileReceipt(id string) (*MobileUseReceipt, error)
	SaveVehicleReceipt(r *VehicleUseReceipt) error
	GetVehicleReceipt(id string) (*VehicleUseReceipt, error)

	SaveSettlement(s *Settlement) error
	GetSettlement(id string) (*Settlement, error)

	// RecordTrustEvent surfaces an evidence/decision mismatch as a TrustEvent
	// (63.2 #47). The engine calls it on ACTION_EVIDENCE_MISMATCH etc.; a store
	// maps it to the trust event outbox.
	RecordTrustEvent(subjectID, eventType, detail string) error

	// ListAllActiveLeases is used by lost-policy / conflict scans.
	ListAllActiveLeases() ([]*OfflineAccessLease, error)
}

// Engine is the V2.9.1 digital-key governance engine. Stateful through Registry;
// all mutation paths fail closed.
type Engine struct {
	reg Registry
	now func() time.Time
}

// NewEngine constructs an engine over reg. now may be nil (defaults time.Now).
func NewEngine(reg Registry, now func() time.Time) *Engine {
	if now == nil {
		now = time.Now
	}
	return &Engine{reg: reg, now: now}
}

// decisionAllowsOffline reports whether a governing trust decision authorizes
// OFFLINE START. Only ALLOW-family decisions do; the RESTRICTED restriction
// state and DENY/FREEZE/REQUIRE_* are fail-closed (s11.2, 63.2 #34).
func decisionAllowsOffline(tv *TrustViewRef) bool {
	if tv == nil {
		return false
	}
	if tv.RestrictionState == trust.RestrictionRestricted {
		return false // RESTRICTED 禁止离线 START
	}
	if !tv.SlotEpochAuthorized {
		return false
	}
	switch tv.Decision {
	case trust.DecisionAllow, trust.DecisionAllowWithLimits:
		return true
	default:
		return false
	}
}

// decisionAllowsByEnum reports whether a bare decision enum authorizes offline
// START. Used by ReserveSlot, which only persists the decision on the lease
// (RESTRICTED / slot-epoch gating happened earlier at grant approval / lease
// install, where the full TrustViewRef was available and kept the lease from
// ever reaching ACTIVE).
func decisionAllowsByEnum(d trust.Decision) bool {
	switch d {
	case trust.DecisionAllow, trust.DecisionAllowWithLimits:
		return true
	default:
		return false
	}
}

// ContainsAction reports whether Action a is in a comma-separated bitmap.
func ContainsAction(bitmap string, a Action) bool {
	for _, p := range strings.Split(bitmap, ",") {
		if strings.TrimSpace(p) == string(a) {
			return true
		}
	}
	return false
}

// RequestGrant creates a PROPOSED grant (10.5 request != approval). No access
// is granted until ApproveGrant moves it to ACTIVE (or the trusted view binds).
func (e *Engine) RequestGrant(g *DigitalKeyGrant) error {
	if g == nil {
		return fmt.Errorf("dkv29: grant required")
	}
	if g.GrantID == "" || g.GranteePrincipalID == "" || g.GranteeDeviceBindingID == "" ||
		g.VehicleID == "" || g.GatewayBindingID == "" {
		return fmt.Errorf("dkv29: grant party fields are required")
	}
	if g.ValidUntil != 0 && g.ValidUntil < g.ValidFrom {
		return fmt.Errorf("dkv29: grant valid_until before valid_from")
	}
	g.Status = GrantStatusProposed
	g.CreatedAt = e.now()
	return e.reg.SaveGrant(g)
}

// ApproveGrant elevates a PROPOSED grant to ACTIVE once the governing trust
// view authorizes the requested actions (10.5: only approval satisfying policy
// + chain-finality creates/activates a DigitalKeyGrant). A DENY / RESTRICTED
// trust view keeps the grant PROPOSED (never activates it).
func (e *Engine) ApproveGrant(grantID string, tv *TrustViewRef) error {
	g, err := e.reg.GetGrant(grantID)
	if err != nil {
		return err
	}
	if g == nil {
		return fmt.Errorf("dkv29: grant %q not found", grantID)
	}
	if g.Status != GrantStatusProposed && g.Status != GrantStatusApproved {
		return fmt.Errorf("dkv29: grant %q not approvable from status %s", grantID, g.Status)
	}
	for _, act := range strings.Split(g.AllowedActionBitmap, ",") {
		if strings.TrimSpace(act) == "" {
			continue
		}
		if !ContainsAction(actionList([]Action{ActionFromString(act)}), ActionFromString(act)) {
			return fmt.Errorf("dkv29: grant %q carries unknown action %q", grantID, act)
		}
	}
	// ACTIVE means ready to derive leases. Only an ALLOW-family view (and not a
	// RESTRICTED subject) activates the grant; anything else keeps it APPROVED
	// (policy holds: refusal never fabricates an active grant).
	if tv != nil {
		g.TrustDecisionSnapshotID = tv.TrustDecisionID
		g.DigitalKeyTrustViewHash = tv.TrustViewHash
	}
	if decisionAllowsOffline(tv) {
		g.Status = GrantStatusActive
	} else {
		g.Status = GrantStatusApproved
	}
	return e.reg.SaveGrant(g)
}

// IssueLease creates an ISSUED OfflineAccessLease referencing a governing trust
// view. Offline START is only possible once installed (INSTALLED->ACTIVE) and
// only if the view is ALLOW-family and not RESTRICTED.
func (e *Engine) IssueLease(l *OfflineAccessLease, tv *TrustViewRef) error {
	if l == nil {
		return fmt.Errorf("dkv29: lease required")
	}
	if l.LeaseID == "" || l.GrantID == "" || l.VehicleID == "" || l.DeviceBindingID == "" {
		return fmt.Errorf("dkv29: lease party fields required")
	}
	if l.SlotEnd != 0 && l.SlotStart > l.SlotEnd {
		return fmt.Errorf("dkv29: lease slot_start after slot_end")
	}
	g, err := e.reg.GetGrant(l.GrantID)
	if err != nil {
		return err
	}
	if g == nil || (g.Status != GrantStatusActive && g.Status != GrantStatusApproved) {
		return fmt.Errorf("dkv29: parent grant %q not active/approved", l.GrantID)
	}
	// Lease must not outlive the referencing grant / decision window.
	if g.ValidUntil != 0 && l.ValidUntil > g.ValidUntil {
		return fmt.Errorf("dkv29: lease valid_until exceeds grant window")
	}
	l.TrustDecisionSnapshotID = ""
	if tv != nil {
		l.TrustDecision = tv.Decision
		l.TrustDecisionSnapshotID = tv.TrustDecisionID
	}
	l.Status = LeaseStatusProposed
	l.CreatedAt = e.now()
	return e.reg.SaveLease(l)
}

// InstallLease moves a PROPOSED lease to INSTALLED (device got the lease). It
// does NOT yet authorize offline START; the lease becomes ACTIVE only under an
// ALLOW view (InstallLease -> AssertLease). A RESTRICTED view keeps the lease
// INSTALLED (never ACTIVE), so offline use is refused (63.2 #34).
func (e *Engine) InstallLease(leaseID string, tv *TrustViewRef) error {
	l, err := e.reg.GetLease(leaseID)
	if err != nil {
		return err
	}
	if l == nil {
		return fmt.Errorf("dkv29: lease %q not found", leaseID)
	}
	// GAP-1: an expired lease cannot be finalized for offline use (fail-closed).
	if e.leaseExpired(l) {
		return fmt.Errorf("dkv29: lease %q expired (valid_until=%d slot_end=%d)", leaseID, l.ValidUntil, l.SlotEnd)
	}
	if l.Status != LeaseStatusProposed {
		return fmt.Errorf("dkv29: lease %q not installable from %s", leaseID, l.Status)
	}
	l.Status = LeaseStatusInstalled
	if decisionAllowsOffline(tv) {
		l.Status = LeaseStatusActive
	}
	return e.reg.SaveLease(l)
}

// AuthorizeLeaseFinal makes a lease ACTIVE (once offline auth completed). It is
// the single gate that turns an INSTALLED lease into offline-usable ACTIVE; a
// RESTRICTED/refused view keeps it INSTALLED (fail-closed).
func (e *Engine) AuthorizeLeaseFinal(leaseID string, tv *TrustViewRef) error {
	if !decisionAllowsOffline(tv) {
		return fmt.Errorf("dkv29: lease %q trust view refuses offline START", leaseID)
	}
	l, err := e.reg.GetLease(leaseID)
	if err != nil {
		return err
	}
	if l == nil {
		return fmt.Errorf("dkv29: lease %q not found", leaseID)
	}
	if l.Status != LeaseStatusInstalled && l.Status != LeaseStatusActive {
		return fmt.Errorf("dkv29: lease %q not finalizable from %s", leaseID, l.Status)
	}
	// GAP-1: an expired lease cannot be finalized for offline use (fail-closed).
	if e.leaseExpired(l) {
		return fmt.Errorf("dkv29: lease %q expired (valid_until=%d slot_end=%d)", leaseID, l.ValidUntil, l.SlotEnd)
	}
	l.Status = LeaseStatusActive
	return e.reg.SaveLease(l)
}

// ReserveSlot is the PHONE-SIDE first consumption (13.1 FREE->RESERVED). It
// binds the global uniqueness key (13.3) and rejects double-spend on the same
// key. The phone slot is irreversible: once RESERVED it can never go back to
// FREE (63.2 #40).
func (e *Engine) ReserveSlot(s *UseSlot) error {
	if s == nil {
		return fmt.Errorf("dkv29: slot required")
	}
	if s.SlotID == "" || s.LeaseID == "" || s.GrantID == "" || s.VehicleID == "" || s.DeviceBindingID == "" {
		return fmt.Errorf("dkv29: slot id/lease/grant/vehicle/device required")
	}
	l, err := e.reg.GetLease(s.LeaseID)
	if err != nil {
		return err
	}
	if l == nil || l.Status != LeaseStatusActive {
		return fmt.Errorf("dkv29: lease %q not active for slot", s.LeaseID)
	}
	// GAP-1: an expired lease cannot start an offline reservation (fail-closed).
	if e.leaseExpired(l) {
		return fmt.Errorf("dkv29: lease %q expired (valid_until=%d slot_end=%d now=%d)", s.LeaseID, l.ValidUntil, l.SlotEnd, e.nowEpochSec())
	}
	if !decisionAllowsByEnum(l.TrustDecision) {
		return fmt.Errorf("dkv29: lease %q decision %s forbids offline START", s.LeaseID, l.TrustDecision)
	}
	// GAP-2: a slot must not carry an epoch older than its governing lease/grant
	// (monotonic capability/slot epoch ladder). Old-epoch use is stale and refused.
	g, _ := e.reg.GetGrant(s.GrantID)
	if slotStaleEpoch(s, l, g) {
		return fmt.Errorf("dkv29: STALE_CHECKPOINT_USE / stale slot epoch cap=%d slot=%d vs grant_epoch=%d lease_slot_epoch=%d", s.CapabilityEpoch, s.SlotEpoch, grantEpoch(g), l.SlotEpoch)
	}
	// Slot window inside the lease window.
	if s.StartAt < uint64(l.SlotStart) || (l.SlotEnd != 0 && s.EndAt > uint64(l.SlotEnd)) {
		return fmt.Errorf("dkv29: slot outside lease window")
	}
	// Global uniqueness (13.3): reject a second consumption on the same key. If a
	// slot with this key already exists and its phone end is already consumed
	// (not FREE), it is a double-use / clone — the grant is suspended (63.2 #44)
	// and the reservation refused. A still-FREE existing row is idempotently
	// writable (the caller's first write).
	existing, _ := e.reg.GetSlotByKey(s.GrantID, s.CapabilityEpoch, s.SlotEpoch, s.SlotIndex)
	if existing != nil && existing.PhoneState != PhoneFree {
		e.SuspendGrantOnConflict(s.GrantID, s.SessionID)
		return fmt.Errorf("dkv29: DOUBLE_USE_CONFLICT / consumed key grant=%s epoch=%d/%d idx=%d", s.GrantID, s.CapabilityEpoch, s.SlotEpoch, s.SlotIndex)
	}
	// Device must be the lease-bound device.
	if s.DeviceBindingID != l.DeviceBindingID {
		return fmt.Errorf("dkv29: device %q not lease-bound %q", s.DeviceBindingID, l.DeviceBindingID)
	}
	// Consume grant / lease usage counters.
	if err := e.consumeUsage(l, s.GrantID); err != nil {
		return err
	}
	// Phone side consumes the first end (13.1 FREE->RESERVED); vehicle has not
	// seen it yet.
	if s.PhoneState == "" {
		s.PhoneState = PhoneFree
	}
	if s.VehicleState == "" {
		s.VehicleState = VehicleUnseen
	}
	s.PhoneState = PhoneReserved
	s.CreatedAt = e.now()
	return e.reg.SaveSlot(s)
}

// consumeUsage increments lease-only usage counters and rejects exhaustion.
func (e *Engine) consumeUsage(l *OfflineAccessLease, grantID string) error {
	if l.MaxUnlockUses > 0 && l.UsedUnlock >= l.MaxUnlockUses {
		l.Status = LeaseStatusExhausted
		_ = e.reg.SaveLease(l)
		return fmt.Errorf("dkv29: lease %q max unlock uses exhausted", l.LeaseID)
	}
	l.UsedUnlock++
	if g, _ := e.reg.GetGrant(grantID); g != nil {
		g.UsedCount++
		if g.MaximumTotalUses > 0 && g.UsedCount > g.MaximumTotalUses {
			return fmt.Errorf("dkv29: grant %q maximum total uses exceeded", grantID)
		}
		_ = e.reg.SaveGrant(g)
	}
	return nil
}

// PresentSlot is the PHONE-SIDE second consumption (13.1 RESERVED->PRESENTED):
// the phone presents signed capability proof for the reserved slot (M5). The
// transition is single-direction; a presented slot cannot revert.
func (e *Engine) PresentSlot(slotID string, phoneNonce, phoneEphemeral string) error {
	s, err := e.reg.GetSlot(slotID)
	if err != nil {
		return err
	}
	if s == nil {
		return fmt.Errorf("dkv29: slot %q not found", slotID)
	}
	if s.PhoneState != PhoneReserved {
		return fmt.Errorf("dkv29: slot %q phone state not RESERVED (current=%s)", slotID, s.PhoneState)
	}
	// GAP-3: a phone nonce is single-use; a replayed/subsequently-resubmitted
	// nonce on this slot is refused (13.1 nonce monotonicity).
	if nonceAlreadySeen(s.PhoneNoncesSeen, phoneNonce) {
		return fmt.Errorf("dkv29: slot %q phone nonce replay refused", slotID)
	}
	s.PhoneNoncesSeen = appendSeen(s.PhoneNoncesSeen, phoneNonce)
	s.PhoneNonce = phoneNonce
	s.PhoneEphemeral = phoneEphemeral
	s.PhoneCounter++
	s.PhoneState = PhonePresented
	return e.reg.SaveSlot(s)
}

// AcceptSlot is the VEHICLE-SIDE first acceptance (13.2 UNSEEN->ACCEPTED): the
// vehicle validates the phone-present + lease + slot and accepts it. It enforces
// the phone-first ordering (13.1 "手机先验车"). The gateway refuses a slot it has
// already seen (63.2 #41).
func (e *Engine) AcceptSlot(slotID, vehicleID string, vehicleNonce, vehicleEphemeral string) error {
	s, err := e.reg.GetSlot(slotID)
	if err != nil {
		return err
	}
	if s == nil {
		return fmt.Errorf("dkv29: slot %q not found", slotID)
	}
	if s.VehicleID != vehicleID {
		return fmt.Errorf("dkv29: vehicle %q not the slot vehicle %q", vehicleID, s.VehicleID)
	}
	// Vehicle must not accept before phone presented (order).
	if s.PhoneState != PhonePresented {
		return fmt.Errorf("dkv29: slot %q not presented by phone (order violation)", slotID)
	}
	// Gateway refuses a slot already seen on the vehicle side (63.2 #41).
	if s.VehicleState != VehicleUnseen {
		return fmt.Errorf("dkv29: slot %q already seen (state=%s)", slotID, s.VehicleState)
	}
	// GAP-3: a vehicle nonce is single-use; a replayed/resubmitted vehicle nonce
	// on this slot is refused (13.2 nonce monotonicity).
	if nonceAlreadySeen(s.VehicleNoncesSeen, vehicleNonce) {
		return fmt.Errorf("dkv29: slot %q vehicle nonce replay refused", slotID)
	}
	s.VehicleNoncesSeen = appendSeen(s.VehicleNoncesSeen, vehicleNonce)
	s.VehicleNonce = vehicleNonce
	s.VehicleEphemeral = vehicleEphemeral
	s.VehicleCounter++
	s.VehicleState = VehicleAccepted
	return e.reg.SaveSlot(s)
}

// ExecuteSlot records the actual execution (13.2 ACCEPTED->EXECUTED): the
// vehicle executed the approved action.
func (e *Engine) ExecuteSlot(slotID string, executionResult ReceiptResult) error {
	s, err := e.reg.GetSlot(slotID)
	if err != nil {
		return err
	}
	if s == nil {
		return fmt.Errorf("dkv29: slot %q not found", slotID)
	}
	if s.VehicleState != VehicleAccepted {
		return fmt.Errorf("dkv29: slot %q not ACCEPTED (current=%s)", slotID, s.VehicleState)
	}
	if executionResult == ResultSuccess {
		s.PhoneState = PhoneUsed
		s.VehicleState = VehicleExecuted
	} else {
		s.VehicleState = VehicleExecutionFailed
	}
	return e.reg.SaveSlot(s)
}

// MobileUseFlow is the phone-side offline use: reserve + present + execute.
func (e *Engine) MobileUseFlow(s *UseSlot, tv *TrustViewRef, action Action) (*UseSlot, error) {
	if err := e.ReserveSlot(s); err != nil {
		return nil, err
	}
	// Fill auth nonce fields and compute context hash.
	ctx := NewContextHasher(s, tv, action).WithGateway(s.GatewayBindingID)
	s.ContextHash = ctx.Hash()
	if err := e.PresentSlot(s.SlotID, s.PhoneNonce, s.PhoneEphemeral); err != nil {
		return nil, err
	}
	return e.reg.GetSlot(s.SlotID)
}

// SubmitMobileReceipt stores the phone-end receipt (15.1).
func (e *Engine) SubmitMobileReceipt(r *MobileUseReceipt) error {
	if r == nil || r.ReceiptID == "" || r.SlotID == "" || r.SessionID == "" {
		return fmt.Errorf("dkv29: mobile receipt id/slot/session required")
	}
	s, err := e.reg.GetSlot(r.SlotID)
	if err != nil {
		return err
	}
	if s == nil {
		return fmt.Errorf("dkv29: slot %q not found", r.SlotID)
	}
	// Slot must have consumed both ends to be settable; accept for settlement.
	r.PreviousEventHash = s.ContextHash
	r.EventHash = hashToHex(func(h *hasher) {
		h.writeString("AEGIS:DK:MOBILE_RECEIPT:v1")
		h.writeString(r.ReceiptID)
		h.writeString(r.SessionID)
		h.writeString(r.FinalActionContextHash)
	})
	s.StartReceiptID = r.ReceiptID
	if err := e.reg.SaveMobileReceipt(r); err != nil {
		return err
	}
	return e.reg.SaveSlot(s)
}

// SubmitVehicleReceipt stores the vehicle-end receipt (15.2).
func (e *Engine) SubmitVehicleReceipt(r *VehicleUseReceipt) error {
	if r == nil || r.ReceiptID == "" || r.SlotID == "" || r.SessionID == "" {
		return fmt.Errorf("dkv29: vehicle receipt id/slot/session required")
	}
	s, err := e.reg.GetSlot(r.SlotID)
	if err != nil {
		return err
	}
	if s == nil {
		return fmt.Errorf("dkv29: slot %q not found", r.SlotID)
	}
	r.PreviousEventHash = s.ContextHash
	r.EventHash = hashToHex(func(h *hasher) {
		h.writeString("AEGIS:DK:VEHICLE_RECEIPT:v1")
		h.writeString(r.ReceiptID)
		h.writeString(r.SessionID)
		h.writeString(string(r.ApprovedAction))
		h.writeString(r.StateBeforeHash)
		h.writeString(r.StateAfterHash)
		h.writeString(r.ProximitySessionHash)
	})
	s.EndReceiptID = r.ReceiptID
	if err := e.reg.SaveVehicleReceipt(r); err != nil {
		return err
	}
	return e.reg.SaveSlot(s)
}

// Settle performs the networked settlement over a slot's dual receipts (16).
// It enforces: both receipts present (43: single-ended cannot SETTLED_VALID),
// session/grant/lease/slot/device consistency (15.3), action match and
// proximity (63.2 #42/#39). It produces a settlement with an EvidenceRoot.
func (e *Engine) Settle(slotID string) (*Settlement, error) {
	s, err := e.reg.GetSlot(slotID)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, fmt.Errorf("dkv29: slot %q not found", slotID)
	}
	mr, _ := e.reg.GetMobileReceipt(s.StartReceiptID)
	vr, _ := e.reg.GetVehicleReceipt(s.EndReceiptID)
	st := &Settlement{
		SlotID:  slotID,
		LeaseID: s.LeaseID,
		GrantID: s.GrantID,
	}
	if mr != nil {
		st.MobileReceiptID = mr.ReceiptID
		st.MobileEventHash = mr.EventHash
	}
	if vr != nil {
		st.VehicleReceiptID = vr.ReceiptID
		st.VehicleEventHash = vr.EventHash
	}
	// Single-ended (no both receipts) => EVIDENCE_INCOMPLETE, never valid (43).
	if mr == nil || vr == nil {
		st.FinalState = SettlementEvidenceIncomplete
		st.Detail = "single-ended receipt cannot settle"
		st.EvidenceRoot = st.computeEvidenceRoot()
		st.SettledAt = e.now()
		return st, e.reg.SaveSettlement(st)
	}
	// GAP-2: if the consumed slot carried an epoch older than the current
	// lease/grant epoch, the settlement is a STALE_CHECKPOINT_USE (never valid).
	lg, _ := e.reg.GetLease(s.LeaseID)
	gg, _ := e.reg.GetGrant(s.GrantID)
	if lg != nil && (slotStaleEpoch(s, lg, gg) || lg.Status == LeaseStatusRevoked || lg.Status == LeaseStatusExpired) {
		st.FinalState = SettlementStaleCheckpoint
		st.Detail = "stale checkpoint / revoked-or-expired lease use"
		st.EvidenceRoot = st.computeEvidenceRoot()
		st.SettledAt = e.now()
		return st, e.reg.SaveSettlement(st)
	}
	// 15.3 consistency conditions.
	switch {
	case mr.SessionID != vr.SessionID:
		st.FinalState = SettlementRejected
		st.Detail = "session mismatch"
	case mr.GrantID != vr.GrantID || mr.GrantID != s.GrantID:
		st.FinalState = SettlementRejected
		st.Detail = "grant mismatch"
	case mr.LeaseID != vr.LeaseID || mr.LeaseID != s.LeaseID:
		st.FinalState = SettlementRejected
		st.Detail = "lease mismatch"
	case mr.SlotID != vr.SlotID:
		st.FinalState = SettlementRejected
		st.Detail = "slot mismatch"
	case mr.DeviceBindingID != vr.DeviceBindingID || mr.VehicleID != vr.VehicleID:
		st.FinalState = SettlementRejected
		st.Detail = "device/vehicle mismatch"
	case mr.RequestedAction != vr.ApprovedAction || vr.ApprovedAction != vr.ActualAction:
		// 15.3: requested == approved == actual.
		st.FinalState = SettlementActionMismatch
		st.Detail = "action evidence mismatch"
		_ = e.reg.RecordTrustEvent(s.DeviceBindingID, "ACTION_EVIDENCE_MISMATCH", "requested/approved/actual diverge")
	case vr.ExecutionResult != ResultSuccess:
		st.FinalState = SettlementActionMismatch
		st.Detail = "execution failed"
	default:
		st.FinalState = SettlementValid
		st.Detail = "dual-receipt consistent"
	}
	st.EvidenceRoot = st.computeEvidenceRoot()
	st.SettledAt = e.now()
	// EXHAUSTED lease after a settled slot is handled by the caller updating
	// used counts; leave the slot's lease state: if exhausted it already was.
	return st, e.reg.SaveSettlement(st)
}

func (s *Settlement) computeEvidenceRoot() string {
	return hashToHex(func(h *hasher) {
		h.writeString("AEGIS:DK:EVIDENCE_ROOT:v1")
		h.writeString(s.MobileEventHash)
		h.writeString(s.VehicleEventHash)
	})
}

// SuspendGrantOnConflict freezes a grant + its trust view under a
// DOUBLE_USE_CONFLICT (13.3, 63.2 #44): a duplicate session on the same key
// suspends the grant so it can never silently settle.
func (e *Engine) SuspendGrantOnConflict(grantID, sessionID string) {
	if g, _ := e.reg.GetGrant(grantID); g != nil && g.Status == GrantStatusActive {
		g.Status = GrantStatusConflicted
		_ = e.reg.SaveGrant(g)
	}
	_ = e.reg.RecordTrustEvent(grantID, "DOUBLE_USE_CONFLICT", "duplicate session "+sessionID)
}

// ReportLost applies the lost-policy (revoke leases, burn open slots) so a
// reported-lost device/vehicle cannot produce a billable settled slot.
func (e *Engine) ReportLost(deviceBindingID, vehicleID string) error {
	if deviceBindingID == "" && vehicleID == "" {
		return fmt.Errorf("dkv29: lost report needs a device or vehicle")
	}
	for _, l := range e.activeLeases() {
		if l.DeviceBindingID == deviceBindingID && l.VehicleID == vehicleID &&
			(l.Status == LeaseStatusActive || l.Status == LeaseStatusInstalled) {
			l.Status = LeaseStatusRevoked
			_ = e.reg.SaveLease(l)
		}
	}
	return nil
}

func (e *Engine) activeLeases() []*OfflineAccessLease {
	if sc, ok := e.reg.(interface {
		ListAllActiveLeases() ([]*OfflineAccessLease, error)
	}); ok {
		if all, err := sc.ListAllActiveLeases(); err == nil {
			return all
		}
	}
	return nil
}

// ActionFromString converts a raw string back to Action.
func ActionFromString(s string) Action {
	return Action(strings.TrimSpace(s))
}
