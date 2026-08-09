package authorityruntime

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"aegisdrive/cloud-api-go/internal/authorization"
)

// MySQLDecisionStore persists the EffectiveAuthoritySnapshot + the
// TypedAuthorizationDecision into authority_snapshots / authorization_decisions
// in one DB transaction (RM2-D2 §34 step 10-11), then threads the generated
// ids back to the caller so the operation row can point at them. It depends on
// migration up83 (RM2-04). Fail-closed: every write is transactional; a write
// error surfaces to the runtime which resolves to BLOCKED.
type MySQLDecisionStore struct {
	DB *sql.DB
}

func (s *MySQLDecisionStore) Persist(ctx context.Context, snapshot *AuthoritySnapshot, decision *authorization.TypedAuthorizationDecision) (string, string, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", "", fmt.Errorf("decision store: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	snapshotID := decision.OperationID + ":snap:" + fmt.Sprint(time.Now().UnixNano())
	decisionID := decision.OperationID + ":dec:" + fmt.Sprint(time.Now().UnixNano())

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO authority_snapshots
			(snapshot_id, operation_id, control_digest, identity_digest, binding_root,
			 eligibility_digest, capability_digest, trust_digest, risk_digest,
			 policy_version, decision, reason_root, snapshot_digest, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,NOW())`,
		snapshotID, snapshot.OperationID, snapshot.ControlDigest, snapshot.IdentityDigest,
		snapshot.BindingRoot, snapshot.EligibilityDigest, snapshot.CapabilityDigest,
		snapshot.TrustDigest, snapshot.RiskDigest, snapshot.PolicyVersion,
		snapshot.Decision, snapshot.ReasonRoot, snapshot.SnapshotDigest,
	); err != nil {
		return "", "", fmt.Errorf("decision store: insert snapshot: %w", err)
	}

	reasonJSON, err := json.Marshal(decision.ReasonCodes)
	if err != nil {
		return "", "", fmt.Errorf("decision store: marshal reasons: %w", err)
	}
	restrictJSON, err := json.Marshal(decision.Restrictions)
	if err != nil {
		return "", "", fmt.Errorf("decision store: marshal restrictions: %w", err)
	}
	refs, err := json.Marshal(map[string]any{
		"control_state_ref": decision.ControlStateRef,
		"identity_ref":      decision.IdentityRef,
		"binding_refs":      decision.BindingRefs,
		"eligibility_ref":   decision.EligibilityRef,
		"capability_ref":    decision.CapabilityRef,
		"trust_ref":         decision.TrustRef,
		"risk_ref":          decision.RiskRef,
	})
	if err != nil {
		return "", "", fmt.Errorf("decision store: marshal refs: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO authorization_decisions
			(decision_id, operation_id, action_type, decision, reason_codes_json,
			 restrictions_json, refs_json, authority_snapshot_digest, policy_version, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,NOW())`,
		decisionID, decision.OperationID, string(decision.ActionType), string(decision.Decision),
		string(reasonJSON), string(restrictJSON), string(refs),
		decision.AuthoritySnapshotDigest, decision.PolicyVersion,
	); err != nil {
		return "", "", fmt.Errorf("decision store: insert decision: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", "", fmt.Errorf("decision store: commit: %w", err)
	}
	return snapshotID, decisionID, nil
}
