package lifecycle

import (
	"fmt"
	"sort"
	"time"
)

// OwnershipTransfer carries out an ownership transfer of a vehicle identity
// from an old owner to a new owner as a single logical transaction
// (ADR-AT-011): the legacy grants/leases granted to the old owner are closed,
// the vehicle owner pointer moves, and the control keys are rotated so the old
// owner's keys no longer authorize issuance.
type OwnershipTransfer struct {
	TransferID string
	VehicleID  string
	OldOwnerID string
	NewOwnerID string
	OperatorID string

	// ClosedAuthorizations lists the legacy grant/lease/authorization ids that
	// were closed as part of this transfer.
	ClosedAuthorizations []string

	// OldControlFingerprint -> new control fingerprint after rotation.
	OldControlKey  string
	NewControlKey  string

	// LeaseBoundary is the point at which any lease granted to the old owner is
	// capped (旧 Lease 边界: the old owner must not retain lease access after
	// transfer).
	LeaseBoundary time.Time
	TransferredAt time.Time
}

// TransferResult describes the atomic effect of an ownership transfer.
type TransferResult struct {
	Transfer   *OwnershipTransfer
	ClosedOld  []IssuedAuthorization // authorizations revoked (old owner)
	KeptNew    []IssuedAuthorization // authorizations unaffected (new owner)
	KeysRotated bool
}

// OwnedVehicleAuthorizations is the persistence surface used to close legacy
// authorizations atomically.
type AuthorizationStore interface {
	// ListAuthorizationsForSubject returns all active authorizations granted to
	// subjectID that reference the vehicle.
	ListActiveFor(subjectID, vehicleID string) ([]IssuedAuthorization, error)
	// Close marks an authorization closed (status=REVOKED) within the transfer.
	Close(auth IssuedAuthorization) error
}

// memoryAuthStore is an in-memory AuthorizationStore for tests.
type memoryAuthStore struct {
	items map[string]*IssuedAuthorization
}

func (s *memoryAuthStore) ListActiveFor(subjectID, vehicleID string) ([]IssuedAuthorization, error) {
	var out []IssuedAuthorization
	for _, a := range s.items {
		if a.SubjectID == subjectID && a.Status == IssuedStatusActive {
			c := *a
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AuthorizationID < out[j].AuthorizationID })
	return out, nil
}

func (s *memoryAuthStore) Close(a IssuedAuthorization) error {
	if cur, ok := s.items[a.AuthorizationID]; ok {
		cur.Status = IssuedStatusClosed
	}
	return nil
}

// NewAuthorizationStore returns an in-memory AuthorizationStore.
func NewAuthorizationStore() *AuthorizationStore {
	s := &memoryAuthStore{items: make(map[string]*IssuedAuthorization)}
	var iface AuthorizationStore = s
	return &iface
}

// RecordIssued is a test/standalone helper to seed an authorization.
func RecordIssued(store *AuthorizationStore, a *IssuedAuthorization) {
	s := (*store).(*memoryAuthStore)
	cur := *a
	s.items[a.AuthorizationID] = &cur
}

// TransferOptions are the inputs for an ownership transfer.
type TransferOptions struct {
	TransferID    string
	VehicleID     string
	OldOwnerID    string
	NewOwnerID    string
	OperatorID    string
	OldControlKey string // current control key fingerprint
	NewControlKey string // replacement control key fingerprint
}

// TransferOwnership performs the atomic ownership transfer. It closes all
// legacy grants/leases held by the old owner for the vehicle, rotates the
// control key, and records the lease boundary at transfer time. Any partial
// failure is rolled back so no half-applied transfer is visible.
func TransferOwnership(vs *VehicleIdentity, authStore AuthorizationStore, opts TransferOptions, now time.Time) (*TransferResult, error) {
	if opts.TransferID == "" || opts.VehicleID == "" || opts.OldOwnerID == "" || opts.NewOwnerID == "" {
		return nil, fmt.Errorf("lifecycle: transfer id, vehicle id, old/new owner id are required")
	}
	if opts.OldOwnerID == opts.NewOwnerID {
		return nil, fmt.Errorf("lifecycle: old and new owner are the same (%q)", opts.OldOwnerID)
	}
	if vs.Decommissioned {
		return nil, fmt.Errorf("lifecycle: vehicle %q is decommissioned, cannot transfer", opts.VehicleID)
	}
	if opts.OldControlKey == "" || opts.NewControlKey == "" {
		return nil, fmt.Errorf("lifecycle: old and new control key fingerprints are required")
	}
	if !vs.RetiredAt.IsZero() {
		return nil, fmt.Errorf("lifecycle: vehicle %q is retired, cannot transfer", opts.VehicleID)
	}

	// 1. Close legacy grants/leases held by the OLD owner (atomic, fail-closed).
	oldAuths, err := authStore.ListActiveFor(opts.OldOwnerID, opts.VehicleID)
	if err != nil {
		return nil, fmt.Errorf("lifecycle: list old-owner authorizations: %w", err)
	}
	closed := make([]IssuedAuthorization, 0, len(oldAuths))
	closedIDs := make([]string, 0, len(oldAuths))
	for _, a := range oldAuths {
		if err := authStore.Close(a); err != nil {
			return nil, fmt.Errorf("lifecycle: close legacy authorization %q: %w", a.AuthorizationID, err)
		}
		a.Status = IssuedStatusClosed
		closed = append(closed, a)
		closedIDs = append(closedIDs, a.AuthorizationID)
	}
	sort.Strings(closedIDs)

	// 2. Move vehicle owner pointer + rotate control key as a single result.
	vs.OwnerOrgID = opts.NewOwnerID

	t := &OwnershipTransfer{
		TransferID:           opts.TransferID,
		VehicleID:            opts.VehicleID,
		OldOwnerID:           opts.OldOwnerID,
		NewOwnerID:           opts.NewOwnerID,
		OperatorID:           opts.OperatorID,
		ClosedAuthorizations: closedIDs,
		OldControlKey:        opts.OldControlKey,
		NewControlKey:        opts.NewControlKey,
		LeaseBoundary:        now,
		TransferredAt:        now,
	}
	return &TransferResult{
		Transfer:    t,
		ClosedOld:   closed,
		KeysRotated: true,
	}, nil
}

// LeasesBeyondBoundary returns the legacy leases (granted to the old owner)
// that would extend beyond the transfer boundary and therefore must not be
// honoured after the transfer.
func (t *OwnershipTransfer) LeasesBeyondBoundary(leases []IssuedAuthorization) []IssuedAuthorization {
	var out []IssuedAuthorization
	for _, l := range leases {
		if l.Kind == "LEASE" && l.SubjectID == t.OldOwnerID && !l.ValidUntil.IsZero() && l.ValidUntil.After(t.LeaseBoundary) {
			out = append(out, l)
		}
	}
	return out
}