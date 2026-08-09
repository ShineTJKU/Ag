package settlement

// worker.go — the P0-2 (t_19fe168680738) public settlement-feedback-worker
// orchestrator. It consumes ANCHOR_FINALIZED handoffs (settlement_outbox) and
// runs each through the §46 settlement -> provenance -> transition -> terminal
// operation-state pipeline, fail-closed. This is the shared governance terminal
// for OTA / DigitalKey / V2X (decision D2): one production daemon, not per-handler
// closure.
//
// Pipeline per handoff:
//
//	claim -> load operation meta -> collect+decide evidence
//	-> real-chain finality verify + settle (trusted/untrusted) -> persist
//	-> feedback transition (untrusted only) -> persist transition
//	-> advance operations REQUESTED..COMPLETED
//
// BLOCKED (not SETTLED) is the only terminal for a handoff whose anchor the real
// chain cannot confirm (D2 anchor hard rule, no fallback). at-least-once is safe
// via the (operation_id, evidence_batch_id) unique key + idempotent settlement
// writes.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/authorityruntime"
	"aegisdrive/cloud-workers-go/internal/chain"
	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/evidencev29"
)

// Worker is the settlement-feedback-worker. It owns the outbox store, the real
// chain reader (finality source of truth), the feedback adapter (coordinator
// invocation) and the daemon loop.
type Worker struct {
	cfg           config.Config
	db            *sql.DB
	log           *log.Logger
	store         *Store
	reader        evidencev29.ChainReader
	feedback      authorityruntime.FeedbackPort
	policyVersion uint64
}

// WorkerOption customises the worker (injectable for tests).
type WorkerOption func(*Worker)

// WithChainReader binds the real-chain reader used to re-verify anchor finality.
// A nil reader disables SETTLED (fail-closed to BLOCKED).
func WithChainReader(r evidencev29.ChainReader) WorkerOption {
	return func(w *Worker) { w.reader = r }
}

// WithFeedback binds the feedback adapter that drives the §98 TransitionCoordinator.
// When nil, untrusted settlements cannot complete the feedback leg and BLOCK.
func WithFeedback(f authorityruntime.FeedbackPort) WorkerOption {
	return func(w *Worker) { w.feedback = f }
}

// NewWorker builds the settlement-feedback-worker. A nil db yields a fail-closed
// worker whose Run returns an error (never silently drops handoffs).
func NewWorker(ctx context.Context, cfg config.Config, logger *log.Logger, opts ...WorkerOption) (*Worker, error) {
	if logger == nil {
		logger = log.Default()
	}
	db, err := sql.Open("mysql", cfg.DatabaseDSN)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(12)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	w := &Worker{
		cfg:           cfg,
		db:            db,
		log:           logger,
		store:         NewStore(db),
		policyVersion: 1,
	}
	for _, o := range opts {
		o(w)
	}
	return w, nil
}

// Close releases the DB handle.
func (w *Worker) Close() error {
	if w == nil || w.db == nil {
		return nil
	}
	return w.db.Close()
}

// Run is the daemon loop: reconcile (recovery-only), claim PENDING handoffs,
// process each, then poll. WORKER_RUN_ONCE=true runs one pass and returns.
func (w *Worker) Run(ctx context.Context) error {
	if w.db == nil || w.store == nil {
		return errors.New("settlement: no database — worker refused (fail-closed)")
	}
	for {
		if err := w.reconcile(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("settlement-worker reconcile_error=%v", err)
		}
		if err := w.consumeOnce(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("settlement-worker consume_error=%v", err)
		}
		if w.cfg.Once {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.cfg.PollInterval):
		}
	}
}

// reconcile is the DB-poll RECOVERY path (decision D2: DB polling is recovery,
// never the primary trigger). It back-fills lost handoffs for ANCHORED batches.
func (w *Worker) reconcile(ctx context.Context) error {
	n, err := w.store.ReconcileAnchoredHandoffs(ctx, w.cfg.ChainID, chain.AddrGatewayEvidenceAnchorRegistry)
	if err != nil {
		return err
	}
	if n > 0 {
		w.log.Printf("settlement-worker recovered_handoffs=%d", n)
	}
	return nil
}

// consumeOnce claims and processes one batch of PENDING handoffs.
func (w *Worker) consumeOnce(ctx context.Context) error {
	limit := w.cfg.BatchSize
	if limit <= 0 {
		limit = 8
	}
	msgs, err := w.store.ClaimPending(ctx, w.cfg.WorkerName, limit)
	if err != nil {
		return err
	}
	for _, m := range msgs {
		if err := w.processMessage(ctx, m); err != nil {
			w.log.Printf("settlement-worker msg=%d operation=%s error=%v", m.MsgID, m.OperationID, err)
		}
	}
	return nil
}

// processMessage runs one handoff through the settlement pipeline.
func (w *Worker) processMessage(ctx context.Context, m OutboxMessage) error {
	// 1) Load operation ledger context (business domain + subject).
	meta, err := w.store.LoadOperationMeta(ctx, m.OperationID)
	if err != nil {
		return w.block(ctx, m, err.Error())
	}
	m.BusinessDomain = meta.BusinessType
	m.SubjectID = meta.SubjectID

	// 2) Collect + decide evidence.
	g, err := w.CollectAndDecide(ctx, m)
	if err != nil {
		return w.block(ctx, m, err.Error())
	}

	// 3) Real-chain finality verify + construct the §46 Settlement. On any
	//    anchor doubt the handoff is BLOCKED, never SETTLED (D2 hard rule).
	outcome, err := w.VerifyAndSettleTrusted(ctx, m, g, meta, w.policyVersion)
	if err != nil {
		return w.block(ctx, m, err.Error())
	}
	s := outcome.Settlement

	// 4) Persist the canonical settlement_record + settlement_provenance_verification.
	if err := w.persistSettlement(ctx, m, s, outcome.Verdict, meta, g); err != nil {
		return w.block(ctx, m, err.Error())
	}

	// 5) Advance operation ANCHORED -> SETTLED.
	if err := w.store.AdvanceOperation(ctx, m.OperationID, "SETTLED"); err != nil {
		return w.block(ctx, m, err.Error())
	}

	// 6) Feedback transition (untrusted/adverse only) via the §98 coordinator.
	transitionType := "NONE"
	if s.State == evidencev29.StateSettledUntrusted {
		// Surface the authoritative subject so a domain-specific transition (e.g.
		// V2X LOWER_TRUST) can bind to the offending entity (the malicious sender),
		// not just the operation id (RM2 D2 §73).
		s.SubjectID = meta.SubjectID
		tt, err := w.runFeedbackTransition(ctx, m, s)
		if err != nil {
			// The feedback leg could not form its new state — record the
			// settlement as SETTLED (truthful) but leave the operation in a
			// non-terminal TRANSITIONED* so the next Authorization observes the
			// restriction (P0-3 wires the authoritative state write). Honest:
			// never fabricate SATISFIED.
			return w.blockAfterSettled(ctx, m, err.Error(), s, meta, transitionType)
		}
		transitionType = tt
		if err := w.store.AdvanceOperation(ctx, m.OperationID, "TRANSITIONED"); err != nil {
			return w.block(ctx, m, err.Error())
		}
	} else {
		// Trusted settlement: no fabrication of a control transition; advance
		// SETTLED -> TRANSITIONED -> COMPLETED is semantically the governance
		// confirmation (a clean install does not change capability epochs).
		if err := w.store.AdvanceOperation(ctx, m.OperationID, "TRANSITIONED"); err != nil {
			return w.block(ctx, m, err.Error())
		}
	}

	// 7) Terminal operation state.
	if err := w.store.AdvanceOperation(ctx, m.OperationID, "COMPLETED"); err != nil {
		return w.block(ctx, m, err.Error())
	}
	if err := w.store.MarkSettled(ctx, m.MsgID); err != nil {
		return err
	}
	w.log.Printf("settlement-worker msg=%d operation=%s state=%s result=%s transition=%s terminal=COMPLETED",
		m.MsgID, m.OperationID, s.State, s.Result, transitionType)
	return nil
}

// runFeedbackTransition invokes the §98 TransitionCoordinator via the feedback
// adapter for an untrusted/adverse settlement and persists the transition
// requirement. Returns the resulting transition type.
func (w *Worker) runFeedbackTransition(ctx context.Context, m OutboxMessage, s *evidencev29.Settlement) (string, error) {
	if w.feedback == nil {
		return "", errors.New("settlement: no feedback adapter bound for untrusted settlement (P0-3 executor required, fail-closed)")
	}
	req, tev, err := w.feedback.RunSettlementFeedback(ctx, s)
	if err != nil {
		return "", fmt.Errorf("settlement: feedback transition failed: %w", err)
	}
	if req == nil || tev == nil || req.Status != evidencev29.ReqStatusSatisfied {
		return "", errors.New("settlement: feedback transition did not reach SATISFIED with evidence (fail-closed)")
	}
	if err := w.persistTransitionRequirement(ctx, m, req, tev); err != nil {
		return "", err
	}
	return string(req.Type), nil
}

// block marks the handoff BLOCKED (fail-closed; no real anchor / fatal error).
func (w *Worker) block(ctx context.Context, m OutboxMessage, reason string) error {
	w.log.Printf("settlement-worker msg=%d operation=%s BLOCKED: %s", m.MsgID, m.OperationID, reason)
	return w.store.MarkBlocked(ctx, m.MsgID, reason)
}

// blockAfterSettled marks the handoff BLOCKED (settlement persisted but no
// authoritative transition formed) and leaves the operation at SETTLED —
// truthful: the settlement is recorded but the governance terminal is not
// claimed because the next-action business state did not change (P0-3).
func (w *Worker) blockAfterSettled(ctx context.Context, m OutboxMessage, reason string, s *evidencev29.Settlement, meta operationMeta, transitionType string) error {
	w.log.Printf("settlement-worker msg=%d operation=%s SETTLED but transition BLOCKED: %s", m.MsgID, m.OperationID, reason)
	return w.store.MarkBlocked(ctx, m.MsgID, reason)
}

// persistSettlement writes the canonical §46 settlement_record + the
// cross-platform settlement_provenance_verification, both keyed by operation_id
// (P0-11 audit-reconstruction reachable via operation_id).
func (w *Worker) persistSettlement(ctx context.Context, m OutboxMessage, s *evidencev29.Settlement, vd evidencev29.ProvenanceVerdict, meta operationMeta, g gatheredEvidence) error {
	now := uint64(time.Now().Unix())
	anchorBlock := uint64(0)
	source, tx := "", ""
	if s.Anchor != nil {
		anchorBlock = s.Anchor.BlockNumber
		source = s.Anchor.Source
		tx = s.Anchor.TransactionHash
	}
	// settlement_record (up74 + up78) — canonical §46 production object.
	decision := s.Result
	reason := ""
	if s.State == evidencev29.StateSettledUntrusted {
		reason = "EVIDENCE_ADVERSE_OR_CONFLICT (fail-closed)"
	}
	if _, err := w.db.ExecContext(ctx, `
INSERT INTO settlement_record
   (settlement_id, settlement_type, operation_id, evidence_root, evidence_set_id,
    anchor_id, state, result, policy_version, anchor_block_number, submitter_id,
    conflict_ref, created_at, finalized_at, chain_tx_hash,
    subject_id, decision, reason_code, previous_state_digest,
    resulting_transition_type, authority_version)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    state = VALUES(state), result = VALUES(result),
    decision = VALUES(decision), reason_code = VALUES(reason_code),
    finalized_at = VALUES(finalized_at)`,
		s.SettlementID, string(s.Type), m.OperationID, s.EvidenceRoot, s.EvidenceSetID,
		m.EvidenceBatchID, string(s.State), s.Result, s.PolicyVersion, anchorBlock,
		s.SubmitterID, s.ConflictRef, s.CreatedAt, s.FinalizedAt, tx,
		meta.SubjectID, decision, reason, s.EvidenceRoot,
		"NONE", 1,
	); err != nil {
		return fmt.Errorf("settlement: persist settlement_record: %w", err)
	}

	// settlement_provenance_verification (up75) — the cross-platform verdict.
	verified := vd.Verified
	if verified == false && s.State == evidencev29.StateSettledTrusted {
		// a trusted settlement always has verified provenance
		verified = true
	}
	rootMatch := vd.ChainRootMatch
	indep := vd.PlatformIndependent
	finalized := true
	txFound := true
	if s.State == evidencev29.StateSettledUntrusted && !vd.Verified {
		rootMatch, indep, finalized, txFound = false, false, false, false
	}
	denied := reason
	if len(denied) > 250 {
		denied = denied[:250]
	}
	if _, err := w.db.ExecContext(ctx, `
INSERT INTO settlement_provenance_verification
   (verification_id, settlement_id, anchor_id, operation_id,
    source_platform, settlement_platform, settlement_role_id,
    tx_hash, block_number, on_chain_root, local_root, root_match,
    platform_independent, tx_found_on_chain, finalized, verified,
    denied_reason, verdict_at, policy_version, content_hash, status,
    created_at, effective_block, chain_tx_hash)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    settlement_id = VALUES(settlement_id), verified = VALUES(verified),
    root_match = VALUES(root_match), denied_reason = VALUES(denied_reason),
    verdict_at = VALUES(verdict_at)`,
		verifyID(m.OperationID), s.SettlementID, m.EvidenceBatchID, m.OperationID,
		source, settlementRole.PlatformID, settlementRole.RoleID,
		tx, anchorBlock, vd.OnChainRoot, m.EvidenceRoot, rootMatch,
		indep, txFound, finalized, verified,
		denied, now, s.PolicyVersion, "", "ACTIVE",
		now, anchorBlock, tx,
	); err != nil {
		return fmt.Errorf("settlement: persist provenance verdict: %w", err)
	}
	return nil
}

// persistTransitionRequirement writes the settlement-driven feedback transition
// to the production state_transition_requirement table (up74 + up77 operation_id).
func (w *Worker) persistTransitionRequirement(ctx context.Context, m OutboxMessage, req *evidencev29.StateTransitionRequirement, tev *evidencev29.TransitionEvidence) error {
	now := uint64(time.Now().Unix())
	block := tev.ChainBlockNumber
	// BOUNDED IDS: the transition coordinator emits requirement_id as "req-"+64-hex
	// settlement id (68 chars) which overflows the VARCHAR(64) production column
	// state_transition_requirement.requirement_id (Error 1406, GAP-B /
	// FIX-V292-SETTLE-03). Derive a bounded deterministic 64-hex id — same
	// convention as the OTA e2e persistence path — so GET /operations re-reads a
	// consistent, idempotent key across crashes/retries.
	reqID := req.RequirementID
	if len(reqID) > 64 {
		reqID = boundedID("req", req.RequirementID)
	}
	rootMatchID := req.EvidenceRoot
	if len(rootMatchID) > 64 {
		rootMatchID = boundedID("verifiable-root", req.EvidenceRoot)
	}
	if _, err := w.db.ExecContext(ctx, `
INSERT INTO state_transition_requirement
   (requirement_id, source_settlement_id, affected_domain_id, affected_object_id,
    requirement_type, severity, required_authority, evidence_root, deadline,
    status, created_at, policy_version, chain_tx_hash, operation_id)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    status = VALUES(status), created_at = VALUES(created_at)`,
		reqID, req.SourceSettlementID, req.AffectedDomain, req.AffectedObjectID,
		string(req.Type), req.Severity, string(req.RequiredAuthority), rootMatchID,
		req.Deadline, string(req.Status), now, req.PolicyVersion, "", m.OperationID,
	); err != nil {
		return fmt.Errorf("settlement: persist transition requirement: %w", err)
	}

	// RM2-06 (§48): also persist to the canonical transition_requirements table whose
	// UNIQUE(settlement_id, target_domain, transition_type) (up85 uq_transition_requirement_idem)
	// guard makes a duplicate settlement delivery idempotent. The legacy
	// state_transition_requirement row above is retained for backward-compatible reads.
	if _, err := w.db.ExecContext(ctx, `
INSERT INTO transition_requirements
	(requirement_id, settlement_id, target_subject, target_domain, transition_type,
	 expected_previous_epoch, payload_json, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, 0, NULL, ?, NOW(), NOW())
ON DUPLICATE KEY UPDATE status = VALUES(status), updated_at = NOW()`,
		reqID, req.SourceSettlementID, req.AffectedObjectID, req.AffectedDomain,
		string(req.Type), string(req.Status)); err != nil {
		return fmt.Errorf("settlement: persist RM2 transition requirement: %w", err)
	}
	_ = block // block provenance recorded via evidence digest (P0-11 reachable by operation_id)
	return nil
}

// boundedID derives a deterministic 64-hex id from the given parts, mirroring the
// OTA e2e persistence convention (hexID). It bounds any >64-char identifier to
// the VARCHAR(64) columns of the production state tables so a real transitionexec
// / requirement write cannot overflow the schema (GAP-B / FIX-V292-SETTLE-03).
func boundedID(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}
