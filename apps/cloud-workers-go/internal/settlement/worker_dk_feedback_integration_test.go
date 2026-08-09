//go:build integration

package settlement

// worker_dk_feedback_integration_test.go — RM2-06D (task rm2-06d) Digital Key
// feedback production-loop integration test against REAL MySQL
// (aegisdrive_rm2_test @127.0.0.1:33308, migration head up85).
//
// Authoritative WRITE-side proof that the DIGITAL_KEY Settlement -> FREEZE_DK_LEASE
// transition -> next-unlock DENY loop runs through the PRODUCTION worker pipeline —
// NOT a test-script direct write to digital_key_lease (RM2-D2 2 情况 C prohibition).
// It mirrors the production wiring in cmd/settlement-feedback-worker/main.go:
//
//	NewWorker(WithChainReader(confirmedReader), WithFeedback(NewTransitionAdapter(transitionexec.New(db))))
//
// so the production call path for executor.ReplaceBinding (previously none — DA-01-F13)
// is genuinely exercised end-to-end:
//
//	seeded ACTIVE digital_key_lease (device_binding_id = digest64("binding", op))
//	-> adverse DIGITAL_KEY evidence + ANCHORED batch + handoff
//	-> worker Run: VerifyAndSettleTrusted produces a DIGITAL_KEY SETTLED_UNTRUSTED
//	   settlement_record row
//	-> runFeedbackTransition -> TransitionAdapter.RunSettlementFeedback ->
//	   requirementFor(DIGITAL_KEY + UNTRUSTED) = REBIND_DEVICE (FREEZE_DK_LEASE)
//	-> coordinator.Execute -> executor.ReplaceBinding ->
//	   digital_key_lease SET status='FROZEN'  (the ONLY place that write happens)
//	-> transition_requirements row (FREEZE_DK_LEASE) keyed to the settlement
//	-> read side (statefeedback.Reader / LeaseAdapter) sees FROZEN -> DENY
//
// NOTE on the fixture: seeding an ACTIVE lease via INSERT is legitimate setup
// (the gateway's issued lease). It is NOT the forbidden manual
// `UPDATE digital_key_lease SET status='FROZEN'`; the FROZEN write below is made
// only by the settlement-driven transitionexec.ReplaceBinding.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"testing"
	"time"

	"aegisdrive/cloud-workers-go/internal/authorityruntime"
	"aegisdrive/cloud-workers-go/internal/statefeedback"
	"aegisdrive/cloud-workers-go/internal/transitionexec"
	"aegisdrive/evidencev29"
)

// TestSettlementWorker_DigitalKey_Feedback_FreezeDeny proves the DK write-side
// production loop end-to-end through the production worker wiring.
func TestSettlementWorker_DigitalKey_Feedback_FreezeDeny(t *testing.T) {
	db := mustCreateSchema(t) // clears settlement/operations/evidence tables
	if err := clearDKTables(t, db); err != nil {
		t.Fatalf("clear dk tables: %v", err)
	}

	op := opHex("dkfeedback")
	bindKey := dkBIndKey("binding", op) // deterministic device_binding_id (production convention)

	// Seed ACTIVE lease + grant for the binding (legit fixture, not the forbidden
	// manual FROZEN write).
	seedActiveLease(t, db, bindKey)
	seedActiveGrant(t, db, bindKey)

	// Seed the DIGITAL_KEY operation + ADVERSE evidence (replay/security violation)
	// + ANCHORED evidence batch + ANCHOR_FINALIZED handoff (what the evidence and
	// anchor workers produce for a replayed unlock).
	opID := op
	ev := "ev-dk-" + op[:12]
	root := opHex("dkmerkle")
	if _, err := db.Exec(`INSERT INTO operations (operation_id,business_type,subject_id,status) VALUES (?,?,?,?)`,
		opID, "DIGITAL_KEY", "subj-"+op[:8], "ANCHORED"); err != nil {
		t.Fatalf("insert operation: %v", err)
	}
	// ADVERSE evidence: HIGH risk + replay/conflict signal => settles untrusted.
	if _, err := db.Exec(`INSERT INTO evidence_events (evidence_id,event_type,risk_level,operation_id,batch_id,event_hash) VALUES (?,?,?,?,?,?)`,
		ev, "DIGITAL_KEY_UNLOCK_REPLAY", "HIGH", opID, "batch-dk", "hash"); err != nil {
		t.Fatalf("insert evidence: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO evidence_batches (batch_id, merkle_root, event_count, first_event_id, last_event_id, status, tx_hash, block_number, worker_id) VALUES (?, ?, 1, ?, ?, 'ANCHORED', '0xtx-dk', 42, 'test-worker')`,
		"batch-dk", root, ev, ev); err != nil {
		t.Fatalf("insert ANCHORED evidence_batches: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO settlement_outbox (operation_id,evidence_batch_id,evidence_root,tx_hash,block_number,status) VALUES (?,?,?,?,?,'PENDING')`,
		opID, "batch-dk", root, "0xtx-dk", 42); err != nil {
		t.Fatalf("insert handoff: %v", err)
	}

	// Build the worker with the PRODUCTION feedback wiring (real executor bound via
	// NewTransitionAdapter -> coordinator -> executor.ReplaceBinding).
	exec := transitionexec.New(db)
	feedback := authorityruntime.NewTransitionAdapter(exec)
	w := workerWithFeedback(t, db, &confirmedReader{root: root}, feedback)
	if err := w.Run(context.Background()); err != nil {
		t.Fatalf("worker Run: %v", err)
	}

	// --- WRITE SIDE 1: DIGITAL_KEY settlement_record row ---
	var sType, state string
	if err := db.QueryRow(`SELECT settlement_type, state FROM settlement_record WHERE operation_id = ?`, opID).Scan(&sType, &state); err != nil {
		t.Fatalf("read DIGITAL_KEY settlement_record: %v", err)
	}
	if sType != "DIGITAL_KEY" {
		t.Fatalf("settlement_type must be DIGITAL_KEY, got %q", sType)
	}
	if state != "SETTLED_UNTRUSTED" {
		t.Fatalf("adverse DK evidence must settle untrusted, got %q", state)
	}

	// --- WRITE SIDE 2: lease FROZEN via the production transition (not manual SQL) ---
	var leaseStatus string
	if err := db.QueryRow(`SELECT status FROM digital_key_lease WHERE device_binding_id = ? ORDER BY valid_until DESC, lease_id DESC LIMIT 1`, bindKey).Scan(&leaseStatus); err != nil {
		t.Fatalf("re-read lease status: %v", err)
	}
	if leaseStatus != "FROZEN" {
		t.Fatalf("DIGITAL_KEY settlement must freeze the lease via production ReplaceBinding, got %q", leaseStatus)
	}

	// --- WRITE SIDE 3: FREEZE_DK_LEASE / REBIND_DEVICE transition_requirements row (up85) ---
	var trCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM transition_requirements
		WHERE target_subject = ? AND target_domain = 'DIGITAL_KEY' AND transition_type = 'REBIND_DEVICE'`, opID).Scan(&trCount); err != nil {
		t.Fatalf("count transition_requirements: %v", err)
	}
	if trCount < 1 {
		t.Fatalf("must persist a FREEZE_DK_LEASE (REBIND_DEVICE) transition requirement, got %d", trCount)
	}

	// --- READ SIDE: the FROZEN lease must be DENY via the LeasePort adapter ---
	reader := statefeedback.New(db)
	lp := authorityruntime.NewLeaseAdapter(reader)
	allow, err := lp.ValidateLease(bindKey)
	if err != nil {
		t.Fatalf("ValidateLease: %v", err)
	}
	if allow {
		t.Fatalf("a FROZEN lease must be read as DENY (not allowed) for the next unlock")
	}

	_ = time.Now
}

// dkBIndKey reproduces transitionexec.digest64("binding", id) — the deterministic
// device_binding_id the production executor derives to freeze a lease. It MUST
// stay identical to transitionexec.digest64 or the read would never see the write
// (a fake loop). Same SHA-256("binding|id") convention re-derived in
// statefeedback.bindingKey and cloud-api dkBindingKey.
func dkBIndKey(parts ...string) string {
	joined := ""
	for i, p := range parts {
		if i > 0 {
			joined += "|"
		}
		joined += p
	}
	h := sha256.Sum256([]byte(joined))
	return hex.EncodeToString(h[:])
}

// seedActiveLease inserts an ACTIVE digital_key_lease fixture row keyed to the
// derived device_binding_id (production convention).
func seedActiveLease(t *testing.T, db *sql.DB, bindKey string) {
	t.Helper()
	now := uint64(time.Now().Unix())
	if _, err := db.Exec(`INSERT INTO digital_key_lease
	   (lease_id, grant_id, checkpoint_id, device_binding_id, vehicle_id,
	    gateway_binding_id, profile, allowed_action_bitmap, slot_start, slot_end,
	    valid_from, valid_until, settlement_deadline, trust_decision_snapshot_id,
	    decision_decision, status, created_at)
	VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,NOW())`,
		"LEASE-"+bindKey[:12], "GR-"+bindKey[:12], "", bindKey, "VEH-"+bindKey[:8], "",
		"PHONE", "", 0, 0, now, now+3600, now+3600, "SNAP", "APPROVE", "ACTIVE"); err != nil {
		t.Fatalf("seed ACTIVE lease: %v", err)
	}
}

// seedActiveGrant inserts an ACTIVE digital_key_grant fixture row for the binding.
func seedActiveGrant(t *testing.T, db *sql.DB, bindKey string) {
	t.Helper()
	now := time.Now()
	if _, err := db.Exec(`INSERT INTO digital_key_grant
	   (grant_id, vehicle_id, owner_id, grantee_device_id, profile,
	    allowed_action_bitmap, valid_from, valid_until, status, created_at)
	VALUES (?,?,?,?,?,?,?,?,?,NOW())`,
		"GR-"+bindKey[:12], "VEH-"+bindKey[:8], "owner-1", bindKey, "PHONE",
		"", now, now.Add(2*time.Hour), "ACTIVE"); err != nil {
		t.Fatalf("seed ACTIVE grant: %v", err)
	}
}

// clearDKTables clears DK authoritative tables so the loop is reproducible.
func clearDKTables(t *testing.T, db *sql.DB) error {
	t.Helper()
	for _, tb := range []string{"digital_key_lease", "digital_key_grant"} {
		if !tableExists(db, tb) {
			continue
		}
		if _, err := db.Exec("DELETE FROM `" + tb + "`"); err != nil {
			return err
		}
	}
	return nil
}

// workerWithFeedback builds a settlement worker with the production feedback
// adapter bound (the RM2-06D write-side caller for executor.ReplaceBinding).
func workerWithFeedback(t *testing.T, db *sql.DB, reader evidencev29.ChainReader, feedback authorityruntime.FeedbackPort) *Worker {
	t.Helper()
	w := buildWorker(t, db, reader) // NewWorker + WithChainReader
	w.feedback = feedback           // bind the production TransitionAdapter exactly as main.go does
	return w
}
