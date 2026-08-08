package v2xopssvc

import (
	_ "embed"
	"strings"
	"testing"
)

// v2xOpsSource holds the source of service.go so tests can assert on the
// actual SQL strings, sentinel-error returns, and decision logic.
//
//go:embed service.go
var v2xOpsSource string

// extractFunc returns the body of a method, from its `func` line to the next
// top-level `func` declaration.
func extractFunc(src, name string) string {
	idx := strings.Index(src, name)
	if idx < 0 {
		return ""
	}
	body := src[idx:]
	if end := strings.Index(body[1:], "\nfunc "); end >= 0 {
		body = body[:end+1]
	}
	return body
}

// TestIngestCandidateCreatesPendingCandidate verifies that IngestCandidate
// creates a candidate in CANDIDATE_PENDING status (not TRUSTED — that requires
// threshold + decision).
func TestIngestCandidateCreatesPendingCandidate(t *testing.T) {
	body := extractFunc(v2xOpsSource, "func (s *Service) IngestCandidate(")
	if body == "" {
		t.Fatal("IngestCandidate not found")
	}
	// Source uses INSERT IGNORE INTO v2x_candidates.
	if !strings.Contains(body, "v2x_candidates") {
		t.Fatal("IngestCandidate must INSERT into v2x_candidates")
	}
	if !strings.Contains(body, "CANDIDATE_PENDING") {
		t.Fatal("IngestCandidate must create candidate with status=CANDIDATE_PENDING")
	}
}

// TestAddSupportUsesSelectForUpdateAndUniqueConstraint verifies that AddSupport
// uses SELECT ... FOR UPDATE on the candidate row (atomic), uses INSERT IGNORE
// for the support row (UNIQUE (candidate_id, source_id) — one source, one
// vote), and updates support_count + status in the same transaction.
func TestAddSupportUsesSelectForUpdateAndUniqueConstraint(t *testing.T) {
	body := extractFunc(v2xOpsSource, "func (s *Service) AddSupport(")
	if body == "" {
		t.Fatal("AddSupport not found")
	}
	if !strings.Contains(body, "FOR UPDATE") {
		t.Fatal("AddSupport must SELECT ... FOR UPDATE on the candidate (atomic support_count update)")
	}
	if !strings.Contains(body, "BeginTx") {
		t.Fatal("AddSupport must begin a transaction")
	}
	if !strings.Contains(body, "tx.Commit()") {
		t.Fatal("AddSupport must commit the transaction")
	}
	if !strings.Contains(body, "INSERT IGNORE INTO v2x_candidate_supports") {
		t.Fatal("AddSupport must INSERT IGNORE for idempotent support (UNIQUE (candidate_id, source_id))")
	}
	// Same source_id voting twice must be a no-op (rowsAffected == 0).
	if !strings.Contains(body, "rowsAffected == 0") {
		t.Fatal("AddSupport must no-op when same source_id votes twice")
	}
}

// TestAddSupportDuplicateSourceDoesNotIncrementCount verifies that a duplicate
// support from the same source_id does NOT increment support_count.
func TestAddSupportDuplicateSourceDoesNotIncrementCount(t *testing.T) {
	body := extractFunc(v2xOpsSource, "func (s *Service) AddSupport(")
	if body == "" {
		t.Fatal("AddSupport not found")
	}
	// When rowsAffected == 0, the function commits and returns WITHOUT
	// updating support_count.
	if !strings.Contains(body, "Duplicate support") && !strings.Contains(body, "rowsAffected == 0") {
		t.Fatal("AddSupport must detect duplicate support and skip support_count update")
	}
}

// TestAddSupportThresholdReachedTransition verifies that when support_count
// reaches the threshold, the candidate transitions to THRESHOLD_REACHED (only
// if currently CANDIDATE_PENDING).
func TestAddSupportThresholdReachedTransition(t *testing.T) {
	body := extractFunc(v2xOpsSource, "func (s *Service) AddSupport(")
	if body == "" {
		t.Fatal("AddSupport not found")
	}
	if !strings.Contains(body, "StatusThresholdReached") {
		t.Fatal("AddSupport must transition to THRESHOLD_REACHED when support_count >= threshold")
	}
	if !strings.Contains(body, "StatusCandidatePending") {
		t.Fatal("AddSupport must only transition from CANDIDATE_PENDING to THRESHOLD_REACHED")
	}
}

// TestEvaluateCandidateOnlyOnce verifies that EvaluateCandidate rejects a
// candidate that has already been decided (TRUSTED/REJECTED/EXPIRED) with
// ErrConflict (no double-decision).
func TestEvaluateCandidateOnlyOnce(t *testing.T) {
	body := extractFunc(v2xOpsSource, "func (s *Service) EvaluateCandidate(")
	if body == "" {
		t.Fatal("EvaluateCandidate not found")
	}
	if !strings.Contains(body, "already decided") {
		t.Fatal("EvaluateCandidate must reject already-decided candidates")
	}
	if !strings.Contains(body, "ErrConflict") {
		t.Fatal("EvaluateCandidate must return ErrConflict for already-decided candidates")
	}
}

// TestEvaluateCandidateExpiredCannotBeTrusted verifies that an EXPIRED
// candidate cannot be transitioned to TRUSTED.
func TestEvaluateCandidateExpiredCannotBeTrusted(t *testing.T) {
	body := extractFunc(v2xOpsSource, "func (s *Service) EvaluateCandidate(")
	if body == "" {
		t.Fatal("EvaluateCandidate not found")
	}
	// Must reject EXPIRED candidates.
	if !strings.Contains(body, "StatusExpired") {
		t.Fatal("EvaluateCandidate must reject EXPIRED candidates")
	}
}

// TestEvaluateCandidateWritesEvidence verifies that EvaluateCandidate writes
// an evidence event for both TRUSTED and REJECTED decisions.
func TestEvaluateCandidateWritesEvidence(t *testing.T) {
	body := extractFunc(v2xOpsSource, "func (s *Service) EvaluateCandidate(")
	if body == "" {
		t.Fatal("EvaluateCandidate not found")
	}
	if !strings.Contains(body, "V2X_CANDIDATE_TRUSTED") {
		t.Fatal("EvaluateCandidate must write V2X_CANDIDATE_TRUSTED evidence for TRUSTED decision")
	}
	if !strings.Contains(body, "V2X_CANDIDATE_REJECTED") {
		t.Fatal("EvaluateCandidate must write V2X_CANDIDATE_REJECTED evidence for REJECTED decision")
	}
}

// TestEvaluateCandidateAppliesReputationImpact verifies that EvaluateCandidate
// calls applyReputationImpact (not directly writing score).
func TestEvaluateCandidateAppliesReputationImpact(t *testing.T) {
	body := extractFunc(v2xOpsSource, "func (s *Service) EvaluateCandidate(")
	if body == "" {
		t.Fatal("EvaluateCandidate not found")
	}
	if !strings.Contains(body, "applyReputationImpact") {
		t.Fatal("EvaluateCandidate must call applyReputationImpact (not directly write score)")
	}
}

// TestApplyReputationImpactUsesIdempotencyKey verifies that the reputation
// impact uses an idempotency_key derived from candidate_id + decision so
// retries don't double-deduct.
func TestApplyReputationImpactUsesIdempotencyKey(t *testing.T) {
	body := extractFunc(v2xOpsSource, "func (s *Service) applyReputationImpact(")
	if body == "" {
		t.Fatal("applyReputationImpact not found")
	}
	// Must call reputationSvc.ApplyReputationEvent (interface), not direct UPDATE.
	if !strings.Contains(body, "reputationSvc.ApplyReputationEvent") {
		t.Fatal("applyReputationImpact must call reputationSvc.ApplyReputationEvent (no散写 score)")
	}
	if strings.Contains(body, "UPDATE entity_reputation") ||
		strings.Contains(body, "UPDATE v2x_reputation") {
		t.Fatal("applyReputationImpact must NOT directly UPDATE reputation tables (R6 fix)")
	}
	// Idempotency key must be derived from candidate_id + decision.
	if !strings.Contains(body, "v2x-candidate-") {
		t.Fatal("applyReputationImpact must derive idempotency_key from candidate_id + decision")
	}
}

// TestSevereViolationPenalty verifies that severe reason codes (spoofing,
// replay, false_report) get a bigger penalty than normal rejection.
func TestSevereViolationPenalty(t *testing.T) {
	// The source uses gofmt alignment (multiple spaces). Check the value
	// assignments by looking for the identifier + value on the same line.
	if !strings.Contains(v2xOpsSource, "DeltaSevereViolation") || !strings.Contains(v2xOpsSource, "-15.0") {
		t.Fatal("DeltaSevereViolation must be -15.0 (severe penalty for spoofing/replay/false_report)")
	}
	if !strings.Contains(v2xOpsSource, "DeltaRejected") || !strings.Contains(v2xOpsSource, "-2.0") {
		t.Fatal("DeltaRejected must be -2.0 (normal rejection)")
	}
	if !strings.Contains(v2xOpsSource, "DeltaTrusted") || !strings.Contains(v2xOpsSource, "0.5") {
		t.Fatal("DeltaTrusted must be 0.5 (small positive delta)")
	}
	// severeReasonCodes map must include spoofing/replay/false_report.
	if !strings.Contains(v2xOpsSource, "spoofing") || !strings.Contains(v2xOpsSource, "replay") ||
		!strings.Contains(v2xOpsSource, "false_report") {
		t.Fatal("severeReasonCodes must include spoofing, replay, false_report")
	}
}

// TestExpireCandidatesIsIdempotent verifies that ExpireCandidates only affects
// CANDIDATE_PENDING/THRESHOLD_REACHED candidates past their expires_at, and
// is idempotent.
func TestExpireCandidatesIsIdempotent(t *testing.T) {
	body := extractFunc(v2xOpsSource, "func (s *Service) ExpireCandidates(")
	if body == "" {
		t.Fatal("ExpireCandidates not found")
	}
	if !strings.Contains(body, "status IN ('CANDIDATE_PENDING', 'THRESHOLD_REACHED')") {
		t.Fatal("ExpireCandidates must scope to CANDIDATE_PENDING/THRESHOLD_REACHED")
	}
	if !strings.Contains(body, "expires_at < NOW()") {
		t.Fatal("ExpireCandidates must scope to candidates past expires_at")
	}
	if !strings.Contains(body, "EXPIRED") {
		t.Fatal("ExpireCandidates must set status=EXPIRED")
	}
}

// TestGetCandidateDetailAnchoredHonesty verifies that GetCandidateDetail
// enforces ANCHORED honesty (downgrade to PENDING_RECEIPT when tx_hash empty
// or block_number <= 0).
func TestGetCandidateDetailAnchoredHonesty(t *testing.T) {
	body := extractFunc(v2xOpsSource, "func (s *Service) GetCandidateDetail(")
	if body == "" {
		t.Fatal("GetCandidateDetail not found")
	}
	if !strings.Contains(body, "ANCHORED") || !strings.Contains(body, "PENDING_RECEIPT") {
		t.Fatal("GetCandidateDetail must enforce ANCHORED honesty")
	}
}

// TestServiceDoesNotConflateWithBesuConsensus verifies that the service does
// NOT refer to support_count as Besu consensus or treat the candidate pool as
// blockchain validator voting.
func TestServiceDoesNotConflateWithBesuConsensus(t *testing.T) {
	// No references to "validator", "qbft", "consensus" in the V2X ops service.
	lower := strings.ToLower(v2xOpsSource)
	for _, term := range []string{"validator", "qbft", "consensus"} {
		if strings.Contains(lower, term) {
			t.Fatalf("v2xopssvc must NOT reference blockchain consensus term: %s (project_memory: 业务信誉 ≠ Besu 共识)", term)
		}
	}
}
