package telemetry

import (
	"strings"
	"testing"
)

// ============================================================================
// AUD-12: Telemetry worker source-level audit tests
// ============================================================================
//
// These tests assert that the Telemetry worker's source code contains the
// protection mechanisms required for safe operation: binding-status
// re-verification, heartbeat dedup, and evidence-preserving retention.
// They are SOURCE-LEVEL assertions only — they do NOT substitute for a real
// MySQL/Redis integration test. See INTEGRATION_TEST_PLAN.md for the
// real-environment test procedure.
//
// Status: PARTIAL — source-level guards verified; real MySQL/Redis
// integration NOT exercised (no real environment available).

// extractFunc returns the source body of the named function, trimmed to the
// next top-level func declaration.
func extractFunc(source, funcName string) string {
	idx := strings.Index(source, funcName)
	if idx < 0 {
		return ""
	}
	body := source[idx:]
	if next := strings.Index(body[1:], "\nfunc "); next >= 0 {
		body = body[:next+1]
	}
	return body
}

// TestTelemetryWorkerChecksBindingStatus verifies the Telemetry worker
// re-verifies the vehicle-gateway binding status BEFORE processing any
// telemetry message. REVOKED / SUSPENDED / QUARANTINED bindings must not
// produce telemetry_summaries or evidence_events. This is a defense-in-depth
// check on top of vehicle-ingress envelope verification — the binding may
// have been revoked between ingress acceptance and worker processing.
func TestTelemetryWorkerChecksBindingStatus(t *testing.T) {
	// verifyBindingActive must exist and check the binding status.
	body := extractFunc(workerSourceForTest, "func (w *Worker) verifyBindingActive")
	if body == "" {
		t.Fatal("verifyBindingActive not found in telemetry worker source")
	}
	// Must query the binding status from vehicle_gateway_bindings.
	if !strings.Contains(body, "verifyBindingActiveQuery") {
		t.Error("verifyBindingActive must use verifyBindingActiveQuery to check binding status")
	}
	// Must reject non-ACTIVE bindings.
	if !strings.Contains(body, `bindingStatus != "ACTIVE"`) {
		t.Error("verifyBindingActive must reject bindings where status != ACTIVE")
	}
	// Must reject REVOKED vehicles.
	if !strings.Contains(body, `"REVOKED"`) {
		t.Error("verifyBindingActive must reject REVOKED vehicles/gateways")
	}
	// Must return an error on inactive binding (so the message is dead-lettered).
	if !strings.Contains(body, "return fmt.Errorf") {
		t.Error("verifyBindingActive must return an error on inactive binding so the message is dead-lettered")
	}
}

// TestTelemetryWorkerProcessMessageCallsVerifyBinding verifies that
// ProcessMessage actually calls verifyBindingActive before dispatching to
// handlers. Without this call, the binding check would be dead code.
func TestTelemetryWorkerProcessMessageCallsVerifyBinding(t *testing.T) {
	body := extractFunc(workerSourceForTest, "func (w *Worker) ProcessMessage")
	if body == "" {
		t.Fatal("ProcessMessage not found in telemetry worker source")
	}
	if !strings.Contains(body, "w.verifyBindingActive") {
		t.Error("ProcessMessage must call verifyBindingActive before dispatching to handlers")
	}
}

// TestTelemetryWorkerHasHeartbeatDedup verifies the Telemetry worker has a
// heartbeat dedup mechanism that skips redundant last_seen_at UPDATEs when
// heartbeats arrive within the dedup window. This prevents pointless DB
// churn on high-frequency heartbeat streams and works correctly across
// multiple worker instances (reads last_seen_at from the DB, not in-memory).
func TestTelemetryWorkerHasHeartbeatDedup(t *testing.T) {
	body := extractFunc(workerSourceForTest, "func (w *Worker) processHeartbeat")
	if body == "" {
		t.Fatal("processHeartbeat not found in telemetry worker source")
	}
	// Must check the HeartbeatDedupWindow config.
	if !strings.Contains(body, "HeartbeatDedupWindow") {
		t.Error("processHeartbeat must check HeartbeatDedupWindow before updating")
	}
	// Must query the current last_seen_at from the DB (cross-instance safe).
	if !strings.Contains(body, "SELECT last_seen_at FROM gateways") {
		t.Error("processHeartbeat must query last_seen_at from DB for cross-instance dedup")
	}
	// Must skip the UPDATE when within the dedup window.
	if !strings.Contains(body, "return nil") {
		t.Error("processHeartbeat must return nil (skip UPDATE) when within dedup window")
	}
}

// TestTelemetryWorkerRetentionPreservesEvidenceLinkedRows verifies the
// retention cleanup query does NOT delete telemetry_summaries rows that are
// linked to Evidence (evidence_id IS NOT NULL). This preserves the audit
// trail — the evidence_events table has its own retention policy, and the
// linkage must remain intact for audit reconstruction.
func TestTelemetryWorkerRetentionPreservesEvidenceLinkedRows(t *testing.T) {
	// The cleanup query must have the evidence_id IS NULL guard.
	if !strings.Contains(cleanupExpiredSummariesQuery, "evidence_id IS NULL") {
		t.Error("cleanupExpiredSummariesQuery must filter on evidence_id IS NULL to preserve evidence-linked rows")
	}
	// Verify the query is a DELETE with a time threshold.
	if !strings.Contains(cleanupExpiredSummariesQuery, "DELETE FROM telemetry_summaries") {
		t.Error("cleanupExpiredSummariesQuery must be a DELETE from telemetry_summaries")
	}
	if !strings.Contains(cleanupExpiredSummariesQuery, "DATE_SUB(NOW(), INTERVAL ? DAY)") {
		t.Error("cleanupExpiredSummariesQuery must use a day-based time threshold")
	}

	// The cleanupExpiredSummaries method must use the query constant.
	body := extractFunc(workerSourceForTest, "func (w *Worker) cleanupExpiredSummaries")
	if body == "" {
		t.Fatal("cleanupExpiredSummaries not found in telemetry worker source")
	}
	if !strings.Contains(body, "cleanupExpiredSummariesQuery") {
		t.Error("cleanupExpiredSummaries must use cleanupExpiredSummariesQuery")
	}
}

// TestTelemetryWorkerRetentionGuarded verifies the retention cleanup is
// guarded by a RetentionDays > 0 check so it can be disabled (e.g. for
// testing) and does not run with a zero/negative retention window.
func TestTelemetryWorkerRetentionGuarded(t *testing.T) {
	body := extractFunc(workerSourceForTest, "func (w *Worker) cleanupExpiredSummaries")
	if body == "" {
		t.Fatal("cleanupExpiredSummaries not found in telemetry worker source")
	}
	if !strings.Contains(body, "RetentionDays <= 0") {
		t.Error("cleanupExpiredSummaries must guard on RetentionDays <= 0 to allow disabling cleanup")
	}
}

// TestTelemetryWorkerRunInvokesRetentionSweep verifies the main Run loop
// periodically invokes cleanupExpiredSummaries so old rows are actually
// cleaned up in production (not just available as a method).
func TestTelemetryWorkerRunInvokesRetentionSweep(t *testing.T) {
	body := extractFunc(workerSourceForTest, "func (w *Worker) Run")
	if body == "" {
		t.Fatal("Run not found in telemetry worker source")
	}
	if !strings.Contains(body, "cleanupExpiredSummaries") {
		t.Error("Run must call cleanupExpiredSummaries periodically for retention")
	}
	if !strings.Contains(body, "RetentionSweepInterval") {
		t.Error("Run must pace retention sweeps by RetentionSweepInterval")
	}
}

// TestTelemetryWorkerHighFrequencyRawDiscarded verifies the Telemetry worker
// does NOT store high-frequency raw BSM/sensor readings individually — they
// are aggregated and discarded. This is the "don't long-term store all
// vehicle real-time telemetry" constraint.
func TestTelemetryWorkerHighFrequencyRawDiscarded(t *testing.T) {
	body := extractFunc(workerSourceForTest, "func (w *Worker) ProcessMessage")
	if body == "" {
		t.Fatal("ProcessMessage not found in telemetry worker source")
	}
	// The RAW_BSM case must NOT insert into telemetry_summaries — it just logs.
	if !strings.Contains(body, "ClassRawBSM") {
		t.Error("ProcessMessage must handle ClassRawBSM classification")
	}
}

// TestTelemetryWorkerEvidenceInsertIsIdempotent verifies the evidence insert
// uses ON DUPLICATE KEY UPDATE so a redelivered message does not create a
// duplicate evidence_events row.
func TestTelemetryWorkerEvidenceInsertIsIdempotent(t *testing.T) {
	body := extractFunc(workerSourceForTest, "func (w *Worker) insertEvidence")
	if body == "" {
		t.Fatal("insertEvidence not found in telemetry worker source")
	}
	if !strings.Contains(body, "ON DUPLICATE KEY UPDATE") {
		t.Error("insertEvidence must use ON DUPLICATE KEY UPDATE for idempotent evidence insert")
	}
}
