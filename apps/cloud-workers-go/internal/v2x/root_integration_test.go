//go:build integration

// root_integration_test.go — RM2-12B physical observation root against the REAL
// RM2 test MySQL (aegisdrive_rm2_test @ aegisdrive-rm2-mysql:33308).
//
// Proves the Authority-bound root resolution, V2X-INV-01 same-root collapse,
// V2X-INV-02 suspended-root hard gate, V2X-INV-06 unresolvable-source handling,
// the client-cannot-self-declare property (structural), and the LEGACY sender
// path, all on a real DB after up95.
//
// Q-A eager materialization: roots are materialised by the AUTHORITY at
// issuance/binding (RootGovernance.RegisterRoot); the runtime resolver is
// READ-ONLY — a missing root row yields UNRESOLVED (never self-created).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestRoot ./internal/v2x/
package v2x

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"
)

// issueAllocation is a helper mirroring the RM2-09 issuance path.
func issueAllocation(t *testing.T, db *sql.DB, allocID, pseudonym, vehicle string) {
	t.Helper()
	mgr := NewAllocationManager(db)
	now := time.Now().UTC()
	if err := mgr.Issue(context.Background(), IssuanceSpec{
		AllocationID: allocID, PseudonymID: pseudonym, VehicleID: vehicle,
		EpochID: "E-ROOT", ValidFrom: now.Add(-5 * time.Minute), ValidUntil: now.Add(5 * time.Minute),
		CounterCeiling: 1000, Quota: 10, TrustEpochAtIssue: 1,
	}); err != nil {
		t.Fatalf("issue %s: %v", allocID, err)
	}
}

// registerVehicleRoot eagerly materialises the root for a vehicle anchor
// (Q-A: the AUTHORITY-side registration step).
func registerVehicleRoot(t *testing.T, db *sql.DB, vehicle string) {
	t.Helper()
	gov := NewRootGovernance(db)
	if _, err := gov.RegisterRoot(context.Background(), vehicle); err != nil {
		t.Fatalf("register root for %s: %v", vehicle, err)
	}
}

// bindGateway inserts an authority-side vehicle–gateway binding row (up8).
func bindGateway(t *testing.T, db *sql.DB, vehicle, gateway string) {
	t.Helper()
	if _, err := db.ExecContext(context.Background(), `
INSERT IGNORE INTO vehicle_gateway_bindings (vehicle_id, gateway_id) VALUES (?, ?)`,
		vehicle, gateway); err != nil {
		t.Fatalf("bind %s->%s: %v", vehicle, gateway, err)
	}
}

func resetRootTables(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, tbl := range []string{"v2x_physical_roots", "v2x_root_bindings", "v2x_allocations", "evidence_events"} {
		if _, err := db.ExecContext(context.Background(), "TRUNCATE TABLE "+tbl); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
}

// T2 / T3 — multiple credentials / pseudonyms of ONE vehicle collapse to one
// physical root (V2X-INV-01): 5 pseudonyms → 1 independent unit.
func TestRoot_MultiCredentialCollapse_T2T3(t *testing.T) {
	db := openTestDB(t)
	resetRootTables(t, db)

	ctx := context.Background()
	for i := 1; i <= 5; i++ {
		issueAllocation(t, db, fmt.Sprintf("A-R1-%d", i), fmt.Sprintf("P-R1-%d", i), "VH-ROOT-1")
	}
	for i := 1; i <= 2; i++ {
		issueAllocation(t, db, fmt.Sprintf("A-R2-%d", i), fmt.Sprintf("P-R2-%d", i), "VH-ROOT-2")
	}
	// Eager authority materialization (Q-A).
	registerVehicleRoot(t, db, "VH-ROOT-1")
	registerVehicleRoot(t, db, "VH-ROOT-2")

	resolver := NewRootResolver(db)
	refs := make([]RootRef, 0, 7)
	for i := 1; i <= 5; i++ {
		ref, err := resolver.ResolveByPseudonym(ctx, fmt.Sprintf("P-R1-%d", i))
		if err != nil {
			t.Fatalf("resolve P-R1-%d: %v", i, err)
		}
		if !ref.Resolved || ref.RootID != rootIDFromAnchor("VH-ROOT-1") {
			t.Fatalf("P-R1-%d must resolve to VH-ROOT-1 root, got %+v", i, ref)
		}
		refs = append(refs, ref)
	}
	for i := 1; i <= 2; i++ {
		ref, err := resolver.ResolveByPseudonym(ctx, fmt.Sprintf("P-R2-%d", i))
		if err != nil {
			t.Fatalf("resolve P-R2-%d: %v", i, err)
		}
		refs = append(refs, ref)
	}

	res := Collapse(refs)
	if res.IndependentUnits != 2 {
		t.Fatalf("V2X-INV-01: expected 2 independent units (2 vehicles), got %d", res.IndependentUnits)
	}
	if res.SameRootSources != 5 {
		t.Fatalf("V2X-INV-01: expected 5 collapsed same-root sources, got %d", res.SameRootSources)
	}
	if res.WeightUnits != 2.0 {
		t.Fatalf("V2X-INV-01: expected weight 2.0, got %v", res.WeightUnits)
	}
}

// INV-2 — a SUSPENDED root makes all its sources DO_NOT_COUNT, even when the
// allocation is still ACTIVE (SOURCE_STATE_VALID=FALSE at L2).
func TestRoot_SuspendedRoot_INV2(t *testing.T) {
	db := openTestDB(t)
	resetRootTables(t, db)

	ctx := context.Background()
	issueAllocation(t, db, "A-SUS-1", "P-SUS-1", "VH-SUS")
	registerVehicleRoot(t, db, "VH-SUS")

	resolver := NewRootResolver(db)
	ref, err := resolver.ResolveByPseudonym(ctx, "P-SUS-1")
	if err != nil || !ref.Resolved {
		t.Fatalf("resolve: %v ref=%+v", err, ref)
	}
	if ref.Status != RootActive {
		t.Fatalf("new root must be ACTIVE, got %s", ref.Status)
	}

	// Authority-side transition (settlement-driven path in production).
	if err := resolver.SetRootStatus(ctx, ref.RootID, RootSuspended); err != nil {
		t.Fatalf("set suspended: %v", err)
	}
	ref2, err := resolver.ResolveByPseudonym(ctx, "P-SUS-1")
	if err != nil {
		t.Fatalf("re-resolve: %v", err)
	}
	if ref2.Status != RootSuspended {
		t.Fatalf("expected SUSPENDED status, got %s", ref2.Status)
	}
	res := Collapse([]RootRef{ref2})
	if res.SuspendedSources != 1 || res.IndependentUnits != 0 {
		t.Fatalf("INV-2: suspended root must DO_NOT_COUNT, got %+v", res)
	}
	if err := resolver.SetRootStatus(ctx, ref.RootID, "BOGUS"); err == nil {
		t.Fatalf("invalid status must be rejected")
	}
}

// F13 — an unknown pseudonym yields UNRESOLVED (auxiliary only, INV-6).
func TestRoot_UnresolvedPseudonym_F13(t *testing.T) {
	db := openTestDB(t)
	resetRootTables(t, db)

	ref, err := NewRootResolver(db).ResolveByPseudonym(context.Background(), "P-NO-SUCH")
	if err != nil {
		t.Fatalf("resolve unknown: %v", err)
	}
	if ref.Resolved {
		t.Fatalf("unknown pseudonym must be unresolved, got %+v", ref)
	}
	if ref.Independence != IndependenceUnresolved {
		t.Fatalf("expected UNRESOLVED, got %s", ref.Independence)
	}
	res := Collapse([]RootRef{ref})
	if res.UnresolvedSources != 1 || res.IndependentUnits != 0 {
		t.Fatalf("INV-6: unresolved must be auxiliary only, got %+v", res)
	}
}

// Q-A: a KNOWN vehicle whose root was NOT eagerly materialised is UNRESOLVED —
// the runtime resolver never creates roots (read-only; governance gap, not a
// signal to fabricate).
func TestRoot_EagerOnly_NoRootRowIsUnresolved(t *testing.T) {
	db := openTestDB(t)
	resetRootTables(t, db)

	ctx := context.Background()
	issueAllocation(t, db, "A-NOROOT-1", "P-NOROOT-1", "VH-NO-ROOT")
	// NOTE: no RegisterRoot — the root row is deliberately absent.

	ref, err := NewRootResolver(db).ResolveByPseudonym(ctx, "P-NOROOT-1")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if ref.Resolved {
		t.Fatalf("Q-A: absent root row must be UNRESOLVED (never self-created), got %+v", ref)
	}
}

// F6 — the client can never self-declare a root: the resolver returns the
// authority-derived root regardless of any client-supplied value (there is no
// client-settable root field on the resolution path).
func TestRoot_ClientCannotSelfDeclare_F6(t *testing.T) {
	db := openTestDB(t)
	resetRootTables(t, db)

	ctx := context.Background()
	issueAllocation(t, db, "A-F6-1", "P-F6-1", "VH-F6")
	registerVehicleRoot(t, db, "VH-F6")

	resolver := NewRootResolver(db)
	ref, err := resolver.ResolveByPseudonym(ctx, "P-F6-1")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	want := rootIDFromAnchor("VH-F6")
	if ref.RootID != want {
		t.Fatalf("F6: authority-derived root mismatch: got %s want %s", ref.RootID, want)
	}
}

// ResolveBySender — LEGACY sender path via vehicle_gateway_bindings, plus a
// sender that IS the vehicle (LEGACY_PROFILE sender_id == vehicle_id).
func TestRoot_ResolveBySender_Legacy(t *testing.T) {
	db := openTestDB(t)
	resetRootTables(t, db)

	ctx := context.Background()
	bindGateway(t, db, "VH-SND-1", "GW-SND-1")
	registerVehicleRoot(t, db, "VH-SND-1")
	registerVehicleRoot(t, db, "VH-LEGACY-1")
	resolver := NewRootResolver(db)

	ref, err := resolver.ResolveBySender(ctx, "GW-SND-1")
	if err != nil {
		t.Fatalf("resolve sender: %v", err)
	}
	if !ref.Resolved || ref.RootID != rootIDFromAnchor("VH-SND-1") {
		t.Fatalf("bound gateway must resolve to vehicle root, got %+v", ref)
	}

	ref2, err := resolver.ResolveBySender(ctx, "VH-LEGACY-1")
	if err != nil {
		t.Fatalf("resolve legacy sender: %v", err)
	}
	if !ref2.Resolved || ref2.RootID != rootIDFromAnchor("VH-LEGACY-1") {
		t.Fatalf("legacy sender must be its own root, got %+v", ref2)
	}
}
