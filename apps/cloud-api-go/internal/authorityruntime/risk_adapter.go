package authorityruntime

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"aegisdrive/cloud-api-go/internal/authorization"
)

// SQLRiskAdapter is the RM2-05A production ContextualRisk port
// (RiskPort.Evaluate, RM2-D2 §23/§25/§28 + RM2-00B AUTHORITY_MODEL §1 "Context
// Risk = Runtime calculated"). It replaces the notWiredRisk stand-in
// (RM2-04 notwired.go) so Step 8 of AuthorizeTyped reads a REAL scored risk
// input recorded into an append-only risk_snapshots row, never a fabricated LOW.
//
// Scope disclosure (RM2-05A conclusion limit = RISK_PORT_WIRED, NOT the full
// risk engine): the adapter wires the production RiskPort over the risk_policies
// metadata source + risk_snapshots append-only store. The rich per-domain
// business factor inputs (vehicle battery / offline duration / message rate etc.
// — RM2-D2 §26-28) are RM2-05B work, out of scope here; this adapter computes
// the domain-policy baseline score and maps it to a level via the policy's
// thresholds. OTA / Digital Key / V2X share this engine framework but keep
// per-domain policy config in risk_policies (RM2-D2 §25: shared framework, not
// shared semantics).
//
// Fail-closed discipline:
//   - nil / nil-DB -> ErrAuthorityUnavailable (runtime resolves to BLOCKED +
//     DEPENDENCY_UNAVAILABLE), NEVER a default-LOW.
//   - a domain with NO enabled risk_policies row -> ErrAuthorityUnavailable
//     (BLOCKED). A domain is only risk-scored once a policy row declares it; no
//     row means the port cannot authoritatively score it.
//   - policy marked disabled (enabled != 1) -> ErrAuthorityUnavailable (BLOCKED).
//
// Append-only guarantee: Evaluate INSERTs a new risk_snapshots row and never
// UPDATEs/DELETEs it; the snapshot_digest is the canonical SHA-256 over the row
// facts so an auditor can rebuild the contextual risk input from the digest.
type SQLRiskAdapter struct {
	DB *sql.DB
}

// riskSnapshot is the append-only observation row the adapter persists per call.
type riskSnapshot struct {
	snapshotID  string
	operationID string
	domain      string
	actionType  string
	score       float64
	level       string
	policyID    string
	policyVer   int64
	factors     string
}

// inherentTier returns a stable [0,1] baseline severity factor derived from the
// risk class the action belongs to (RM2-D2 §26-28 group the OTA / DK / V2X
// action surfaces). This is the "shared engine framework" parameter: the
// class factor is deterministic and identical across domains, while each
// domain owns its own policy config (base_score + thresholds) in risk_policies.
func inherentTier(action authorization.ActionType) float64 {
	switch action {
	case authorization.ActionOTAReleasePropose:
		return 0.30
	case authorization.ActionOTAReleaseApprove:
		return 0.30
	case authorization.ActionOTAPermitIssue:
		return 0.35
	case authorization.ActionOTAGatewayAccept:
		return 0.30
	case authorization.ActionOTAFIrstIrreversibleStep:
		return 0.60
	case authorization.ActionOTAKeyGrant:
		return 0.40
	case authorization.ActionDKIssue:
		return 0.40
	case authorization.ActionDKUnlock:
		return 0.55
	case authorization.ActionDKControl:
		return 0.45
	case authorization.ActionDKOfflineUse:
		return 0.70
	case authorization.ActionDKReconcile:
		return 0.40
	case authorization.ActionV2XAllocate:
		return 0.40
	case authorization.ActionV2XPublish:
		return 0.65
	case authorization.ActionV2XConfirm:
		return 0.50
	case authorization.ActionV2XReputationTransition:
		return 0.55
	default:
		return 0.50
	}
}

// maxScore clamps the computed score to [0,1].
func clampScore(s float64) float64 {
	if s < 0 {
		return 0
	}
	if s > 1 {
		return 1
	}
	return s
}

// levelFor maps a score to the frozen level set via the policy thresholds
// (RM2-D2 §24: LOW / MEDIUM / HIGH / CRITICAL).
func levelFor(score, med, high, crit float64) string {
	switch {
	case score >= crit:
		return "CRITICAL"
	case score >= high:
		return "HIGH"
	case score >= med:
		return "MEDIUM"
	default:
		return "LOW"
	}
}

// riskDigest is the canonical SHA-256 over the risk_snapshots row facts (§24).
func riskDigest(s *riskSnapshot) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf(
		"risk:%s:%s:%s:%.4f:%s:%s", s.snapshotID, s.domain, s.actionType, s.score, s.level, s.policyID)))
	return "0x" + hex.EncodeToString(sum[:])
}

// Evaluate computes the contextual risk for a (subject, domain, action),
// persists an append-only risk_snapshots row, and returns the RiskState input
// recorded into the authority snapshot (RM2-D2 §34 step 8).
func (a *SQLRiskAdapter) Evaluate(ctx context.Context, subjectID, domain string, action authorization.ActionType) (RiskState, error) {
	if a == nil || a.DB == nil {
		return RiskState{}, fmt.Errorf("%w: risk/%s", ErrAuthorityUnavailable, "nil-DB RiskPort")
	}

	var policyID, engine string
	var policyVer int64
	var baseScore, tMed, tHigh, tCrit float64
	var enabled int
	err := a.DB.QueryRowContext(ctx, `
SELECT policy_id, engine, policy_version, base_score, threshold_med, threshold_high, threshold_crit, enabled
FROM risk_policies
WHERE domain = ?
ORDER BY policy_version DESC, created_at DESC
LIMIT 1`, domain).Scan(&policyID, &engine, &policyVer, &baseScore, &tMed, &tHigh, &tCrit, &enabled)
	if errors.Is(err, sql.ErrNoRows) {
		// No domain risk policy -> the port cannot authoritatively score this
		// domain. FAIL-CLOSED (BLOCKED), never default-LOW (RM2-06C DECISION 9).
		return RiskState{}, fmt.Errorf("%w: risk/no-policy domain=%s", ErrAuthorityUnavailable, domain)
	}
	if err != nil {
		return RiskState{}, fmt.Errorf("authorityruntime: read risk_policies: %w", err)
	}
	if enabled != 1 {
		return RiskState{}, fmt.Errorf("%w: risk/disabled-policy domain=%s", ErrAuthorityUnavailable, domain)
	}

	// Minimal baseline engine: score = clamp(base_score + inherent action tier).
	// The domain "shares the framework but not the semantics" (RM2-D2 §25):
	// base_score is whatever the domain's policy author set; the action tier is
	// the shared cross-domain engine parameter.
	score := clampScore(baseScore + inherentTier(action))
	level := levelFor(score, tMed, tHigh, tCrit)

	s := &riskSnapshot{
		snapshotID: "0x" + hexSha256(domain+"/"+string(action)+"/"+fmt.Sprintf("%d", time.Now().UnixNano())),
		domain:     domain,
		actionType: string(action),
		score:      score,
		level:      level,
		policyID:   policyID,
		policyVer:  policyVer,
		factors:    fmt.Sprintf(`{"base_score":%.4f,"action_factor":%.4f,"engine":"%s"}`, baseScore, inherentTier(action), engine),
	}
	sdigest := riskDigest(s)

	if _, err := a.DB.ExecContext(ctx, `
INSERT INTO risk_snapshots
	(risk_snapshot_id, operation_id, domain, action_type, score, level,
	 factors_json, restrictions_json, observed_at, expires_at, policy_version, snapshot_digest)
VALUES (?, ?, ?, ?, ?, ?, ?, NULL, NOW(), NULL, ?, ?)`,
		s.snapshotID, s.operationID, s.domain, s.actionType, s.score, s.level,
		s.factors, s.policyVer, sdigest,
	); err != nil {
		return RiskState{}, fmt.Errorf("authorityruntime: append risk_snapshot: %w", err)
	}

	return RiskState{Score: score, Policy: engine + "/" + policyID, Version: policyVer}, nil
}

func hexSha256(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
