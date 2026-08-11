//go:build integration

// root_governance_integration_test.go — RM2-12B Phase-2 ③ RootStateTransition
// governance against the REAL RM2 test MySQL.
//
// Frozen loop (2026-08-12 裁决 A):
//
//	V2X adverse settlement → authority-side root resolution →
//	PhysicalObservationRoot ACTIVE→MONITORED→SUSPENDED →
//	Evidence + reason + idempotency → next observation →
//	SUSPENDED root → DO_NOT_COUNT
//
// Scenarios:
//   - malicious settlement → MONITORED
//   - repeated/severe settlement → SUSPENDED
//   - duplicate settlement → no duplicate transition
//   - unknown root → fail-closed / UNRESOLVED (no fabricated root)
//   - SUSPENDED → zero quorum contribution
//   - COUNTERFACTUAL: pseudonym rotation cannot escape physical-root governance
//     (P1/P2/G1/G2 → R1; SUSPEND R1; P1→P3 still resolves to R1, still SUSPENDED)
package v2x

import (
	"context"
	"testing"
)

// TestRootGovernance_MaliciousThenRepeated_StateMachine drives the frozen loop
// ACTIVE→MONITORED→SUSPENDED with evidence + idempotency + the rotation
// counterfactual.
func TestRootGovernance_MaliciousThenRepeated_StateMachine(t *testing.T) {
	db := openTestDB(t)
	resetRootTables(t, db)
	ctx := context.Background()

	// Vehicle-A owns P1, P2 (pseudonym allocations) and gateways G1, G2 —
	// all resolve to ONE physical root R1 (V2X-INV-01).
	for i, p := range []string{"P-GOV-1", "P-GOV-2", "P-GOV-3"} {
		issueAllocation(t, db, "A-GOV-"+string(rune('A'+i)), p, "VH-GOV-1")
	}
	registerVehicleRoot(t, db, "VH-GOV-1")
	bindGateway(t, db, "VH-GOV-1", "GW-GOV-1")
	bindGateway(t, db, "VH-GOV-1", "GW-GOV-2")

	gov := NewRootGovernance(db)
	resolver := NewRootResolver(db)
	r1 := rootIDFromAnchor("VH-GOV-1")

	// 1. First adverse settlement → MONITORED.
	res1, err := gov.ApplyAdverseSettlement(ctx, "P-GOV-1", "S-MAL-1", "V2X_MALICIOUS")
	if err != nil {
		t.Fatalf("apply adverse 1: %v", err)
	}
	if !res1.Applied || res1.From != RootActive || res1.To != RootMonitored {
		t.Fatalf("adverse 1 must apply ACTIVE→MONITORED, got %+v", res1)
	}
	if res1.EvidenceID == "" {
		t.Fatalf("transition must record evidence")
	}
	ref, _ := resolver.ResolveByPseudonym(ctx, "P-GOV-1")
	if ref.Status != RootMonitored {
		t.Fatalf("root must be MONITORED after adverse 1, got %s", ref.Status)
	}

	// 2. Duplicate of the SAME settlement → no-op (no re-advance).
	resDup, err := gov.ApplyAdverseSettlement(ctx, "P-GOV-1", "S-MAL-1", "V2X_MALICIOUS")
	if err != nil {
		t.Fatalf("apply duplicate: %v", err)
	}
	if !resDup.NoOp || resDup.Applied {
		t.Fatalf("duplicate settlement must be no-op, got %+v", resDup)
	}
	ref2, _ := resolver.ResolveByPseudonym(ctx, "P-GOV-1")
	if ref2.Status != RootMonitored {
		t.Fatalf("duplicate must not advance state, got %s", ref2.Status)
	}

	// 3. Repeated (different) adverse settlement → SUSPENDED.
	res2, err := gov.ApplyAdverseSettlement(ctx, "P-GOV-2", "S-MAL-2", "V2X_MALICIOUS")
	if err != nil {
		t.Fatalf("apply adverse 2: %v", err)
	}
	if !res2.Applied || res2.From != RootMonitored || res2.To != RootSuspended {
		t.Fatalf("adverse 2 must apply MONITORED→SUSPENDED, got %+v", res2)
	}

	// 4. SUSPENDED → zero quorum contribution (INV-2), across ALL members.
	for _, p := range []string{"P-GOV-1", "P-GOV-2", "P-GOV-3"} {
		ref, _ := resolver.ResolveByPseudonym(ctx, p)
		if ref.RootID != r1 || ref.Status != RootSuspended {
			t.Fatalf("%s must resolve to R1 SUSPENDED, got %+v", p, ref)
		}
	}
	refs := []RootRef{
		{RootID: r1, Status: RootSuspended, Resolved: true},
		{RootID: r1, Status: RootSuspended, Resolved: true},
		{RootID: r1, Status: RootSuspended, Resolved: true},
	}
	col := Collapse(refs)
	if col.IndependentUnits != 0 || col.SuspendedSources != 3 {
		t.Fatalf("SUSPENDED root must contribute zero quorum units, got %+v", col)
	}

	// 5. COUNTERFACTUAL: pseudonym rotation cannot escape root governance.
	//    P-GOV-3 rotates to a FRESH pseudonym on the SAME vehicle; the new
	//    pseudonym must resolve back to R1 and remain SUSPENDED.
	issueAllocation(t, db, "A-GOV-ROT", "P-GOV-ROT", "VH-GOV-1")
	rotRef, err := resolver.ResolveByPseudonym(ctx, "P-GOV-ROT")
	if err != nil {
		t.Fatalf("resolve rotated pseudonym: %v", err)
	}
	if !rotRef.Resolved || rotRef.RootID != r1 {
		t.Fatalf("rotation must resolve back to R1, got %+v", rotRef)
	}
	if rotRef.Status != RootSuspended {
		t.Fatalf("rotation must NOT regain voting power (still SUSPENDED), got %s", rotRef.Status)
	}
	if col2 := Collapse([]RootRef{rotRef}); col2.IndependentUnits != 0 {
		t.Fatalf("rotated pseudonym must contribute zero units, got %+v", col2)
	}

	// 6. Evidence was recorded (2 applied transitions, deduped duplicates).
	var evCount int
	if err := db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM evidence_events
WHERE event_type = 'v2x_root_state_transition'`).Scan(&evCount); err != nil {
		t.Fatalf("evidence count: %v", err)
	}
	if evCount != 2 {
		t.Fatalf("expected exactly 2 transition evidence rows (duplicate deduped), got %d", evCount)
	}
}

// TestRootGovernance_UnknownRoot_NoOp verifies an unresolvable source yields
// an explicit UNRESOLVED no-op (fail-closed; the runtime never fabricates a
// root), and that a root with no registration is not governable.
func TestRootGovernance_UnknownRoot_NoOp(t *testing.T) {
	db := openTestDB(t)
	resetRootTables(t, db)
	ctx := context.Background()

	gov := NewRootGovernance(db)
	res, err := gov.ApplyAdverseSettlement(ctx, "P-NO-SUCH", "S-UNK-1", "V2X_MALICIOUS")
	if err != nil {
		t.Fatalf("apply adverse on unknown subject: %v", err)
	}
	if res.Applied || res.NoOp {
		t.Fatalf("unknown subject must be an explicit UNRESOLVED no-op, got %+v", res)
	}
	if res.Reason != "UNRESOLVED" {
		t.Fatalf("expected reason UNRESOLVED, got %q", res.Reason)
	}

	// A known vehicle with NO eager registration is also ungovernable (Q-A).
	issueAllocation(t, db, "A-NOGOV-1", "P-NOGOV-1", "VH-NOGOV")
	res2, err := gov.ApplyAdverseSettlement(ctx, "P-NOGOV-1", "S-UNK-2", "V2X_MALICIOUS")
	if err != nil {
		t.Fatalf("apply adverse on unregistered root: %v", err)
	}
	if res2.Reason != "UNRESOLVED" {
		t.Fatalf("unregistered root must be UNRESOLVED, got %+v", res2)
	}
}
