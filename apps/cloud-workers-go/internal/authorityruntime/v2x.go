package authorityruntime

import (
	"aegisdrive/cloud-workers-go/internal/protocol"
)

// v2x.go — V2XPort adapter (V2.9.2 §100.3 + G3-WIRING).
//
// The canonical V2X per-event reputation evaluation used to live as "Pure
// logic (reimplementation of the Python reputation model)" inside
// apps/cloud-workers-go/internal/v2x/worker.go (DEG-1: the worker duplicated
// the decision semantics). This adapter is the AuthorityRuntime home for that
// canonical mapping, so the worker delegates here and no longer re-implements
// the score → status → decision bands at its call-sites.
//
// The numeric thresholds below are the frozen reference model (they mirror the
// packages/v2x Python reference test-bench, which remains the spec oracle):
//
//	score   → service status
//	<= 0    → BANNED
//	<  20   → ISOLATED
//	<  40   → LIMITED
//	<  70   → ACTIVE_WITH_MONITORING
//	>= 70   → ACTIVE
//
//	event type              → score delta
//	positive (BSM/CAM/…)    → +0.5
//	severe (spoofing/…)     → -15.0
//	v2x_rejected            → -2.0 (+ extra at 3/5 consecutive)
//	unknown                 → -0.1
//
//	service status → decision
//	BANNED / ISOLATED              → DENY
//	LIMITED / ACTIVE_WITH_MONITORING → CANDIDATE
//	ACTIVE                         → ALLOW

const (
	v2xInitialScore = 50.0
	v2xMaxScore     = 100.0
	v2xMinScore     = 0.0

	v2xPositiveDelta       = 0.5
	v2xLightNegativeDelta  = -2.0
	v2xSevereNegativeDelta = -15.0
	v2xUnknownDelta        = -0.1

	v2xConsecutiveRejectedMonitoring = 3 // extra -2.0
	v2xConsecutiveRejectedLimited    = 5 // extra -5.0

	v2xStatusActive               = "ACTIVE"
	v2xStatusActiveWithMonitoring = "ACTIVE_WITH_MONITORING"
	v2xStatusLimited              = "LIMITED"
	v2xStatusIsolated             = "ISOLATED"
	v2xStatusBanned               = "BANNED"

	v2xReasonDeceptionDetected = "deception_detected"
)

var (
	v2xPositiveEvents = map[string]struct{}{
		"BSM": {}, "CAM": {}, "DENM": {}, "CPM": {}, "MCM": {},
		"heartbeat": {}, "trust_check": {},
	}
	v2xSevereEvents = map[string]struct{}{
		"misbehavior": {}, "false_report": {}, "spoofing": {}, "replay": {},
		"deception": {}, "anomaly": {}, "risk_escalation": {},
	}
)

// V2XAdapter is a stateless V2XPort holding the canonical V2X reputation model.
type V2XAdapter struct{}

// NewV2XAdapter constructs the canonical V2X reputation port.
func NewV2XAdapter() *V2XAdapter { return &V2XAdapter{} }

var _ V2XPort = (*V2XAdapter)(nil)

// IsSevereEvent reports whether the event type is a severe violation.
func (a *V2XAdapter) IsSevereEvent(eventType string) bool {
	_, ok := v2xSevereEvents[eventType]
	return ok
}

// IsPositiveEvent reports whether the event type is a positive trust signal.
func (a *V2XAdapter) IsPositiveEvent(eventType string) bool {
	_, ok := v2xPositiveEvents[eventType]
	return ok
}

// ScoreDelta returns (delta, newConsecutiveRejected, reason) for an event type.
func (a *V2XAdapter) ScoreDelta(eventType string, consecutiveRejected int) (float64, int, string) {
	if a.IsPositiveEvent(eventType) {
		return v2xPositiveDelta, 0, "positive event: " + eventType
	}
	if a.IsSevereEvent(eventType) {
		rc := severeReasonForEvent(eventType)
		if rc == "" {
			rc = v2xReasonDeceptionDetected
		}
		return v2xSevereNegativeDelta, 0, rc
	}
	if eventType == "v2x_rejected" {
		delta := v2xLightNegativeDelta
		newCount := consecutiveRejected + 1
		reason := "v2x rejected (consecutive: " + itoa(newCount) + ")"
		if newCount >= v2xConsecutiveRejectedLimited {
			delta += -5.0
			reason += ", extra penalty -5 for " + itoa(newCount) + " consecutive"
		} else if newCount >= v2xConsecutiveRejectedMonitoring {
			delta += -2.0
			reason += ", extra penalty -2 for " + itoa(newCount) + " consecutive"
		}
		return delta, newCount, reason
	}
	return v2xUnknownDelta, consecutiveRejected, "unknown event: " + eventType
}

// ClampScore bounds a score to [MinScore, MaxScore].
func (a *V2XAdapter) ClampScore(score float64) float64 {
	if score > v2xMaxScore {
		return v2xMaxScore
	}
	if score < v2xMinScore {
		return v2xMinScore
	}
	return score
}

// ServiceStatusForScore maps a reputation score to a service status.
func (a *V2XAdapter) ServiceStatusForScore(score float64) string {
	if score <= 0 {
		return v2xStatusBanned
	}
	if score < 20 {
		return v2xStatusIsolated
	}
	if score < 40 {
		return v2xStatusLimited
	}
	if score < 70 {
		return v2xStatusActiveWithMonitoring
	}
	return v2xStatusActive
}

// LevelForScore maps a reputation score to a trust level (HIGH/MEDIUM/LOW).
func (a *V2XAdapter) LevelForScore(score float64) string {
	if score >= 70 {
		return "HIGH"
	}
	if score >= 40 {
		return "MEDIUM"
	}
	return "LOW"
}

// DecisionForStatus maps a service status to a V2X participation decision.
func (a *V2XAdapter) DecisionForStatus(status string) string {
	switch status {
	case v2xStatusBanned, v2xStatusIsolated:
		return "DENY"
	case v2xStatusLimited, v2xStatusActiveWithMonitoring:
		return "CANDIDATE"
	default:
		return "ALLOW"
	}
}

// severeReasonForEvent returns the canonical reason code for a severe event.
func severeReasonForEvent(eventType string) string {
	switch eventType {
	case "spoofing":
		return protocol.V2XReasonSpoofingDetected
	case "false_report":
		return protocol.V2XReasonFalseReport
	case "replay":
		return protocol.V2XReasonReplayAttackDetected
	case "deception", "anomaly", "misbehavior", "risk_escalation":
		return protocol.V2XReasonDeceptionDetected
	default:
		return ""
	}
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
