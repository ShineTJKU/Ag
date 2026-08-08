// Package opssvc provides the Entity Panorama aggregation API for the
// operations console.
//
// This service backs GET /api/v1/ops/entities/{entity_id}/panorama. It lets
// an operator pass a single entity_id (vehicle_id / gateway_id / subject_id /
// publisher_id) and receive the entity's state across OTA, Digital Key, V2X,
// Evidence, and Governance chains in one response.
//
// Design rules:
//   - Entity identification priority: vehicle > gateway > subject > publisher.
//   - Each chain query is isolated; a failure sets that chain's status=UNKNOWN
//     and adds a diagnostic, but the overall response stays 200.
//   - tx_hash / block_number are only returned when truly present; an empty
//     tx_hash or block_number <= 0 MUST NOT be reported as ANCHORED.
//   - Evidence Merkle state uses merkle_root only (never batch_root).
//   - On-chain checked=false is returned as false, never upgraded to PASS.
package opssvc

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// Service is the Entity Panorama aggregator.
type Service struct{}

// NewService constructs the Service.
func NewService() *Service { return &Service{} }

// EntityPanoramaResponse is the top-level response.
type EntityPanoramaResponse struct {
	EntityID     string              `json:"entity_id"`
	EntityType   string              `json:"entity_type"` // vehicle | gateway | publisher | subject | unknown
	GeneratedAt  string              `json:"generated_at"`
	Summary      EntityPanoramaSummary   `json:"summary"`
	Chains       EntityPanoramaChains   `json:"chains"`
	RecentEvents []PanoramaEvent     `json:"recent_events"`
	Diagnostics  []PanoramaDiagnostic `json:"diagnostics"`
}

// EntityPanoramaSummary is the high-level entity summary.
type EntityPanoramaSummary struct {
	OverallStatus       string     `json:"overall_status"` // OK | WARNING | ERROR | PARTIAL | UNKNOWN
	HasAnchoredEvidence bool       `json:"has_anchored_evidence"`
	PendingEvidenceCount int       `json:"pending_evidence_count"`
	RiskLevel           string     `json:"risk_level"` // LOW | MEDIUM | HIGH | CRITICAL | UNKNOWN
	LastActivityAt      *time.Time `json:"last_activity_at,omitempty"`
}

// EntityPanoramaChains holds the per-chain state.
type EntityPanoramaChains struct {
	OTA        OTAChainState        `json:"ota"`
	DigitalKey DigitalKeyChainState `json:"digital_key"`
	V2X        V2XChainState        `json:"v2x"`
	Evidence   EvidenceChainState   `json:"evidence"`
	Governance GovernanceState      `json:"governance"`
}

// chainCommonFields are the unified fields every chain carries.
type chainCommonFields struct {
	Status      string  `json:"status"`       // OK | WARNING | ERROR | NOT_CONFIGURED | NOT_APPLICABLE | UNKNOWN
	StatusReason string  `json:"status_reason"`
	LastEventAt *string `json:"last_event_at"`
	EvidenceID  *string `json:"evidence_id"`
	AnchorStatus *string `json:"anchor_status"`
	TxHash       *string `json:"tx_hash"`
	BlockNumber  *int64  `json:"block_number"`
}

// OTAChainState is the OTA chain state for the entity.
type OTAChainState struct {
	chainCommonFields
	CurrentVersion    string `json:"current_version"`
	TargetVersion     string `json:"target_version"`
	LatestReleaseID   string `json:"latest_release_id"`
	LatestCampaignID  string `json:"latest_campaign_id"`
	InstallStatus     string `json:"install_status"`
	InstallError      string `json:"install_error"`
}

// DigitalKeyChainState is the Digital Key chain state.
type DigitalKeyChainState struct {
	chainCommonFields
	ActiveAuthorizations  int    `json:"active_authorizations"`
	RevokedAuthorizations int    `json:"revoked_authorizations"`
	ExpiredAuthorizations int    `json:"expired_authorizations"`
	LatestGrantID         string `json:"latest_grant_id"`
	LatestRevokeEventID   string `json:"latest_revoke_event_id"`
}

// V2XChainState is the V2X chain state.
type V2XChainState struct {
	chainCommonFields
	ReputationScore float64 `json:"reputation_score"`
	CandidateCount  int     `json:"candidate_count"`
	ConfirmedCount  int     `json:"confirmed_count"`
	RejectedCount   int     `json:"rejected_count"`
	LatestReasonCode string `json:"latest_reason_code"`
}

// EvidenceChainState is the Evidence chain state.
type EvidenceChainState struct {
	chainCommonFields
	TotalEvents       int    `json:"total_events"`
	AnchoredEvents    int    `json:"anchored_events"`
	PendingEvents     int    `json:"pending_events"`
	FailedEvents      int    `json:"failed_events"`
	LatestBatchID     string `json:"latest_batch_id"`
	LatestMerkleRoot  string `json:"latest_merkle_root"`
	OffChainMerkleOK  bool   `json:"off_chain_merkle_ok"`
	ProofsOK          bool   `json:"proofs_ok"`
	OnChainChecked    bool   `json:"on_chain_checked"`
	OnChainRootMatch  bool   `json:"on_chain_root_match"`
}

// GovernanceState is the governance chain state.
type GovernanceState struct {
	chainCommonFields
	IdentityStatus      string `json:"identity_status"`
	TrustStatus         string `json:"trust_status"`
	AuthorizationStatus string `json:"authorization_status"`
	Revoked             bool   `json:"revoked"`
	PendingReceiptCount int    `json:"pending_receipt_count"`
}

// PanoramaEvent is a unified recent-event entry.
type PanoramaEvent struct {
	ID         string  `json:"id"`
	Source     string  `json:"source"` // evidence_event | trust_event | operator_audit
	Timestamp  string  `json:"timestamp"`
	Action     string  `json:"action"`
	Actor      string  `json:"actor"`
	Domain     string  `json:"domain"`
	Status     string  `json:"status"`
	Detail     string  `json:"detail,omitempty"`
	EvidenceID *string `json:"evidence_id,omitempty"`
}

// PanoramaDiagnostic records a per-chain query failure.
type PanoramaDiagnostic struct {
	Chain string `json:"chain"`
	Error string `json:"error"`
}

// EntityNotFoundError is returned when entity_id matches no known entity type.
type EntityNotFoundError struct{ EntityID string }

func (e *EntityNotFoundError) Error() string {
	return fmt.Sprintf("entity %s not found", e.EntityID)
}

// GetEntityPanorama builds the panorama for the given entity_id.
func (s *Service) GetEntityPanorama(ctx context.Context, db *sql.DB, entityID string) (*EntityPanoramaResponse, error) {
	if db == nil {
		return nil, fmt.Errorf("opssvc: db not configured")
	}
	if entityID == "" {
		return nil, &EntityNotFoundError{EntityID: entityID}
	}

	entityType, err := s.identifyEntity(ctx, db, entityID)
	if err != nil {
		return nil, err
	}

	resp := &EntityPanoramaResponse{
		EntityID:    entityID,
		EntityType:  entityType,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
	}

	var diags []PanoramaDiagnostic

	// Each chain is queried independently; failures become diagnostics.
	ota, otaDiag := s.queryOTA(ctx, db, entityID, entityType)
	resp.Chains.OTA = ota
	if otaDiag != nil {
		diags = append(diags, *otaDiag)
	}

	dk, dkDiag := s.queryDigitalKey(ctx, db, entityID, entityType)
	resp.Chains.DigitalKey = dk
	if dkDiag != nil {
		diags = append(diags, *dkDiag)
	}

	v2x, v2xDiag := s.queryV2X(ctx, db, entityID, entityType)
	resp.Chains.V2X = v2x
	if v2xDiag != nil {
		diags = append(diags, *v2xDiag)
	}

	ev, evDiag := s.queryEvidence(ctx, db, entityID, entityType)
	resp.Chains.Evidence = ev
	if evDiag != nil {
		diags = append(diags, *evDiag)
	}

	gov, govDiag := s.queryGovernance(ctx, db, entityID, entityType)
	resp.Chains.Governance = gov
	if govDiag != nil {
		diags = append(diags, *govDiag)
	}

	events, eventsDiag := s.queryRecentEvents(ctx, db, entityID, entityType)
	resp.RecentEvents = events
	if eventsDiag != nil {
		diags = append(diags, *eventsDiag)
	}

	resp.Diagnostics = diags
	s.computeSummary(resp)
	return resp, nil
}

// identifyEntity determines the entity type by priority: vehicle > gateway >
// subject > publisher > unknown. Returns EntityNotFoundError if no match.
func (s *Service) identifyEntity(ctx context.Context, db *sql.DB, entityID string) (string, error) {
	var tmp string
	// 1. vehicle
	err := db.QueryRowContext(ctx, `SELECT vehicle_id FROM vehicles WHERE vehicle_id = ? LIMIT 1`, entityID).Scan(&tmp)
	if err == nil {
		return "vehicle", nil
	}
	if err != sql.ErrNoRows && !isTableMissingError(err) {
		return "", fmt.Errorf("opssvc: identify vehicle: %w", err)
	}
	// 2. gateway
	err = db.QueryRowContext(ctx, `SELECT gateway_id FROM gateways WHERE gateway_id = ? LIMIT 1`, entityID).Scan(&tmp)
	if err == nil {
		return "gateway", nil
	}
	if err != sql.ErrNoRows && !isTableMissingError(err) {
		return "", fmt.Errorf("opssvc: identify gateway: %w", err)
	}
	// 3. subject (digital_key_authorizations.subject_id)
	err = db.QueryRowContext(ctx, `SELECT subject_id FROM digital_key_authorizations WHERE subject_id = ? LIMIT 1`, entityID).Scan(&tmp)
	if err == nil {
		return "subject", nil
	}
	if err != sql.ErrNoRows && !isTableMissingError(err) {
		return "", fmt.Errorf("opssvc: identify subject: %w", err)
	}
	// 4. publisher (firmware_releases.publisher)
	err = db.QueryRowContext(ctx, `SELECT publisher FROM firmware_releases WHERE publisher = ? LIMIT 1`, entityID).Scan(&tmp)
	if err == nil {
		return "publisher", nil
	}
	if err != sql.ErrNoRows && !isTableMissingError(err) {
		return "", fmt.Errorf("opssvc: identify publisher: %w", err)
	}
	// 5. reputation subject (entity_reputation.subject_id) — covers V2X sources,
	// devices, operators, and any other business subject that has produced
	// reputation events but does not appear in vehicles/gateways/digital_key/
	// firmware tables. Without this branch, an entity that only has reputation
	// records (e.g. a V2X source flagged for spoofing) would be reported as
	// ENTITY_NOT_FOUND and the panorama page could never render its reputation
	// panel — even though the reputation API itself returns 200 for the same ID.
	err = db.QueryRowContext(ctx, `SELECT subject_id FROM entity_reputation WHERE subject_id = ? LIMIT 1`, entityID).Scan(&tmp)
	if err == nil {
		return "subject", nil
	}
	if err != sql.ErrNoRows && !isTableMissingError(err) {
		return "", fmt.Errorf("opssvc: identify reputation subject: %w", err)
	}
	return "", &EntityNotFoundError{EntityID: entityID}
}

// queryOTA builds the OTA chain state.
func (s *Service) queryOTA(ctx context.Context, db *sql.DB, entityID, entityType string) (OTAChainState, *PanoramaDiagnostic) {
	st := OTAChainState{chainCommonFields: chainCommonFields{Status: "NOT_CONFIGURED", StatusReason: "no OTA data for entity"}}
	if entityType == "vehicle" {
		// current_version + ota_status from vehicles
		var curVer, otaStatus sql.NullString
		err := db.QueryRowContext(ctx, `
			SELECT COALESCE(current_version,''), COALESCE(ota_status,'')
			FROM vehicles WHERE vehicle_id = ?
		`, entityID).Scan(&curVer, &otaStatus)
		if err != nil && !isTableMissingError(err) && err != sql.ErrNoRows {
			return OTAChainState{chainCommonFields: chainCommonFields{Status: "UNKNOWN", StatusReason: err.Error()}},
				&PanoramaDiagnostic{Chain: "ota", Error: err.Error()}
		}
		st.CurrentVersion = curVer.String
		st.InstallStatus = otaStatus.String

		// latest ota_task for this vehicle
		var taskID, campID, taskStatus sql.NullString
		err = db.QueryRowContext(ctx, `
			SELECT task_id, campaign_id, status FROM ota_tasks
			WHERE vehicle_id = ? ORDER BY updated_at DESC LIMIT 1
		`, entityID).Scan(&taskID, &campID, &taskStatus)
		if err != nil && !isTableMissingError(err) && err != sql.ErrNoRows {
			return OTAChainState{chainCommonFields: chainCommonFields{Status: "UNKNOWN", StatusReason: err.Error()}},
				&PanoramaDiagnostic{Chain: "ota", Error: err.Error()}
		}
		st.LatestCampaignID = campID.String
		if taskStatus.String != "" {
			st.InstallStatus = taskStatus.String
		}

		// latest release + target version via campaign
		if campID.String != "" {
			var relID, relVersion sql.NullString
			_ = db.QueryRowContext(ctx, `
				SELECT c.release_id, COALESCE(r.version,'')
				FROM ota_campaigns c LEFT JOIN firmware_releases r ON r.release_id = c.release_id
				WHERE c.campaign_id = ? LIMIT 1
			`, campID.String).Scan(&relID, &relVersion)
			st.LatestReleaseID = relID.String
			st.TargetVersion = relVersion.String
		}
		st.Status = "OK"
		st.StatusReason = "vehicle OTA state loaded"
		if st.InstallStatus == "FAILED" {
			st.Status = "ERROR"
			st.InstallError = "last OTA task failed"
		}
	} else {
		st.Status = "NOT_APPLICABLE"
		st.StatusReason = fmt.Sprintf("OTA chain not applicable for entity_type=%s", entityType)
	}
	return st, nil
}

// queryDigitalKey builds the Digital Key chain state.
func (s *Service) queryDigitalKey(ctx context.Context, db *sql.DB, entityID, entityType string) (DigitalKeyChainState, *PanoramaDiagnostic) {
	st := DigitalKeyChainState{chainCommonFields: chainCommonFields{Status: "NOT_CONFIGURED", StatusReason: "no digital key data"}}
	// Filter column depends on entity type.
	col := "vehicle_id"
	switch entityType {
	case "gateway":
		col = "gateway_id"
	case "subject":
		col = "subject_id"
	case "publisher":
		st.Status = "NOT_APPLICABLE"
		st.StatusReason = "digital key chain not applicable for publisher"
		return st, nil
	}
	// Active / revoked / expired counts. valid_until < NOW() and not revoked => expired.
	row := db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT
			SUM(CASE WHEN status='ACTIVE' AND revoked=0 THEN 1 ELSE 0 END),
			SUM(CASE WHEN revoked=1 THEN 1 ELSE 0 END),
			SUM(CASE WHEN revoked=0 AND valid_until IS NOT NULL AND valid_until < NOW() THEN 1 ELSE 0 END),
			MAX(CASE WHEN status='ACTIVE' AND revoked=0 THEN authorization_id END)
		FROM digital_key_authorizations WHERE %s = ?
	`, col), entityID)
	var active, revoked, expired sql.NullInt64
	var latestGrant sql.NullString
	err := row.Scan(&active, &revoked, &expired, &latestGrant)
	if err != nil && !isTableMissingError(err) && err != sql.ErrNoRows {
		return DigitalKeyChainState{chainCommonFields: chainCommonFields{Status: "UNKNOWN", StatusReason: err.Error()}},
			&PanoramaDiagnostic{Chain: "digital_key", Error: err.Error()}
	}
	if isTableMissingError(err) {
		st.Status = "NOT_CONFIGURED"
		st.StatusReason = "digital_key_authorizations table not configured"
		return st, nil
	}
	st.ActiveAuthorizations = int(active.Int64)
	st.RevokedAuthorizations = int(revoked.Int64)
	st.ExpiredAuthorizations = int(expired.Int64)
	st.LatestGrantID = latestGrant.String
	st.Status = "OK"
	st.StatusReason = "digital key authorizations loaded"
	if st.ActiveAuthorizations == 0 && st.RevokedAuthorizations > 0 {
		st.Status = "WARNING"
		st.StatusReason = "all authorizations revoked"
	}
	return st, nil
}

// queryV2X builds the V2X chain state.
func (s *Service) queryV2X(ctx context.Context, db *sql.DB, entityID, entityType string) (V2XChainState, *PanoramaDiagnostic) {
	st := V2XChainState{chainCommonFields: chainCommonFields{Status: "NOT_CONFIGURED", StatusReason: "no V2X data"}}
	// reputation
	var score sql.NullFloat64
	var level, svcStatus sql.NullString
	err := db.QueryRowContext(ctx, `
		SELECT score, COALESCE(level,''), COALESCE(service_status,'')
		FROM v2x_reputation WHERE entity_id = ? LIMIT 1
	`, entityID).Scan(&score, &level, &svcStatus)
	if err != nil && !isTableMissingError(err) && err != sql.ErrNoRows {
		return V2XChainState{chainCommonFields: chainCommonFields{Status: "UNKNOWN", StatusReason: err.Error()}},
			&PanoramaDiagnostic{Chain: "v2x", Error: err.Error()}
	}
	if err == nil {
		st.ReputationScore = score.Float64
		st.Status = "OK"
		st.StatusReason = fmt.Sprintf("level=%s service=%s", level.String, svcStatus.String)
	} else if isTableMissingError(err) {
		st.Status = "NOT_CONFIGURED"
		st.StatusReason = "v2x_reputation table not configured"
		return st, nil
	}
	// candidate / confirmed / rejected counts from v2x_events.
	// Confirmed = decision='CONFIRMED'; Rejected = decision='REJECTED'.
	col := "source_id"
	if entityType == "vehicle" {
		col = "vehicle_id"
	} else if entityType == "gateway" {
		col = "gateway_id"
	}
	var cand, confirmed, rejected sql.NullInt64
	var reason sql.NullString
	err = db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(*),
			SUM(CASE WHEN decision='CONFIRMED' THEN 1 ELSE 0 END),
			SUM(CASE WHEN decision='REJECTED' THEN 1 ELSE 0 END),
			(SELECT reason_code FROM v2x_events WHERE %s = ? AND reason_code IS NOT NULL AND reason_code <> '' ORDER BY created_at DESC LIMIT 1)
		FROM v2x_events WHERE %s = ?
	`, col, col), entityID, entityID).Scan(&cand, &confirmed, &rejected, &reason)
	if err != nil && !isTableMissingError(err) {
		return V2XChainState{chainCommonFields: chainCommonFields{Status: "UNKNOWN", StatusReason: err.Error()}},
			&PanoramaDiagnostic{Chain: "v2x", Error: err.Error()}
	}
	st.CandidateCount = int(cand.Int64)
	st.ConfirmedCount = int(confirmed.Int64)
	st.RejectedCount = int(rejected.Int64)
	st.LatestReasonCode = reason.String
	if st.RejectedCount > 0 && st.ConfirmedCount == 0 {
		st.Status = "WARNING"
	}
	return st, nil
}

// queryEvidence builds the Evidence chain state.
func (s *Service) queryEvidence(ctx context.Context, db *sql.DB, entityID, entityType string) (EvidenceChainState, *PanoramaDiagnostic) {
	st := EvidenceChainState{chainCommonFields: chainCommonFields{Status: "NOT_CONFIGURED", StatusReason: "no evidence data"}}
	// Filter column. For publisher, there's no direct evidence link.
	col := "vehicle_id"
	switch entityType {
	case "gateway":
		col = "gateway_id"
	case "subject":
		// evidence_events has entity_id column; fall back to it for subject.
		col = "entity_id"
	case "publisher":
		st.Status = "NOT_APPLICABLE"
		st.StatusReason = "evidence chain not directly indexed for publisher"
		return st, nil
	}
	var total, anchored, pending, failed sql.NullInt64
	var lastEvent sql.NullTime
	err := db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(*),
			SUM(CASE WHEN COALESCE(anchor_status,'')='ANCHORED' THEN 1 ELSE 0 END),
			SUM(CASE WHEN COALESCE(anchor_status,'') IN ('UPLOADED','BATCHED','PENDING_RECEIPT') THEN 1 ELSE 0 END),
			SUM(CASE WHEN COALESCE(anchor_status,'')='FAILED' THEN 1 ELSE 0 END),
			MAX(created_at)
		FROM evidence_events WHERE %s = ?
	`, col), entityID).Scan(&total, &anchored, &pending, &failed, &lastEvent)
	if err != nil && !isTableMissingError(err) {
		return EvidenceChainState{chainCommonFields: chainCommonFields{Status: "UNKNOWN", StatusReason: err.Error()}},
			&PanoramaDiagnostic{Chain: "evidence", Error: err.Error()}
	}
	if isTableMissingError(err) {
		st.Status = "NOT_CONFIGURED"
		st.StatusReason = "evidence_events table not configured"
		return st, nil
	}
	st.TotalEvents = int(total.Int64)
	st.AnchoredEvents = int(anchored.Int64)
	st.PendingEvents = int(pending.Int64)
	st.FailedEvents = int(failed.Int64)
	if lastEvent.Valid {
		ts := lastEvent.Time.Format(time.RFC3339)
		st.LastEventAt = &ts
	}
	st.Status = "OK"
	st.StatusReason = "evidence events loaded"
	if st.TotalEvents == 0 {
		st.Status = "NOT_CONFIGURED"
		st.StatusReason = "no evidence events for entity"
		return st, nil
	}
	if st.FailedEvents > 0 {
		st.Status = "ERROR"
		st.StatusReason = fmt.Sprintf("%d failed evidence events", st.FailedEvents)
	} else if st.PendingEvents > 0 {
		st.Status = "WARNING"
		st.StatusReason = fmt.Sprintf("%d pending evidence events", st.PendingEvents)
	}

	// latest batch + merkle_root + on-chain anchor info.
	var batchID, merkleRoot, batchStatus, txHash sql.NullString
	var blockNum sql.NullInt64
	err = db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT b.batch_id, COALESCE(b.merkle_root,''), COALESCE(b.status,''),
		       b.tx_hash, b.block_number
		FROM evidence_batches b
		WHERE b.batch_id IN (
			SELECT DISTINCT COALESCE(batch_id,'') FROM evidence_events WHERE %s = ? AND batch_id IS NOT NULL AND batch_id <> ''
		)
		ORDER BY b.created_at DESC LIMIT 1
	`, col), entityID).Scan(&batchID, &merkleRoot, &batchStatus, &txHash, &blockNum)
	if err != nil && err != sql.ErrNoRows && !isTableMissingError(err) {
		// Non-fatal: record diagnostic but keep the chain state.
		st.StatusReason = st.StatusReason + "; batch lookup error: " + err.Error()
	}
	if err == nil {
		st.LatestBatchID = batchID.String
		st.LatestMerkleRoot = merkleRoot.String
		batchAnchorStatus := batchStatus.String
		st.AnchorStatus = &batchAnchorStatus
		// tx_hash / block_number only when truly present.
		if txHash.String != "" {
			th := txHash.String
			st.TxHash = &th
		}
		if blockNum.Valid && blockNum.Int64 > 0 {
			bn := blockNum.Int64
			st.BlockNumber = &bn
		}
		// Anchored requires non-empty tx_hash AND block_number > 0.
		if batchStatus.String == "ANCHORED" && (txHash.String == "" || !blockNum.Valid || blockNum.Int64 <= 0) {
			downgraded := "PENDING_RECEIPT"
			st.AnchorStatus = &downgraded
			st.StatusReason = st.StatusReason + "; anchor downgraded to PENDING_RECEIPT (missing tx/block)"
		}
		// Merkle off-chain check: merkle_root non-empty => merkle-enabled.
		st.OffChainMerkleOK = merkleRoot.String != ""
		// proofs_ok: true only if merkle_root present. Full per-event proof
		// verification is available via /evidence/batches/{id}/verify-integrity;
		// here we report the merkle-enabled flag honestly.
		st.ProofsOK = merkleRoot.String != ""
		// On-chain comparison requires a chain client (not held by cloud-api-go
		// read path). Report on_chain_checked=false honestly; do NOT upgrade.
		st.OnChainChecked = false
		st.OnChainRootMatch = false
	}
	return st, nil
}

// queryGovernance builds the Governance chain state.
func (s *Service) queryGovernance(ctx context.Context, db *sql.DB, entityID, entityType string) (GovernanceState, *PanoramaDiagnostic) {
	st := GovernanceState{chainCommonFields: chainCommonFields{Status: "NOT_CONFIGURED", StatusReason: "no governance data"}}
	switch entityType {
	case "vehicle":
		var status, risk sql.NullString
		err := db.QueryRowContext(ctx, `SELECT COALESCE(status,''), COALESCE(risk_level,'') FROM vehicles WHERE vehicle_id = ?`, entityID).Scan(&status, &risk)
		if err != nil && !isTableMissingError(err) && err != sql.ErrNoRows {
			return GovernanceState{chainCommonFields: chainCommonFields{Status: "UNKNOWN", StatusReason: err.Error()}},
				&PanoramaDiagnostic{Chain: "governance", Error: err.Error()}
		}
		st.IdentityStatus = status.String
		st.AuthorizationStatus = status.String
		st.Status = "OK"
		st.StatusReason = "vehicle governance loaded"
	case "gateway":
		var status, trustStatus sql.NullString
		err := db.QueryRowContext(ctx, `SELECT COALESCE(status,''), COALESCE(trust_status,'') FROM gateways WHERE gateway_id = ?`, entityID).Scan(&status, &trustStatus)
		if err != nil && !isTableMissingError(err) && err != sql.ErrNoRows {
			return GovernanceState{chainCommonFields: chainCommonFields{Status: "UNKNOWN", StatusReason: err.Error()}},
				&PanoramaDiagnostic{Chain: "governance", Error: err.Error()}
		}
		st.IdentityStatus = status.String
		st.TrustStatus = trustStatus.String
		st.AuthorizationStatus = status.String
		st.Status = "OK"
		st.StatusReason = fmt.Sprintf("gateway status=%s trust=%s", status.String, trustStatus.String)
		// binding_status from vehicle_gateway_bindings (pending_receipt_count).
		var pendingReceipt sql.NullInt64
		_ = db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM vehicle_gateway_bindings
			WHERE gateway_id = ? AND status = 'PENDING_RECEIPT'
		`, entityID).Scan(&pendingReceipt)
		st.PendingReceiptCount = int(pendingReceipt.Int64)
	default:
		st.Status = "NOT_APPLICABLE"
		st.StatusReason = fmt.Sprintf("governance chain not applicable for entity_type=%s", entityType)
	}
	return st, nil
}

// queryRecentEvents aggregates evidence_events + trust_events + operator_audit_logs.
func (s *Service) queryRecentEvents(ctx context.Context, db *sql.DB, entityID, entityType string) ([]PanoramaEvent, *PanoramaDiagnostic) {
	var out []PanoramaEvent

	if evEvents, d := s.queryEvidenceEventTimeline(ctx, db, entityID, entityType); d != nil {
		return out, d
	} else {
		out = append(out, evEvents...)
	}

	if teEvents, d := s.queryTrustEventTimeline(ctx, db, entityID); d != nil {
		return out, d
	} else {
		out = append(out, teEvents...)
	}

	if opEvents, d := s.queryOperatorAuditTimeline(ctx, db, entityID); d != nil {
		return out, d
	} else {
		out = append(out, opEvents...)
	}
	return out, nil
}

// queryEvidenceEventTimeline reads recent evidence_events for the entity.
func (s *Service) queryEvidenceEventTimeline(ctx context.Context, db *sql.DB, entityID, entityType string) ([]PanoramaEvent, *PanoramaDiagnostic) {
	if entityType != "vehicle" && entityType != "gateway" {
		return nil, nil
	}
	col := "vehicle_id"
	if entityType == "gateway" {
		col = "gateway_id"
	}
	rows, err := db.QueryContext(ctx, fmt.Sprintf(`
		SELECT evidence_id, COALESCE(event_type,''), COALESCE(anchor_status,''),
		       COALESCE(DATE_FORMAT(created_at, '%s'), '1970-01-01T00:00:00Z')
		FROM evidence_events WHERE %s = ?
		ORDER BY created_at DESC LIMIT 20
	`, "%Y-%m-%dT%TZ", col), entityID)
	if err != nil {
		if isTableMissingError(err) {
			return nil, nil
		}
		return nil, &PanoramaDiagnostic{Chain: "recent_events", Error: "evidence_events: " + err.Error()}
	}
	defer rows.Close()
	var out []PanoramaEvent
	for rows.Next() {
		var evID, evType, anchor, ts string
		if err := rows.Scan(&evID, &evType, &anchor, &ts); err == nil {
			evIDCopy := evID
			out = append(out, PanoramaEvent{
				ID: "evd-" + evID, Source: "evidence_event", Timestamp: ts,
				Action: evType, Actor: "system", Domain: "evidence",
				Status: anchor, EvidenceID: &evIDCopy,
			})
		}
	}
	return out, nil
}

// queryTrustEventTimeline reads recent trust_events for the entity.
func (s *Service) queryTrustEventTimeline(ctx context.Context, db *sql.DB, entityID string) ([]PanoramaEvent, *PanoramaDiagnostic) {
	// NOTE: DATE_FORMAT format string is a MySQL literal (not a prepared-statement
	// placeholder). Earlier the format string was passed as a 4th arg, which
	// caused "sql: expected 3 arguments, got 4" — the SQL has only 3 '?'
	// placeholders (subject_id / vehicle_id / gateway_id). Embed the format
	// string directly in the SQL text.
	rows, err := db.QueryContext(ctx, `
		SELECT trust_event_id, COALESCE(event_type,''), COALESCE(reason_code,''),
		       COALESCE(domain,''), COALESCE(DATE_FORMAT(created_at, '%Y-%m-%dT%TZ'), '1970-01-01T00:00:00Z')
		FROM trust_events
		WHERE subject_id = ? OR vehicle_id = ? OR gateway_id = ?
		ORDER BY created_at DESC LIMIT 20
	`, entityID, entityID, entityID)
	if err != nil {
		if isTableMissingError(err) {
			return nil, nil
		}
		return nil, &PanoramaDiagnostic{Chain: "recent_events", Error: "trust_events: " + err.Error()}
	}
	defer rows.Close()
	var out []PanoramaEvent
	for rows.Next() {
		var teID, evType, reason, domain, ts string
		if err := rows.Scan(&teID, &evType, &reason, &domain, &ts); err == nil {
			out = append(out, PanoramaEvent{
				ID: "te-" + teID, Source: "trust_event", Timestamp: ts,
				Action: evType, Actor: "trust_worker", Domain: domain,
				Status: reason,
			})
		}
	}
	return out, nil
}

// queryOperatorAuditTimeline reads recent operator_audit_logs for the entity.
func (s *Service) queryOperatorAuditTimeline(ctx context.Context, db *sql.DB, entityID string) ([]PanoramaEvent, *PanoramaDiagnostic) {
	// NOTE: DATE_FORMAT format string is a MySQL literal — see the matching
	// note in queryTrustEventTimeline. The SQL has only 1 '?' placeholder
	// (target_id); passing the format string as a 2nd arg caused
	// "sql: expected 1 arguments, got 2".
	rows, err := db.QueryContext(ctx, `
		SELECT id, COALESCE(action,''), COALESCE(status,''), COALESCE(actor_username,''),
		       COALESCE(DATE_FORMAT(created_at, '%Y-%m-%dT%TZ'), '1970-01-01T00:00:00Z')
		FROM operator_audit_logs
		WHERE target_id = ?
		ORDER BY created_at DESC LIMIT 20
	`, entityID)
	if err != nil {
		if isTableMissingError(err) {
			return nil, nil
		}
		return nil, &PanoramaDiagnostic{Chain: "recent_events", Error: "operator_audit: " + err.Error()}
	}
	defer rows.Close()
	var out []PanoramaEvent
	for rows.Next() {
		var id int64
		var action, status, actor, ts string
		if err := rows.Scan(&id, &action, &status, &actor, &ts); err == nil {
			out = append(out, PanoramaEvent{
				ID: fmt.Sprintf("opl-%d", id), Source: "operator_audit", Timestamp: ts,
				Action: action, Actor: actor, Domain: "governance", Status: status,
			})
		}
	}
	return out, nil
}

// computeSummary derives OverallStatus / RiskLevel / PendingEvidenceCount /
// HasAnchoredEvidence / LastActivityAt from the chain states.
func (s *Service) computeSummary(resp *EntityPanoramaResponse) {
	chains := []chainCommonFields{
		resp.Chains.OTA.chainCommonFields,
		resp.Chains.DigitalKey.chainCommonFields,
		resp.Chains.V2X.chainCommonFields,
		resp.Chains.Evidence.chainCommonFields,
		resp.Chains.Governance.chainCommonFields,
	}
	hasError, hasWarning, hasOK := false, false, false
	for _, c := range chains {
		switch c.Status {
		case "ERROR":
			hasError = true
		case "WARNING":
			hasWarning = true
		case "OK":
			hasOK = true
		}
	}
	switch {
	case hasError:
		resp.Summary.OverallStatus = "ERROR"
	case hasWarning:
		resp.Summary.OverallStatus = "WARNING"
	case hasOK:
		resp.Summary.OverallStatus = "OK"
	default:
		resp.Summary.OverallStatus = "UNKNOWN"
	}
	if resp.Diagnostics != nil {
		resp.Summary.OverallStatus = "PARTIAL"
	}

	resp.Summary.HasAnchoredEvidence = resp.Chains.Evidence.AnchorStatus != nil && *resp.Chains.Evidence.AnchorStatus == "ANCHORED"
	resp.Summary.PendingEvidenceCount = resp.Chains.Evidence.PendingEvents

	// Risk level derived from governance + evidence + v2x.
	risk := "LOW"
	if resp.Chains.Governance.IdentityStatus == "REVOKED" || resp.Chains.Governance.Revoked {
		risk = "HIGH"
	}
	if resp.Chains.Evidence.Status == "ERROR" {
		risk = "HIGH"
	}
	if resp.Chains.V2X.ReputationScore < 30 {
		risk = "HIGH"
	}
	if resp.Chains.Governance.RiskLevel() == "CRITICAL" {
		risk = "CRITICAL"
	}
	resp.Summary.RiskLevel = risk

	// LastActivityAt = max last_event_at across chains.
	var last *time.Time
	for _, c := range chains {
		if c.LastEventAt == nil {
			continue
		}
		t, err := time.Parse(time.RFC3339, *c.LastEventAt)
		if err != nil {
			continue
		}
		if last == nil || t.After(*last) {
			last = &t
		}
	}
	resp.Summary.LastActivityAt = last
}

// RiskLevel is a helper on GovernanceState.
func (g GovernanceState) RiskLevel() string {
	switch g.IdentityStatus {
	case "BANNED", "REVOKED", "QUARANTINED":
		return "CRITICAL"
	}
	return "LOW"
}

// isTableMissingError returns true when err indicates a missing table
// (MySQL error 1146) so the aggregator can downgrade to NOT_CONFIGURED
// instead of failing the whole response.
func isTableMissingError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "doesn't exist") || strings.Contains(msg, "no such table")
}
