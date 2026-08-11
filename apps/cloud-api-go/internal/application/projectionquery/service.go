// Package projectionquery implements the RM2-11 governance read-model query
// surface (API v2). It reads the subject-centric governance_subject_projection
// materialisation (up94) that the projection-worker folds from the canonical
// authoritative tables (control_states / key_state_checkpoints /
// eligibility_profiles / capability_heads / unified_trust_profiles /
// risk_snapshots / settlement_record / operations). It is a query projection
// ONLY — it never writes authority state.
package projectionquery

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrNotFound is returned when a governance subject / operation has no
// projection row yet (fail-closed: the caller distinguishes a genuinely-missing
// subject from an error).
var ErrNotFound = errors.New("projectionquery: no governance projection for subject")

// GovernanceSubject is the subject-centric governance panorama read from
// governance_subject_projection. The statuses/epochs are projected (derived)
// values — the true authority lives in the upstream canonical tables.
type GovernanceSubject struct {
	SubjectID        string  `json:"subject_id"`
	ControlStatus    string  `json:"control_status"`
	ControlSequence  int64   `json:"control_sequence"`
	ControlAID       string  `json:"control_aid,omitempty"`
	CheckpointStatus string  `json:"checkpoint_status"`
	CheckpointEpoch  int64   `json:"checkpoint_epoch"`
	IdentityStatus   string  `json:"identity_status"`
	IdentityKey      string  `json:"identity_key_status"`
	BindingStatus    string  `json:"binding_status"`
	BindingGateway   string  `json:"binding_gateway_id,omitempty"`
	BindingEpoch     int64   `json:"binding_epoch"`
	EligibilityStatus string `json:"eligibility_status"`
	EligibilityDomain string `json:"eligibility_domain,omitempty"`
	CapabilityOTA    int64   `json:"capability_ota_epoch"`
	CapabilityDK     int64   `json:"capability_dk_epoch"`
	CapabilityV2X    int64   `json:"capability_v2x_epoch"`
	CapabilityStatus string  `json:"capability_status"`
	TrustTier        string  `json:"trust_tier"`
	TrustVersion     int64   `json:"trust_version"`
	RiskLevel        string  `json:"risk_level"`
	RiskScore        float64 `json:"risk_score"`
	LatestSettlement string  `json:"latest_settlement_id,omitempty"`
	SettlementState  string  `json:"settlement_state"`
	UpdatedBlock     uint64  `json:"updated_block"`
	UpdatedTxHash    string  `json:"updated_tx_hash,omitempty"`
	DerivedAt        time.Time `json:"derived_at"`
}

// OperationRow is one row of the subject operation timeline.
type OperationRow struct {
	OperationID    string  `json:"operation_id"`
	SubjectID      string  `json:"subject_id"`
	BusinessType   string  `json:"business_type"`
	ActionType     string  `json:"action_type"`
	ActorID        string  `json:"actor_id,omitempty"`
	Status         string  `json:"status"`
	CreatedAt      string  `json:"created_at"`
	TerminalAt     *string `json:"terminal_at,omitempty"`
	AuthorizationID string `json:"authorization_id,omitempty"`
	EvidenceRoot   string  `json:"evidence_root,omitempty"`
	SettlementID   string  `json:"settlement_id,omitempty"`
}

// Service reads the governance read-model for API v2.
type Service struct {
	db *sql.DB
}

// NewService builds the projection-query service.
func NewService(db *sql.DB) *Service { return &Service{db: db} }

// Governance returns the projected subject-centric panorama for one subject.
func (s *Service) Governance(ctx context.Context, subjectID string) (*GovernanceSubject, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT subject_id, control_status, control_sequence, control_aid,
		       checkpoint_status, checkpoint_epoch,
		       identity_status, identity_key_status,
		       binding_status, binding_gateway_id, binding_epoch,
		       eligibility_status, eligibility_domain,
		       capability_ota_epoch, capability_dk_epoch, capability_v2x_epoch, capability_status,
		       trust_tier, trust_version,
		       risk_level, risk_score,
		       latest_settlement_id, settlement_state,
		       updated_block, updated_tx_hash, derived_at
		FROM governance_subject_projection WHERE subject_id = ?`, subjectID)
	var g GovernanceSubject
	var riskScore interface{}
	if err := row.Scan(
		&g.SubjectID, &g.ControlStatus, &g.ControlSequence, &g.ControlAID,
		&g.CheckpointStatus, &g.CheckpointEpoch,
		&g.IdentityStatus, &g.IdentityKey,
		&g.BindingStatus, &g.BindingGateway, &g.BindingEpoch,
		&g.EligibilityStatus, &g.EligibilityDomain,
		&g.CapabilityOTA, &g.CapabilityDK, &g.CapabilityV2X, &g.CapabilityStatus,
		&g.TrustTier, &g.TrustVersion,
		&g.RiskLevel, &riskScore,
		&g.LatestSettlement, &g.SettlementState,
		&g.UpdatedBlock, &g.UpdatedTxHash, &g.DerivedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, subjectID)
		}
		return nil, err
	}
	if riskScore != nil {
		if f, ok := riskScore.([]byte); ok {
			var v float64
			if _, err := fmt.Sscan(string(f), &v); err == nil {
				g.RiskScore = v
			}
		} else {
			_ = g
		}
	}
	return &g, nil
}

// Operations returns the projected operation timeline for a subject, newest first.
func (s *Service) Operations(ctx context.Context, subjectID string) ([]OperationRow, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT operation_id, subject_id, business_type, action_type, actor_id,
		       status, DATE_FORMAT(created_at,'%Y-%m-%dT%H:%i:%sZ'), terminal_at,
		       authorization_id, evidence_root, settlement_id
		FROM governance_subject_operations WHERE subject_id = ? ORDER BY created_at DESC`, subjectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OperationRow
	for rows.Next() {
		var o OperationRow
		var term sql.NullString
		if err := rows.Scan(&o.OperationID, &o.SubjectID, &o.BusinessType, &o.ActionType,
			&o.ActorID, &o.Status, &o.CreatedAt, &term,
			&o.AuthorizationID, &o.EvidenceRoot, &o.SettlementID); err != nil {
			return nil, err
		}
		if term.Valid {
			t := term.String
			o.TerminalAt = &t
		}
		out = append(out, o)
	}
	return out, rows.Err()
}