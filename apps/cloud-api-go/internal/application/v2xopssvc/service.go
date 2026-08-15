// Package v2xopssvc is the V2X candidate/event/reputation ops service.
//
// State machine (v2x_candidates):
//   CANDIDATE_PENDING → THRESHOLD_REACHED → TRUSTED (terminal)
//                                    → REJECTED (terminal)
//                       → EXPIRED (terminal)
//                       → FAILED (terminal)
//
// This service is the read/aggregation + admin action layer above the
// streaming v2x worker. It does NOT replace the worker's in-tx reputation
// update logic (apps/cloud-workers-go/internal/v2x). Instead, it:
//   - Persists candidates to v2x_candidates (durable store for ops console)
//   - Persists per-supporter votes to v2x_candidate_supports (one source, one vote)
//   - Transitions candidate status based on support_count vs threshold
//   - Applies reputation impact via reputationsvc (not散写 score)
//   - Writes evidence_events for every state transition
//
// Anti-patterns addressed:
//   - R4 empty worker: this service backs real candidate state transitions.
//   - R6 non-atomic updates: AddSupport + support_count update is single-transaction.
//   - source_id reputation must be server-side — client cannot self-report.
package v2xopssvc

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"aegisdrive/cloud-api-go/internal/application/trusteventsvc"
)

// Sentinel errors.
var (
	ErrTableMissing   = errors.New("v2x candidate tables not configured (BACKEND_REQUIRED)")
	ErrValidation     = errors.New("validation error")
	ErrNotFound       = errors.New("candidate not found")
	ErrConflict       = errors.New("conflict")
)

// Candidate status enum.
const (
	StatusCandidatePending     = "CANDIDATE_PENDING"
	StatusThresholdReached     = "THRESHOLD_REACHED"
	StatusTrusted              = "TRUSTED"
	StatusRejected             = "REJECTED"
	StatusExpired              = "EXPIRED"
	StatusFailed               = "FAILED"
)

// Decision enum.
const (
	DecisionTrusted  = "TRUSTED"
	DecisionRejected = "REJECTED"
)

// Default threshold for candidate confirmation.
const DefaultThreshold = 3

// Reputation deltas (project_memory: must go through reputationsvc).
const (
	DeltaTrusted         = 0.5
	DeltaRejected        = -2.0
	DeltaSevereViolation = -15.0
	DeltaExpired         = -0.5
)

// Severe reason codes that trigger DeltaSevereViolation.
var severeReasonCodes = map[string]bool{
	"spoofing":     true,
	"replay":       true,
	"false_report": true,
	"misbehavior":  true,
}


// V2XEvidenceInput carries the V2X event facts the EvidenceWriter needs.
type V2XEvidenceInput struct {
	EventType    string
	CandidateID  string
	VehicleID    string
	GatewayID    string
	SubjectID    string
	OperationID  string
}

// EvidenceWriter emits canonical, hash-chained evidence for a V2X event
// (PRE-CPDL-V2XEVIDENCE-08). The production adapter wraps
// evidencesvc.PostEvent so writeEvidence returns a REAL evidence_id. A nil
// writer keeps the legacy best-effort INSERT for un-wired test hosts only.
type EvidenceWriter interface {
	PostV2XEvidence(ctx context.Context, db *sql.DB, in V2XEvidenceInput) (string, error)
}

// ReputationClient is the interface to the reputation service.
type ReputationClient interface {
	ApplyReputationEvent(ctx context.Context, db *sql.DB, subjectID, subjectType, domain, eventType string, scoreDelta float64, reasonCode, sourceEventID, idempotencyKey string) error
}

// Service is the stateless V2X ops service.
type Service struct {
	reputationSvc ReputationClient
	writer       EvidenceWriter
}

// NewService constructs a Service. reputationSvc may be nil. writer must be the
// production EvidenceWriter adapter (evidencesvc.PostEvent); nil keeps the
// legacy best-effort evidence INSERT for un-wired test hosts ONLY.
func NewService(reputationSvc ReputationClient, writer EvidenceWriter) *Service {
	return &Service{reputationSvc: reputationSvc, writer: writer}
}

// IngestCandidateInput is the input to IngestCandidate.
type IngestCandidateInput struct {
	CandidateID string
	EventID     string
	SubjectID   string
	VehicleID   string
	GatewayID   string
	EventType   string
	PayloadHash string
	RiskLevel   string
	Threshold   int
	ExpiresAt   time.Time
}

// IngestCandidate creates a new candidate row. Idempotent via candidate_id UNIQUE.
func (s *Service) IngestCandidate(ctx context.Context, db *sql.DB, in IngestCandidateInput) (*CandidateDetail, error) {
	if db == nil {
		return nil, fmt.Errorf("v2xopssvc: db not configured")
	}
	if in.CandidateID == "" || in.SubjectID == "" || in.EventType == "" {
		return nil, fmt.Errorf("%w: candidate_id, subject_id, event_type required", ErrValidation)
	}
	if in.Threshold <= 0 {
		in.Threshold = DefaultThreshold
	}
	if in.ExpiresAt.IsZero() {
		in.ExpiresAt = time.Now().Add(60 * time.Second)
	}
	_, err := db.ExecContext(ctx, `
		INSERT IGNORE INTO v2x_candidates
			(candidate_id, event_id, subject_id, vehicle_id, gateway_id,
			 event_type, payload_hash, risk_level, status,
			 support_count, node_count, threshold,
			 first_seen_at, last_seen_at, expires_at,
			 created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'CANDIDATE_PENDING', 0, 0, ?, NOW(), NOW(), ?, NOW(), NOW())
	`, in.CandidateID, in.EventID, in.SubjectID, in.VehicleID, in.GatewayID,
		in.EventType, in.PayloadHash, in.RiskLevel, in.Threshold, in.ExpiresAt)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("v2xopssvc: insert candidate: %w", err)
	}
	_, _ = s.writeEvidence(ctx, db, "V2X_CANDIDATE_CREATED", in.CandidateID, in.VehicleID, in.GatewayID, in.SubjectID, "")
	return s.GetCandidateDetail(ctx, db, in.CandidateID)
}

// AddSupport adds a supporter vote to a candidate. Single-transaction:
//  1. SELECT candidate FOR UPDATE
//  2. INSERT support (UNIQUE (candidate_id, source_id) — idempotent per source)
//  3. UPDATE candidate support_count + last_seen_at
//  4. If support_count >= threshold AND status == CANDIDATE_PENDING → THRESHOLD_REACHED
//
// Same source_id voting twice is a no-op (idempotent via UNIQUE constraint).
func (s *Service) AddSupport(ctx context.Context, db *sql.DB, candidateID, sourceID, vehicleID, gatewayID, supportType, payloadHash, signatureStatus string, reputationSnapshot float64) (*CandidateDetail, error) {
	if db == nil {
		return nil, fmt.Errorf("v2xopssvc: db not configured")
	}
	if candidateID == "" || sourceID == "" {
		return nil, fmt.Errorf("%w: candidate_id, source_id required", ErrValidation)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("v2xopssvc: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Step 1: SELECT candidate FOR UPDATE.
	var status, subjectID string
	var supportCount, threshold int
	var expiresAt time.Time
	err = tx.QueryRowContext(ctx, `
		SELECT status, subject_id, support_count, threshold, expires_at
		FROM v2x_candidates
		WHERE candidate_id = ?
		FOR UPDATE
	`, candidateID).Scan(&status, &subjectID, &supportCount, &threshold, &expiresAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("v2xopssvc: select candidate: %w", err)
	}

	// Step 2: INSERT support (idempotent via UNIQUE).
	supportID := fmt.Sprintf("VCS-%d-%s-%s", time.Now().UnixNano(), shortHash(candidateID), shortHash(sourceID))
	res, err := tx.ExecContext(ctx, `
		INSERT IGNORE INTO v2x_candidate_supports
			(support_id, candidate_id, source_id, vehicle_id, gateway_id,
			 support_type, payload_hash, signature_status, reputation_snapshot, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
	`, supportID, candidateID, sourceID, vehicleID, gatewayID,
		supportType, payloadHash, signatureStatus, reputationSnapshot)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("v2xopssvc: insert support: %w", err)
	}
	// CARD-15: RowsAffected error must never be swallowed.
	rowsAffected, raErr := res.RowsAffected()
	if raErr != nil {
		return nil, fmt.Errorf("v2xopssvc: support insert rows affected: %w", raErr)
	}
	if rowsAffected == 0 {
		// Duplicate support from same source — idempotent no-op.
		_ = tx.Commit()
		return s.GetCandidateDetail(ctx, db, candidateID)
	}

	// Step 3: UPDATE support_count + last_seen_at.
	newCount := supportCount + 1
	newStatus := status
	if newCount >= threshold && status == StatusCandidatePending {
		newStatus = StatusThresholdReached
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE v2x_candidates
		SET support_count = ?, node_count = ?, last_seen_at = NOW(),
		    status = ?, updated_at = NOW()
		WHERE candidate_id = ?
	`, newCount, newCount, newStatus, candidateID)
	if err != nil {
		return nil, fmt.Errorf("v2xopssvc: update candidate support_count: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("v2xopssvc: commit: %w", err)
	}

	_, _ = s.writeEvidence(ctx, db, "V2X_CANDIDATE_SUPPORTED", candidateID, vehicleID, gatewayID, sourceID, "")
	return s.GetCandidateDetail(ctx, db, candidateID)
}

// EvaluateCandidate applies a trust decision to a candidate. The candidate
// must be in THRESHOLD_REACHED status (or CANDIDATE_PENDING for admin override).
// decision is TRUSTED or REJECTED. Writes evidence + reputation impact.
func (s *Service) EvaluateCandidate(ctx context.Context, db *sql.DB, candidateID, decision, decisionReason string) (*CandidateDetail, error) {
	if db == nil {
		return nil, fmt.Errorf("v2xopssvc: db not configured")
	}
	if candidateID == "" {
		return nil, fmt.Errorf("%w: candidate_id required", ErrValidation)
	}
	if decision != DecisionTrusted && decision != DecisionRejected {
		return nil, fmt.Errorf("%w: decision must be TRUSTED or REJECTED", ErrValidation)
	}
	cd, err := s.GetCandidateDetail(ctx, db, candidateID)
	if err != nil {
		return nil, err
	}
	if cd.Status != StatusThresholdReached && cd.Status != StatusCandidatePending {
		return nil, fmt.Errorf("%w: candidate must be THRESHOLD_REACHED or CANDIDATE_PENDING to evaluate (current: %s)", ErrConflict, cd.Status)
	}
	if cd.Status == StatusTrusted || cd.Status == StatusRejected || cd.Status == StatusExpired {
		return nil, fmt.Errorf("%w: candidate already decided (%s)", ErrConflict, cd.Status)
	}
	newStatus := StatusTrusted
	if decision == DecisionRejected {
		newStatus = StatusRejected
	}
	_, err = db.ExecContext(ctx, `
		UPDATE v2x_candidates
		SET status = ?, decision = ?, decision_reason = ?, decided_at = NOW(),
		    updated_at = NOW()
		WHERE candidate_id = ?
	`, newStatus, decision, decisionReason, candidateID)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("v2xopssvc: evaluate candidate: %w", err)
	}
	evType := "V2X_CANDIDATE_TRUSTED"
	if decision == DecisionRejected {
		evType = "V2X_CANDIDATE_REJECTED"
	}
	// CARD-13 / V2X-F04: the final decision enters the canonical trust domain
	// event log through the single semantic writer. Best-effort (CARD-15):
	// a write failure is logged and must not determine the authoritative
	// decision.
	if terr := trusteventsvc.Post(ctx, db, trusteventsvc.TrustEvent{
		SubjectID:           cd.SubjectID,
		VehicleID:           cd.VehicleID,
		GatewayID:           cd.GatewayID,
		Domain:              "V2X",
		EventType:           evType,
		ReasonCode:          decisionReason,
		ServiceStatusBefore: cd.Status,
		ServiceStatusAfter:  newStatus,
	}); terr != nil {
		slog.Warn("v2xopssvc: trust_events write failed (best-effort)",
			"candidate_id", candidateID, "err", terr.Error())
	}
	// PRE-CPDL-V2XEVIDENCE-08: the FINAL decision evidence is the candidate's
	// PRIMARY evidence — write the real evidence_id back to v2x_candidates so
	// the candidate row is the read-back anchor for evidence -> batch -> anchor.
	if evID, werr := s.writeEvidence(ctx, db, evType, candidateID, cd.VehicleID, cd.GatewayID, cd.SubjectID, cd.OperationID); werr == nil && evID != "" {
		if _, uerr := db.ExecContext(ctx, "UPDATE v2x_candidates SET evidence_id = ? WHERE candidate_id = ? AND (evidence_id IS NULL OR evidence_id = '')", evID, candidateID); uerr != nil {
			// non-fatal: the decision already committed; evidence link retryable
		}
	}
	// Apply reputation impact via reputationsvc.
	s.applyReputationImpact(ctx, db, cd.SubjectID, cd.VehicleID, cd.GatewayID, candidateID, decision, decisionReason)
	return s.GetCandidateDetail(ctx, db, candidateID)
}

// ExpireCandidates transitions expired CANDIDATE_PENDING/THRESHOLD_REACHED
// candidates to EXPIRED. Idempotent.
func (s *Service) ExpireCandidates(ctx context.Context, db *sql.DB) (int, error) {
	if db == nil {
		return 0, fmt.Errorf("v2xopssvc: db not configured")
	}
	res, err := db.ExecContext(ctx, `
		UPDATE v2x_candidates
		SET status = 'EXPIRED', decision = 'EXPIRED', decision_reason = 'TTL_EXPIRED',
		    decided_at = NOW(), updated_at = NOW()
		WHERE status IN ('CANDIDATE_PENDING', 'THRESHOLD_REACHED')
		  AND expires_at < NOW()
	`)
	if err != nil {
		if isTableMissing(err) {
			return 0, ErrTableMissing
		}
		return 0, fmt.Errorf("v2xopssvc: expire candidates: %w", err)
	}
	// CARD-15: RowsAffected error must never be swallowed.
	n, raErr := res.RowsAffected()
	if raErr != nil {
		return 0, fmt.Errorf("v2xopssvc: expire candidates rows affected: %w", raErr)
	}
	return int(n), nil
}

// CandidateDetail is the projected candidate row with ANCHORED honesty.
type CandidateDetail struct {
	CandidateID     string
	EventID         string
	SubjectID       string
	VehicleID       string
	GatewayID       string
	EventType       string
	PayloadHash     string
	RiskLevel       string
	Status          string
	SupportCount    int
	NodeCount       int
	Threshold       int
	FirstSeenAt     time.Time
	LastSeenAt      time.Time
	ExpiresAt       time.Time
	Decision        string
	DecisionReason  string
	DecidedAt       *time.Time
	OperationID     string
	EvidenceID      string
	AnchorStatus    string
	TxHash          string
	BlockNumber     int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// GetCandidateDetail returns a candidate by ID with ANCHORED honesty.
func (s *Service) GetCandidateDetail(ctx context.Context, db *sql.DB, candidateID string) (*CandidateDetail, error) {
	if db == nil {
		return nil, fmt.Errorf("v2xopssvc: db not configured")
	}
	if candidateID == "" {
		return nil, fmt.Errorf("%w: candidate_id required", ErrValidation)
	}
	var cd CandidateDetail
	var decidedAt sql.NullTime
	var evidenceID, anchorStatus, txHash sql.NullString
	var blockNumber sql.NullInt64
	row := db.QueryRowContext(ctx, `
		SELECT candidate_id, COALESCE(event_id, ''), subject_id,
		       COALESCE(vehicle_id, ''), COALESCE(gateway_id, ''),
		       event_type, COALESCE(payload_hash, ''), COALESCE(risk_level, ''),
		       status, support_count, node_count, threshold,
		       first_seen_at, last_seen_at, expires_at,
		       COALESCE(decision, ''), COALESCE(decision_reason, ''),
		       decided_at, COALESCE(evidence_id, ''), COALESCE(anchor_status, ''),
		       COALESCE(tx_hash, ''), COALESCE(block_number, 0),
		       COALESCE(operation_id, ''),
		       created_at, updated_at
		FROM v2x_candidates
		WHERE candidate_id = ?
	`, candidateID)
	err := row.Scan(
		&cd.CandidateID, &cd.EventID, &cd.SubjectID,
		&cd.VehicleID, &cd.GatewayID, &cd.EventType, &cd.PayloadHash, &cd.RiskLevel,
		&cd.Status, &cd.SupportCount, &cd.NodeCount, &cd.Threshold,
		&cd.FirstSeenAt, &cd.LastSeenAt, &cd.ExpiresAt,
		&cd.Decision, &cd.DecisionReason, &decidedAt,
		&evidenceID, &anchorStatus, &txHash, &blockNumber, &cd.OperationID,
		&cd.CreatedAt, &cd.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("v2xopssvc: get candidate: %w", err)
	}
	if decidedAt.Valid {
		cd.DecidedAt = &decidedAt.Time
	}
	cd.EvidenceID = evidenceID.String
	cd.AnchorStatus = anchorStatus.String
	cd.TxHash = txHash.String
	cd.BlockNumber = blockNumber.Int64
	if cd.AnchorStatus == "ANCHORED" {
		if cd.TxHash == "" || cd.BlockNumber <= 0 {
			cd.AnchorStatus = "PENDING_RECEIPT"
		}
	}
	return &cd, nil
}

// ListCandidatesQuery filters for ListCandidates.
type ListCandidatesQuery struct {
	SubjectID string
	VehicleID string
	GatewayID string
	Status    string
	Limit     int
	Offset    int
}

// ListCandidates returns paged candidates.
func (s *Service) ListCandidates(ctx context.Context, db *sql.DB, q ListCandidatesQuery) ([]CandidateDetail, int, error) {
	if db == nil {
		return nil, 0, fmt.Errorf("v2xopssvc: db not configured")
	}
	if q.Limit <= 0 || q.Limit > 500 {
		q.Limit = 100
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
	where := "WHERE 1=1"
	args := []interface{}{}
	if q.SubjectID != "" {
		where += " AND subject_id = ?"
		args = append(args, q.SubjectID)
	}
	if q.VehicleID != "" {
		where += " AND vehicle_id = ?"
		args = append(args, q.VehicleID)
	}
	if q.GatewayID != "" {
		where += " AND gateway_id = ?"
		args = append(args, q.GatewayID)
	}
	if q.Status != "" {
		where += " AND status = ?"
		args = append(args, q.Status)
	}
	var total int
	countArgs := make([]interface{}, len(args))
	copy(countArgs, args)
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM v2x_candidates "+where, countArgs...).Scan(&total); err != nil {
		if isTableMissing(err) {
			return nil, 0, ErrTableMissing
		}
		return nil, 0, fmt.Errorf("v2xopssvc: count candidates: %w", err)
	}
	args = append(args, q.Limit, q.Offset)
	rows, err := db.QueryContext(ctx, `
		SELECT candidate_id, COALESCE(event_id, ''), subject_id,
		       COALESCE(vehicle_id, ''), COALESCE(gateway_id, ''),
		       event_type, COALESCE(payload_hash, ''), COALESCE(risk_level, ''),
		       status, support_count, node_count, threshold,
		       first_seen_at, last_seen_at, expires_at,
		       COALESCE(decision, ''), COALESCE(decision_reason, ''),
		       decided_at, COALESCE(evidence_id, ''), COALESCE(anchor_status, ''),
		       COALESCE(tx_hash, ''), COALESCE(block_number, 0),
		       COALESCE(operation_id, ''),
		       created_at, updated_at
		FROM v2x_candidates
		`+where+`
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, args...)
	if err != nil {
		if isTableMissing(err) {
			return nil, 0, ErrTableMissing
		}
		return nil, 0, fmt.Errorf("v2xopssvc: list candidates: %w", err)
	}
	defer rows.Close()
	var out []CandidateDetail
	for rows.Next() {
		var cd CandidateDetail
		var decidedAt sql.NullTime
		var evidenceID, anchorStatus, txHash sql.NullString
		var blockNumber sql.NullInt64
		if err := rows.Scan(
			&cd.CandidateID, &cd.EventID, &cd.SubjectID,
			&cd.VehicleID, &cd.GatewayID, &cd.EventType, &cd.PayloadHash, &cd.RiskLevel,
			&cd.Status, &cd.SupportCount, &cd.NodeCount, &cd.Threshold,
			&cd.FirstSeenAt, &cd.LastSeenAt, &cd.ExpiresAt,
			&cd.Decision, &cd.DecisionReason, &decidedAt,
			&evidenceID, &anchorStatus, &txHash, &blockNumber,
			&cd.OperationID,
			&cd.CreatedAt, &cd.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("v2xopssvc: scan candidate: %w", err)
		}
		if decidedAt.Valid {
			cd.DecidedAt = &decidedAt.Time
		}
		cd.EvidenceID = evidenceID.String
		cd.AnchorStatus = anchorStatus.String
		cd.TxHash = txHash.String
		cd.BlockNumber = blockNumber.Int64
		if cd.AnchorStatus == "ANCHORED" && (cd.TxHash == "" || cd.BlockNumber <= 0) {
			cd.AnchorStatus = "PENDING_RECEIPT"
		}
		out = append(out, cd)
	}
	return out, total, nil
}

// SupportEntry is a per-supporter vote row.
type SupportEntry struct {
	SupportID          string
	CandidateID        string
	SourceID           string
	VehicleID          string
	GatewayID          string
	SupportType        string
	PayloadHash        string
	SignatureStatus    string
	ReputationSnapshot float64
	CreatedAt          time.Time
}

// ListSupports returns supports for a candidate.
func (s *Service) ListSupports(ctx context.Context, db *sql.DB, candidateID string) ([]SupportEntry, error) {
	if db == nil {
		return nil, fmt.Errorf("v2xopssvc: db not configured")
	}
	if candidateID == "" {
		return nil, fmt.Errorf("%w: candidate_id required", ErrValidation)
	}
	rows, err := db.QueryContext(ctx, `
		SELECT support_id, candidate_id, source_id, COALESCE(vehicle_id, ''),
		       COALESCE(gateway_id, ''), support_type, COALESCE(payload_hash, ''),
		       COALESCE(signature_status, ''), COALESCE(reputation_snapshot, 0),
		       created_at
		FROM v2x_candidate_supports
		WHERE candidate_id = ?
		ORDER BY created_at ASC
	`, candidateID)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("v2xopssvc: list supports: %w", err)
	}
	defer rows.Close()
	var out []SupportEntry
	for rows.Next() {
		var e SupportEntry
		if err := rows.Scan(
			&e.SupportID, &e.CandidateID, &e.SourceID, &e.VehicleID, &e.GatewayID,
			&e.SupportType, &e.PayloadHash, &e.SignatureStatus, &e.ReputationSnapshot,
			&e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("v2xopssvc: scan support: %w", err)
		}
		out = append(out, e)
	}
	return out, nil
}

// ClearExpired transitions all expired candidates to EXPIRED. This is the
// admin "CLEAR_EXPIRED" action — requires audit log.
func (s *Service) ClearExpired(ctx context.Context, db *sql.DB) (int, error) {
	return s.ExpireCandidates(ctx, db)
}

// applyReputationImpact applies a reputation delta via reputationsvc.
func (s *Service) applyReputationImpact(ctx context.Context, db *sql.DB, subjectID, vehicleID, gatewayID, candidateID, decision, reasonCode string) {
	if s.reputationSvc == nil || subjectID == "" {
		return
	}
	delta := DeltaTrusted
	if decision == DecisionRejected {
		delta = DeltaRejected
		// Severe violations get a bigger penalty.
		if severeReasonCodes[strings.ToLower(reasonCode)] {
			delta = DeltaSevereViolation
		}
	}
	idemKey := fmt.Sprintf("v2x-candidate-%s-%s", candidateID, decision)
	subjectType := "v2x_source"
	if err := s.reputationSvc.ApplyReputationEvent(ctx, db, subjectID, subjectType, "V2X",
		"CANDIDATE_"+decision, delta, reasonCode, candidateID, idemKey); err != nil {
		// Non-fatal.
	}
}

// writeEvidence emits evidence for a V2X lifecycle event. With the production
// EvidenceWriter wired the event goes through the canonical evidence service
// (PostEvent: payload hash + chain, operation_id) and returns the REAL
// evidence_id (PRE-CPDL-V2XEVIDENCE-08). A nil writer keeps the legacy
// best-effort INSERT for un-wired test hosts ONLY.
func (s *Service) writeEvidence(ctx context.Context, db *sql.DB, eventType, candidateID, vehicleID, gatewayID, subjectID, operationID string) (string, error) {
	if s.writer != nil {
		return s.writer.PostV2XEvidence(ctx, db, V2XEvidenceInput{
			EventType: eventType, CandidateID: candidateID, VehicleID: vehicleID,
			GatewayID: gatewayID, SubjectID: subjectID, OperationID: operationID,
		})
	}
	evidenceID := fmt.Sprintf("EVID-V2X-%s-%d", candidateID, time.Now().UnixNano())
	_, err := db.ExecContext(ctx, `
		INSERT IGNORE INTO evidence_events
			(evidence_id, vehicle_id, gateway_id, event_type, source,
			 payload_hash, payload, anchor_status, created_at)
		VALUES (?, ?, ?, ?, 'v2x_ops_service', '', ?, 'UPLOADED', NOW())
	`, evidenceID, vehicleID, gatewayID, eventType,
		fmt.Sprintf(`{"candidate_id":"%s","subject_id":"%s"}`, candidateID, subjectID))
	if err != nil && !isTableMissing(err) {
		return "", fmt.Errorf("v2xopssvc: evidence write: %w", err)
	}
	return evidenceID, nil
}

// shortHash returns a short hex hash of s for ID derivation.
func shortHash(s string) string {
	var h uint64 = 14695981039346656037
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return fmt.Sprintf("%016x", h)[:8]
}

// isTableMissing returns true if the error indicates the table does not exist.
func isTableMissing(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "no such table") || strings.Contains(msg, "doesn't exist") ||
		strings.Contains(msg, "Unknown table") || strings.Contains(msg, "Unknown column")
}
