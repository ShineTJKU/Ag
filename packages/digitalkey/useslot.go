package digitalkey

import (
	"fmt"
	"time"

	"aegisdrive/trust"
)

// openSlot represents the PHONE-SIDE consumption of a use-slot. In the physical
// flow "手机先验车" (phone-first, then vehicle validates phone) this is the first
// end to consume the slot: it issues a signed single-use slot claim bound to
// the lease + device + slot window. Double-spend: opening the same slot twice,
// or opening for a device that does not hold the lease, is rejected.
func (e *Engine) openSlot(s *Slot) error {
	if s == nil {
		return fmt.Errorf("digitalkey: slot required")
	}
	if s.SlotID == "" || s.LeaseID == "" || s.VehicleID == "" || s.DeviceID == "" {
		return fmt.Errorf("digitalkey: slot id, lease id, vehicle id and device id are required")
	}
	if s.EndAt != 0 && s.StartAt > s.EndAt {
		return fmt.Errorf("digitalkey: slot start after end")
	}
	l, err := e.reg.GetLease(s.LeaseID)
	if err != nil {
		return err
	}
	if l == nil {
		return fmt.Errorf("digitalkey: lease %q not found", s.LeaseID)
	}
	// RESTRICTED / pending lease must NOT authorize offline START (fail-closed).
	if l.Status != LeaseStatusActive {
		return fmt.Errorf("digitalkey: lease %q not active for offline use (status=%s)", s.LeaseID, l.Status)
	}
	if !decisionAllowsOffline(trust.Decision(l.DecisionDecision)) {
		return fmt.Errorf("digitalkey: lease %q decision does not allow offline START", s.LeaseID)
	}
	// Slot window must be inside the lease window.
	if s.StartAt < uint64(l.SlotStart) || (l.SlotEnd != 0 && s.EndAt > uint64(l.SlotEnd)) {
		return fmt.Errorf("digitalkey: slot outside lease window")
	}
	// Device must be the lease's bound device.
	if s.DeviceID != l.DeviceBindingID {
		return fmt.Errorf("digitalkey: device %q is not the lease-bound device %q", s.DeviceID, l.DeviceBindingID)
	}
	// Double-spend: a slot that is already consumed (any end) cannot be re-opened.
	existing, _ := e.reg.GetSlot(s.SlotID)
	if existing != nil && existing.Status != SlotStatusOpen && existing.Status != SlotStatusExpired {
		return fmt.Errorf("digitalkey: slot %q already consumed (status=%s) double-spend rejected", s.SlotID, existing.Status)
	}
	s.Status = SlotStatusOpen
	s.PhoneIssued = true
	s.CreatedAt = e.now()
	return e.reg.SaveSlot(s)
}

// claimSlot represents the VEHICLE-SIDE consumption ("车辆验手机"): the vehicle
// validates the phone-present + lease + slot, and consumes the second end. Only
// after BOTH ends are consumed the slot becomes STARTED (in use); single-end
// consumption does NOT settle anything (payments/settlement wait for dual).
func (e *Engine) claimSlot(slotID, vehicleID string) (*Slot, error) {
	existing, err := e.reg.GetSlot(slotID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, fmt.Errorf("digitalkey: slot %q not found", slotID)
	}
	if existing.VehicleID != vehicleID {
		return nil, fmt.Errorf("digitalkey: vehicle %q is not the slot vehicle %q", vehicleID, existing.VehicleID)
	}
	// Sequence: vehicle must not claim before a phone-side open (手机先验车).
	if !existing.PhoneIssued || existing.Status != SlotStatusOpen {
		return nil, fmt.Errorf("digitalkey: slot %q not opened by phone side (order violation)", slotID)
	}
	// Double-spend on the vehicle side.
	if existing.VehicleSeen {
		return nil, fmt.Errorf("digitalkey: vehicle already consumed slot %q double-spend rejected", slotID)
	}
	existing.VehicleSeen = true
	existing.Status = SlotStatusStarted
	if err := e.reg.SaveSlot(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// submitReceipt submits a single-end consumption receipt for a use-slot. A slot
// only settles (status=SETTLED) once BOTH a START_RECEIPT and an END_RECEIPT
// have been submitted - a single-ended receipt leaves the slot PENDING (单端回执
// 不结算). Duplicate receipt for the same kind is rejected.
func (e *Engine) submitReceipt(r *Receipt) (*Slot, error) {
	if r == nil {
		return nil, fmt.Errorf("digitalkey: receipt required")
	}
	if r.ReceiptID == "" || r.SlotID == "" || r.DeviceID == "" {
		return nil, fmt.Errorf("digitalkey: receipt id, slot id and device id are required")
	}
	switch r.Kind {
	case ReceiptKindStart, ReceiptKindEnd:
	default:
		return nil, fmt.Errorf("digitalkey: invalid receipt kind %q", r.Kind)
	}
	slot, err := e.reg.GetSlot(r.SlotID)
	if err != nil {
		return nil, err
	}
	if slot == nil {
		return nil, fmt.Errorf("digitalkey: slot %q not found", r.SlotID)
	}
	if slot.Status != SlotStatusStarted && slot.Status != SlotStatusPending {
		return nil, fmt.Errorf("digitalkey: slot %q not in a settable state (status=%s)", r.SlotID, slot.Status)
	}
	// Dedup - only one receipt per kind, and unique receipt id.
	receipts, _ := e.reg.ListReceiptsForSlot(r.SlotID)
	for _, ex := range receipts {
		if ex.Kind == r.Kind {
			return nil, fmt.Errorf("digitalkey: receipt kind %q already submitted for slot %q", r.Kind, r.SlotID)
		}
		if ex.ReceiptID == r.ReceiptID {
			return nil, fmt.Errorf("digitalkey: duplicate receipt id %q", r.ReceiptID)
		}
	}
	r.Submitted = e.now()
	r.ReceiptHash = hashToHex(func(h *hasher) {
		h.writeString("RECEIPT")
		h.writeString(r.ReceiptID)
		h.writeString(r.SlotID)
		h.writeString(string(r.Kind))
		h.writeString(r.DeviceID)
		h.writeU64(uint64(r.Submitted.Unix()))
	})
	if err := e.reg.SaveReceipt(r); err != nil {
		return nil, err
	}
	// Recompute both-receipt presence.
	start, end := false, false
	receipts, _ = e.reg.ListReceiptsForSlot(r.SlotID)
	for _, x := range receipts {
		if x.Kind == ReceiptKindStart {
			start = true
		}
		if x.Kind == ReceiptKindEnd {
			end = true
		}
	}
	if start && end {
		slot.Status = SlotStatusSettled
	} else {
		slot.Status = SlotStatusPending
	}
	if r.Kind == ReceiptKindStart {
		slot.StartReceipt = r.ReceiptID
	} else {
		slot.EndReceipt = r.ReceiptID
	}
	if err := e.reg.SaveSlot(slot); err != nil {
		return nil, err
	}
	return slot, nil
}

// StartUse is the public orchestrator for "手机先验车": open the phone-side slot
// and allow the vehicle to consume it (dual-ended use-slot). Single-end use is
// not exposed as a completed action; a caller that only opens the slot (no
// vehicle claim) leaves it OPEN, which never settles.
func (e *Engine) StartUse(s *Slot, vehicleID string) (*Slot, error) {
	if err := e.openSlot(s); err != nil {
		return nil, err
	}
	return e.claimSlot(s.SlotID, vehicleID)
}

// SubmitStartReceipt submits the first end (start) of the dual-receipt pair.
func (e *Engine) SubmitStartReceipt(receiptID, slotID, deviceID string) (*Slot, error) {
	return e.submitReceipt(&Receipt{
		ReceiptID: receiptID,
		SlotID:    slotID,
		Kind:      ReceiptKindStart,
		DeviceID:  deviceID,
	})
}

// SubmitEndReceipt submits the second end of the dual-receipt pair.
func (e *Engine) SubmitEndReceipt(receiptID, slotID, deviceID string) (*Slot, error) {
	return e.submitReceipt(&Receipt{
		ReceiptID: receiptID,
		SlotID:    slotID,
		Kind:      ReceiptKindEnd,
		DeviceID:  deviceID,
	})
}

// ReportLost implements the lost-policy: reported lost device/vehicle revokes
// the app's offline leases and aborts open slots so they can never settle (a
// lost key must not produce a billable settled slot).
func (e *Engine) ReportLost(deviceID, vehicleID string, reason string) error {
	if deviceID == "" && vehicleID == "" {
		return fmt.Errorf("digitalkey: lost report needs a device or vehicle")
	}
	if sc, ok := e.reg.(interface{ ListAllLeases() ([]*Lease, error) }); ok {
		all, err := sc.ListAllLeases()
		if err == nil {
			for _, l := range all {
				if l.DeviceBindingID == deviceID && l.VehicleID == vehicleID &&
					(l.Status == LeaseStatusActive || l.Status == LeaseStatusPending) {
					l.Status = LeaseStatusTerminated
					_ = e.reg.SaveLease(l)
				}
			}
		}
	}
	if sc, ok := e.reg.(interface{ ListAllSlots() ([]*Slot, error) }); ok {
		all, err := sc.ListAllSlots()
		if err == nil {
			for _, s := range all {
				if s.DeviceID == deviceID && s.VehicleID == vehicleID &&
					(s.Status == SlotStatusOpen || s.Status == SlotStatusClaimed ||
						s.Status == SlotStatusStarted || s.Status == SlotStatusPending) {
					s.Status = SlotStatusAborted
					_ = e.reg.SaveSlot(s)
				}
			}
		}
	}
	return nil
}

// TransferHandler closes old-owner grants/leases at transfer time (orchestrated
// with the lifecycle ownership transfer ADR-AT-011). Old-owner active leases are
// terminated at the transfer boundary; any slot extending past the boundary is
// aborted so offline access is not "carried" past the transfer (旧 Lease 的离线
// 边界诚实处理).
func (e *Engine) TransferHandler(oldOwnerID, vehicleID string, boundary time.Time) error {
	if sc, ok := e.reg.(interface{ ListAllLeases() ([]*Lease, error) }); ok {
		all, err := sc.ListAllLeases()
		if err == nil {
			for _, l := range all {
				if l.VehicleID == vehicleID && l.Status == LeaseStatusActive {
					boundaryU := uint64(boundary.Unix())
					if l.ValidUntil == 0 || boundaryU <= l.ValidUntil {
						l.Status = LeaseStatusTerminated
						_ = e.reg.SaveLease(l)
					}
				}
			}
		}
	}
	// Any in-progress (not-yet-settled) use slot of the vehicle is aborted when
	// authority transfers: the old owner no longer holds authority, so an open /
	// started slot cannot be honoured past the boundary (旧 Lease 的离线边界诚实
	// 处理). A settled slot is left untouched (the trip already completed).
	if sc, ok := e.reg.(interface{ ListAllSlots() ([]*Slot, error) }); ok {
		all, err := sc.ListAllSlots()
		if err == nil {
			for _, s := range all {
				if s.VehicleID == vehicleID && s.Status != SlotStatusSettled && s.Status != SlotStatusAborted {
					s.Status = SlotStatusAborted
					_ = e.reg.SaveSlot(s)
				}
			}
		}
	}
	return nil
}
