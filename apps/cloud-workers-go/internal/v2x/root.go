package v2x

// root.go — RM2-12B V2X Physical Observation Root (ADR-010 v0.3 RATIFIED;
// design docs/project-history/design/2026-08-12_V2X-AUTHENTICITY-CHAIN_design.md
// §2.3 D1/D9/D12; task tasks/active/RM2-12B-V2X-PHYSICAL-ROOT.md; 开发授权=YES).
//
// The physical observation root is the AUTHORITY-RESOLVED object that collapses
// multiple credentials / gateways / pseudonyms of ONE physical vehicle to a
// single event-confirmation weight (V2X-INV-01). The client can NEVER
// self-declare or modify its root (D1 Authority-bound; a client-supplied root
// is always ignored — the resolver reads the authoritative mapping only).
//
// Resolution chain (authority side only):
//
//	pseudonym ──v2x_allocations.vehicle_id──▶ vehicle_id
//	sender    ──vehicle_gateway_bindings──▶ vehicle_id
//	vehicle_id ──rootIDFromAnchor──▶ root_id ──v2x_physical_roots──▶ status
//
// The resolved root is NEVER placed on the message plane (INV-8): the message
// surface keeps only the pseudonym; the root mapping is authority-internal.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"
)

// RootDomainSep is the domain-separation prefix for root_id derivation
// (encoding-freeze: RFC 8785-style domain separation, see design §3.5).
const RootDomainSep = "aegisdrive-v2x-root-v1\x00"

// RootStatus mirrors the up95 CHECK constraint.
const (
	RootActive   = "ACTIVE"
	RootMonitored = "MONITORED"
	RootSuspended = "SUSPENDED"
)

// Independence is the four-state physical-source independence classifier
// (design §3.2 / FR-17). 12B resolves INDEPENDENT / SAME_ROOT / UNRESOLVED;
// PROBABLY_RELATED is a reserved enum whose determination needs trajectory /
// co-location evidence and is therefore deferred to RM2-12C.
type Independence string

const (
	IndependenceIndependent      Independence = "INDEPENDENT"
	IndependenceSameRoot         Independence = "SAME_ROOT"
	IndependenceProbablyRelated  Independence = "PROBABLY_RELATED"
	IndependenceUnresolved       Independence = "UNRESOLVED"
)

// RootRef is the authority-resolved physical root for one message source.
// VehicleAnchor is authority-internal and must never be surfaced (INV-8).
type RootRef struct {
	RootID         string
	VehicleAnchor  string
	Status         string
	Independence   Independence
	Resolved       bool // false => the source could not be resolved to any root
}

// CollapseResult is the INV-1/INV-2-collapsed view of a set of source roots.
type CollapseResult struct {
	IndependentUnits int     // distinct resolved roots (each contributes ≤ 1 unit)
	SameRootSources  int     // sources collapsed into their root's single unit
	SuspendedSources int     // sources whose root is SUSPENDED → DO_NOT_COUNT (INV-2)
	UnresolvedSources int    // sources that could not be resolved → auxiliary only (INV-6)
	WeightUnits      float64 // effective weight = IndependentUnits (1 unit per root)
}

// rootIDFromAnchor derives the deterministic root id from the vehicle
// registration anchor. It is pure and testable.
func rootIDFromAnchor(vehicleID string) string {
	h := sha256.New()
	h.Write([]byte(RootDomainSep))
	h.Write([]byte(vehicleID))
	return hex.EncodeToString(h.Sum(nil))
}

// RootResolver resolves message sources to physical roots from the
// authoritative store. It is stateless apart from the DB handle.
type RootResolver struct {
	db  *sql.DB
	now func() time.Time
}

// NewRootResolver returns a resolver bound to the authoritative store.
func NewRootResolver(db *sql.DB) *RootResolver {
	return &RootResolver{db: db, now: time.Now}
}

// rootID resolves a vehicle anchor to its root row, lazily creating the
// authority-side root row with ACTIVE default on first resolution. Lazy
// creation is authority-side only (this resolver runs inside the worker) and
// keeps the model self-healing: any allocation/binding that references a
// vehicle anchor ensures a root row exists. Client input never reaches here.
func (r *RootResolver) rootID(ctx context.Context, vehicleAnchor string) (string, error) {
	if vehicleAnchor == "" {
		return "", fmt.Errorf("root: empty vehicle anchor")
	}
	id := rootIDFromAnchor(vehicleAnchor)
	// INSERT IGNORE keeps re-resolution a no-op and preserves existing status.
	if _, err := r.db.ExecContext(ctx, `
INSERT IGNORE INTO v2x_physical_roots (root_id, vehicle_anchor_ref, root_status)
VALUES (?, ?, 'ACTIVE')`, id, vehicleAnchor); err != nil {
		return "", fmt.Errorf("root: ensure root row: %w", err)
	}
	return id, nil
}

// ResolveByPseudonym resolves a pseudonym to its physical root via the
// authority-gated pseudonym→vehicle mapping (v2x_allocations.vehicle_id).
// Returns Resolved=false when the pseudonym is unknown or has no vehicle.
func (r *RootResolver) ResolveByPseudonym(ctx context.Context, pseudonymID string) (RootRef, error) {
	alloc := NewAllocationManager(r.db)
	vehicle, err := alloc.ResolveVehicle(ctx, pseudonymID)
	if err != nil {
		return RootRef{}, fmt.Errorf("root: resolve vehicle for pseudonym: %w", err)
	}
	if vehicle == "" {
		return RootRef{Independence: IndependenceUnresolved}, nil
	}
	id, err := r.rootID(ctx, vehicle)
	if err != nil {
		return RootRef{}, err
	}
	return r.load(ctx, id, vehicle)
}

// ResolveBySender resolves a gateway sender to its physical root via the
// vehicle–gateway binding (vehicle_gateway_bindings.vehicle_id). For the
// LEGACY_PROFILE (sender_id == vehicle_id) the sender is the vehicle anchor
// itself. Returns Resolved=false when the sender has no binding.
func (r *RootResolver) ResolveBySender(ctx context.Context, senderID string) (RootRef, error) {
	var vehicle string
	err := r.db.QueryRowContext(ctx, `
SELECT vehicle_id FROM vehicle_gateway_bindings WHERE gateway_id = ? ORDER BY bound_at DESC LIMIT 1
`, senderID).Scan(&vehicle)
	if err == sql.ErrNoRows {
		// LEGACY_PROFILE: sender_id == vehicle_id (no pseudonym).
		vehicle = senderID
	} else if err != nil {
		return RootRef{}, fmt.Errorf("root: resolve binding for sender: %w", err)
	}
	if vehicle == "" {
		return RootRef{Independence: IndependenceUnresolved}, nil
	}
	id, err := r.rootID(ctx, vehicle)
	if err != nil {
		return RootRef{}, err
	}
	return r.load(ctx, id, vehicle)
}

// load reads the root row status for a root id and composes the RootRef.
func (r *RootResolver) load(ctx context.Context, id, vehicle string) (RootRef, error) {
	var status string
	if err := r.db.QueryRowContext(ctx, `
SELECT root_status FROM v2x_physical_roots WHERE root_id = ?
`, id).Scan(&status); err != nil {
		return RootRef{}, fmt.Errorf("root: load status: %w", err)
	}
	return RootRef{
		RootID:        id,
		VehicleAnchor: vehicle,
		Status:        status,
		Resolved:      true,
	}, nil
}

// SetRootStatus performs the AUTHORITY-side root status transition
// (ACTIVE → MONITORED → SUSPENDED). The caller must be an authority path
// (settlement-driven; never client-driven). SUSPENDED ⇒ all pseudonyms under
// this root become SOURCE_STATE_VALID=FALSE (INV-2).
func (r *RootResolver) SetRootStatus(ctx context.Context, rootID, newStatus string) error {
	if newStatus != RootActive && newStatus != RootMonitored && newStatus != RootSuspended {
		return fmt.Errorf("root: invalid status %q", newStatus)
	}
	res, err := r.db.ExecContext(ctx, `
UPDATE v2x_physical_roots SET root_status = ? WHERE root_id = ?
`, newStatus, rootID)
	if err != nil {
		return fmt.Errorf("root: set status: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("root: unknown root %q", rootID)
	}
	return nil
}

// Collapse applies the INV-1 / INV-2 / INV-6 collapse over a set of resolved
// source roots:
//
//   - each DISTINCT resolved root contributes at most ONE unit of weight
//     (V2X-INV-01: credentials/gateways/pseudonyms cannot linearly amplify);
//   - a SUSPENDED root's sources are DO_NOT_COUNT (INV-2);
//   - UNRESOLVED sources are auxiliary only, never quorum-critical (INV-6).
//
// It is PURE — unit-testable without a DB.
func Collapse(refs []RootRef) CollapseResult {
	var res CollapseResult
	seen := make(map[string]bool)
	for _, ref := range refs {
		if !ref.Resolved {
			res.UnresolvedSources++
			continue
		}
		if ref.Status == RootSuspended {
			res.SuspendedSources++
			continue
		}
		if seen[ref.RootID] {
			res.SameRootSources++
			continue
		}
		seen[ref.RootID] = true
		res.IndependentUnits++
	}
	res.WeightUnits = float64(res.IndependentUnits)
	return res
}

// AssessIndependence classifies the relation between two resolved roots
// (FR-17 / design §3.2). 12B implements the resolver-decidable states;
// PROBABLY_RELATED is reserved and never returned before RM2-12C wiring.
func AssessIndependence(a, b RootRef) Independence {
	if !a.Resolved || !b.Resolved {
		return IndependenceUnresolved
	}
	if a.RootID == b.RootID {
		return IndependenceSameRoot
	}
	return IndependenceIndependent
}
