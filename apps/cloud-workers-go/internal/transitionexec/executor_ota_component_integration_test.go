//go:build integration

// RM2-06C-A (task card RM2-06C-A-COMPONENT.md) — OTA Capability Feedback
// COMPONENT closure against REAL MySQL (aegisdrive_rm2_test @127.0.0.1:33308,
// migration up85 twin-table model).
//
// Proves the D2 §1 component closed loop through the authoritative twin-table
// model and the OTA production adapter — with the conclusion ceiling held at
// COMPONENT level (OTA_CAPABILITY_FEEDBACK_COMPONENT_CLOSED, NOT a claimed
// production loop; the production AuthorizeTyped HTTP host is RM2-06C-B/04P):
//
//	real Settlement(S) -> Transition (ApplyCapabilityEpochCAS) -> CapabilityEpoch
//	  N -> N+1 -> CapabilityReader.Resolve() -> read N+1 (SUSPENDED / REVOKED)
//	  -> OTA UpgradeAdapter.CapabilityState() warns the OTA path.
//
// The five mandated negative/positive checks:
//  1. duplicate settlement does NOT advance twice (UNIQUE source_settlement_id).
//  2. stale expected_epoch -> CAS CONFLICT (never 18 -> 19).
//  3. SUSPENDED AND REVOKED are both parsed to DENY by CapabilityReader /
//     DecisionFor (the OTA port consumes the authoritatively RESTRICTIVE read).
//  4. crash/retry idempotency: re-delivering the SAME settlement returns
//     ALREADY_APPLIED without a second epoch advance.
//  5. read side is the REAL statefeedback.CapabilityReader (bound into the OTA
//     adapter), never a mock / in-memory projection.
//
// No manual SQL: the write leg uses the production ApplyCapabilityEpochCAS
// executor exclusively; the read leg uses the production CapabilityReader. This
// file's only SQL is test-fabrication of the twin table reset (DELETE) so the
// ASSERTIONS start from a clean baseline.
package transitionexec

import (
	"context"
	"testing"

	"aegisdrive/cloud-workers-go/internal/authorityruntime"
	"aegisdrive/cloud-workers-go/internal/statefeedback"
)

// TestRM206C_OTACapabilityFeedbackComponent_REVOKED parses REVOKED to DENY and
// proves the OTA adapter consumes the real twin-table read.
func TestRM206C_OTACapabilityFeedbackComponent_REVOKED(t *testing.T) {
	db := txOpen(t)
	casSeedOpen(t, db) // clears capability_epoch_records + capability_heads
	if _, err := db.Exec(`DELETE FROM transition_requirements`); err != nil {
		t.Fatalf("clear transition_requirements: %v", err)
	}
	ctx := context.Background()
	ex := New(db)

	const subject = "vehicle-ota-06ca-revoked"
	const domain = "ota"
	const capType = "OTA_INSTALL"

	// 5) read side is the REAL CapabilityReader (bound into the OTA adapter).
	reader := statefeedback.NewCapabilityReader(db)
	adapter := authorityruntime.NewUpgradeAdapter().WithCapabilityReader(reader)

	// Baseline open (NONE) -> OTA port Allow.
	st0, err := reader.Resolve(ctx, subject, domain, capType)
	if err != nil {
		t.Fatalf("baseline resolve: %v", err)
	}
	if st0.Status != "NONE" || st0.Epoch != 0 {
		t.Fatalf("baseline -> %+v, want NONE epoch 0", st0)
	}
	d0, err := adapter.CapabilityState(ctx, subject, domain, capType)
	if err != nil {
		t.Fatalf("OTA adapter baseline read: %v", err)
	}
	if !d0.Allow || d0.State != "NONE" {
		t.Fatalf("baseline OTA capability must be neutral-ALLOW (NONE), got %+v", d0)
	}

	// 3) REVOKED parsed to DENY: settlement S-rev drives epoch 0 -> 1 REVOKED.
	res, err := ex.ApplyCapabilityEpochCAS(ctx, CapabilityEpochCASParts{
		SubjectID: subject, Domain: domain, CapabilityType: capType,
		ExpectedPreviousEpoch: 0, NewStatus: "REVOKED", SourceSettlementID: "settle-ota-06ca-rev", PolicyVersion: 1,
	})
	if err != nil {
		t.Fatalf("REVOKED CAS apply: %v", err)
	}
	if !res.Applied || res.NewEpoch != 1 || res.NewStatus != "REVOKED" {
		t.Fatalf("REVOKED CAS -> %+v, want APPLIED epoch 1 REVOKED", res)
	}

	// Reader resolves epoch 1 -> REVOKED, DENY (positive check 3 upper branch).
	st1, err := reader.Resolve(ctx, subject, domain, capType)
	if err != nil {
		t.Fatalf("resolve after REVOKED: %v", err)
	}
	if st1.Epoch != 1 || st1.Status != "REVOKED" {
		t.Fatalf("after REVOKED -> %+v, want REVOKED epoch 1", st1)
	}
	if d := statefeedback.DecisionFor(st1); d.Allow {
		t.Fatalf("REVOKED capability must DENY via CapabilityReader, got %+v", d)
	}

	// OTA adapter consumes the SAME real read -> REVOKED, DENY (not a mock).
	d1, err := adapter.CapabilityState(ctx, subject, domain, capType)
	if err != nil {
		t.Fatalf("OTA adapter REVOKED read: %v", err)
	}
	if d1.Allow || d1.State != "REVOKED" {
		t.Fatalf("OTA adapter must DENY REVOKED, got %+v", d1)
	}

	// 4) crash/retry idempotency: re-delivering SAME settlement -> ALREADY_APPLIED.
	resDup, err := ex.ApplyCapabilityEpochCAS(ctx, CapabilityEpochCASParts{
		SubjectID: subject, Domain: domain, CapabilityType: capType,
		ExpectedPreviousEpoch: 1, NewStatus: "ACTIVE", SourceSettlementID: "settle-ota-06ca-rev", PolicyVersion: 1,
	})
	if err != nil {
		t.Fatalf("re-delivery of same settlement returned error (want ALREADY_APPLIED): %v", err)
	}
	if resDup.Applied || resDup.Code != CASAlreadyApplied {
		t.Fatalf("crash replay of same settlement -> %+v, want ALREADY_APPLIED (no second advance)", resDup)
	}

	// 1) duplicate settlement did NOT advance the head twice.
	stAfter, _ := reader.Resolve(ctx, subject, domain, capType)
	if stAfter.Epoch != 1 || stAfter.Status != "REVOKED" {
		t.Fatalf("head must stay epoch 1 REVOKED after duplicate replay, got %+v", stAfter)
	}

	// 2) stale expected_epoch -> CONFLICT (a NEW settlement with a stale epoch).
	resCon, err := ex.ApplyCapabilityEpochCAS(ctx, CapabilityEpochCASParts{
		SubjectID: subject, Domain: domain, CapabilityType: capType,
		ExpectedPreviousEpoch: 5, // current is 1 -> stale (0 means any, so use a stale NONZERO)
		NewStatus:             "ACTIVE", SourceSettlementID: "settle-ota-06ca-stale", PolicyVersion: 1,
	})
	if err != nil {
		t.Fatalf("stale CAS returned error (want CONFLICT): %v", err)
	}
	if resCon.Applied || resCon.Code != CASConflict {
		t.Fatalf("stale expected_epoch -> %+v, want CONFLICT", resCon)
	}
	stCon, _ := reader.Resolve(ctx, subject, domain, capType)
	if stCon.Epoch != 1 || stCon.Status != "REVOKED" {
		t.Fatalf("CONFLICT must not advance head, got %+v", stCon)
	}
}
