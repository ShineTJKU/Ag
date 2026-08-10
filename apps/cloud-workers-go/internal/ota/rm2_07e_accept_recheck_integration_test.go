//go:build integration

// rm2_07e_accept_recheck_integration_test.go — RM2-07E production accept recheck,
// real-DB (RM2_07_OTA_GOVERNANCE_SPLIT.md 07E; closes CA F-03).
//
// Drives the RM2-GOVERNANCE production accept call-point
// (Worker.CheckGatewayAcceptProduction -> RecheckRM2Permit + legacy §20.2 +
// CheckGatewayAccept + persistAcceptDecision) against the isolated test MySQL,
// proving the accept recheck is production-wired:
//
//	permit valid + supplier ACTIVE + capability current + control FINALIZED
//	  + §20.2 bindings OK                       -> Accept ALLOW + ota_install_tasks READY
//	Supplier REVOKED after permit (permit still valid)  -> Accept DENY (fail-closed)
//	Capability epoch SUSPENDED                   -> Accept DENY
//	Binding replaced (legacy §20.2 binding change) -> Accept DENY
//	KERI control checkpoint stale (non-FINALIZED) -> Accept DENY
//
// Persistence: every decision is written to ota_install_tasks (up46) with an
// auditable reason_code — no manual SQL from the test; the write is the
// production persistAcceptDecision.
//
// REQUIRES: real MySQL via $AEGIS_TEST_MYSQL_DSN (default RM2 isolated test DB).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestRM2_07E_AcceptRecheck ./internal/ota/ -v
package ota

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/cloud-workers-go/internal/statefeedback"
)

// bootstrapRM2PermitChain recreates the RM2 authority tables the RM2-07E accept
// reader SELECTs from (matching the canonical migration DDL up81/85/86/88/89 in
// apps/cloud-api-go) plus the ota_install_tasks journal (up46).
func bootstrapRM2PermitChain(t *testing.T, db *sql.DB) {
	t.Helper()
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS ota_permits (
			permit_id VARCHAR(128) NOT NULL PRIMARY KEY,
			operation_id VARCHAR(64) NOT NULL,
			supplier_id VARCHAR(128) NOT NULL,
			target_ecu_id VARCHAR(128) NOT NULL,
			control_checkpoint_ref VARCHAR(66) NOT NULL DEFAULT '',
			capability_epoch BIGINT NOT NULL,
			status VARCHAR(24) NOT NULL DEFAULT 'ACTIVE',
			UNIQUE KEY uq_op (operation_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS ota_suppliers (
			supplier_id VARCHAR(128) NOT NULL PRIMARY KEY,
			status VARCHAR(24) NOT NULL DEFAULT 'ACTIVE'
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS ota_target_ecus (
			target_id VARCHAR(128) NOT NULL PRIMARY KEY,
			status VARCHAR(24) NOT NULL DEFAULT 'BOUND'
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS capability_epoch_records (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			record_id VARCHAR(128) NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			domain VARCHAR(32) NOT NULL,
			capability_type VARCHAR(64) NOT NULL,
			epoch BIGINT NOT NULL,
			status VARCHAR(24) NOT NULL,
			UNIQUE KEY uq_cap_rec (subject_id, domain, capability_type, epoch)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS capability_heads (
			subject_id VARCHAR(128) NOT NULL,
			domain VARCHAR(32) NOT NULL,
			capability_type VARCHAR(64) NOT NULL,
			current_epoch BIGINT NOT NULL,
			current_status VARCHAR(24) NOT NULL,
			current_record_id VARCHAR(128) NOT NULL,
			PRIMARY KEY (subject_id, domain, capability_type)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS key_state_checkpoints (
			checkpoint_id BINARY(32) NOT NULL,
			status VARCHAR(16) NOT NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS ota_install_tasks (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			task_id VARCHAR(128) NOT NULL UNIQUE,
			campaign_id VARCHAR(128) NOT NULL,
			release_id VARCHAR(128) NOT NULL,
			vehicle_id VARCHAR(128) NOT NULL,
			gateway_id VARCHAR(128) NOT NULL,
			phase VARCHAR(64) NOT NULL,
			status VARCHAR(64) NOT NULL,
			reason_code VARCHAR(128) NULL,
			error_message TEXT NULL,
			precheck_status VARCHAR(64) NULL,
			precheck_result_json JSON NULL,
			UNIQUE KEY uq_oit_task (campaign_id, vehicle_id, gateway_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("bootstrap RM2 permit chain: %v\nstmt:\n%s", err, s)
		}
	}
}

// The real RM2 tables (up81/85/86/88/89) are already applied in the test DB, so
// every helper must seed ALL their NOT NULL columns to satisfy the canonical
// schema (the reader SELECTs against those real tables, never a bootstrap copy).

func upsertPermit(t *testing.T, db *sql.DB, permitID, operationID, supplier, status string) {
	t.Helper()
	now := time.Now().UTC()
	if _, err := db.Exec(`
		INSERT INTO ota_permits (
			permit_id, operation_id, authorization_decision_id, target_ecu_id,
			release_id, release_approval_id, pre_state_id, supplier_id,
			oem_approver_id, control_state_digest, key_state_sequence,
			capability_epoch, eligibility_version, binding_versions, restrictions,
			issued_at, expires_at, policy_version, permit_digest, signature, status
		) VALUES (?, ?, 'dec-r2e', 'ecu-adas', 'rel-r2e', 'ap-r2e', 'ps-r2e', ?,
			'oem-r2e', '0xctl', 1, 3, 'elig:1', '["b1"]', '[]',
			?, DATE_ADD(?, INTERVAL 1 DAY), 'v1', CONCAT('0x', REPEAT('a',64)), '0xsig', ?)
		ON DUPLICATE KEY UPDATE supplier_id = VALUES(supplier_id), status = VALUES(status)`,
		permitID, operationID, supplier, now, now, status); err != nil {
		t.Fatalf("upsert permit %s: %v", permitID, err)
	}
}

func upsertSupplier(t *testing.T, db *sql.DB, supplier, status string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO ota_suppliers
			(supplier_id, identity_id, status, eligibility_profile_id, organization_digest)
		VALUES (?, CONCAT('SUPPLIER_ID_', ?), ?, 'ep-sup', '0xorg')
		ON DUPLICATE KEY UPDATE status = VALUES(status)`, supplier, supplier, status); err != nil {
		t.Fatalf("upsert supplier %s: %v", supplier, err)
	}
}

func upsertTarget(t *testing.T, db *sql.DB, target, status string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO ota_target_ecus
			(target_id, release_id, release_digest, supplier_id, target_vehicle,
			 target_ecu, hardware_profile_sha256, from_version, to_version,
			 compatibility_digest, status)
		VALUES (?, 'rel-r2e', CONCAT('0x', REPEAT('b',64)), 'sup-r2e', 'veh-r2e', 'ecu-adas',
			CONCAT('0x', REPEAT('c',64)), '1.0.0', '1.1.0', '0xcompat', ?)
		ON DUPLICATE KEY UPDATE status = VALUES(status)`, target, status); err != nil {
		t.Fatalf("upsert target %s: %v", target, err)
	}
}

func setCapability(t *testing.T, db *sql.DB, vehicle, status string) {
	t.Helper()
	epoch := int64(3)
	// record_id must be unique per (subject,status) so a re-run across different
	// vehicles cannot collide on the PRIMARY KEY: derive a deterministic 64-hex
	// id from the vehicle id + status (0x-prefixed 66-char, matching up85 DDL).
	h := sha256.Sum256([]byte(vehicle + "|" + status))
	recID := "0x" + hex.EncodeToString(h[:])
	now := uint64(time.Now().Unix())
	if _, err := db.Exec(`DELETE FROM capability_epoch_records WHERE subject_id = ? AND domain='ota' AND capability_type='OTA_FLASH'`, vehicle); err != nil {
		t.Fatalf("clear capability records: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO capability_epoch_records
			(record_id, subject_id, domain, capability_type, epoch, status, valid_from, valid_until, policy_version)
		VALUES (?, ?, 'ota', 'OTA_FLASH', ?, ?, ?, ?, 1)`, recID, vehicle, epoch, status, now, now+86400); err != nil {
		t.Fatalf("insert capability record: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO capability_heads
			(subject_id, domain, capability_type, current_epoch, current_status, current_record_id)
		VALUES (?, 'ota', 'OTA_FLASH', ?, ?, ?)
		ON DUPLICATE KEY UPDATE current_epoch = VALUES(current_epoch), current_status = VALUES(current_status), current_record_id = VALUES(current_record_id)`,
		vehicle, epoch, status, recID); err != nil {
		t.Fatalf("insert capability head: %v", err)
	}
}

func upsertCheckpoint(t *testing.T, db *sql.DB, ckptRef, status string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO key_state_checkpoints
			(checkpoint_id, subject_id, aid, sequence_number, event_digest, previous_event_digest,
			 current_control_key_hash, next_control_key_commitment, identity_epoch,
			 approval_evidence_root, policy_version, state_digest, protocol_version,
			 status, chain_id, tx_hash, block_number)
		VALUES (UNHEX(?), 'SUB', 'AID', 1, '0xe', '0xp', '0xk', '', 0, '', 'v1', '0xs', 'RM2-CKPT-V1', ?, 0, '', 0)
		ON DUPLICATE KEY UPDATE status = VALUES(status)`, ckptRef, status); err != nil {
		t.Fatalf("upsert checkpoint %s: %v", ckptRef, err)
	}
}

func readTaskStatus(t *testing.T, db *sql.DB, taskID string) (string, string) {
	t.Helper()
	var status, reason sql.NullString
	if err := db.QueryRow(`SELECT status, reason_code FROM ota_install_tasks WHERE task_id = ?`, taskID).
		Scan(&status, &reason); err != nil {
		t.Fatalf("read task %s: %v", taskID, err)
	}
	return status.String, reason.String
}

// TestRM2_07E_AcceptRecheck proves the production accept call-point ANDs §20.2
// with the RM2 permit chain and DENIES after any post-permit revocation, and
// persists an auditable decision per operation.
func TestRM2_07E_AcceptRecheck(t *testing.T) {
	db := openE2EDB(t)
	bootstrapRM2PermitChain(t, db)
	bootstrapAcceptGateSchema(t, db) // legacy §20.2 grant/gateway/binding
	ctx := context.Background()

	const (
		supplier = "sup-rm2e"
		release  = "rel-rm2e"
		vehicle  = "veh-rm2e"
		gateway  = "gw-rm2e"
		op       = "op-rm2e"
		permit   = "permit-rm2e"
		ckpt     = "abababababababababababababababababababababababababababababababab" // 64-hex
	)
	insertGateway(t, db, gateway, "ACTIVE")
	insertBinding(t, db, vehicle, gateway)
	insertActiveGrant(t, db, permit, release, vehicle, gateway, 0)

	w := NewWorker(config.Config{}, nil, &memoryStore{}, nil)
	reader := NewAcceptAuthorityReader(db)
	w = w.WithAcceptAuthority(reader)

	baseReq := GatewayAcceptRequest{
		GrantID: permit, ReleaseID: release, VehicleID: vehicle, GatewayID: gateway,
	}
	baseRctx := RM2AcceptContext{
		OperationID:          op,
		PermitID:             permit,
		SupplierID:           supplier,
		TargetECU:            "ecu-adas",
		CapabilityDomain:     "ota",
		CapabilityType:       "OTA_FLASH",
		ControlCheckpointRef: ckpt,
	}

	// ---- Seed a fully healthy RM2 chain ----
	upsertSupplier(t, db, supplier, "ACTIVE")
	upsertTarget(t, db, "ecu-adas", "BOUND")
	setCapability(t, db, vehicle, "ACTIVE")
	upsertCheckpoint(t, db, ckpt, "FINALIZED")
	upsertPermit(t, db, permit, op, supplier, "ACTIVE")

	// (1) Healthy chain -> Accept ALLOW + ota_install_tasks READY
	dec, err := w.CheckGatewayAcceptProduction(ctx, baseReq, baseRctx)
	if err != nil {
		t.Fatalf("CheckGatewayAcceptProduction(healthy) unexpected err: %v", err)
	}
	if !dec.Allow {
		t.Fatalf("expected ALLOW for healthy RM2 chain, got DENY: %s", dec.Reason)
	}
	taskID := hexID("task", permit, release)
	if status, _ := readTaskStatus(t, db, taskID); status != "READY" {
		t.Fatalf("expected ota_install_tasks status READY on ALLOW, got %q", status)
	}

	// (2) Supplier REVOKED after permit (permit still ACTIVE) -> DENY
	upsertSupplier(t, db, supplier, "REVOKED")
	dec, err = w.CheckGatewayAcceptProduction(ctx, baseReq, baseRctx)
	if err != nil {
		t.Fatalf("CheckGatewayAcceptProduction(supplier-revoked) unexpected err: %v", err)
	}
	if dec.Allow {
		t.Fatalf("expected DENY when supplier REVOKED, got ALLOW")
	}
	if !strings.Contains(dec.Reason, "supplier") {
		t.Fatalf("denial should name the supplier, got: %s", dec.Reason)
	}
	if status, _ := readTaskStatus(t, db, taskID); status != "REVOKED" {
		t.Fatalf("expected ota_install_tasks status REVOKED on DENY, got %q", status)
	}
	upsertSupplier(t, db, supplier, "ACTIVE") // restore

	// (3) Capability epoch SUSPENDED -> DENY
	upsertPermit(t, db, permit, op, supplier, "ACTIVE")
	setCapability(t, db, vehicle, "SUSPENDED")
	dec, err = w.CheckGatewayAcceptProduction(ctx, baseReq, baseRctx)
	if err != nil {
		t.Fatalf("CheckGatewayAcceptProduction(cap-suspended) unexpected err: %v", err)
	}
	if dec.Allow {
		t.Fatalf("expected DENY when capability SUSPENDED, got ALLOW")
	}
	setCapability(t, db, vehicle, "ACTIVE") // restore

	// (4) Binding replaced (legacy §20.2 binding change) -> DENY
	upsertPermit(t, db, permit, op, supplier, "ACTIVE")
	deleteBinding(t, db, vehicle, gateway) // remove binding -> deny
	dec, err = w.CheckGatewayAcceptProduction(ctx, baseReq, baseRctx)
	if err != nil {
		t.Fatalf("CheckGatewayAcceptProduction(binding-replaced) unexpected err: %v", err)
	}
	if dec.Allow {
		t.Fatalf("expected DENY when binding replaced, got ALLOW")
	}
	insertBinding(t, db, vehicle, gateway) // restore

	// (5) KERI control checkpoint stale (SUPERSEDED / not FINALIZED) -> DENY
	upsertPermit(t, db, permit, op, supplier, "ACTIVE")
	upsertCheckpoint(t, db, ckpt, "SUPERSEDED")
	dec, err = w.CheckGatewayAcceptProduction(ctx, baseReq, baseRctx)
	if err != nil {
		t.Fatalf("CheckGatewayAcceptProduction(checkpoint-stale) unexpected err: %v", err)
	}
	if dec.Allow {
		t.Fatalf("expected DENY when KERI checkpoint not FINALIZED, got ALLOW")
	}
}

// TestRM2_07E_CapabilityPortDirect composes the CapabilityPort directly for the
// negative capability case (sibling path, proving the SUSPENDED state flips the
// read decision through the same production port the accept recheck uses).
func TestRM2_07E_CapabilityPortDirect(t *testing.T) {
	db := openE2EDB(t)
	bootstrapRM2PermitChain(t, db)
	ctx := context.Background()
	setCapability(t, db, "veh-cap", "SUSPENDED")
	cap, err := statefeedback.NewCapabilityReader(db).Resolve(ctx, "veh-cap", "ota", "OTA_FLASH")
	if err != nil {
		t.Fatalf("capability resolve: %v", err)
	}
	if cap.Status != "SUSPENDED" {
		t.Fatalf("expected SUSPENDED capability, got %s", cap.Status)
	}
	d := statefeedback.DecisionFor(cap)
	if d.Allow {
		t.Fatalf("expected capability DENY on SUSPENDED, got ALLOW")
	}
}
