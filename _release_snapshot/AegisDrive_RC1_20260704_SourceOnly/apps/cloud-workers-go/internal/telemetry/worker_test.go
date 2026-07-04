package telemetry

import (
	"strings"
	"testing"
	"time"

	"aegisdrive/cloud-workers-go/internal/bus"
	"aegisdrive/cloud-workers-go/internal/config"
)

// TestClassifyMessage verifies the classification matrix: GATEWAY_HEARTBEAT →
// HEARTBEAT, summary_type=ANOMALY (or anomaly flag) → ANOMALY, RISK_EVENT →
// RISK_EVENT, SUMMARY → SUMMARY, and everything else (raw BSM / sensor /
// TELEMETRY_BATCH with raw samples) → RAW_BSM. The classification is pure and
// does not require a live database.
func TestClassifyMessage(t *testing.T) {
	tests := []struct {
		name string
		tm   *telemetryMessage
		want string
	}{
		{
			name: "gateway heartbeat envelope",
			tm:   &telemetryMessage{EventType: "GATEWAY_HEARTBEAT", GatewayID: "gw-1"},
			want: ClassHeartbeat,
		},
		{
			name: "heartbeat summary_type",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", SummaryType: "HEARTBEAT"},
			want: ClassHeartbeat,
		},
		{
			name: "anomaly via summary_type",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", SummaryType: "ANOMALY"},
			want: ClassAnomaly,
		},
		{
			name: "anomaly via anomaly flag",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", AnomalyFlag: true},
			want: ClassAnomaly,
		},
		{
			name: "risk event via summary_type",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", SummaryType: "RISK_EVENT"},
			want: ClassRiskEvent,
		},
		{
			name: "risk event via risk_level > NONE",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", RiskLevel: "HIGH"},
			want: ClassRiskEvent,
		},
		{
			name: "summary via summary_type",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", SummaryType: "SUMMARY"},
			want: ClassSummary,
		},
		{
			name: "raw BSM via TELEMETRY_BATCH with no hints",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", VehicleID: "veh-1"},
			want: ClassRawBSM,
		},
		{
			name: "raw BSM via BSM event type",
			tm:   &telemetryMessage{EventType: "BSM", VehicleID: "veh-1"},
			want: ClassRawBSM,
		},
		{
			name: "raw BSM via SENSOR event type",
			tm:   &telemetryMessage{EventType: "SENSOR", VehicleID: "veh-1"},
			want: ClassRawBSM,
		},
		{
			name: "anomaly flag takes priority over risk_level",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", AnomalyFlag: true, RiskLevel: "HIGH"},
			want: ClassAnomaly,
		},
		{
			name: "risk_level NONE does not escalate",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", RiskLevel: "NONE"},
			want: ClassRawBSM,
		},
		{
			name: "nil message falls back to RAW_BSM",
			tm:   nil,
			want: ClassRawBSM,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ClassifyMessage(tt.tm)
			if got != tt.want {
				t.Errorf("ClassifyMessage() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestIsHighFrequencyTelemetry verifies that raw BSM / sensor readings are
// flagged high-frequency (aggregate only, do not store), while heartbeats,
// summaries, anomalies, and risk events are NOT high-frequency (stored).
func TestIsHighFrequencyTelemetry(t *testing.T) {
	tests := []struct {
		name string
		tm   *telemetryMessage
		want bool
	}{
		{
			name: "BSM event type is high-frequency",
			tm:   &telemetryMessage{EventType: "BSM"},
			want: true,
		},
		{
			name: "SENSOR event type is high-frequency",
			tm:   &telemetryMessage{EventType: "SENSOR"},
			want: true,
		},
		{
			name: "TELEMETRY_BATCH with raw samples is high-frequency",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", VehicleID: "veh-1"},
			want: true,
		},
		{
			name: "RAW_BSM summary_type is high-frequency",
			tm:   &telemetryMessage{EventType: "OTHER", SummaryType: "RAW_BSM"},
			want: true,
		},
		{
			name: "GATEWAY_HEARTBEAT is NOT high-frequency",
			tm:   &telemetryMessage{EventType: "GATEWAY_HEARTBEAT"},
			want: false,
		},
		{
			name: "SUMMARY payload is NOT high-frequency",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", SummaryType: "SUMMARY"},
			want: false,
		},
		{
			name: "ANOMALY payload is NOT high-frequency",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", SummaryType: "ANOMALY"},
			want: false,
		},
		{
			name: "RISK_EVENT payload is NOT high-frequency",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", SummaryType: "RISK_EVENT"},
			want: false,
		},
		{
			name: "anomaly flag makes TELEMETRY_BATCH NOT high-frequency",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", AnomalyFlag: true},
			want: false,
		},
		{
			name: "risk_level > NONE makes TELEMETRY_BATCH NOT high-frequency",
			tm:   &telemetryMessage{EventType: "TELEMETRY_BATCH", RiskLevel: "HIGH"},
			want: false,
		},
		{
			name: "nil message defaults to high-frequency (discard safely)",
			tm:   nil,
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsHighFrequencyTelemetry(tt.tm)
			if got != tt.want {
				t.Errorf("IsHighFrequencyTelemetry() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestRetryBackoff verifies the exponential backoff schedule matches the spec:
// 1m, 2m, 4m, 8m, 16m for retries 1..5 and a 60m fallback for any attempt
// beyond the schedule. This mirrors the anchor / v2x / digital-key schedule.
func TestRetryBackoff(t *testing.T) {
	tests := []struct {
		retryCount int
		expected   time.Duration
	}{
		{1, 1 * time.Minute},
		{2, 2 * time.Minute},
		{3, 4 * time.Minute},
		{4, 8 * time.Minute},
		{5, 16 * time.Minute},
		{0, 60 * time.Minute},  // below the schedule → fallback
		{6, 60 * time.Minute},  // beyond the schedule → fallback
		{99, 60 * time.Minute}, // well beyond the schedule → fallback
	}

	for _, tt := range tests {
		got := RetryBackoff(tt.retryCount)
		if got != tt.expected {
			t.Errorf("RetryBackoff(%d) = %v, want %v", tt.retryCount, got, tt.expected)
		}
	}

	// Verify the schedule is strictly monotonically increasing across the
	// defined retry band (1..5) so each retry waits longer than the previous.
	prev := time.Duration(0)
	for i := 1; i <= 5; i++ {
		got := RetryBackoff(i)
		if got <= prev {
			t.Errorf("RetryBackoff(%d) = %v not greater than previous %v", i, got, prev)
		}
		prev = got
	}
}

// TestStateTransitions documents the valid state transitions for a processed
// telemetry message. The pipeline is purely forward; any failure transitions
// to FAILED and the message is routed to the dead-letter stream. There is no
// in-process retry — the dead-letter stream is the terminal failure state.
func TestStateTransitions(t *testing.T) {
	type transition struct {
		from    string
		to      string
		trigger string
		failed  bool // whether `to` is the FAILED state
	}

	transitions := []transition{
		{"RAW_MESSAGE", "PARSING", "ProcessMessage entry", false},
		{"PARSING", "CLASSIFYING", "parseTelemetryMessage success", false},
		{"PARSING", "FAILED", "parse failure → dead-letter", true},
		{"CLASSIFYING", "AGGREGATING", "ClassifyMessage success", false},
		{"CLASSIFYING", "FAILED", "unknown classification → dead-letter", true},
		{"AGGREGATING", "PROCESSED", "handler success", false},
		{"AGGREGATING", "FAILED", "handler error → dead-letter", true},
	}

	// PROCESSED is the only terminal success state; FAILED is terminal (the
	// message is ACKed after being dead-lettered, so it is not redelivered).
	terminal := map[string]bool{"PROCESSED": true, "FAILED": true}
	for _, tr := range transitions {
		t.Logf("%s → %s (%s) failed=%v", tr.from, tr.to, tr.trigger, tr.failed)
		if terminal[tr.from] {
			t.Errorf("terminal state %s must not have an outgoing transition to %s", tr.from, tr.to)
		}
	}

	// High-frequency raw telemetry is NOT a failure: it transitions to
	// PROCESSED via the discard path (aggregate only, no per-message row).
	if ClassRawBSM == "" {
		t.Error("ClassRawBSM must be a non-empty classification bucket")
	}
}

// TestSummaryIdGeneration verifies the MakeSummaryID format. The id must be
// deterministic so INSERT ON DUPLICATE KEY UPDATE is a safe no-op when the
// same period for the same vehicle is re-processed (low-frequency aggregation).
func TestSummaryIdGeneration(t *testing.T) {
	periodStart := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		summaryType string
		vehicleID   string
		period      time.Time
		expected    string
	}{
		{SummaryTypeSummary, "veh-001", periodStart, "TELEMETRY-SUMMARY-veh-001-" + strconvItoa(periodStart.Unix())},
		{SummaryTypeAnomaly, "veh-001", periodStart, "TELEMETRY-ANOMALY-veh-001-" + strconvItoa(periodStart.Unix())},
		{SummaryTypeRiskEvent, "veh-001", periodStart, "TELEMETRY-RISK_EVENT-veh-001-" + strconvItoa(periodStart.Unix())},
		{SummaryTypeHeartbeat, "veh-001", periodStart, "TELEMETRY-HEARTBEAT-veh-001-" + strconvItoa(periodStart.Unix())},
	}

	for _, tt := range tests {
		got := MakeSummaryID(tt.summaryType, tt.vehicleID, tt.period)
		if got != tt.expected {
			t.Errorf("MakeSummaryID(%q,%q,%v) = %q, want %q",
				tt.summaryType, tt.vehicleID, tt.period, got, tt.expected)
		}
	}

	// Determinism: the same inputs must always produce the same summary_id.
	a := MakeSummaryID(SummaryTypeSummary, "veh-001", periodStart)
	b := MakeSummaryID(SummaryTypeSummary, "veh-001", periodStart)
	if a != b {
		t.Errorf("MakeSummaryID not deterministic: %q vs %q", a, b)
	}

	// Distinct periods must produce distinct summary_ids (different buckets).
	other := MakeSummaryID(SummaryTypeSummary, "veh-001", periodStart.Add(time.Minute))
	if a == other {
		t.Errorf("MakeSummaryID collided across periods: %q", a)
	}

	// Distinct vehicles must produce distinct summary_ids.
	otherVeh := MakeSummaryID(SummaryTypeSummary, "veh-002", periodStart)
	if a == otherVeh {
		t.Errorf("MakeSummaryID collided across vehicles: %q", a)
	}

	// Distinct summary types must produce distinct summary_ids.
	otherType := MakeSummaryID(SummaryTypeAnomaly, "veh-001", periodStart)
	if a == otherType {
		t.Errorf("MakeSummaryID collided across summary types: %q", a)
	}
}

// TestEvidenceIdGeneration verifies the MakeEvidenceID format is deterministic
// for the same payload and distinct for different payloads.
func TestEvidenceIdGeneration(t *testing.T) {
	a := MakeEvidenceID("ANOMALY", "veh-001", `{"speed":120}`)
	b := MakeEvidenceID("ANOMALY", "veh-001", `{"speed":120}`)
	if a != b {
		t.Errorf("MakeEvidenceID not deterministic for same payload: %q vs %q", a, b)
	}
	if !strings.HasPrefix(a, "EVID-TELEMETRY-ANOMALY-veh-001-") {
		t.Errorf("MakeEvidenceID unexpected prefix: %q", a)
	}

	c := MakeEvidenceID("ANOMALY", "veh-001", `{"speed":130}`)
	if a == c {
		t.Errorf("MakeEvidenceID collided across payloads: %q", a)
	}

	d := MakeEvidenceID("RISK_EVENT", "veh-001", `{"speed":120}`)
	if a == d {
		t.Errorf("MakeEvidenceID collided across prefixes: %q", a)
	}
}

// TestResolvePeriod verifies that explicit payload period bounds are honored
// and that missing bounds fall back to a 1-minute bucket around the envelope
// timestamp.
func TestResolvePeriod(t *testing.T) {
	// Explicit bounds are used as-is.
	tm := &telemetryMessage{
		PeriodStart: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC),
		PeriodEnd:   time.Date(2026, 7, 1, 12, 1, 0, 0, time.UTC),
	}
	ps, pe := resolvePeriod(tm)
	if !ps.Equal(tm.PeriodStart) || !pe.Equal(tm.PeriodEnd) {
		t.Errorf("resolvePeriod explicit bounds = (%v,%v), want (%v,%v)", ps, pe, tm.PeriodStart, tm.PeriodEnd)
	}

	// Missing bounds fall back to a 1-minute bucket around the timestamp.
	tm2 := &telemetryMessage{Timestamp: time.Date(2026, 7, 1, 12, 0, 30, 0, time.UTC).Unix()}
	ps2, pe2 := resolvePeriod(tm2)
	expectedStart := time.Unix(tm2.Timestamp, 0).UTC().Truncate(time.Minute)
	expectedEnd := expectedStart.Add(time.Minute)
	if !ps2.Equal(expectedStart) || !pe2.Equal(expectedEnd) {
		t.Errorf("resolvePeriod fallback = (%v,%v), want (%v,%v)", ps2, pe2, expectedStart, expectedEnd)
	}
	if pe2.Sub(ps2) != time.Minute {
		t.Errorf("resolvePeriod bucket size = %v, want 1m", pe2.Sub(ps2))
	}
}

// TestClassifyToSummaryType verifies the classification → summary_type
// resolution so telemetry_summaries.summary_type is always a known value.
func TestClassifyToSummaryType(t *testing.T) {
	tests := []struct {
		class string
		want  string
	}{
		{ClassHeartbeat, SummaryTypeHeartbeat},
		{ClassSummary, SummaryTypeSummary},
		{ClassAnomaly, SummaryTypeAnomaly},
		{ClassRiskEvent, SummaryTypeRiskEvent},
		{ClassRawBSM, "RAW_BSM"},
	}
	for _, tt := range tests {
		got := classifyToSummaryType(tt.class, &telemetryMessage{})
		if got != tt.want {
			t.Errorf("classifyToSummaryType(%q) = %q, want %q", tt.class, got, tt.want)
		}
	}
}

// TestRiskOrNone verifies the risk-level normalization helper.
func TestRiskOrNone(t *testing.T) {
	if got := riskOrNone(""); got != RiskLevelNone {
		t.Errorf("riskOrNone(\"\") = %q, want %q", got, RiskLevelNone)
	}
	if got := riskOrNone("high"); got != "HIGH" {
		t.Errorf("riskOrNone(\"high\") = %q, want HIGH", got)
	}
	if got := riskOrNone("HIGH"); got != "HIGH" {
		t.Errorf("riskOrNone(\"HIGH\") = %q, want HIGH", got)
	}
}

// TestNullableString verifies the nullable string helper.
func TestNullableString(t *testing.T) {
	if ns := nullableString(""); ns != nil {
		t.Error("empty string should return nil")
	}
	if ns := nullableString("hello"); ns != "hello" {
		t.Error("non-empty string should return itself")
	}
}

// strconvItoa is a tiny helper to avoid importing strconv just for one call.
func strconvItoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// TestParseTelemetryMessage_EnvelopeIdentityMismatch (P0-1) verifies that a
// telemetry payload whose vehicle_id differs from the envelope vehicle_id is
// rejected. Without this, a gateway with a valid HMAC could inject another
// vehicle's identity into telemetry/anomaly/risk events.
func newTestMessage(field, jsonStr string) bus.Message {
	return bus.Message{ID: "1-0", Fields: map[string]string{field: jsonStr}}
}

func TestParseTelemetryMessage_EnvelopeIdentityMismatch(t *testing.T) {
	// Build an envelope with a payload carrying a mismatched vehicle_id.
	payloadJSON := `{"vehicle_id":"VEH_OTHER","summary_type":"ANOMALY"}`
	envJSON := `{"envelope_version":"aegisdrive.vehicle.v1","vehicle_id":"VEH_001","gateway_id":"GW_001","event_type":"TELEMETRY_BATCH","payload":` + payloadJSON + `}`
	msg := newTestMessage("envelope", envJSON)
	_, err := parseTelemetryMessage(msg)
	if err == nil {
		t.Fatal("payload vehicle_id mismatch should be rejected")
	}
	if !strings.Contains(err.Error(), "vehicle_id") {
		t.Fatalf("expected error mentioning vehicle_id, got %q", err.Error())
	}
}

// TestParseTelemetryMessage_EnvelopeGatewayMismatch (P0-1) verifies that a
// telemetry payload whose gateway_id differs from the envelope is rejected.
func TestParseTelemetryMessage_EnvelopeGatewayMismatch(t *testing.T) {
	payloadJSON := `{"gateway_id":"GW_OTHER","summary_type":"SUMMARY"}`
	envJSON := `{"envelope_version":"aegisdrive.vehicle.v1","vehicle_id":"VEH_001","gateway_id":"GW_001","event_type":"TELEMETRY_BATCH","payload":` + payloadJSON + `}`
	msg := newTestMessage("envelope", envJSON)
	_, err := parseTelemetryMessage(msg)
	if err == nil {
		t.Fatal("payload gateway_id mismatch should be rejected")
	}
	if !strings.Contains(err.Error(), "gateway_id") {
		t.Fatalf("expected error mentioning gateway_id, got %q", err.Error())
	}
}

// TestParseTelemetryMessage_EnvelopeMatchingIdentity (P0-1 regression)
// verifies that a telemetry envelope whose payload identity matches the
// envelope still passes after the identity binding check.
func TestParseTelemetryMessage_EnvelopeMatchingIdentity(t *testing.T) {
	payloadJSON := `{"vehicle_id":"VEH_001","gateway_id":"GW_001","summary_type":"HEARTBEAT"}`
	envJSON := `{"envelope_version":"aegisdrive.vehicle.v1","vehicle_id":"VEH_001","gateway_id":"GW_001","event_type":"GATEWAY_HEARTBEAT","payload":` + payloadJSON + `}`
	msg := newTestMessage("envelope", envJSON)
	tm, err := parseTelemetryMessage(msg)
	if err != nil {
		t.Fatalf("matching identity should pass: %v", err)
	}
	if tm.VehicleID != "VEH_001" || tm.GatewayID != "GW_001" {
		t.Errorf("unexpected identity: vehicle=%s gateway=%s", tm.VehicleID, tm.GatewayID)
	}
}

// TestParseTelemetryMessage_EnvelopeNoIdentityInPayload (P0-1 regression)
// verifies that an envelope payload with no identity fields (e.g. a pure
// sensor reading) still passes — only non-empty mismatched fields are rejected.
func TestParseTelemetryMessage_EnvelopeNoIdentityInPayload(t *testing.T) {
	payloadJSON := `{"temperature":42.5,"rpm":3000}`
	envJSON := `{"envelope_version":"aegisdrive.vehicle.v1","vehicle_id":"VEH_001","gateway_id":"GW_001","event_type":"TELEMETRY_BATCH","payload":` + payloadJSON + `}`
	msg := newTestMessage("envelope", envJSON)
	tm, err := parseTelemetryMessage(msg)
	if err != nil {
		t.Fatalf("payload without identity fields should pass: %v", err)
	}
	if tm.VehicleID != "VEH_001" {
		t.Errorf("expected envelope vehicle_id VEH_001, got %s", tm.VehicleID)
	}
}
// TestVerifyBindingActiveQueryGates (P1-3) verifies the binding re-verification
// query has the load-bearing clauses: it joins vehicle_gateway_bindings with
// vehicles and gateways, filters by vehicle_id + gateway_id, and selects the
// status columns so the caller can reject non-ACTIVE / REVOKED bindings.
func TestVerifyBindingActiveQueryGates(t *testing.T) {
	q := verifyBindingActiveQuery
	mustContain := []string{
		"FROM vehicle_gateway_bindings",
		"JOIN vehicles",
		"JOIN gateways",
		"b.vehicle_id = ?",
		"b.gateway_id = ?",
		"b.status",
		"v.status",
		"g.status",
	}
	for _, want := range mustContain {
		if !strings.Contains(q, want) {
			t.Errorf("verifyBindingActiveQuery missing %q", want)
		}
	}
}

// TestCleanupExpiredSummariesQueryGates (P1-3) verifies the retention DELETE
// query has the correct structure: it deletes rows older than the retention
// period but preserves evidence-linked rows (evidence_id IS NOT NULL).
func TestCleanupExpiredSummariesQueryGates(t *testing.T) {
	q := cleanupExpiredSummariesQuery
	mustContain := []string{
		"DELETE FROM telemetry_summaries",
		"created_at < DATE_SUB(NOW(), INTERVAL ? DAY)",
		"evidence_id IS NULL",
	}
	for _, want := range mustContain {
		if !strings.Contains(q, want) {
			t.Errorf("cleanupExpiredSummariesQuery missing %q", want)
		}
	}
}

// TestTelemetryConfigRetentionDefaults (P1-3) verifies that NewTelemetryConfig
// sets sane defaults for the new retention / dedup fields.
func TestTelemetryConfigRetentionDefaults(t *testing.T) {
	cfg := NewTelemetryConfig(config.Config{})
	if cfg.HeartbeatDedupWindow <= 0 {
		t.Errorf("default HeartbeatDedupWindow = %v, want > 0", cfg.HeartbeatDedupWindow)
	}
	if cfg.RetentionDays <= 0 {
		t.Errorf("default RetentionDays = %d, want > 0", cfg.RetentionDays)
	}
	if cfg.RetentionSweepInterval <= 0 {
		t.Errorf("default RetentionSweepInterval = %v, want > 0", cfg.RetentionSweepInterval)
	}
}

// TestAnomalyEvidenceIncludesCategory (P1-3) verifies that the anomaly Evidence
// payload includes the required structured fields.
func TestAnomalyEvidenceIncludesCategory(t *testing.T) {
	src := workerSourceForTest
	requiredFields := []string{
		`"category":     "ANOMALY"`,
		`"vehicle_id":   tm.VehicleID`,
		`"gateway_id":   tm.GatewayID`,
		`"risk_level":   risk`,
	}
	for _, field := range requiredFields {
		if !strings.Contains(src, field) {
			t.Errorf("anomaly evidence payload missing field %q", field)
		}
	}
	if !strings.Contains(src, "telemetry.anomaly") {
		t.Error("anomaly evidence must use event_type=telemetry.anomaly")
	}
}

// TestRiskEventEvidenceIncludesCategory (P1-3) verifies that the risk_event
// Evidence payload includes the required structured fields.
func TestRiskEventEvidenceIncludesCategory(t *testing.T) {
	src := workerSourceForTest
	requiredFields := []string{
		`"category":     "RISK_EVENT"`,
		`"vehicle_id":   tm.VehicleID`,
		`"gateway_id":   tm.GatewayID`,
		`"risk_level":   risk`,
	}
	for _, field := range requiredFields {
		if !strings.Contains(src, field) {
			t.Errorf("risk_event evidence payload missing field %q", field)
		}
	}
	if !strings.Contains(src, "telemetry.risk_event") {
		t.Error("risk_event evidence must use event_type=telemetry.risk_event")
	}
}

// TestProcessMessageCallsVerifyBindingActive (P1-3) verifies that
// ProcessMessage calls verifyBindingActive before dispatching to handlers.
func TestProcessMessageCallsVerifyBindingActive(t *testing.T) {
	src := workerSourceForTest
	if !strings.Contains(src, "w.verifyBindingActive(ctx, tm)") {
		t.Error("ProcessMessage must call w.verifyBindingActive(ctx, tm)")
	}
}

// TestRunLoopCallsRetentionCleanup (P1-3) verifies that the Run loop calls
// cleanupExpiredSummaries periodically.
func TestRunLoopCallsRetentionCleanup(t *testing.T) {
	src := workerSourceForTest
	if !strings.Contains(src, "w.cleanupExpiredSummaries(ctx)") {
		t.Error("Run loop must call w.cleanupExpiredSummaries(ctx)")
	}
}

// TestHeartbeatDedupCheck (P1-3) verifies that processHeartbeat contains the
// dedup window check that skips redundant heartbeat UPDATEs.
func TestHeartbeatDedupCheck(t *testing.T) {
	src := workerSourceForTest
	if !strings.Contains(src, "HeartbeatDedupWindow") {
		t.Error("processHeartbeat must reference HeartbeatDedupWindow")
	}
	if !strings.Contains(src, "SELECT last_seen_at FROM gateways") {
		t.Error("processHeartbeat must query last_seen_at for dedup check")
	}
}
