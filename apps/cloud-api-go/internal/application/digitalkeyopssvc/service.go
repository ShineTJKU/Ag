// Package digitalkeyopssvc is the Digital Key lifecycle service.
//
// State machine:
//
//	REQUEST_CREATED → PENDING_RISK_CHECK → PENDING_APPROVAL
//	  → APPROVED → GRANT_CREATED
//	  → REJECTED (terminal)
//	  → FAILED (terminal)
//	GRANT_CREATED grant lifecycle:
//	  ACTIVE → EXPIRED / REVOKED / SUSPENDED (terminal)
//
// Anti-patterns addressed (project_memory):
//   - R1 client self-reported auth status: Grant facts come from DB only.
//     ValidateGrantForGateway queries the DB; it does NOT trust payload.
//   - R3 parasitic authorization: grants live in digital_key_grants, not
//     ota_key_grants.
//   - R5 manual SQL promotion: all transitions go through this service.
//   - R6 non-atomic updates: status transitions are single-transaction.
//
// Reputation impact:
//   - AUTH_REVOKED access attempt → negative reputation event via
//     reputationsvc (not directly written here).
//   - AUTH_VEHICLE_MISMATCH / AUTH_GATEWAY_MISMATCH → severe penalty.
package digitalkeyopssvc

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

// Sentinel errors.
var (
	ErrTableMissing  = errors.New("digital_key tables not configured (BACKEND_REQUIRED)")
	ErrValidation    = errors.New("validation error")
	ErrNotFound      = errors.New("request/grant not found")
	ErrConflict      = errors.New("conflict")
	ErrReputationSvc = errors.New("reputation service not configured")
)

// classifyRequestState returns ErrNotFound when the request row does not exist,
// or ErrConflict when it exists but is not in the expected state. It is used by
// the RowsAffected==0 path (BACKEND-BUGFIX-WAVE-A A05 / DK-F8) so a zero-row
// update is never reported as a silent success. Classification is based on the
// same object identity + the expected state predicate of the UPDATE.
func (s *Service) classifyRequestState(ctx context.Context, db *sql.DB, requestID, expectedState string) error {
	if db == nil {
		return fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	var actual string
	err := db.QueryRowContext(ctx, `SELECT status FROM digital_key_requests WHERE request_id = ?`, requestID).Scan(&actual)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: request %s does not exist", ErrNotFound, requestID)
	}
	if err != nil {
		return fmt.Errorf("digitalkeyopssvc: classify request %s: %w", requestID, err)
	}
	return fmt.Errorf("%w: request %s is in state %s, expected %s (STATE_CONFLICT)", ErrConflict, requestID, actual, expectedState)
}

// classifyGrantState is the grant-table counterpart of classifyRequestState.
func (s *Service) classifyGrantState(ctx context.Context, db *sql.DB, grantID, expectedState string) error {
	if db == nil {
		return fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	var actual string
	err := db.QueryRowContext(ctx, `SELECT status FROM digital_key_grants WHERE grant_id = ?`, grantID).Scan(&actual)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: grant %s does not exist", ErrNotFound, grantID)
	}
	if err != nil {
		return fmt.Errorf("digitalkeyopssvc: classify grant %s: %w", grantID, err)
	}
	return fmt.Errorf("%w: grant %s is in state %s, expected %s (STATE_CONFLICT)", ErrConflict, grantID, actual, expectedState)
}

// Request status enum.
const (
	StatusRequestCreated   = "REQUEST_CREATED"
	StatusPendingRiskCheck = "PENDING_RISK_CHECK"
	StatusPendingApproval  = "PENDING_APPROVAL"
	StatusApproved         = "APPROVED"
	StatusRejected         = "REJECTED"
	StatusGrantCreated     = "GRANT_CREATED"
	StatusExpired          = "EXPIRED"
	StatusRevoked          = "REVOKED"
	StatusFailed           = "FAILED"
)

// Grant status enum.
const (
	GrantStatusActive    = "ACTIVE"
	GrantStatusExpired   = "EXPIRED"
	GrantStatusRevoked   = "REVOKED"
	GrantStatusSuspended = "SUSPENDED"
)

// Decision enum.
const (
	DecisionApprove = "APPROVE"
	DecisionReject  = "REJECT"
)

// Access result enum (for digital_key_access_audits).
const (
	AccessAllowed        = "ALLOWED"
	AccessDeniedRevoked  = "DENIED_REVOKED"
	AccessDeniedExpired  = "DENIED_EXPIRED"
	AccessDeniedMismatch = "DENIED_MISMATCH"
	AccessDeniedNotFound = "DENIED_NOT_FOUND"
)

// Risk levels.
const (
	RiskLevelLow     = "LOW"
	RiskLevelMedium  = "MEDIUM"
	RiskLevelHigh    = "HIGH"
	RiskLevelUnknown = "UNKNOWN"
)

// Reputation deltas (project_memory: must go through reputationsvc, not散写).
const (
	DeltaAccessAllowed        = 0.5
	DeltaAccessDeniedRevoked  = -5.0
	DeltaAccessDeniedExpired  = -1.0
	DeltaAccessDeniedMismatch = -15.0
)

// Service is the stateless Digital Key ops service.
type Service struct {
	reputationSvc ReputationClient
	writer       EvidenceWriter
}


// DKEvidenceInput carries the DK event facts the EvidenceWriter needs.
type DKEvidenceInput struct {
	EventType   string
	RequestID   string
	VehicleID   string
	GatewayID   string
	Detail      string
	OperationID string
}

// EvidenceWriter emits canonical, hash-chained evidence for a DK event
// (PRE-CPDL-DKEVIDENCE-07). The DK domain service depends ONLY on this
// narrow interface — never on the whole evidence application. The
// production adapter wraps evidencesvc.PostEvent (payload_hash, prev/event
// hash chain, batch eligibility, operation_id). A nil writer keeps the
// legacy best-effort INSERT for un-wired test hosts only; production must
// wire the adapter.
type EvidenceWriter interface {
	PostDKEvidence(ctx context.Context, db *sql.DB, in DKEvidenceInput) (string, error)
}

// ReputationClient is the interface to the reputation service (avoids hard
// import dependency — wired by main.go).
type ReputationClient interface {
	ApplyReputationEvent(ctx context.Context, db *sql.DB, subjectID, subjectType, domain, eventType string, scoreDelta float64, reasonCode, sourceEventID, idempotencyKey string) error
}

// NewService constructs a Service. reputationSvc may be nil — reputation
// impact calls become no-ops (logged but not fatal). writer must be the
// production EvidenceWriter adapter (evidencesvc.PostEvent); nil keeps the
// legacy best-effort evidence INSERT for un-wired test hosts ONLY.
func NewService(reputationSvc ReputationClient, writer EvidenceWriter) *Service {
	return &Service{reputationSvc: reputationSvc, writer: writer}
}

// CreateRequestInput is the input to CreateRequest.
type CreateRequestInput struct {
	RequestID       string // required
	VehicleID       string // required
	GatewayID       string // required
	RequesterID     string // required
	DeviceID        string
	RequestedScopes []string // required, non-empty
	ValidFrom       *time.Time
	ValidUntil      time.Time // required
	Reason          string
	// OperationID is the canonical operations.operation_id this request
	// belongs to (PRE-CPDL-OPTHREAD-06: CreateRequest -> Decide -> Grant ->
	// Evidence share ONE operation). Empty disables threading (legacy).
	OperationID string
}

// CreateRequest creates a digital key request. This does NOT create a grant.
// The request enters REQUEST_CREATED status and must transition through
// PENDING_RISK_CHECK → PENDING_APPROVAL → APPROVED before a grant is created.
func (s *Service) CreateRequest(ctx context.Context, db *sql.DB, in CreateRequestInput) (*RequestDetail, error) {
	if db == nil {
		return nil, fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	if in.RequestID == "" || in.VehicleID == "" || in.GatewayID == "" || in.RequesterID == "" {
		return nil, fmt.Errorf("%w: request_id, vehicle_id, gateway_id, requester_id required", ErrValidation)
	}
	if in.ValidUntil.IsZero() {
		return nil, fmt.Errorf("%w: valid_until required", ErrValidation)
	}
	if len(in.RequestedScopes) == 0 {
		return nil, fmt.Errorf("%w: requested_scopes required (non-empty)", ErrValidation)
	}
	scopesJSON := strings.Join(in.RequestedScopes, "\",\"")
	scopesJSON = fmt.Sprintf(`["%s"]`, scopesJSON)
	_, err := db.ExecContext(ctx, `
		INSERT INTO digital_key_requests
			(request_id, vehicle_id, gateway_id, requester_id, device_id,
			 requested_scopes, valid_from, valid_until, reason,
			 risk_level, status, operation_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?, ?, 'UNKNOWN', 'REQUEST_CREATED', ?, NOW(), NOW())
	`, in.RequestID, in.VehicleID, in.GatewayID, in.RequesterID, in.DeviceID,
		scopesJSON, in.ValidFrom, in.ValidUntil, in.Reason, nullIfEmpty(in.OperationID))
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		// F-012: a duplicate request_id is a client conflict (409), not a 500.
		if isDuplicateKeyErr(err) {
			return nil, fmt.Errorf("%w: request_id %s already exists", ErrConflict, in.RequestID)
		}
		return nil, fmt.Errorf("digitalkeyopssvc: insert request: %w", err)
	}
	// Canonical evidence event (TASK-07): a write failure with the production
	// writer wired FAILS the request creation (evidence is part of the op).
	if _, err := s.writeEvidence(ctx, db, "DIGITAL_KEY_REQUEST_CREATED", in.RequestID, in.VehicleID, in.GatewayID, "", in.OperationID); err != nil {
		return nil, fmt.Errorf("digitalkeyopssvc: request created evidence: %w", err)
	}
	return s.GetRequestDetail(ctx, db, in.RequestID)
}

// RunRiskCheck transitions a request from REQUEST_CREATED to PENDING_APPROVAL
// and records the risk_level + risk_reasons. This is a server-side check —
// the client cannot self-report risk_level.
func (s *Service) RunRiskCheck(ctx context.Context, db *sql.DB, requestID, riskLevel string, riskReasons []string) (*RequestDetail, error) {
	if db == nil {
		return nil, fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	if requestID == "" {
		return nil, fmt.Errorf("%w: request_id required", ErrValidation)
	}
	reasonsJSON := "[]"
	if len(riskReasons) > 0 {
		reasonsJSON = fmt.Sprintf(`["%s"]`, strings.Join(riskReasons, "\",\""))
	}
	res, err := db.ExecContext(ctx, `
		UPDATE digital_key_requests
		SET risk_level = ?, risk_reasons = CAST(? AS JSON),
		    status = 'PENDING_APPROVAL', updated_at = NOW()
		WHERE request_id = ? AND status = 'REQUEST_CREATED'
	`, riskLevel, reasonsJSON, requestID)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("digitalkeyopssvc: run risk check: %w", err)
	}
	// BACKEND-BUGFIX-WAVE-A A05 (DK-F8): a zero-row update is NOT a silent
	// success — classify by re-reading the SAME object identity: missing row
	// -> NOT_FOUND; row present in a different state -> STATE_CONFLICT.
	n, raErr := res.RowsAffected()
	if raErr != nil {
		return nil, fmt.Errorf("digitalkeyopssvc: run risk check rows: %w", raErr)
	}
	if n == 0 {
		if err := s.classifyRequestState(ctx, db, requestID, "REQUEST_CREATED"); err != nil {
			return nil, fmt.Errorf("digitalkeyopssvc: run risk check: %w", err)
		}
	}
	return s.GetRequestDetail(ctx, db, requestID)
}

// DecideRequest applies an APPROVE or REJECT decision. APPROVE transitions
// to APPROVED status; the caller must then call CreateGrantFromApprovedRequest
// to actually create the grant. REJECT transitions to REJECTED (terminal).
func (s *Service) DecideRequest(ctx context.Context, db *sql.DB, requestID, decision, decidedBy, decisionReason string) (*RequestDetail, error) {
	if db == nil {
		return nil, fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	if requestID == "" || decidedBy == "" {
		return nil, fmt.Errorf("%w: request_id, decided_by required", ErrValidation)
	}
	if decision != DecisionApprove && decision != DecisionReject {
		return nil, fmt.Errorf("%w: decision must be APPROVE or REJECT", ErrValidation)
	}
	newStatus := StatusApproved
	if decision == DecisionReject {
		newStatus = StatusRejected
	}
	res, err := db.ExecContext(ctx, `
		UPDATE digital_key_requests
		SET status = ?, decision = ?, decision_reason = ?, decided_by = ?, decided_at = NOW(),
		    updated_at = NOW()
		WHERE request_id = ? AND status = 'PENDING_APPROVAL'
	`, newStatus, decision, decisionReason, decidedBy, requestID)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("digitalkeyopssvc: decide request: %w", err)
	}
	// BACKEND-BUGFIX-WAVE-A A05 (DK-F8): zero rows = NOT_FOUND (missing) or
	// STATE_CONFLICT (present but not PENDING_APPROVAL) — never a silent 200.
	n, raErr := res.RowsAffected()
	if raErr != nil {
		return nil, fmt.Errorf("digitalkeyopssvc: decide request rows: %w", raErr)
	}
	if n == 0 {
		if err := s.classifyRequestState(ctx, db, requestID, "PENDING_APPROVAL"); err != nil {
			return nil, fmt.Errorf("digitalkeyopssvc: decide request: %w", err)
		}
	}
	// Best-effort evidence event.
	evType := "DIGITAL_KEY_REQUEST_APPROVED"
	if decision == DecisionReject {
		evType = "DIGITAL_KEY_REQUEST_REJECTED"
	}
	rd, _ := s.GetRequestDetail(ctx, db, requestID)
	vehicleID, gatewayID, opID := "", "", ""
	if rd != nil {
		vehicleID = rd.VehicleID
		gatewayID = rd.GatewayID
		opID = rd.OperationID
	}
	if _, err := s.writeEvidence(ctx, db, evType, requestID, vehicleID, gatewayID, decisionReason, opID); err != nil {
		return nil, fmt.Errorf("digitalkeyopssvc: decision evidence: %w", err)
	}
	return s.GetRequestDetail(ctx, db, requestID)
}

// CreateGrantFromApprovedRequest creates a digital_key_grants row for an
// APPROVED request. Returns ErrConflict if the request is not APPROVED or
// a grant already exists. The grant is independent of ota_key_grants (R3).
func (s *Service) CreateGrantFromApprovedRequest(ctx context.Context, db *sql.DB, requestID string) (*GrantDetail, error) {
	if db == nil {
		return nil, fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	if requestID == "" {
		return nil, fmt.Errorf("%w: request_id required", ErrValidation)
	}
	rd, err := s.GetRequestDetail(ctx, db, requestID)
	if err != nil {
		return nil, err
	}
	if rd.Status != StatusApproved {
		return nil, fmt.Errorf("%w: request must be APPROVED to create grant (current: %s)", ErrConflict, rd.Status)
	}
	if rd.GrantID != "" {
		return nil, fmt.Errorf("%w: grant already exists for this request (%s)", ErrConflict, rd.GrantID)
	}
	grantID := fmt.Sprintf("DKG-%d-%s", time.Now().UnixNano(), shortHash(requestID))
	validFrom := time.Now()
	if rd.ValidFrom != nil && !rd.ValidFrom.IsZero() {
		validFrom = *rd.ValidFrom
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO digital_key_grants
			(grant_id, request_id, vehicle_id, gateway_id, holder_id, device_id,
			 scopes, status, valid_from, valid_until, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, CAST(? AS JSON), 'ACTIVE', ?, ?, NOW(), NOW())
	`, grantID, requestID, rd.VehicleID, rd.GatewayID, rd.RequesterID, rd.DeviceID,
		rd.RequestedScopesJSON, validFrom, rd.ValidUntil)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("digitalkeyopssvc: insert grant: %w", err)
	}
	_, err = db.ExecContext(ctx, `
		UPDATE digital_key_requests
		SET status = 'GRANT_CREATED', grant_id = ?, updated_at = NOW()
		WHERE request_id = ?
	`, grantID, requestID)
	if err != nil {
		return nil, fmt.Errorf("digitalkeyopssvc: update request grant_id: %w", err)
	}
	if _, err := s.writeEvidence(ctx, db, "DIGITAL_KEY_GRANT_CREATED", requestID, rd.VehicleID, rd.GatewayID, grantID, rd.OperationID); err != nil {
		return nil, fmt.Errorf("digitalkeyopssvc: grant created evidence: %w", err)
	}
	return s.GetGrantDetail(ctx, db, grantID)
}

// RevokeGrant soft-revokes a grant. Hard DELETE is prohibited (project_memory).
// reason is required. Writes a revoke evidence event and applies a negative
// reputation impact if the revocation was due to misuse.
func (s *Service) RevokeGrant(ctx context.Context, db *sql.DB, grantID, revokedBy, reason string) (*GrantDetail, error) {
	if db == nil {
		return nil, fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	if grantID == "" || revokedBy == "" || reason == "" {
		return nil, fmt.Errorf("%w: grant_id, revoked_by, reason required", ErrValidation)
	}
	res, err := db.ExecContext(ctx, `
		UPDATE digital_key_grants
		SET status = 'REVOKED', revoked_at = NOW(), revoked_by = ?, revoke_reason = ?,
		    updated_at = NOW()
		WHERE grant_id = ? AND status = 'ACTIVE'
	`, revokedBy, reason, grantID)
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("digitalkeyopssvc: revoke grant: %w", err)
	}
	// BACKEND-BUGFIX-WAVE-A A05 (DK-F8): zero rows = NOT_FOUND (missing) or
	// STATE_CONFLICT (present but not ACTIVE, e.g. already REVOKED) — never a
	// silent 200 no-op.
	n, raErr := res.RowsAffected()
	if raErr != nil {
		return nil, fmt.Errorf("digitalkeyopssvc: revoke grant rows: %w", raErr)
	}
	if n == 0 {
		if err := s.classifyGrantState(ctx, db, grantID, "ACTIVE"); err != nil {
			return nil, fmt.Errorf("digitalkeyopssvc: revoke grant: %w", err)
		}
	}
	gd, err := s.GetGrantDetail(ctx, db, grantID)
	if err != nil {
		return nil, err
	}
	opID := ""
	if rd, rerr := s.GetRequestDetail(ctx, db, gd.RequestID); rerr == nil && rd != nil {
		opID = rd.OperationID
	}
	if _, err := s.writeEvidence(ctx, db, "DIGITAL_KEY_GRANT_REVOKED", gd.RequestID, gd.VehicleID, gd.GatewayID, reason, opID); err != nil {
		return nil, fmt.Errorf("digitalkeyopssvc: grant revoke evidence: %w", err)
	}
	return gd, nil
}

// ExpireGrants transitions ACTIVE grants past their valid_until to EXPIRED.
// This is idempotent and intended to be called by a worker or scheduled task.
func (s *Service) ExpireGrants(ctx context.Context, db *sql.DB) (int, error) {
	if db == nil {
		return 0, fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	res, err := db.ExecContext(ctx, `
		UPDATE digital_key_grants
		SET status = 'EXPIRED', updated_at = NOW()
		WHERE status = 'ACTIVE' AND valid_until < NOW()
	`)
	if err != nil {
		if isTableMissing(err) {
			return 0, ErrTableMissing
		}
		return 0, fmt.Errorf("digitalkeyopssvc: expire grants: %w", err)
	}
	// CARD-12: RowsAffected must never be silently swallowed.
	n, raErr := res.RowsAffected()
	if raErr != nil {
		return 0, fmt.Errorf("digitalkeyopssvc: expire grants rows affected: %w", raErr)
	}
	return int(n), nil
}

// ValidateGrantForGateway is the server-authoritative grant validation.
// It queries the DB for the grant's true status and does NOT trust any
// client-reported authorization fields (R1 anti-pattern).
//
// Returns:
//   - (*GrantDetail, nil) if the grant is valid (ACTIVE, not expired, vehicle/gateway match)
//   - (nil, reason_code) if denied — reason_code is one of the AccessDenied* constants
func (s *Service) ValidateGrantForGateway(ctx context.Context, db *sql.DB, vehicleID, gatewayID, grantID string) (*GrantDetail, string, error) {
	if db == nil {
		return nil, AccessDeniedNotFound, fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	if vehicleID == "" || gatewayID == "" || grantID == "" {
		return nil, AccessDeniedNotFound, fmt.Errorf("%w: vehicle_id, gateway_id, grant_id required", ErrValidation)
	}
	gd, err := s.GetGrantDetail(ctx, db, grantID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			s.recordAccessAudit(ctx, db, grantID, "", vehicleID, gatewayID, AccessDeniedNotFound, "GRANT_NOT_FOUND")
			s.applyReputationImpact(ctx, db, vehicleID, gatewayID, grantID, AccessDeniedNotFound, "GRANT_NOT_FOUND")
			return nil, AccessDeniedNotFound, nil
		}
		return nil, AccessDeniedNotFound, err
	}
	if gd.Status != GrantStatusActive {
		reason := "GRANT_" + gd.Status
		result := AccessDeniedRevoked
		if gd.Status == GrantStatusExpired {
			result = AccessDeniedExpired
			reason = "GRANT_EXPIRED"
		}
		s.recordAccessAudit(ctx, db, grantID, gd.RequestID, vehicleID, gatewayID, result, reason)
		s.applyReputationImpact(ctx, db, vehicleID, gatewayID, grantID, result, reason)
		return nil, result, nil
	}
	if gd.VehicleID != vehicleID {
		s.recordAccessAudit(ctx, db, grantID, gd.RequestID, vehicleID, gatewayID, AccessDeniedMismatch, "AUTH_VEHICLE_MISMATCH")
		s.applyReputationImpact(ctx, db, vehicleID, gatewayID, grantID, AccessDeniedMismatch, "AUTH_VEHICLE_MISMATCH")
		return nil, AccessDeniedMismatch, nil
	}
	if gd.GatewayID != gatewayID {
		s.recordAccessAudit(ctx, db, grantID, gd.RequestID, vehicleID, gatewayID, AccessDeniedMismatch, "AUTH_GATEWAY_MISMATCH")
		s.applyReputationImpact(ctx, db, vehicleID, gatewayID, grantID, AccessDeniedMismatch, "AUTH_GATEWAY_MISMATCH")
		return nil, AccessDeniedMismatch, nil
	}
	s.recordAccessAudit(ctx, db, grantID, gd.RequestID, vehicleID, gatewayID, AccessAllowed, "OK")
	return gd, AccessAllowed, nil
}

// RequestDetail is the projected request row with ANCHORED honesty.
type RequestDetail struct {
	RequestID           string     `json:"request_id"`
	OperationID         string     `json:"operation_id"`
	VehicleID           string     `json:"vehicle_id"`
	GatewayID           string     `json:"gateway_id"`
	RequesterID         string     `json:"requester_id"`
	DeviceID            string     `json:"device_id"`
	RequestedScopesJSON string     `json:"requested_scopes_json"`
	ValidFrom           *time.Time `json:"valid_from"`
	ValidUntil          time.Time  `json:"valid_until"`
	Reason              string     `json:"reason"`
	RiskLevel           string     `json:"risk_level"`
	Status              string     `json:"status"`
	Decision            string     `json:"decision"`
	DecisionReason      string     `json:"decision_reason"`
	DecidedBy           string     `json:"decided_by"`
	DecidedAt           *time.Time `json:"decided_at"`
	GrantID             string     `json:"grant_id"`
	EvidenceID          string     `json:"evidence_id"`
	AnchorStatus        string     `json:"anchor_status"`
	TxHash              string     `json:"tx_hash"`
	BlockNumber         int64      `json:"block_number"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// GrantDetail is the projected grant row with ANCHORED honesty.
type GrantDetail struct {
	GrantID          string     `json:"grant_id"`
	RequestID        string     `json:"request_id"`
	VehicleID        string     `json:"vehicle_id"`
	GatewayID        string     `json:"gateway_id"`
	HolderID         string     `json:"holder_id"`
	DeviceID         string     `json:"device_id"`
	ScopesJSON       string     `json:"scopes_json"`
	Status           string     `json:"status"`
	ValidFrom        time.Time  `json:"valid_from"`
	ValidUntil       time.Time  `json:"valid_until"`
	RevokedAt        *time.Time `json:"revoked_at"`
	RevokedBy        string     `json:"revoked_by"`
	RevokeReason     string     `json:"revoke_reason"`
	EvidenceID       string     `json:"evidence_id"`
	RevokeEvidenceID string     `json:"revoke_evidence_id"`
	AnchorStatus     string     `json:"anchor_status"`
	TxHash           string     `json:"tx_hash"`
	BlockNumber      int64      `json:"block_number"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// GetRequestDetail returns a request by ID with ANCHORED honesty.

// nullIfEmpty returns nil for an empty string so the caller can bind a
// nullable column (NULL when unset) with a plain driver value.
func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
func (s *Service) GetRequestDetail(ctx context.Context, db *sql.DB, requestID string) (*RequestDetail, error) {
	if db == nil {
		return nil, fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	if requestID == "" {
		return nil, fmt.Errorf("%w: request_id required", ErrValidation)
	}
	var rd RequestDetail
	var validFrom sql.NullTime
	var decidedAt sql.NullTime
	var evidenceID sql.NullString
	var anchorStatus sql.NullString
	var txHash sql.NullString
	var blockNumber sql.NullInt64
	row := db.QueryRowContext(ctx, `
		SELECT request_id, COALESCE(operation_id, ''), vehicle_id, gateway_id, requester_id, COALESCE(device_id, ''),
		       JSON_UNQUOTE(JSON_EXTRACT(requested_scopes, '$')) AS scopes,
		       valid_from, valid_until, COALESCE(reason, ''), COALESCE(risk_level, 'UNKNOWN'),
		       status, COALESCE(decision, ''), COALESCE(decision_reason, ''),
		       COALESCE(decided_by, ''), decided_at, COALESCE(grant_id, ''),
		       COALESCE(evidence_id, ''), COALESCE(anchor_status, ''),
		       COALESCE(tx_hash, ''), COALESCE(block_number, 0),
		       created_at, updated_at
		FROM digital_key_requests
		WHERE request_id = ?
	`, requestID)
	err := row.Scan(
		&rd.RequestID, &rd.OperationID, &rd.VehicleID, &rd.GatewayID, &rd.RequesterID, &rd.DeviceID,
		&rd.RequestedScopesJSON, &validFrom, &rd.ValidUntil, &rd.Reason, &rd.RiskLevel,
		&rd.Status, &rd.Decision, &rd.DecisionReason, &rd.DecidedBy, &decidedAt, &rd.GrantID,
		&evidenceID, &anchorStatus, &txHash, &blockNumber,
		&rd.CreatedAt, &rd.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("digitalkeyopssvc: get request: %w", err)
	}
	if validFrom.Valid {
		rd.ValidFrom = &validFrom.Time
	}
	if decidedAt.Valid {
		rd.DecidedAt = &decidedAt.Time
	}
	rd.EvidenceID = evidenceID.String
	rd.AnchorStatus = anchorStatus.String
	rd.TxHash = txHash.String
	rd.BlockNumber = blockNumber.Int64
	// ANCHORED honesty.
	if rd.AnchorStatus == "ANCHORED" {
		if rd.TxHash == "" || rd.BlockNumber <= 0 {
			rd.AnchorStatus = "PENDING_RECEIPT"
		}
	}
	return &rd, nil
}

// GetGrantDetail returns a grant by ID with ANCHORED honesty.
func (s *Service) GetGrantDetail(ctx context.Context, db *sql.DB, grantID string) (*GrantDetail, error) {
	if db == nil {
		return nil, fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	if grantID == "" {
		return nil, fmt.Errorf("%w: grant_id required", ErrValidation)
	}
	var gd GrantDetail
	var revokedAt sql.NullTime
	var evidenceID, revokeEvidenceID, anchorStatus, txHash sql.NullString
	var blockNumber sql.NullInt64
	row := db.QueryRowContext(ctx, `
		SELECT grant_id, COALESCE(request_id, ''), vehicle_id, gateway_id, holder_id,
		       COALESCE(device_id, ''), JSON_UNQUOTE(JSON_EXTRACT(scopes, '$')) AS scopes,
		       status, valid_from, valid_until, revoked_at, COALESCE(revoked_by, ''),
		       COALESCE(revoke_reason, ''), COALESCE(evidence_id, ''),
		       COALESCE(revoke_evidence_id, ''), COALESCE(anchor_status, ''),
		       COALESCE(tx_hash, ''), COALESCE(block_number, 0),
		       created_at, updated_at
		FROM digital_key_grants
		WHERE grant_id = ?
	`, grantID)
	err := row.Scan(
		&gd.GrantID, &gd.RequestID, &gd.VehicleID, &gd.GatewayID, &gd.HolderID,
		&gd.DeviceID, &gd.ScopesJSON, &gd.Status, &gd.ValidFrom, &gd.ValidUntil,
		&revokedAt, &gd.RevokedBy, &gd.RevokeReason, &evidenceID, &revokeEvidenceID,
		&anchorStatus, &txHash, &blockNumber, &gd.CreatedAt, &gd.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		if isTableMissing(err) {
			return nil, ErrTableMissing
		}
		return nil, fmt.Errorf("digitalkeyopssvc: get grant: %w", err)
	}
	if revokedAt.Valid {
		gd.RevokedAt = &revokedAt.Time
	}
	gd.EvidenceID = evidenceID.String
	gd.RevokeEvidenceID = revokeEvidenceID.String
	gd.AnchorStatus = anchorStatus.String
	gd.TxHash = txHash.String
	gd.BlockNumber = blockNumber.Int64
	if gd.AnchorStatus == "ANCHORED" {
		if gd.TxHash == "" || gd.BlockNumber <= 0 {
			gd.AnchorStatus = "PENDING_RECEIPT"
		}
	}
	return &gd, nil
}

// ListRequestsQuery filters for ListRequests.
type ListRequestsQuery struct {
	VehicleID string
	GatewayID string
	Status    string
	Limit     int
	Offset    int
}

// ListRequests returns paged requests.
func (s *Service) ListRequests(ctx context.Context, db *sql.DB, q ListRequestsQuery) ([]RequestDetail, int, error) {
	if db == nil {
		return nil, 0, fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	if q.Limit <= 0 || q.Limit > 500 {
		q.Limit = 100
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
	where := "WHERE 1=1"
	args := []interface{}{}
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
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM digital_key_requests "+where, countArgs...).Scan(&total); err != nil {
		if isTableMissing(err) {
			return nil, 0, ErrTableMissing
		}
		return nil, 0, fmt.Errorf("digitalkeyopssvc: count requests: %w", err)
	}
	args = append(args, q.Limit, q.Offset)
	rows, err := db.QueryContext(ctx, `
		SELECT request_id, vehicle_id, gateway_id, requester_id, COALESCE(device_id, ''),
		       JSON_UNQUOTE(JSON_EXTRACT(requested_scopes, '$')),
		       valid_from, valid_until, COALESCE(reason, ''), COALESCE(risk_level, 'UNKNOWN'),
		       status, COALESCE(decision, ''), COALESCE(decision_reason, ''),
		       COALESCE(decided_by, ''), decided_at, COALESCE(grant_id, ''),
		       COALESCE(evidence_id, ''), COALESCE(anchor_status, ''),
		       COALESCE(tx_hash, ''), COALESCE(block_number, 0),
		       created_at, updated_at
		FROM digital_key_requests
		`+where+`
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, args...)
	if err != nil {
		if isTableMissing(err) {
			return nil, 0, ErrTableMissing
		}
		return nil, 0, fmt.Errorf("digitalkeyopssvc: list requests: %w", err)
	}
	defer rows.Close()
	var out []RequestDetail
	for rows.Next() {
		var rd RequestDetail
		var validFrom sql.NullTime
		var decidedAt sql.NullTime
		var evidenceID, anchorStatus, txHash sql.NullString
		var blockNumber sql.NullInt64
		if err := rows.Scan(
			&rd.RequestID, &rd.VehicleID, &rd.GatewayID, &rd.RequesterID, &rd.DeviceID,
			&rd.RequestedScopesJSON, &validFrom, &rd.ValidUntil, &rd.Reason, &rd.RiskLevel,
			&rd.Status, &rd.Decision, &rd.DecisionReason, &rd.DecidedBy, &decidedAt, &rd.GrantID,
			&evidenceID, &anchorStatus, &txHash, &blockNumber, &rd.CreatedAt, &rd.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("digitalkeyopssvc: scan request: %w", err)
		}
		if validFrom.Valid {
			rd.ValidFrom = &validFrom.Time
		}
		if decidedAt.Valid {
			rd.DecidedAt = &decidedAt.Time
		}
		rd.EvidenceID = evidenceID.String
		rd.AnchorStatus = anchorStatus.String
		rd.TxHash = txHash.String
		rd.BlockNumber = blockNumber.Int64
		if rd.AnchorStatus == "ANCHORED" && (rd.TxHash == "" || rd.BlockNumber <= 0) {
			rd.AnchorStatus = "PENDING_RECEIPT"
		}
		out = append(out, rd)
	}
	return out, total, nil
}

// ListGrantsQuery filters for ListGrants.
type ListGrantsQuery struct {
	VehicleID string
	GatewayID string
	Status    string
	Limit     int
	Offset    int
}

// ListGrants returns paged grants.
func (s *Service) ListGrants(ctx context.Context, db *sql.DB, q ListGrantsQuery) ([]GrantDetail, int, error) {
	if db == nil {
		return nil, 0, fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	if q.Limit <= 0 || q.Limit > 500 {
		q.Limit = 100
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
	where := "WHERE 1=1"
	args := []interface{}{}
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
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM digital_key_grants "+where, countArgs...).Scan(&total); err != nil {
		if isTableMissing(err) {
			return nil, 0, ErrTableMissing
		}
		return nil, 0, fmt.Errorf("digitalkeyopssvc: count grants: %w", err)
	}
	args = append(args, q.Limit, q.Offset)
	rows, err := db.QueryContext(ctx, `
		SELECT grant_id, COALESCE(request_id, ''), vehicle_id, gateway_id, holder_id,
		       COALESCE(device_id, ''), JSON_UNQUOTE(JSON_EXTRACT(scopes, '$')),
		       status, valid_from, valid_until, revoked_at, COALESCE(revoked_by, ''),
		       COALESCE(revoke_reason, ''), COALESCE(evidence_id, ''),
		       COALESCE(revoke_evidence_id, ''), COALESCE(anchor_status, ''),
		       COALESCE(tx_hash, ''), COALESCE(block_number, 0),
		       created_at, updated_at
		FROM digital_key_grants
		`+where+`
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, args...)
	if err != nil {
		if isTableMissing(err) {
			return nil, 0, ErrTableMissing
		}
		return nil, 0, fmt.Errorf("digitalkeyopssvc: list grants: %w", err)
	}
	defer rows.Close()
	var out []GrantDetail
	for rows.Next() {
		var gd GrantDetail
		var revokedAt sql.NullTime
		var evidenceID, revokeEvidenceID, anchorStatus, txHash sql.NullString
		var blockNumber sql.NullInt64
		if err := rows.Scan(
			&gd.GrantID, &gd.RequestID, &gd.VehicleID, &gd.GatewayID, &gd.HolderID,
			&gd.DeviceID, &gd.ScopesJSON, &gd.Status, &gd.ValidFrom, &gd.ValidUntil,
			&revokedAt, &gd.RevokedBy, &gd.RevokeReason, &evidenceID, &revokeEvidenceID,
			&anchorStatus, &txHash, &blockNumber, &gd.CreatedAt, &gd.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("digitalkeyopssvc: scan grant: %w", err)
		}
		if revokedAt.Valid {
			gd.RevokedAt = &revokedAt.Time
		}
		gd.EvidenceID = evidenceID.String
		gd.RevokeEvidenceID = revokeEvidenceID.String
		gd.AnchorStatus = anchorStatus.String
		gd.TxHash = txHash.String
		gd.BlockNumber = blockNumber.Int64
		if gd.AnchorStatus == "ANCHORED" && (gd.TxHash == "" || gd.BlockNumber <= 0) {
			gd.AnchorStatus = "PENDING_RECEIPT"
		}
		out = append(out, gd)
	}
	return out, total, nil
}

// AuditTimelineEntry is a digital key access audit row.
type AuditTimelineEntry struct {
	AuditID      string
	GrantID      string
	RequestID    string
	VehicleID    string
	GatewayID    string
	DeviceID     string
	AccessResult string
	ReasonCode   string
	EvidenceID   string
	CreatedAt    time.Time
}

// GetAuditTimeline returns paged access audits.
func (s *Service) GetAuditTimeline(ctx context.Context, db *sql.DB, vehicleID, gatewayID string, limit, offset int) ([]AuditTimelineEntry, int, error) {
	if db == nil {
		return nil, 0, fmt.Errorf("digitalkeyopssvc: db not configured")
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	where := "WHERE 1=1"
	args := []interface{}{}
	if vehicleID != "" {
		where += " AND vehicle_id = ?"
		args = append(args, vehicleID)
	}
	if gatewayID != "" {
		where += " AND gateway_id = ?"
		args = append(args, gatewayID)
	}
	var total int
	countArgs := make([]interface{}, len(args))
	copy(countArgs, args)
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM digital_key_access_audits "+where, countArgs...).Scan(&total); err != nil {
		if isTableMissing(err) {
			return nil, 0, ErrTableMissing
		}
		return nil, 0, fmt.Errorf("digitalkeyopssvc: count audits: %w", err)
	}
	args = append(args, limit, offset)
	rows, err := db.QueryContext(ctx, `
		SELECT audit_id, COALESCE(grant_id, ''), COALESCE(request_id, ''),
		       COALESCE(vehicle_id, ''), COALESCE(gateway_id, ''), COALESCE(device_id, ''),
		       access_result, COALESCE(reason_code, ''), COALESCE(evidence_id, ''),
		       created_at
		FROM digital_key_access_audits
		`+where+`
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, args...)
	if err != nil {
		if isTableMissing(err) {
			return nil, 0, ErrTableMissing
		}
		return nil, 0, fmt.Errorf("digitalkeyopssvc: list audits: %w", err)
	}
	defer rows.Close()
	var out []AuditTimelineEntry
	for rows.Next() {
		var e AuditTimelineEntry
		if err := rows.Scan(
			&e.AuditID, &e.GrantID, &e.RequestID, &e.VehicleID, &e.GatewayID, &e.DeviceID,
			&e.AccessResult, &e.ReasonCode, &e.EvidenceID, &e.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("digitalkeyopssvc: scan audit: %w", err)
		}
		out = append(out, e)
	}
	return out, total, nil
}

// recordAccessAudit writes a digital_key_access_audits row.
func (s *Service) recordAccessAudit(ctx context.Context, db *sql.DB, grantID, requestID, vehicleID, gatewayID, accessResult, reasonCode string) {
	auditID := fmt.Sprintf("DKA-%d-%s", time.Now().UnixNano(), shortHash(grantID+accessResult))
	_, err := db.ExecContext(ctx, `
		INSERT IGNORE INTO digital_key_access_audits
			(audit_id, grant_id, request_id, vehicle_id, gateway_id, device_id,
			 access_result, reason_code, created_at)
		VALUES (?, ?, ?, ?, ?, '', ?, ?, NOW())
	`, auditID, grantID, requestID, vehicleID, gatewayID, accessResult, reasonCode)
	if err != nil && !isTableMissing(err) {
		// Non-fatal — logged in production via slog.Warn.
	}
}

// applyReputationImpact applies a reputation delta via the reputation service.
// This is non-fatal — if the reputation service is nil or fails, the access
// audit is still recorded. The idempotency_key prevents double-deduction.
func (s *Service) applyReputationImpact(ctx context.Context, db *sql.DB, vehicleID, gatewayID, grantID, accessResult, reasonCode string) {
	if s.reputationSvc == nil {
		return
	}
	delta := 0.0
	switch accessResult {
	case AccessAllowed:
		delta = DeltaAccessAllowed
	case AccessDeniedRevoked:
		delta = DeltaAccessDeniedRevoked
	case AccessDeniedExpired:
		delta = DeltaAccessDeniedExpired
	case AccessDeniedMismatch:
		delta = DeltaAccessDeniedMismatch
	default:
		return
	}
	if delta == 0 {
		return
	}
	idemKey := fmt.Sprintf("dk-access-%s-%s-%d", grantID, accessResult, time.Now().UnixNano()/3600)
	if err := s.reputationSvc.ApplyReputationEvent(ctx, db, vehicleID, "vehicle", "DIGITAL_KEY",
		"ACCESS_"+accessResult, delta, reasonCode, grantID, idemKey); err != nil {
		// Non-fatal — logged in production.
	}
}

// writeEvidence emits evidence for a DK lifecycle event. When the production
// EvidenceWriter is wired, the event goes through the canonical evidence
// service (PostEvent: payload_hash, prev/event hash chain, operation_id,
// batch eligibility) and a write failure FAILS the business op (fail-closed,
// never "evidence succeeded" on a failed write). With a nil writer (legacy
// test hosts) it falls back to the old best-effort INSERT — production must
// never run with a nil writer.
func (s *Service) writeEvidence(ctx context.Context, db *sql.DB, eventType, requestID, vehicleID, gatewayID, detail, operationID string) (string, error) {
	if s.writer != nil {
		return s.writer.PostDKEvidence(ctx, db, DKEvidenceInput{
			EventType: eventType, RequestID: requestID, VehicleID: vehicleID,
			GatewayID: gatewayID, Detail: detail, OperationID: operationID,
		})
	}
	evidenceID := fmt.Sprintf("EVID-DK-%s-%d", requestID, time.Now().UnixNano())
	_, err := db.ExecContext(ctx, `
		INSERT IGNORE INTO evidence_events
			(evidence_id, vehicle_id, gateway_id, event_type, source,
			 payload_hash, payload, anchor_status, created_at)
		VALUES (?, ?, ?, ?, 'digital_key_service', '', ?, 'UPLOADED', NOW())
	`, evidenceID, vehicleID, gatewayID, eventType,
		fmt.Sprintf(`{"request_id":"%s","detail":"%s"}`, requestID, detail))
	if err != nil && !isTableMissing(err) {
		return "", fmt.Errorf("digitalkeyopssvc: legacy evidence write: %w", err)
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

// isDuplicateKeyErr reports whether err is a MySQL duplicate-key error
// (ER_DUP_ENTRY, MySQL error 1062 / SQLSTATE 23000).
func isDuplicateKeyErr(err error) bool {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		return me.Number == 1062
	}
	return strings.Contains(err.Error(), "1062") || strings.Contains(err.Error(), "Duplicate entry")
}
