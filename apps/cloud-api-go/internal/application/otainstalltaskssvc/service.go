// Package otainstalltaskssvc provides the per-vehicle install task data model
// and Campaign Monitor aggregation APIs.
//
// This service backs:
//   - GET /api/v1/ota/campaigns/{campaignId}/tasks        (ListTasks)
//   - GET /api/v1/ota/campaigns/{campaignId}/ops-detail    (GetOpsDetail)
//   - POST /api/v1/ota/campaigns/{campaignId}/actions       (ApplyAction)
//
// Design rules:
//   - ANCHORED honesty: anchor_status='ANCHORED' is only truthful when both
//     tx_hash is non-empty AND block_number > 0. Otherwise downgrade to
//     PENDING_RECEIPT in the response. The DB row is NOT mutated by reads —
//     only the API projection is normalized.
//   - RETRY_FAILED only acts on INSTALL_FAILED tasks.
//   - CLOSE only succeeds when all tasks are terminal (INSTALL_SUCCESS,
//     INSTALL_FAILED, SKIPPED, REVOKED).
//   - REVOKE requires a non-empty reason.
//   - PAUSE / RESUME only change campaign status, never task status.
package otainstalltaskssvc

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"aegisdrive/cloud-api-go/internal/application/otacampaignsvc"
)

// Service is the install task aggregator.
type Service struct{}

// NewService constructs the Service.
func NewService() *Service { return &Service{} }

// TaskStatus enumerates install task statuses.
const (
	StatusPending        = "PENDING"
	StatusPrechecking    = "PRECHECKING"
	StatusReady          = "READY"
	StatusRunning        = "RUNNING"
	StatusInstallSuccess = "INSTALL_SUCCESS"
	StatusInstallFailed  = "INSTALL_FAILED"
	StatusSkipped        = "SKIPPED"
	StatusRevoked        = "REVOKED"
)

// isTerminal returns true if the task status is a terminal state.
func isTerminal(status string) bool {
	switch status {
	case StatusInstallSuccess, StatusInstallFailed, StatusSkipped, StatusRevoked:
		return true
	}
	return false
}

// ListTasksQuery holds the filters for ListTasks.
type ListTasksQuery struct {
	CampaignID string
	Status     string
	Phase      string
	VehicleID  string
	GatewayID  string
	Limit      int
	Offset     int
}

// TaskSummary counts tasks by status.
type TaskSummary struct {
	Pending int `json:"pending"`
	Running int `json:"running"`
	Success int `json:"success"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
	Revoked int `json:"revoked"`
}

// TaskItem is the API projection of a single install task.
type TaskItem struct {
	TaskID         string  `json:"task_id"`
	CampaignID     string  `json:"campaign_id"`
	ReleaseID      string  `json:"release_id"`
	VehicleID      string  `json:"vehicle_id"`
	GatewayID      string  `json:"gateway_id"`
	CurrentVersion string  `json:"current_version"`
	TargetVersion  string  `json:"target_version"`
	Phase          string  `json:"phase"`
	Status         string  `json:"status"`
	Progress       int     `json:"progress"`
	ReasonCode     *string `json:"reason_code"`
	ErrorMessage   *string `json:"error_message"`
	EvidenceID     *string `json:"evidence_id"`
	BatchID        *string `json:"batch_id"`
	MerkleRoot     *string `json:"merkle_root"`
	AnchorStatus   *string `json:"anchor_status"`
	TxHash         *string `json:"tx_hash"`
	BlockNumber    *int64  `json:"block_number"`
	UpdatedAt      string  `json:"updated_at"`
}

// ListTasksResponse is the ListTasks API response.
type ListTasksResponse struct {
	CampaignID string      `json:"campaign_id"`
	Total      int         `json:"total"`
	Limit      int         `json:"limit"`
	Offset     int         `json:"offset"`
	Summary    TaskSummary `json:"summary"`
	Items      []TaskItem  `json:"items"`
}

// ListTasks returns paged install tasks for a campaign.
func (s *Service) ListTasks(ctx context.Context, db *sql.DB, q ListTasksQuery) (*ListTasksResponse, error) {
	if db == nil {
		return nil, fmt.Errorf("otainstalltaskssvc: db not configured")
	}
	if q.CampaignID == "" {
		return nil, fmt.Errorf("campaign_id is required")
	}
	if q.Limit <= 0 || q.Limit > 500 {
		q.Limit = 50
	}
	if q.Offset < 0 {
		q.Offset = 0
	}

	// Build WHERE clause with filters.
	where := "WHERE campaign_id = ?"
	args := []interface{}{q.CampaignID}
	if q.Status != "" {
		where += " AND status = ?"
		args = append(args, q.Status)
	}
	if q.Phase != "" {
		where += " AND phase = ?"
		args = append(args, q.Phase)
	}
	if q.VehicleID != "" {
		where += " AND vehicle_id = ?"
		args = append(args, q.VehicleID)
	}
	if q.GatewayID != "" {
		where += " AND gateway_id = ?"
		args = append(args, q.GatewayID)
	}

	// Count total.
	var total int
	countArgs := make([]interface{}, len(args))
	copy(countArgs, args)
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ota_install_tasks "+where, countArgs...).Scan(&total); err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("query total: %w", err)
	}

	// Summary by status (independent of status filter — always full campaign).
	summary, err := s.computeSummary(ctx, db, q.CampaignID)
	if err != nil {
		return nil, fmt.Errorf("compute summary: %w", err)
	}

	// Fetch page.
	listSQL := `SELECT task_id, campaign_id, release_id, vehicle_id, gateway_id,
		COALESCE(current_version,''), COALESCE(target_version,''),
		phase, status, progress,
		reason_code, error_message,
		evidence_id, batch_id, merkle_root, anchor_status, tx_hash, block_number,
		updated_at
	FROM ota_install_tasks ` + where + " ORDER BY created_at ASC LIMIT ? OFFSET ?"
	args = append(args, q.Limit, q.Offset)
	rows, err := db.QueryContext(ctx, listSQL, args...)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("query tasks: %w", err)
	}
	defer rows.Close()

	items := []TaskItem{}
	for rows.Next() {
		var t TaskItem
		var reasonCode, errMsg, evidenceID, batchID, merkleRoot, anchorStatus, txHash sql.NullString
		var blockNumber sql.NullInt64
		var updatedAt time.Time
		if err := rows.Scan(&t.TaskID, &t.CampaignID, &t.ReleaseID, &t.VehicleID, &t.GatewayID,
			&t.CurrentVersion, &t.TargetVersion,
			&t.Phase, &t.Status, &t.Progress,
			&reasonCode, &errMsg,
			&evidenceID, &batchID, &merkleRoot, &anchorStatus, &txHash, &blockNumber,
			&updatedAt); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		if reasonCode.Valid {
			rc := reasonCode.String
			t.ReasonCode = &rc
		}
		if errMsg.Valid {
			em := errMsg.String
			t.ErrorMessage = &em
		}
		if evidenceID.Valid {
			ei := evidenceID.String
			t.EvidenceID = &ei
		}
		if batchID.Valid {
			bi := batchID.String
			t.BatchID = &bi
		}
		if merkleRoot.Valid {
			mr := merkleRoot.String
			t.MerkleRoot = &mr
		}
		// ANCHORED honesty: downgrade to PENDING_RECEIPT if tx_hash empty or
		// block_number <= 0.
		if anchorStatus.Valid {
			as := anchorStatus.String
			if as == "ANCHORED" {
				if !txHash.Valid || txHash.String == "" || !blockNumber.Valid || blockNumber.Int64 <= 0 {
					downgraded := "PENDING_RECEIPT"
					t.AnchorStatus = &downgraded
				} else {
					t.AnchorStatus = &as
				}
			} else {
				t.AnchorStatus = &as
			}
		}
		if txHash.Valid {
			th := txHash.String
			t.TxHash = &th
		}
		if blockNumber.Valid {
			bn := blockNumber.Int64
			t.BlockNumber = &bn
		}
		t.UpdatedAt = updatedAt.UTC().Format(time.RFC3339)
		items = append(items, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}

	return &ListTasksResponse{
		CampaignID: q.CampaignID,
		Total:      total,
		Limit:      q.Limit,
		Offset:     q.Offset,
		Summary:    *summary,
		Items:      items,
	}, nil
}

// computeSummary returns TaskSummary counts for a campaign.
func (s *Service) computeSummary(ctx context.Context, db *sql.DB, campaignID string) (*TaskSummary, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT status, COUNT(*) FROM ota_install_tasks
		WHERE campaign_id = ?
		GROUP BY status
	`, campaignID)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, err
	}
	defer rows.Close()

	summary := &TaskSummary{}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		switch status {
		case StatusPending, StatusPrechecking, StatusReady:
			summary.Pending += count
		case StatusRunning:
			summary.Running += count
		case StatusInstallSuccess:
			summary.Success += count
		case StatusInstallFailed:
			summary.Failed += count
		case StatusSkipped:
			summary.Skipped += count
		case StatusRevoked:
			summary.Revoked += count
		}
	}
	return summary, rows.Err()
}

// OpsDetailResponse is the GetOpsDetail API response.
type OpsDetailResponse struct {
	CampaignID string             `json:"campaign_id"`
	Status     string             `json:"status"`
	Release    OpsDetailRelease   `json:"release"`
	Targets    OpsDetailTargets   `json:"targets"`
	Tasks      TaskSummary        `json:"tasks"`
	Evidence   OpsDetailEvidence  `json:"evidence"`
	Failures   []OpsDetailFailure `json:"failures"`
	Timeline   []OpsDetailEvent   `json:"timeline"`
}

// OpsDetailRelease is the release info inside ops-detail.
type OpsDetailRelease struct {
	ReleaseID    string `json:"release_id"`
	Version      string `json:"version"`
	Status       string `json:"status"`
	PackageHash  string `json:"package_hash"`
	ManifestHash string `json:"manifest_hash"`
}

// OpsDetailTargets summarizes target eligibility.
type OpsDetailTargets struct {
	Total    int `json:"total"`
	Eligible int `json:"eligible"`
	Blocked  int `json:"blocked"`
}

// OpsDetailEvidence summarizes evidence for the campaign.
type OpsDetailEvidence struct {
	Events          int    `json:"events"`
	Anchored        int    `json:"anchored"`
	PendingReceipt  int    `json:"pending_receipt"`
	LatestBatchID   string `json:"latest_batch_id"`
	LatestMerkleRoot string `json:"latest_merkle_root"`
}

// OpsDetailFailure groups failures by reason_code.
type OpsDetailFailure struct {
	ReasonCode string `json:"reason_code"`
	Count      int    `json:"count"`
}

// OpsDetailEvent is a timeline event.
type OpsDetailEvent struct {
	Timestamp string `json:"timestamp"`
	Action    string `json:"action"`
	Detail    string `json:"detail"`
}

// ErrTableMissing is returned when ota_install_tasks table does not exist.
var ErrTableMissing = errors.New("ota_install_tasks table not configured (BACKEND_REQUIRED)")

// GetOpsDetail aggregates campaign + release + tasks + evidence into one view.
func (s *Service) GetOpsDetail(ctx context.Context, db *sql.DB, campaignID string) (*OpsDetailResponse, error) {
	if db == nil {
		return nil, fmt.Errorf("otainstalltaskssvc: db not configured")
	}
	if campaignID == "" {
		return nil, fmt.Errorf("campaign_id is required")
	}

	// 1. Campaign row.
	var releaseID, status string
	err := db.QueryRowContext(ctx, `
		SELECT release_id, status FROM ota_campaigns WHERE campaign_id = ?
	`, campaignID).Scan(&releaseID, &status)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCampaignNotFound
		}
		return nil, fmt.Errorf("query campaign: %w", err)
	}

	// 2. Release info.
	release := OpsDetailRelease{ReleaseID: releaseID}
	var pkgHash, manifestHash sql.NullString
	var relStatus, version sql.NullString
	_ = db.QueryRowContext(ctx, `
		SELECT status, version, package_hash, manifest_hash
		FROM firmware_releases WHERE release_id = ?
	`, releaseID).Scan(&relStatus, &version, &pkgHash, &manifestHash)
	if relStatus.Valid {
		release.Status = relStatus.String
	}
	if version.Valid {
		release.Version = version.String
	}
	if pkgHash.Valid {
		release.PackageHash = pkgHash.String
	}
	if manifestHash.Valid {
		release.ManifestHash = manifestHash.String
	}

	// 3. Task summary + targets.
	resp := &OpsDetailResponse{
		CampaignID: campaignID,
		Status:     status,
		Release:    release,
	}
	summary, err := s.computeSummary(ctx, db, campaignID)
	if err != nil {
		if errors.Is(err, ErrTableMissing) {
			// Table missing — return honest empty summary, no fake PASS.
			resp.Tasks = TaskSummary{}
			resp.Targets = OpsDetailTargets{}
		} else {
			return nil, fmt.Errorf("compute summary: %w", err)
		}
	} else {
		resp.Tasks = *summary
		resp.Targets = OpsDetailTargets{
			Total:    summary.Pending + summary.Running + summary.Success + summary.Failed + summary.Skipped + summary.Revoked,
			Eligible: summary.Pending + summary.Running + summary.Success,
			Blocked:  summary.Failed + summary.Skipped + summary.Revoked,
		}
	}

	// 4. Failure distribution.
	failures, err := s.computeFailures(ctx, db, campaignID)
	if err != nil && !errors.Is(err, ErrTableMissing) {
		return nil, fmt.Errorf("compute failures: %w", err)
	}
	resp.Failures = failures

	// 5. Evidence summary (anchored honesty enforced).
	evidence, err := s.computeEvidence(ctx, db, campaignID)
	if err != nil {
		resp.Evidence = OpsDetailEvidence{}
	} else {
		resp.Evidence = *evidence
	}

	// 6. Timeline (campaign-level audit logs).
	timeline, err := s.fetchTimeline(ctx, db, campaignID)
	if err != nil {
		resp.Timeline = []OpsDetailEvent{}
	} else {
		resp.Timeline = timeline
	}

	return resp, nil
}

func (s *Service) computeFailures(ctx context.Context, db *sql.DB, campaignID string) ([]OpsDetailFailure, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(reason_code,'UNKNOWN'), COUNT(*)
		FROM ota_install_tasks
		WHERE campaign_id = ? AND status IN ('INSTALL_FAILED','SKIPPED','REVOKED')
		GROUP BY reason_code
		ORDER BY COUNT(*) DESC
	`, campaignID)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, err
	}
	defer rows.Close()
	out := []OpsDetailFailure{}
	for rows.Next() {
		var f OpsDetailFailure
		if err := rows.Scan(&f.ReasonCode, &f.Count); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Service) computeEvidence(ctx context.Context, db *sql.DB, campaignID string) (*OpsDetailEvidence, error) {
	// Count tasks with evidence_id non-empty.
	e := &OpsDetailEvidence{}
	var totalEvents, anchored, pendingReceipt int
	err := db.QueryRowContext(ctx, `
		SELECT COUNT(*),
		       SUM(CASE WHEN anchor_status = 'ANCHORED' AND tx_hash IS NOT NULL AND tx_hash <> '' AND block_number IS NOT NULL AND block_number > 0 THEN 1 ELSE 0 END),
		       SUM(CASE WHEN anchor_status IS NOT NULL AND anchor_status <> '' AND
		                    (tx_hash IS NULL OR tx_hash = '' OR block_number IS NULL OR block_number <= 0) THEN 1 ELSE 0 END)
		FROM ota_install_tasks
		WHERE campaign_id = ? AND evidence_id IS NOT NULL AND evidence_id <> ''
	`, campaignID).Scan(&totalEvents, &anchored, &pendingReceipt)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, err
	}
	e.Events = totalEvents
	e.Anchored = anchored
	e.PendingReceipt = pendingReceipt

	// Latest batch info.
	var batchID, merkleRoot sql.NullString
	_ = db.QueryRowContext(ctx, `
		SELECT batch_id, merkle_root FROM ota_install_tasks
		WHERE campaign_id = ? AND merkle_root IS NOT NULL AND merkle_root <> ''
		ORDER BY updated_at DESC LIMIT 1
	`, campaignID).Scan(&batchID, &merkleRoot)
	if batchID.Valid {
		e.LatestBatchID = batchID.String
	}
	if merkleRoot.Valid {
		e.LatestMerkleRoot = merkleRoot.String
	}
	return e, nil
}

func (s *Service) fetchTimeline(ctx context.Context, db *sql.DB, campaignID string) ([]OpsDetailEvent, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT created_at, action, COALESCE(reason,'')
		FROM operator_audit_logs
		WHERE target_id = ? OR reason LIKE ?
		ORDER BY created_at DESC LIMIT 20
	`, campaignID, "%campaign="+campaignID+"%")
	if err != nil {
		return []OpsDetailEvent{}, nil
	}
	defer rows.Close()
	out := []OpsDetailEvent{}
	for rows.Next() {
		var ts time.Time
		var action, detail string
		if err := rows.Scan(&ts, &action, &detail); err != nil {
			continue
		}
		out = append(out, OpsDetailEvent{
			Timestamp: ts.UTC().Format(time.RFC3339),
			Action:    action,
			Detail:    detail,
		})
	}
	return out, nil
}

// ActionRequest is the POST body for ApplyAction.
type ActionRequest struct {
	Action        string   `json:"action"`
	TargetTaskIDs []string `json:"target_task_ids"`
	Reason        string   `json:"reason"`
}

// ActionResponse is the ApplyAction API response.
type ActionResponse struct {
	CampaignID string `json:"campaign_id"`
	Action     string `json:"action"`
	Status     string `json:"status"`
	Affected   int    `json:"affected"`
	Reason     string `json:"reason,omitempty"`
}

// ErrCampaignNotFound is returned when the campaign does not exist.
var ErrCampaignNotFound = errors.New("campaign not found")

// ErrValidation is returned for invalid action requests.
var ErrValidation = errors.New("validation error")

// ErrConflict is returned when the action conflicts with current state.
var ErrConflict = errors.New("conflict")

// ApplyAction executes START / PAUSE / RESUME / RETRY_FAILED / REVOKE / CLOSE.
//
// Validation (campaign_id, action name, REVOKE reason) is performed BEFORE the
// DB-availability check so callers receive the correct HTTP status code
// (400/409) instead of a generic 500 when the DB is missing. The DB check
// only gates the actual state-transition queries.
func (s *Service) ApplyAction(ctx context.Context, db *sql.DB, campaignID string, req ActionRequest) (*ActionResponse, error) {
	if campaignID == "" {
		return nil, ErrValidation
	}
	switch req.Action {
	case "START", "PAUSE", "RESUME":
		// fallthrough to DB-gated path
	case "REVOKE":
		if req.Reason == "" {
			return nil, fmt.Errorf("%w: REVOKE requires a non-empty reason", ErrValidation)
		}
	case "RETRY_FAILED":
		// validation occurs inside applyRetryFailed (per-task status check)
	case "CLOSE":
		// validation occurs inside applyClose (non-terminal count check)
	default:
		return nil, fmt.Errorf("%w: unknown action %q", ErrValidation, req.Action)
	}
	if db == nil {
		return nil, fmt.Errorf("otainstalltaskssvc: db not configured")
	}
	switch req.Action {
	case "START", "PAUSE", "RESUME":
		return s.applyCampaignStateTransition(ctx, db, campaignID, req)
	case "REVOKE":
		return s.applyRevoke(ctx, db, campaignID, req)
	case "RETRY_FAILED":
		return s.applyRetryFailed(ctx, db, campaignID, req)
	case "CLOSE":
		return s.applyClose(ctx, db, campaignID, req)
	}
	return nil, fmt.Errorf("%w: unknown action %q", ErrValidation, req.Action)
}

func (s *Service) applyCampaignStateTransition(ctx context.Context, db *sql.DB, campaignID string, req ActionRequest) (*ActionResponse, error) {
	// CARD-04 / P3-03: campaign lifecycle through the canonical transition
	// service (single transition owner). No direct status writes; /actions
	// START and /start both go through otacampaignsvc.Transition.
	var action otacampaignsvc.CampaignAction
	switch req.Action {
	case "START":
		action = otacampaignsvc.ActionStart
	case "PAUSE":
		action = otacampaignsvc.ActionPause
	case "RESUME":
		action = otacampaignsvc.ActionResume
	default:
		return nil, fmt.Errorf("%w: invalid transition", ErrValidation)
	}
	target, err := otacampaignsvc.Transition(ctx, db, campaignID, action, otacampaignsvc.AuthGranted)
	if err != nil {
		// F-006: map the typed not-found sentinel so the HTTP layer can return
		// 404 instead of leaking "sql: no rows" as a 500.
		if errors.Is(err, otacampaignsvc.ErrCampaignNotFound) {
			return nil, ErrCampaignNotFound
		}
		return nil, err
	}
	s.writeAudit(ctx, db, "campaign."+lowerString(req.Action), campaignID, req.Reason)
	return &ActionResponse{
		CampaignID: campaignID, Action: req.Action, Status: string(target), Reason: req.Reason,
	}, nil
}

func (s *Service) applyRevoke(ctx context.Context, db *sql.DB, campaignID string, req ActionRequest) (*ActionResponse, error) {
	if req.Reason == "" {
		return nil, fmt.Errorf("%w: REVOKE requires a non-empty reason", ErrValidation)
	}
	// CARD-04 / P3-03: campaign lifecycle through the single transition
	// service (REVOKE maps to the canonical CANCELLED terminal).
	target, terr := otacampaignsvc.Transition(ctx, db, campaignID, otacampaignsvc.ActionCancel, otacampaignsvc.AuthGranted)
	if terr != nil {
		if errors.Is(terr, otacampaignsvc.ErrCampaignNotFound) {
			return nil, ErrCampaignNotFound
		}
		return nil, terr
	}
	// Mark all non-terminal tasks as REVOKED.
	res, err := db.ExecContext(ctx, `
		UPDATE ota_install_tasks
		SET status = 'REVOKED', phase = 'INSTALL_FAILED', reason_code = 'CAMPAIGN_REVOKED',
		    completed_at = NOW()
		WHERE campaign_id = ? AND status NOT IN ('INSTALL_SUCCESS','INSTALL_FAILED','SKIPPED','REVOKED')
	`, campaignID)
	if err != nil {
		if !isTableMissing(err) {
			return nil, fmt.Errorf("revoke tasks: %w", err)
		}
	}
	affected, raErr := res.RowsAffected()
	if raErr != nil {
		return nil, fmt.Errorf("revoke tasks rows affected: %w", raErr)
	}
	s.writeAudit(ctx, db, "campaign.revoke", campaignID, req.Reason)
	return &ActionResponse{
		CampaignID: campaignID, Action: req.Action, Status: string(target), Affected: int(affected), Reason: req.Reason,
	}, nil
}

func (s *Service) applyRetryFailed(ctx context.Context, db *sql.DB, campaignID string, req ActionRequest) (*ActionResponse, error) {
	// Only INSTALL_FAILED tasks can be retried.
	targets := req.TargetTaskIDs
	if len(targets) == 0 {
		// All INSTALL_FAILED tasks in this campaign.
		rows, err := db.QueryContext(ctx, `SELECT task_id FROM ota_install_tasks WHERE campaign_id = ? AND status = 'INSTALL_FAILED'`, campaignID)
		if err != nil {
			if isTableMissing(err) {
				return nil, ErrTableMissing
			}
			return nil, fmt.Errorf("query failed tasks: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return nil, err
			}
			targets = append(targets, id)
		}
	}

	// Verify each target is INSTALL_FAILED; reject otherwise.
	for _, tid := range targets {
		var status string
		err := db.QueryRowContext(ctx, `SELECT status FROM ota_install_tasks WHERE task_id = ? AND campaign_id = ?`, tid, campaignID).Scan(&status)
		if err != nil {
			return nil, fmt.Errorf("%w: task %s not found", ErrValidation, tid)
		}
		if status != StatusInstallFailed {
			return nil, fmt.Errorf("%w: RETRY_FAILED only acts on INSTALL_FAILED tasks (task %s has status %s)", ErrConflict, tid, status)
		}
	}

	// Reset each task to PENDING.
	affected := 0
	for _, tid := range targets {
		_, err := db.ExecContext(ctx, `
			UPDATE ota_install_tasks
			SET status = 'PENDING', phase = 'PENDING', progress = 0,
			    reason_code = NULL, error_message = NULL,
			    evidence_id = NULL, batch_id = NULL, merkle_root = NULL,
			    anchor_status = NULL, tx_hash = NULL, block_number = NULL,
			    started_at = NULL, completed_at = NULL
			WHERE task_id = ? AND campaign_id = ? AND status = 'INSTALL_FAILED'
		`, tid, campaignID)
		if err != nil {
			continue
		}
		affected++
	}
	s.writeAudit(ctx, db, "campaign.retry_failed", campaignID, fmt.Sprintf("retried %d tasks", affected))
	return &ActionResponse{
		CampaignID: campaignID, Action: "RETRY_FAILED", Status: "RUNNING", Affected: affected, Reason: req.Reason,
	}, nil
}

func (s *Service) applyClose(ctx context.Context, db *sql.DB, campaignID string, req ActionRequest) (*ActionResponse, error) {
	// All tasks must be terminal.
	var nonTerminal int
	err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM ota_install_tasks
		WHERE campaign_id = ? AND status NOT IN ('INSTALL_SUCCESS','INSTALL_FAILED','SKIPPED','REVOKED')
	`, campaignID).Scan(&nonTerminal)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("check non-terminal: %w", err)
	}
	if nonTerminal > 0 {
		return nil, fmt.Errorf("%w: %d tasks are not in terminal state", ErrConflict, nonTerminal)
	}
	// CARD-04 / P3-03: CLOSE maps to the canonical COMPLETED terminal through
	// the single transition service.
	target, terr := otacampaignsvc.Transition(ctx, db, campaignID, otacampaignsvc.ActionComplete, otacampaignsvc.AuthGranted)
	if terr != nil {
		return nil, terr
	}
	s.writeAudit(ctx, db, "campaign.close", campaignID, req.Reason)
	return &ActionResponse{
		CampaignID: campaignID, Action: "CLOSE", Status: string(target), Reason: req.Reason,
	}, nil
}

// writeAudit records an operator audit log entry for the action.
func (s *Service) writeAudit(ctx context.Context, db *sql.DB, action, campaignID, reason string) {
	if db == nil {
		return
	}
	_, _ = db.ExecContext(ctx, `
		INSERT INTO operator_audit_logs (action, status, target_type, target_id, reason, request_path, created_at)
		VALUES (?, 'success', 'campaign', ?, ?, '/api/v1/ota/campaigns/actions', NOW())
	`, action, campaignID, reason)
}

// CreateTasksForCampaign creates one ota_install_tasks row per target
// (vehicle_id, gateway_id) pair. Called by CreateCampaign / StartCampaign.
//
// Idempotent: re-running for the same campaign is a no-op for existing
// (campaign_id, vehicle_id, gateway_id) tuples.
type CreateTasksInput struct {
	CampaignID     string
	ReleaseID      string
	TargetVersion  string
	Targets        []CreateTaskTarget
}

// CreateTaskTarget is a single (vehicle_id, gateway_id, current_version) target.
type CreateTaskTarget struct {
	VehicleID      string
	GatewayID      string
	CurrentVersion string
}

// CreateTasksResult reports how many tasks were created / existing / failed.
type CreateTasksResult struct {
	Created  int
	Existing int
	Failed   int
}

// CreateTasksForCampaign inserts one task per target with status=PENDING,
// phase=PENDING, progress=0.
func (s *Service) CreateTasksForCampaign(ctx context.Context, db *sql.DB, in CreateTasksInput) (*CreateTasksResult, error) {
	if db == nil {
		return nil, fmt.Errorf("otainstalltaskssvc: db not configured")
	}
	if in.CampaignID == "" || in.ReleaseID == "" {
		return nil, fmt.Errorf("campaign_id and release_id are required")
	}
	out := &CreateTasksResult{}
	now := time.Now()
	for _, t := range in.Targets {
		if t.VehicleID == "" || t.GatewayID == "" {
			out.Failed++
			continue
		}
		taskID := fmt.Sprintf("TASK-%s-%s-%d", in.CampaignID, t.VehicleID, now.UnixNano())
		// Use INSERT IGNORE so re-running for an existing (campaign_id,
		// vehicle_id, gateway_id) tuple is a no-op (idempotent). The unique
		// constraint uq_oit_task enforces this.
		res, err := db.ExecContext(ctx, `
			INSERT IGNORE INTO ota_install_tasks
				(task_id, campaign_id, release_id, vehicle_id, gateway_id,
				 current_version, target_version, phase, status, progress, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'PENDING', 'PENDING', 0, ?, ?)
		`, taskID, in.CampaignID, in.ReleaseID, t.VehicleID, t.GatewayID,
			t.CurrentVersion, in.TargetVersion, now, now)
		if err != nil {
			if isTableMissing(err) {
				return nil, ErrTableMissing
			}
			out.Failed++
			continue
		}
		if rows, _ := res.RowsAffected(); rows > 0 {
			out.Created++
		} else {
			out.Existing++
		}
	}
	return out, nil
}

// UpdatePrecheckResult writes precheck_status and precheck_result_json for
// existing tasks. Called by /ota/campaigns/precheck when campaign_id is set.
func (s *Service) UpdatePrecheckResult(ctx context.Context, db *sql.DB, campaignID string, precheckJSON []PrecheckTargetJSON) error {
	if db == nil || campaignID == "" || len(precheckJSON) == 0 {
		return nil
	}
	for _, t := range precheckJSON {
		status := "BLOCKED"
		if t.Status == "READY" {
			status = "READY"
		} else if t.Status == "WARNING" {
			status = "WARNING"
		}
		jsonBytes, err := json.Marshal(t)
		if err != nil {
			continue
		}
		_, _ = db.ExecContext(ctx, `
			UPDATE ota_install_tasks
			SET precheck_status = ?, precheck_result_json = CAST(? AS JSON)
			WHERE campaign_id = ? AND vehicle_id = ?
		`, status, string(jsonBytes), campaignID, t.VehicleID)
	}
	return nil
}

// PrecheckTargetJSON is a single target's precheck result, used for storage.
type PrecheckTargetJSON struct {
	VehicleID    string        `json:"vehicle_id"`
	GatewayID    string        `json:"gateway_id"`
	Status       string        `json:"status"` // READY | BLOCKED | WARNING
	Checks       []CheckJSON   `json:"checks"`
	BlockReasons []string      `json:"block_reasons"`
}

// CheckJSON is a single check result for storage.
type CheckJSON struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// UpdateFromGatewayInstallResult is called by the evidence handler when a
// Gateway reports an OTA_INSTALL_RESULT event. It updates the matching task's
// phase / status / progress / reason_code / error_message / evidence_id.
//
// matchingKey = (campaign_id, vehicle_id, gateway_id). If campaign_id is
// missing from the payload, no update is performed (returns nil).
type GatewayInstallResult struct {
	CampaignID    string
	VehicleID     string
	GatewayID     string
	EvidenceID    string
	Decision      string // ALLOW / DENY
	ReasonCode    string // INSTALL_OK / INSTALL_FAIL_*
	SimulatorRes  string // INSTALLED / FAILED
	ErrorMessage  string
}

// UpdateFromGatewayInstallResult writes the Gateway-reported install outcome
// back to the matching ota_install_tasks row.
func (s *Service) UpdateFromGatewayInstallResult(ctx context.Context, db *sql.DB, r GatewayInstallResult) error {
	if db == nil {
		return nil
	}
	if r.CampaignID == "" || r.VehicleID == "" || r.GatewayID == "" {
		// No campaign context — cannot associate. Not an error.
		return nil
	}
	// Determine new status / phase from the install result.
	newStatus := StatusRunning
	newPhase := "INSTALLING"
	progress := 50
	if r.Decision == "ALLOW" && r.ReasonCode == "INSTALL_OK" && r.SimulatorRes == "INSTALLED" {
		newStatus = StatusInstallSuccess
		newPhase = "INSTALL_SUCCESS"
		progress = 100
	} else if r.Decision == "DENY" || r.ReasonCode != "" && r.ReasonCode != "INSTALL_OK" {
		newStatus = StatusInstallFailed
		newPhase = "INSTALL_FAILED"
		progress = 100
	}
	now := time.Now()
	var completedAt interface{}
	if newStatus == StatusInstallSuccess || newStatus == StatusInstallFailed {
		completedAt = now
	}
	var reasonCode, errMsg interface{}
	if r.ReasonCode != "" {
		reasonCode = r.ReasonCode
	}
	if r.ErrorMessage != "" {
		errMsg = r.ErrorMessage
	}
	var evidenceID interface{}
	if r.EvidenceID != "" {
		evidenceID = r.EvidenceID
	}
	_, err := db.ExecContext(ctx, `
		UPDATE ota_install_tasks
		SET status = ?, phase = ?, progress = ?,
		    reason_code = ?, error_message = ?,
		    evidence_id = ?,
		    completed_at = COALESCE(?, completed_at),
		    updated_at = NOW()
		WHERE campaign_id = ? AND vehicle_id = ? AND gateway_id = ?
	`, newStatus, newPhase, progress, reasonCode, errMsg, evidenceID, completedAt,
		r.CampaignID, r.VehicleID, r.GatewayID)
	if err != nil {
		if isTableMissing(err) {
			return nil // table not present — silently skip (do not block evidence write)
		}
		return fmt.Errorf("update install task from gateway: %w", err)
	}
	return nil
}

// isTableMissing returns true if the error indicates the table does not exist.
func isTableMissing(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return contains(msg, "no such table") || contains(msg, "doesn't exist") ||
		contains(msg, "Unknown table") || contains(msg, "Unknown column") ||
		contains(msg, "Table") && contains(msg, "doesn't exist")
}

func contains(s, sub string) bool {
	if len(sub) == 0 {
		return false
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// lowerString returns the lowercase version of s (helper to avoid importing
// strings just for one call).
func lowerString(s string) string {
	out := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		out[i] = c
	}
	return string(out)
}
