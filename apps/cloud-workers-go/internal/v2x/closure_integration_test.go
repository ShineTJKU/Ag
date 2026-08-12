//go:build integration

// closure_integration_test.go — RM2-12C CASE-10: the REAL production caller.
// processEvent → evaluateTrustInTx → AuthenticityGateChain → persisted
// event_state + trust factor (real MySQL 33308).
package v2x

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"testing"
)

// TestClosure_CASE10_ProductionChainPersists verifies the wired production
// path: an event carrying location metadata flows through evaluateTrustInTx
// into the authenticity chain and the gate outcome is persisted.
func TestClosure_CASE10_ProductionChainPersists(t *testing.T) {
	if os.Getenv("AEGIS_TEST_MYSQL_DSN") == "" {
		t.Skip("AEGIS_TEST_MYSQL_DSN not set; requires real MySQL")
	}
	db := openTestDB(t)
	ensureV2XSchema(t, db)
	ensureClosureTables(t, db)

	// Clean test entity.
	if _, err := db.Exec(`DELETE FROM v2x_events WHERE source_id = 'SRC-CASE10'`);
		err != nil {
		t.Fatalf("clean events: %v", err)
	}
	if _, err := db.Exec(`DELETE FROM v2x_trust_factors WHERE entity_id LIKE 'EV-CASE10%'`); err != nil {
		t.Fatalf("clean factors: %v", err)
	}

	// Worker with the REAL production chain. RootResolver is real but the
	// test pseudonym has no binding ⇒ the UNRESOLVED auxiliary path is the
	// deterministic outcome (root resolution itself is covered by the 12B
	// suite — this test proves the production CALLER path). The witness
	// repository is the production SQL implementation (RM1-C3).
	ch, err := NewAuthenticityGateChain(db, NewRootResolver(db), NewSyntheticProvider("prod-test"), NewWitnessRepository(db))
	if err != nil {
		t.Fatalf("chain: %v", err)
	}
	w := newTestWorker(t, db, "worker-case10")
	w.SetAuthenticityGateChain(ch)

	// Event with location metadata in the payload envelope.
	payload := map[string]interface{}{
		"metadata": map[string]interface{}{
			"loc_lat":      30.52,
			"loc_lon":      114.41,
			"loc_speed":    15.0,
			"loc_heading":  90.0,
			"pseudonym_id": "P-CASE10",
		},
	}
	pb, _ := json.Marshal(payload)
	if _, err := db.Exec(`
INSERT INTO v2x_events (event_id, source_id, event_type, vehicle_id, gateway_id, payload, status, created_at, updated_at)
VALUES ('EV-CASE10-1', 'SRC-CASE10', 'speed_violation', 'V-CASE10', 'G-CASE10', ?, 'CLAIMING', NOW(), NOW())`, string(pb)); err != nil {
		t.Fatalf("insert event: %v", err)
	}

	if err := w.processEvent(context.Background(), "EV-CASE10-1"); err != nil {
		t.Fatalf("processEvent: %v", err)
	}

	// 1) event_state was persisted (gate ran and produced an outcome).
	var state string
	if err := db.QueryRow(`SELECT event_state FROM v2x_events WHERE event_id = 'EV-CASE10-1'`).Scan(&state); err != nil {
		t.Fatalf("read event_state: %v", err)
	}
	if state != string(EventTentative) && state != string(EventDisputed) && state != string(EventCorroborated) {
		t.Fatalf("CASE-10: expected a 12C event_state persisted, got %q", state)
	}
	t.Logf("CASE-10: event_state = %s (gate ran in production path)", state)

	// 2) trust factor row was written inside the same tx.
	var cnt int
	if err := db.QueryRow(`SELECT COUNT(*) FROM v2x_trust_factors WHERE entity_id = 'EV-CASE10-1' AND factor_type = 'LOCATION_INTEGRITY'`).Scan(&cnt); err != nil {
		t.Fatalf("count factor: %v", err)
	}
	if cnt == 0 {
		t.Fatal("CASE-10: LOCATION_INTEGRITY trust factor must be persisted by the production path")
	}
}

// ensureClosureTables adds the 12C columns/tables needed by the production
// chain when the base test schema does not include them.
func ensureClosureTables(t *testing.T, db *sql.DB) {
	t.Helper()
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS v2x_trust_factors (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			entity_id VARCHAR(128) NOT NULL,
			factor_type VARCHAR(40) NOT NULL,
			factor_value VARCHAR(64) NOT NULL,
			factor_score DOUBLE NULL,
			computed_at DATETIME NOT NULL DEFAULT NOW(),
			evidence_ref VARCHAR(128) NULL,
			UNIQUE KEY uq_entity_factor (entity_id, factor_type, computed_at),
			INDEX idx_factor_type (factor_type)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_physical_roots (
			root_id VARCHAR(128) NOT NULL PRIMARY KEY,
			vehicle_anchor_ref VARCHAR(128) NOT NULL,
			root_status VARCHAR(24) NOT NULL,
			binding_version INT NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT NOW()
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_root_bindings (
			binding_id VARCHAR(128) NOT NULL PRIMARY KEY,
			root_id VARCHAR(128) NOT NULL,
			gateway_id VARCHAR(128) NOT NULL,
			binding_epoch INT NOT NULL DEFAULT 1,
			binding_evidence_type VARCHAR(24) NOT NULL,
			bound_at DATETIME NOT NULL DEFAULT NOW()
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("closure schema %q: %v", s, err)
		}
	}
	// v2x_events.event_state (idempotent add).
	var cnt int
	_ = db.QueryRow(`SELECT COUNT(*) FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'v2x_events' AND COLUMN_NAME = 'event_state'`).Scan(&cnt)
	if cnt == 0 {
		if _, err := db.Exec(`ALTER TABLE v2x_events ADD COLUMN event_state VARCHAR(24) NOT NULL DEFAULT 'UNVERIFIED'`); err != nil {
			t.Fatalf("add event_state: %v", err)
		}
	}
}
