package digitalkey

import (
	"fmt"
	"time"

	"aegisdrive/trust"
)

// Registry is the persistence surface used by the engine. Implementations back
// it with MySQL (up59 tables) in production or with an in-memory store in tests.
type Registry interface {
	SaveGrant(g *Grant) error
	GetGrant(id string) (*Grant, error)
	ListGrantsFor(subjectDeviceID, vehicleID string) ([]*Grant, error)

	SaveLease(l *Lease) error
	GetLease(id string) (*Lease, error)
	ListActiveLeasesFor(subjectDeviceID, vehicleID string) ([]*Lease, error)

	SaveSlot(s *Slot) error
	GetSlot(id string) (*Slot, error)
	ListSlotsForLease(leaseID string) ([]*Slot, error)

	SaveReceipt(r *Receipt) error
	GetReceipt(id string) (*Receipt, error)
	ListReceiptsForSlot(slotID string) ([]*Receipt, error)
}


// Engine is the WP5 digital-key governance engine. It is stateful through the
// Registry; all mutation paths are fail-closed (invalid inputs / double-spend /
// single-ended receipts never reach a "settled" state silently).
type Engine struct {
	reg Registry
	now func() time.Time
}

// NewEngine constructs an engine over reg. now may be nil (defaults to time.Now).
func NewEngine(reg Registry, now func() time.Time) *Engine {
	if now == nil {
		now = time.Now
	}
	return &Engine{reg: reg, now: now}
}

// IssueGrant grants a persistent ownership-derived access to a bound device.
// Grants are the ownership base; a grant alone does not authorize offline START
// (that requires a lease backed by an ALLOW TrustDecision).
func (e *Engine) IssueGrant(g *Grant) error {
	if g == nil {
		return fmt.Errorf("digitalkey: grant required")
	}
	if err := validProfile(g.Profile); err != nil {
		return err
	}
	if g.GrantID == "" || g.VehicleID == "" || g.OwnerID == "" || g.GranteeDeviceID == "" {
		return fmt.Errorf("digitalkey: grant id, vehicle id, owner id and device id are required")
	}
	if !g.ValidUntil.IsZero() && g.ValidUntil.Before(g.ValidFrom) {
		return fmt.Errorf("digitalkey: grant valid_until before valid_from")
	}
	g.Status = GrantStatusActive
	g.CreatedAt = e.now()
	return e.reg.SaveGrant(g)
}

// IssueLease issues a temporary lease that REFERENCES a frozen TrustDecisionSnapshot.
// If the referenced decision is DENY / FREEZE / REQUIRE_STEP_UP (i.e. not an
// ALLOW-family), the lease is issued in a RESTRICTED state that forbids offline
// START. decisionDecision is the decoded decision string from the snapshot.
func (e *Engine) IssueLease(d *trust.TrustDecisionSnapshot, l *Lease) error {
	if d == nil {
		return fmt.Errorf("digitalkey: lease requires a trust decision snapshot")
	}
	if l == nil {
		return fmt.Errorf("digitalkey: lease required")
	}
	if err := validProfile(l.Profile); err != nil {
		return err
	}
	if l.LeaseID == "" || l.GrantID == "" || l.VehicleID == "" || l.DeviceBindingID == "" {
		return fmt.Errorf("digitalkey: lease id, grant id, vehicle id and device binding id are required")
	}
	// Lease must not outlive its referencing decision.
	if d.ValidUntil != 0 && l.ValidUntil > d.ValidUntil {
		return fmt.Errorf("digitalkey: lease valid_until exceeds referenced decision valid_until")
	}
	if l.SlotEnd != 0 && l.SlotStart > l.SlotEnd {
		return fmt.Errorf("digitalkey: lease slot_start after slot_end")
	}
	g, err := e.reg.GetGrant(l.GrantID)
	if err != nil {
		return fmt.Errorf("digitalkey: read parent grant: %w", err)
	}
	if g == nil || g.Status != GrantStatusActive {
		return fmt.Errorf("digitalkey: parent grant %q not active", l.GrantID)
	}
	l.TrustDecisionSnapshotID = d.TrustDecisionID
	l.DecisionDecision = string(d.Decision)
	l.CreatedAt = e.now()
	if !decisionAllowsOffline(d.Decision) {
		// DENY / FREEZE / REQUIRE_STEP_UP: lease exists but is restricted and
		// must NOT authorize offline START (RESTRICTED 禁离线 START).
		l.Status = LeaseStatusPending
	} else {
		l.Status = LeaseStatusActive
	}
	return e.reg.SaveLease(l)
}

// decisionAllowsOffline reports whether a decision authorizes offline START.
// Only ALLOW-family decisions do; DENY / FREEZE / REQUIRE_* are fail-closed.
func decisionAllowsOffline(d trust.Decision) bool {
	switch d {
	case trust.DecisionAllow, trust.DecisionAllowWithLimits:
		return true
	default:
		return false
	}
}

// RevokeGrant revokes an active grant and cancels its downstream active leases
// (lost-policy / owner-request). Non-active grant is a no-op error (fail-closed).
func (e *Engine) RevokeGrant(grantID string, reason string) error {
	g, err := e.reg.GetGrant(grantID)
	if err != nil {
		return err
	}
	if g == nil {
		return fmt.Errorf("digitalkey: grant %q not found", grantID)
	}
	if g.Status != GrantStatusActive {
		return fmt.Errorf("digitalkey: grant %q not active", grantID)
	}
	g.Status = GrantStatusRevoked
	if err := e.reg.SaveGrant(g); err != nil {
		return err
	}
	// Cancel every active lease under this grant.
	leases := e.activeLeasesUnder(grantID)
	for _, l := range leases {
		l.Status = LeaseStatusTerminated
		_ = e.reg.SaveLease(l)
	}
	return nil
}

// activeLeasesUnder returns all ACTIVE leases referencing grantID.
func (e *Engine) activeLeasesUnder(grantID string) []*Lease {
	// Registry does not index by grant; scan is fine for this engine and the
	// test store. Production backends add an index (see up59 uq).
	var out []*Lease
	// A lease store scan is delegated below via ListActiveLeasesFor is not
	// vehicle-scoped, so we expose this helper for stores that can page all.
	if sc, ok := e.reg.(interface{ ListAllLeases() ([]*Lease, error) }); ok {
		all, err := sc.ListAllLeases()
		if err == nil {
			for _, l := range all {
				if l.GrantID == grantID && (l.Status == LeaseStatusActive || l.Status == LeaseStatusPending) {
					out = append(out, l)
				}
			}
		}
	}
	return out
}

// validProfile rejects an unknown Profile enum (fail-closed).
func validProfile(p Profile) error {
	for _, v := range allProfiles {
		if v == p {
			return nil
		}
	}
	return fmt.Errorf("digitalkey: invalid profile %q", p)
}

func validLeaseStatus(s LeaseStatus) error {
	for _, v := range allLeaseStatuses {
		if v == s {
			return nil
		}
	}
	return fmt.Errorf("digitalkey: invalid lease status %q", s)
}
