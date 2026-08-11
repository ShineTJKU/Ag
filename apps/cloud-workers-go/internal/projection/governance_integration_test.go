//go:build integration

// RM2-11 governance read-model real-DB integration test. Against the shared
// isolated test MySQL (aegisdrive-rm2-mysql), it:
//
//  1. creates the governance_subject_projection materialisation table (if
//     absent) via the same DDL as migration up94;
//  2. seeds canonical authoritative rows (control_states / eligibility_profiles
//     / capability_heads / operations / authorizations / settlements);
//  3. proves GovernanceMaterializer.MaterializeAll folds them into the
//     subject-centric read-model with the exact projected statuses;
//  4. proves the operation timeline (governance_subject_operations) is rebuilt
//     from the canonical operations ledger;
//  5. proves re-materialisation is idempotent/deterministic.
//
// REQUIRES: real MySQL reachable via AEGIS_TEST_MYSQL_DSN.
package projection

import (
	"context"
	"database/sql"
	"testing"
)

func TestGovernanceMaterializerRealDB(t *testing.T) {
	dsn := projTestDSN(t)
	db := openProjDB(t, dsn)
	ctx := context.Background()

	// 1. Ensure the read-model tables exist (mirror of up94 DDL; the canonical
	// DDL is owned by cloud-api-go migration up94, verified by TestUp94RealDB).
	ensureGovernanceProjectionSchema(t, db)

	// 2. Clean the authority/projection tables for a deterministic run.
	for _, tbl := range []string{
		"governance_subject_projection", "governance_subject_operations",
		"control_states", "eligibility_profiles", "capability_heads",
		"operations", "authorization_decisions", "settlement_record",
	} {
		if _, err := db.Exec("DELETE FROM " + tbl); err != nil {
			t.Fatalf("clean %s: %v", tbl, err)
		}
	}

	// Seed canonical authoritative state for subject 'veh-rm2-11'.
	mustExec(t, db, `
		INSERT INTO control_states (subject_id, aid, sequence_number, latest_event_digest,
			previous_event_digest, current_key_digest, next_key_commitment, witness_state_digest, status, verified_at)
		VALUES ('veh-rm2-11', 'AIDX', 7, 'dig', '', 'key', '', '', 'ROTATING', NOW())`)
	mustExec(t, db, `
		INSERT INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status,
			valid_from, profile_digest, source_evidence_root, policy_version, version, previous_digest, created_at, updated_at)
		VALUES ('elig-1', 'veh-rm2-11', 'VEHICLE', 'ota', 'ACTIVE',
			NOW(), 'd1', '', 1, 1, '', NOW(), NOW())`)
	mustExec(t, db, `
		INSERT INTO capability_heads (subject_id, domain, capability_type, current_epoch, current_status, current_record_id)
		VALUES ('veh-rm2-11', 'ota', 'OTA_UPGRADE', 3, 'ACTIVE', 'rec-ota'),
		       ('veh-rm2-11', 'digitalkey', 'DK_USE', 1, 'ACTIVE', 'rec-dk'),
		       ('veh-rm2-11', 'v2x', 'V2X_SEND', 2, 'ACTIVE', 'rec-v2x')`)
	mustExec(t, db, `
		INSERT INTO operations (operation_id, business_type, subject_id, status, created_at)
		VALUES ('op-rm2-11', 'OTA', 'veh-rm2-11', 'COMPLETED', NOW())`)
	mustExec(t, db, `
		INSERT INTO authorization_decisions (decision_id, operation_id, action_type, decision)
		VALUES ('authz-rm2-11', 'op-rm2-11', 'ota_upgrade', 'ALLOW')`)
	mustExec(t, db, `
		INSERT INTO settlement_record (settlement_id, settlement_type, operation_id, state, result, created_at)
		VALUES ('settle-rm2-11', 'ota', 'op-rm2-11', 'PENDING_ANCHOR', '', 1750000000)`)
	// settlement_record.subject_id threaded by up78
	mustExec(t, db, `UPDATE settlement_record SET subject_id = 'veh-rm2-11' WHERE settlement_id = 'settle-rm2-11'`)

	// 3. Materialise.
	gov := NewGovernanceMaterializer(db)
	n, err := gov.MaterializeAll(ctx)
	if err != nil {
		t.Fatalf("MaterializeAll: %v", err)
	}
	if n < 1 {
		t.Fatalf("expected >=1 subject materialised, got %d", n)
	}

	// 4. Assert projected subject-centric state.
	var (
		controlStatus, eligStatus, capStatus, trustTier, riskLevel, settleState string
		capOTA, capDK, capV2X                                                   int64
		settleID                                                                string
	)
	err = db.QueryRow(`
		SELECT control_status, eligibility_status, capability_status, trust_tier, risk_level,
		       latest_settlement_id, settlement_state, capability_ota_epoch, capability_dk_epoch, capability_v2x_epoch
		FROM governance_subject_projection WHERE subject_id = 'veh-rm2-11'`).
		Scan(&controlStatus, &eligStatus, &capStatus, &trustTier, &riskLevel, &settleID, &settleState,
			&capOTA, &capDK, &capV2X)
	if err != nil {
		t.Fatalf("scan governance_subject_projection: %v", err)
	}
	if controlStatus != "ROTATING" {
		t.Errorf("control_status = %q, want ROTATING", controlStatus)
	}
	if eligStatus != "ACTIVE" {
		t.Errorf("eligibility_status = %q, want ACTIVE", eligStatus)
	}
	if capOTA != 3 || capDK != 1 || capV2X != 2 {
		t.Errorf("capability epochs = (%d,%d,%d), want (3,1,2)", capOTA, capDK, capV2X)
	}
	if settleID != "settle-rm2-11" || settleState != "PENDING_ANCHOR" {
		t.Errorf("settlement = (%s,%s), want (settle-rm2-11, PENDING_ANCHOR) [honest no-anchor]", settleID, settleState)
	}
	// D2 anchor hard rule (up79): a SETTLED_* row without a genuinely anchored
	// evidence batch is refused at the storage layer - honest fail-closed.
	if _, err := db.Exec(`INSERT INTO settlement_record (settlement_id, settlement_type, operation_id, state, result, created_at) VALUES ('settle-bad', 'ota', 'op-rm2-11', 'SETTLED_TRUSTED', 'COMMIT', 1750000001)`); err == nil {
		t.Fatalf("D2 anchor hard rule must refuse SETTLED without an anchored evidence batch")
	}
	// trust/risk are UNASSESSED/PENDING here because no trust profile/risk snapshot
	// row exists — honest PENDING, never fabricated.
	if trustTier != "UNASSESSED" {
		t.Errorf("trust_tier = %q, want UNASSESSED (no trust profile row)", trustTier)
	}
	if riskLevel != "PENDING" {
		t.Errorf("risk_level = %q, want PENDING (no risk snapshot row)", riskLevel)
	}

	// 5. Assert the operation timeline read-model.
	var opID, subjectID, bkType string
	if err := db.QueryRow(`
		SELECT operation_id, subject_id, business_type FROM governance_subject_operations WHERE operation_id='op-rm2-11'`).
		Scan(&opID, &subjectID, &bkType); err != nil {
		t.Fatalf("scan governance_subject_operations: %v", err)
	}
	if opID != "op-rm2-11" || subjectID != "veh-rm2-11" || bkType != "OTA" {
		t.Errorf("operation timeline = (%s,%s,%s), want (op-rm2-11, veh-rm2-11, OTA)", opID, subjectID, bkType)
	}

	// 6. Re-materialise is deterministic (idempotent row-equivalence).
	if _, err := gov.MaterializeAll(ctx); err != nil {
		t.Fatalf("second MaterializeAll: %v", err)
	}
	var c2 string
	if err := db.QueryRow("SELECT control_status FROM governance_subject_projection WHERE subject_id='veh-rm2-11'").Scan(&c2); err != nil {
		t.Fatalf("re-scan: %v", err)
	}
	if c2 != "ROTATING" {
		t.Errorf("re-materialised control_status = %q, want ROTATING (deterministic)", c2)
	}
}

func ensureGovernanceProjectionSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS governance_subject_projection (
			subject_id            VARCHAR(128) NOT NULL PRIMARY KEY,
			control_status        VARCHAR(24)  NOT NULL DEFAULT 'PENDING',
			control_sequence      BIGINT       NOT NULL DEFAULT 0,
			control_aid           VARCHAR(64)  NOT NULL DEFAULT '',
			checkpoint_status     VARCHAR(16)  NOT NULL DEFAULT 'PENDING',
			checkpoint_epoch      BIGINT       NOT NULL DEFAULT 0,
			identity_status       VARCHAR(32)  NOT NULL DEFAULT 'PENDING',
			identity_key_status   VARCHAR(32)  NOT NULL DEFAULT 'PENDING',
			binding_status        VARCHAR(32)  NOT NULL DEFAULT 'PENDING',
			binding_gateway_id    VARCHAR(128) NOT NULL DEFAULT '',
			binding_epoch         BIGINT       NOT NULL DEFAULT 0,
			eligibility_status    VARCHAR(24)  NOT NULL DEFAULT 'PENDING',
			eligibility_domain    VARCHAR(32)  NOT NULL DEFAULT '',
			capability_ota_epoch  BIGINT       NOT NULL DEFAULT 0,
			capability_dk_epoch   BIGINT       NOT NULL DEFAULT 0,
			capability_v2x_epoch  BIGINT       NOT NULL DEFAULT 0,
			capability_status     VARCHAR(24)  NOT NULL DEFAULT 'PENDING',
			trust_tier            VARCHAR(16)  NOT NULL DEFAULT 'UNASSESSED',
			trust_version         BIGINT       NOT NULL DEFAULT 0,
			risk_level            VARCHAR(16)  NOT NULL DEFAULT 'PENDING',
			risk_score            DECIMAL(8,4) NOT NULL DEFAULT 0,
			latest_settlement_id  VARCHAR(64)  NOT NULL DEFAULT '',
			settlement_state      VARCHAR(40)  NOT NULL DEFAULT 'PENDING',
			updated_block         BIGINT UNSIGNED NOT NULL DEFAULT 0,
			updated_tx_hash       VARCHAR(128) NOT NULL DEFAULT '',
			derived_at            DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`CREATE TABLE IF NOT EXISTS governance_subject_operations (
			operation_id     VARCHAR(66)  NOT NULL,
			subject_id       VARCHAR(128) NOT NULL,
			business_type    VARCHAR(32)  NOT NULL,
			action_type      VARCHAR(48)  NOT NULL DEFAULT '',
			actor_id         VARCHAR(128) NOT NULL DEFAULT '',
			status           VARCHAR(24)  NOT NULL,
			created_at       DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
			terminal_at      DATETIME     NULL,
			authorization_id VARCHAR(66)  NOT NULL DEFAULT '',
			evidence_root    VARCHAR(66)  NOT NULL DEFAULT '',
			settlement_id    VARCHAR(66)  NOT NULL DEFAULT '',
			PRIMARY KEY (operation_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("ensure governance schema: %v", err)
		}
	}
}

func mustExec(t *testing.T, db *sql.DB, q string, args ...interface{}) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("exec %q: %v", q, err)
	}
}
