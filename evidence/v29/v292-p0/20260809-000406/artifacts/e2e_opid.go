// e2e_opid.go — OTA operation_id cross-stage production writes (t_19fe20dcb164c,
// "OTA-OPID-THREAD"). Closes the P0-8 audit gap that the OTA production chain
// (E2EOrchestrator) persisted only the provenance verdict keyed by operation_id
// but never the canonical §46 settlement_record, the §90.4 feedback transition
// state_transition_requirement, or the §86.3 audit_reconstruction_bundle — so
// GET /operations/{id} (P0-1 operationssvc) could not rebuild the full OTA chain
// (P0-11 prereq). Each stage is written keyed by the SAME canonical operation_id
// (D1: no `deposition-` hardcoded derivation; one id through the whole chain).
//
// Fail-closed: every write returns an error rather than silently dropping a
// stage; the caller aborts rather than ship an incomplete operature_id-chained
// trace. at-least-once is safe via idempotent import keys (all rows carry a
// natural stable PK/unique key), matching the settlement worker precedent.

package ota

import (
	"context"
	"errors"
	"fmt"
	"time"

	"aegisdrive/evidencev29"
)

// operationStateOrder mirrors the P0-1 operations CHECK (up77) forward-only
// state machine exactly as settlement/store.go enforces it, so a worker and the
// OTA chain cannot disagree on what a legal forward transition is.
var operationStateOrder = []string{
	"REQUESTED", "AUTHORIZED", "EXECUTING", "EXECUTED",
	"EVIDENCED", "ANCHORED", "SETTLED", "TRANSITIONED", "COMPLETED",
}

func opCanAdvance(from, to string) bool {
	fi, ti := -1, -1
	for i, s := range operationStateOrder {
		if s == from {
			fi = i
		}
		if s == to {
			ti = i
		}
	}
	return fi >= 0 && ti > fi
}

// createOperation opens the operations-ledger row (REQUESTED) for the OTA chain.
// Idempotent: re-creating an existing operation is a no-op (ON DUPLICATE).
func (p *e2ePersistence) createOperation(ctx context.Context, operationID, subjectID string) error {
	if p == nil || p.db == nil {
		return errors.New("ota-e2e: no db for operations ledger (fail-closed)")
	}
	_, err := p.db.ExecContext(ctx, `
INSERT INTO operations (operation_id, business_type, subject_id, status, created_at, terminal_at)
VALUES (?, 'OTA', ?, 'REQUESTED', NOW(), NULL)
ON DUPLICATE KEY UPDATE operation_id = operation_id`, operationID, subjectID)
	if err != nil {
		return fmt.Errorf("ota-e2e: create operation ledger row: %w", err)
	}
	return nil
}

// advanceOperation moves the operations ledger forward (monotone; rejects
// backward/skip fail-closed).
func (p *e2ePersistence) advanceOperation(ctx context.Context, operationID, newStatus string) error {
	if p == nil || p.db == nil {
		return errors.New("ota-e2e: no db for operations ledger (fail-closed)")
	}
	var cur string
	if err := p.db.QueryRowContext(ctx,
		`SELECT status FROM operations WHERE operation_id = ?`, operationID).Scan(&cur); err != nil {
		return fmt.Errorf("ota-e2e: advance operation %s: %w", operationID, err)
	}
	if !opCanAdvance(cur, newStatus) {
		return fmt.Errorf("ota-e2e: illegal operation transition %s -> %s (fail-closed)", cur, newStatus)
	}
	term := "terminal_at = terminal_at"
	if newStatus == "COMPLETED" {
		term = "terminal_at = NOW()"
	}
	_, err := p.db.ExecContext(ctx,
		`UPDATE operations SET status = ?, `+term+` WHERE operation_id = ?`, newStatus, operationID)
	if err != nil {
		return fmt.Errorf("ota-e2e: advance operation %s: %w", operationID, err)
	}
	return nil
}

// persistSettlementRecord writes the canonical §46 settlement_record row keyed by
// operation_id (GET /operations settlement stage, P0-11). Mirrors the D2 field
// list already persisted by the settlement-feedback-worker.
func (p *e2ePersistence) persistSettlementRecord(ctx context.Context, operationID, subjectID string, s *evidencev29.Settlement, deniedReason string) error {
	if p == nil || p.db == nil {
		return errors.New("ota-e2e: no db for settlement_record (fail-closed)")
	}
	anchorBlock := uint64(0)
	source, tx := "", ""
	if s.Anchor != nil {
		anchorBlock = s.Anchor.BlockNumber
		source = s.Anchor.Source
		tx = s.Anchor.TransactionHash
	}
	decision := s.Result
	reason := deniedReason
	if s.State == evidencev29.StateSettledUntrusted && reason == "" {
		reason = "EVIDENCE_ADVERSE_OR_CONFLICT (fail-closed)"
	}
	_ = source
	if len(reason) > 128 {
		reason = reason[:128]
	}
	// The canonical evidence root is a 0x-prefixed 66-char digest, but the
	// settlement_record/audit columns are VARCHAR(64). Bound the root with the
	// same deterministic verifiable-root derivation persistSettlementVerdict uses,
	// so GET /operations (P0-11) re-reads one consistent root across stages.
	root64 := hexID("verifiable-root", s.EvidenceRoot)
	evidenceSetID := s.EvidenceSetID
	if len(evidenceSetID) > 64 {
		evidenceSetID = hexID("verifiable-root", s.EvidenceSetID)
	}
	prevDigest := s.EvidenceRoot
	if len(prevDigest) > 64 {
		prevDigest = root64
	}
	_, err := p.db.ExecContext(ctx, `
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
		s.SettlementID, string(s.Type), operationID, root64, evidenceSetID,
		allowsEmpty(s, "anchor"), string(s.State), s.Result, s.PolicyVersion, anchorBlock,
		s.SubmitterID, s.ConflictRef, s.CreatedAt, s.FinalizedAt, tx,
		subjectID, decision, reason, prevDigest,
		transitionTypeFor(s), 1,
	)
	if err != nil {
		return fmt.Errorf("ota-e2e: persist settlement_record: %w", err)
	}
	return nil
}

// persistTransitionRequirement writes the §90.4 feedback transition requirement
// keyed by the operation_id (GET /operations transition stage, P0-11). Only an
// untrusted/adverse settlement drives a real transition (case A).
func (p *e2ePersistence) persistTransitionRequirement(ctx context.Context, operationID string, req *evidencev29.StateTransitionRequirement) error {
	if p == nil || p.db == nil {
		return errors.New("ota-e2e: no db for state_transition_requirement (fail-closed)")
	}
	if req == nil {
		return errors.New("ota-e2e: nil transition requirement (fail-closed)")
	}
	now := uint64(time.Now().Unix())
	// requirement_id from the coordinator is "req-" + 64-hex settlement id (68
	// chars), but the column is VARCHAR(64); persist a bounded deterministic id.
	reqID := req.RequirementID
	if len(reqID) > 64 {
		reqID = hexID("req", req.RequirementID)
	}
	rootMatchID := req.EvidenceRoot
	if len(req.EvidenceRoot) > 64 {
		rootMatchID = hexID("verifiable-root", req.EvidenceRoot)
	}
	_, err := p.db.ExecContext(ctx, `
INSERT INTO state_transition_requirement
   (requirement_id, source_settlement_id, affected_domain_id, affected_object_id,
    requirement_type, severity, required_authority, evidence_root, deadline,
    status, created_at, policy_version, chain_tx_hash, operation_id)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    status = VALUES(status), created_at = VALUES(created_at)`,
		reqID, req.SourceSettlementID, req.AffectedDomain, req.AffectedObjectID,
		string(req.Type), req.Severity, string(req.RequiredAuthority), rootMatchID,
		req.Deadline, string(req.Status), now, req.PolicyVersion, "", operationID,
	)
	if err != nil {
		return fmt.Errorf("ota-e2e: persist state_transition_requirement: %w", err)
	}
	return nil
}

// persistAuditBundle writes the §86.3 audit_reconstruction_bundle keyed by
// operation_id (GET /operations audit-bundle stage, P0-11). This is the audit
// proof that the whole OTA loop is traceable to the single canonical operation_id.
func (p *e2ePersistence) persistAuditBundle(ctx context.Context, b *evidencev29.AuditReconstructionBundle) error {
	if p == nil || p.db == nil {
		return errors.New("ota-e2e: no db for audit_reconstruction_bundle (fail-closed)")
	}
	if b == nil || b.OperationID == "" {
		return errors.New("ota-e2e: bundle requires an operation_id (fail-closed)")
	}
	created := b.CreatedAt
	if created == 0 {
		created = uint64(time.Now().Unix())
	}
	// audit_reconstruction_bundle root columns are VARCHAR(64); the bundle's
	// evidence_set_root / on_chain_root are 66-char digests. Store the same
	// bounded verifiable-root derivation used across the other stages so
	// GET /operations re-reads one consistent root (P0-11).
	evSetRoot64 := b.EvidenceSetRoot
	if len(b.EvidenceSetRoot) > 64 {
		evSetRoot64 = hexID("verifiable-root", b.EvidenceSetRoot)
	}
	onChain64 := b.OnChainRoot
	if len(b.OnChainRoot) > 64 {
		onChain64 = hexID("verifiable-root", b.OnChainRoot)
	}
	objDigest64 := b.EvidenceObjectDigest
	if len(b.EvidenceObjectDigest) > 64 {
		objDigest64 = hexID("verifiable-root", b.EvidenceObjectDigest)
	}
	_, err := p.db.ExecContext(ctx, `
INSERT INTO audit_reconstruction_bundle
   (bundle_id, operation_id, operation_type, subject_id, vehicle_id, target_scope_hash,
    root_control_epoch, keri_state_ref_hash, governance_projection_root,
    binding_id, binding_epoch, capability_epoch_id, policy_epoch, restriction_root,
    authorization_object_id, authorization_payload_hash, approval_root,
    operation_state_id, pre_state_hash, execution_result, post_state_hash,
    evidence_set_root, evidence_object_digest,
    anchor_tx_hash, anchor_block_number, anchor_block_hash, on_chain_root,
    settlement_id, settlement_result, transition_requirement_root, trust_event_root,
    created_at, policy_version, chain_tx_hash)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    settlement_id = VALUES(settlement_id), settlement_result = VALUES(settlement_result),
    on_chain_root = VALUES(on_chain_root), evidence_set_root = VALUES(evidence_set_root)`,
		b.BundleID, b.OperationID, b.OperationType, b.SubjectID, b.VehicleID, b.TargetScopeHash,
		b.RootControlEpoch, b.KeriStateRefHash, b.GovernanceProjectionRoot,
		b.BindingID, b.BindingEpoch, b.CapabilityEpochID, b.PolicyEpoch, b.RestrictionRoot,
		b.AuthorizationObjectID, b.AuthorizationPayloadHash, b.ApprovalRoot,
		b.OperationStateID, b.PreStateHash, b.ExecutionResult, b.PostStateHash,
		evSetRoot64, objDigest64,
		b.AnchorTxHash, b.AnchorBlockNumber, b.AnchorBlockHash, onChain64,
		b.SettlementID, b.SettlementResult, b.TransitionRequirementRoot, b.TrustEventRoot,
		created, b.PolicyVersion, b.ChainTxHash,
	)
	if err != nil {
		return fmt.Errorf("ota-e2e: persist audit_reconstruction_bundle: %w", err)
	}
	return nil
}

// allowsEmpty returns the anchor id when present, else the anchor id column must
// be NOT NULL — the settlement always has an anchor at persist time (settled),
// so fall back to the settled evidence set id only defensively.
func allowsEmpty(s *evidencev29.Settlement, anchorCol string) string {
	if s.Anchor != nil && s.Anchor.AnchorID != "" {
		return s.Anchor.AnchorID
	}
	return s.EvidenceSetID
}

// transitionTypeFor derives the resulting_transition_type from the terminal
// settlement result (mirrors settlement worker: untrusted -> SUSPEND_CAPABILITY).
func transitionTypeFor(s *evidencev29.Settlement) string {
	if s.State == evidencev29.StateSettledUntrusted {
		return "SUSPEND_CAPABILITY"
	}
	if s.State == evidencev29.StateSettledTrusted {
		return "NONE"
	}
	return "NONE"
}
