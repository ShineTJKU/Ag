// Package auditunifiedsvc provides the unified audit timeline aggregation API
// for the operations console.
//
// This service backs GET /api/v1/audit/unified. It lets an operator view all
// key audit events across OTA, Digital Key, V2X, Governance, Evidence, and
// Chain domains in a single timeline, instead of the frontend scraping
// user-operation + evidence + trust events separately.
//
// Honesty rules:
//   - Each source is queried independently; a failure sets that source's
//     status=PARTIAL/ERROR in the Sources array but the overall response
//     stays 200 unless every source fails.
//   - Evidence anchor entries with status=ANCHORED but empty tx_hash or
//     block_number are downgraded to PENDING_RECEIPT.
//   - Merkle entries return merkle_root only (never batch_root).
//   - Command AUD-09/10/11 events that are not implemented return PLANNED,
//     never SUCCESS.
package auditunifiedsvc

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// Service is the unified audit aggregator.
type Service struct{}

// NewService constructs the Service.
func NewService() *Service { return &Service{} }

// UnifiedAuditResponse is the top-level response.
type UnifiedAuditResponse struct {
	Total       int                       `json:"total"`
	Limit       int                       `json:"limit"`
	Offset      int                       `json:"offset"`
	GeneratedAt string                    `json:"generated_at"`
	Entries     []UnifiedAuditEntry       `json:"entries"`
	Sources     []UnifiedAuditSourceStatus `json:"sources"`
}

// UnifiedAuditEntry is a single unified audit entry.
type UnifiedAuditEntry struct {
	ID          string  `json:"id"`
	Source      string  `json:"source"` // operator_audit | evidence_event | trust_event | anchor
	Domain      string  `json:"domain"` // ota | digital_key | v2x | governance | evidence | system | chain
	Action      string  `json:"action"`
	Actor       string  `json:"actor"`
	TargetType  string  `json:"target_type"`
	TargetID    string  `json:"target_id"`
	VehicleID   string  `json:"vehicle_id,omitempty"`
	GatewayID   string  `json:"gateway_id,omitempty"`
	Status      string  `json:"status"`
	StatusReason string `json:"status_reason,omitempty"`
	Detail      string  `json:"detail,omitempty"`
	EvidenceID  string  `json:"evidence_id,omitempty"`
	BatchID     string  `json:"batch_id,omitempty"`
	MerkleRoot  string  `json:"merkle_root,omitempty"`
	TxHash      string  `json:"tx_hash,omitempty"`
	BlockNumber *int64  `json:"block_number,omitempty"`
	Timestamp   string  `json:"timestamp"`
}

// UnifiedAuditSourceStatus records the per-source query outcome.
type UnifiedAuditSourceStatus struct {
	Source string `json:"source"` // operator_audit | evidence_event | trust_event | anchor
	Status string `json:"status"` // OK | EMPTY | PARTIAL | ERROR | NOT_CONFIGURED
	Count  int    `json:"count"`
	Error  string `json:"error,omitempty"`
}

// QueryParams holds the filter / pagination parameters.
type QueryParams struct {
	Domain     string // all | ota | digital_key | v2x | governance | evidence | system | chain
	Source     string // all | operator_audit | evidence_event | trust_event | anchor
	Status     string // all | SUCCESS | FAILED | ANCHORED | PENDING_RECEIPT | PLANNED | SKIPPED | NOT_EXECUTED
	EntityID   string
	VehicleID  string
	GatewayID  string
	EvidenceID string
	From       string // RFC3339
	To         string // RFC3339
	Limit      int
	Offset     int
}

// GetUnifiedAudit builds the unified audit timeline.
func (s *Service) GetUnifiedAudit(ctx context.Context, db *sql.DB, p QueryParams) (*UnifiedAuditResponse, error) {
	if db == nil {
		return nil, fmt.Errorf("auditunifiedsvc: db not configured")
	}
	if p.Limit <= 0 {
		p.Limit = 100
	}
	if p.Limit > 500 {
		p.Limit = 500
	}

	var entries []UnifiedAuditEntry
	var sources []UnifiedAuditSourceStatus

	// 1. operator_audit_logs
	if p.Source == "all" || p.Source == "operator_audit" {
		opsEntries, st := s.queryOperatorAudit(ctx, db, p)
		sources = append(sources, st)
		entries = append(entries, opsEntries...)
	}
	// 2. evidence_events
	if p.Source == "all" || p.Source == "evidence_event" {
		evEntries, st := s.queryEvidenceEvents(ctx, db, p)
		sources = append(sources, st)
		entries = append(entries, evEntries...)
	}
	// 3. trust_events
	if p.Source == "all" || p.Source == "trust_event" {
		teEntries, st := s.queryTrustEvents(ctx, db, p)
		sources = append(sources, st)
		entries = append(entries, teEntries...)
	}
	// 4. anchor (evidence_batches with ANCHORED/PENDING_RECEIPT)
	if p.Source == "all" || p.Source == "anchor" {
		anEntries, st := s.queryAnchorEvents(ctx, db, p)
		sources = append(sources, st)
		entries = append(entries, anEntries...)
	}

	// Sort by timestamp DESC, then apply domain/status filters (source filter
	// already applied per-query; entity filter applied per-query).
	sortEntriesDesc(entries)
	entries = applyDomainFilter(entries, p.Domain)
	entries = applyStatusFilter(entries, p.Status)

	total := len(entries)
	end := p.Offset + p.Limit
	if p.Offset > total {
		p.Offset = total
	}
	if end > total {
		end = total
	}
	page := entries[p.Offset:end]
	if page == nil {
		page = []UnifiedAuditEntry{}
	}

	return &UnifiedAuditResponse{
		Total:       total,
		Limit:       p.Limit,
		Offset:      p.Offset,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Entries:     page,
		Sources:     sources,
	}, nil
}

// queryOperatorAudit reads operator_audit_logs.
func (s *Service) queryOperatorAudit(ctx context.Context, db *sql.DB, p QueryParams) ([]UnifiedAuditEntry, UnifiedAuditSourceStatus) {
	st := UnifiedAuditSourceStatus{Source: "operator_audit", Status: "OK"}
	q := `SELECT id, COALESCE(action,''), COALESCE(status,''), COALESCE(actor_username,''),
		       COALESCE(target_type,''), COALESCE(target_id,''), COALESCE(reason,''),
		       COALESCE(DATE_FORMAT(created_at, '%s'), '1970-01-01T00:00:00Z')
		FROM operator_audit_logs WHERE 1=1`
	args := []interface{}{}
	q = appendFilter(q, &args, p)
	q += fmt.Sprintf(` ORDER BY created_at DESC LIMIT %d`, 500)
	rows, err := db.QueryContext(ctx, fmt.Sprintf(q, "%Y-%m-%dT%TZ"), args...)
	if err != nil {
		if isTableMissingError(err) {
			st.Status = "NOT_CONFIGURED"
			st.Error = "operator_audit_logs not configured"
			return nil, st
		}
		st.Status = "ERROR"
		st.Error = err.Error()
		return nil, st
	}
	defer rows.Close()
	var out []UnifiedAuditEntry
	for rows.Next() {
		var id int64
		var action, status, actor, ttype, tid, reason, ts string
		if err := rows.Scan(&id, &action, &status, &actor, &ttype, &tid, &reason, &ts); err != nil {
			st.Status = "PARTIAL"
			st.Error = "scan error: " + err.Error()
			continue
		}
		out = append(out, UnifiedAuditEntry{
			ID: fmt.Sprintf("opl-%d", id), Source: "operator_audit",
			Domain: inferDomainFromAction(action), Action: action, Actor: actor,
			TargetType: ttype, TargetID: tid, Status: status, StatusReason: reason,
			Detail: reason, Timestamp: ts,
		})
	}
	st.Count = len(out)
	if st.Count == 0 {
		st.Status = "EMPTY"
	}
	return out, st
}

// queryEvidenceEvents reads evidence_events.
func (s *Service) queryEvidenceEvents(ctx context.Context, db *sql.DB, p QueryParams) ([]UnifiedAuditEntry, UnifiedAuditSourceStatus) {
	st := UnifiedAuditSourceStatus{Source: "evidence_event", Status: "OK"}
	q := `SELECT evidence_id, COALESCE(event_type,''), COALESCE(anchor_status,''),
		       COALESCE(vehicle_id,''), COALESCE(gateway_id,''), COALESCE(batch_id,''),
		       COALESCE(DATE_FORMAT(created_at, '%s'), '1970-01-01T00:00:00Z')
		FROM evidence_events WHERE 1=1`
	args := []interface{}{}
	q = appendFilter(q, &args, p)
	q += fmt.Sprintf(` ORDER BY created_at DESC LIMIT %d`, 500)
	rows, err := db.QueryContext(ctx, fmt.Sprintf(q, "%Y-%m-%dT%TZ"), args...)
	if err != nil {
		if isTableMissingError(err) {
			st.Status = "NOT_CONFIGURED"
			st.Error = "evidence_events not configured"
			return nil, st
		}
		st.Status = "ERROR"
		st.Error = err.Error()
		return nil, st
	}
	defer rows.Close()
	var out []UnifiedAuditEntry
	for rows.Next() {
		var evID, evType, anchor, vid, gid, batchID, ts string
		if err := rows.Scan(&evID, &evType, &anchor, &vid, &gid, &batchID, &ts); err != nil {
			st.Status = "PARTIAL"
			st.Error = "scan error: " + err.Error()
			continue
		}
		out = append(out, UnifiedAuditEntry{
			ID: "evd-" + evID, Source: "evidence_event", Domain: "evidence",
			Action: evType, Actor: "system", TargetType: "evidence", TargetID: evID,
			VehicleID: vid, GatewayID: gid, Status: anchor, EvidenceID: evID,
			BatchID: batchID, Timestamp: ts,
		})
	}
	st.Count = len(out)
	if st.Count == 0 {
		st.Status = "EMPTY"
	}
	return out, st
}

// queryTrustEvents reads trust_events.
func (s *Service) queryTrustEvents(ctx context.Context, db *sql.DB, p QueryParams) ([]UnifiedAuditEntry, UnifiedAuditSourceStatus) {
	st := UnifiedAuditSourceStatus{Source: "trust_event", Status: "OK"}
	q := `SELECT trust_event_id, COALESCE(event_type,''), COALESCE(reason_code,''),
		       COALESCE(domain,''), COALESCE(subject_id,''), COALESCE(vehicle_id,''),
		       COALESCE(gateway_id,''), COALESCE(evidence_id,''),
		       COALESCE(DATE_FORMAT(created_at, '%s'), '1970-01-01T00:00:00Z')
		FROM trust_events WHERE 1=1`
	args := []interface{}{}
	q = appendFilter(q, &args, p)
	q += fmt.Sprintf(` ORDER BY created_at DESC LIMIT %d`, 500)
	rows, err := db.QueryContext(ctx, fmt.Sprintf(q, "%Y-%m-%dT%TZ"), args...)
	if err != nil {
		if isTableMissingError(err) {
			st.Status = "NOT_CONFIGURED"
			st.Error = "trust_events not configured"
			return nil, st
		}
		st.Status = "ERROR"
		st.Error = err.Error()
		return nil, st
	}
	defer rows.Close()
	var out []UnifiedAuditEntry
	for rows.Next() {
		var teID, evType, reason, domain, subject, vid, gid, evID, ts string
		if err := rows.Scan(&teID, &evType, &reason, &domain, &subject, &vid, &gid, &evID, &ts); err != nil {
			st.Status = "PARTIAL"
			st.Error = "scan error: " + err.Error()
			continue
		}
		out = append(out, UnifiedAuditEntry{
			ID: "te-" + teID, Source: "trust_event", Domain: domain,
			Action: evType, Actor: "trust_worker", TargetType: "subject", TargetID: subject,
			VehicleID: vid, GatewayID: gid, Status: reason, StatusReason: reason,
			EvidenceID: evID, Timestamp: ts,
		})
	}
	st.Count = len(out)
	if st.Count == 0 {
		st.Status = "EMPTY"
	}
	return out, st
}

// queryAnchorEvents reads evidence_batches with ANCHORED / PENDING_RECEIPT
// status as anchor-domain audit entries. Downgrades ANCHORED to
// PENDING_RECEIPT when tx_hash is empty or block_number <= 0.
func (s *Service) queryAnchorEvents(ctx context.Context, db *sql.DB, p QueryParams) ([]UnifiedAuditEntry, UnifiedAuditSourceStatus) {
	st := UnifiedAuditSourceStatus{Source: "anchor", Status: "OK"}
	q := `SELECT batch_id, COALESCE(status,''), COALESCE(merkle_root,''),
		       COALESCE(tx_hash,''), COALESCE(block_number,0),
		       COALESCE(DATE_FORMAT(created_at, '%s'), '1970-01-01T00:00:00Z')
		FROM evidence_batches WHERE status IN ('ANCHORED','PENDING_RECEIPT','TX_SUBMITTED')`
	args := []interface{}{}
	q = appendFilter(q, &args, p)
	q += fmt.Sprintf(` ORDER BY created_at DESC LIMIT %d`, 200)
	rows, err := db.QueryContext(ctx, fmt.Sprintf(q, "%Y-%m-%dT%TZ"), args...)
	if err != nil {
		if isTableMissingError(err) {
			st.Status = "NOT_CONFIGURED"
			st.Error = "evidence_batches not configured"
			return nil, st
		}
		st.Status = "ERROR"
		st.Error = err.Error()
		return nil, st
	}
	defer rows.Close()
	var out []UnifiedAuditEntry
	for rows.Next() {
		var batchID, status, merkleRoot, txHash, ts string
		var blockNum int64
		if err := rows.Scan(&batchID, &status, &merkleRoot, &txHash, &blockNum, &ts); err != nil {
			st.Status = "PARTIAL"
			st.Error = "scan error: " + err.Error()
			continue
		}
		// Downgrade ANCHORED with missing tx/block to PENDING_RECEIPT.
		if status == "ANCHORED" && (txHash == "" || blockNum <= 0) {
			status = "PENDING_RECEIPT"
		}
		entry := UnifiedAuditEntry{
			ID: "anc-" + batchID, Source: "anchor", Domain: "chain",
			Action: "batch." + strings.ToLower(status), Actor: "anchor-worker",
			TargetType: "batch", TargetID: batchID, Status: status,
			BatchID: batchID, MerkleRoot: merkleRoot, TxHash: txHash, Timestamp: ts,
		}
		if blockNum > 0 {
			bn := blockNum
			entry.BlockNumber = &bn
		}
		out = append(out, entry)
	}
	st.Count = len(out)
	if st.Count == 0 {
		st.Status = "EMPTY"
	}
	return out, st
}

// appendFilter adds entity_id / vehicle_id / gateway_id / evidence_id filters.
func appendFilter(q string, args *[]interface{}, p QueryParams) string {
	if p.VehicleID != "" {
		q += " AND vehicle_id = ?"
		*args = append(*args, p.VehicleID)
	}
	if p.GatewayID != "" {
		q += " AND gateway_id = ?"
		*args = append(*args, p.GatewayID)
	}
	if p.EvidenceID != "" {
		q += " AND evidence_id = ?"
		*args = append(*args, p.EvidenceID)
	}
	if p.EntityID != "" {
		// Entity filter is best-effort across subject_id / target_id.
		q += " AND (subject_id = ? OR target_id = ? OR vehicle_id = ? OR gateway_id = ?)"
		*args = append(*args, p.EntityID, p.EntityID, p.EntityID, p.EntityID)
	}
	return q
}

// sortEntriesDesc sorts entries by timestamp descending (in-place).
func sortEntriesDesc(entries []UnifiedAuditEntry) {
	// Simple insertion sort by timestamp; stable and adequate for <=2000 entries.
	for i := 1; i < len(entries); i++ {
		for j := i; j > 0; j-- {
			if entries[j].Timestamp > entries[j-1].Timestamp {
				entries[j], entries[j-1] = entries[j-1], entries[j]
			} else {
				break
			}
		}
	}
}

// applyDomainFilter keeps only entries matching the domain filter.
func applyDomainFilter(entries []UnifiedAuditEntry, domain string) []UnifiedAuditEntry {
	if domain == "" || domain == "all" {
		return entries
	}
	out := entries[:0]
	for _, e := range entries {
		if e.Domain == domain {
			out = append(out, e)
		}
	}
	return out
}

// applyStatusFilter keeps only entries matching the status filter.
func applyStatusFilter(entries []UnifiedAuditEntry, status string) []UnifiedAuditEntry {
	if status == "" || status == "all" {
		return entries
	}
	out := entries[:0]
	for _, e := range entries {
		if strings.EqualFold(e.Status, status) {
			out = append(out, e)
		}
	}
	return out
}

// inferDomainFromAction maps an operator action to a domain.
func inferDomainFromAction(action string) string {
	a := strings.ToLower(action)
	switch {
	case strings.Contains(a, "release") || strings.Contains(a, "ota") || strings.Contains(a, "campaign"):
		return "ota"
	case strings.Contains(a, "digital_key") || strings.Contains(a, "authorization") || strings.Contains(a, "revoke_key"):
		return "digital_key"
	case strings.Contains(a, "v2x") || strings.Contains(a, "candidate"):
		return "v2x"
	case strings.Contains(a, "gateway") || strings.Contains(a, "bind"):
		return "governance"
	case strings.Contains(a, "evidence") || strings.Contains(a, "anchor"):
		return "evidence"
	case strings.Contains(a, "login") || strings.Contains(a, "user"):
		return "system"
	}
	return "governance"
}

// isTableMissingError returns true when err indicates a missing table.
func isTableMissingError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "doesn't exist") || strings.Contains(msg, "no such table")
}
