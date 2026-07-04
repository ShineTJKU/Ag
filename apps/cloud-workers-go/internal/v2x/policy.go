package v2x

// V2X policy layer: CandidatePool, TrustPolicy, ReasonCode, and identity
// gating. These components complete the Go v2x-worker as the authoritative
// cloud-side V2X runtime, removing any dependency on the Python reference
// model (packages/v2x) for production decisions.
//
// Alignment contract:
//   The scoring constants and state-machine boundaries in this file MUST stay
//   aligned with packages/v2x/aegisdrive_v2x/{reputation,trust_policy,
//   candidate_pool}.py. The Python package is the reference model / testbench;
//   Go is the production runtime. Cross-checks are enforced by
//   v2x_golden_test.go.

import (
	"fmt"
	"sync"
	"time"

	"aegisdrive/cloud-workers-go/internal/protocol"
)

// ReasonCode constants — aliases for the canonical V2X reason codes defined in
// the shared protocol package (contract §9.4). These aliases exist so existing
// v2x-worker code can reference ReasonConsensusRejected etc. without renaming
// every call site, but the single source of truth is protocol.V2XReason*.
// Free-text reasons must NOT be used in v2x_events, TrustEvent payloads, or
// Evidence events — use these constants (or the protocol.* constants directly).
const (
	// Severe violation reason codes (mapped from event types).
	ReasonConsensusRejected = protocol.V2XReasonConsensusRejected   // BFT quorum not reached
	ReasonDeceptionDetected = protocol.V2XReasonDeceptionDetected   // deception/anomaly/misbehavior/risk_escalation
	ReasonReplayDetected    = protocol.V2XReasonReplayAttackDetected // replay event
	ReasonSpoofingDetected  = protocol.V2XReasonSpoofingDetected     // spoofing event
	ReasonFalseReport       = protocol.V2XReasonFalseReport          // false_report event

	// Trust score / permission reason codes.
	ReasonScoreTooLow = protocol.V2XReasonTrustScoreTooLow // score below support threshold

	// Identity lifecycle reason codes.
	ReasonSubjectRevoked   = protocol.V2XReasonSubjectRevoked   // identity revoked / quarantined
	ReasonSubjectBanned    = protocol.V2XReasonSubjectBanned    // service status BANNED
	ReasonSubjectIsolated  = protocol.V2XReasonSubjectIsolated  // service status ISOLATED

	// CandidatePool reason codes.
	ReasonCandidateTTLExpired      = protocol.V2XReasonCandidateTTLExpired      // candidate TTL expired
	ReasonThresholdNotMet          = protocol.V2XReasonThresholdNotMet          // support_count < threshold
	ReasonWeightThresholdNotMet    = protocol.V2XReasonWeightThresholdNotMet    // total_weight < weight_threshold
	ReasonV2XThresholdConfirmed    = protocol.V2XReasonThresholdConfirmed       // BFT quorum reached
)

// severeEventReasonCode maps a severe event type to its structured reason code.
func severeEventReasonCode(eventType string) string {
	switch eventType {
	case "spoofing":
		return ReasonSpoofingDetected
	case "false_report":
		return ReasonFalseReport
	case "replay":
		return ReasonReplayDetected
	case "deception", "anomaly", "misbehavior", "risk_escalation":
		return ReasonDeceptionDetected
	default:
		return ""
	}
}

// reasonCodeForEvent determines the structured ReasonCode for a given event
// based on event type, status transition, and score delta. This is the
// authoritative mapping used by evaluateTrust when writing to v2x_events,
// TrustEvent payloads, and Evidence events.
func reasonCodeForEvent(eventType string, statusBefore, statusAfter string, delta float64) string {
	// Severe events have dedicated reason codes.
	if rc := severeEventReasonCode(eventType); rc != "" {
		return rc
	}
	// Status transitions to BANNED / ISOLATED get dedicated codes.
	if statusAfter == StatusBanned && statusBefore != StatusBanned {
		return ReasonSubjectBanned
	}
	if statusAfter == StatusIsolated && statusBefore != StatusIsolated {
		return ReasonSubjectIsolated
	}
	// Score drops below support threshold.
	if delta < -5 && statusAfter != StatusActive {
		return ReasonScoreTooLow
	}
	// Default for positive / light negative events.
	if eventType == "v2x_rejected" {
		return ReasonConsensusRejected
	}
	return ReasonConsensusRejected
}

// IdentityStatus — identity / certificate lifecycle states that gate V2X.
const (
	IdentityActive     = "ACTIVE"
	IdentityQuarantine = "QUARANTINED"
	IdentityRevoked    = "REVOKED"
)

// CanParticipateV2X returns true only for ACTIVE or ACTIVE_WITH_MONITORING
// service statuses. ISOLATED / BANNED / LIMITED cannot participate.
func CanParticipateV2X(status string) bool {
	return status == StatusActive || status == StatusActiveWithMonitoring
}

// CanBeSupportNode returns true only for ACTIVE status. LOW reputation
// (ACTIVE_WITH_MONITORING or worse) cannot be a V2X support node.
func CanBeSupportNode(status string, score float64) bool {
	if status != StatusActive {
		return false
	}
	return LevelForScore(score) != "LOW"
}

// applyDecay applies the 24h regression-toward-mean decay.
// Mirrors Python ReputationScore._apply_decay: 10% pull toward 50.0
// for every 24h elapsed since last update.
func applyDecay(score float64, lastUpdate time.Time, now time.Time) float64 {
	if lastUpdate.IsZero() {
		return score
	}
	elapsed := now.Sub(lastUpdate)
	days := elapsed.Hours() / 24.0
	if days < 1.0 {
		return score
	}
	// Pull 10% toward the midpoint (50.0) for each full 24h.
	decayFactor := 0.10 * days
	if decayFactor > 1.0 {
		decayFactor = 1.0
	}
	midpoint := 50.0
	return score + (midpoint-score)*decayFactor
}

// ---------------------------------------------------------------------------
// CandidatePool — BFT quorum voting with reputation-weighted confirmation.
//   Mirrors packages/v2x/aegisdrive_v2x/candidate_pool.py.
// ---------------------------------------------------------------------------

// CandidateVote records a single supporter's vote for a candidate.
type CandidateVote struct {
	SupporterID string  `json:"supporter_id"`
	Weight      float64 `json:"weight"`       // reputation score at vote time
	Timestamp   float64 `json:"timestamp"`    // unix seconds
}

// CandidateSnapshot is the current state of a V2X BFT candidate.
type CandidateSnapshot struct {
	MessageHash   string         `json:"message_hash"`
	SenderID      string         `json:"sender_id"`
	Status        string         `json:"status"`         // PENDING / CONFIRMED / EXPIRED
	ReasonCode    string         `json:"reason_code"`    // V2X_THRESHOLD_CONFIRMED / CANDIDATE_TTL_EXPIRED / THRESHOLD_NOT_MET
	Supporters    []CandidateVote `json:"supporters"`
	SupportCount  int            `json:"support_count"`  // distinct supporters
	TotalWeight   float64        `json:"total_weight"`
	CreatedAt     float64        `json:"created_at"`
	ExpiresAt     float64        `json:"expires_at"`
}

// CandidatePoolConfig tunes the BFT quorum parameters.
type CandidatePoolConfig struct {
	Threshold       int     // minimum distinct supporters
	WeightThreshold float64 // minimum summed reputation weight
	TTLSeconds      int     // candidate expiry
}

// DefaultCandidatePoolConfig returns the reference parameters.
func DefaultCandidatePoolConfig() CandidatePoolConfig {
	return CandidatePoolConfig{
		Threshold:       3,
		WeightThreshold: 150.0,
		TTLSeconds:      60,
	}
}

// CandidatePool provides in-memory BFT quorum voting for V2X messages.
// It is safe for concurrent use.
type CandidatePool struct {
	mu     sync.RWMutex
	config CandidatePoolConfig
	pool   map[string]*CandidateSnapshot // key = message_hash
}

// NewCandidatePool creates a pool with the given configuration.
func NewCandidatePool(cfg CandidatePoolConfig) *CandidatePool {
	return &CandidatePool{
		config: cfg,
		pool:   make(map[string]*CandidateSnapshot),
	}
}

// Vote records a supporter's vote for a candidate message. Returns the
// updated snapshot. Idempotent: duplicate votes from the same supporter
// are ignored (mirrors Python CandidatePool.vote dedup).
func (p *CandidatePool) Vote(messageHash, senderID string, supporterID string, supporterScore float64, now float64) *CandidateSnapshot {
	p.mu.Lock()
	defer p.mu.Unlock()

	cand, ok := p.pool[messageHash]
	if !ok {
		cand = &CandidateSnapshot{
			MessageHash: messageHash,
			SenderID:    senderID,
			Status:      "PENDING",
			ReasonCode:  ReasonThresholdNotMet,
			Supporters:  []CandidateVote{},
			CreatedAt:   now,
			ExpiresAt:   now + float64(p.config.TTLSeconds),
		}
		p.pool[messageHash] = cand
	}

	// Check TTL expiry.
	if now > cand.ExpiresAt {
		cand.Status = "EXPIRED"
		cand.ReasonCode = ReasonCandidateTTLExpired
		return cand
	}

	// Idempotent dedup: a supporter can only vote once per candidate.
	for _, v := range cand.Supporters {
		if v.SupporterID == supporterID {
			return cand // already voted
		}
	}

	// LOW reputation supporters cannot vote (mirrors Python weight gating).
	if !CanBeSupportNode(ServiceStatusForScore(supporterScore), supporterScore) {
		return cand
	}

	cand.Supporters = append(cand.Supporters, CandidateVote{
		SupporterID: supporterID,
		Weight:      supporterScore,
		Timestamp:   now,
	})
	cand.SupportCount = len(cand.Supporters)
	cand.TotalWeight = 0
	for _, v := range cand.Supporters {
		cand.TotalWeight += v.Weight
	}

	// Check BFT quorum.
	if cand.SupportCount >= p.config.Threshold && cand.TotalWeight >= p.config.WeightThreshold {
		cand.Status = "CONFIRMED"
		cand.ReasonCode = ReasonV2XThresholdConfirmed
	}
	return cand
}

// GetCandidate returns the snapshot for a message hash, or nil if absent.
func (p *CandidatePool) GetCandidate(messageHash string) *CandidateSnapshot {
	p.mu.RLock()
	defer p.mu.RUnlock()
	c, ok := p.pool[messageHash]
	if !ok {
		return nil
	}
	// Return a copy to avoid external mutation.
	cp := *cand_copy(c)
	return &cp
}

// PruneExpired removes expired candidates and returns the count removed.
func (p *CandidatePool) PruneExpired(now float64) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	count := 0
	for k, c := range p.pool {
		if now > c.ExpiresAt && c.Status != "CONFIRMED" {
			c.Status = "EXPIRED"
			c.ReasonCode = ReasonCandidateTTLExpired
			delete(p.pool, k)
			count++
		}
	}
	return count
}

// Stats returns pool statistics.
func (p *CandidatePool) Stats() (total, pending, confirmed, expired int) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	for _, c := range p.pool {
		total++
		switch c.Status {
		case "PENDING":
			pending++
		case "CONFIRMED":
			confirmed++
		case "EXPIRED":
			expired++
		}
	}
	return
}

// cand_copy returns a shallow copy of the candidate snapshot (with a copy of
// the Supporters slice) so callers can safely inspect it.
func cand_copy(c *CandidateSnapshot) *CandidateSnapshot {
	cp := *c
	if c.Supporters != nil {
		cp.Supporters = make([]CandidateVote, len(c.Supporters))
		copy(cp.Supporters, c.Supporters)
	}
	return &cp
}

// ---------------------------------------------------------------------------
// TrustPolicy — full V2X decision engine.
//   Mirrors packages/v2x/aegisdrive_v2x/trust_policy.py evaluate_event.
// ---------------------------------------------------------------------------

// PolicyDecision is the outcome of TrustPolicy.Evaluate.
type PolicyDecision struct {
	Decision     string  // ALLOW / CANDIDATE / DENY
	ReasonCode   string  // structured reason
	Reason       string  // human-readable detail
	Candidate    *CandidateSnapshot
	ReportEvent  string  // event type to feed back into reputation (e.g. "v2x_rejected"), "" if none
}

// TrustPolicy is the full V2X decision engine.
type TrustPolicy struct {
	pool *CandidatePool
}

// NewTrustPolicy creates a policy with the given candidate pool.
func NewTrustPolicy(pool *CandidatePool) *TrustPolicy {
	return &TrustPolicy{pool: pool}
}

// Evaluate decides whether a V2X event should be ALLOW / CANDIDATE / DENY.
//
// Parameters:
//   - sourceID: the event sender's entity ID
//   - serviceStatus: the sender's current ServiceStatus
//   - score: the sender's current reputation score
//   - identityStatus: the sender's identity lifecycle status (ACTIVE/QUARANTINED/REVOKED)
//   - messageHash: the V2X message hash (for BFT dedup)
//   - supporterID: the reporting supporter's entity ID
//   - supporterScore: the supporter's reputation score
//   - now: current unix timestamp
//
// The decision flow mirrors trust_policy.evaluate_event:
//   1. Identity gate: QUARANTINED/REVOKED → DENY (SUBJECT_REVOKED)
//   2. BANNED/ISOLATED → DENY + report v2x_rejected
//   3. LIMITED → CANDIDATE (observer) + report v2x_rejected
//   4. ACTIVE_WITH_MONITORING → half-weight vote, CANDIDATE until quorum
//   5. ACTIVE → full-weight vote, ALLOW if quorum else CANDIDATE
func (tp *TrustPolicy) Evaluate(
	sourceID string,
	serviceStatus string,
	score float64,
	identityStatus string,
	messageHash string,
	supporterID string,
	supporterScore float64,
	now float64,
) *PolicyDecision {
	// 1. Identity gate — hard block on revoked / quarantined identities.
	if identityStatus == IdentityRevoked || identityStatus == IdentityQuarantine {
		return &PolicyDecision{
			Decision:    "DENY",
			ReasonCode:  ReasonSubjectRevoked,
			Reason:      fmt.Sprintf("identity %s for entity %s", identityStatus, sourceID),
			ReportEvent: "",
		}
	}

	// 2. BANNED → DENY, report v2x_rejected back to reputation.
	if serviceStatus == StatusBanned {
		return &PolicyDecision{
			Decision:    "DENY",
			ReasonCode:  ReasonSubjectBanned,
			Reason:      fmt.Sprintf("service_status=BANNED blocks V2X participation for entity %s", sourceID),
			ReportEvent: "v2x_rejected",
		}
	}

	// 3. ISOLATED → DENY, report v2x_rejected back to reputation.
	if serviceStatus == StatusIsolated {
		return &PolicyDecision{
			Decision:    "DENY",
			ReasonCode:  ReasonSubjectIsolated,
			Reason:      fmt.Sprintf("service_status=ISOLATED blocks V2X participation for entity %s", sourceID),
			ReportEvent: "v2x_rejected",
		}
	}

	// 4. LIMITED → observer only, cannot be support node, report v2x_rejected.
	if serviceStatus == StatusLimited {
		return &PolicyDecision{
			Decision:    "CANDIDATE",
			ReasonCode:  ReasonScoreTooLow,
			Reason:      "LIMITED entity is observer-only, cannot be support node",
			ReportEvent: "v2x_rejected",
		}
	}

	// 4 & 5. ACTIVE / ACTIVE_WITH_MONITORING → BFT quorum voting.
	// ACTIVE_WITH_MONITORING contributes half weight (mirrors Python).
	voteWeight := supporterScore
	if serviceStatus == StatusActiveWithMonitoring {
		voteWeight = supporterScore * 0.5
	}

	cand := tp.pool.Vote(messageHash, sourceID, supporterID, voteWeight, now)

	decision := "CANDIDATE"
	reasonCode := cand.ReasonCode
	if cand.Status == "CONFIRMED" {
		if serviceStatus == StatusActive {
			decision = "ALLOW"
		} else {
			decision = "CANDIDATE" // ACTIVE_WITH_MONITORING never gets full ALLOW
		}
	}

	return &PolicyDecision{
		Decision:    decision,
		ReasonCode:  reasonCode,
		Reason:      fmt.Sprintf("candidate status=%s, support_count=%d, total_weight=%.1f", cand.Status, cand.SupportCount, cand.TotalWeight),
		Candidate:   cand,
		ReportEvent: "",
	}
}

// ReportV2XRejection returns the event type to feed back into reputation when
// a V2X message is rejected. Mirrors trust_policy.report_v2x_rejection.
func ReportV2XRejection() string {
	return "v2x_rejected"
}

// ReportSevereViolation returns the event type to feed back into reputation
// for a severe violation. Mirrors trust_policy.report_severe_violation.
func ReportSevereViolation(reasonCode string) string {
	switch reasonCode {
	case ReasonSpoofingDetected:
		return "spoofing"
	case ReasonFalseReport:
		return "false_report"
	case ReasonReplayDetected:
		return "replay"
	case ReasonDeceptionDetected:
		return "deception"
	default:
		return "misbehavior"
	}
}
