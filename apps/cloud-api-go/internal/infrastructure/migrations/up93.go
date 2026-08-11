package migrations

import (
	"database/sql"
	"fmt"
)

// up93 — RM2-10 Bounded Cross-Domain Propagation rules model
// (RM2_P2_SEQUENCING_FULL_CLOSURE §7 default matrix, decision L;
// tasks/active/RM2-10-PROPAGATION.md; 开发授权=YES).
//
// risk_propagation_rules is the AUTHORITATIVE propagation matrix. Each row
// maps an upstream governance event (a source domain + event type) to a
// bounded target domain effect. It encodes the user-locked bounded matrix:
//
//	Gateway CONTROL_FORK     -> OTA FREEZE / DK FREEZE / V2X FREEZE
//	DK     DEVICE_COMPROMISE -> DK FREEZE                                    (only DK: unrelated OTA/V2X unaffected)
//	V2X    V2X_MALICIOUS     -> V2X LOWER_TRUST                              (only V2X: Supplier OTA / DK owner unaffected)
//
// This is EXPLICITLY BOUNDED risk propagation, NOT a universal reputation
// score (RM2-D2 §74/76, RTM R701). No single-domain low reputation may ever
// degrade an unrelated domain because no rule row targets unrelated domains.
//
// The Propagation Engine (apps/cloud-workers-go/internal/propagation) only
// READS these rules to GENERATE a TransitionRequirement; it never directly
// UPDATEs authoritative domain state (RTM R702 / RM2-D2 §75). The actual
// FREEZE / LOWER_TRUST is applied by the existing 06B transition executor.
//
// Governance: migration number 93 claimed within the RM2 reserved namespace
// 90..99 (RM2_MIGRATION_LINE_DECISION "RM2 reserved namespace EXTENDED
// 2026-08-10"; 90=RM2-08A, 91=RM2-08H, 92=RM2-09). Verified unclaimed via
// grep "Version: 93" / "up93" before use (next-free <= 93 per task card).
func up93(db *sql.DB) error {
	// IF NOT EXISTS keeps idempotent re-runs a no-op.
	ddl := `CREATE TABLE IF NOT EXISTS risk_propagation_rules (
		rule_id           VARCHAR(64)  NOT NULL PRIMARY KEY,
		source_domain     VARCHAR(32)  NOT NULL,
		source_event_type VARCHAR(32)  NOT NULL,
		target_domain     VARCHAR(32)  NOT NULL,
		target_effect     VARCHAR(16)  NOT NULL,
		scope_selector    VARCHAR(128) NOT NULL,
		created_at        DATETIME     NOT NULL DEFAULT NOW(),
		UNIQUE KEY uq_propagation_rule (source_domain, source_event_type, target_domain, target_effect, scope_selector),
		KEY idx_propagation_source (source_domain, source_event_type),
		KEY idx_propagation_target (target_domain, target_effect),
		CONSTRAINT chk_propagation_effect CHECK (target_effect IN ('FREEZE','LOWER_TRUST','NONE'))
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`

	if _, err := db.Exec(ddl); err != nil {
		return fmt.Errorf("up93: create risk_propagation_rules: %w", err)
	}

	// Seed the user-locked default propagation matrix (RTM R703 / §7). Rows are
	// identified by the deterministic UNIQUE key so re-running is a no-op.
	seeds := []struct{ ruleID, src, evt, tgt, eff, scope string }{
		{"prop-gw-fork-ota", "GATEWAY", "CONTROL_FORK", "OTA", "FREEZE", "*"},
		{"prop-gw-fork-dk", "GATEWAY", "CONTROL_FORK", "DK", "FREEZE", "*"},
		{"prop-gw-fork-v2x", "GATEWAY", "CONTROL_FORK", "V2X", "FREEZE", "*"},
		{"prop-dk-comp-dk", "DK", "DEVICE_COMPROMISE", "DK", "FREEZE", "*"},
		{"prop-v2x-mal-v2x", "V2X", "V2X_MALICIOUS", "V2X", "LOWER_TRUST", "*"},
	}
	for _, s := range seeds {
		if _, err := db.Exec(`INSERT IGNORE INTO risk_propagation_rules
			(rule_id, source_domain, source_event_type, target_domain, target_effect, scope_selector)
			VALUES (?, ?, ?, ?, ?, ?)`,
			s.ruleID, s.src, s.evt, s.tgt, s.eff, s.scope); err != nil {
			return fmt.Errorf("up93: seed rule %s: %w", s.ruleID, err)
		}
	}

	return nil
}
