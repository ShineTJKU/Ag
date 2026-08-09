//go:build integration

// RM2-06 (task rm2-06) atomic CAS transition + CapabilityPort read closed-loop
// integration tests against REAL MySQL (aegisdrive_rm2_test @127.0.0.1:33308,
// migration head 85).
//
// Proves the D2 §1 closed loop end-to-end through the authoritative twin-table
// model (ADR-001 DECISION-01):
//   closed loop:  seed ACTIVE capability -> Resolve=Allow -> Settlement-driven
//                 SUSPEND_CAPABILITY CAS -> Resolve=SUSPENDED -> Deny
//   duplicate settlement -> ALREADY_APPLIED (never epoch 18 -> 19)     [§92/ADR-001]
//   crash replay     -> re-delivering same settlement returns ALREADY_APPLIED (§93)
//   stale expected   -> CONFLICT, no advance
//   read fail-closed -> nil DB yields an error (never fabricated Allow)
package transitionexec

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"aegisdrive/cloud-workers-go/internal/statefeedback"
)

// set up the twin-table capability for a subject/domain/type.
func casSeedOpen(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`DELETE FROM capability_epoch_records`); err != nil {
		t.Fatalf("clear capability_epoch_records: %v", err)
	}
	if _, err := db.Exec(`DELETE FROM capability_heads`); err != nil {
		t.Fatalf("clear capability_heads: %v", err)
	}
}

func TestCapabilityEpochCASClosedLoop(t *testing.T) {
	db := txOpen(t)
	casSeedOpen(t, db)
	if _, err := db.Exec(`DELETE FROM transition_requirements`); err != nil {
		t.Fatalf("clear transition_requirements: %v", err)
	}
	ctx := context.Background()
	ex := New(db)

	const subject = "vehicle-cas-1"
	const domain = "ota"
	const capType = "OTA_INSTALL"

	// 1. Baseline: no capability -> Resolve returns NONE (open).
	reader := statefeedback.NewCapabilityReader(db)
	st, err := reader.Resolve(ctx, subject, domain, capType)
	if err != nil {
		t.Fatalf("baseline resolve: %v", err)
	}
	if st.Status != "NONE" || st.Epoch != 0 {
		t.Fatalf("baseline resolve -> got %+v, want NONE epoch 0", st)
	}
	if d := statefeedback.DecisionFor(st); !d.Allow {
		t.Fatalf("baseline should be neutral Allow (got %+v)", d)
	}

	// 2. First transition: settlement S1 establishes epoch 1 = SUSPENDED.
	res1, err := ex.ApplyCapabilityEpochCAS(ctx, CapabilityEpochCASParts{
		SubjectID: subject, Domain: domain, CapabilityType: capType,
		ExpectedPreviousEpoch: 0, NewStatus: "SUSPENDED", SourceSettlementID: "settle-cas-1", PolicyVersion: 1,
	})
	if err != nil {
		t.Fatalf("first CAS apply: %v", err)
	}
	if !res1.Applied || res1.Code != CASApplied || res1.NewEpoch != 1 || res1.PreviousEpoch != 0 {
		t.Fatalf("first CAS apply -> %+v, want APPLIED epoch 1 from 0", res1)
	}

	// 3. Resolve now reads SUSPENDED epoch 1 -> Deny.
	st2, err := reader.Resolve(ctx, subject, domain, capType)
	if err != nil {
		t.Fatalf("resolve after S1: %v", err)
	}
	if st2.Epoch != 1 || st2.Status != "SUSPENDED" {
		t.Fatalf("resolve after S1 -> %+v, want SUSPENDED epoch 1", st2)
	}
	if d := statefeedback.DecisionFor(st2); d.Allow {
		t.Fatalf("SUSPENDED capability must DENY (got %+v)", d)
	}

	// 4. Duplicate settlement S1 -> ALREADY_APPLIED (never epoch 2).
	resDup, err := ex.ApplyCapabilityEpochCAS(ctx, CapabilityEpochCASParts{
		SubjectID: subject, Domain: domain, CapabilityType: capType,
		ExpectedPreviousEpoch: 1, NewStatus: "ACTIVE", SourceSettlementID: "settle-cas-1", PolicyVersion: 1,
	})
	if err != nil {
		t.Fatalf("duplicate settle apply returned error (want ALREADY_APPLIED): %v", err)
	}
	if resDup.Applied || resDup.Code != CASAlreadyApplied {
		t.Fatalf("duplicate settlement -> %+v, want ALREADY_APPLIED (no advance)", resDup)
	}

	// 5. Head must still be epoch 1 SUSPENDED.
	st3, _ := reader.Resolve(ctx, subject, domain, capType)
	if st3.Epoch != 1 || st3.Status != "SUSPENDED" {
		t.Fatalf("after duplicate settle head advanced (!): %+v", st3)
	}

	// 6. A NEW settlement S2 legitimately advances epoch 1 -> 2 (restore ACTIVE).
	res2, err := ex.ApplyCapabilityEpochCAS(ctx, CapabilityEpochCASParts{
		SubjectID: subject, Domain: domain, CapabilityType: capType,
		ExpectedPreviousEpoch: 1, NewStatus: "ACTIVE", SourceSettlementID: "settle-cas-2", PolicyVersion: 1,
	})
	if err != nil {
		t.Fatalf("second CAS apply: %v", err)
	}
	if !res2.Applied || res2.NewEpoch != 2 || res2.PreviousEpoch != 1 {
		t.Fatalf("second CAS apply -> %+v, want epoch 2 from 1", res2)
	}

	// 7. Stale expected epoch (CAS conflict) must NOT advance (never 18 -> 19 style).
	resC, err := ex.ApplyCapabilityEpochCAS(ctx, CapabilityEpochCASParts{
		SubjectID: subject, Domain: domain, CapabilityType: capType,
		ExpectedPreviousEpoch: 1, // current is 2 -> conflict
		NewStatus: "SUSPENDED", SourceSettlementID: "settle-cas-3", PolicyVersion: 1,
	})
	if err != nil {
		t.Fatalf("stale CAS apply error: %v", err)
	}
	if resC.Applied || resC.Code != CASConflict {
		t.Fatalf("stale expected_epoch -> %+v, want CONFLICT", resC)
	}
	stC, _ := reader.Resolve(ctx, subject, domain, capType)
	if stC.Epoch != 2 || stC.Status != "ACTIVE" {
		t.Fatalf("CONFLICT must not advance head: %+v", stC)
	}
}

func TestCapabilityPortFailClosed(t *testing.T) {
	// A nil DB CapabilityReader must DENY (return an error), never Allow.
	reader := statefeedback.NewCapabilityReader(nil)
	_, err := reader.Resolve(context.Background(), "s", "ota", "OTA_INSTALL")
	if err == nil {
		t.Fatalf("nil-DB CapabilityPort must fail closed (return error)")
	}
	if !strings.Contains(err.Error(), "fail-closed") {
		t.Fatalf("nil-DB error should carry fail-closed marker, got: %v", err)
	}
}
