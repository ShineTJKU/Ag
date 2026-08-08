package reputationsvc

import (
	_ "embed"
	"strings"
	"testing"
)

// reputationSource holds the source of service.go so tests can assert on the
// actual SQL strings, sentinel-error returns, and decision logic. The task
// environment has no live MySQL, so the assertions guard the SQL strings and
// code branches directly — matching the source-level assertion pattern used
// by otainstalltaskssvc/service_test.go.
//
//go:embed service.go
var reputationSource string

// TestApplyReputationEventUsesSelectForUpdate verifies that the score update
// uses SELECT ... FOR UPDATE inside a transaction (R6 fix: atomic update,
// no三步更新导致重试重复扣分).
func TestApplyReputationEventUsesSelectForUpdate(t *testing.T) {
	idx := strings.Index(reputationSource, "func (s *Service) ApplyReputationEvent(")
	if idx < 0 {
		t.Fatal("ApplyReputationEvent not found")
	}
	body := reputationSource[idx:]
	if end := strings.Index(body[1:], "\nfunc "); end >= 0 {
		body = body[:end+1]
	}

	if !strings.Contains(body, "FOR UPDATE") {
		t.Fatal("ApplyReputationEvent must SELECT ... FOR UPDATE on entity_reputation (R6 atomic update)")
	}
	if !strings.Contains(body, "BeginTx") {
		t.Fatal("ApplyReputationEvent must begin a transaction (R6 atomic update)")
	}
	if !strings.Contains(body, "tx.Commit()") {
		t.Fatal("ApplyReputationEvent must commit the transaction (R6 atomic update)")
	}
}

// TestApplyReputationEventUsesIdempotencyKey verifies that an idempotency_key
// is required and checked against the reputation_events UNIQUE constraint to
// prevent double-deduction on retry.
func TestApplyReputationEventUsesIdempotencyKey(t *testing.T) {
	idx := strings.Index(reputationSource, "func (s *Service) ApplyReputationEvent(")
	if idx < 0 {
		t.Fatal("ApplyReputationEvent not found")
	}
	body := reputationSource[idx:]
	if end := strings.Index(body[1:], "\nfunc "); end >= 0 {
		body = body[:end+1]
	}

	// Idempotency key must be required.
	if !strings.Contains(body, "in.IdempotencyKey == \"\"") {
		t.Fatal("ApplyReputationEvent must require idempotency_key")
	}
	// Existing event must be looked up by idempotency_key.
	if !strings.Contains(body, "WHERE idempotency_key = ?") {
		t.Fatal("ApplyReputationEvent must check existing event by idempotency_key")
	}
	// Duplicate must NOT change score (R6 retry safety).
	if !strings.Contains(body, "Idempotent duplicate") || !strings.Contains(body, "fetchState") {
		t.Fatal("ApplyReputationEvent must return current state without score change on duplicate")
	}
}

// TestApplyReputationEventWritesEvidence verifies that an evidence_event is
// written for every reputation transition (project_memory: critical business
// results must write evidence_events).
func TestApplyReputationEventWritesEvidence(t *testing.T) {
	idx := strings.Index(reputationSource, "func (s *Service) ApplyReputationEvent(")
	if idx < 0 {
		t.Fatal("ApplyReputationEvent not found")
	}
	body := reputationSource[idx:]
	if end := strings.Index(body[1:], "\nfunc "); end >= 0 {
		body = body[:end+1]
	}

	if !strings.Contains(body, "INSERT IGNORE INTO evidence_events") {
		t.Fatal("ApplyReputationEvent must write an evidence_event")
	}
	if !strings.Contains(body, "REPUTATION_EVENT_APPLIED") {
		t.Fatal("ApplyReputationEvent must use event_type=REPUTATION_EVENT_APPLIED")
	}
}

// TestInitialScoreIs50 verifies the initial score is 50.0 (project_memory
// constraint).
func TestInitialScoreIs50(t *testing.T) {
	if InitialScore != 50.0 {
		t.Fatalf("InitialScore must be 50.0, got %v", InitialScore)
	}
}

// TestScoreClampedToRange verifies that score is clamped to [0, 100].
func TestScoreClampedToRange(t *testing.T) {
	if clampScore(-5.0) != 0.0 {
		t.Fatal("clampScore(-5) must be 0")
	}
	if clampScore(150.0) != 100.0 {
		t.Fatal("clampScore(150) must be 100")
	}
	if clampScore(50.0) != 50.0 {
		t.Fatal("clampScore(50) must be 50")
	}
}

// TestComputeServiceStatusBuckets verifies the service_status mapping.
func TestComputeServiceStatusBuckets(t *testing.T) {
	cases := []struct {
		score    float64
		expected string
	}{
		{0, ServiceStatusBanned},
		{-5, ServiceStatusBanned},
		{1, ServiceStatusIsolated},
		{19.9, ServiceStatusIsolated},
		{20, ServiceStatusLimited},
		{39.9, ServiceStatusLimited},
		{40, ServiceStatusActiveWithMonitoring},
		{69.9, ServiceStatusActiveWithMonitoring},
		{70, ServiceStatusActive},
		{100, ServiceStatusActive},
	}
	for _, c := range cases {
		got := ComputeServiceStatus(c.score)
		if got != c.expected {
			t.Errorf("ComputeServiceStatus(%.2f) = %s; want %s", c.score, got, c.expected)
		}
	}
}

// TestComputeTrustLevelBuckets verifies the trust_level mapping.
func TestComputeTrustLevelBuckets(t *testing.T) {
	cases := []struct {
		score    float64
		expected string
	}{
		{80, TrustLevelTrusted},
		{100, TrustLevelTrusted},
		{50, TrustLevelNeutral},
		{79.9, TrustLevelNeutral},
		{20, TrustLevelSuspicious},
		{49.9, TrustLevelSuspicious},
		{0, TrustLevelBlocked},
		{19.9, TrustLevelBlocked},
	}
	for _, c := range cases {
		got := ComputeTrustLevel(c.score)
		if got != c.expected {
			t.Errorf("ComputeTrustLevel(%.2f) = %s; want %s", c.score, got, c.expected)
		}
	}
}

// TestListReputationEventsAnchoredHonesty verifies that ANCHORED is downgraded
// to PENDING_RECEIPT when tx_hash is empty or block_number <= 0 (project_memory
// ANCHORED honesty constraint).
func TestListReputationEventsAnchoredHonesty(t *testing.T) {
	idx := strings.Index(reputationSource, "func (s *Service) ListReputationEvents(")
	if idx < 0 {
		t.Fatal("ListReputationEvents not found")
	}
	body := reputationSource[idx:]
	if end := strings.Index(body[1:], "\nfunc "); end >= 0 {
		body = body[:end+1]
	}

	if !strings.Contains(body, "ANCHORED") || !strings.Contains(body, "PENDING_RECEIPT") {
		t.Fatal("ListReputationEvents must enforce ANCHORED honesty (downgrade to PENDING_RECEIPT when tx_hash/block_number missing)")
	}
	if !strings.Contains(body, "TxHash == \"\"") || !strings.Contains(body, "BlockNumber <= 0") {
		t.Fatal("ListReputationEvents must check both tx_hash and block_number for ANCHORED honesty")
	}
}

// TestGetCheckpointAnchoredHonesty verifies that GetCheckpoint also enforces
// ANCHORED honesty.
func TestGetCheckpointAnchoredHonesty(t *testing.T) {
	idx := strings.Index(reputationSource, "func (s *Service) GetCheckpoint(")
	if idx < 0 {
		t.Fatal("GetCheckpoint not found")
	}
	body := reputationSource[idx:]
	if end := strings.Index(body[1:], "\nfunc "); end >= 0 {
		body = body[:end+1]
	}

	if !strings.Contains(body, "ANCHORED") || !strings.Contains(body, "PENDING_RECEIPT") {
		t.Fatal("GetCheckpoint must enforce ANCHORED honesty")
	}
}

// TestCreateCheckpointDoesNotFabricateAnchor verifies that CreateCheckpoint
// does NOT fabricate ANCHORED — it must use PENDING_ANCHOR until the
// governance_anchor_outbox / evidence pipeline completes.
func TestCreateCheckpointDoesNotFabricateAnchor(t *testing.T) {
	idx := strings.Index(reputationSource, "func (s *Service) CreateCheckpoint(")
	if idx < 0 {
		t.Fatal("CreateCheckpoint not found")
	}
	body := reputationSource[idx:]
	if end := strings.Index(body[1:], "\nfunc "); end >= 0 {
		body = body[:end+1]
	}

	if !strings.Contains(body, "PENDING_ANCHOR") {
		t.Fatal("CreateCheckpoint must use anchor_status=PENDING_ANCHOR (no fabricated ANCHORED)")
	}
	// Must NOT insert a fake tx_hash/block_number.
	if strings.Contains(body, "tx_hash") && strings.Contains(body, "VALUES") &&
		strings.Contains(body, "'0x") {
		t.Fatal("CreateCheckpoint must NOT fabricate tx_hash")
	}
}
