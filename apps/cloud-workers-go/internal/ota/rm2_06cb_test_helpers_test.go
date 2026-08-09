package ota

import (
	"database/sql"
	"testing"
	"time"
)

const oneYearSeconds = 365 * 24 * 3600

// clearTwinTableFor removes the RM2 twin-table rows for the deterministic test
// subject (gateway/domain/capability) so a run starts from a clean N.
func clearTwinTableFor(t *testing.T, db *sql.DB, subject, domain, capType string) {
	t.Helper()
	if _, err := db.Exec(`DELETE FROM capability_epoch_records WHERE subject_id = ? AND domain = ? AND capability_type = ?`, subject, domain, capType); err != nil {
		t.Fatalf("clear capability_epoch_records: %v", err)
	}
	if _, err := db.Exec(`DELETE FROM capability_heads WHERE subject_id = ? AND domain = ? AND capability_type = ?`, subject, domain, capType); err != nil {
		t.Fatalf("clear capability_heads: %v", err)
	}
}

// seedTwinHeadActive inserts an ACTIVE epoch-1 record + head for the subject
// (gateway) so the settlement CAS advances N(=1) -> N+1(=2) SUSPENDED.
func seedTwinHeadActive(t *testing.T, db *sql.DB, subject, domain, capType string, policyVersion int64) {
	t.Helper()
	now := time.Now().Unix()
	if _, err := db.Exec(`INSERT INTO capability_epoch_records
		(record_id, subject_id, domain, capability_type, epoch, status, scope_json, valid_from, valid_until, source_settlement_id, policy_version, created_at, updated_at)
		VALUES (?, ?, ?, ?, 1, 'ACTIVE', NULL, ?, ?, NULL, ?, NOW(), NOW())`,
		"cap-rec-"+subject, subject, domain, capType, now, now+oneYearSeconds, policyVersion); err != nil {
		t.Fatalf("seed ACTIVE record: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO capability_heads
		(subject_id, domain, capability_type, current_epoch, current_status, current_record_id, updated_at)
		VALUES (?, ?, ?, 1, 'ACTIVE', ?, NOW())`,
		subject, domain, capType, "cap-rec-"+subject); err != nil {
		t.Fatalf("seed ACTIVE head: %v", err)
	}
}
