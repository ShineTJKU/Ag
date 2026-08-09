//go:build integration

package settlement

// worker_v2x_feedback_integration_test.go — RM2-06E (task rm2-06e) V2X feedback
// production-loop integration test against REAL MySQL (aegisdrive_rm2_test
// @127.0.0.1:33308, migration head up85).
//
// Authoritative WRITE-side proof that the V2X_EVENT Settlement -> LOWER_TRUST
// transition -> next-evaluation-lower-weight loop runs through the PRODUCTION
// worker pipeline (RM2 D2 §73, E2E-04) — NOT a test-script direct write to
// v2x_reputation (RM2-D2 §119 prohibition; audit: no manual UPDATE of
// v2x_reputation / trust state anywhere in this test).
//
// It mirrors the production wiring in cmd/settlement-feedback-worker/main.go:
//
//	NewWorker(WithChainReader(confirmedReader), WithFeedback(NewTransitionAdapter(transitionexec.New(db))))
//
// Flow:
//
//	seed ACTIVE v2x_reputation (entity @ 80 ACTIVE)      <- legit fixture (factory-set)
//	-> adverse V2X evidence + ANCHORED batch + handoff
//	-> worker Run: VerifyAndSettleTrusted produces a V2X_EVENT SETTLED_UNTRUSTED
//	   settlement_record row
//	-> runFeedbackTransition -> requirementFor(V2X + UNTRUSTED) = LOWER_TRUST
//	-> coordinator.Execute -> executor.LowerTrust
//	-> v2x_reputation score 80 -> 65, service_status ACTIVE -> ACTIVE_WITH_MONITORING
//	   (the ONLY place that write happens — the transitionexec author)
//	-> transition_requirements row (LOWER_TRUST) keyed to the settlement
//	-> next V2X evaluation (TrustPolicy over the authoritative lowered state):
//	   single source contributes no support weight and stays CANDIDATE/MONITORING,
//	   never fabricated CONFIRMED/ALLOW.
//
// Seeding the entity at ACTIVE/80 is legitimate setup (the onboarded entity trust
// state); the forbidden form is `UPDATE v2x_reputation SET ...` degrading trust
// manually, which is exactly what this test avoids (only LowerTrust writes it down).

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"aegisdrive/cloud-workers-go/internal/authorityruntime"
	"aegisdrive/cloud-workers-go/internal/transitionexec"
	"aegisdrive/cloud-workers-go/internal/v2x"
	"aegisdrive/evidencev29"
)

// TestSettlementWorker_V2X_Feedback_LowerTrustNextEval proves the V2X write-side
// production loop end-to-end and the next-evaluation read of the lowered trust.
func TestSettlementWorker_V2X_Feedback_LowerTrustNextEval(t *testing.T) {
	db := mustCreateSchema(t) // clears settlement/operations/evidence tables
	if err := clearV2XTables(t, db); err != nil {
		t.Fatalf("clear v2x tables: %v", err)
	}

	op := opHex("v2xfeedback")
	entity := "entity-v2x-" + op[:8] // authoritative V2X subject (the malicious sender)

	// Seed the entity trust ACTIVE/80 (legit onboarded fixture). This is NOT the
	// forbidden manual degradation — the only writer that lowers it below runs below.
	if _, err := db.Exec(`INSERT INTO v2x_reputation
	   (entity_id, score, level, service_status, event_count, positive_count,
	    negative_count, consecutive_rejected, last_update, identity_status)
	   VALUES (?, 80.0, 'HIGH', 'ACTIVE', 0, 0, 0, 0, NOW(), 'ACTIVE')`, entity); err != nil {
		t.Fatalf("seed ACTIVE v2x_reputation: %v", err)
	}

	// Seed the V2X operation + ADVERSE evidence (spoofing / HIGH => settles
	// untrusted) + ANCHORED batch + ANCHOR_FINALIZED handoff (what the evidence
	// and anchor workers produce for a malicious legitimate sender).
	opID := op
	ev := "ev-v2x-" + op[:12]
	root := opHex("v2xmerkle")
	if _, err := db.Exec(`INSERT INTO operations (operation_id,business_type,subject_id,status) VALUES (?,?,?,?)`,
		opID, "V2X", entity, "ANCHORED"); err != nil {
		t.Fatalf("insert operation: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO evidence_events (evidence_id,event_type,risk_level,operation_id,batch_id,event_hash) VALUES (?,?,?,?,?,?)`,
		ev, "V2X_SPOOFING", "HIGH", opID, "batch-v2x", "hash"); err != nil {
		t.Fatalf("insert evidence: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO evidence_batches (batch_id, merkle_root, event_count, first_event_id, last_event_id, status, tx_hash, block_number, worker_id) VALUES (?, ?, 1, ?, ?, 'ANCHORED', '0xtx-v2x', 42, 'test-worker')`,
		"batch-v2x", root, ev, ev); err != nil {
		t.Fatalf("insert ANCHORED evidence_batches: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO settlement_outbox (operation_id,evidence_batch_id,evidence_root,tx_hash,block_number,status) VALUES (?,?,?,?,?,'PENDING')`,
		opID, "batch-v2x", root, "0xtx-v2x", 42); err != nil {
		t.Fatalf("insert handoff: %v", err)
	}

	// Build the worker with the PRODUCTION feedback wiring (real executor bound via
	// NewTransitionAdapter -> coordinator -> executor.LowerTrust).
	exec := transitionexec.New(db)
	feedback := authorityruntime.NewTransitionAdapter(exec)
	w := workerWithFeedback(t, db, &confirmedReader{root: root}, feedback)
	if err := w.Run(context.Background()); err != nil {
		t.Fatalf("worker Run: %v", err)
	}

	// --- WRITE SIDE 1: V2X_EVENT settlement_record row (domain=V2X, real anchor) ---
	var sType, state string
	if err := db.QueryRow(`SELECT settlement_type, state FROM settlement_record WHERE operation_id = ?`, opID).Scan(&sType, &state); err != nil {
		t.Fatalf("read V2X settlement_record: %v", err)
	}
	if sType != "V2X_EVENT" {
		t.Fatalf("settlement_type must be V2X_EVENT, got %q", sType)
	}
	if state != "SETTLED_UNTRUSTED" {
		t.Fatalf("adverse V2X evidence must settle untrusted, got %q", state)
	}
	// Real anchor: block>0 + tx present (settlement_record carries the verified anchor).
	var anchorBlock int64
	var tx string
	if err := db.QueryRow(`SELECT anchor_block_number, chain_tx_hash FROM settlement_record WHERE operation_id = ?`, opID).Scan(&anchorBlock, &tx); err != nil {
		t.Fatalf("read V2X settlement anchor: %v", err)
	}
	if anchorBlock <= 0 || tx == "" {
		t.Fatalf("V2X settlement must carry a real anchored tx/block (got block=%d tx=%q)", anchorBlock, tx)
	}

	// --- WRITE SIDE 2: trust degraded via the production transition (not manual SQL) ---
	var score float64
	var level, status string
	if err := db.QueryRow(`SELECT score, COALESCE(level,''), COALESCE(service_status,'') FROM v2x_reputation WHERE entity_id = ?`, entity).Scan(&score, &level, &status); err != nil {
		t.Fatalf("re-read v2x_reputation: %v", err)
	}
	if score >= 70 {
		t.Fatalf("LOWER_TRUST must drop the trust score below the ACTIVE(>=70) support band, got %v", score)
	}
	if status == "ACTIVE" {
		t.Fatalf("LOWER_TRUST must leave the ACTIVE support band (got status=%q)", status)
	}
	if status != "ACTIVE_WITH_MONITORING" {
		t.Fatalf("expected ACTIVE_WITH_MONITORING after LOWER_TRUST, got %q", status)
	}

	// --- WRITE SIDE 3: LOWER_TRUST transition_requirements row (up85 §48 Idempotency) ---
	var trCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM transition_requirements
		WHERE target_subject = ? AND target_domain IN ('V2X','V2X_EVENT') AND transition_type = 'LOWER_TRUST'`, entity).Scan(&trCount); err != nil {
		t.Fatalf("count transition_requirements: %v", err)
	}
	if trCount < 1 {
		t.Fatalf("must persist a LOWER_TRUST transition requirement keyed to the V2X entity, got %d", trCount)
	}

	// --- READ SIDE / NEXT EVAL: the lowered authoritative state reduces support ---
	// Before LOWER_TRUST the entity (ACTIVE/80) could be a support node; after it
	// (ACTIVE_WITH_MONITORING) it cannot — single source contributes zero weight.
	if !v2x.CanBeSupportNode("ACTIVE", 80.0) {
		t.Fatalf("precondition: ACTIVE/80 must be a support node")
	}
	if v2x.CanBeSupportNode(status, score) {
		t.Fatalf("after LOWER_TRUST the degraded entity must NOT be a support node (weight reduced)")
	}

	// Next evaluation over the production-lowered trust: a single, low-trust source
	// must stay CANDIDATE / MONITORING — never fabricated CONFIRMED -> ALLOW.
	pool := v2x.NewCandidatePool(v2x.DefaultCandidatePoolConfig())
	tp := v2x.NewTrustPolicy(pool)
	now := float64(time.Now().Unix())
	dec := tp.Evaluate(sourceID(entity), status, score, v2x.IdentityActive,
		"mh-next", "supporter-single", score, now)
	if dec.Decision == "ALLOW" {
		t.Fatalf("single low-trust source must NOT be allowed (fabricated CONFIRMED); got ALLOW")
	}
	if dec.Candidate != nil && dec.Candidate.Status == "CONFIRMED" {
		t.Fatalf("single low-trust source must NOT reach CONFIRMED; candidate would be CONFIRMED")
	}
	if dec.Decision != "CANDIDATE" {
		t.Fatalf("single low-trust source expected CANDIDATE/MONITORING, got %q (reason=%s)", dec.Decision, dec.ReasonCode)
	}

	// --- Idempotency: the settlement-driven LOWER_TRUST cannot double-degrade ---
	// Re-issuing the executor with the same (now-degraded) state is a no-op: score
	// stays put (LowerTrust guard: not ACTIVE and score<=target -> formed no-op).
	res, err := exec.LowerTrust(context.Background(), evidencev29.TrustLoweringPlan{
		AffectedDomain: "V2X", AffectedObjectID: entity, PolicyVersion: 1,
	})
	if err != nil {
		t.Fatalf("idempotent LowerTrust no-op must not error: %v", err)
	}
	if res.NewScore != score {
		t.Fatalf("re-delivered LOWER_TRUST must not lower the score again (got %v, prior %v)", res.NewScore, score)
	}
}

// sourceID mirrors the production convention where the V2X source entity id is
// used directly as the v2x_reputation.entity_id (worker evaluateTrustInTx).
func sourceID(entity string) string { return entity }

// clearV2XTables clears the V2X authoritative/service tables so the loop is
// reproducible.
func clearV2XTables(t *testing.T, db *sql.DB) error {
	t.Helper()
	for _, tb := range []string{"v2x_events", "v2x_reputation", "v2x_candidates", "v2x_candidate_observations", "trust_events", "transition_requirements"} {
		if !tableExists(db, tb) {
			continue
		}
		if _, err := db.Exec("DELETE FROM `" + tb + "`"); err != nil {
			return err
		}
	}
	return nil
}
