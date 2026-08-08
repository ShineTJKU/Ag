package otainstalltaskssvc

import (
	_ "embed"
	"errors"
	"strings"
	"testing"
)

// otaInstallTasksSource holds the source of service.go so tests can assert on
// the actual SQL strings, sentinel-error returns, and decision logic. This
// follows the same source-level assertion pattern used by
// ota_legacy_exit_test.go in the handlers package — the task environment has
// no live MySQL, so the assertions guard the SQL strings and code branches
// directly.
//
//go:embed service.go
var otaInstallTasksSource string

// TestCreateTasksForCampaignGeneratesPendingTasks verifies that
// CreateTasksForCampaign inserts one task per target with status=PENDING,
// phase=PENDING, progress=0, and uses INSERT IGNORE so re-running for the
// same (campaign_id, vehicle_id, gateway_id) tuple is idempotent.
func TestCreateTasksForCampaignGeneratesPendingTasks(t *testing.T) {
	idx := strings.Index(otaInstallTasksSource, "func (s *Service) CreateTasksForCampaign(")
	if idx < 0 {
		t.Fatal("CreateTasksForCampaign not found")
	}
	body := otaInstallTasksSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	if !strings.Contains(body, "INSERT IGNORE INTO ota_install_tasks") {
		t.Fatal("CreateTasksForCampaign must INSERT IGNORE for idempotency (uq_oit_task)")
	}
	if !strings.Contains(body, "'PENDING', 'PENDING', 0") {
		t.Fatal("CreateTasksForCampaign must create tasks with status=PENDING, phase=PENDING, progress=0")
	}
	// Each target requires both vehicle_id and gateway_id — empty IDs must
	// be rejected (counted as Failed) rather than producing a phantom task.
	if !strings.Contains(body, "t.VehicleID == \"\" || t.GatewayID == \"\"") {
		t.Fatal("CreateTasksForCampaign must reject targets missing vehicle_id or gateway_id")
	}
}

// TestUpdatePrecheckResultPersistsJson verifies that precheck results are
// written to ota_install_tasks.precheck_status and precheck_result_json when
// a campaign_id is supplied.
func TestUpdatePrecheckResultPersistsJson(t *testing.T) {
	idx := strings.Index(otaInstallTasksSource, "func (s *Service) UpdatePrecheckResult(")
	if idx < 0 {
		t.Fatal("UpdatePrecheckResult not found")
	}
	body := otaInstallTasksSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	if !strings.Contains(body, "precheck_status = ?") {
		t.Fatal("UpdatePrecheckResult must write precheck_status")
	}
	if !strings.Contains(body, "precheck_result_json = CAST(? AS JSON)") {
		t.Fatal("UpdatePrecheckResult must write precheck_result_json as JSON")
	}
	// Must be scoped by campaign_id and vehicle_id (no fuzzy matching).
	if !strings.Contains(body, "WHERE campaign_id = ? AND vehicle_id = ?") {
		t.Fatal("UpdatePrecheckResult must scope updates by campaign_id and vehicle_id")
	}
}

// TestListTasksSupportsStatusFilterAndPagination verifies the ListTasks query
// supports the status filter and LIMIT/OFFSET pagination.
func TestListTasksSupportsStatusFilterAndPagination(t *testing.T) {
	idx := strings.Index(otaInstallTasksSource, "func (s *Service) ListTasks(")
	if idx < 0 {
		t.Fatal("ListTasks not found")
	}
	body := otaInstallTasksSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	// Status filter.
	if !strings.Contains(body, "AND status = ?") {
		t.Fatal("ListTasks must support status filter")
	}
	// Phase filter.
	if !strings.Contains(body, "AND phase = ?") {
		t.Fatal("ListTasks must support phase filter")
	}
	// Vehicle/gateway filters.
	if !strings.Contains(body, "AND vehicle_id = ?") {
		t.Fatal("ListTasks must support vehicle_id filter")
	}
	if !strings.Contains(body, "AND gateway_id = ?") {
		t.Fatal("ListTasks must support gateway_id filter")
	}
	// Pagination.
	if !strings.Contains(body, "LIMIT ? OFFSET ?") {
		t.Fatal("ListTasks must support LIMIT/OFFSET pagination")
	}
	// Default page size when limit is invalid.
	if !strings.Contains(body, "q.Limit = 50") {
		t.Fatal("ListTasks must default to page size 50 when limit is invalid")
	}
}

// TestGetOpsDetailSummaryCounts verifies the ops-detail response computes
// task summary counts and target totals correctly.
func TestGetOpsDetailSummaryCounts(t *testing.T) {
	idx := strings.Index(otaInstallTasksSource, "func (s *Service) computeSummary(")
	if idx < 0 {
		t.Fatal("computeSummary not found")
	}
	body := otaInstallTasksSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	// Must aggregate by status (GROUP BY status).
	if !strings.Contains(body, "GROUP BY status") {
		t.Fatal("computeSummary must GROUP BY status")
	}
	// Pending bucket includes PENDING, PRECHECKING, READY.
	if !strings.Contains(body, "StatusPending, StatusPrechecking, StatusReady") {
		t.Fatal("computeSummary must bucket PENDING/PRECHECKING/READY into pending")
	}
	// Must bucket success / failed / skipped / revoked separately.
	if !strings.Contains(body, "summary.Success += count") {
		t.Fatal("computeSummary must count INSTALL_SUCCESS as success")
	}
	if !strings.Contains(body, "summary.Failed += count") {
		t.Fatal("computeSummary must count INSTALL_FAILED as failed")
	}
	if !strings.Contains(body, "summary.Skipped += count") {
		t.Fatal("computeSummary must count SKIPPED as skipped")
	}
	if !strings.Contains(body, "summary.Revoked += count") {
		t.Fatal("computeSummary must count REVOKED as revoked")
	}
}

// TestListTasksDowngradesAnchoredWithoutTxHashOrBlockNumber enforces the
// ANCHORED honesty rule: when anchor_status='ANCHORED' but tx_hash is empty
// or block_number<=0, the API projection MUST downgrade to PENDING_RECEIPT.
// The DB row is NOT mutated by reads.
func TestListTasksDowngradesAnchoredWithoutTxHashOrBlockNumber(t *testing.T) {
	idx := strings.Index(otaInstallTasksSource, "ANCHORED honesty: downgrade to PENDING_RECEIPT")
	if idx < 0 {
		t.Fatal("ANCHORED honesty comment not found in ListTasks")
	}
	body := otaInstallTasksSource[idx-200:]
	if len(body) > 800 {
		body = body[:800]
	}

	if !strings.Contains(body, `as == "ANCHORED"`) {
		t.Fatal("ListTasks must check anchor_status == ANCHORED before reporting it")
	}
	if !strings.Contains(body, `!txHash.Valid || txHash.String == ""`) {
		t.Fatal("ListTasks must check tx_hash is missing/empty before reporting ANCHORED")
	}
	if !strings.Contains(body, `!blockNumber.Valid || blockNumber.Int64 <= 0`) {
		t.Fatal("ListTasks must check block_number<=0 before reporting ANCHORED")
	}
	if !strings.Contains(body, `downgraded := "PENDING_RECEIPT"`) {
		t.Fatal("ListTasks must downgrade to PENDING_RECEIPT when tx_hash/block_number missing")
	}
}

// TestRevokeWithoutReasonReturnsValidation verifies applyRevoke rejects
// requests with an empty reason by returning ErrValidation (HTTP 400).
func TestRevokeWithoutReasonReturnsValidation(t *testing.T) {
	idx := strings.Index(otaInstallTasksSource, "func (s *Service) applyRevoke(")
	if idx < 0 {
		t.Fatal("applyRevoke not found")
	}
	body := otaInstallTasksSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	if !strings.Contains(body, `req.Reason == ""`) {
		t.Fatal("applyRevoke must check for empty reason")
	}
	if !strings.Contains(body, "ErrValidation") {
		t.Fatal("applyRevoke must return ErrValidation when reason is empty (maps to HTTP 400)")
	}
	if !strings.Contains(body, "REVOKE requires a non-empty reason") {
		t.Fatal("applyRevoke must document that REVOKE requires a non-empty reason")
	}
}

// TestRetryFailedRejectsNonFailedTask verifies applyRetryFailed rejects
// tasks that are not in INSTALL_FAILED status by returning ErrConflict
// (HTTP 409).
func TestRetryFailedRejectsNonFailedTask(t *testing.T) {
	idx := strings.Index(otaInstallTasksSource, "func (s *Service) applyRetryFailed(")
	if idx < 0 {
		t.Fatal("applyRetryFailed not found")
	}
	body := otaInstallTasksSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	// Must query each target's status before retrying.
	if !strings.Contains(body, "SELECT status FROM ota_install_tasks WHERE task_id = ? AND campaign_id = ?") {
		t.Fatal("applyRetryFailed must look up each target's status before retrying")
	}
	// Must reject when status != INSTALL_FAILED.
	if !strings.Contains(body, `status != StatusInstallFailed`) {
		t.Fatal("applyRetryFailed must check status != INSTALL_FAILED")
	}
	// Must return ErrConflict on rejection.
	if !strings.Contains(body, "ErrConflict") {
		t.Fatal("applyRetryFailed must return ErrConflict when target is not INSTALL_FAILED (maps to HTTP 409)")
	}
	if !strings.Contains(body, "RETRY_FAILED only acts on INSTALL_FAILED tasks") {
		t.Fatal("applyRetryFailed must document the constraint in the error message")
	}
}

// TestCloseRejectsNonTerminalTasks verifies applyClose rejects the close
// action when any task is not in a terminal state, returning ErrConflict
// (HTTP 409).
func TestCloseRejectsNonTerminalTasks(t *testing.T) {
	idx := strings.Index(otaInstallTasksSource, "func (s *Service) applyClose(")
	if idx < 0 {
		t.Fatal("applyClose not found")
	}
	body := otaInstallTasksSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	// Must count non-terminal tasks.
	if !strings.Contains(body, "SELECT COUNT(*) FROM ota_install_tasks") {
		t.Fatal("applyClose must count non-terminal tasks before closing")
	}
	// Terminal statuses: INSTALL_SUCCESS, INSTALL_FAILED, SKIPPED, REVOKED.
	if !strings.Contains(body, "'INSTALL_SUCCESS','INSTALL_FAILED','SKIPPED','REVOKED'") {
		t.Fatal("applyClose must enumerate the four terminal statuses")
	}
	// Must reject when nonTerminal > 0.
	if !strings.Contains(body, "nonTerminal > 0") {
		t.Fatal("applyClose must reject when nonTerminal > 0")
	}
	if !strings.Contains(body, "ErrConflict") {
		t.Fatal("applyClose must return ErrConflict when non-terminal tasks exist (maps to HTTP 409)")
	}
}

// TestIsTerminalCoversFourStates verifies the isTerminal helper recognizes
// the four terminal statuses and rejects all others.
func TestIsTerminalCoversFourStates(t *testing.T) {
	terminal := []string{StatusInstallSuccess, StatusInstallFailed, StatusSkipped, StatusRevoked}
	for _, s := range terminal {
		if !isTerminal(s) {
			t.Errorf("isTerminal must be true for %q", s)
		}
	}
	nonTerminal := []string{StatusPending, StatusPrechecking, StatusReady, StatusRunning, ""}
	for _, s := range nonTerminal {
		if isTerminal(s) {
			t.Errorf("isTerminal must be false for %q", s)
		}
	}
}

// TestSentinelErrorsAreDistinct verifies that ErrTableMissing,
// ErrCampaignNotFound, ErrValidation, and ErrConflict are distinct sentinel
// errors so callers can map them to distinct HTTP status codes (501/404/400/
// 409).
func TestSentinelErrorsAreDistinct(t *testing.T) {
	all := []error{ErrTableMissing, ErrCampaignNotFound, ErrValidation, ErrConflict}
	for i, a := range all {
		for j, b := range all {
			if i == j {
				continue
			}
			if errors.Is(a, b) {
				t.Errorf("sentinel errors must be distinct: errors.Is(%v, %v) = true", a, b)
			}
		}
	}
}

// TestApplyActionRejectsUnknownAction verifies ApplyAction returns
// ErrValidation for unknown actions.
func TestApplyActionRejectsUnknownAction(t *testing.T) {
	s := NewService()
	// Without a DB, the unknown-action branch is reached before any DB call
	// for default case. For known actions, db==nil is hit first — but for
	// unknown actions the switch's default branch returns ErrValidation
	// without touching the DB.
	_, err := s.ApplyAction(nil, nil, "camp", ActionRequest{Action: "BOGUS"})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("unknown action must return ErrValidation, got %v", err)
	}
}

// TestApplyActionRejectsEmptyCampaignID verifies ApplyAction returns
// ErrValidation when campaign_id is empty.
func TestApplyActionRejectsEmptyCampaignID(t *testing.T) {
	s := NewService()
	_, err := s.ApplyAction(nil, nil, "", ActionRequest{Action: "START"})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("empty campaign_id must return ErrValidation, got %v", err)
	}
}
