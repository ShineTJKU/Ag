package v2x

// Golden case alignment tests: verify that the Go production runtime produces
// the same reputation / decision outputs as the Python reference model
// (packages/v2x/aegisdrive_v2x) for a fixed set of canonical V2X scenarios.
//
// These tests do NOT call Python at runtime. They encode the expected
// outputs derived from running the Python reference model, and assert the Go
// implementation matches. If the Python model changes, these expected values
// MUST be regenerated and the alignment re-verified.

import (
	"testing"
	"time"
)

// goldenScoreCase encodes one (eventType, consecutiveRejected) → expected delta.
type goldenScoreCase struct {
	name                 string
	eventType            string
	consecutiveRejected  int
	expectedDelta        float64
	expectedConsecutive  int
	expectedReasonPrefix string // structured reason code prefix for severe events
}

// TestGoldenScoreDeltas verifies Go computeScoreDelta matches Python
// ReputationScore.report_event deltas for canonical events.
//
// Expected values derived from packages/v2x/aegisdrive_v2x/reputation.py:
//   - BSM/CAM/DENM/CPM/MCM/heartbeat/trust_check → +0.5, reset consecutive
//   - spoofing/false_report/replay/deception → -15.0, reset consecutive
//   - v2x_rejected → -2.0 base; 3 consecutive → -4.0; 5 → -7.0
//   - unknown → -0.1, consecutive unchanged
func TestGoldenScoreDeltas(t *testing.T) {
	cases := []goldenScoreCase{
		{"positive_BSM", "BSM", 0, 0.5, 0, ""},
		{"positive_CAM", "CAM", 2, 0.5, 0, ""},
		{"positive DENM", "DENM", 0, 0.5, 0, ""},
		{"positive heartbeat", "heartbeat", 0, 0.5, 0, ""},
		{"spoofing", "spoofing", 0, -15.0, 0, ReasonSpoofingDetected},
		{"false_report", "false_report", 0, -15.0, 0, ReasonFalseReport},
		{"replay", "replay", 0, -15.0, 0, ReasonReplayDetected},
		{"deception", "deception", 0, -15.0, 0, ReasonDeceptionDetected},
		{"v2x_rejected_single", "v2x_rejected", 0, -2.0, 1, ""},
		{"v2x_rejected_3consecutive", "v2x_rejected", 2, -4.0, 3, ""}, // -2 base + -2 extra
		{"v2x_rejected_5consecutive", "v2x_rejected", 4, -7.0, 5, ""}, // -2 base + -5 extra
		{"unknown_event", "unknown_event", 0, -0.1, 0, ""},
		{"empty_event_type", "", 0, -0.1, 0, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			delta, newCons, reason := computeScoreDelta(tc.eventType, tc.consecutiveRejected)
			if delta != tc.expectedDelta {
				t.Errorf("delta mismatch: got %.4f, want %.4f", delta, tc.expectedDelta)
			}
			if newCons != tc.expectedConsecutive {
				t.Errorf("consecutive mismatch: got %d, want %d", newCons, tc.expectedConsecutive)
			}
			if tc.expectedReasonPrefix != "" && reason != tc.expectedReasonPrefix {
				t.Errorf("reason mismatch: got %q, want %q", reason, tc.expectedReasonPrefix)
			}
		})
	}
}

// TestGoldenServiceStatus verifies Go ServiceStatusForScore matches Python
// ReputationScore._status_for_score boundaries.
func TestGoldenServiceStatus(t *testing.T) {
	cases := []struct {
		score    float64
		expected string
	}{
		{100.0, StatusActive},
		{70.0, StatusActive},
		{69.9, StatusActiveWithMonitoring},
		{50.0, StatusActiveWithMonitoring},
		{40.0, StatusActiveWithMonitoring},
		{39.9, StatusLimited},
		{20.0, StatusLimited},
		{19.9, StatusIsolated},
		{0.1, StatusIsolated},
		{0.0, StatusBanned},
		{-5.0, StatusBanned},
	}
	for _, tc := range cases {
		t.Run(tc.expected, func(t *testing.T) {
			got := ServiceStatusForScore(tc.score)
			if got != tc.expected {
				t.Errorf("score=%.1f: got %s, want %s", tc.score, got, tc.expected)
			}
		})
	}
}

// TestGoldenTrustLevel verifies Go LevelForScore matches Python.
func TestGoldenTrustLevel(t *testing.T) {
	cases := []struct {
		score    float64
		expected string
	}{
		{100.0, "HIGH"},
		{70.0, "HIGH"},
		{69.9, "MEDIUM"},
		{40.0, "MEDIUM"},
		{39.9, "LOW"},
		{0.0, "LOW"},
	}
	for _, tc := range cases {
		got := LevelForScore(tc.score)
		if got != tc.expected {
			t.Errorf("score=%.1f: got %s, want %s", tc.score, got, tc.expected)
		}
	}
}

// TestGoldenCandidatePool verifies Go CandidatePool BFT quorum matches Python
// CandidatePool behavior for canonical scenarios.
func TestGoldenCandidatePool(t *testing.T) {
	pool := NewCandidatePool(DefaultCandidatePoolConfig())
	now := float64(time.Now().Unix())

	// Scenario: 3 supporters with score 80 each → total weight 240 ≥ 150,
	// support_count 3 ≥ 3 → CONFIRMED. (score 80 → ACTIVE, HIGH level)
	msgHash := "msg-001"
	sender := "VEH-001"
	c1 := pool.Vote(msgHash, sender, "SUP-A", 80.0, now)
	if c1.Status != "PENDING" {
		t.Errorf("after 1 vote: expected PENDING, got %s", c1.Status)
	}
	c2 := pool.Vote(msgHash, sender, "SUP-B", 80.0, now)
	if c2.Status != "PENDING" {
		t.Errorf("after 2 votes: expected PENDING, got %s", c2.Status)
	}
	c3 := pool.Vote(msgHash, sender, "SUP-C", 80.0, now)
	if c3.Status != "CONFIRMED" {
		t.Errorf("after 3 votes: expected CONFIRMED, got %s (support_count=%d, total_weight=%.1f)",
			c3.Status, c3.SupportCount, c3.TotalWeight)
	}
	if c3.ReasonCode != "V2X_THRESHOLD_CONFIRMED" {
		t.Errorf("reason_code: got %s, want V2X_THRESHOLD_CONFIRMED", c3.ReasonCode)
	}

	// Scenario: LOW reputation supporter (score=30) cannot vote.
	msgHash2 := "msg-002"
	lowC := pool.Vote(msgHash2, sender, "SUP-LOW", 30.0, now)
	if lowC.SupportCount != 0 {
		t.Errorf("LOW reputation supporter should not be counted, got support_count=%d", lowC.SupportCount)
	}

	// Scenario: duplicate supporter vote is idempotent.
	msgHash3 := "msg-003"
	pool.Vote(msgHash3, sender, "SUP-DUP", 80.0, now)
	dupC := pool.Vote(msgHash3, sender, "SUP-DUP", 80.0, now)
	if dupC.SupportCount != 1 {
		t.Errorf("duplicate vote should be idempotent, got support_count=%d", dupC.SupportCount)
	}

	// Scenario: TTL expiry.
	shortCfg := CandidatePoolConfig{Threshold: 3, WeightThreshold: 150.0, TTLSeconds: 1}
	shortPool := NewCandidatePool(shortCfg)
	shortPool.Vote("msg-ttl", sender, "SUP-1", 60.0, now)
	time.Sleep(1500 * time.Millisecond)
	expired := shortPool.Vote("msg-ttl", sender, "SUP-2", 60.0, now+1.5)
	if expired.Status != "EXPIRED" {
		t.Errorf("expired candidate: expected EXPIRED, got %s", expired.Status)
	}
}

// TestGoldenTrustPolicy verifies Go TrustPolicy.Evaluate matches Python
// trust_policy.evaluate_event for canonical status branches.
func TestGoldenTrustPolicy(t *testing.T) {
	pool := NewCandidatePool(DefaultCandidatePoolConfig())
	policy := NewTrustPolicy(pool)
	now := float64(time.Now().Unix())

	// Scenario 1: BANNED entity → DENY + SUBJECT_BANNED + report v2x_rejected.
	d := policy.Evaluate("VEH-BAN", StatusBanned, 0.0, IdentityActive, "msg-ban", "SUP-1", 80.0, now)
	if d.Decision != "DENY" || d.ReasonCode != ReasonSubjectBanned || d.ReportEvent != "v2x_rejected" {
		t.Errorf("BANNED: decision=%s reason=%s report=%s (want DENY/SUBJECT_BANNED/v2x_rejected)",
			d.Decision, d.ReasonCode, d.ReportEvent)
	}

	// Scenario 2: ISOLATED entity → DENY + report v2x_rejected.
	d = policy.Evaluate("VEH-ISO", StatusIsolated, 10.0, IdentityActive, "msg-iso", "SUP-1", 80.0, now)
	if d.Decision != "DENY" || d.ReportEvent != "v2x_rejected" {
		t.Errorf("ISOLATED: expected DENY + v2x_rejected, got %s + %s", d.Decision, d.ReportEvent)
	}

	// Scenario 3: LIMITED entity → CANDIDATE + report v2x_rejected.
	d = policy.Evaluate("VEH-LIM", StatusLimited, 30.0, IdentityActive, "msg-lim", "SUP-1", 80.0, now)
	if d.Decision != "CANDIDATE" || d.ReportEvent != "v2x_rejected" {
		t.Errorf("LIMITED: expected CANDIDATE + v2x_rejected, got %s + %s", d.Decision, d.ReportEvent)
	}

	// Scenario 4: REVOKED identity → DENY + SUBJECT_REVOKED.
	d = policy.Evaluate("VEH-REV", StatusActive, 80.0, IdentityRevoked, "msg-rev", "SUP-1", 80.0, now)
	if d.Decision != "DENY" || d.ReasonCode != ReasonSubjectRevoked {
		t.Errorf("REVOKED: expected DENY + SUBJECT_REVOKED, got %s + %s", d.Decision, d.ReasonCode)
	}

	// Scenario 5: QUARANTINED identity → DENY + SUBJECT_REVOKED.
	d = policy.Evaluate("VEH-QUA", StatusActive, 80.0, IdentityQuarantine, "msg-qua", "SUP-1", 80.0, now)
	if d.Decision != "DENY" || d.ReasonCode != ReasonSubjectRevoked {
		t.Errorf("QUARANTINED: expected DENY + SUBJECT_REVOKED, got %s + %s", d.Decision, d.ReasonCode)
	}

	// Scenario 6: ACTIVE entity, 3 supporters → ALLOW (quorum reached).
	pool6 := NewCandidatePool(DefaultCandidatePoolConfig())
	policy6 := NewTrustPolicy(pool6)
	msg6 := "msg-active-quorum"
	policy6.Evaluate("VEH-ACT", StatusActive, 80.0, IdentityActive, msg6, "SUP-1", 80.0, now)
	policy6.Evaluate("VEH-ACT", StatusActive, 80.0, IdentityActive, msg6, "SUP-2", 80.0, now)
	d = policy6.Evaluate("VEH-ACT", StatusActive, 80.0, IdentityActive, msg6, "SUP-3", 80.0, now)
	if d.Decision != "ALLOW" {
		t.Errorf("ACTIVE with quorum: expected ALLOW, got %s (cand_status=%s)", d.Decision, d.Candidate.Status)
	}
}

// TestGoldenCanParticipate verifies Go CanParticipateV2X / CanBeSupportNode
// match the Python reference model's permission gating.
func TestGoldenCanParticipate(t *testing.T) {
	// CanParticipateV2X: only ACTIVE and ACTIVE_WITH_MONITORING.
	if !CanParticipateV2X(StatusActive) {
		t.Error("ACTIVE should participate")
	}
	if !CanParticipateV2X(StatusActiveWithMonitoring) {
		t.Error("ACTIVE_WITH_MONITORING should participate")
	}
	if CanParticipateV2X(StatusLimited) {
		t.Error("LIMITED should NOT participate")
	}
	if CanParticipateV2X(StatusIsolated) {
		t.Error("ISOLATED should NOT participate")
	}
	if CanParticipateV2X(StatusBanned) {
		t.Error("BANNED should NOT participate")
	}

	// CanBeSupportNode: only ACTIVE with non-LOW score.
	if !CanBeSupportNode(StatusActive, 80.0) {
		t.Error("ACTIVE+HIGH score should be support node")
	}
	if CanBeSupportNode(StatusActive, 35.0) {
		t.Error("ACTIVE+LOW score should NOT be support node")
	}
	if CanBeSupportNode(StatusActiveWithMonitoring, 60.0) {
		t.Error("ACTIVE_WITH_MONITORING should NOT be support node")
	}
	if CanBeSupportNode(StatusBanned, 0.0) {
		t.Error("BANNED should NOT be support node")
	}
}

// TestGoldenDecay verifies Go applyDecay matches Python _apply_decay.
func TestGoldenDecay(t *testing.T) {
	// 24h decay: 10% pull toward 50.0.
	// score=100, 24h → 100 + (50-100)*0.1 = 95.0
	now := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	past := now.Add(-24 * time.Hour)
	decayed := applyDecay(100.0, past, now)
	if decayed != 95.0 {
		t.Errorf("24h decay from 100.0: got %.4f, want 95.0", decayed)
	}

	// 48h decay: 20% pull toward 50.0.
	// score=100, 48h → 100 + (50-100)*0.2 = 90.0
	past48 := now.Add(-48 * time.Hour)
	decayed48 := applyDecay(100.0, past48, now)
	if decayed48 != 90.0 {
		t.Errorf("48h decay from 100.0: got %.4f, want 90.0", decayed48)
	}

	// <24h: no decay.
	past1h := now.Add(-1 * time.Hour)
	noDecay := applyDecay(100.0, past1h, now)
	if noDecay != 100.0 {
		t.Errorf("1h decay: got %.4f, want 100.0 (no decay)", noDecay)
	}

	// Zero lastUpdate: no decay.
	noDecay0 := applyDecay(75.0, time.Time{}, now)
	if noDecay0 != 75.0 {
		t.Errorf("zero lastUpdate: got %.4f, want 75.0", noDecay0)
	}
}

// TestGoldenReasonCodes verifies all 13 required structured reason codes are
// defined and that severe event types map to the correct code.
//
// Required codes (per V2X Go runtime authority spec):
//  1. V2X_CONSENSUS_REJECTED
//  2. V2X_DECEPTION_DETECTED
//  3. REPLAY_ATTACK_DETECTED
//  4. SPOOFING_DETECTED
//  5. FALSE_REPORT
//  6. TRUST_SCORE_TOO_LOW
//  7. SUBJECT_REVOKED
//  8. SUBJECT_BANNED
//  9. SUBJECT_ISOLATED
// 10. CANDIDATE_TTL_EXPIRED
// 11. THRESHOLD_NOT_MET
// 12. WEIGHT_THRESHOLD_NOT_MET
// 13. V2X_THRESHOLD_CONFIRMED
func TestGoldenReasonCodes(t *testing.T) {
	required := []string{
		ReasonConsensusRejected,
		ReasonDeceptionDetected,
		ReasonReplayDetected,
		ReasonSpoofingDetected,
		ReasonFalseReport,
		ReasonScoreTooLow,
		ReasonSubjectRevoked,
		ReasonSubjectBanned,
		ReasonSubjectIsolated,
		ReasonCandidateTTLExpired,
		ReasonThresholdNotMet,
		ReasonWeightThresholdNotMet,
		ReasonV2XThresholdConfirmed,
	}
	if len(required) != 13 {
		t.Fatalf("expected 13 reason codes, got %d", len(required))
	}
	for _, rc := range required {
		if rc == "" {
			t.Errorf("reason code must not be empty")
		}
	}

	// Verify severe event → reason code mapping.
	cases := []struct {
		eventType string
		expected  string
	}{
		{"spoofing", ReasonSpoofingDetected},
		{"false_report", ReasonFalseReport},
		{"replay", ReasonReplayDetected},
		{"deception", ReasonDeceptionDetected},
		{"anomaly", ReasonDeceptionDetected},
		{"misbehavior", ReasonDeceptionDetected},
		{"risk_escalation", ReasonDeceptionDetected},
	}
	for _, tc := range cases {
		got := severeEventReasonCode(tc.eventType)
		if got != tc.expected {
			t.Errorf("severeEventReasonCode(%q): got %q, want %q", tc.eventType, got, tc.expected)
		}
	}

	// Verify reasonCodeForEvent covers status transitions.
	statusCases := []struct {
		name         string
		eventType    string
		statusBefore string
		statusAfter  string
		delta        float64
		expected     string
	}{
		{"to_banned", "v2x_rejected", StatusActive, StatusBanned, -15.0, ReasonSubjectBanned},
		{"to_isolated", "v2x_rejected", StatusActive, StatusIsolated, -10.0, ReasonSubjectIsolated},
		{"score_drop_low", "v2x_rejected", StatusActive, StatusLimited, -8.0, ReasonScoreTooLow},
		{"spoofing_event", "spoofing", StatusActive, StatusActive, -15.0, ReasonSpoofingDetected},
		{"consensus_rejected", "v2x_rejected", StatusActive, StatusActive, -2.0, ReasonConsensusRejected},
	}
	for _, tc := range statusCases {
		t.Run(tc.name, func(t *testing.T) {
			got := reasonCodeForEvent(tc.eventType, tc.statusBefore, tc.statusAfter, tc.delta)
			if got != tc.expected {
				t.Errorf("reasonCodeForEvent(%q,%s→%s,Δ%.1f): got %q, want %q",
					tc.eventType, tc.statusBefore, tc.statusAfter, tc.delta, got, tc.expected)
			}
		})
	}
}

// TestGoldenLowReputationCandidateVoting verifies that a LOW reputation
// supporter (score < 40) cannot vote in the CandidatePool — mirrors the
// Python reference model's weight gating in CandidatePool.vote.
//
// Scenario: 3 supporters, one of them LOW (score=30). The LOW supporter's
// vote is ignored, so support_count stays below threshold and the candidate
// never confirms.
func TestGoldenLowReputationCandidateVoting(t *testing.T) {
	pool := NewCandidatePool(DefaultCandidatePoolConfig())
	now := float64(time.Now().Unix())
	msgHash := "msg-low-rep"
	sender := "VEH-LOW-REP"

	// LOW supporter (score=30 → LIMITED, LOW level) — vote must be ignored.
	c := pool.Vote(msgHash, sender, "SUP-LOW", 30.0, now)
	if c.SupportCount != 0 {
		t.Errorf("LOW reputation supporter should not count: got support_count=%d, want 0", c.SupportCount)
	}
	if c.Status != "PENDING" {
		t.Errorf("LOW supporter vote: expected PENDING, got %s", c.Status)
	}

	// Add 2 ACTIVE supporters — still below threshold=3.
	c = pool.Vote(msgHash, sender, "SUP-A", 80.0, now)
	c = pool.Vote(msgHash, sender, "SUP-B", 80.0, now)
	if c.SupportCount != 2 {
		t.Errorf("after 2 ACTIVE votes: support_count=%d, want 2", c.SupportCount)
	}
	if c.Status != "PENDING" {
		t.Errorf("after 2 ACTIVE votes: expected PENDING, got %s", c.Status)
	}

	// A 3rd ACTIVE supporter reaches quorum → CONFIRMED.
	c = pool.Vote(msgHash, sender, "SUP-C", 80.0, now)
	if c.SupportCount != 3 {
		t.Errorf("after 3 ACTIVE votes: support_count=%d, want 3", c.SupportCount)
	}
	if c.Status != "CONFIRMED" {
		t.Errorf("after 3 ACTIVE votes: expected CONFIRMED, got %s", c.Status)
	}
	if c.ReasonCode != ReasonV2XThresholdConfirmed {
		t.Errorf("confirmed candidate reason_code: got %s, want %s", c.ReasonCode, ReasonV2XThresholdConfirmed)
	}
}

// TestGoldenBannedSubjectDenied verifies that a BANNED subject is hard-denied
// by TrustPolicy with SUBJECT_BANNED reason code, regardless of supporter
// reputation — mirrors the Python reference model's service_status gate.
func TestGoldenBannedSubjectDenied(t *testing.T) {
	pool := NewCandidatePool(DefaultCandidatePoolConfig())
	policy := NewTrustPolicy(pool)
	now := float64(time.Now().Unix())

	// BANNED subject — even with high supporter reputation.
	d := policy.Evaluate("VEH-BANNED", StatusBanned, 0.0, IdentityActive,
		"msg-banned-subject", "SUP-HIGH", 90.0, now)
	if d.Decision != "DENY" {
		t.Errorf("BANNED subject: decision=%s, want DENY", d.Decision)
	}
	if d.ReasonCode != ReasonSubjectBanned {
		t.Errorf("BANNED subject: reason_code=%s, want %s", d.ReasonCode, ReasonSubjectBanned)
	}
	if d.ReportEvent != "v2x_rejected" {
		t.Errorf("BANNED subject: report_event=%s, want v2x_rejected", d.ReportEvent)
	}
	// No candidate should be created for a denied subject.
	if d.Candidate != nil {
		t.Errorf("BANNED subject: expected nil candidate, got status=%s", d.Candidate.Status)
	}
}

// TestGoldenDuplicateSupportSourceIgnored verifies that a supporter voting
// twice on the same candidate is idempotent — the duplicate vote is ignored
// and support_count does not increase. Mirrors Python CandidatePool.vote dedup.
func TestGoldenDuplicateSupportSourceIgnored(t *testing.T) {
	pool := NewCandidatePool(DefaultCandidatePoolConfig())
	now := float64(time.Now().Unix())
	msgHash := "msg-dup"
	sender := "VEH-DUP"

	// First vote from SUP-DUP.
	c1 := pool.Vote(msgHash, sender, "SUP-DUP", 80.0, now)
	if c1.SupportCount != 1 {
		t.Errorf("first vote: support_count=%d, want 1", c1.SupportCount)
	}

	// Duplicate vote from the same supporter — must be ignored.
	c2 := pool.Vote(msgHash, sender, "SUP-DUP", 80.0, now)
	if c2.SupportCount != 1 {
		t.Errorf("duplicate vote: support_count=%d, want 1 (idempotent)", c2.SupportCount)
	}
	if c2.TotalWeight != 80.0 {
		t.Errorf("duplicate vote: total_weight=%.1f, want 80.0 (not double-counted)", c2.TotalWeight)
	}

	// A different supporter adds a second distinct vote.
	c3 := pool.Vote(msgHash, sender, "SUP-OTHER", 80.0, now)
	if c3.SupportCount != 2 {
		t.Errorf("after 2 distinct supporters: support_count=%d, want 2", c3.SupportCount)
	}
	if c3.TotalWeight != 160.0 {
		t.Errorf("after 2 distinct supporters: total_weight=%.1f, want 160.0", c3.TotalWeight)
	}
}
