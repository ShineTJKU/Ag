package v2x

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"aegisdrive/cloud-workers-go/internal/bus"
)

// simulateEvaluate replicates the evaluateTrust decision logic using the pure
// scoring functions, so the trust pipeline can be tested without a live
// database. It mirrors the sequence inside Worker.evaluateTrust: read current
// score → computeScoreDelta → clamp → ServiceStatusForScore → decisionForStatus.
func simulateEvaluate(currentScore float64, consecutiveRejected int, eventType string) (
	scoreBefore, scoreAfter float64,
	statusBefore, statusAfter, decision string,
	delta float64,
	emitTrustEvent bool,
) {
	scoreBefore = currentScore
	statusBefore = ServiceStatusForScore(scoreBefore)
	delta, _, _ = computeScoreDelta(eventType, consecutiveRejected)
	scoreAfter = clampScore(scoreBefore + delta)
	statusAfter = ServiceStatusForScore(scoreAfter)
	decision = decisionForStatus(statusAfter)
	emitTrustEvent = statusBefore != statusAfter || IsSevereEvent(eventType) || delta < -5
	return
}

// TestServiceStatusForScore verifies all five service permission levels match
// the Python ReputationScore._status_for_score boundaries.
func TestServiceStatusForScore(t *testing.T) {
	cases := []struct {
		score  float64
		expect string
	}{
		{0, StatusBanned},
		{-1, StatusBanned},
		{1, StatusIsolated},
		{19.99, StatusIsolated},
		{20, StatusLimited},
		{39.99, StatusLimited},
		{40, StatusActiveWithMonitoring},
		{69.99, StatusActiveWithMonitoring},
		{70, StatusActive},
		{100, StatusActive},
		{150, StatusActive}, // clamped conceptually, but status uses raw threshold
	}
	for _, c := range cases {
		if got := ServiceStatusForScore(c.score); got != c.expect {
			t.Errorf("ServiceStatusForScore(%.2f) = %q, want %q", c.score, got, c.expect)
		}
	}
}

// TestLevelForScore verifies the trust-level bands (HIGH/MEDIUM/LOW).
func TestLevelForScore(t *testing.T) {
	cases := []struct {
		score  float64
		expect string
	}{
		{70, "HIGH"},
		{100, "HIGH"},
		{40, "MEDIUM"},
		{69.99, "MEDIUM"},
		{0, "LOW"},
		{39.99, "LOW"},
	}
	for _, c := range cases {
		if got := LevelForScore(c.score); got != c.expect {
			t.Errorf("LevelForScore(%.2f) = %q, want %q", c.score, got, c.expect)
		}
	}
}

// TestEvaluateTrust_ActiveEntity verifies that an entity whose reputation is in
// the ACTIVE band produces an ALLOW decision for a positive event, and that the
// TrustEvent is not emitted when the status does not change.
func TestEvaluateTrust_ActiveEntity(t *testing.T) {
	scoreBefore, scoreAfter, statusBefore, statusAfter, decision, delta, emit := simulateEvaluate(80.0, 0, "BSM")
	if scoreBefore != 80.0 {
		t.Fatalf("score_before = %v, want 80.0", scoreBefore)
	}
	if statusBefore != StatusActive {
		t.Fatalf("status_before = %q, want ACTIVE", statusBefore)
	}
	if decision != "ALLOW" {
		t.Fatalf("decision = %q, want ALLOW", decision)
	}
	if delta != PositiveDelta {
		t.Fatalf("delta = %v, want %v", delta, PositiveDelta)
	}
	if scoreAfter != 80.5 {
		t.Fatalf("score_after = %v, want 80.5", scoreAfter)
	}
	if statusBefore != statusAfter {
		t.Fatalf("status changed unexpectedly: %q -> %q", statusBefore, statusAfter)
	}
	if emit {
		t.Fatalf("TrustEvent should not be emitted when status is unchanged for a positive event")
	}
}

// TestEvaluateTrust_ActiveWithMonitoringEntity verifies that an
// ACTIVE_WITH_MONITORING entity produces a CANDIDATE decision.
func TestEvaluateTrust_ActiveWithMonitoringEntity(t *testing.T) {
	_, _, statusBefore, _, decision, _, _ := simulateEvaluate(50.0, 0, "BSM")
	if statusBefore != StatusActiveWithMonitoring {
		t.Fatalf("status_before = %q, want ACTIVE_WITH_MONITORING", statusBefore)
	}
	if decision != "CANDIDATE" {
		t.Fatalf("decision = %q, want CANDIDATE", decision)
	}
}

// TestEvaluateTrust_BannedEntity verifies that a BANNED entity (score 0)
// produces a DENY decision.
func TestEvaluateTrust_BannedEntity(t *testing.T) {
	_, _, statusBefore, _, decision, _, _ := simulateEvaluate(0.0, 0, "BSM")
	if statusBefore != StatusBanned {
		t.Fatalf("status_before = %q, want BANNED", statusBefore)
	}
	if decision != "DENY" {
		t.Fatalf("decision = %q, want DENY", decision)
	}
}

// TestEvaluateTrust_IsolatedEntity verifies that an ISOLATED entity produces a
// DENY decision.
func TestEvaluateTrust_IsolatedEntity(t *testing.T) {
	_, _, statusBefore, _, decision, _, _ := simulateEvaluate(10.0, 0, "BSM")
	if statusBefore != StatusIsolated {
		t.Fatalf("status_before = %q, want ISOLATED", statusBefore)
	}
	if decision != "DENY" {
		t.Fatalf("decision = %q, want DENY", decision)
	}
}

// TestEvaluateTrust_LimitedEntity verifies that a LIMITED entity produces a
// CANDIDATE decision (observer-only participation).
func TestEvaluateTrust_LimitedEntity(t *testing.T) {
	_, _, statusBefore, _, decision, _, _ := simulateEvaluate(30.0, 0, "BSM")
	if statusBefore != StatusLimited {
		t.Fatalf("status_before = %q, want LIMITED", statusBefore)
	}
	if decision != "CANDIDATE" {
		t.Fatalf("decision = %q, want CANDIDATE", decision)
	}
}

// TestUpdateReputation_SevereViolation verifies that a severe event
// (spoofing) applies a -15.0 score delta and triggers a TrustEvent.
func TestUpdateReputation_SevereViolation(t *testing.T) {
	scoreBefore, scoreAfter, statusBefore, statusAfter, _, delta, emit := simulateEvaluate(50.0, 0, "spoofing")
	if delta != SevereNegativeDelta {
		t.Fatalf("delta = %v, want %v", delta, SevereNegativeDelta)
	}
	if scoreBefore != 50.0 {
		t.Fatalf("score_before = %v, want 50.0", scoreBefore)
	}
	if scoreAfter != 35.0 {
		t.Fatalf("score_after = %v, want 35.0", scoreAfter)
	}
	if statusBefore != StatusActiveWithMonitoring || statusAfter != StatusLimited {
		t.Fatalf("status transition = %q -> %q, want ACTIVE_WITH_MONITORING -> LIMITED", statusBefore, statusAfter)
	}
	if !emit {
		t.Fatalf("TrustEvent must be emitted for severe events")
	}
	if !IsSevereEvent("spoofing") {
		t.Fatalf("IsSevereEvent(spoofing) = false, want true")
	}
}

// TestUpdateReputation_SevereViolationAllTypes verifies every severe event
// type applies the -15.0 delta.
func TestUpdateReputation_SevereViolationAllTypes(t *testing.T) {
	severe := []string{"misbehavior", "false_report", "spoofing", "replay", "deception", "anomaly", "risk_escalation"}
	for _, et := range severe {
		if !IsSevereEvent(et) {
			t.Errorf("IsSevereEvent(%q) = false, want true", et)
		}
		delta, _, _ := computeScoreDelta(et, 0)
		if delta != SevereNegativeDelta {
			t.Errorf("computeScoreDelta(%q) delta = %v, want %v", et, delta, SevereNegativeDelta)
		}
	}
}

// TestUpdateReputation_ConsecutiveRejected verifies the consecutive
// v2x_rejected penalty ladder: -2.0 base, -2.0 extra at 3, -5.0 extra at 5.
func TestUpdateReputation_ConsecutiveRejected(t *testing.T) {
	// First rejection (consecutive becomes 1): base -2.0 only.
	delta, newCount, _ := computeScoreDelta("v2x_rejected", 0)
	if delta != LightNegativeDelta {
		t.Fatalf("1st rejected delta = %v, want %v", delta, LightNegativeDelta)
	}
	if newCount != 1 {
		t.Fatalf("1st rejected newCount = %d, want 1", newCount)
	}

	// Third rejection (consecutive becomes 3): base -2.0 + extra -2.0 = -4.0.
	delta, newCount, _ = computeScoreDelta("v2x_rejected", 2)
	if delta != -4.0 {
		t.Fatalf("3rd rejected delta = %v, want -4.0", delta)
	}
	if newCount != 3 {
		t.Fatalf("3rd rejected newCount = %d, want 3", newCount)
	}

	// Fifth rejection (consecutive becomes 5): base -2.0 + extra -5.0 = -7.0.
	delta, newCount, _ = computeScoreDelta("v2x_rejected", 4)
	if delta != -7.0 {
		t.Fatalf("5th rejected delta = %v, want -7.0", delta)
	}
	if newCount != 5 {
		t.Fatalf("5th rejected newCount = %d, want 5", newCount)
	}

	// A consecutive-rejected delta of -7 is below -5, so a TrustEvent is emitted.
	_, _, _, _, _, _, emit := simulateEvaluate(50.0, 4, "v2x_rejected")
	if !emit {
		t.Fatalf("TrustEvent should be emitted when delta < -5")
	}
}

// TestUpdateReputation_PositiveResetsConsecutive verifies that a positive
// event resets the consecutive rejected counter to 0.
func TestUpdateReputation_PositiveResetsConsecutive(t *testing.T) {
	delta, newCount, _ := computeScoreDelta("BSM", 4)
	if delta != PositiveDelta {
		t.Fatalf("positive delta = %v, want %v", delta, PositiveDelta)
	}
	if newCount != 0 {
		t.Fatalf("positive newCount = %d, want 0 (reset)", newCount)
	}
}

// TestUpdateReputation_UnknownEvent verifies the unknown-event delta.
func TestUpdateReputation_UnknownEvent(t *testing.T) {
	delta, newCount, _ := computeScoreDelta("totally_unknown_type", 2)
	if delta != UnknownDelta {
		t.Fatalf("unknown delta = %v, want %v", delta, UnknownDelta)
	}
	if newCount != 2 {
		t.Fatalf("unknown newCount = %d, want 2 (unchanged)", newCount)
	}
}

// TestRetryBackoff verifies the exponential backoff schedule matches the
// anchor worker (1m, 2m, 4m, 8m, 16m, then 60m).
func TestRetryBackoff(t *testing.T) {
	cases := []struct {
		retry int
		want  time.Duration
	}{
		{1, 1 * time.Minute},
		{2, 2 * time.Minute},
		{3, 4 * time.Minute},
		{4, 8 * time.Minute},
		{5, 16 * time.Minute},
		{6, 60 * time.Minute},
		{99, 60 * time.Minute},
	}
	for _, c := range cases {
		if got := RetryBackoff(c.retry); got != c.want {
			t.Errorf("RetryBackoff(%d) = %v, want %v", c.retry, got, c.want)
		}
	}
}

// TestStateTransitions documents the valid state transitions for v2x_events
// rows and asserts the terminal states cannot re-enter the pipeline.
func TestStateTransitions(t *testing.T) {
	// Valid forward transitions.
	valid := map[string]string{
		StateClaiming:        StateProcessing,
		StateProcessing:      StateProcessed,
		StateRetryableFailed: StateProcessing,
	}
	for from, to := range valid {
		if !isValidTransition(from, to) {
			t.Errorf("transition %s -> %s should be valid", from, to)
		}
	}

	// Terminal / failure transitions.
	if !isValidTransition(StateProcessing, StateRetryableFailed) {
		t.Errorf("transition PROCESSING -> RETRYABLE_FAILED should be valid")
	}
	if !isValidTransition(StateRetryableFailed, StateFailed) {
		t.Errorf("transition RETRYABLE_FAILED -> FAILED should be valid (max retries)")
	}

	// PROCESSED and FAILED are terminal.
	if isValidTransition(StateProcessed, StateProcessing) {
		t.Errorf("PROCESSED is terminal and must not transition out")
	}
	if isValidTransition(StateFailed, StateProcessing) {
		t.Errorf("FAILED is terminal and must not transition out")
	}
}

// isValidTransition encodes the state machine:
//
//	CLAIMING → PROCESSING → PROCESSED (terminal)
//	    ↓         ↓
//	RETRYABLE_FAILED → PROCESSING (retry)
//	    ↓
//	FAILED (terminal)
func isValidTransition(from, to string) bool {
	switch from {
	case StateClaiming:
		return to == StateProcessing
	case StateProcessing:
		return to == StateProcessed || to == StateRetryableFailed || to == StateFailed
	case StateRetryableFailed:
		return to == StateProcessing || to == StateFailed
	case StateProcessed, StateFailed:
		return false
	default:
		return false
	}
}

// TestParseV2XEvent_Body verifies parsing a `body`-shaped stream message.
func TestParseV2XEvent_Body(t *testing.T) {
	ev := v2xEvent{
		EventID:   "EVT-1",
		SourceID:  "VIN-001",
		EventType: "BSM",
		VehicleID: "VIN-001",
	}
	body, _ := json.Marshal(ev)
	msg := bus.Message{ID: "1-0", Fields: map[string]string{"body": string(body)}}
	parsed, err := parseV2XEvent(msg)
	if err != nil {
		t.Fatalf("parseV2XEvent failed: %v", err)
	}
	if parsed.EventID != "EVT-1" || parsed.SourceID != "VIN-001" || parsed.EventType != "BSM" {
		t.Fatalf("unexpected parsed event: %+v", parsed)
	}
}

// TestParseV2XEvent_Envelope verifies parsing an `envelope`-shaped stream
// message where identity fields are overlaid from the envelope header.
func TestParseV2XEvent_Envelope(t *testing.T) {
	payload := v2xEvent{EventID: "EVT-2", SourceID: "VIN-002", EventType: "spoofing"}
	payloadJSON, _ := json.Marshal(payload)
	env := ingressEnvelope{
		EnvelopeVersion: "aegisdrive.vehicle.v1",
		VehicleID:       "VIN-002",
		GatewayID:       "GW-002",
		EventType:       "V2X_DECISION",
		Payload:         payloadJSON,
	}
	envJSON, _ := json.Marshal(env)
	msg := bus.Message{ID: "1-0", Fields: map[string]string{"envelope": string(envJSON)}}
	parsed, err := parseV2XEvent(msg)
	if err != nil {
		t.Fatalf("parseV2XEvent failed: %v", err)
	}
	if parsed.EventID != "EVT-2" || parsed.SourceID != "VIN-002" {
		t.Fatalf("unexpected parsed event: %+v", parsed)
	}
	if parsed.VehicleID != "VIN-002" || parsed.GatewayID != "GW-002" {
		t.Fatalf("envelope identity not overlaid: %+v", parsed)
	}
}

// TestParseV2XEvent_MissingFields verifies that messages missing required
// fields are rejected with a descriptive error.
func TestParseV2XEvent_MissingFields(t *testing.T) {
	msg := bus.Message{ID: "1-0", Fields: map[string]string{"body": `{"event_id":"EVT-3"}`}}
	_, err := parseV2XEvent(msg)
	if err == nil {
		t.Fatal("expected error for missing source_id, got nil")
	}
	if !strings.Contains(err.Error(), "source_id") {
		t.Fatalf("expected error to mention source_id, got %q", err.Error())
	}
}

// TestParseV2XEvent_EmptyMessage verifies that an empty message is rejected.
func TestParseV2XEvent_EmptyMessage(t *testing.T) {
	msg := bus.Message{ID: "1-0", Fields: map[string]string{}}
	_, err := parseV2XEvent(msg)
	if err == nil {
		t.Fatal("expected error for empty message, got nil")
	}
	if !strings.Contains(err.Error(), "empty body") {
		t.Fatalf("expected error to mention empty body, got %q", err.Error())
	}
}

// TestParseV2XEvent_EnvelopeVehicleIDMismatch (P0-1) verifies that a payload
// vehicle_id differing from the envelope vehicle_id is rejected. Without this
// check, a gateway with a valid HMAC could inject another vehicle's identity
// into the payload to pollute its V2X reputation.
func TestParseV2XEvent_EnvelopeVehicleIDMismatch(t *testing.T) {
	payload := v2xEvent{
		EventID:   "EVT-SPOOF-V",
		SourceID:  "VIN-001",
		EventType: "BSM",
		VehicleID: "VIN-OTHER", // forged
	}
	payloadJSON, _ := json.Marshal(payload)
	env := ingressEnvelope{
		EnvelopeVersion: "aegisdrive.vehicle.v1",
		VehicleID:       "VIN-001",
		GatewayID:       "GW-001",
		EventType:       "V2X_DECISION",
		Payload:         payloadJSON,
	}
	envJSON, _ := json.Marshal(env)
	msg := bus.Message{ID: "1-0", Fields: map[string]string{"envelope": string(envJSON)}}
	_, err := parseV2XEvent(msg)
	if err == nil {
		t.Fatal("payload vehicle_id mismatch should be rejected")
	}
	if !strings.Contains(err.Error(), "vehicle_id") {
		t.Fatalf("expected error to mention vehicle_id, got %q", err.Error())
	}
}

// TestParseV2XEvent_EnvelopeGatewayIDMismatch (P0-1) verifies that a payload
// gateway_id differing from the envelope gateway_id is rejected.
func TestParseV2XEvent_EnvelopeGatewayIDMismatch(t *testing.T) {
	payload := v2xEvent{
		EventID:   "EVT-SPOOF-G",
		SourceID:  "VIN-001",
		EventType: "BSM",
		GatewayID: "GW-OTHER", // forged
	}
	payloadJSON, _ := json.Marshal(payload)
	env := ingressEnvelope{
		EnvelopeVersion: "aegisdrive.vehicle.v1",
		VehicleID:       "VIN-001",
		GatewayID:       "GW-001",
		EventType:       "V2X_DECISION",
		Payload:         payloadJSON,
	}
	envJSON, _ := json.Marshal(env)
	msg := bus.Message{ID: "1-0", Fields: map[string]string{"envelope": string(envJSON)}}
	_, err := parseV2XEvent(msg)
	if err == nil {
		t.Fatal("payload gateway_id mismatch should be rejected")
	}
	if !strings.Contains(err.Error(), "gateway_id") {
		t.Fatalf("expected error to mention gateway_id, got %q", err.Error())
	}
}

// TestParseV2XEvent_EnvelopeSourceIDSpoof (P0-1) verifies that a payload
// source_id differing from the envelope vehicle_id is rejected. This closes
// the V2X reputation pollution vector where a malicious gateway injects
// another vehicle's source_id to manipulate its reputation score.
func TestParseV2XEvent_EnvelopeSourceIDSpoof(t *testing.T) {
	payload := v2xEvent{
		EventID:   "EVT-SPOOF-S",
		SourceID:  "VIN-OTHER", // forged — targets another vehicle's reputation
		EventType: "spoofing",
	}
	payloadJSON, _ := json.Marshal(payload)
	env := ingressEnvelope{
		EnvelopeVersion: "aegisdrive.vehicle.v1",
		VehicleID:       "VIN-001",
		GatewayID:       "GW-001",
		EventType:       "V2X_DECISION",
		Payload:         payloadJSON,
	}
	envJSON, _ := json.Marshal(env)
	msg := bus.Message{ID: "1-0", Fields: map[string]string{"envelope": string(envJSON)}}
	_, err := parseV2XEvent(msg)
	if err == nil {
		t.Fatal("payload source_id spoof should be rejected")
	}
	if !strings.Contains(err.Error(), "source_id") {
		t.Fatalf("expected error to mention source_id, got %q", err.Error())
	}
}

// TestParseV2XEvent_EnvelopeMatchingIdentity (P0-1 regression) verifies that
// a legitimate event whose payload identity matches the envelope still passes
// after the identity binding check is added.
func TestParseV2XEvent_EnvelopeMatchingIdentity(t *testing.T) {
	payload := v2xEvent{
		EventID:   "EVT-OK",
		SourceID:  "VIN-001",
		EventType: "BSM",
		VehicleID: "VIN-001",
		GatewayID: "GW-001",
	}
	payloadJSON, _ := json.Marshal(payload)
	env := ingressEnvelope{
		EnvelopeVersion: "aegisdrive.vehicle.v1",
		VehicleID:       "VIN-001",
		GatewayID:       "GW-001",
		EventType:       "V2X_DECISION",
		Payload:         payloadJSON,
	}
	envJSON, _ := json.Marshal(env)
	msg := bus.Message{ID: "1-0", Fields: map[string]string{"envelope": string(envJSON)}}
	parsed, err := parseV2XEvent(msg)
	if err != nil {
		t.Fatalf("matching identity should pass: %v", err)
	}
	if parsed.SourceID != "VIN-001" {
		t.Errorf("expected source_id VIN-001, got %s", parsed.SourceID)
	}
}

// TestTrustEventEvidencePayload verifies the evidence payload shape and the
// risk_level escalation for severe deltas.
func TestTrustEventEvidencePayload(t *testing.T) {
	te := &TrustEvent{
		EventID:    "TE-abc",
		EntityID:   "VIN-001",
		EventType:  "spoofing",
		ScoreDelta: -15.0,
	}
	payload := te.ToEvidencePayload()
	if payload["event_type"] != "V2X_TRUST_EVENT" {
		t.Errorf("payload event_type = %v, want V2X_TRUST_EVENT", payload["event_type"])
	}
	if payload["risk_level"] != "HIGH" {
		t.Errorf("payload risk_level = %v, want HIGH for delta < -10", payload["risk_level"])
	}
	if payload["trust_event_id"] != "TE-abc" {
		t.Errorf("payload trust_event_id = %v, want TE-abc", payload["trust_event_id"])
	}

	// A mild negative delta should produce MEDIUM risk.
	te2 := &TrustEvent{ScoreDelta: -2.0}
	if te2.ToEvidencePayload()["risk_level"] != "MEDIUM" {
		t.Errorf("expected MEDIUM risk for delta -2.0")
	}
}

// TestNewTrustEventID verifies the TrustEvent ID format (TE- prefix + hex).
func TestNewTrustEventID(t *testing.T) {
	id := newTrustEventID()
	if !strings.HasPrefix(id, "TE-") {
		t.Fatalf("id = %q, want TE- prefix", id)
	}
	if len(id) != len("TE-")+16 {
		t.Fatalf("id = %q, want 16 hex chars after prefix", id)
	}
}

// TestClampScore verifies score bounding.
func TestClampScore(t *testing.T) {
	if got := clampScore(150); got != MaxScore {
		t.Errorf("clampScore(150) = %v, want %v", got, MaxScore)
	}
	if got := clampScore(-10); got != MinScore {
		t.Errorf("clampScore(-10) = %v, want %v", got, MinScore)
	}
	if got := clampScore(50); got != 50 {
		t.Errorf("clampScore(50) = %v, want 50", got)
	}
}

// TestDecisionForStatus verifies the decision mapping for every status.
func TestDecisionForStatus(t *testing.T) {
	cases := []struct {
		status string
		want   string
	}{
		{StatusActive, "ALLOW"},
		{StatusActiveWithMonitoring, "CANDIDATE"},
		{StatusLimited, "CANDIDATE"},
		{StatusIsolated, "DENY"},
		{StatusBanned, "DENY"},
	}
	for _, c := range cases {
		if got := decisionForStatus(c.status); got != c.want {
			t.Errorf("decisionForStatus(%q) = %q, want %q", c.status, got, c.want)
		}
	}
}
