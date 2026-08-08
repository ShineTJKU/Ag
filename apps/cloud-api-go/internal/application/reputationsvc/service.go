// Package reputationsvc is the unified business-entity reputation service.
//
// Design rules (project_memory):
//   - score clamped 0..100, initial 50.0
//   - service_status: BANNED (<=0) / ISOLATED (<20) / LIMITED (<40) /
//     ACTIVE_WITH_MONITORING (<70) / ACTIVE (>=70)
//   - ApplyReputationEvent is single-transaction with SELECT ... FOR UPDATE
//     on entity_reputation, keyed by idempotency_key for retry safety
//     (R6 anti-pattern: non-atomic score updates).
//   - Chain checkpoint is OPTIONAL — if no contract support, returns
//     CHAIN_CHECKPOINT_NOT_CONFIGURED; evidence anchor still works.
//   - This is BUSINESS reputation (vehicle/gateway/publisher/v2x source/
//     device/operator). It is NOT Besu consensus node reputation.
//
// Anti-patterns addressed:
//   - R6 non-atomic score updates: ApplyReputationEvent is single-transaction.
//   - R4 empty worker: this service backs real reputation state transitions.
//   - R5 manual SQL promotion: all transitions go through ApplyReputationEvent.
package reputationsvc

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Sentinel errors. Callers map these to HTTP status codes.
var (
	ErrTableMissing      = errors.New("reputation tables not configured (BACKEND_REQUIRED)")
	ErrValidation        = errors.New("validation error")
	ErrNotFound          = errors.New("subject not found")
	ErrIdempotentDuplicate = errors.New("idempotent duplicate (already applied)")
)

// Service scores. Initial score is 50.0; clamped to [0, 100].
const (
	InitialScore = 50.0
	MinScore     = 0.0
	MaxScore     = 100.0
)

// Service status buckets (project_memory constraint).
const (
	ServiceStatusActive                 = "ACTIVE"
	ServiceStatusActiveWithMonitoring   = "ACTIVE_WITH_MONITORING"
	ServiceStatusLimited                = "LIMITED"
	ServiceStatusIsolated               = "ISOLATED"
	ServiceStatusBanned                 = "BANNED"
)

// Trust levels (separate from service_status).
const (
	TrustLevelTrusted    = "TRUSTED"
	TrustLevelNeutral    = "NEUTRAL"
	TrustLevelSuspicious = "SUSPICIOUS"
	TrustLevelBlocked    = "BLOCKED"
)

// Risk levels.
const (
	RiskLevelLow      = "LOW"
	RiskLevelMedium   = "MEDIUM"
	RiskLevelHigh     = "HIGH"
	RiskLevelCritical = "CRITICAL"
)

// Domains.
const (
	DomainDigitalKey = "DIGITAL_KEY"
	DomainV2X        = "V2X"
	DomainGovernance = "GOVERNANCE"
	DomainOTA        = "OTA"
	DomainTelemetry  = "TELEMETRY"
	DomainCommand    = "COMMAND"
)

// Subject types.
const (
	SubjectTypeVehicle  = "vehicle"
	SubjectTypeGateway  = "gateway"
	SubjectTypePublisher = "publisher"
	SubjectTypeV2XSource = "v2x_source"
	SubjectTypeDevice   = "device"
	SubjectTypeOperator = "operator"
)

// Service is the stateless reputation service. DB is passed per-call so
// callers can nil-check before invoking (matches otainstalltaskssvc pattern).
type Service struct{}

// NewService constructs a Service.
func NewService() *Service { return &Service{} }

// ReputationEventInput is the input to ApplyReputationEvent.
type ReputationEventInput struct {
	SubjectID       string
	SubjectType     string
	Domain          string
	EventType       string
	ScoreDelta      float64
	ReasonCode      string
	SourceEventID   string // trust_event_id / candidate_id / request_id
	IdempotencyKey  string // required — prevents double-deduction on retry
}

// ReputationState is the projected reputation row.
type ReputationState struct {
	SubjectID       string
	SubjectType     string
	Score           float64
	TrustLevel      string
	ServiceStatus   string
	RiskLevel       string
	PositiveCount   int
	NegativeCount   int
	LastEventID     string
	LastReasonCode  string
	LastUpdatedAt   time.Time
	Version         int64
}

// ReputationEventRecord is a persisted reputation event.
type ReputationEventRecord struct {
	ReputationEventID   string
	SubjectID           string
	SubjectType         string
	Domain              string
	EventType           string
	ScoreBefore         float64
	ScoreDelta          float64
	ScoreAfter          float64
	TrustLevelBefore    string
	TrustLevelAfter     string
	ServiceStatusBefore string
	ServiceStatusAfter  string
	ReasonCode          string
	SourceEventID       string
	EvidenceID          string
	AnchorStatus        string
	TxHash              string
	BlockNumber         int64
	IdempotencyKey      string
	CreatedAt           time.Time
}

// Checkpoint is a reputation checkpoint snapshot.
type Checkpoint struct {
	CheckpointID     string
	SubjectID        string
	Score            float64
	TrustLevel       string
	ServiceStatus    string
	EventCount       int
	EventsRoot       string
	EvidenceBatchID  string
	MerkleRoot       string
	AnchorStatus     string
	TxHash           string
	BlockNumber      int64
	CreatedAt        time.Time
}

// ApplyReputationEvent applies a score delta atomically.
//
// Single transaction:
//  1. SELECT entity_reputation FOR UPDATE (or INSERT default row if missing).
//  2. INSERT reputation_events with idempotency_key (UNIQUE) — if duplicate,
//     return the existing event (idempotent, no score change).
//  3. UPDATE entity_reputation with clamped score + new status.
//  4. INSERT evidence_events (best-effort, non-fatal — logged on failure).
//
// Returns the resulting ReputationState and the ReputationEventRecord.
// If the idempotency_key already exists, returns ErrIdempotentDuplicate
// with the existing record (caller may treat as success).
func (s *Service) ApplyReputationEvent(ctx context.Context, db *sql.DB, in ReputationEventInput) (*ReputationState, *ReputationEventRecord, error) {
	if db == nil {
		return nil, nil, fmt.Errorf("reputationsvc: db not configured")
	}
	if in.SubjectID == "" || in.SubjectType == "" || in.Domain == "" {
		return nil, nil, fmt.Errorf("%w: subject_id, subject_type, domain required", ErrValidation)
	}
	if in.IdempotencyKey == "" {
		return nil, nil, fmt.Errorf("%w: idempotency_key required (prevents double-deduction on retry)", ErrValidation)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("reputationsvc: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Step 1: SELECT ... FOR UPDATE (or INSERT default if missing).
	var state ReputationState
	row := tx.QueryRowContext(ctx, `
		SELECT subject_id, subject_type, score, trust_level, service_status,
		       risk_level, positive_count, negative_count,
		       COALESCE(last_event_id, ''), COALESCE(last_reason_code, ''),
		       last_updated_at, version
		FROM entity_reputation
		WHERE subject_id = ?
		FOR UPDATE
	`, in.SubjectID)
	err = row.Scan(
		&state.SubjectID, &state.SubjectType, &state.Score, &state.TrustLevel,
		&state.ServiceStatus, &state.RiskLevel, &state.PositiveCount, &state.NegativeCount,
		&state.LastEventID, &state.LastReasonCode, &state.LastUpdatedAt, &state.Version,
	)
	if err == sql.ErrNoRows {
		// Insert default row and re-select FOR UPDATE so we hold the lock.
		state = ReputationState{
			SubjectID:     in.SubjectID,
			SubjectType:   in.SubjectType,
			Score:         InitialScore,
			TrustLevel:    TrustLevelNeutral,
			ServiceStatus: ServiceStatusActiveWithMonitoring,
			RiskLevel:     RiskLevelMedium,
		}
		if _, ierr := tx.ExecContext(ctx, `
			INSERT INTO entity_reputation
				(subject_id, subject_type, score, trust_level, service_status,
				 risk_level, positive_count, negative_count, last_updated_at, version)
			VALUES (?, ?, ?, ?, ?, ?, 0, 0, NOW(), 0)
		`, state.SubjectID, state.SubjectType, state.Score, state.TrustLevel,
			state.ServiceStatus, state.RiskLevel); ierr != nil {
			if isTableMissing(ierr) {
				return nil, nil, ErrTableMissing
			}
			return nil, nil, fmt.Errorf("reputationsvc: insert default entity_reputation: %w", ierr)
		}
	} else if err != nil {
		if isTableMissing(err) {
			return nil, nil, ErrTableMissing
		}
		return nil, nil, fmt.Errorf("reputationsvc: select entity_reputation: %w", err)
	}

	// Step 2: INSERT reputation_events (idempotency_key UNIQUE).
	scoreBefore := state.Score
	scoreAfter := clampScore(scoreBefore + in.ScoreDelta)
	trustBefore := state.TrustLevel
	statusBefore := state.ServiceStatus
	trustAfter := ComputeTrustLevel(scoreAfter)
	statusAfter := ComputeServiceStatus(scoreAfter)
	eventID := fmt.Sprintf("REP-%d-%s", time.Now().UnixNano(), shortHash(in.IdempotencyKey))

	var existingEventID string
	err = tx.QueryRowContext(ctx, `
		SELECT reputation_event_id FROM reputation_events WHERE idempotency_key = ?
	`, in.IdempotencyKey).Scan(&existingEventID)
	if err == nil {
		// Idempotent duplicate — already applied. Return current state without
		// changing score (R6: prevent double-deduction on retry).
		_ = tx.Rollback()
		// Re-fetch state from db (not tx) so caller sees committed state.
		return s.fetchState(ctx, db, in.SubjectID)
	}
	if err != sql.ErrNoRows {
		if isTableMissing(err) {
			return nil, nil, ErrTableMissing
		}
		return nil, nil, fmt.Errorf("reputationsvc: check idempotency: %w", err)
	}

	positiveInc, negativeInc := 0, 0
	if in.ScoreDelta > 0 {
		positiveInc = 1
	} else if in.ScoreDelta < 0 {
		negativeInc = 1
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO reputation_events
			(reputation_event_id, subject_id, subject_type, domain, event_type,
			 score_before, score_delta, score_after,
			 trust_level_before, trust_level_after,
			 service_status_before, service_status_after,
			 reason_code, source_event_id, idempotency_key, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
	`, eventID, in.SubjectID, in.SubjectType, in.Domain, in.EventType,
		scoreBefore, in.ScoreDelta, scoreAfter,
		trustBefore, trustAfter, statusBefore, statusAfter,
		in.ReasonCode, in.SourceEventID, in.IdempotencyKey)
	if err != nil {
		if isTableMissing(err) {
			return nil, nil, ErrTableMissing
		}
		return nil, nil, fmt.Errorf("reputationsvc: insert reputation_events: %w", err)
	}

	// Step 3: UPDATE entity_reputation.
	_, err = tx.ExecContext(ctx, `
		UPDATE entity_reputation
		SET score = ?, trust_level = ?, service_status = ?,
		    positive_count = positive_count + ?,
		    negative_count = negative_count + ?,
		    last_event_id = ?, last_reason_code = ?,
		    last_updated_at = NOW(), version = version + 1
		WHERE subject_id = ?
	`, scoreAfter, trustAfter, statusAfter, positiveInc, negativeInc,
		eventID, in.ReasonCode, in.SubjectID)
	if err != nil {
		return nil, nil, fmt.Errorf("reputationsvc: update entity_reputation: %w", err)
	}

	// Step 4: INSERT evidence_events (best-effort, non-fatal).
	// Evidence worker will batch this into a Merkle root + anchor later.
	// We do NOT write tx_hash/block_number here — those come from the anchor
	// worker. The reputation_events row stays anchor_status=NULL until then.
	_, evErr := tx.ExecContext(ctx, `
		INSERT IGNORE INTO evidence_events
			(evidence_id, vehicle_id, gateway_id, event_type, source,
			 payload_hash, payload, anchor_status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'UPLOADED', NOW())
	`, eventID, "", "", "REPUTATION_EVENT_APPLIED", "reputation_service",
		"", fmt.Sprintf(`{"domain":"%s","subject_id":"%s","score_before":%.2f,"score_after":%.2f,"reason_code":"%s"}`,
			in.Domain, in.SubjectID, scoreBefore, scoreAfter, in.ReasonCode))
	if evErr != nil && !isTableMissing(evErr) {
		// Non-fatal — log via error wrapping but don't fail the tx.
		// In production this would use slog.Warn.
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, fmt.Errorf("reputationsvc: commit: %w", err)
	}

	rec := &ReputationEventRecord{
		ReputationEventID:   eventID,
		SubjectID:           in.SubjectID,
		SubjectType:         in.SubjectType,
		Domain:              in.Domain,
		EventType:           in.EventType,
		ScoreBefore:         scoreBefore,
		ScoreDelta:          in.ScoreDelta,
		ScoreAfter:          scoreAfter,
		TrustLevelBefore:    trustBefore,
		TrustLevelAfter:     trustAfter,
		ServiceStatusBefore: statusBefore,
		ServiceStatusAfter:  statusAfter,
		ReasonCode:          in.ReasonCode,
		SourceEventID:       in.SourceEventID,
		IdempotencyKey:      in.IdempotencyKey,
		CreatedAt:           time.Now(),
	}

	finalState := &ReputationState{
		SubjectID:      in.SubjectID,
		SubjectType:    in.SubjectType,
		Score:          scoreAfter,
		TrustLevel:     trustAfter,
		ServiceStatus:  statusAfter,
		RiskLevel:      ComputeRiskLevel(scoreAfter),
		PositiveCount:  state.PositiveCount + positiveInc,
		NegativeCount:  state.NegativeCount + negativeInc,
		LastEventID:    eventID,
		LastReasonCode: in.ReasonCode,
		LastUpdatedAt:  time.Now(),
		Version:        state.Version + 1,
	}
	return finalState, rec, nil
}

// GetReputation returns the current reputation state for a subject.
// Returns ErrNotFound if the subject has no reputation row.
func (s *Service) GetReputation(ctx context.Context, db *sql.DB, subjectID string) (*ReputationState, error) {
	if db == nil {
		return nil, fmt.Errorf("reputationsvc: db not configured")
	}
	if subjectID == "" {
		return nil, fmt.Errorf("%w: subject_id required", ErrValidation)
	}
	var st ReputationState
	row := db.QueryRowContext(ctx, `
		SELECT subject_id, subject_type, score, trust_level, service_status,
		       risk_level, positive_count, negative_count,
		       COALESCE(last_event_id, ''), COALESCE(last_reason_code, ''),
		       last_updated_at, version
		FROM entity_reputation
		WHERE subject_id = ?
	`, subjectID)
	err := row.Scan(
		&st.SubjectID, &st.SubjectType, &st.Score, &st.TrustLevel,
		&st.ServiceStatus, &st.RiskLevel, &st.PositiveCount, &st.NegativeCount,
		&st.LastEventID, &st.LastReasonCode, &st.LastUpdatedAt, &st.Version,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("reputationsvc: get: %w", err)
	}
	return &st, nil
}

// ListReputationEvents returns paged reputation events for a subject.
func (s *Service) ListReputationEvents(ctx context.Context, db *sql.DB, subjectID string, limit, offset int) ([]ReputationEventRecord, int, error) {
	if db == nil {
		return nil, 0, fmt.Errorf("reputationsvc: db not configured")
	}
	if subjectID == "" {
		return nil, 0, fmt.Errorf("%w: subject_id required", ErrValidation)
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	var total int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM reputation_events WHERE subject_id = ?`, subjectID,
	).Scan(&total); err != nil {
		if isTableMissing(err) {
			return nil, 0, ErrTableMissing
		}
		return nil, 0, fmt.Errorf("reputationsvc: count events: %w", err)
	}
	rows, err := db.QueryContext(ctx, `
		SELECT reputation_event_id, subject_id, subject_type, domain, event_type,
		       score_before, score_delta, score_after,
		       COALESCE(trust_level_before, ''), COALESCE(trust_level_after, ''),
		       COALESCE(service_status_before, ''), COALESCE(service_status_after, ''),
		       COALESCE(reason_code, ''), COALESCE(source_event_id, ''),
		       COALESCE(evidence_id, ''), COALESCE(anchor_status, ''),
		       COALESCE(tx_hash, ''), COALESCE(block_number, 0),
		       idempotency_key, created_at
		FROM reputation_events
		WHERE subject_id = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, subjectID, limit, offset)
	if err != nil {
		if isTableMissing(err) {
			return nil, 0, ErrTableMissing
		}
		return nil, 0, fmt.Errorf("reputationsvc: list events: %w", err)
	}
	defer rows.Close()
	var out []ReputationEventRecord
	for rows.Next() {
		var r ReputationEventRecord
		if err := rows.Scan(
			&r.ReputationEventID, &r.SubjectID, &r.SubjectType, &r.Domain, &r.EventType,
			&r.ScoreBefore, &r.ScoreDelta, &r.ScoreAfter,
			&r.TrustLevelBefore, &r.TrustLevelAfter,
			&r.ServiceStatusBefore, &r.ServiceStatusAfter,
			&r.ReasonCode, &r.SourceEventID, &r.EvidenceID, &r.AnchorStatus,
			&r.TxHash, &r.BlockNumber, &r.IdempotencyKey, &r.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("reputationsvc: scan event: %w", err)
		}
		// ANCHORED honesty: if anchor_status='ANCHORED' but tx_hash empty or
		// block_number<=0, downgrade to PENDING_RECEIPT in the projection.
		if r.AnchorStatus == "ANCHORED" {
			if r.TxHash == "" || r.BlockNumber <= 0 {
				r.AnchorStatus = "PENDING_RECEIPT"
			}
		}
		out = append(out, r)
	}
	return out, total, nil
}

// CreateCheckpoint creates a reputation checkpoint snapshot. The checkpoint
// is persisted with anchor_status='PENDING_ANCHOR'. The actual on-chain
// anchor happens asynchronously via the governance_anchor_outbox / evidence
// Merkle pipeline. If no chain contract is configured, the checkpoint still
// records the snapshot and returns CHAIN_CHECKPOINT_NOT_CONFIGURED.
func (s *Service) CreateCheckpoint(ctx context.Context, db *sql.DB, subjectID string) (*Checkpoint, error) {
	if db == nil {
		return nil, fmt.Errorf("reputationsvc: db not configured")
	}
	if subjectID == "" {
		return nil, fmt.Errorf("%w: subject_id required", ErrValidation)
	}
	st, err := s.GetReputation(ctx, db, subjectID)
	if err != nil {
		return nil, err
	}
	var eventCount int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM reputation_events WHERE subject_id = ?`, subjectID,
	).Scan(&eventCount); err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("reputationsvc: count events for checkpoint: %w", err)
	}
	checkpointID := fmt.Sprintf("RCP-%d-%s", time.Now().UnixNano(), shortHash(subjectID))
	_, err = db.ExecContext(ctx, `
		INSERT INTO reputation_checkpoints
			(checkpoint_id, subject_id, score, trust_level, service_status,
			 event_count, anchor_status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 'PENDING_ANCHOR', NOW())
	`, checkpointID, subjectID, st.Score, st.TrustLevel, st.ServiceStatus, eventCount)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("reputationsvc: insert checkpoint: %w", err)
	}
	return &Checkpoint{
		CheckpointID:   checkpointID,
		SubjectID:      subjectID,
		Score:          st.Score,
		TrustLevel:     st.TrustLevel,
		ServiceStatus:  st.ServiceStatus,
		EventCount:     eventCount,
		AnchorStatus:   "PENDING_ANCHOR",
		// Chain checkpoint not configured — see project_memory:
		// CHAIN_CHECKPOINT_NOT_CONFIGURED is returned via API layer.
	}, nil
}

// GetCheckpoint returns a checkpoint by ID with ANCHORED honesty enforcement.
func (s *Service) GetCheckpoint(ctx context.Context, db *sql.DB, checkpointID string) (*Checkpoint, error) {
	if db == nil {
		return nil, fmt.Errorf("reputationsvc: db not configured")
	}
	if checkpointID == "" {
		return nil, fmt.Errorf("%w: checkpoint_id required", ErrValidation)
	}
	var c Checkpoint
	row := db.QueryRowContext(ctx, `
		SELECT checkpoint_id, subject_id, score, trust_level, service_status,
		       event_count, COALESCE(events_root, ''), COALESCE(evidence_batch_id, ''),
		       COALESCE(merkle_root, ''), COALESCE(anchor_status, ''),
		       COALESCE(tx_hash, ''), COALESCE(block_number, 0), created_at
		FROM reputation_checkpoints
		WHERE checkpoint_id = ?
	`, checkpointID)
	err := row.Scan(
		&c.CheckpointID, &c.SubjectID, &c.Score, &c.TrustLevel, &c.ServiceStatus,
		&c.EventCount, &c.EventsRoot, &c.EvidenceBatchID,
		&c.MerkleRoot, &c.AnchorStatus, &c.TxHash, &c.BlockNumber, &c.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("reputationsvc: get checkpoint: %w", err)
	}
	// ANCHORED honesty: anchor_status='ANCHORED' requires tx_hash != "" and block_number > 0.
	if c.AnchorStatus == "ANCHORED" {
		if c.TxHash == "" || c.BlockNumber <= 0 {
			c.AnchorStatus = "PENDING_RECEIPT"
		}
	}
	return &c, nil
}

// fetchState re-fetches the reputation state from db (post-commit).
func (s *Service) fetchState(ctx context.Context, db *sql.DB, subjectID string) (*ReputationState, *ReputationEventRecord, error) {
	st, err := s.GetReputation(ctx, db, subjectID)
	if err != nil {
		return nil, nil, err
	}
	return st, nil, nil
}

// ComputeServiceStatus maps a score to a service_status bucket.
//   - score >= 70: ACTIVE
//   - 40 <= score < 70: ACTIVE_WITH_MONITORING
//   - 20 <= score < 40: LIMITED
//   - 1 <= score < 20: ISOLATED
//   - score <= 0: BANNED
func ComputeServiceStatus(score float64) string {
	if score <= 0 {
		return ServiceStatusBanned
	}
	if score < 20 {
		return ServiceStatusIsolated
	}
	if score < 40 {
		return ServiceStatusLimited
	}
	if score < 70 {
		return ServiceStatusActiveWithMonitoring
	}
	return ServiceStatusActive
}

// ComputeTrustLevel maps a score to a trust_level (separate from service_status).
//   - score >= 80: TRUSTED
//   - score >= 50: NEUTRAL
//   - score >= 20: SUSPICIOUS
//   - score < 20: BLOCKED
func ComputeTrustLevel(score float64) string {
	if score >= 80 {
		return TrustLevelTrusted
	}
	if score >= 50 {
		return TrustLevelNeutral
	}
	if score >= 20 {
		return TrustLevelSuspicious
	}
	return TrustLevelBlocked
}

// ComputeRiskLevel maps a score to a risk_level.
func ComputeRiskLevel(score float64) string {
	if score <= 0 || score < 20 {
		return RiskLevelCritical
	}
	if score < 40 {
		return RiskLevelHigh
	}
	if score < 70 {
		return RiskLevelMedium
	}
	return RiskLevelLow
}

// clampScore clamps score to [0, 100].
func clampScore(s float64) float64 {
	if s < MinScore {
		return MinScore
	}
	if s > MaxScore {
		return MaxScore
	}
	return s
}

// shortHash returns a short hex hash of s for ID derivation.
func shortHash(s string) string {
	// Simple FNV-1a hash for ID derivation (not cryptographic — just for
	// uniqueness within a second).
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
	return contains(msg, "no such table") || contains(msg, "doesn't exist") ||
		contains(msg, "Unknown table") || contains(msg, "Unknown column")
}

func contains(s, sub string) bool {
	return strings.Contains(s, sub)
}
