// auditchain.go — AegisTrust V2.9.2 P0-11: full responsibility-chain rebuild
// from a single operation_id. This is the read-side of the P0-11 card
// (t_19fe168680741, chain-dev): GET /operations/{operation_id} must return the
// complete chain AuthorizationDecision -> Execution -> Evidence -> Anchor ->
// Settlement -> Transition -> new state, ALL bound to one canonical
// operation_id (decision D1: one id through the whole chain, no deposition-<id>
// derivation). Every stage carries the same operation_id, which is the Envelope
// contract's structural proof that "authorize A, execute B, evidence on C" is
// impossible — there is no way for a stage to reference a different request.
//
// The resolved stages are read from the production tables the OTA worker
// (cloud-workers-go/internal/ota/e2e_opid.go) writes keyed by operation_id:
//
//	operations, evidence_events, evidence_anchors (via evidence ids),
//	settlement_record, state_transition_requirement, audit_reconstruction_bundle.
//
// A stage that is absent in the DB is reported as nil/empty, never fabricated
// (fail-closed): the caller can distinguish a genuinely-missing stage from an
// error.
package operationssvc

import (
	"context"
	"database/sql"
	"fmt"
)

// AuditChain is the P0-11 full responsibility chain resolved from one
// operation_id. OperationID is authoritative: every stage below it shares the
// same value, which is the Envelope-rule proof that the whole request is bound
// to exactly one id (no cross-request mixing of authorization/execution/evidence).
type AuditChain struct {
	OperationID     string                 `json:"operation_id"`
	OperationType   string                 `json:"operation_type"`
	SubjectID       string                 `json:"subject_id"`
	VehicleID       string                 `json:"vehicle_id,omitempty"`
	TargetScopeHash string                 `json:"target_scope_hash,omitempty"`
	Authorization   *ChainAuthStage        `json:"authorization,omitempty"`
	Execution       *ChainExecStage        `json:"execution,omitempty"`
	Evidence        []ChainEvidenceStage   `json:"evidence,omitempty"`
	Anchor          *ChainAnchorStage      `json:"anchor,omitempty"`
	Settlement      []ChainSettlementStage `json:"settlement,omitempty"`
	Transition      []ChainTransitionStage `json:"transition,omitempty"`
	NewState        *ChainNewState         `json:"new_state,omitempty"`
}

// ChainAuthStage is the AuthorizationDecision part of the chain. It carries the
// governed trust-authority references (binding, capability, policy, restriction,
// approval) that the executing subject was authorized with, plus the
// authorization object id and its signed payload digest.
type ChainAuthStage struct {
	OperationID              string `json:"operation_id"`
	AuthorizationObjectID    string `json:"authorization_object_id,omitempty"`
	AuthorizationPayloadHash string `json:"authorization_payload_hash,omitempty"`
	ApprovalRoot             string `json:"approval_root,omitempty"`
	RootControlEpoch         uint64 `json:"root_control_epoch"`
	KeriStateRefHash         string `json:"keri_state_ref_hash,omitempty"`
	GovernanceProjectionRoot string `json:"governance_projection_root,omitempty"`
	BindingID                string `json:"binding_id,omitempty"`
	BindingEpoch             uint64 `json:"binding_epoch"`
	CapabilityEpochID        string `json:"capability_epoch_id,omitempty"`
	PolicyEpoch              uint64 `json:"policy_epoch"`
	RestrictionRoot          string `json:"restriction_root,omitempty"`
}

// ChainExecStage is the Execution part: the pre/post state digests and the
// execution result the operation actually produced.
type ChainExecStage struct {
	OperationID      string `json:"operation_id"`
	OperationStateID string `json:"operation_state_id,omitempty"`
	PreStateHash     string `json:"pre_state_hash,omitempty"`
	ExecutionResult  string `json:"execution_result,omitempty"`
	PostStateHash    string `json:"post_state_hash,omitempty"`
}

// ChainEvidenceStage is one EvidenceEvent bound to the operation_id.
type ChainEvidenceStage struct {
	OperationID   string `json:"operation_id"`
	EvidenceID    string `json:"evidence_id"`
	EventType     string `json:"event_type,omitempty"`
	EventHash     string `json:"event_hash,omitempty"`
	PrevEventHash string `json:"prev_event_hash,omitempty"`
	GatewayID     string `json:"gateway_id,omitempty"`
	VehicleID     string `json:"vehicle_id,omitempty"`
	Status        string `json:"status,omitempty"`
	Payload       string `json:"payload_json,omitempty"`
}

// ChainAnchorStage is one AnchorReceipt (evidence anchored on the real chain).
type ChainAnchorStage struct {
	OperationID  string `json:"operation_id"`
	EvidenceID   string `json:"evidence_id,omitempty"`
	TxHash       string `json:"tx_hash,omitempty"`
	BlockNumber  uint64 `json:"block_number"`
	OnChainRoot  string `json:"on_chain_root,omitempty"`
	AnchorSource string `json:"anchor_source,omitempty"`
}

// ChainSettlementStage is the canonical settlement record for the operation.
type ChainSettlementStage struct {
	OperationID  string `json:"operation_id"`
	SettlementID string `json:"settlement_id"`
	State        string `json:"state,omitempty"`
	Result       string `json:"result,omitempty"`
	Decision     string `json:"decision,omitempty"`
	ReasonCode   string `json:"reason_code,omitempty"`
	EvidenceRoot string `json:"evidence_root,omitempty"`
	AnchorBlock  uint64 `json:"anchor_block_number"`
	ChainTxHash  string `json:"chain_tx_hash,omitempty"`
	CreatedAt    uint64 `json:"created_at"`
}

// ChainTransitionStage is the state-transition requirement driving the next
// Authorization (feedback loop).
type ChainTransitionStage struct {
	OperationID       string `json:"operation_id"`
	RequirementID     string `json:"requirement_id"`
	RequirementType   string `json:"requirement_type,omitempty"`
	Severity          uint64 `json:"severity"`
	RequiredAuthority string `json:"required_authority,omitempty"`
	EvidenceRoot      string `json:"evidence_root,omitempty"`
	Status            string `json:"status,omitempty"`
	AffectedDomainID  string `json:"affected_domain_id,omitempty"`
	AffectedObjectID  string `json:"affected_object_id,omitempty"`
}

// ChainNewState is the authoritative new-state digest the operation produced,
// i.e. what the NEXT Authorization will read (projected authoritative state).
type ChainNewState struct {
	OperationID     string `json:"operation_id"`
	PostStateHash   string `json:"post_state_hash,omitempty"`
	ExecutionResult string `json:"execution_result,omitempty"`
	OperationStatus string `json:"operation_status"`
}

// GetAuditChain resolves the full P0-11 responsibility chain for one
// operation_id. It never fabricates a stage: each stage is populated only from
// real DB rows. A missing op/bundle returns ErrNotFound only when the operation
// row itself is absent; otherwise a partially-resolved chain is returned with
// the stages that genuinely exist (a nil stage means the stage records were not
// produced for this operation — the caller reports that as a partial chain).
func (s *Service) GetAuditChain(ctx context.Context, db *sql.DB, operationID string) (*AuditChain, error) {
	if db == nil {
		return nil, fmt.Errorf("operationssvc: GetAuditChain: nil db (fail-closed)")
	}
	chain := &AuditChain{OperationID: operationID}

	// Resolve the audit_reconstruction_bundle (authorization + execution + end).
	b, err := s.loadBundle(ctx, db, operationID)
	if err != nil {
		return nil, err
	}
	if b != nil {
		chain.OperationType = b.OperationType
		chain.SubjectID = b.SubjectID
		chain.VehicleID = b.VehicleID
		chain.TargetScopeHash = b.TargetScopeHash
		chain.Authorization = &ChainAuthStage{
			OperationID:              operationID,
			RootControlEpoch:         b.RootControlEpoch,
			KeriStateRefHash:         b.KeriStateRefHash,
			GovernanceProjectionRoot: b.GovernanceProjectionRoot,
			BindingID:                b.BindingID,
			BindingEpoch:             b.BindingEpoch,
			CapabilityEpochID:        b.CapabilityEpochID,
			PolicyEpoch:              b.PolicyEpoch,
			RestrictionRoot:          b.RestrictionRoot,
			AuthorizationObjectID:    b.AuthorizationObjectID,
			AuthorizationPayloadHash: b.AuthorizationPayloadHash,
			ApprovalRoot:             b.ApprovalRoot,
		}
		chain.Execution = &ChainExecStage{
			OperationID:      operationID,
			OperationStateID: b.OperationStateID,
			PreStateHash:     b.PreStateHash,
			ExecutionResult:  b.ExecutionResult,
			PostStateHash:    b.PostStateHash,
		}
	}

	// Evidence stages bound to operation_id (evidence_events.operation_id).
	evs, err := s.loadEvidence(ctx, db, operationID)
	if err != nil {
		return nil, err
	}
	chain.Evidence = evs

	// Anchor receipt(s): resolve evidence_anchors for this operation's evidence ids.
	anchors, err := s.loadAnchors(ctx, db, operationID, evs)
	if err != nil {
		return nil, err
	}
	if len(anchors) > 0 {
		chain.Anchor = &anchors[0]
	}

	// Settlement stages.
	st, err := s.loadSettlements(ctx, db, operationID)
	if err != nil {
		return nil, err
	}
	chain.Settlement = st

	// Transition stages.
	tr, err := s.loadTransitions(ctx, db, operationID)
	if err != nil {
		return nil, err
	}
	chain.Transition = tr

	// New-state digest: authoritative post-state + terminal operation status.
	ns, err := s.loadNewState(ctx, db, operationID, b)
	if err != nil {
		return nil, err
	}
	chain.NewState = ns

	return chain, nil
}

type auditBundleRow struct {
	OperationType            string
	SubjectID                string
	VehicleID                string
	TargetScopeHash          string
	RootControlEpoch         uint64
	KeriStateRefHash         string
	GovernanceProjectionRoot string
	BindingID                string
	BindingEpoch             uint64
	CapabilityEpochID        string
	PolicyEpoch              uint64
	RestrictionRoot          string
	AuthorizationObjectID    string
	AuthorizationPayloadHash string
	ApprovalRoot             string
	OperationStateID         string
	PreStateHash             string
	ExecutionResult          string
	PostStateHash            string
}

func (s *Service) loadBundle(ctx context.Context, db *sql.DB, operationID string) (*auditBundleRow, error) {
	var r auditBundleRow
	err := db.QueryRowContext(ctx, `
		SELECT operation_type, subject_id, vehicle_id, target_scope_hash,
		       root_control_epoch, keri_state_ref_hash, governance_projection_root,
		       binding_id, binding_epoch, capability_epoch_id, policy_epoch, restriction_root,
		       authorization_object_id, authorization_payload_hash, approval_root,
		       operation_state_id, pre_state_hash, execution_result, post_state_hash
		FROM audit_reconstruction_bundle
		WHERE operation_id = ?
		ORDER BY created_at DESC
		LIMIT 1`, operationID).
		Scan(&r.OperationType, &r.SubjectID, &r.VehicleID, &r.TargetScopeHash,
			&r.RootControlEpoch, &r.KeriStateRefHash, &r.GovernanceProjectionRoot,
			&r.BindingID, &r.BindingEpoch, &r.CapabilityEpochID, &r.PolicyEpoch, &r.RestrictionRoot,
			&r.AuthorizationObjectID, &r.AuthorizationPayloadHash, &r.ApprovalRoot,
			&r.OperationStateID, &r.PreStateHash, &r.ExecutionResult, &r.PostStateHash)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("operationssvc: load audit bundle: %w", err)
	}
	return &r, nil
}

func (s *Service) loadEvidence(ctx context.Context, db *sql.DB, operationID string) ([]ChainEvidenceStage, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT evidence_id, COALESCE(event_type,''), COALESCE(event_hash,''), COALESCE(prev_event_hash,''),
		       COALESCE(gateway_id,''), COALESCE(vehicle_id,''), COALESCE(status,''), COALESCE(payload_json,'')
		FROM evidence_events
		WHERE operation_id = ?
		ORDER BY id ASC`, operationID)
	if err != nil {
		return nil, fmt.Errorf("operationssvc: load evidence: %w", err)
	}
	defer rows.Close()
	var out []ChainEvidenceStage
	for rows.Next() {
		var e ChainEvidenceStage
		if err := rows.Scan(&e.EvidenceID, &e.EventType, &e.EventHash, &e.PrevEventHash,
			&e.GatewayID, &e.VehicleID, &e.Status, &e.Payload); err != nil {
			return nil, err
		}
		e.OperationID = operationID
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Service) loadAnchors(ctx context.Context, db *sql.DB, operationID string, evs []ChainEvidenceStage) ([]ChainAnchorStage, error) {
	if len(evs) == 0 {
		return nil, nil
	}
	ids := make([]interface{}, 0, len(evs))
	for _, e := range evs {
		ids = append(ids, e.EvidenceID)
	}
	q := `
		SELECT a.evidence_id, a.tx_hash, a.block_number
		FROM evidence_anchors a
		WHERE a.evidence_id IN (` + placeholders(len(ids)) + `)
		ORDER BY a.id ASC`
	rows, err := db.QueryContext(ctx, q, ids...)
	if err != nil {
		return nil, fmt.Errorf("operationssvc: load anchors: %w", err)
	}
	defer rows.Close()
	var out []ChainAnchorStage
	for rows.Next() {
		var a ChainAnchorStage
		var evidenceID string
		// tx_hash is a nullable column (legacy/dirty rows may carry NULL before a
		// real anchor is recorded). A NULL must NOT 500 the read chain (FIX-V292-TOOLS-02:
		// converting NULL to string is unsupported). Tolerate NULL -> empty string,
		// and treat a NULL block as 0, so GET /operations rebuilds a partial chain
		// honestly (fail-closed: the stage is reported with an absent anchor, never a
		// fabricated one).
		var txHash sql.NullString
		var block sql.NullInt64
		if err := rows.Scan(&evidenceID, &txHash, &block); err != nil {
			return nil, err
		}
		a.OperationID = operationID
		a.EvidenceID = evidenceID
		a.TxHash = txHash.String
		if block.Valid {
			a.BlockNumber = uint64(block.Int64)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Service) loadSettlements(ctx context.Context, db *sql.DB, operationID string) ([]ChainSettlementStage, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT settlement_id, COALESCE(state,''), COALESCE(result,''), COALESCE(decision,''), COALESCE(reason_code,''),
		       COALESCE(evidence_root,''), anchor_block_number, COALESCE(chain_tx_hash,''), created_at
		FROM settlement_record
		WHERE operation_id = ?
		ORDER BY created_at ASC`, operationID)
	if err != nil {
		return nil, fmt.Errorf("operationssvc: load settlements: %w", err)
	}
	defer rows.Close()
	var out []ChainSettlementStage
	for rows.Next() {
		var st ChainSettlementStage
		var anchorBlock uint64
		if err := rows.Scan(&st.SettlementID, &st.State, &st.Result, &st.Decision, &st.ReasonCode,
			&st.EvidenceRoot, &anchorBlock, &st.ChainTxHash, &st.CreatedAt); err != nil {
			return nil, err
		}
		st.OperationID = operationID
		st.AnchorBlock = anchorBlock
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *Service) loadTransitions(ctx context.Context, db *sql.DB, operationID string) ([]ChainTransitionStage, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT requirement_id, COALESCE(requirement_type,''), severity, COALESCE(required_authority,''),
		       COALESCE(evidence_root,''), COALESCE(status,''), COALESCE(affected_domain_id,''), COALESCE(affected_object_id,'')
		FROM state_transition_requirement
		WHERE operation_id = ?
		ORDER BY created_at ASC`, operationID)
	if err != nil {
		return nil, fmt.Errorf("operationssvc: load transitions: %w", err)
	}
	defer rows.Close()
	var out []ChainTransitionStage
	for rows.Next() {
		var tr ChainTransitionStage
		if err := rows.Scan(&tr.RequirementID, &tr.RequirementType, &tr.Severity, &tr.RequiredAuthority,
			&tr.EvidenceRoot, &tr.Status, &tr.AffectedDomainID, &tr.AffectedObjectID); err != nil {
			return nil, err
		}
		tr.OperationID = operationID
		out = append(out, tr)
	}
	return out, rows.Err()
}

func (s *Service) loadNewState(ctx context.Context, db *sql.DB, operationID string, b *auditBundleRow) (*ChainNewState, error) {
	var status string
	err := db.QueryRowContext(ctx,
		`SELECT status FROM operations WHERE operation_id = ?`, operationID).Scan(&status)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("operationssvc: operation not found for new-state: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("operationssvc: load operation status: %w", err)
	}
	ns := &ChainNewState{
		OperationID:     operationID,
		OperationStatus: status,
	}
	if b != nil {
		ns.PostStateHash = b.PostStateHash
		ns.ExecutionResult = b.ExecutionResult
	}
	return ns, nil
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	out := "?"
	for i := 1; i < n; i++ {
		out += ",?"
	}
	return out
}
