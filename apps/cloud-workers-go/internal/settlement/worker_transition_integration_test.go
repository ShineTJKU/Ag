//go:build integration

package settlement

// worker_transition_integration_test.go — FIX-V292-SETTLE-03 GAP-B regression.
//
// The transition coordinator emits state_transition_requirement.requirement_id as
// "req-" + 64-hex settlement id = 68 chars, which overflows the VARCHAR(64)
// production column (MySQL Error 1406) and blocked the settlement-driven
// transitionexec write (GAP-B). This test reproduces that overflow and verifies
// persistTransitionRequirement now bounds the id to a deterministic 64-hex value,
// so a genuine untrusted settlement can persist its transition requirement.

import (
	"context"
	"database/sql"
	"testing"

	"aegisdrive/evidencev29"
)

// TestSettlementWorker_Untrusted_PersistsBoundedTransitionRequirement proves the
// 1406 fix: a 68-char requirement_id (req-<64hex settlement>) must persist as a
// bounded 64-hex id without error, and a row must land in
// state_transition_requirement keyed by the operation.
func TestSettlementWorker_Untrusted_PersistsBoundedTransitionRequirement(t *testing.T) {
	db := mustCreateSchema(t)
	w := buildWorker(t, db, nil)
	op := opHex("untrusted-1406")
	settlementID := "aabbccddeeff00112233445566778899aabbccddeeff00112233445566778899" // 64 hex
	// The coordinator emits "req-" + settlementID (68 chars) — the historical 1406 trigger.
	longReqID := "req-" + settlementID
	if len(longReqID) != 68 {
		t.Fatalf("precondition: expected 68-char requirement_id, got %d", len(longReqID))
	}
	req := &evidencev29.StateTransitionRequirement{
		RequirementID:      longReqID,
		SourceSettlementID: settlementID,
		AffectedDomain:     "OTA",
		AffectedObjectID:   op,
		Type:               evidencev29.ReqSuspendCapability,
		Severity:           8,
		RequiredAuthority:  evidencev29.AuthGovernanceApproval,
		EvidenceRoot:       "e5aabbccddeeff00112233445566778899aabbccddeeff00112233445566778aa",
		Deadline:           0,
		Status:             evidencev29.ReqStatusProposed,
		PolicyVersion:      1,
	}
	tev := &evidencev29.TransitionEvidence{ChainBlockNumber: 8892}
	msg := OutboxMessage{OperationID: op}
	if err := w.persistTransitionRequirement(context.Background(), msg, req, tev); err != nil {
		t.Fatalf("persistTransitionRequirement must not error after 1406 fix, got: %v", err)
	}
	// The persisted requirement_id must be a bounded 64-hex id (fits VARCHAR(64)).
	var storedID string
	if err := db.QueryRow(`SELECT requirement_id FROM state_transition_requirement WHERE operation_id = ?`, op).Scan(&storedID); err != nil {
		t.Fatalf("read persisted transition requirement: %v", err)
	}
	if len(storedID) != 64 {
		t.Fatalf("requirement_id must be bounded to 64 chars, got len=%d value=%q", len(storedID), storedID)
	}
	// source_settlement_id threading intact.
	var src string
	if err := db.QueryRow(`SELECT source_settlement_id FROM state_transition_requirement WHERE operation_id = ?`, op).Scan(&src); err != nil {
		t.Fatalf("read source_settlement_id: %v", err)
	}
	if src != settlementID {
		t.Fatalf("source_settlement_id mismatch: got %q want %q", src, settlementID)
	}
	var _ *sql.DB = db
}
