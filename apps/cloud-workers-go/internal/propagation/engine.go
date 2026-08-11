package propagation

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"aegisdrive/cloud-workers-go/internal/transitionexec"
	"aegisdrive/evidencev29"
)

// Engine is the RM2-10 bounded cross-domain propagation engine. It only
// GENERATES TransitionRequirements from the matrix and delegates the actual
// FREEZE / LOWER_TRUST to the 06B transition executor — it never directly
// UPDATEs authoritative OTA/DK/V2X domain state (RTM R702 / RM2-D2 §75).
type Engine struct {
	db   *sql.DB
	exec *transitionexec.Executor
}

// New builds an Engine over the shared DB and the production transition
// executor.
func New(db *sql.DB) *Engine {
	return &Engine{db: db, exec: transitionexec.New(db)}
}

// LoadRules returns the matrix rows that apply to the event: exact source domain
// + source event type, and a scope selector that is either '*' (all) or equals
// the affected object.
func (e *Engine) LoadRules(ctx context.Context, ev PropagationEvent) ([]Rule, error) {
	rows, err := e.db.QueryContext(ctx, `
SELECT rule_id, source_domain, source_event_type, target_domain, target_effect, scope_selector
FROM risk_propagation_rules
WHERE source_domain = ? AND source_event_type = ?`,
		ev.SourceDomain, ev.SourceEventType)
	if err != nil {
		return nil, fmt.Errorf("propagation: load rules: %w", err)
	}
	defer rows.Close()
	var out []Rule
	for rows.Next() {
		var r Rule
		if err := rows.Scan(&r.RuleID, &r.SourceDomain, &r.SourceEventType,
			&r.TargetDomain, &r.TargetEffect, &r.ScopeSelector); err != nil {
			return nil, fmt.Errorf("propagation: scan rule: %w", err)
		}
		if r.ScopeSelector == "*" || r.ScopeSelector == ev.AffectedObjectID {
			out = append(out, r)
		}
	}
	return out, rows.Err()
}

// Expand is the pure expansion step of the engine: it maps a governance event to
// the bounded set of rules (and only those). It is the single place blast radius
// is defined — an event can never produce a rule for an unrelated domain because
// LoadRules only ever returns the source domain's own rules.
func Expand(ev PropagationEvent, rules []Rule) []Rule {
	var hit []Rule
	for _, r := range rules {
		if r.SourceDomain == ev.SourceDomain && r.SourceEventType == ev.SourceEventType &&
			(r.ScopeSelector == "*" || r.ScopeSelector == ev.AffectedObjectID) {
			hit = append(hit, r)
		}
	}
	return hit
}

// Propagate consumes a single governance event: (1) expand the bounded matrix,
// (2) GENERATE one TransitionRequirement per matching rule and persist it
// idempotently (repeat event -> ALREADY_APPLIED, no re-execution), and
// (3) delegate execution to the 06B transition executor for FREEZE / LOWER_TRUST.
// The engine does NOT directly modify authoritative OTA/DK/V2X state.
func (e *Engine) Propagate(ctx context.Context, ev PropagationEvent) ([]RequirementResult, error) {
	rules, err := e.LoadRules(ctx, ev)
	if err != nil {
		return nil, err
	}
	selected := Expand(ev, rules)
	results := make([]RequirementResult, 0, len(selected))
	for _, r := range selected {
		res, err := e.applyRule(ctx, ev, r)
		if err != nil {
			return results, err
		}
		results = append(results, res)
	}
	return results, nil
}

// applyRule generates (and executes) the requirement for one matched rule.
func (e *Engine) applyRule(ctx context.Context, ev PropagationEvent, r Rule) (RequirementResult, error) {
	if r.TargetEffect == EffectNone {
		return RequirementResult{
			TargetDomain: r.TargetDomain, Effect: EffectNone,
			Status: "NO_OP",
		}, nil
	}
	transitionType, err := e.transitionTypeFor(r.TargetEffect)
	if err != nil {
		return RequirementResult{}, err
	}
	reqID := boundedReqID(ev.EventID, r.TargetDomain, transitionType)

	// GENERATE the requirement only. Idempotency is enforced by the production
	// uq_transition_requirement_idem UNIQUE(settlement_id, target_domain,
	// transition_type); a repeat of the same source event can never re-apply.
	applied, err := e.persistRequirement(ctx, ev, r, reqID, transitionType)
	if err != nil {
		return RequirementResult{}, err
	}
	res := RequirementResult{
		TargetDomain:   r.TargetDomain,
		Effect:         r.TargetEffect,
		RequirementID:  reqID,
		TransitionType: transitionType,
		Status:         "GENERATED",
	}
	if !applied {
		// The requirement already exists for this source event + domain + type:
		// bounded idempotency (repeat event -> ALREADY_APPLIED). Do NOT execute
		// the transition a second time.
		res.Status = "ALREADY_APPLIED"
		return res, nil
	}

	// Delegate the actual transition to the 06B executor — the only component
	// allowed to write authoritative domain state.
	if err := e.execute(ctx, ev, r, reqID, transitionType); err != nil {
		return RequirementResult{}, err
	}
	return res, nil
}

// persistRequirement inserts the generated requirement into the production
// transition_requirements table. Returns false when the row already existed
// (repeat event) — the caller must NOT execute again. This insert is the ONLY
// write the engine performs outside the 06B executor, and it is a requirement
// GENERATION record, never an authoritative domain-state UPDATE.
func (e *Engine) persistRequirement(ctx context.Context, ev PropagationEvent, r Rule, reqID, transitionType string) (bool, error) {
	now := time.Now().Unix()
	res, err := e.db.ExecContext(ctx, `
INSERT INTO transition_requirements
	(requirement_id, settlement_id, target_subject, target_domain, transition_type,
	 expected_previous_epoch, payload_json, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, 0, NULL, 'PROPOSED', FROM_UNIXTIME(?), FROM_UNIXTIME(?))
ON DUPLICATE KEY UPDATE status = status, updated_at = FROM_UNIXTIME(?)`,
		reqID, ev.EventID, ev.AffectedObjectID, r.TargetDomain, transitionType,
		now, now, now)
	if err != nil {
		return false, fmt.Errorf("propagation: persist requirement: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("propagation: requirement rows affected: %w", err)
	}
	return n == 1, nil // n==1 => newly inserted (first time); n==0 => already applied
}

// execute delegates the transition to the 06B transition executor.
func (e *Engine) execute(ctx context.Context, ev PropagationEvent, r Rule, reqID, transitionType string) error {
	switch r.TargetEffect {
	case EffectFreeze:
		// Freeze the TARGET domain scope of the affected subject so new
		// authorizations for that domain are denied. Each target domain's
		// capability epoch is keyed by a domain-scoped binding, so a gateway fork
		// freezes OTA, DK and V2X independently and an unrelated subject/domain is
		// untouched.
		plan := evidencev29.CapabilityTransitionPlan{
			AffectedDomain:        r.TargetDomain,
			AffectedObjectID:      freezeObject(r.TargetDomain, ev.AffectedObjectID),
			CapabilityType:        "FREEZE_DOMAIN",
			PolicyVersion:         ev.PolicyVersion,
			GovernanceProposalRef: reqID,
		}
		if _, err := e.exec.SuspendOrRestrictCapability(ctx, plan); err != nil {
			return fmt.Errorf("propagation: FREEZE %s: %w", r.TargetDomain, err)
		}
		return nil
	case EffectLowerTrust:
		plan := evidencev29.TrustLoweringPlan{
			AffectedDomain:        ev.SourceDomain,
			AffectedObjectID:      ev.AffectedObjectID,
			PolicyVersion:         ev.PolicyVersion,
			GovernanceProposalRef: reqID,
			TargetScore:           30,
		}
		if _, err := e.exec.LowerTrust(ctx, plan); err != nil {
			return fmt.Errorf("propagation: LOWER_TRUST: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("propagation: unsupported effect %q", r.TargetEffect)
	}
}

func (e *Engine) transitionTypeFor(eff Effect) (string, error) {
	switch eff {
	case EffectFreeze:
		return TransitionFreezeDomain, nil
	case EffectLowerTrust:
		return TransitionLowerTrust, nil
	case EffectNone:
		return "", nil
	}
	return "", fmt.Errorf("propagation: unknown effect %q", eff)
}

// freezeObject scopes the FREEZE to one domain of the subject so a multi-domain
// fork freezes each domain's own capability epoch independently (and never an
// unrelated subject's domain).
func freezeObject(domain, object string) string {
	return domain + ":" + object
}

// boundedReqID derives a deterministic <=64-char id from the source event +
// target domain + transition type (mirrors the boundedID convention so the
// VARCHAR(64) requirement_id / VARCHAR(66) columns cannot overflow).
func boundedReqID(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		_, _ = h.Write([]byte(p))
		_, _ = h.Write([]byte{0})
	}
	// 64-hex (no prefix) so requirement_id fits the VARCHAR(66) production column
	// and stays a deterministic idempotency identity (the cross-event UNIQUE
	// guard lives on settlement_id+target_domain+transition_type).
	return hex.EncodeToString(h.Sum(nil))[:64]
}
