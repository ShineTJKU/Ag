package statemachine

import (
	"sort"
	"testing"
)

// ============================================================================
// P2-3: Centralized state machine validation
// ============================================================================

// TestV2XEventTransitions verifies the v2x_events state machine matches the
// worker's CLAIMING -> PROCESSING -> PROCESSED pipeline with RETRYABLE_FAILED
// and FAILED terminal states.
func TestV2XEventTransitions(t *testing.T) {
	valid := []struct{ from, to string }{
		{"CLAIMING", "PROCESSING"},
		{"PROCESSING", "PROCESSED"},
		{"PROCESSING", "RETRYABLE_FAILED"},
		{"PROCESSING", "FAILED"},
		{"RETRYABLE_FAILED", "PROCESSING"},
		{"RETRYABLE_FAILED", "FAILED"},
	}
	for _, tr := range valid {
		if !IsValidTransition(DomainV2XEvent, tr.from, tr.to) {
			t.Errorf("V2X_EVENT %s -> %s should be valid", tr.from, tr.to)
		}
	}
	invalid := []struct{ from, to string }{
		{"PROCESSED", "PROCESSING"}, // terminal
		{"FAILED", "PROCESSING"},    // terminal
		{"PROCESSED", "FAILED"},     // terminal
		{"CLAIMING", "PROCESSED"},   // skip PROCESSING
		{"UNKNOWN", "PROCESSING"},   // unknown from
		{"PROCESSING", "UNKNOWN"},   // unknown to
	}
	for _, tr := range invalid {
		if IsValidTransition(DomainV2XEvent, tr.from, tr.to) {
			t.Errorf("V2X_EVENT %s -> %s should be INVALID", tr.from, tr.to)
		}
	}
}

// TestEvidenceEventTransitions verifies the evidence_events anchor_status
// state machine covers the full batching -> anchoring pipeline.
func TestEvidenceEventTransitions(t *testing.T) {
	valid := []struct{ from, to string }{
		{"UPLOADED", "BATCHING"},
		{"PENDING", "BATCHING"},
		{"LOCAL_ONLY", "BATCHING"},
		{"BATCHING", "BATCHED"},
		{"BATCHING", "UPLOADED"}, // stuck recovery
		{"BATCHED", "ANCHORING"},
		{"ANCHORING", "PENDING_RECEIPT"},
		{"ANCHORING", "ANCHORED"},
		{"ANCHORING", "FAILED"},
		{"PENDING_RECEIPT", "ANCHORED"},
		{"PENDING_RECEIPT", "FAILED"},
		{"RETRYABLE_FAILED", "ANCHORING"},
	}
	for _, tr := range valid {
		if !IsValidTransition(DomainEvidenceEvent, tr.from, tr.to) {
			t.Errorf("EVIDENCE_EVENT %s -> %s should be valid", tr.from, tr.to)
		}
	}
	// Terminal states.
	if IsValidTransition(DomainEvidenceEvent, "ANCHORED", "BATCHED") {
		t.Error("ANCHORED is terminal")
	}
	if IsValidTransition(DomainEvidenceEvent, "FAILED", "BATCHED") {
		t.Error("FAILED is terminal")
	}
}

// TestEvidenceBatchTransitions verifies the evidence_batches state machine.
func TestEvidenceBatchTransitions(t *testing.T) {
	valid := []struct{ from, to string }{
		{"BATCHED", "ANCHORING"},
		{"ANCHORING", "PENDING_RECEIPT"},
		{"ANCHORING", "ANCHORED"},
		{"ANCHORING", "FAILED"},
		{"ANCHORING", "RETRYABLE_FAILED"},
		{"PENDING_RECEIPT", "ANCHORED"},
		{"PENDING_RECEIPT", "FAILED"},
		{"RETRYABLE_FAILED", "ANCHORING"},
	}
	for _, tr := range valid {
		if !IsValidTransition(DomainEvidenceBatch, tr.from, tr.to) {
			t.Errorf("EVIDENCE_BATCH %s -> %s should be valid", tr.from, tr.to)
		}
	}
	if IsValidTransition(DomainEvidenceBatch, "ANCHORED", "BATCHED") {
		t.Error("ANCHORED batch is terminal")
	}
}

// TestOTACampaignTransitions verifies the OTA campaign lifecycle.
func TestOTACampaignTransitions(t *testing.T) {
	valid := []struct{ from, to string }{
		{"DRAFT", "PUBLISHED"},
		{"DRAFT", "ARCHIVED"},
		{"PUBLISHED", "STARTED"},
		{"PUBLISHED", "ARCHIVED"},
		{"STARTED", "COMPLETED"},
		{"STARTED", "STARTED_WITH_ERRORS"},
		{"STARTED", "ABORTED"},
		{"STARTED_WITH_ERRORS", "COMPLETED"},
		{"STARTED_WITH_ERRORS", "ABORTED"},
	}
	for _, tr := range valid {
		if !IsValidTransition(DomainOTACampaign, tr.from, tr.to) {
			t.Errorf("OTA_CAMPAIGN %s -> %s should be valid", tr.from, tr.to)
		}
	}
	if IsValidTransition(DomainOTACampaign, "COMPLETED", "STARTED") {
		t.Error("COMPLETED is terminal")
	}
}

// TestOTAAccessGrantTransitions verifies the OTA access grant lifecycle.
func TestOTAAccessGrantTransitions(t *testing.T) {
	valid := []struct{ from, to string }{
		{"ACTIVE", "USED"},
		{"ACTIVE", "EXPIRED"},
		{"ACTIVE", "REVOKED"},
		{"ACTIVE", "FAILED"},
		{"USED", "EXPIRED"},
		{"USED", "REVOKED"},
	}
	for _, tr := range valid {
		if !IsValidTransition(DomainOTAAccessGrant, tr.from, tr.to) {
			t.Errorf("OTA_ACCESS_GRANT %s -> %s should be valid", tr.from, tr.to)
		}
	}
	if IsValidTransition(DomainOTAAccessGrant, "EXPIRED", "ACTIVE") {
		t.Error("EXPIRED is terminal")
	}
	if IsValidTransition(DomainOTAAccessGrant, "REVOKED", "ACTIVE") {
		t.Error("REVOKED is terminal")
	}
}

// TestDigitalKeyAuthTransitions verifies the digital key authorization
// lifecycle including the PENDING -> ACTIVE -> EXPIRED/REVOKED path.
func TestDigitalKeyAuthTransitions(t *testing.T) {
	valid := []struct{ from, to string }{
		{"PENDING", "ACTIVE"},
		{"PENDING", "REVOKED"},
		{"ACTIVE", "SUSPENDED"},
		{"ACTIVE", "EXPIRED"},
		{"ACTIVE", "REVOKED"},
		{"SUSPENDED", "ACTIVE"},
		{"SUSPENDED", "REVOKED"},
	}
	for _, tr := range valid {
		if !IsValidTransition(DomainDigitalKeyAuth, tr.from, tr.to) {
			t.Errorf("DIGITAL_KEY_AUTH %s -> %s should be valid", tr.from, tr.to)
		}
	}
	if IsValidTransition(DomainDigitalKeyAuth, "EXPIRED", "ACTIVE") {
		t.Error("EXPIRED is terminal")
	}
}

// TestCommandTaskTransitions verifies the command task lifecycle.
func TestCommandTaskTransitions(t *testing.T) {
	valid := []struct{ from, to string }{
		{"PENDING", "DELIVERING"},
		{"DELIVERING", "DELIVERED"},
		{"DELIVERING", "FAILED"},
		{"DELIVERING", "TIMEOUT"},
		{"DELIVERED", "ACKED"},
		{"DELIVERED", "TIMEOUT"},
		{"TIMEOUT", "RETRYABLE_FAILED"},
		{"RETRYABLE_FAILED", "DELIVERING"},
		{"RETRYABLE_FAILED", "FAILED"},
	}
	for _, tr := range valid {
		if !IsValidTransition(DomainCommandTask, tr.from, tr.to) {
			t.Errorf("COMMAND_TASK %s -> %s should be valid", tr.from, tr.to)
		}
	}
	if IsValidTransition(DomainCommandTask, "ACKED", "DELIVERING") {
		t.Error("ACKED is terminal success")
	}
	if IsValidTransition(DomainCommandTask, "FAILED", "DELIVERING") {
		t.Error("FAILED is terminal")
	}
}

// TestTelemetryRetentionTransitions verifies the telemetry retention task.
func TestTelemetryRetentionTransitions(t *testing.T) {
	valid := []struct{ from, to string }{
		{"PENDING", "PROCESSING"},
		{"PROCESSING", "COMPLETED"},
		{"PROCESSING", "FAILED"},
	}
	for _, tr := range valid {
		if !IsValidTransition(DomainTelemetryRetion, tr.from, tr.to) {
			t.Errorf("TELEMETRY_RETENTION %s -> %s should be valid", tr.from, tr.to)
		}
	}
	if IsValidTransition(DomainTelemetryRetion, "COMPLETED", "PENDING") {
		t.Error("COMPLETED is terminal")
	}
}

// TestIsTerminal verifies IsTerminal correctly identifies terminal states
// across all domains.
func TestIsTerminal(t *testing.T) {
	terminalCases := []struct {
		domain Domain
		state  string
	}{
		{DomainV2XEvent, "PROCESSED"},
		{DomainV2XEvent, "FAILED"},
		{DomainEvidenceEvent, "ANCHORED"},
		{DomainEvidenceEvent, "FAILED"},
		{DomainEvidenceBatch, "ANCHORED"},
		{DomainEvidenceBatch, "FAILED"},
		{DomainOTACampaign, "COMPLETED"},
		{DomainOTACampaign, "ABORTED"},
		{DomainOTACampaign, "ARCHIVED"},
		{DomainOTAAccessGrant, "EXPIRED"},
		{DomainOTAAccessGrant, "REVOKED"},
		{DomainOTAAccessGrant, "FAILED"},
		{DomainDigitalKeyAuth, "EXPIRED"},
		{DomainDigitalKeyAuth, "REVOKED"},
		{DomainCommandTask, "ACKED"},
		{DomainCommandTask, "FAILED"},
		{DomainTelemetryRetion, "COMPLETED"},
		{DomainTelemetryRetion, "FAILED"},
	}
	for _, c := range terminalCases {
		if !IsTerminal(c.domain, c.state) {
			t.Errorf("%s %s should be terminal", c.domain, c.state)
		}
	}
	nonTerminalCases := []struct {
		domain Domain
		state  string
	}{
		{DomainV2XEvent, "CLAIMING"},
		{DomainV2XEvent, "PROCESSING"},
		{DomainV2XEvent, "RETRYABLE_FAILED"},
		{DomainEvidenceEvent, "BATCHED"},
		{DomainOTACampaign, "DRAFT"},
		{DomainOTAAccessGrant, "ACTIVE"},
		{DomainDigitalKeyAuth, "PENDING"},
		{DomainCommandTask, "PENDING"},
		{DomainTelemetryRetion, "PENDING"},
	}
	for _, c := range nonTerminalCases {
		if IsTerminal(c.domain, c.state) {
			t.Errorf("%s %s should NOT be terminal", c.domain, c.state)
		}
	}
	// Unknown domain/state returns false.
	if IsTerminal(Domain("UNKNOWN"), "X") {
		t.Error("unknown domain should not be terminal")
	}
}

// TestAllowedTargets verifies AllowedTargets returns the expected set.
func TestAllowedTargets(t *testing.T) {
	targets := AllowedTargets(DomainV2XEvent, "PROCESSING")
	sort.Strings(targets)
	expected := []string{"FAILED", "PROCESSED", "RETRYABLE_FAILED"}
	if len(targets) != len(expected) {
		t.Fatalf("PROCESSING targets = %v, want %v", targets, expected)
	}
	for i, want := range expected {
		if targets[i] != want {
			t.Errorf("PROCESSING targets[%d] = %q, want %q", i, targets[i], want)
		}
	}

	// Terminal state returns empty.
	if tgts := AllowedTargets(DomainV2XEvent, "PROCESSED"); len(tgts) != 0 {
		t.Errorf("PROCESSED targets = %v, want empty", tgts)
	}

	// Unknown returns nil.
	if tgts := AllowedTargets(Domain("UNKNOWN"), "X"); tgts != nil {
		t.Errorf("unknown domain targets = %v, want nil", tgts)
	}
}

// TestUnknownDomainFailClosed verifies an unknown domain fails closed
// (returns false) so a typo in the domain constant does not silently allow
// an illegal transition.
func TestUnknownDomainFailClosed(t *testing.T) {
	if IsValidTransition(Domain("TYPO"), "A", "B") {
		t.Error("unknown domain must fail closed (return false)")
	}
	if IsTerminal(Domain("TYPO"), "A") {
		t.Error("unknown domain must not be terminal")
	}
}
