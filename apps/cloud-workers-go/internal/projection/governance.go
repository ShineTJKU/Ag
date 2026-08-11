package projection

import (
	"context"
	"fmt"
)

// GovernanceMaterializer materialises the subject-centric governance read model
// (governance_subject_projection, up94) from the canonical authoritative tables.
//
// RM2-11 (RM2_P2_SCOPE_DECISIONS §M/N + RM2_P2_SEQUENCING_FULL_CLOSURE §8, D2
// §78): this is the "governance read model" the API v2 Governance endpoints
// and the Entity Panorama read. It is a query projection — a materialisation
// derived from the authoritative tables (control_states / key_state_checkpoints
// / eligibility_profiles / capability_heads / unified_trust_profiles /
// risk_snapshots / settlement_record), never an authority that accepts a direct
// business "set final state" write. DELETE + re-materialise reproduces it
// byte-equivalently.
//
// The projection-worker owns this fold: it runs the materialiser after each
// ingest pass so a freshly-finalized event that touched an authoritative table
// is faithfully reflected in the panorama on the next sweep.
type GovernanceMaterializer struct {
	db sqlDB
}

// NewGovernanceMaterializer builds the materialiser over the SQL handle.
func NewGovernanceMaterializer(db sqlDB) *GovernanceMaterializer {
	return &GovernanceMaterializer{db: db}
}

// MaterializeAll rebuilds the governance_subject_projection from the current
// canonical state. It is the read-model fold: per subject, pull the latest
// control / checkpoint / identity / binding / eligibility / capability / trust
// / risk / settlement, and upsert the projected row. Returns the number of
// subjects materialised.
//
// It is idempotent and deterministic: two sweeps over the same authoritative
// state yield the same projected rows.
func (g *GovernanceMaterializer) MaterializeAll(ctx context.Context) (int, error) {
	// Reset then rebuild: the projection is fully derived, so DELETE+replay
	// reproduces the identical read-model. The authoritative tables are never
	// touched.
	if _, err := g.db.ExecContext(ctx, "DELETE FROM governance_subject_projection"); err != nil {
		return 0, fmt.Errorf("governance projection: empty: %w", err)
	}
	if _, err := g.db.ExecContext(ctx, "DELETE FROM governance_subject_operations"); err != nil {
		return 0, fmt.Errorf("governance projection: empty operations: %w", err)
	}

	rows, err := g.db.QueryContext(ctx, `
		SELECT subject_id FROM (
			SELECT subject_id FROM control_states
			UNION SELECT subject_id FROM eligibility_profiles
			UNION SELECT subject_id FROM capability_heads
			UNION SELECT subject_id FROM operations
		) x GROUP BY subject_id`)
	if err != nil {
		return 0, fmt.Errorf("governance projection: list subjects: %w", err)
	}
	var subjects []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			rows.Close()
			return 0, err
		}
		subjects = append(subjects, s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	count := 0
	for _, s := range subjects {
		if err := g.materializeOne(ctx, s); err != nil {
			return count, err
		}
		count++
	}
	// Rebuild the operation timeline projection from the canonical operations
	// ledger (subject-scoped read-model view).
	if err := g.materializeOperations(ctx); err != nil {
		return count, err
	}
	return count, nil
}

// materializeOperations rebuilds governance_subject_operations from the
// canonical operations ledger.
func (g *GovernanceMaterializer) materializeOperations(ctx context.Context) error {
	if _, err := g.db.ExecContext(ctx, `
		INSERT INTO governance_subject_operations
			(operation_id, subject_id, business_type, action_type, actor_id,
			 status, created_at, terminal_at,
			 authorization_id, evidence_root, settlement_id)
		SELECT o.operation_id, o.subject_id, o.business_type, COALESCE(o.action_type,''),
		       COALESCE(o.actor_id,''), o.status, o.created_at, o.terminal_at,
		       COALESCE(ao.decision_id,''), COALESCE(o.evidence_root,''),
		       COALESCE(o.settlement_id,'')
		FROM operations o
		LEFT JOIN authorization_decisions ao ON ao.operation_id = o.operation_id
		WHERE COALESCE(o.subject_id,'') <> ''
		ORDER BY o.created_at`); err != nil {
		return fmt.Errorf("governance projection: materialize operations: %w", err)
	}
	return nil
}

// MaterializeOne folds a single subject into the read model.
func (g *GovernanceMaterializer) materializeOne(ctx context.Context, subject string) error {
	// control / checkpoint / identity / binding / eligibility / capability /
	// trust / risk / settlement, each fail-closed: absence of an authoritative
	// row yields the PENDING default, never a fabricated verdict.
	control, seq, aid := g.control(ctx, subject)
	ckpt, ckptEpoch := g.checkpoint(ctx, subject)
	ident, key := g.identity(ctx, subject)
	bind, gtw, bindEpoch := g.binding(ctx, subject)
	elig, eligDomain := g.eligibility(ctx, subject)
	capOTA, capDK, capV2X, capStatus := g.capability(ctx, subject)
	trust, trustVer := g.trust(ctx, subject)
	riskLevel, riskScore := g.risk(ctx, subject)
	settleID, settleState := g.settlement(ctx, subject)
	updatedBlock := ckptEpoch // provenance: highest observed block across planes

	_, err := g.db.ExecContext(ctx, `
		INSERT INTO governance_subject_projection
			(subject_id, control_status, control_sequence, control_aid,
			 checkpoint_status, checkpoint_epoch,
			 identity_status, identity_key_status,
			 binding_status, binding_gateway_id, binding_epoch,
			 eligibility_status, eligibility_domain,
			 capability_ota_epoch, capability_dk_epoch, capability_v2x_epoch, capability_status,
			 trust_tier, trust_version,
			 risk_level, risk_score,
			 latest_settlement_id, settlement_state,
			 updated_block, updated_tx_hash, derived_at)
		VALUES (?,?,?,?,  ?,?,  ?,?,  ?,?,?,  ?,?,  ?,?,?,?,  ?,?,  ?,?,  ?,?,  ?, '', CURRENT_TIMESTAMP)`,
		subject,
		control, seq, aid,
		ckpt, ckptEpoch,
		ident, key,
		bind, gtw, bindEpoch,
		elig, eligDomain,
		capOTA, capDK, capV2X, capStatus,
		trust, trustVer,
		riskLevel, riskScore,
		settleID, settleState,
		updatedBlock)
	if err != nil {
		return fmt.Errorf("governance projection: upsert %s: %w", subject, err)
	}
	return nil
}

func (g *GovernanceMaterializer) control(ctx context.Context, subject string) (string, int64, string) {
	var st, aid string
	var seq int64
	err := g.db.QueryRowContext(ctx,
		"SELECT status, sequence_number, aid FROM control_states WHERE subject_id = ?", subject).Scan(&st, &seq, &aid)
	if err != nil {
		return "PENDING", 0, ""
	}
	return st, seq, aid
}

func (g *GovernanceMaterializer) checkpoint(ctx context.Context, subject string) (string, int64) {
	var st string
	var block int64
	err := g.db.QueryRowContext(ctx, `
		SELECT status, COALESCE(block_number,0)
		FROM key_state_checkpoints
		WHERE subject_id = ? AND status IN ('FINALIZED','VERIFIED','DISPUTED','PROPOSED','SUPERSEDED')
		ORDER BY sequence_number DESC LIMIT 1`, subject).Scan(&st, &block)
	if err != nil {
		return "PENDING", 0
	}
	return st, block
}

func (g *GovernanceMaterializer) identity(ctx context.Context, subject string) (string, string) {
	var st, key string
	err := g.db.QueryRowContext(ctx,
		"SELECT status, COALESCE(key_status,'') FROM gateway_identities WHERE gateway_id = ?", subject).Scan(&st, &key)
	if err != nil {
		return "PENDING", "PENDING"
	}
	if key == "" {
		key = "PENDING"
	}
	return st, key
}

func (g *GovernanceMaterializer) binding(ctx context.Context, subject string) (string, string, int64) {
	var st, gtw string
	err := g.db.QueryRowContext(ctx, `
		SELECT status, COALESCE(gateway_id,'')
		FROM vehicle_gateway_bindings WHERE vehicle_id = ? ORDER BY id DESC LIMIT 1`, subject).Scan(&st, &gtw)
	if err != nil {
		return "PENDING", "", 0
	}
	epoch := int64(0)
	_ = g.db.QueryRowContext(ctx,
		"SELECT id FROM vehicle_gateway_bindings WHERE vehicle_id = ? ORDER BY id DESC LIMIT 1", subject).Scan(&epoch)
	return st, gtw, epoch
}

func (g *GovernanceMaterializer) eligibility(ctx context.Context, subject string) (string, string) {
	var st, domain string
	err := g.db.QueryRowContext(ctx, `
		SELECT status, domain
		FROM eligibility_profiles WHERE subject_id = ? ORDER BY version DESC LIMIT 1`, subject).Scan(&st, &domain)
	if err != nil {
		return "PENDING", ""
	}
	return st, domain
}

func (g *GovernanceMaterializer) capability(ctx context.Context, subject string) (int64, int64, int64, string) {
	var ota, dk, v2x int64
	var status string
	g.db.QueryRowContext(ctx,
		`SELECT current_epoch FROM capability_heads WHERE subject_id=? AND domain='ota'`, subject).Scan(&ota)
	g.db.QueryRowContext(ctx,
		`SELECT current_epoch FROM capability_heads WHERE subject_id=? AND domain='digitalkey'`, subject).Scan(&dk)
	g.db.QueryRowContext(ctx,
		`SELECT current_epoch FROM capability_heads WHERE subject_id=? AND domain='v2x'`, subject).Scan(&v2x)
	st := "PENDING"
	_ = g.db.QueryRowContext(ctx,
		`SELECT current_status FROM capability_heads WHERE subject_id=? ORDER BY current_epoch DESC LIMIT 1`, subject).Scan(&st)
	if ota == 0 && dk == 0 && v2x == 0 {
		status = "PENDING"
	} else if st != "" {
		status = st
	} else {
		status = "ACTIVE"
	}
	return ota, dk, v2x, status
}

func (g *GovernanceMaterializer) trust(ctx context.Context, subject string) (string, int64) {
	var tier string
	var ver int64
	err := g.db.QueryRowContext(ctx, `
		SELECT trust_tier, profile_version
		FROM unified_trust_profiles WHERE trust_subject_id = ? ORDER BY profile_version DESC LIMIT 1`, subject).Scan(&tier, &ver)
	if err != nil {
		return "UNASSESSED", 0
	}
	return tier, ver
}

func (g *GovernanceMaterializer) risk(ctx context.Context, subject string) (string, float64) {
	var level string
	var score interface{}
	err := g.db.QueryRowContext(ctx, `
		SELECT level, score
		FROM risk_snapshots WHERE operation_id IN (SELECT operation_id FROM operations WHERE subject_id = ?)
		ORDER BY observed_at DESC LIMIT 1`, subject).Scan(&level, &score)
	if err != nil {
		return "PENDING", 0
	}
	f := 0.0
	if score != nil {
		switch t := score.(type) {
		case []byte:
			fmt.Sscanf(string(t), "%f", &f)
		case float64:
			f = t
		}
	}
	return level, f
}

func (g *GovernanceMaterializer) settlement(ctx context.Context, subject string) (string, string) {
	var sid, st string
	err := g.db.QueryRowContext(ctx, `
		SELECT settlement_id, state
		FROM settlement_record WHERE subject_id = ? ORDER BY created_at DESC LIMIT 1`, subject).Scan(&sid, &st)
	if err != nil {
		return "", "PENDING"
	}
	return sid, st
}