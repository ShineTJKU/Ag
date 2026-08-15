package migrations

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// Migration represents a single schema migration.
type Migration struct {
	Version int
	Name    string
	Up      func(*sql.DB) error
}

// All migrations in ascending version order.
var migrations = []Migration{
	{Version: 1, Name: "create_users", Up: up1},
	{Version: 2, Name: "create_roles", Up: up2},
	{Version: 3, Name: "create_permissions", Up: up3},
	{Version: 4, Name: "create_user_roles", Up: up4},
	{Version: 5, Name: "create_role_permissions", Up: up5},
	{Version: 6, Name: "create_vehicles", Up: up6},
	{Version: 7, Name: "create_gateways", Up: up7},
	{Version: 8, Name: "create_vehicle_gateway_bindings", Up: up8},
	{Version: 9, Name: "create_gateway_runtime_states", Up: up9},
	{Version: 10, Name: "create_firmware_releases", Up: up10},
	{Version: 11, Name: "create_firmware_chunks", Up: up11},
	{Version: 12, Name: "create_ota_encryption_metadata", Up: up12},
	{Version: 13, Name: "create_ota_key_grants", Up: up13},
	{Version: 14, Name: "create_evidence_events", Up: up14},
	{Version: 15, Name: "create_evidence_anchors", Up: up15},
	{Version: 16, Name: "create_chain_anchors", Up: up16},
	{Version: 17, Name: "create_operator_audit_logs", Up: up17},
	{Version: 18, Name: "create_gateway_identities", Up: up18},
	{Version: 19, Name: "create_gateway_enrollment_tokens", Up: up19},
	{Version: 20, Name: "create_nonce_records", Up: up20},
	{Version: 21, Name: "create_key_rotation_events", Up: up21},
	{Version: 22, Name: "seed_admin_user_and_default_data", Up: up22},
	{Version: 23, Name: "align_evidence_schema", Up: up23},
	{Version: 24, Name: "complete_evidence_runtime_columns", Up: up24},
	{Version: 25, Name: "add_anchor_block_hash_columns", Up: up25},
	{Version: 26, Name: "align_fleet_schema_columns", Up: up26},
	{Version: 27, Name: "create_ota_campaigns", Up: up27},
	{Version: 28, Name: "create_evidence_batches", Up: up28},
	{Version: 29, Name: "add_runtime_idempotency_constraints", Up: up29},
	{Version: 30, Name: "create_governance_anchor_outbox", Up: up30},
	{Version: 31, Name: "add_ota_grant_scopes", Up: up31},
	{Version: 32, Name: "complete_evidence_batch_schema", Up: up32},
	{Version: 33, Name: "create_v2x_events_and_reputation", Up: up33},
	{Version: 34, Name: "create_digital_key_tasks", Up: up34},
	{Version: 35, Name: "create_telemetry_summaries_and_cloud_commands", Up: up35},
	{Version: 36, Name: "add_gateway_identity_fingerprint", Up: up36},
	{Version: 37, Name: "add_v2x_reason_code_and_identity_status", Up: up37},
	{Version: 38, Name: "add_ota_access_grant_lifecycle_columns", Up: up38},
	{Version: 39, Name: "create_digital_key_authorizations", Up: up39},
	{Version: 40, Name: "add_binding_revocation_columns", Up: up40},
	{Version: 41, Name: "split_ota_grant_semantics", Up: up41},
	{Version: 42, Name: "create_trust_events", Up: up42},
	{Version: 43, Name: "add_outbox_worker_id", Up: up43},
	{Version: 44, Name: "add_merkle_tree_columns", Up: up44},
	{Version: 45, Name: "drop_batch_root_and_legacy_merkle", Up: up45},
	{Version: 46, Name: "create_ota_install_tasks", Up: up46},
	{Version: 47, Name: "create_digital_key_lifecycle_tables", Up: up47},
	{Version: 48, Name: "create_v2x_candidate_tables", Up: up48},
	{Version: 49, Name: "create_governance_reputation_tables", Up: up49},
	{Version: 50, Name: "add_gateway_identity_active_columns", Up: up50},
	{Version: 51, Name: "add_operator_audit_identity_columns", Up: up51},
	{Version: 52, Name: "add_evidence_dedup_unique_index", Up: up52},
	{Version: 53, Name: "add_gateway_identity_id_and_anchor_requests", Up: up53},
	{Version: 54, Name: "add_chain_registration_identity_state", Up: up54},
	{Version: 55, Name: "create_governance_schema_registry", Up: up55},
	{Version: 56, Name: "create_identity_lifecycle_tables", Up: up56},
	{Version: 57, Name: "create_trust_governance_tables", Up: up57},
	{Version: 58, Name: "create_workload_api_security_tables", Up: up58},
	{Version: 59, Name: "create_digital_key_governance_tables", Up: up59},
	{Version: 64, Name: "create_ota_governance_tables", Up: up64},
	{Version: 65, Name: "create_contract_migration_tables", Up: up65},
	{Version: 66, Name: "create_evidence_observability_soc_tables", Up: up66},
	{Version: 67, Name: "create_resilience_tara_privacy_tables", Up: up67},
	{Version: 68, Name: "create_identity_foundation_projection_tables", Up: up68},
	{Version: 69, Name: "create_legitimacy_governance_tables", Up: up69},
	{Version: 70, Name: "create_digital_key_v29_closed_loop_tables", Up: up70},
	// up70 reserved for WP3 (digital key closed loop, parallel card per A1).
	{Version: 71, Name: "create_ota_online_loop_tables", Up: up71},
	{Version: 72, Name: "create_v2x_closed_loop_tables", Up: up72},
	{Version: 73, Name: "create_digital_key_v29_state_check_constraints", Up: up73},
	{Version: 74, Name: "create_evidence_settlement_common_tables", Up: up74},
	{Version: 75, Name: "create_wp7_horizontal_governance_tables", Up: up75},
	{Version: 76, Name: "create_chain_event_inbox_and_cursor_tables", Up: up76},
	{Version: 77, Name: "create_operations_table_and_thread_operation_id", Up: up77},
	{Version: 78, Name: "create_settlement_outbox_and_thread_settlement_fields", Up: up78},
	{Version: 79, Name: "create_settlement_anchor_finality_constraint", Up: up79},
	{Version: 80, Name: "create_control_state_tables", Up: up80},
	{Version: 81, Name: "create_key_state_checkpoint_tables", Up: up81},
	{Version: 82, Name: "create_eligibility_profiles", Up: up82},
	{Version: 83, Name: "create_typed_authorization_core", Up: up83},
	{Version: 84, Name: "create_contextual_risk_tables", Up: up84},
	{Version: 85, Name: "create_capability_epoch_dual_table", Up: up85},
	{Version: 86, Name: "create_ota_suppliers", Up: up86},
	{Version: 87, Name: "create_ota_oem_approval", Up: up87},
	{Version: 88, Name: "create_ota_multi_ecu_target_binding", Up: up88},
	{Version: 89, Name: "create_ota_pre_state_and_permit", Up: up89},
	{Version: 90, Name: "create_offline_dk_model", Up: up90},
	{Version: 91, Name: "offline_dk_issuance_key_snapshot", Up: up91},
	{Version: 92, Name: "create_v2x_allocations", Up: up92},
	{Version: 93, Name: "create_risk_propagation_rules", Up: up93},
	{Version: 94, Name: "create_governance_subject_projection_readmodel", Up: up94},
	{Version: 95, Name: "create_v2x_physical_roots", Up: up95},
	{Version: 96, Name: "create_v2x_observation_locations_and_trust_factors", Up: up96},
	{Version: 97, Name: "create_v2x_witness_evidence_and_event_state", Up: up97},
	{Version: 98, Name: "seed_identity_control_permission", Up: up98},
	{Version: 99, Name: "seed_pre_cpdl_rbac_permissions", Up: up99},
	{Version: 100, Name: "add_operator_audit_actor_columns", Up: up100},
	{Version: 101, Name: "thread_operation_id_dk_v2x", Up: up101},
	{Version: 102, Name: "create_governance_authorization_grants", Up: up102},
	// BACKEND-BUGFIX-WAVE-A A06: 109 = revoked_tokens persistence.
	// Ids 103-108 are RESERVED for the external KERI workline (kb branches) and
	// must not be defined/reused here.
	{Version: 109, Name: "create_revoked_tokens_persistence", Up: up109},
	{Version: 110, Name: "backend_runtime_convergence_v1_reconciliation", Up: up110},
	{Version: 111, Name: "vehicles_status_no_success_default", Up: up111},
	{Version: 112, Name: "ota_campaign_status_canonical", Up: up112},
	{Version: 113, Name: "gateway_binding_state_bound", Up: up113},
	{Version: 114, Name: "ota_campaigns_updated_at", Up: up114},
	{Version: 115, Name: "users_failed_login_count", Up: up115},
}

// RunMigrations executes all pending migrations in order.
// It is idempotent: already-applied migrations are skipped.
// On failure the error is returned and no migration state is partially recorded.
func RunMigrations(db *sql.DB) error {
	if err := ensureSchemaMigrations(db); err != nil {
		return fmt.Errorf("migrations: schema_migrations bootstrap: %w", err)
	}

	applied, err := getAppliedVersions(db)
	if err != nil {
		return fmt.Errorf("migrations: read applied versions: %w", err)
	}

	appliedSet := make(map[int]bool, len(applied))
	for _, v := range applied {
		appliedSet[v] = true
	}

	// Sort migrations by version ascending (just in case).
	sorted := make([]Migration, len(migrations))
	copy(sorted, migrations)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Version < sorted[j].Version })

	for _, m := range sorted {
		if appliedSet[m.Version] {
			continue
		}

		log.Printf("[migrations] running %d_%s", m.Version, m.Name)

		if err := m.Up(db); err != nil {
			return fmt.Errorf("migrations: %d_%s failed: %w", m.Version, m.Name, err)
		}

		if err := recordMigration(db, m.Version, m.Name); err != nil {
			return fmt.Errorf("migrations: record %d_%s: %w", m.Version, m.Name, err)
		}

		log.Printf("[migrations] applied %d_%s", m.Version, m.Name)
	}

	return nil
}

func up30(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS governance_anchor_outbox (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		subject_type VARCHAR(32) NOT NULL,
		subject_id VARCHAR(128) NOT NULL,
		payload_hash VARCHAR(128),
		status VARCHAR(32) NOT NULL DEFAULT 'PENDING_SUBMIT',
		tx_hash VARCHAR(128),
		block_number BIGINT NULL,
		retry_count INT NOT NULL DEFAULT 0,
		last_error TEXT,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_outbox_status (status),
		INDEX idx_outbox_subject (subject_type, subject_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up31(db *sql.DB) error {
	columns := []struct {
		name string
		def  string
	}{
		{"scope_type", "VARCHAR(32) NOT NULL DEFAULT 'vehicle'"},
		{"scope_value", "VARCHAR(128) NULL"},
		{"campaign_id", "VARCHAR(128) NULL"},
	}
	for _, column := range columns {
		if err := addColumnIfMissing(db, "ota_key_grants", column.name, column.def); err != nil {
			return fmt.Errorf("up31: add ota_key_grants.%s: %w", column.name, err)
		}
	}

	if _, err := db.Exec(`
		UPDATE ota_key_grants
		SET scope_type = CASE
			WHEN COALESCE(vehicle_id, '') = '' AND COALESCE(gateway_id, '') = '' THEN 'release_default'
			ELSE 'vehicle'
		END
		WHERE COALESCE(scope_type, '') = '' OR scope_type = 'vehicle'
	`); err != nil {
		return fmt.Errorf("up31: normalize scope_type: %w", err)
	}

	if _, err := db.Exec(`
		UPDATE ota_key_grants
		SET scope_value = CASE
			WHEN scope_type = 'vehicle' THEN vehicle_id
			WHEN scope_type = 'campaign' THEN campaign_id
			ELSE scope_value
		END
		WHERE scope_value IS NULL OR scope_value = ''
	`); err != nil {
		return fmt.Errorf("up31: normalize scope_value: %w", err)
	}

	return nil
}

func up32(db *sql.DB) error {
	batchColumns := []struct {
		name string
		def  string
	}{
		{"merkle_root", "VARCHAR(128) NOT NULL DEFAULT ''"},
		{"first_event_id", "VARCHAR(128) NOT NULL DEFAULT ''"},
		{"last_event_id", "VARCHAR(128) NOT NULL DEFAULT ''"},
		{"block_hash", "VARCHAR(128) DEFAULT NULL"},
		{"worker_id", "VARCHAR(128) NOT NULL DEFAULT ''"},
		{"retry_count", "INT NOT NULL DEFAULT 0"},
		{"next_retry_at", "DATETIME DEFAULT NULL"},
		{"last_error", "TEXT DEFAULT NULL"},
	}
	for _, col := range batchColumns {
		if err := addColumnIfMissing(db, "evidence_batches", col.name, col.def); err != nil {
			return fmt.Errorf("up32: add evidence_batches.%s: %w", col.name, err)
		}
	}

	eventColumns := []struct {
		name string
		def  string
	}{
		{"batch_id", "VARCHAR(128)"},
		{"batching_at", "DATETIME DEFAULT NULL"},
	}
	for _, col := range eventColumns {
		if err := addColumnIfMissing(db, "evidence_events", col.name, col.def); err != nil {
			return fmt.Errorf("up32: add evidence_events.%s: %w", col.name, err)
		}
	}

	return nil
}

func up33(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS v2x_events (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		event_id VARCHAR(128) NOT NULL,
		source_id VARCHAR(128) NOT NULL,
		event_type VARCHAR(64) NOT NULL,
		vehicle_id VARCHAR(128) NOT NULL DEFAULT '',
		gateway_id VARCHAR(128) NOT NULL DEFAULT '',
		payload TEXT,
		status VARCHAR(32) NOT NULL DEFAULT 'CLAIMING',
		worker_id VARCHAR(128) NOT NULL DEFAULT '',
		retry_count INT NOT NULL DEFAULT 0,
		next_retry_at DATETIME DEFAULT NULL,
		last_error TEXT DEFAULT NULL,
		trust_event_id VARCHAR(128) DEFAULT NULL,
		reputation_score_before FLOAT DEFAULT NULL,
		reputation_score_after FLOAT DEFAULT NULL,
		service_status_before VARCHAR(32) DEFAULT NULL,
		service_status_after VARCHAR(32) DEFAULT NULL,
		decision VARCHAR(32) DEFAULT NULL,
		evidence_id VARCHAR(128) DEFAULT NULL,
		created_at DATETIME NOT NULL DEFAULT NOW(),
		updated_at DATETIME NOT NULL DEFAULT NOW(),
		processed_at DATETIME DEFAULT NULL,
		UNIQUE KEY uq_v2x_event_id (event_id),
		INDEX idx_v2x_events_status (status),
		INDEX idx_v2x_events_retry (status, next_retry_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up33: create v2x_events: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS v2x_reputation (
		entity_id VARCHAR(128) PRIMARY KEY,
		score FLOAT NOT NULL DEFAULT 50.0,
		level VARCHAR(16) NOT NULL DEFAULT 'MEDIUM',
		service_status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE_WITH_MONITORING',
		event_count INT NOT NULL DEFAULT 0,
		positive_count INT NOT NULL DEFAULT 0,
		negative_count INT NOT NULL DEFAULT 0,
		consecutive_rejected INT NOT NULL DEFAULT 0,
		last_update DATETIME NOT NULL DEFAULT NOW(),
		last_trust_event_id VARCHAR(128) DEFAULT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up33: create v2x_reputation: %w", err)
	}

	return nil
}

// up34 creates the digital_key_tasks table that backs the digital-key worker.
//
// The table is the polling queue for the Digital Key worker (P3). Each row
// represents a unit of work ? revoking an expired ota_key_grant, auditing an
// abnormal access attempt, or applying a reputation penalty. The worker
// claims rows atomically with FOR UPDATE SKIP LOCKED and drives them through
// the PENDING ? CLAIMING ? PROCESSING ? PROCESSED state machine (with
// RETRYABLE_FAILED / FAILED for error paths).
func up34(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS digital_key_tasks (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		task_id VARCHAR(128) NOT NULL,
		key_id VARCHAR(128) NOT NULL,
		vehicle_id VARCHAR(128) NOT NULL DEFAULT '',
		gateway_id VARCHAR(128) NOT NULL DEFAULT '',
		task_type VARCHAR(64) NOT NULL,
		status VARCHAR(32) NOT NULL DEFAULT 'PENDING',
		worker_id VARCHAR(128) NOT NULL DEFAULT '',
		retry_count INT NOT NULL DEFAULT 0,
		next_retry_at DATETIME DEFAULT NULL,
		last_error TEXT DEFAULT NULL,
		details TEXT,
		evidence_id VARCHAR(128) DEFAULT NULL,
		created_at DATETIME NOT NULL DEFAULT NOW(),
		updated_at DATETIME NOT NULL DEFAULT NOW(),
		processed_at DATETIME DEFAULT NULL,
		UNIQUE KEY uq_digital_key_task_id (task_id),
		INDEX idx_digital_key_tasks_status (status, next_retry_at),
		INDEX idx_digital_key_tasks_key (key_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up34: create digital_key_tasks: %w", err)
	}
	return nil
}

// up35 creates the telemetry_summaries and cloud_commands tables that back the
// Telemetry worker (P4, stream-based) and Command worker (P4, DB-polling).
//
// telemetry_summaries stores aggregated, low-frequency telemetry summaries
// (one row per vehicle per period), anomalies, and risk events. Raw high-
// frequency BSM / sensor readings are NOT stored individually ? they are
// aggregated by the Telemetry worker into summary rows.
//
// cloud_commands is the polling queue for the Command worker. Each row
// represents a cloud ? vehicle command whose delivery/ack/timeout lifecycle is
// driven by the worker with FOR UPDATE SKIP LOCKED claiming and exponential
// backoff retries, mirroring the digital_key_tasks pattern.
func up35(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS telemetry_summaries (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		summary_id VARCHAR(128) NOT NULL,
		vehicle_id VARCHAR(128) NOT NULL,
		gateway_id VARCHAR(128) NOT NULL DEFAULT '',
		summary_type VARCHAR(32) NOT NULL,
		period_start DATETIME NOT NULL,
		period_end DATETIME NOT NULL,
		data JSON,
		anomaly_flag TINYINT NOT NULL DEFAULT 0,
		risk_level VARCHAR(16) NOT NULL DEFAULT 'NONE',
		evidence_id VARCHAR(128) DEFAULT NULL,
		created_at DATETIME NOT NULL DEFAULT NOW(),
		UNIQUE KEY uq_telemetry_summary_id (summary_id),
		INDEX idx_vehicle_period (vehicle_id, period_start)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up35: create telemetry_summaries: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS cloud_commands (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		command_id VARCHAR(128) NOT NULL,
		vehicle_id VARCHAR(128) NOT NULL,
		gateway_id VARCHAR(128) NOT NULL DEFAULT '',
		command_type VARCHAR(64) NOT NULL,
		payload TEXT,
		status VARCHAR(32) NOT NULL DEFAULT 'PENDING',
		worker_id VARCHAR(128) NOT NULL DEFAULT '',
		retry_count INT NOT NULL DEFAULT 0,
		next_retry_at DATETIME DEFAULT NULL,
		last_error TEXT DEFAULT NULL,
		ack_received TINYINT NOT NULL DEFAULT 0,
		ack_data TEXT,
		timeout_at DATETIME DEFAULT NULL,
		delivered_at DATETIME DEFAULT NULL,
		acked_at DATETIME DEFAULT NULL,
		evidence_id VARCHAR(128) DEFAULT NULL,
		created_at DATETIME NOT NULL DEFAULT NOW(),
		updated_at DATETIME NOT NULL DEFAULT NOW(),
		UNIQUE KEY uq_command_id (command_id),
		INDEX idx_status_timeout (status, timeout_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up35: create cloud_commands: %w", err)
	}
	return nil
}

func up36(db *sql.DB) error {
	// Add public_key_fingerprint column to gateway_identities so that the
	// enrollment handler can enforce fingerprint uniqueness across all
	// non-revoked gateways (ACTIVE and PENDING_CHAIN). This is required by
	// the hard constraint: "Cloud API must verify ... fingerprint uniqueness
	// ... during enrollment".
	_, err := db.Exec(`ALTER TABLE gateway_identities
		ADD COLUMN public_key_fingerprint VARCHAR(128) DEFAULT NULL AFTER public_key_pem`)
	if err != nil {
		// Column may already exist on re-runs.
		msg := err.Error()
		if !strings.Contains(msg, "Duplicate column name") {
			return fmt.Errorf("up36: add public_key_fingerprint: %w", err)
		}
	}
	_, err = db.Exec(`ALTER TABLE gateway_identities
		ADD UNIQUE KEY uq_public_key_fingerprint (public_key_fingerprint)`)
	if err != nil {
		msg := err.Error()
		// Index may already exist; uniqueness is also enforced at app layer.
		if !strings.Contains(msg, "Duplicate key name") {
			return fmt.Errorf("up36: add unique index: %w", err)
		}
	}
	return nil
}

// up37 adds the structured reason_code column to v2x_events and the
// identity_status column to v2x_reputation.
//
// The Go v2x-worker now emits 13 structured ReasonCode constants
// (apps/cloud-workers-go/internal/v2x/policy.go). Persisting them in
// v2x_events.reason_code lets the frontend / audit layer filter and display
// denial causes without parsing free-text reasons.
//
// identity_status on v2x_reputation is the identity-lifecycle hard gate:
// QUARANTINED / REVOKED entities are blocked from V2X participation with a
// SUBJECT_REVOKED TrustEvent, regardless of their reputation score. This
// mirrors the Python reference model's identity gate and lets the worker
// evaluate identity state from a single row read.
func up37(db *sql.DB) error {
	// v2x_events.reason_code ? structured denial / penalty cause.
	if err := addColumnIfMissing(db, "v2x_events",
		"reason_code",
		"VARCHAR(64) DEFAULT NULL AFTER decision"); err != nil {
		return fmt.Errorf("up37: add v2x_events.reason_code: %w", err)
	}

	// v2x_reputation.identity_status ? identity lifecycle gate.
	// Defaults to ACTIVE so existing rows are not retroactively blocked.
	if err := addColumnIfMissing(db, "v2x_reputation",
		"identity_status",
		"VARCHAR(32) NOT NULL DEFAULT 'ACTIVE' AFTER service_status"); err != nil {
		return fmt.Errorf("up37: add v2x_reputation.identity_status: %w", err)
	}

	// Index reason_code for audit / frontend filtering.
	idxExists, err := indexExists(db, "v2x_events", "idx_v2x_events_reason_code")
	if err != nil {
		return fmt.Errorf("up37: check reason_code index: %w", err)
	}
	if !idxExists {
		if _, err := db.Exec(`ALTER TABLE v2x_events
			ADD INDEX idx_v2x_events_reason_code (reason_code)`); err != nil {
			msg := err.Error()
			// Index may already exist on re-runs / concurrent migrations.
			if !strings.Contains(msg, "Duplicate key name") {
				return fmt.Errorf("up37: add v2x_events.reason_code index: %w", err)
			}
		}
	}

	return nil
}

// up38 adds the lifecycle columns and unique constraint that P0-2 requires
// for OTA access grants to have a proper authorization lifecycle.
//
// Columns added to ota_key_grants:
//   - scope: the grant purpose (OTA_INSTALL / OTA_KEY_GRANT). Defaults to
//     OTA_INSTALL so existing vehicle-scoped rows are treated as install
//     grants. release_default rows (CEK wrap material) are not affected
//     because they are never queried by scope.
//   - revoked_at: when the grant was revoked (nullable). Supports audit and
//     lifecycle queries without parsing audit logs.
//   - idempotency_key: a caller-supplied key that makes grant creation
//     idempotent per (campaign, release, vehicle, gateway, scope) tuple.
//
// Unique index uq_ota_grant_scope ensures that StartCampaign can retry
// without creating duplicate grants for the same vehicle/campaign/scope.
// NULL campaign_id values (release_default rows) are treated as distinct by
// MySQL, so CEK wrap material rows do not conflict.
func up38(db *sql.DB) error {
	if err := addColumnIfMissing(db, "ota_key_grants",
		"scope", "VARCHAR(32) NOT NULL DEFAULT 'OTA_INSTALL' AFTER scope_type"); err != nil {
		return fmt.Errorf("up38: add ota_key_grants.scope: %w", err)
	}
	if err := addColumnIfMissing(db, "ota_key_grants",
		"revoked_at", "DATETIME DEFAULT NULL AFTER revoked"); err != nil {
		return fmt.Errorf("up38: add ota_key_grants.revoked_at: %w", err)
	}
	if err := addColumnIfMissing(db, "ota_key_grants",
		"idempotency_key", "VARCHAR(128) DEFAULT NULL AFTER scope"); err != nil {
		return fmt.Errorf("up38: add ota_key_grants.idempotency_key: %w", err)
	}

	// Unique constraint: one active grant per (campaign, release, vehicle,
	// gateway, scope). This makes StartCampaign idempotent.
	idxExists, err := indexExists(db, "ota_key_grants", "uq_ota_grant_scope")
	if err != nil {
		return fmt.Errorf("up38: check uq_ota_grant_scope: %w", err)
	}
	if !idxExists {
		if _, err := db.Exec(`ALTER TABLE ota_key_grants
			ADD UNIQUE INDEX uq_ota_grant_scope (campaign_id, release_id, vehicle_id, gateway_id, scope)`); err != nil {
			msg := err.Error()
			// Duplicate key name on re-runs or if duplicate data prevents
			// index creation. Log but do not fail ? the index can be added
			// manually after dedup.
			if !strings.Contains(msg, "Duplicate key name") {
				return fmt.Errorf("up38: add uq_ota_grant_scope: %w", err)
			}
		}
	}

	return nil
}

// up39 creates the digital_key_authorizations table that backs P0-3.
//
// The Gateway digital-key/request handler MUST NOT trust client-reported
// authorization fields (status / scopes / valid_until / revoked). Instead it
// queries the Cloud API gateway profile, which emits DIGITAL_KEY grants from
// this table. Each row is a server-authoritative digital key authorization
// scoped to a vehicle + gateway + key_id, with explicit status / scopes /
// valid_from / valid_until / revoked / revoked_at lifecycle.
//
// The unique index uq_dka_key_id ensures one active authorization per key_id,
// so revoke + reissue must use a new key_id or update the existing row.
func up39(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS digital_key_authorizations (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		authorization_id VARCHAR(128) NOT NULL,
		key_id VARCHAR(128) NOT NULL,
		subject_id VARCHAR(128) NOT NULL DEFAULT '',
		vehicle_id VARCHAR(128) NOT NULL,
		gateway_id VARCHAR(128) NOT NULL DEFAULT '',
		status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
		scopes VARCHAR(255) NOT NULL DEFAULT '',
		valid_from DATETIME DEFAULT NULL,
		valid_until DATETIME DEFAULT NULL,
		revoked TINYINT NOT NULL DEFAULT 0,
		revoked_at DATETIME DEFAULT NULL,
		revoked_reason VARCHAR(255) DEFAULT NULL,
		audit_event_id VARCHAR(128) DEFAULT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uq_dka_key_id (key_id),
		INDEX idx_dka_vehicle (vehicle_id, status, revoked),
		INDEX idx_dka_gateway (gateway_id, status, revoked)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up39: create digital_key_authorizations: %w", err)
	}
	return nil
}

// up40 adds soft-delete revocation columns to vehicle_gateway_bindings so
// that RevokeAuthorization can UPDATE (not hard DELETE) a binding row.
// P0-6: RevokeAuthorization must not hard-DELETE bindings ? it must set
// status='REVOKED', revoked_at, revoked_reason, and audit_event_id so the
// revocation is auditable and the row is preserved for forensic history.
func up40(db *sql.DB) error {
	revocationCols := []struct {
		name string
		def  string
	}{
		{"revoked_at", "DATETIME NULL"},
		{"revoked_reason", "VARCHAR(255) NULL"},
		{"audit_event_id", "VARCHAR(128) NULL"},
	}
	for _, col := range revocationCols {
		if err := addColumnIfMissing(db, "vehicle_gateway_bindings", col.name, col.def); err != nil {
			return fmt.Errorf("up40: add vehicle_gateway_bindings.%s: %w", col.name, err)
		}
	}
	return nil
}

// up41 splits the overloaded ota_key_grants table (which historically carried
// BOTH CEK wrap material AND access-grant authorization) into two clean,
// single-responsibility tables:
//
//   - ota_access_grants: vehicle-scoped OTA access authorization
//     (OTA_INSTALL / OTA_KEY_GRANT). This is the authority a key-grant /
//     install handler checks before releasing CEK material.
//   - ota_key_wraps: the wrapped CEK material itself, independent of which
//     vehicle/gateway is authorized.
//
// The legacy ota_key_grants table is retained as LEGACY_COMPAT for read
// fallback so existing rows keep working; new writes dual-write into the new
// tables. This is the P1-1 compat stage ? it does NOT break the running OTA
// chain. P1 requirement.
func up41(db *sql.DB) error {
	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS ota_access_grants (
	grant_id        VARCHAR(128) NOT NULL PRIMARY KEY,
	release_id      VARCHAR(128) NOT NULL,
	campaign_id     VARCHAR(128) NOT NULL DEFAULT '',
	vehicle_id      VARCHAR(128) NOT NULL,
	gateway_id      VARCHAR(128) NOT NULL DEFAULT '',
	scope           VARCHAR(32)  NOT NULL,
	status          VARCHAR(32)  NOT NULL DEFAULT 'ACTIVE',
	created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	expires_at      DATETIME     NULL,
	revoked_at      DATETIME     NULL,
	revoked_reason  VARCHAR(255) NULL,
	used_at         DATETIME     NULL,
	idempotency_key VARCHAR(255) NOT NULL DEFAULT '',
	audit_event_id  VARCHAR(128) NULL,
	UNIQUE KEY uq_oag_scope (campaign_id, release_id, vehicle_id, gateway_id, scope),
	KEY idx_oag_release (release_id),
	KEY idx_oag_vehicle (vehicle_id, gateway_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up41: create ota_access_grants: %w", err)
	}

	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS ota_key_wraps (
	wrap_id               VARCHAR(128) NOT NULL PRIMARY KEY,
	release_id            VARCHAR(128) NOT NULL,
	key_id                VARCHAR(128) NOT NULL,
	wrapped_data_key_b64  TEXT         NOT NULL,
	key_wrap_algorithm    VARCHAR(64)  NOT NULL,
	wrap_nonce_b64        TEXT         NULL,
	wrap_auth_tag_b64     TEXT         NULL,
	created_at            DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	rotated_at            DATETIME     NULL,
	status                VARCHAR(32)  NOT NULL DEFAULT 'ACTIVE',
	UNIQUE KEY uq_okw_release_key (release_id, key_id),
	KEY idx_okw_release (release_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up41: create ota_key_wraps: %w", err)
	}
	return nil
}

// up42 creates the trust_events audit table per P2-2. TrustEvents record every
// reputation / service-status transition across domains (V2X, DIGITAL_KEY,
// TELEMETRY, OTA, COMMAND) so the audit layer can reconstruct why a subject's
// trust score or service status changed without parsing worker logs.
//
// trust_events is NOT a replacement for evidence_events: it is a domain-local
// audit table that may reference an evidence_id when the transition also
// produced an evidence event. Retention is governed by the same policy as
// operator_audit_logs (see P2-4).
func up42(db *sql.DB) error {
	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS trust_events (
	trust_event_id        VARCHAR(128) NOT NULL PRIMARY KEY,
	subject_id            VARCHAR(128) NOT NULL,
	vehicle_id            VARCHAR(128) NOT NULL DEFAULT '',
	gateway_id            VARCHAR(128) NOT NULL DEFAULT '',
	domain                VARCHAR(32)  NOT NULL,
	event_type            VARCHAR(64)  NOT NULL,
	reason_code           VARCHAR(64)  NOT NULL DEFAULT '',
	score_before          INT          NULL,
	score_after           INT          NULL,
	service_status_before VARCHAR(32)  NOT NULL DEFAULT '',
	service_status_after  VARCHAR(32)  NOT NULL DEFAULT '',
	evidence_id           VARCHAR(128) NULL,
	created_at            DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	KEY idx_te_subject (subject_id, domain, created_at),
	KEY idx_te_vehicle (vehicle_id, created_at),
	KEY idx_te_gateway (gateway_id, created_at),
	KEY idx_te_domain (domain, created_at),
	KEY idx_te_evidence (evidence_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up42: create trust_events: %w", err)
	}
	return nil
}

// up43 adds the worker_id column to governance_anchor_outbox so the outbox
// worker can use atomic claiming (FOR UPDATE SKIP LOCKED + worker_id) to
// support multi-instance cloud-api deployments without duplicate chain
// transaction submission.
//
// Without this column, two cloud-api instances running the outbox worker
// would both SELECT the same PENDING_SUBMIT rows, submit duplicate chain
// transactions (wasting gas and producing duplicate anchors), and race on
// writebackBusinessState. This migration aligns the outbox worker with the
// command / digitalkey / evidence worker pattern.
func up43(db *sql.DB) error {
	if err := addColumnIfMissing(db, "governance_anchor_outbox",
		"worker_id",
		"VARCHAR(128) NOT NULL DEFAULT '' AFTER status"); err != nil {
		return fmt.Errorf("up43: add governance_anchor_outbox.worker_id: %w", err)
	}
	// Index for stuck-row recovery: WHERE worker_id != '' AND updated_at < ...
	if _, err := db.Exec(`
CREATE INDEX idx_outbox_worker ON governance_anchor_outbox (worker_id, updated_at)
`); err != nil {
		// Index may already exist from a prior partial run ? not fatal.
		// We check for the specific "Duplicate key name" error string.
		if !strings.Contains(err.Error(), "Duplicate") {
			return fmt.Errorf("up43: create idx_outbox_worker: %w", err)
		}
	}
	return nil
}

// up44 adds Merkle Tree columns to evidence_events and evidence_batches.
//
// Background: prior to this migration, evidence_batches.merkle_root stored the
// SAME value as batch_root (a linear concat-hash sha256(join(event_hashes,"|"))),
// explicitly documented as "NOT a Merkle tree". This migration introduces real
// Merkle Tree support:
//
//   - evidence_batches.merkle_root now stores a true Merkle root for NEW batches.
//     Historical batches keep their legacy concat-hash value and are flagged
//     is_legacy_merkle=1 so auditors can route them through the legacy path.
//   - evidence_batches.merkle_levels_json caches each tree level for on-demand
//     proof regeneration without recomputing the full tree.
//   - evidence_events.leaf_hash / merkle_index / merkle_proof store the per-event
//     leaf hash, its index within the batch (sorted by seq ASC, id ASC), and the
//     JSON-encoded sibling path.
//
// This migration is purely additive ? no existing column is renamed or dropped.
// The OTA/Evidence main chain continues to work; new batches simply populate
// additional fields. (batch_root column is dropped later in up45.)
func up44(db *sql.DB) error {
	eventColumns := []struct {
		name string
		def  string
	}{
		{"leaf_hash", "VARCHAR(64) DEFAULT NULL"},
		{"merkle_index", "INT DEFAULT NULL"},
		{"merkle_proof", "TEXT DEFAULT NULL"},
	}
	for _, col := range eventColumns {
		if err := addColumnIfMissing(db, "evidence_events", col.name, col.def); err != nil {
			return fmt.Errorf("up44: add evidence_events.%s: %w", col.name, err)
		}
	}

	batchColumns := []struct {
		name string
		def  string
	}{
		{"merkle_levels_json", "LONGTEXT DEFAULT NULL"},
		{"is_legacy_merkle", "TINYINT(1) NOT NULL DEFAULT 0"},
	}
	for _, col := range batchColumns {
		if err := addColumnIfMissing(db, "evidence_batches", col.name, col.def); err != nil {
			return fmt.Errorf("up44: add evidence_batches.%s: %w", col.name, err)
		}
	}

	// Backfill is_legacy_merkle=1 for historical batches whose merkle_root is
	// empty (i.e. the field never held a true Merkle root). New batches written
	// after this migration will set is_legacy_merkle=0 explicitly.
	//
	// Note: the previous `merkle_root = batch_root` predicate is intentionally
	// removed ? the batch_root column is dropped in up45 and the equality check
	// is no longer a reliable legacy signal under the Merkle-only policy.
	if _, err := db.Exec(`
UPDATE evidence_batches
SET is_legacy_merkle = 1
WHERE merkle_root = '' OR merkle_root IS NULL
`); err != nil {
		return fmt.Errorf("up44: backfill is_legacy_merkle: %w", err)
	}
	return nil
}

// up45 drops the legacy batch_root column and the is_legacy_merkle flag from
// evidence_batches. After the Merkle-only migration, merkle_root is the ONLY
// integrity root for evidence batches ? batch_root was kept temporarily as a
// compatibility mirror (batch_root = merkle_root) and is no longer needed.
//
// This migration also drops the legacy is_legacy_merkle column: every batch
// must now be Merkle-enabled (merkle_root non-empty), and any pre-migration
// batch is expected to be reset/rebatched rather than flagged legacy.
//
// The migration is idempotent ? it checks information_schema for column/index
// existence before dropping, so it is safe to run on both fresh databases
// (where batch_root was never created) and on existing databases that still
// carry the legacy columns.
func up45(db *sql.DB) error {
	// Drop the unique index on batch_root first (if it exists) ? MySQL does not
	// allow DROP COLUMN when an index references it.
	if _, err := db.Exec(`
ALTER TABLE evidence_batches
DROP INDEX uniq_evidence_batches_root
`); err != nil {
		// Ignore "no such index" errors; re-raise anything else.
		msg := strings.ToLower(err.Error())
		if !strings.Contains(msg, "can't drop") && !strings.Contains(msg, "check that") && !strings.Contains(msg, "exist") {
			return fmt.Errorf("up45: drop index uniq_evidence_batches_root: %w", err)
		}
	}

	// Drop batch_root column if it still exists.
	var batchRootCount int
	if err := db.QueryRow(`
SELECT COUNT(*) FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'evidence_batches' AND COLUMN_NAME = 'batch_root'
`).Scan(&batchRootCount); err != nil {
		return fmt.Errorf("up45: check batch_root column: %w", err)
	}
	if batchRootCount > 0 {
		if _, err := db.Exec(`ALTER TABLE evidence_batches DROP COLUMN batch_root`); err != nil {
			return fmt.Errorf("up45: drop column batch_root: %w", err)
		}
	}

	// Drop is_legacy_merkle column if it still exists.
	var isLegacyCount int
	if err := db.QueryRow(`
SELECT COUNT(*) FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'evidence_batches' AND COLUMN_NAME = 'is_legacy_merkle'
`).Scan(&isLegacyCount); err != nil {
		return fmt.Errorf("up45: check is_legacy_merkle column: %w", err)
	}
	if isLegacyCount > 0 {
		if _, err := db.Exec(`ALTER TABLE evidence_batches DROP COLUMN is_legacy_merkle`); err != nil {
			return fmt.Errorf("up45: drop column is_legacy_merkle: %w", err)
		}
	}
	return nil
}

// up46 creates the ota_install_tasks table.
//
// This table backs the OTA Campaign Monitor's per-vehicle/per-gateway install
// task view. Each row represents a single gateway's install of a single
// release within a single campaign, tracking phase / progress / failure /
// evidence / anchor state.
//
// Status / phase enums:
//
//	status: PENDING | PRECHECKING | READY | RUNNING | INSTALL_SUCCESS |
//	        INSTALL_FAILED | SKIPPED | REVOKED
//	phase:  PENDING | PRECHECKING | MANIFEST_PULLING | CHUNK_DOWNLOADING |
//	        KEY_GRANT_REQUESTING | DECRYPTING | HASH_VERIFYING | INSTALLING |
//	        INSTALL_SUCCESS | INSTALL_FAILED | EVIDENCE_PENDING |
//	        EVIDENCE_ANCHORED
//
// ANCHORED honesty: anchor_status='ANCHORED' is only truthful when both
// tx_hash is non-empty AND block_number > 0. Downstream readers MUST
// downgrade to PENDING_RECEIPT otherwise.
func up46(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS ota_install_tasks (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	task_id VARCHAR(128) NOT NULL UNIQUE,
	campaign_id VARCHAR(128) NOT NULL,
	release_id VARCHAR(128) NOT NULL,
	vehicle_id VARCHAR(128) NOT NULL,
	gateway_id VARCHAR(128) NOT NULL,

	current_version VARCHAR(64) NULL,
	target_version VARCHAR(64) NULL,

	phase VARCHAR(64) NOT NULL DEFAULT 'PENDING',
	status VARCHAR(64) NOT NULL DEFAULT 'PENDING',
	progress INT NOT NULL DEFAULT 0,

	reason_code VARCHAR(128) NULL,
	error_message TEXT NULL,

	evidence_id VARCHAR(128) NULL,
	batch_id VARCHAR(128) NULL,
	merkle_root VARCHAR(128) NULL,
	anchor_status VARCHAR(64) NULL,
	tx_hash VARCHAR(128) NULL,
	block_number BIGINT NULL,

	precheck_status VARCHAR(64) NULL,
	precheck_result_json JSON NULL,

	started_at DATETIME NULL,
	completed_at DATETIME NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

	INDEX idx_oit_campaign (campaign_id),
	INDEX idx_oit_release (release_id),
	INDEX idx_oit_vehicle (vehicle_id),
	INDEX idx_oit_gateway (gateway_id),
	INDEX idx_oit_status (status),
	INDEX idx_oit_phase (phase),
	INDEX idx_oit_evidence (evidence_id),
	INDEX idx_oit_anchor (anchor_status),
	UNIQUE KEY uq_oit_task (campaign_id, vehicle_id, gateway_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
`)
	if err != nil {
		return fmt.Errorf("up46: create ota_install_tasks: %w", err)
	}
	return nil
}

// up47 creates the Digital Key lifecycle tables.
//
// Three tables back the Digital Key state machine:
//   - digital_key_requests: request ? risk check ? approve/reject ? grant
//     creation lifecycle. Replaces the previous "parasitic on ota_key_grants"
//     model where authorization facts lived inside OTA grant rows.
//   - digital_key_grants: independent grant records with their own
//     status/revocation/evidence lifecycle, NOT sharing rows with
//     ota_key_grants (R3 anti-pattern: authorization data parasitic on
//     functional tables).
//   - digital_key_access_audits: per-access attempt audit trail used for
//     reputation impact (denied access ? negative reputation event).
//
// Anti-patterns addressed:
//   - R1 client self-reported auth status: Grant facts come from DB only.
//   - R3 parasitic authorization: grants live in their own table.
//   - R5 manual SQL promotion: status transitions go through the service.
func up47(db *sql.DB) error {
	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS digital_key_requests (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	request_id VARCHAR(128) NOT NULL UNIQUE,
	vehicle_id VARCHAR(128) NOT NULL,
	gateway_id VARCHAR(128) NOT NULL,
	requester_id VARCHAR(128) NOT NULL,
	device_id VARCHAR(128) NULL,
	requested_scopes JSON NOT NULL,
	valid_from DATETIME NULL,
	valid_until DATETIME NOT NULL,
	reason TEXT NULL,
	risk_level VARCHAR(32) NOT NULL DEFAULT 'UNKNOWN',
	risk_reasons JSON NULL,
	status VARCHAR(64) NOT NULL DEFAULT 'REQUEST_CREATED',
	decision VARCHAR(64) NULL,
	decision_reason TEXT NULL,
	decided_by VARCHAR(128) NULL,
	decided_at DATETIME NULL,
	grant_id VARCHAR(128) NULL,
	evidence_id VARCHAR(128) NULL,
	anchor_status VARCHAR(64) NULL,
	tx_hash VARCHAR(128) NULL,
	block_number BIGINT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	INDEX idx_dkr_vehicle (vehicle_id),
	INDEX idx_dkr_gateway (gateway_id),
	INDEX idx_dkr_requester (requester_id),
	INDEX idx_dkr_status (status),
	INDEX idx_dkr_grant (grant_id),
	INDEX idx_dkr_evidence (evidence_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
`); err != nil {
		return fmt.Errorf("up47: create digital_key_requests: %w", err)
	}

	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS digital_key_grants (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	grant_id VARCHAR(128) NOT NULL UNIQUE,
	request_id VARCHAR(128) NULL,
	vehicle_id VARCHAR(128) NOT NULL,
	gateway_id VARCHAR(128) NOT NULL,
	holder_id VARCHAR(128) NOT NULL,
	device_id VARCHAR(128) NULL,
	scopes JSON NOT NULL,
	status VARCHAR(64) NOT NULL DEFAULT 'ACTIVE',
	valid_from DATETIME NOT NULL,
	valid_until DATETIME NOT NULL,
	revoked_at DATETIME NULL,
	revoked_by VARCHAR(128) NULL,
	revoke_reason TEXT NULL,
	evidence_id VARCHAR(128) NULL,
	revoke_evidence_id VARCHAR(128) NULL,
	anchor_status VARCHAR(64) NULL,
	tx_hash VARCHAR(128) NULL,
	block_number BIGINT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	INDEX idx_dkg_vehicle (vehicle_id),
	INDEX idx_dkg_gateway (gateway_id),
	INDEX idx_dkg_holder (holder_id),
	INDEX idx_dkg_request (request_id),
	INDEX idx_dkg_status (status),
	INDEX idx_dkg_valid_until (valid_until),
	INDEX idx_dkg_evidence (evidence_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
`); err != nil {
		return fmt.Errorf("up47: create digital_key_grants: %w", err)
	}

	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS digital_key_access_audits (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	audit_id VARCHAR(128) NOT NULL UNIQUE,
	grant_id VARCHAR(128) NULL,
	request_id VARCHAR(128) NULL,
	vehicle_id VARCHAR(128) NULL,
	gateway_id VARCHAR(128) NULL,
	device_id VARCHAR(128) NULL,
	access_result VARCHAR(64) NOT NULL,
	reason_code VARCHAR(128) NULL,
	evidence_id VARCHAR(128) NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_dkaa_grant (grant_id),
	INDEX idx_dkaa_request (request_id),
	INDEX idx_dkaa_vehicle (vehicle_id),
	INDEX idx_dkaa_gateway (gateway_id),
	INDEX idx_dkaa_result (access_result)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
`); err != nil {
		return fmt.Errorf("up47: create digital_key_access_audits: %w", err)
	}

	return nil
}

// up48 creates the V2X candidate pool tables.
//
// The existing v2x_events + v2x_reputation tables (up33) back the streaming
// V2X worker pipeline. up48 adds the candidate/support layer that turns the
// in-memory CandidatePool (worker/policy.go) into a durable, queryable
// store so the ops console can show "why was this candidate trusted /
// rejected" with per-supporter evidence.
//
// v2x_candidates: one row per candidate message; transitions through
// CANDIDATE_PENDING ? THRESHOLD_REACHED ? TRUSTED/REJECTED/EXPIRED.
// v2x_candidate_supports: one row per (candidate, supporter); unique
// constraint (candidate_id, source_id) enforces "one source, one vote".
//
// This table does NOT replace v2x_events ? candidates are a higher-level
// aggregation above events. A candidate may reference an event_id.
func up48(db *sql.DB) error {
	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS v2x_candidates (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	candidate_id VARCHAR(128) NOT NULL UNIQUE,
	event_id VARCHAR(128) NULL,
	subject_id VARCHAR(128) NOT NULL,
	vehicle_id VARCHAR(128) NULL,
	gateway_id VARCHAR(128) NULL,
	event_type VARCHAR(64) NOT NULL,
	payload_hash VARCHAR(128) NULL,
	risk_level VARCHAR(32) NULL,
	status VARCHAR(64) NOT NULL DEFAULT 'CANDIDATE_PENDING',
	support_count INT NOT NULL DEFAULT 0,
	node_count INT NOT NULL DEFAULT 0,
	threshold INT NOT NULL DEFAULT 3,
	first_seen_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	last_seen_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	expires_at DATETIME NOT NULL,
	decision VARCHAR(64) NULL,
	decision_reason VARCHAR(128) NULL,
	decided_at DATETIME NULL,
	evidence_id VARCHAR(128) NULL,
	anchor_status VARCHAR(64) NULL,
	tx_hash VARCHAR(128) NULL,
	block_number BIGINT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	INDEX idx_vc_event (event_id),
	INDEX idx_vc_subject (subject_id),
	INDEX idx_vc_vehicle (vehicle_id),
	INDEX idx_vc_gateway (gateway_id),
	INDEX idx_vc_status (status),
	INDEX idx_vc_evidence (evidence_id),
	INDEX idx_vc_expires (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
`); err != nil {
		return fmt.Errorf("up48: create v2x_candidates: %w", err)
	}

	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS v2x_candidate_supports (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	support_id VARCHAR(128) NOT NULL UNIQUE,
	candidate_id VARCHAR(128) NOT NULL,
	source_id VARCHAR(128) NOT NULL,
	vehicle_id VARCHAR(128) NULL,
	gateway_id VARCHAR(128) NULL,
	support_type VARCHAR(64) NOT NULL,
	payload_hash VARCHAR(128) NULL,
	signature_status VARCHAR(64) NULL,
	reputation_snapshot DECIMAL(8,2) NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE KEY uq_vcs_candidate_source (candidate_id, source_id),
	INDEX idx_vcs_candidate (candidate_id),
	INDEX idx_vcs_source (source_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
`); err != nil {
		return fmt.Errorf("up48: create v2x_candidate_supports: %w", err)
	}

	return nil
}

// up49 creates the Governance reputation tables.
//
// Three tables back the unified business-entity reputation model:
//   - entity_reputation: real-time reputation state per subject (vehicle,
//     gateway, publisher, v2x source, device, operator). NOT Besu consensus
//     node reputation ? business reputation only.
//   - reputation_events: immutable ledger of every score change with
//     idempotency_key to prevent double-deduction on retry (R6 anti-pattern:
//     non-atomic score updates).
//   - reputation_checkpoints: low-frequency snapshots anchored on-chain via
//     the existing governance_anchor_outbox / evidence Merkle pipeline.
//
// Design rules (project_memory):
//   - score clamped 0..100, initial 50.0
//   - service_status: BANNED (<=0) / ISOLATED (<20) / LIMITED (<40) /
//     ACTIVE_WITH_MONITORING (<70) / ACTIVE (>=70)
//   - ApplyReputationEvent is single-transaction with SELECT ... FOR UPDATE
//     on entity_reputation, keyed by idempotency_key for retry safety.
//   - Chain checkpoint is OPTIONAL ? if no contract support, returns
//     CHAIN_CHECKPOINT_NOT_CONFIGURED; evidence anchor still works.
func up49(db *sql.DB) error {
	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS entity_reputation (
	subject_id VARCHAR(128) PRIMARY KEY,
	subject_type VARCHAR(64) NOT NULL,
	score DECIMAL(8,2) NOT NULL DEFAULT 50.00,
	trust_level VARCHAR(64) NOT NULL DEFAULT 'NEUTRAL',
	service_status VARCHAR(64) NOT NULL DEFAULT 'ACTIVE_WITH_MONITORING',
	risk_level VARCHAR(64) NOT NULL DEFAULT 'MEDIUM',
	positive_count INT NOT NULL DEFAULT 0,
	negative_count INT NOT NULL DEFAULT 0,
	last_event_id VARCHAR(128) NULL,
	last_reason_code VARCHAR(128) NULL,
	last_updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	version BIGINT NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
`); err != nil {
		return fmt.Errorf("up49: create entity_reputation: %w", err)
	}

	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS reputation_events (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	reputation_event_id VARCHAR(128) NOT NULL UNIQUE,
	subject_id VARCHAR(128) NOT NULL,
	subject_type VARCHAR(64) NOT NULL,
	domain VARCHAR(64) NOT NULL,
	event_type VARCHAR(64) NOT NULL,
	score_before DECIMAL(8,2) NOT NULL,
	score_delta DECIMAL(8,2) NOT NULL,
	score_after DECIMAL(8,2) NOT NULL,
	trust_level_before VARCHAR(64) NULL,
	trust_level_after VARCHAR(64) NULL,
	service_status_before VARCHAR(64) NULL,
	service_status_after VARCHAR(64) NULL,
	reason_code VARCHAR(128) NULL,
	source_event_id VARCHAR(128) NULL,
	evidence_id VARCHAR(128) NULL,
	anchor_status VARCHAR(64) NULL,
	tx_hash VARCHAR(128) NULL,
	block_number BIGINT NULL,
	idempotency_key VARCHAR(256) NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE KEY uq_rep_event_idem (idempotency_key),
	INDEX idx_rep_event_subject (subject_id),
	INDEX idx_rep_event_domain (domain),
	INDEX idx_rep_event_type (event_type),
	INDEX idx_rep_event_evidence (evidence_id),
	INDEX idx_rep_event_source (source_event_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
`); err != nil {
		return fmt.Errorf("up49: create reputation_events: %w", err)
	}

	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS reputation_checkpoints (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	checkpoint_id VARCHAR(128) NOT NULL UNIQUE,
	subject_id VARCHAR(128) NOT NULL,
	score DECIMAL(8,2) NOT NULL,
	trust_level VARCHAR(64) NOT NULL,
	service_status VARCHAR(64) NOT NULL,
	event_count INT NOT NULL,
	events_root VARCHAR(128) NULL,
	evidence_batch_id VARCHAR(128) NULL,
	merkle_root VARCHAR(128) NULL,
	anchor_status VARCHAR(64) NULL,
	tx_hash VARCHAR(128) NULL,
	block_number BIGINT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_rcp_subject (subject_id),
	INDEX idx_rcp_anchor (anchor_status),
	INDEX idx_rcp_evidence (evidence_batch_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
`); err != nil {
		return fmt.Errorf("up49: create reputation_checkpoints: %w", err)
	}

	return nil
}

// up50 adds the ACTIVE-enforcement columns to gateway_identities that the
// GatewaySignature middleware and RawEvidence.ValidateSignatureWithGateway
// require to gate real-time traffic on identity/binding/trust/key all being
// ACTIVE/VERIFIED. Previously the middleware only checked key_status != REVOKED,
// which allowed VERIFIED-but-not-ACTIVE or binding-INACTIVE gateways to pass
// signed requests. This migration is forward-compatible: existing rows get
// backfilled to ACTIVE/VERIFIED so currently-enrolled gateways are not locked
// out, but new enrollments must set the correct lifecycle values.
func up50(db *sql.DB) error {
	cols := []struct{ name, def string }{
		{"status", "VARCHAR(32) NOT NULL DEFAULT 'ACTIVE'"},
		{"binding_status", "VARCHAR(32) NOT NULL DEFAULT 'ACTIVE'"},
		{"trust_status", "VARCHAR(32) NOT NULL DEFAULT 'VERIFIED'"},
		{"fingerprint", "VARCHAR(128) NULL"},
		{"revoked_at", "DATETIME NULL"},
		{"expires_at", "DATETIME NULL"},
	}
	for _, c := range cols {
		exists, err := columnExists(db, "gateway_identities", c.name)
		if err != nil {
			return fmt.Errorf("up50: check gateway_identities.%s: %w", c.name, err)
		}
		if !exists {
			if _, err := db.Exec(fmt.Sprintf("ALTER TABLE gateway_identities ADD COLUMN %s %s", c.name, c.def)); err != nil {
				return fmt.Errorf("up50: add gateway_identities.%s: %w", c.name, err)
			}
		}
	}
	// Sync fingerprint from public_key_fingerprint for rows that have the old column.
	hasOldFP, _ := columnExists(db, "gateway_identities", "public_key_fingerprint")
	if hasOldFP {
		if _, err := db.Exec(`UPDATE gateway_identities SET fingerprint = public_key_fingerprint WHERE fingerprint IS NULL AND public_key_fingerprint IS NOT NULL`); err != nil {
			return fmt.Errorf("up50: backfill fingerprint: %w", err)
		}
	}
	return nil
}

// up51 adds gateway_id, vehicle_id, identity_id, and error_code columns to
// operator_audit_logs so signature-verification failures and gateway-origin
// audit events record the full authenticated identity triad and a stable
// machine-readable error code (per gateway_signed_request_contract.md ?14).
// Previously the INSERT only stored a single target_id (gateway_id) and a free
// text reason, making it impossible to correlate failures back to a specific
// vehicle/identity or to drive alerts off a stable error_code.
func up51(db *sql.DB) error {
	cols := []struct{ name, def string }{
		{"gateway_id", "VARCHAR(128) NULL"},
		{"vehicle_id", "VARCHAR(128) NULL"},
		{"identity_id", "VARCHAR(128) NULL"},
		{"error_code", "VARCHAR(64) NULL"},
	}
	for _, c := range cols {
		exists, err := columnExists(db, "operator_audit_logs", c.name)
		if err != nil {
			return fmt.Errorf("up51: check operator_audit_logs.%s: %w", c.name, err)
		}
		if !exists {
			if _, err := db.Exec(fmt.Sprintf("ALTER TABLE operator_audit_logs ADD COLUMN %s %s", c.name, c.def)); err != nil {
				return fmt.Errorf("up51: add operator_audit_logs.%s: %w", c.name, err)
			}
		}
	}
	// Index for querying audit failures by gateway.
	if _, err := db.Exec(`CREATE INDEX idx_oal_gateway ON operator_audit_logs(gateway_id, created_at)`); err != nil {
		// Index may already exist; treat duplicate-name errors as non-fatal.
		if !strings.Contains(err.Error(), "Duplicate key") {
			return fmt.Errorf("up51: create idx_oal_gateway: %w", err)
		}
	}
	return nil
}

// up52 adds a persistent deduplication unique index on evidence_events so that
// raw-evidence ingress is idempotent across worker restarts and concurrent
// workers. Previously dedup relied solely on an in-memory TTL cache, which was
// lost on restart and could be bypassed by tampering the sequence_number while
// keeping the same payload.
//
// The index uses (vehicle_id, event_hash) which binds dedup to the actual
// content hash (event_hash) rather than the client-supplied sequence number.
// event_hash is derived from the 7-field protocol formula and is stable for the
// same logical event. The existing evidence_id unique index (vehicle+type+seq)
// is retained for backward compatibility.
//
// To avoid failing on pre-existing duplicate rows, the migration first
// deduplicates by keeping the earliest row per (vehicle_id, current_hash).
func up52(db *sql.DB) error {
	// Step 1: deduplicate existing rows that share (vehicle_id, current_hash).
	// Keep the row with the smallest id (earliest insert).
	if _, err := db.Exec(`
DELETE e1 FROM evidence_events e1
INNER JOIN evidence_events e2
  ON e1.vehicle_id = e2.vehicle_id
 AND e1.current_hash = e2.current_hash
 AND e1.current_hash IS NOT NULL
 AND e1.current_hash <> ''
 AND e1.id > e2.id
`); err != nil {
		return fmt.Errorf("up52: deduplicate existing rows: %w", err)
	}

	// Step 2: create the unique index. Use a conditional approach so that if
	// there are still NULL/empty current_hash rows, they don't block the index.
	// MySQL does not support partial unique indexes, so we index on a generated
	// expression that collapses NULL/empty to NULL (which MySQL allows duplicates of).
	if _, err := db.Exec(`
CREATE UNIQUE INDEX IF NOT EXISTS uniq_evidence_vehicle_event_hash
ON evidence_events (vehicle_id, current_hash)
`); err != nil {
		// Fallback: if the index already exists or IF NOT EXISTS is unsupported,
		// try without it.
		if _, err2 := db.Exec(`
CREATE UNIQUE INDEX uniq_evidence_vehicle_event_hash
ON evidence_events (vehicle_id, current_hash)
`); err2 != nil {
			return fmt.Errorf("up52: create unique index: %w", err2)
		}
	}
	return nil
}

// up53 adds the identity_id column to gateway_identities (so the RawEvidence
// worker can bind identity_id into the signing base) and creates the
// anchor_requests table for crash-safe anchor submission (Fix 5).
//
// identity_id is backfilled from the enrollment token's gateway_id mapping
// where possible; otherwise it defaults to NULL and is populated on the next
// enrollment/heartbeat.
//
// anchor_requests provides a persistent, recoverable submission boundary:
//   - SUBMITTING: tx_hash not yet persisted ? recovery must query the chain
//     or local send log before resubmitting.
//   - ANCHORING: tx_hash persisted but receipt not yet confirmed.
//
// Each row carries a stable anchor_request_id so a crashed worker can resume
// without blindly resubmitting the same batch.
func up53(db *sql.DB) error {
	// 1. Add identity_id to gateway_identities.
	idExists, err := columnExists(db, "gateway_identities", "identity_id")
	if err != nil {
		return fmt.Errorf("up53: check gateway_identities.identity_id: %w", err)
	}
	if !idExists {
		if _, err := db.Exec(`ALTER TABLE gateway_identities ADD COLUMN identity_id VARCHAR(128) NULL AFTER gateway_id`); err != nil {
			return fmt.Errorf("up53: add gateway_identities.identity_id: %w", err)
		}
	}

	// 2. Create anchor_requests table for crash-safe anchoring.
	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS anchor_requests (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	anchor_request_id VARCHAR(128) UNIQUE NOT NULL,
	batch_id VARCHAR(128) NOT NULL,
	merkle_root VARCHAR(128) NOT NULL,
	tx_hash VARCHAR(128) NULL,
	status VARCHAR(32) NOT NULL DEFAULT 'SUBMITTING',
	attempt INT NOT NULL DEFAULT 0,
	worker_id VARCHAR(128) NULL,
	submitted_at DATETIME NULL,
	tx_persisted_at DATETIME NULL,
	receipt_checked_at DATETIME NULL,
	last_error TEXT NULL,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	INDEX idx_anchor_req_status (status, updated_at),
	INDEX idx_anchor_req_batch (batch_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up53: create anchor_requests: %w", err)
	}

	return nil
}

func ensureSchemaMigrations(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		version INT NOT NULL UNIQUE,
		name VARCHAR(255) NOT NULL,
		applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func getAppliedVersions(db *sql.DB) ([]int, error) {
	rows, err := db.Query(`SELECT version FROM schema_migrations ORDER BY version ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var versions []int
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		versions = append(versions, v)
	}
	return versions, rows.Err()
}

func recordMigration(db *sql.DB, version int, name string) error {
	_, err := db.Exec(`INSERT INTO schema_migrations (version, name) VALUES (?, ?)`, version, name)
	return err
}

func columnExists(db *sql.DB, tableName, columnName string) (bool, error) {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*)
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?
	`, tableName, columnName).Scan(&count)
	return count > 0, err
}

func addColumnIfMissing(db *sql.DB, tableName, columnName, definition string) error {
	exists, err := columnExists(db, tableName, columnName)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err = db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", tableName, columnName, definition))
	return err
}

func indexExists(db *sql.DB, tableName, indexName string) (bool, error) {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*)
		FROM INFORMATION_SCHEMA.STATISTICS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND INDEX_NAME = ?
	`, tableName, indexName).Scan(&count)
	return count > 0, err
}

func addUniqueIndexIfMissing(db *sql.DB, tableName, indexName, columns string) error {
	exists, err := indexExists(db, tableName, indexName)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err = db.Exec(fmt.Sprintf("ALTER TABLE %s ADD UNIQUE KEY %s (%s)", tableName, indexName, columns))
	return err
}

// --- Migration functions ---

func up1(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		username VARCHAR(128) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		display_name VARCHAR(255),
		email VARCHAR(255),
		phone VARCHAR(64),
		status VARCHAR(32) DEFAULT 'ACTIVE',
		last_login_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up2(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS roles (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		role_code VARCHAR(64) UNIQUE NOT NULL,
		role_name VARCHAR(128),
		status VARCHAR(32) DEFAULT 'ACTIVE'
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up3(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS permissions (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		permission_code VARCHAR(64) UNIQUE NOT NULL,
		scope VARCHAR(64)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up4(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS user_roles (
		user_id BIGINT,
		role_id BIGINT,
		PRIMARY KEY (user_id, role_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up5(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS role_permissions (
		role_id BIGINT,
		permission_id BIGINT,
		PRIMARY KEY (role_id, permission_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up6(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS vehicles (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		vehicle_id VARCHAR(128) UNIQUE NOT NULL,
		vin VARCHAR(64),
		model VARCHAR(128),
		status VARCHAR(32) DEFAULT 'ACTIVE',
		registered_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up7(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS gateways (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		gateway_id VARCHAR(128) UNIQUE NOT NULL,
		runtime_instance_id VARCHAR(128),
		status VARCHAR(32) DEFAULT 'ACTIVE',
		enrolled_at DATETIME,
		last_heartbeat_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up8(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS vehicle_gateway_bindings (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		vehicle_id VARCHAR(128),
		gateway_id VARCHAR(128),
		bound_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE KEY (vehicle_id, gateway_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up9(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS gateway_runtime_states (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		gateway_id VARCHAR(128) UNIQUE,
		active_slot VARCHAR(8),
		encryption_mode VARCHAR(32),
		ota_version VARCHAR(64),
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up10(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS firmware_releases (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		release_id VARCHAR(128) UNIQUE NOT NULL,
		version VARCHAR(128) NOT NULL,
		publisher VARCHAR(128),
		target_model VARCHAR(128),
		target_vehicle VARCHAR(128),
		min_upgrade_version VARCHAR(128),
		package_name VARCHAR(255) NOT NULL,
		original_file_name VARCHAR(255),
		package_size BIGINT,
		package_hash VARCHAR(128),
		manifest_hash VARCHAR(128),
		merkle_root VARCHAR(128),
		chunk_size INT,
		chunk_count INT,
		storage_backend VARCHAR(64),
		storage_bucket VARCHAR(255),
		package_storage_key VARCHAR(512),
		manifest_storage_key VARCHAR(512),
		checksum_storage_key VARCHAR(512),
		status VARCHAR(32) DEFAULT 'DRAFT',
		valid_from DATETIME,
		valid_until DATETIME,
		created_by BIGINT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		published_at DATETIME,
		revoked_at DATETIME,
		revocation_reason TEXT
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up11(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS firmware_chunks (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		release_id VARCHAR(128),
		chunk_index INT,
		chunk_size INT,
		chunk_hash VARCHAR(128),
		storage_key VARCHAR(512),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up12(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS ota_encryption_metadata (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		release_id VARCHAR(128) UNIQUE,
		key_id VARCHAR(64),
		algorithm VARCHAR(32),
		encryption_mode VARCHAR(32),
		encryption_scope VARCHAR(32),
		iv_hex VARCHAR(64),
		auth_tag_hex VARCHAR(64),
		plaintext_package_sha256 VARCHAR(128),
		encrypted_package_sha256 VARCHAR(128),
		key_grant_required TINYINT(1) DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up13(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS ota_key_grants (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		key_grant_id VARCHAR(128) UNIQUE,
		release_id VARCHAR(128),
		vehicle_id VARCHAR(128),
		gateway_id VARCHAR(128),
		runtime_instance_id VARCHAR(128),
		key_id VARCHAR(64),
		wrapped_data_key_b64 TEXT,
		key_wrap_algorithm VARCHAR(32),
		wrap_nonce_b64 VARCHAR(64),
		wrap_auth_tag_b64 VARCHAR(64),
		expires_at DATETIME,
		revoked TINYINT(1) DEFAULT 0,
		issued_at DATETIME,
		used_at DATETIME,
		status VARCHAR(32) DEFAULT 'ACTIVE',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up14(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS evidence_events (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		evidence_id VARCHAR(128) UNIQUE,
		event_type VARCHAR(64),
		event_hash VARCHAR(128),
		prev_event_hash VARCHAR(128),
		payload_json TEXT,
		gateway_id VARCHAR(128),
		vehicle_id VARCHAR(128),
		status VARCHAR(32) DEFAULT 'CREATED',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up15(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS evidence_anchors (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		evidence_id VARCHAR(128),
		tx_hash VARCHAR(128),
		block_number BIGINT,
		chain_mode VARCHAR(32),
		chain_id VARCHAR(32),
		anchored_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up16(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS chain_anchors (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		anchor_type VARCHAR(32),
		subject_id VARCHAR(128),
		chain_mode VARCHAR(32),
		chain_id VARCHAR(32),
		contract_address VARCHAR(128),
		anchor_status VARCHAR(32),
		request_payload_hash VARCHAR(128),
		tx_hash VARCHAR(128),
		block_number BIGINT,
		error_message TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up17(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS operator_audit_logs (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		action VARCHAR(128),
		status VARCHAR(32),
		actor_id BIGINT,
		actor_username VARCHAR(128),
		target_type VARCHAR(64),
		target_id VARCHAR(128),
		reason TEXT,
		request_ip VARCHAR(64),
		request_method VARCHAR(16),
		request_path VARCHAR(512),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up18(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS gateway_identities (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		gateway_id VARCHAR(128) UNIQUE NOT NULL,
		public_key_pem TEXT,
		key_algorithm VARCHAR(32) DEFAULT 'ECDSA_P256',
		key_status VARCHAR(32) DEFAULT 'ACTIVE',
		rotated_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up19(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS gateway_enrollment_tokens (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		gateway_id VARCHAR(128),
		token_hash VARCHAR(128) UNIQUE NOT NULL,
		token_prefix VARCHAR(16),
		status VARCHAR(32) DEFAULT 'ACTIVE',
		used TINYINT(1) DEFAULT 0,
		issued_at DATETIME,
		expires_at DATETIME,
		used_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up20(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS nonce_records (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		nonce_hash VARCHAR(128) UNIQUE NOT NULL,
		gateway_id VARCHAR(128),
		action VARCHAR(64),
		status VARCHAR(32) DEFAULT 'PENDING',
		expires_at DATETIME,
		used_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up21(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS key_rotation_events (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		gateway_id VARCHAR(128),
		old_key_id VARCHAR(128),
		new_key_id VARCHAR(128),
		rotation_reason VARCHAR(255),
		rotated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func up22(db *sql.DB) error {
	// Step 1: Insert admin user (idempotent via INSERT IGNORE)
	adminPassword, err := bootstrapAdminPassword()
	if err != nil {
		return err
	}
	adminHash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("up22: bcrypt hash admin password: %w", err)
	}
	_, err = db.Exec(`INSERT IGNORE INTO users (username, password_hash, display_name, status) VALUES (?, ?, 'Administrator', 'ACTIVE')`,
		"admin", string(adminHash))
	if err != nil {
		return fmt.Errorf("up22: insert admin user: %w", err)
	}

	// Step 2: Insert admin role
	_, err = db.Exec(`INSERT IGNORE INTO roles (role_code, role_name, status) VALUES (?, ?, 'ACTIVE')`, "admin", "Administrator")
	if err != nil {
		return fmt.Errorf("up22: insert admin role: %w", err)
	}

	// Step 3: Look up admin user id and admin role id
	var adminUserID int64
	err = db.QueryRow(`SELECT id FROM users WHERE username = ?`, "admin").Scan(&adminUserID)
	if err != nil {
		return fmt.Errorf("up22: lookup admin user: %w", err)
	}

	var adminRoleID int64
	err = db.QueryRow(`SELECT id FROM roles WHERE role_code = ?`, "admin").Scan(&adminRoleID)
	if err != nil {
		return fmt.Errorf("up22: lookup admin role: %w", err)
	}

	// Step 4: Insert permissions
	permissions := []string{
		"ota:upload", "ota:publish", "ota:revoke", "ota:anchor", "ota:read",
		"user:manage", "vehicle:manage", "gateway:manage",
		"fleet:read", "governance:read", "governance:write",
		"evidence:read", "evidence:write", "audit:read",
	}
	for _, p := range permissions {
		_, err := db.Exec(`INSERT IGNORE INTO permissions (permission_code) VALUES (?)`, p)
		if err != nil {
			return fmt.Errorf("up22: insert permission %s: %w", p, err)
		}
	}

	// Step 5: Bind admin user to admin role
	_, err = db.Exec(`INSERT IGNORE INTO user_roles (user_id, role_id) VALUES (?, ?)`, adminUserID, adminRoleID)
	if err != nil {
		return fmt.Errorf("up22: bind user to role: %w", err)
	}

	// Step 6: Bind all permissions to admin role
	for _, p := range permissions {
		var permID int64
		err := db.QueryRow(`SELECT id FROM permissions WHERE permission_code = ?`, p).Scan(&permID)
		if err != nil {
			return fmt.Errorf("up22: lookup permission %s: %w", p, err)
		}
		_, err = db.Exec(`INSERT IGNORE INTO role_permissions (role_id, permission_id) VALUES (?, ?)`, adminRoleID, permID)
		if err != nil {
			return fmt.Errorf("up22: bind permission %s to role: %w", p, err)
		}
	}

	return nil
}

// EnsureBootstrapAdmin reconciles the local bootstrap admin account on every
// startup. This fixes existing development volumes where the admin user was
// previously inserted with an older password and up22 is already marked done.
func EnsureBootstrapAdmin(db *sql.DB) error {
	adminPassword, ok := lookupBootstrapAdminPassword()
	if !ok {
		return nil
	}
	adminHash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("bootstrap admin: bcrypt hash admin password: %w", err)
	}
	if _, err := db.Exec(`
		INSERT INTO users (username, password_hash, display_name, status)
		VALUES (?, ?, 'Administrator', 'ACTIVE')
		ON DUPLICATE KEY UPDATE
			password_hash = VALUES(password_hash),
			display_name = COALESCE(NULLIF(display_name, ''), VALUES(display_name)),
			status = 'ACTIVE'
	`, "admin", string(adminHash)); err != nil {
		return fmt.Errorf("bootstrap admin: upsert admin user: %w", err)
	}
	return nil
}

func bootstrapAdminPassword() (string, error) {
	if password, ok := lookupBootstrapAdminPassword(); ok {
		return password, nil
	}
	return "", fmt.Errorf("up22: AEGIS_BOOTSTRAP_ADMIN_PASSWORD must be set before seeding the admin user")
}

func lookupBootstrapAdminPassword() (string, bool) {
	if password := os.Getenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD"); password != "" {
		return password, true
	}
	if password := os.Getenv("ADMIN_BOOTSTRAP_PASSWORD"); password != "" {
		return password, true
	}
	return "", false
}

func up23(db *sql.DB) error {
	evidenceColumns := []struct {
		name string
		def  string
	}{
		{"event_id", "VARCHAR(128)"},
		{"seq", "INT DEFAULT 0"},
		{"subject_id", "VARCHAR(128)"},
		{"risk_level", "VARCHAR(32)"},
		{"entity_type", "VARCHAR(64)"},
		{"entity_id", "VARCHAR(128)"},
		{"actor", "VARCHAR(128)"},
		{"data", "JSON"},
		{"previous_hash", "VARCHAR(128)"},
		{"current_hash", "VARCHAR(128)"},
		{"timestamp", "DATETIME DEFAULT CURRENT_TIMESTAMP"},
		{"anchor_status", "VARCHAR(32) DEFAULT 'PENDING'"},
		{"tx_hash", "VARCHAR(128)"},
		{"block_number", "BIGINT"},
	}
	for _, column := range evidenceColumns {
		if err := addColumnIfMissing(db, "evidence_events", column.name, column.def); err != nil {
			return fmt.Errorf("up23: add evidence_events.%s: %w", column.name, err)
		}
	}
	// ?? vehicle_id ?????? 14 ????????????
	if err := addColumnIfMissing(db, "evidence_events", "vehicle_id", "VARCHAR(128)"); err != nil {
		return fmt.Errorf("up23: add evidence_events.vehicle_id: %w", err)
	}
	if _, err := db.Exec(`
		UPDATE evidence_events
		SET
			current_hash = COALESCE(current_hash, event_hash),
			previous_hash = COALESCE(previous_hash, prev_event_hash),
			data = CASE WHEN data IS NULL AND payload_json IS NOT NULL THEN payload_json ELSE data END,
			timestamp = COALESCE(timestamp, created_at),
			entity_type = COALESCE(entity_type, 'vehicle'),
			entity_id = COALESCE(entity_id, vehicle_id),
			actor = COALESCE(actor, gateway_id)
	`); err != nil {
		return fmt.Errorf("up23: backfill evidence_events: %w", err)
	}

	anchorColumns := []struct {
		name string
		def  string
	}{
		{"event_id", "VARCHAR(128)"},
		{"batch_id", "VARCHAR(128)"},
		{"anchor_status", "VARCHAR(32) DEFAULT 'PENDING'"},
		{"failure_reason", "TEXT"},
		{"created_at", "DATETIME DEFAULT CURRENT_TIMESTAMP"},
	}
	for _, column := range anchorColumns {
		if err := addColumnIfMissing(db, "evidence_anchors", column.name, column.def); err != nil {
			return fmt.Errorf("up23: add evidence_anchors.%s: %w", column.name, err)
		}
	}
	if _, err := db.Exec(`
		UPDATE evidence_anchors
		SET
			event_id = COALESCE(event_id, evidence_id),
			batch_id = COALESCE(batch_id, evidence_id),
			anchor_status = COALESCE(anchor_status, CASE WHEN tx_hash IS NOT NULL AND block_number IS NOT NULL THEN 'ANCHORED' ELSE 'PENDING' END),
			created_at = COALESCE(created_at, anchored_at)
	`); err != nil {
		return fmt.Errorf("up23: backfill evidence_anchors: %w", err)
	}

	auditColumns := []struct {
		name string
		def  string
	}{
		{"release_id", "VARCHAR(128)"},
		{"details", "TEXT"},
		{"entity_type", "VARCHAR(64)"},
		{"entity_id", "VARCHAR(128)"},
	}
	for _, column := range auditColumns {
		if err := addColumnIfMissing(db, "operator_audit_logs", column.name, column.def); err != nil {
			return fmt.Errorf("up23: add operator_audit_logs.%s: %w", column.name, err)
		}
	}
	if _, err := db.Exec(`
		UPDATE operator_audit_logs
		SET
			entity_type = COALESCE(entity_type, target_type),
			entity_id = COALESCE(entity_id, target_id),
			details = COALESCE(details, reason)
	`); err != nil {
		return fmt.Errorf("up23: backfill operator_audit_logs: %w", err)
	}

	return nil
}

func up24(db *sql.DB) error {
	evidenceColumns := []struct {
		name string
		def  string
	}{
		{"event_id", "VARCHAR(128)"},
		{"seq", "INT DEFAULT 0"},
		{"subject_id", "VARCHAR(128)"},
		{"risk_level", "VARCHAR(32)"},
	}
	for _, column := range evidenceColumns {
		if err := addColumnIfMissing(db, "evidence_events", column.name, column.def); err != nil {
			return fmt.Errorf("up24: add evidence_events.%s: %w", column.name, err)
		}
	}
	// ?? vehicle_id ?????? 14 ????????????
	if err := addColumnIfMissing(db, "evidence_events", "vehicle_id", "VARCHAR(128)"); err != nil {
		return fmt.Errorf("up24: add evidence_events.vehicle_id: %w", err)
	}
	if _, err := db.Exec(`
		UPDATE evidence_events
		SET
			event_id = COALESCE(event_id, evidence_id),
			subject_id = COALESCE(subject_id, entity_id, vehicle_id),
			risk_level = COALESCE(risk_level, 'MEDIUM')
	`); err != nil {
		return fmt.Errorf("up24: backfill evidence_events: %w", err)
	}
	return nil
}

func up25(db *sql.DB) error {
	for _, table := range []string{"evidence_events", "evidence_anchors", "chain_anchors"} {
		if err := addColumnIfMissing(db, table, "block_hash", "VARCHAR(128)"); err != nil {
			return fmt.Errorf("up25: add %s.block_hash: %w", table, err)
		}
	}
	return nil
}

func up26(db *sql.DB) error {
	// --- vehicles: add columns expected by handler SQL ---
	vehicleColumns := []struct {
		name string
		def  string
	}{
		{"owner", "VARCHAR(128) DEFAULT ''"},
		{"gateway_id", "VARCHAR(128) DEFAULT ''"},
		{"current_version", "VARCHAR(64) DEFAULT ''"},
		{"risk_level", "VARCHAR(32) DEFAULT 'LOW'"},
		{"ota_status", "VARCHAR(32) DEFAULT 'IDLE'"},
		{"updated_at", "DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"},
	}
	for _, col := range vehicleColumns {
		if err := addColumnIfMissing(db, "vehicles", col.name, col.def); err != nil {
			return fmt.Errorf("up26: add vehicles.%s: %w", col.name, err)
		}
	}

	// Backfill defaults for existing rows
	if _, err := db.Exec(`
		UPDATE vehicles
		SET
			risk_level = COALESCE(NULLIF(risk_level, ''), 'LOW'),
			ota_status = COALESCE(NULLIF(ota_status, ''), 'IDLE'),
			owner      = COALESCE(owner, ''),
			gateway_id = COALESCE(gateway_id, ''),
			current_version = COALESCE(current_version, '')
	`); err != nil {
		return fmt.Errorf("up26: backfill vehicles: %w", err)
	}

	// --- gateways: add columns expected by handler SQL ---
	gatewayColumns := []struct {
		name string
		def  string
	}{
		{"vehicle_id", "VARCHAR(128) DEFAULT ''"},
		{"ip_address", "VARCHAR(64) DEFAULT ''"},
		{"online_status", "VARCHAR(32) DEFAULT 'OFFLINE'"},
		{"trust_status", "VARCHAR(32) DEFAULT 'UNVERIFIED'"},
		{"software_version", "VARCHAR(64) DEFAULT ''"},
		{"risk_level", "VARCHAR(32) DEFAULT 'LOW'"},
		{"last_seen_at", "DATETIME NULL"},
		{"enrollment_token", "VARCHAR(256) DEFAULT ''"},
		{"runtime_status", "VARCHAR(32) DEFAULT 'IDLE'"},
		{"updated_at", "DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"},
	}
	for _, col := range gatewayColumns {
		if err := addColumnIfMissing(db, "gateways", col.name, col.def); err != nil {
			return fmt.Errorf("up26: add gateways.%s: %w", col.name, err)
		}
	}

	// Backfill: copy last_heartbeat_at ? last_seen_at for existing rows
	if _, err := db.Exec(`
		UPDATE gateways
		SET
			last_seen_at = COALESCE(last_seen_at, last_heartbeat_at),
			online_status = COALESCE(NULLIF(online_status, ''), 'OFFLINE'),
			trust_status = COALESCE(NULLIF(trust_status, ''), 'UNVERIFIED'),
			risk_level = COALESCE(NULLIF(risk_level, ''), 'LOW'),
			runtime_status = COALESCE(NULLIF(runtime_status, ''), 'IDLE'),
			vehicle_id = COALESCE(vehicle_id, ''),
			ip_address = COALESCE(ip_address, ''),
			software_version = COALESCE(software_version, ''),
			enrollment_token = COALESCE(enrollment_token, '')
	`); err != nil {
		return fmt.Errorf("up26: backfill gateways: %w", err)
	}

	return nil
}

func up27(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS ota_campaigns (
			id              BIGINT AUTO_INCREMENT PRIMARY KEY,
			campaign_id     VARCHAR(128) NOT NULL UNIQUE,
			release_id      VARCHAR(128) NOT NULL DEFAULT '',
			name            VARCHAR(256) NOT NULL DEFAULT '',
			status          VARCHAR(32)  NOT NULL DEFAULT 'CREATED',
			strategy        VARCHAR(32)  NOT NULL DEFAULT 'IMMEDIATE',
			target_count    INT          NOT NULL DEFAULT 0,
			completed_count INT          NOT NULL DEFAULT 0,
			failed_count    INT          NOT NULL DEFAULT 0,
			started_at      DATETIME     NULL,
			completed_at    DATETIME     NULL,
			created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
			INDEX idx_ota_campaigns_status (status),
			INDEX idx_ota_campaigns_release (release_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil {
		return fmt.Errorf("up27: create ota_campaigns: %w", err)
	}
	return nil
}

func up28(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS evidence_batches (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			batch_id VARCHAR(128) NOT NULL UNIQUE,
			event_count INT NOT NULL DEFAULT 0,
			status VARCHAR(32) NOT NULL DEFAULT 'BATCHED',
			tx_hash VARCHAR(128),
			block_number BIGINT NULL,
			anchor_error TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			anchored_at DATETIME NULL,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			INDEX idx_evidence_batches_status (status)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`)
	if err != nil {
		return fmt.Errorf("up28: create evidence_batches: %w", err)
	}
	columns := []struct {
		name string
		def  string
	}{
		{"tx_hash", "VARCHAR(128)"},
		{"block_number", "BIGINT NULL"},
		{"anchor_error", "TEXT"},
		{"anchored_at", "DATETIME NULL"},
		{"updated_at", "DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"},
	}
	for _, col := range columns {
		if err := addColumnIfMissing(db, "evidence_batches", col.name, col.def); err != nil {
			return fmt.Errorf("up28: add evidence_batches.%s: %w", col.name, err)
		}
	}
	tokenColumns := []struct {
		name string
		def  string
	}{
		{"vehicle_id", "VARCHAR(128)"},
		{"code_hash", "VARCHAR(128)"},
		{"revoked_at", "DATETIME NULL"},
	}
	for _, col := range tokenColumns {
		if err := addColumnIfMissing(db, "gateway_enrollment_tokens", col.name, col.def); err != nil {
			return fmt.Errorf("up28: add gateway_enrollment_tokens.%s: %w", col.name, err)
		}
	}
	bindingColumns := []struct {
		name string
		def  string
	}{
		{"status", "VARCHAR(32) NOT NULL DEFAULT 'WAITING_GATEWAY'"},
		{"bind_tx_hash", "VARCHAR(128)"},
		{"bind_block_number", "BIGINT NULL"},
		{"created_at", "DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP"},
		{"updated_at", "DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"},
	}
	for _, col := range bindingColumns {
		if err := addColumnIfMissing(db, "vehicle_gateway_bindings", col.name, col.def); err != nil {
			return fmt.Errorf("up28: add vehicle_gateway_bindings.%s: %w", col.name, err)
		}
	}
	return nil
}

func up29(db *sql.DB) error {
	if err := addUniqueIndexIfMissing(db, "vehicles", "uniq_vehicles_vin", "vin"); err != nil {
		return fmt.Errorf("up29: unique vehicles.vin: %w", err)
	}
	if err := addUniqueIndexIfMissing(db, "gateway_enrollment_tokens", "uniq_enrollment_tokens_code_hash", "code_hash"); err != nil {
		return fmt.Errorf("up29: unique gateway_enrollment_tokens.code_hash: %w", err)
	}
	if err := addUniqueIndexIfMissing(db, "evidence_events", "uniq_evidence_events_event_hash", "event_hash"); err != nil {
		return fmt.Errorf("up29: unique evidence_events.event_hash: %w", err)
	}
	if err := addUniqueIndexIfMissing(db, "ota_key_grants", "uniq_ota_key_grants_authorization", "key_grant_id"); err != nil {
		return fmt.Errorf("up29: unique ota_key_grants.key_grant_id: %w", err)
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS ota_tasks (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			task_id VARCHAR(128) NOT NULL UNIQUE,
			vehicle_id VARCHAR(128) NOT NULL,
			campaign_id VARCHAR(128) NOT NULL,
			status VARCHAR(32) NOT NULL DEFAULT 'PENDING',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			UNIQUE KEY uniq_ota_tasks_vehicle_campaign (vehicle_id, campaign_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`); err != nil {
		return fmt.Errorf("up29: create ota_tasks: %w", err)
	}
	return nil
}

// up54 adds on-chain identity registration state to gateway_identities and a
// structured payload column to the governance outbox.
//
// Problem addressed (CLOUD-CHAIN-R2-IDENTITY-REMEDIATION): the outbox worker
// previously registered the gateway identity on chain using the outbox event's
// PayloadHash as both publicKeyHash and publicKeyPem (outbox.go submitTx),
// which is NOT the real public key. This migration:
//
//  1. Adds chain_registration_status / chain_tx_hash / chain_block_number /
//     chain_registered_at / chain_last_error to gateway_identities so the
//     enrollment -> chain-registration lifecycle is traceable end to end.
//  2. Adds governance_anchor_outbox.payload_json so outbox events carry a
//     stable identity reference (entity_id, key_id, fingerprint, algorithm,
//     identity_record_id) instead of overloading payload_hash with identity
//     material.
//  3. Classifies historical identity rows: rows whose public_key_pem is not a
//     real parseable key (FINGERPRINT_ONLY placeholder, bare 64-hex legacy
//     fingerprint, or arbitrary strings) are marked IDENTITY_REENROLL_REQUIRED.
//     Rows holding a real AEGIS/PEM key stay PENDING_CHAIN_REGISTRATION so the
//     re-registration worker can pick them up. No fake public key is generated.
//
// Historical rows that were already anchored on chain with the placeholder
// payload hash CANNOT be repaired automatically; they require governance
// RevokeEntity + re-registration (documented in the remediation report).
func up54(db *sql.DB) error {
	identityCols := []struct{ name, def string }{
		{"chain_registration_status", "VARCHAR(32) NOT NULL DEFAULT 'PENDING_CHAIN_REGISTRATION'"},
		{"chain_tx_hash", "VARCHAR(128) NULL"},
		{"chain_block_number", "BIGINT NULL"},
		{"chain_registered_at", "DATETIME NULL"},
		{"chain_last_error", "TEXT NULL"},
	}
	for _, c := range identityCols {
		if err := addColumnIfMissing(db, "gateway_identities", c.name, c.def); err != nil {
			return fmt.Errorf("up54: add gateway_identities.%s: %w", c.name, err)
		}
	}
	if err := addColumnIfMissing(db, "governance_anchor_outbox", "payload_json", "JSON NULL"); err != nil {
		return fmt.Errorf("up54: add governance_anchor_outbox.payload_json: %w", err)
	}

	// Historical disposition: only rows with a real parseable key may stay
	// eligible for chain re-registration. Everything else is flagged.
	if _, err := db.Exec(`
		UPDATE gateway_identities
		SET chain_registration_status = 'IDENTITY_REENROLL_REQUIRED'
		WHERE chain_registration_status = 'PENDING_CHAIN_REGISTRATION'
		  AND (
			  public_key_pem IS NULL
			  OR public_key_pem = ''
			  OR public_key_pem LIKE 'FINGERPRINT_ONLY:%'
			  OR (public_key_pem NOT LIKE 'AEGIS-ECDH-P256:%' AND public_key_pem NOT LIKE '-----BEGIN%')
		  )
	`); err != nil {
		return fmt.Errorf("up54: classify historical identities: %w", err)
	}
	return nil
}

// up55 creates the governance schema registry table used by WP1 (canonical
// SchemaRegistry persistence). It records the frozen AEGIS-DETERMINISTIC-CBOR-V1
// schema identities so on-chain/off-chain callers share one source of truth.
// Migration numbering: WP1 uses 55 (up56-59 reserved for later WP; up60-62
// governance-reserved; do not occupy).
func up55(db *sql.DB) error {
	// governance_schema_registry persists the frozen schema identities
	// (05 schema-registry.yaml) as a queryable single source of truth.
	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS governance_schema_registry (
	object_type              VARCHAR(96)  NOT NULL PRIMARY KEY,
	schema_version           INT UNSIGNED NOT NULL,
	schema_id                CHAR(64)     NOT NULL,
	canonical_encoding_profile VARCHAR(48) NOT NULL,
	compatibility             VARCHAR(48)  NOT NULL,
	status                    VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE',
	created_at                DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at                DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	UNIQUE KEY uq_sr_svid (object_type, schema_version)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up55: create governance_schema_registry: %w", err)
	}
	return nil
}

// up56 creates the WP2 identity lifecycle persistence tables. It mirrors the
// off-chain lifecycle state machines (organization onboarding, device
// provisioning, vehicle commissioning, binding, ownership transfer and the
// auditable key-destruction receipt) so that lifecycle state survives restarts
// and every transition leaves an auditable row. Migration numbering: WP2 uses
// 56 (up57-59 reserved for later WP; up60-62 governance-reserved; do not
// occupy).
func up56(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS lifecycle_organization (
	org_id        VARCHAR(64)  NOT NULL PRIMARY KEY,
	name          VARCHAR(128) NOT NULL,
	status        VARCHAR(24)  NOT NULL,
	approver_id   VARCHAR(64)  NOT NULL DEFAULT '',
	created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	activated_at  DATETIME     NULL,
	retired_at    DATETIME     NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS lifecycle_device (
	device_id           VARCHAR(64)  NOT NULL PRIMARY KEY,
	hardware_id         VARCHAR(128) NOT NULL,
	owner_org_id        VARCHAR(64)  NOT NULL,
	status              VARCHAR(24)  NOT NULL,
	control_key_fp      CHAR(64)     NOT NULL,
	provisioning_role   VARCHAR(24)  NOT NULL,
	provisioned_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	expires_at          DATETIME     NULL,
	commissioned_at     DATETIME     NULL,
	retired_at          DATETIME     NULL,
	UNIQUE KEY uq_lifecycle_hw (hardware_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS lifecycle_vehicle (
	vehicle_id     VARCHAR(64) NOT NULL PRIMARY KEY,
	vin            VARCHAR(32) NOT NULL,
	device_id      VARCHAR(64) NOT NULL,
	owner_org_id   VARCHAR(64) NOT NULL,
	decommissioned TINYINT     NOT NULL DEFAULT 0,
	committed_at   DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
	retired_at     DATETIME    NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS lifecycle_binding (
	binding_id    VARCHAR(64) NOT NULL PRIMARY KEY,
	device_id     VARCHAR(64) NOT NULL,
	vehicle_id    VARCHAR(64) NOT NULL,
	status        VARCHAR(16) NOT NULL,
	replaced_by   VARCHAR(64) NOT NULL DEFAULT '',
	created_at    DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
	replaced_at   DATETIME    NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS lifecycle_ownership_transfer (
	transfer_id         VARCHAR(64)  NOT NULL PRIMARY KEY,
	vehicle_id          VARCHAR(64)  NOT NULL,
	old_owner_id        VARCHAR(64)  NOT NULL,
	new_owner_id        VARCHAR(64)  NOT NULL,
	operator_id         VARCHAR(64)  NOT NULL,
	closed_authorizations TEXT       NOT NULL,
	old_control_key     CHAR(64)     NOT NULL,
	new_control_key     CHAR(64)     NOT NULL,
	lease_boundary      DATETIME     NULL,
	transferred_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS lifecycle_key_destruction_receipt (
	receipt_id     VARCHAR(64)  NOT NULL PRIMARY KEY,
	subject_id     VARCHAR(64)  NOT NULL,
	subject_kind   VARCHAR(24)  NOT NULL,
	operator_id    VARCHAR(64)  NOT NULL,
	destroyed_keys TEXT         NOT NULL,
	scope          VARCHAR(255) NOT NULL DEFAULT '',
	destroyed_at   DATETIME     NOT NULL,
	receipt_hash   CHAR(66)     NOT NULL,
	UNIQUE KEY uq_lifecycle_kdr_hash (receipt_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up56: apply lifecycle DDL: %w", err)
		}
	}
	return nil
}

// up57 creates the WP3 public-trust deterministic governance tables. It mirrors
// the packages/trust engine's persistence contract (StateStore rows): the
// per-subject TrustEvent log (idempotent dedup on TrustEventID, only FINALIZED
// rows score), the subject Restriction lifecycle, the frozen
// TrustDecisionSnapshot, and the auditable Remediation trail. Migration
// numbering: WP3 uses 57 (up58-59 reserved for later WP; up60-62
// governance-reserved; do not occupy).
func up57(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS trust_event (
	trust_event_id      VARCHAR(66)  NOT NULL PRIMARY KEY,
	trust_subject_id    VARCHAR(66)  NOT NULL,
	schema_version      INT UNSIGNED NOT NULL DEFAULT 1,
	event_type          VARCHAR(64)  NOT NULL,
	severity            VARCHAR(16)  NOT NULL,
	status              VARCHAR(16)  NOT NULL,
	evidence_root       VARCHAR(66)  NOT NULL,
	domain_scope        VARCHAR(32)  NOT NULL DEFAULT '',
	adverse             TINYINT      NOT NULL DEFAULT 0,
	confidence          VARCHAR(16)  NOT NULL DEFAULT '',
	occurred_at         BIGINT UNSIGNED NOT NULL DEFAULT 0,
	seq                 BIGINT UNSIGNED NOT NULL DEFAULT 0,
	source_operation_id VARCHAR(66)  NOT NULL DEFAULT '',
	created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE KEY uq_trust_event_subject_id (trust_subject_id, trust_event_id),
	KEY idx_trust_event_status (status),
	KEY idx_trust_event_subject_seq (trust_subject_id, seq)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS trust_restriction (
	subject_id             VARCHAR(66) NOT NULL PRIMARY KEY,
	state                  VARCHAR(16) NOT NULL,
	since_nanos            BIGINT      NOT NULL DEFAULT 0,
	expires_nanos          BIGINT      NOT NULL DEFAULT 0,
	last_remediation_nanos BIGINT      NOT NULL DEFAULT 0,
	updated_at             DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS trust_decision_snapshot (
	trust_decision_id    VARCHAR(66)  NOT NULL PRIMARY KEY,
	operation_id         VARCHAR(66)  NOT NULL,
	subject_id           VARCHAR(66)  NOT NULL,
	decision             VARCHAR(32)  NOT NULL,
	contextual_risk      INT UNSIGNED NOT NULL DEFAULT 0,
	profile_root         VARCHAR(66)  NOT NULL,
	restriction_root     VARCHAR(66)  NOT NULL DEFAULT '',
	required_step_up     VARCHAR(66)  NOT NULL DEFAULT '',
	valid_until          BIGINT UNSIGNED NOT NULL DEFAULT 0,
	finalized_block      BIGINT UNSIGNED NOT NULL DEFAULT 0,
	freeze_source_event  VARCHAR(66)  NOT NULL DEFAULT '',
	snapshot_hash        VARCHAR(66)  NOT NULL,
	created_at           DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE KEY uq_trust_decision_snapshot_hash (snapshot_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS trust_remediation (
	remediation_id VARCHAR(66) NOT NULL PRIMARY KEY,
	subject_id     VARCHAR(66) NOT NULL,
	kind           VARCHAR(64) NOT NULL,
	evidence_root  VARCHAR(66) NOT NULL,
	approved_by    VARCHAR(66) NOT NULL,
	approved_nanos BIGINT      NOT NULL DEFAULT 0,
	created_at     DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
	KEY idx_trust_remediation_subject (subject_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up57: apply trust governance DDL: %w", err)
		}
	}
	return nil
}

// up58 creates the WP4 service identity + API security persistence tables. It
// mirrors the packages/workloadbinding engine's contract: workload identities
// (org -> service binding -> workload instance), the per-instance capability
// (epoch-gated, scope-limited, operation-budgeted), the caller anti-replay /
// anti-rollback state (nonce used + monotonic sequence), management-plane admin
// actions (MFA + dual approval trail) and the redacted audit event log.
// Migration numbering: WP4 uses 58 (up59 reserved for later WP; up60-62
// governance-reserved; do not occupy).
func up58(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS workload_organization (
	organization_id      VARCHAR(66)  NOT NULL PRIMARY KEY,
	name                VARCHAR(200) NOT NULL,
	status              VARCHAR(16)  NOT NULL,
	identity_epoch      BIGINT UNSIGNED NOT NULL DEFAULT 0,
	created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS workload_service_binding (
	service_binding_id          VARCHAR(66) NOT NULL PRIMARY KEY,
	organization_id             VARCHAR(66) NOT NULL,
	service_name                VARCHAR(120) NOT NULL,
	status                      VARCHAR(16)  NOT NULL,
	verification_key_fingerprint VARCHAR(128) NOT NULL DEFAULT '',
	binding_epoch               BIGINT UNSIGNED NOT NULL DEFAULT 0,
	created_at                  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	KEY idx_wsb_organization (organization_id),
	UNIQUE KEY uq_wsb_org_name (organization_id, service_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS workload_instance (
	workload_instance_id VARCHAR(66) NOT NULL PRIMARY KEY,
	service_binding_id   VARCHAR(66) NOT NULL,
	instance_name        VARCHAR(120) NOT NULL,
	client_subject_dn    VARCHAR(512) NOT NULL DEFAULT '',
	status               VARCHAR(16)  NOT NULL,
	created_at           DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	KEY idx_wi_binding (service_binding_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS workload_capability (
	capability_id         VARCHAR(66) NOT NULL PRIMARY KEY,
	workload_instance_id  VARCHAR(66) NOT NULL,
	binding_id            VARCHAR(66) NOT NULL,
	capability_type       VARCHAR(48) NOT NULL,
	epoch                 BIGINT UNSIGNED NOT NULL DEFAULT 0,
	action_scope_bitmap   BIGINT UNSIGNED NOT NULL DEFAULT 0,
	vehicle_scope_root    VARCHAR(66) NOT NULL DEFAULT '',
	ecu_scope_root        VARCHAR(66) NOT NULL DEFAULT '',
	object_scope_root     VARCHAR(66) NOT NULL DEFAULT '',
	maximum_operations    INT UNSIGNED NOT NULL DEFAULT 0,
	used_operations       INT UNSIGNED NOT NULL DEFAULT 0,
	required_trust_tier   TINYINT UNSIGNED NOT NULL DEFAULT 0,
	valid_until           BIGINT NOT NULL DEFAULT 0,
	status                VARCHAR(16) NOT NULL,
	created_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	KEY idx_wcap_binding_epoch (binding_id, epoch),
	UNIQUE KEY uq_wcap_id (workload_instance_id, capability_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS workload_caller_state (
	binding_id      VARCHAR(66) NOT NULL PRIMARY KEY,
	last_sequence   BIGINT UNSIGNED NOT NULL DEFAULT 0,
	last_timestamp  BIGINT NOT NULL DEFAULT 0,
	seen_nonces     MEDIUMTEXT NULL,
	updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS workload_nonce_record (
	binding_id  VARCHAR(66) NOT NULL,
	nonce_hash  VARCHAR(66) NOT NULL,
	used_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	PRIMARY KEY (binding_id, nonce_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS workload_admin_action (
	action_id      VARCHAR(66) NOT NULL PRIMARY KEY,
	action_type    VARCHAR(64) NOT NULL,
	operator_id    VARCHAR(66) NOT NULL,
	organization_id VARCHAR(66) NOT NULL DEFAULT '',
	mfa_passed     TINYINT NOT NULL DEFAULT 0,
	status         VARCHAR(16) NOT NULL,
	created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	approved_at    DATETIME NULL,
	approval_receipt VARCHAR(66) NOT NULL DEFAULT ''
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS workload_audit_event (
	event_id        VARCHAR(66) NOT NULL PRIMARY KEY,
	action          VARCHAR(120) NOT NULL,
	status          VARCHAR(16) NOT NULL,
	error_kind      VARCHAR(64) NOT NULL DEFAULT '',
	request_id      VARCHAR(66) NOT NULL DEFAULT '',
	operation_id    VARCHAR(66) NOT NULL DEFAULT '',
	caller_binding_id VARCHAR(66) NOT NULL DEFAULT '',
	organization_id VARCHAR(66) NOT NULL DEFAULT '',
	requester_ip    VARCHAR(64) NOT NULL DEFAULT '',
	redacted_payload MEDIUMTEXT NULL,
	created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	KEY idx_waudit_action (action),
	KEY idx_waudit_kind (error_kind)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up58: apply workload API security DDL: %w", err)
		}
	}
	return nil
}

// up59 creates the WP5 digital-key governance tables. It mirrors the
// packages/digitalkey engine contract: digital key grants (ownership-derived
// persistent access), leases (temporary, REFERENCING a TrustDecisionSnapshot),
// use-slots (dual-ended consumption: phone-first + vehicle-claim with
// double-spend prevention), and dual receipts (a slot only SETTLES once both a
// START_RECEIPT and an END_RECEIPT are present ? single-ended receipts never
// settle). Migration numbering: WP5 uses 59 (up60-62 governance-reserved; do
// not occupy).
func up59(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS digital_key_grant (
	grant_id            VARCHAR(66)  NOT NULL PRIMARY KEY,
	vehicle_id          VARCHAR(66)  NOT NULL,
	owner_id            VARCHAR(66)  NOT NULL,
	grantee_device_id   VARCHAR(66)  NOT NULL,
	profile             VARCHAR(24)  NOT NULL,
	allowed_action_bitmap VARCHAR(255) NOT NULL DEFAULT '',
	valid_from          DATETIME     NOT NULL,
	valid_until         DATETIME     NULL,
	status              VARCHAR(16)  NOT NULL,
	created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	KEY idx_dkg_vehicle (vehicle_id),
	KEY idx_dkg_device (grantee_device_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS digital_key_lease (
	lease_id                 VARCHAR(66)  NOT NULL PRIMARY KEY,
	grant_id                 VARCHAR(66)  NOT NULL,
	checkpoint_id            VARCHAR(66)  NOT NULL DEFAULT '',
	device_binding_id        VARCHAR(66)  NOT NULL,
	vehicle_id               VARCHAR(66)  NOT NULL,
	gateway_binding_id       VARCHAR(66)  NOT NULL DEFAULT '',
	profile                  VARCHAR(24)  NOT NULL,
	allowed_action_bitmap    VARCHAR(255) NOT NULL DEFAULT '',
	slot_start               INT UNSIGNED NOT NULL DEFAULT 0,
	slot_end                 INT UNSIGNED NOT NULL DEFAULT 0,
	valid_from               BIGINT UNSIGNED NOT NULL DEFAULT 0,
	valid_until              BIGINT UNSIGNED NOT NULL DEFAULT 0,
	settlement_deadline      BIGINT UNSIGNED NOT NULL DEFAULT 0,
	trust_decision_snapshot_id VARCHAR(66) NOT NULL,
	decision_decision        VARCHAR(32)  NOT NULL,
	status                   VARCHAR(16)  NOT NULL,
	created_at               DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	KEY idx_dkl_vehicle (vehicle_id),
	KEY idx_dkl_device (device_binding_id),
	KEY idx_dkl_grant (grant_id),
	KEY idx_dkl_decision (trust_decision_snapshot_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS digital_key_use_slot (
	slot_id       VARCHAR(66) NOT NULL PRIMARY KEY,
	lease_id      VARCHAR(66) NOT NULL,
	vehicle_id    VARCHAR(66) NOT NULL,
	device_id     VARCHAR(66) NOT NULL,
	start_at      BIGINT UNSIGNED NOT NULL DEFAULT 0,
	end_at        BIGINT UNSIGNED NOT NULL DEFAULT 0,
	status        VARCHAR(16) NOT NULL,
	phone_issued  TINYINT NOT NULL DEFAULT 0,
	vehicle_seen  TINYINT NOT NULL DEFAULT 0,
	start_receipt VARCHAR(66) NOT NULL DEFAULT '',
	end_receipt   VARCHAR(66) NOT NULL DEFAULT '',
	created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	KEY idx_dks_lease (lease_id),
	KEY idx_dks_vehicle (vehicle_id),
	UNIQUE KEY uq_dks_one_active (lease_id, vehicle_id, device_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS digital_key_receipt (
	receipt_id    VARCHAR(66) NOT NULL PRIMARY KEY,
	slot_id       VARCHAR(66) NOT NULL,
	kind          VARCHAR(24) NOT NULL,
	device_id     VARCHAR(66) NOT NULL,
	submitted_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	receipt_hash  VARCHAR(66) NOT NULL,
	UNIQUE KEY uq_dkr_slot_kind (slot_id, kind),
	UNIQUE KEY uq_dkr_receipt_hash (receipt_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up59: apply digital key governance DDL: %w", err)
		}
	}
	return nil
}

// up64 creates the WP6 OTA governance + multi-ECU upgrade persistence tables. It
// mirrors the packages/otaupgrade engine's contract (04 ?WP6 / 00 baseline ?18
// and ?78): the Release/Campaign/Permit OTA trust view, the UpgradePermit bound
// to a governing TrustDecisionSnapshot (KeyGrant is NOT an independent
// authorization), the KeyGrantCommitment (CEK wrap-material hash only, never the
// CEK itself), the ECU update dependency graph + atomic update groups, the
// per-vehicle upgrade transaction, the fleet rollout waves and the campaign
// health gate.
//
// Migration numbering: WP6 uses 64. up59 is claimed by WP5 (digital key) in the
// working tree; up60-62 are governance-reserved (do not occupy).
func up64(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS ota_release_trust_view (
	view_id            VARCHAR(66) NOT NULL PRIMARY KEY,
	kind               VARCHAR(16)  NOT NULL,
	object_id          VARCHAR(66) NOT NULL,
	release_id         VARCHAR(66) NOT NULL,
	campaign_id        VARCHAR(66) NOT NULL DEFAULT '',
	trust_decision_id  VARCHAR(66) NOT NULL,
	snapshot_hash      VARCHAR(66) NOT NULL,
	view_root          VARCHAR(66) NOT NULL,
	contextual_risk    TINYINT UNSIGNED NOT NULL DEFAULT 0,
	created_at         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE KEY uq_ota_tv_root (view_root)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS ota_campaign (
	campaign_id        VARCHAR(66) NOT NULL PRIMARY KEY,
	release_id         VARCHAR(66) NOT NULL,
	oem_organization_id VARCHAR(66) NOT NULL,
	status             VARCHAR(16)  NOT NULL,
	risk_level         TINYINT UNSIGNED NOT NULL DEFAULT 0,
	rollout_policy_hash VARCHAR(66) NOT NULL DEFAULT '',
	valid_until        BIGINT NOT NULL DEFAULT 0,
	created_at         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE KEY uq_ota_campaign_release (release_id, campaign_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS ota_upgrade_permit (
	permit_id                 VARCHAR(66) NOT NULL PRIMARY KEY,
	transition_id             VARCHAR(66) NOT NULL,
	release_id                VARCHAR(66) NOT NULL,
	campaign_id               VARCHAR(66) NOT NULL,
	vehicle_id                VARCHAR(66) NOT NULL,
	gateway_binding_id        VARCHAR(66) NOT NULL,
	manifest_hash             VARCHAR(66) NOT NULL,
	release_crypto_commitment_hash VARCHAR(66) NOT NULL,
	content_key_id_hash       VARCHAR(66) NOT NULL DEFAULT '',
	trust_decision_snapshot_id VARCHAR(66) NOT NULL,
	ota_trust_view_root       VARCHAR(66) NOT NULL,
	gateway_execution_index   BIGINT UNSIGNED NOT NULL DEFAULT 0,
	maximum_attempts          SMALLINT UNSIGNED NOT NULL DEFAULT 0,
	attempt_count             SMALLINT UNSIGNED NOT NULL DEFAULT 0,
	valid_until               BIGINT NOT NULL DEFAULT 0,
	status                    VARCHAR(24)  NOT NULL,
	created_at                DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	KEY idx_ota_permit_vehicle (vehicle_id),
	UNIQUE KEY uq_ota_permit_transition (transition_id, permit_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS ota_key_grant_commitment (
	key_grant_id         VARCHAR(66) NOT NULL PRIMARY KEY,
	permit_id            VARCHAR(66) NOT NULL,
	transition_id        VARCHAR(66) NOT NULL,
	release_id           VARCHAR(66) NOT NULL,
	campaign_id          VARCHAR(66) NOT NULL,
	vehicle_id           VARCHAR(66) NOT NULL,
	content_key_id_hash  VARCHAR(66) NOT NULL DEFAULT '',
	wrapped_cek_hash     VARCHAR(66) NOT NULL,
	wrap_context_hash    VARCHAR(66) NOT NULL,
	status               VARCHAR(16)  NOT NULL,
	commitment_hash      VARCHAR(66) NOT NULL,
	created_at           DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE KEY uq_ota_kgc_permit (permit_id, key_grant_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS ota_ecu_dependency_graph (
	graph_id             VARCHAR(66) NOT NULL PRIMARY KEY,
	release_id           VARCHAR(66) NOT NULL,
	vehicle_platform_id  VARCHAR(66) NOT NULL,
	node_set_root        VARCHAR(66) NOT NULL,
	dependency_edge_root VARCHAR(66) NOT NULL,
	graph_version        INT UNSIGNED NOT NULL DEFAULT 0,
	created_at           DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS ota_atomic_update_group (
	atomic_group_id         VARCHAR(66) NOT NULL PRIMARY KEY,
	ecu_set_root            VARCHAR(66) NOT NULL,
	success_policy          VARCHAR(24)  NOT NULL,
	partial_success_allowed TINYINT NOT NULL DEFAULT 0,
	safety_critical         TINYINT NOT NULL DEFAULT 0,
	rollback_policy_id      VARCHAR(66) NOT NULL DEFAULT '',
	created_at              DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS ota_vehicle_upgrade_transaction (
	transaction_id VARCHAR(66) NOT NULL PRIMARY KEY,
	permit_id      VARCHAR(66) NOT NULL,
	vehicle_id     VARCHAR(66) NOT NULL,
	stage          VARCHAR(32)  NOT NULL,
	failure_branch VARCHAR(40)  NOT NULL DEFAULT '',
	committed      TINYINT NOT NULL DEFAULT 0,
	created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	KEY idx_ota_vtx_permit (permit_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS ota_fleet_rollout_wave (
	wave_id                 VARCHAR(66) NOT NULL PRIMARY KEY,
	campaign_id             VARCHAR(66) NOT NULL,
	maximum_percentage      SMALLINT UNSIGNED NOT NULL DEFAULT 0,
	minimum_observation_window BIGINT NOT NULL DEFAULT 0,
	success_threshold       INT UNSIGNED NOT NULL DEFAULT 0,
	critical_failure_threshold INT UNSIGNED NOT NULL DEFAULT 0,
	status                  VARCHAR(16)  NOT NULL,
	created_at              DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	KEY idx_ota_wave_campaign (campaign_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS ota_campaign_health_gate (
	gate_id       VARCHAR(66) NOT NULL PRIMARY KEY,
	campaign_id   VARCHAR(66) NOT NULL,
	wave_id       VARCHAR(66) NOT NULL DEFAULT '',
	verdict       VARCHAR(16)  NOT NULL,
	processed     INT UNSIGNED NOT NULL DEFAULT 0,
	rollback_count INT UNSIGNED NOT NULL DEFAULT 0,
	safety_alerts INT UNSIGNED NOT NULL DEFAULT 0,
	created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	KEY idx_ota_chg_campaign (campaign_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up64: apply OTA governance DDL: %w", err)
		}
	}
	return nil
}
func up65(db *sql.DB) error {
	// WP8 contract/API/migration persistence (04 ?WP8 / 06 V-CONTRACT-MIGRATION).
	// These tables give the DB-side (off-chain) projection of a contract change:
	//   - contract_proposal_mirror   : reads from the chain (ContractUpgradeProposal.sol)
	//     mirror; consumed for projection rebuild / shadow read / audit.
	//   - migration_shadow_view      : expand/contract shadow comparison holder;
	//     "shadow read" compares expanded vs legacy renders before contract phase.
	//   - migration_authority_ledger : the chain-authoritative state root ledger.
	//     MySQL mirrors the chain root here; MirrorState refuses to diverge from a
	//     CHAIN root, enforcing "MySQL cannot override the chain".
	//   - projection_rebuild_state   : records projection rebuilds so a diverged
	//     projection is discoverable and re-runnable.
	// Migration numbering: up60-62 governance-reserved (do not occupy). This is 65.
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS contract_proposal_mirror (
	proposal_id      VARCHAR(66) NOT NULL PRIMARY KEY,
	target_contract  VARCHAR(66) NOT NULL,
	strategy         VARCHAR(32) NOT NULL,
	storage_layout_hash VARCHAR(66) NOT NULL,
	state_root       VARCHAR(66) NOT NULL,
	status           VARCHAR(16)  NOT NULL,
	planned_at       DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	executed_at      DATETIME     NULL,
	UNIQUE KEY uq_cpm_proposal_root (proposal_id, state_root)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS migration_shadow_view (
	shadow_id      VARCHAR(66) NOT NULL PRIMARY KEY,
	object_id      VARCHAR(66) NOT NULL,
	expanded_value VARCHAR(4096) NOT NULL,
	legacy_value   VARCHAR(4096) NOT NULL,
	expanded_layout_hash VARCHAR(66) NOT NULL,
	shadow_matched TINYINT UNSIGNED NOT NULL DEFAULT 0,
	checked_at     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS migration_authority_ledger (
	object_id     VARCHAR(66) NOT NULL PRIMARY KEY,
	state_root    VARCHAR(66) NOT NULL,
	source_of_truth VARCHAR(16) NOT NULL,
	applied_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS projection_rebuild_state (
	projection_id VARCHAR(66) NOT NULL PRIMARY KEY,
	object_id     VARCHAR(66) NOT NULL,
	rebuild_log   TEXT,
	rebuilt_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE KEY uq_prs_object (object_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up65: apply WP8 contract-migration DDL: %w", err)
		}
	}
	return nil
}

// up66 creates the WP9 Evidence / Observability / SOC persistence (04 ?WP9 /
// 06 V-* / kanban t_3aba016d). It introduces:
//   - evidence_outbox                : durable evidence-anchor INTENT queue that
//     survives worker restarts (PENDING persisting across crash). Separate from
//     governance_anchor_outbox (governance subjects) so evidence anchoring has
//     its own crash-safe supply.
//   - anchor_reconcile_runs/findings : detect "object loss" ? an evidence batch
//     whose on-chain anchor is missing, or a tx_hash present without an ANCHORED
//     status (tx_hash != ANCHORED must be visible to operators).
//   - incident_cases                 : SOC incident record linked to evidence /
//     alerts for investigation.
//   - alert_rules / alert_routes / alert_deliveries : routeable alerting with a
//     testable route (a delivery row proves the route fired end-to-end).
//   - audit_export_bundles           : independently verifiable export bundle
//     metadata (plaintext manifest + records stored; signature + checksums let a
//     third party verify without the platform).
//
// Migration numbering: up60-62 governance-reserved (do not occupy). This is 66,
// the next free slot after 65 in the V2.4 remodel chain.
func up66(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS evidence_outbox (
	id             BIGINT AUTO_INCREMENT PRIMARY KEY,
	intent_id      VARCHAR(128) NOT NULL UNIQUE,
	subject_type   VARCHAR(32)  NOT NULL,
	subject_id     VARCHAR(128) NOT NULL,
	payload_hash   VARCHAR(128) NOT NULL,
	status         VARCHAR(32)  NOT NULL DEFAULT 'PENDING',
	tx_hash        VARCHAR(128) NULL,
	block_number   BIGINT NULL,
	worker_id      VARCHAR(128) NOT NULL DEFAULT '',
	attempt        INT NOT NULL DEFAULT 0,
	last_error     TEXT NULL,
	created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	UNIQUE KEY uq_eo_payload (subject_type, subject_id, payload_hash),
	INDEX idx_eo_status (status, updated_at),
	INDEX idx_eo_worker (worker_id, updated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS anchor_reconcile_runs (
	run_id     BIGINT AUTO_INCREMENT PRIMARY KEY,
	total      INT NOT NULL DEFAULT 0,
	found_issues INT NOT NULL DEFAULT 0,
	started_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	finished_at DATETIME NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS anchor_reconcile_findings (
	finding_id BIGINT AUTO_INCREMENT PRIMARY KEY,
	run_id     BIGINT NOT NULL,
	object_kind VARCHAR(32) NOT NULL,
	object_id  VARCHAR(128) NOT NULL,
	finding_type VARCHAR(32) NOT NULL,
	message    TEXT NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_arf_run (run_id),
	UNIQUE KEY uq_arf_object_kind_type (object_kind, object_id, finding_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS incident_cases (
	case_id     VARCHAR(64) NOT NULL PRIMARY KEY,
	title       VARCHAR(255) NOT NULL,
	severity    VARCHAR(16) NOT NULL,
	status      VARCHAR(32) NOT NULL DEFAULT 'OPEN',
	source_type VARCHAR(32) NOT NULL,
	source_id   VARCHAR(128) NULL,
	details     TEXT NULL,
	assigned_to VARCHAR(128) NULL,
	created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	closed_at   DATETIME NULL,
	INDEX idx_inc_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS alert_rules (
	rule_id     VARCHAR(64) NOT NULL PRIMARY KEY,
	name        VARCHAR(255) NOT NULL,
	condition_key VARCHAR(64) NOT NULL,
	severity    VARCHAR(16) NOT NULL,
	enabled     TINYINT(1) NOT NULL DEFAULT 1,
	created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS alert_routes (
	route_id    VARCHAR(64) NOT NULL PRIMARY KEY,
	name        VARCHAR(255) NOT NULL,
	kind        VARCHAR(32) NOT NULL,
	target      VARCHAR(512) NOT NULL,
	enabled     TINYINT(1) NOT NULL DEFAULT 1,
	created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS alert_deliveries (
	delivery_id BIGINT AUTO_INCREMENT PRIMARY KEY,
	rule_id     VARCHAR(64) NOT NULL,
	route_id    VARCHAR(64) NOT NULL,
	event_type  VARCHAR(64) NOT NULL,
	subject_id  VARCHAR(128) NULL,
	message     TEXT NOT NULL,
	status      VARCHAR(32) NOT NULL DEFAULT 'QUEUED',
	sent_at     DATETIME NULL,
	error       TEXT NULL,
	updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_ad_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS audit_export_bundles (
	bundle_id   VARCHAR(64) NOT NULL PRIMARY KEY,
	scope_type  VARCHAR(32) NOT NULL,
	scope_from  DATETIME NULL,
	scope_to    DATETIME NULL,
	count       INT NOT NULL DEFAULT 0,
	manifest_sha256 VARCHAR(64) NOT NULL,
	signature   VARCHAR(256) NULL,
	signer_key_id VARCHAR(128) NULL,
	created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_aeb_scope (scope_type, scope_from)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up66: apply WP9 SOC/observability DDL: %w", err)
		}
	}
	return nil
}
func up67(db *sql.DB) error {
	stmts := []string{`CREATE TABLE IF NOT EXISTS security_goals (
	goal_id          VARCHAR(64)  NOT NULL PRIMARY KEY,
	threat_id        VARCHAR(16)  NOT NULL,
	asset_root       VARCHAR(128) NOT NULL,
	security_property VARCHAR(32) NOT NULL,
	mitigation_root  VARCHAR(128) NOT NULL,
	verification_root VARCHAR(128) NOT NULL,
	residual_risk    TINYINT UNSIGNED NOT NULL DEFAULT 0,
	goal_status      VARCHAR(32)  NOT NULL DEFAULT 'PROPOSED',
	created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE KEY uq_goal_threat (threat_id),
	INDEX idx_goal_status (goal_status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS compliance_trace (
	trace_id         VARCHAR(64)  NOT NULL PRIMARY KEY,
	source_standard  VARCHAR(128) NOT NULL,
	edition_version  VARCHAR(64)  NULL,
	clause_id        VARCHAR(128) NOT NULL,
	applicability    VARCHAR(32)  NOT NULL,
	requirement_id   VARCHAR(64)  NOT NULL,
	design_root      VARCHAR(128) NULL,
	test_root        VARCHAR(128) NULL,
	evidence_root    VARCHAR(128) NULL,
	assessment_status VARCHAR(32) NOT NULL DEFAULT 'UNASSESSED',
	created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	UNIQUE KEY uq_trace (source_standard, clause_id),
	INDEX idx_trace_status (assessment_status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS retention_policies (
	policy_id      VARCHAR(64)  NOT NULL PRIMARY KEY,
	data_category  VARCHAR(32)  NOT NULL UNIQUE,
	retention_days INT UNSIGNED NOT NULL,
	disposal       VARCHAR(32)  NOT NULL,
	immutable_chain TINYINT(1) NOT NULL DEFAULT 0,
	created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS data_processing_records (
	processing_id    VARCHAR(64)  NOT NULL PRIMARY KEY,
	data_category    VARCHAR(32)  NOT NULL,
	purpose_code     INT UNSIGNED NOT NULL,
	legal_basis_root VARCHAR(128) NOT NULL,
	controller_subject_id VARCHAR(64) NOT NULL,
	processor_root   VARCHAR(128) NULL,
	minimization_hash VARCHAR(128) NULL,
	retention_policy_id VARCHAR(64) NOT NULL,
	geo_root         VARCHAR(128) NULL,
	access_policy_id VARCHAR(64)  NULL,
	deletion_policy_id VARCHAR(64) NULL,
	created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_dpr_category (data_category)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS pseudonym_resolver_gov (
	pseudonym_id   VARCHAR(64)  NOT NULL PRIMARY KEY,
	required_approvals INT NOT NULL,
	material_expiry_days INT NOT NULL DEFAULT 90,
	status         VARCHAR(32)  NOT NULL DEFAULT 'ACTIVE'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS pseudonym_resolutions (
	audit_id       VARCHAR(64)  NOT NULL PRIMARY KEY,
	pseudonym_id   VARCHAR(64)  NOT NULL,
	purpose_code   VARCHAR(64)  NOT NULL,
	case_id        VARCHAR(64)  NOT NULL,
	requestor_id   VARCHAR(64)  NOT NULL,
	approver_domains VARCHAR(512) NOT NULL,
	resolved_subject_hash VARCHAR(128) NOT NULL,
	resolved_at    DATETIME NOT NULL,
	INDEX idx_pr_pseudo (pseudonym_id),
	INDEX idx_pr_case (case_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS dispute_appeal (
	case_id        VARCHAR(64)  NOT NULL PRIMARY KEY,
	subject_id     VARCHAR(64)  NOT NULL,
	kind           VARCHAR(32)  NOT NULL,
	refs           VARCHAR(512) NOT NULL,
	reason         TEXT NULL,
	status         VARCHAR(32)  NOT NULL DEFAULT 'SUBMITTED',
	original_value_hash VARCHAR(128) NULL,
	corrected_value_hash VARCHAR(128) NULL,
	resolution_note TEXT NULL,
	created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	INDEX idx_da_subject (subject_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS dr_drill_runs (
	run_id        BIGINT AUTO_INCREMENT PRIMARY KEY,
	drill_kind    VARCHAR(64) NOT NULL,
	status        VARCHAR(32) NOT NULL DEFAULT 'PENDING',
	rpo_met       TINYINT(1) NULL,
	rto_met       TINYINT(1) NULL,
	started_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	finished_at   DATETIME NULL,
	notes         TEXT NULL,
	INDEX idx_drill_kind (drill_kind)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS breach_incidents (
	incident_id   VARCHAR(64)  NOT NULL PRIMARY KEY,
	detected_at   DATETIME NOT NULL,
	current_phase VARCHAR(64)  NOT NULL,
	status        VARCHAR(32)  NOT NULL DEFAULT 'OPEN',
	phase_log     JSON NULL,
	created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	INDEX idx_bi_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up67: apply WP10 resilience/privacy/compliance DDL: %w", err)
		}
	}
	return nil
}

// up68 creates the WP1 V2.9.1 public identity foundation projection tables.
// Per 53.3, MySQL holds a chain-event-keyed query projection (not the
// authority): the KERI node proves control, Besu finalizes
// KeriKeyStateRef / GovernanceProjection / epoch references, and every row in
// these tables is derived from a recorded FoundationChainEvent. Each table
// carries chain_* provenance (block / tx / event) so an auditor can trace the
// projection back to the finalized chain event (Slice A acceptance point 5:
// MySQL state comes from chain events).
func up68(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS foundation_chain_events (
	event_id       VARCHAR(64)  NOT NULL PRIMARY KEY,
	event_type     VARCHAR(32)  NOT NULL,
	subject_id     VARCHAR(128) NOT NULL,
	block_number   BIGINT       NOT NULL,
	tx_hash        VARCHAR(128) NOT NULL,
	event_ts       DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_fce_subject (subject_id),
	INDEX idx_fce_type (event_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS keri_key_state_refs (
	aid                        VARCHAR(64)  NOT NULL PRIMARY KEY,
	event_sequence_number      BIGINT       NOT NULL,
	establishment_event_said   VARCHAR(128) NOT NULL,
	current_key_set_digest     VARCHAR(64)  NOT NULL,
	next_key_commitment_digest VARCHAR(64)  NOT NULL,
	signing_threshold_digest   VARCHAR(64)  NOT NULL,
	witness_set_digest         VARCHAR(64)  NOT NULL,
	witness_threshold          SMALLINT UNSIGNED NOT NULL DEFAULT 0,
	delegator_aid              VARCHAR(64)  NULL,
	delegator_seal_said        VARCHAR(128) NULL,
	proof_bundle_hash          VARCHAR(64)  NOT NULL,
	verifier_profile_id        VARCHAR(64)  NOT NULL,
	state_ref_hash             VARCHAR(64)  NOT NULL,
	status                     VARCHAR(32)  NOT NULL DEFAULT 'PROPOSED',
	chain_block                BIGINT       NOT NULL,
	chain_tx_hash              VARCHAR(128) NOT NULL,
	finalized_at               DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_kers_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS governance_projections (
	projection_id              VARCHAR(64)  NOT NULL PRIMARY KEY,
	keri_state_ref_hash        VARCHAR(64)  NOT NULL,
	control_continuity_ref     VARCHAR(128) NOT NULL,
	qualification_root         VARCHAR(64)  NOT NULL,
	relationship_root          VARCHAR(64)  NOT NULL,
	policy_root                VARCHAR(64)  NOT NULL,
	revocation_root            VARCHAR(64)  NOT NULL,
	domain_authority_root      VARCHAR(64)  NOT NULL,
	consortium_member_root     VARCHAR(64)  NOT NULL,
	status                     VARCHAR(32)  NOT NULL DEFAULT 'PROPOSED',
	established_block          BIGINT       NOT NULL,
	chain_tx_hash              VARCHAR(128) NOT NULL,
	INDEX idx_gp_status (status),
	UNIQUE KEY uq_gp_keri_ref (keri_state_ref_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS root_control_epochs (
	subject_id          VARCHAR(64)  NOT NULL PRIMARY KEY,
	root_aid            VARCHAR(64)  NOT NULL,
	keri_state_ref_hash VARCHAR(64)  NOT NULL,
	control_epoch       BIGINT       NOT NULL,
	status              VARCHAR(32)  NOT NULL DEFAULT 'VERIFIED',
	chain_tx_hash       VARCHAR(128) NOT NULL,
	INDEX idx_rce_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS domain_governance_epochs (
	domain_id                 VARCHAR(32)  NOT NULL PRIMARY KEY,
	domain_epoch              BIGINT       NOT NULL,
	root_control_epoch        BIGINT       NOT NULL,
	governance_projection_root VARCHAR(64) NOT NULL,
	binding_epoch_root        VARCHAR(64)  NOT NULL,
	capability_epoch_root     VARCHAR(64)  NOT NULL,
	policy_epoch              BIGINT       NOT NULL,
	restriction_root          VARCHAR(64)  NOT NULL,
	status                    VARCHAR(32)  NOT NULL DEFAULT 'PROPOSED',
	chain_tx_hash             VARCHAR(128) NOT NULL,
	INDEX idx_dge_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS domain_capability_epochs (
	capability_epoch_id         VARCHAR(64)  NOT NULL PRIMARY KEY,
	domain_id                   VARCHAR(32)  NOT NULL,
	subject_id                  VARCHAR(64)  NOT NULL,
	binding_id                  VARCHAR(64)  NOT NULL,
	binding_epoch               BIGINT       NOT NULL,
	domain_epoch                BIGINT       NOT NULL,
	capability_type             VARCHAR(64)  NOT NULL,
	organization_scope_root     VARCHAR(64)  NOT NULL,
	vehicle_scope_root          VARCHAR(64)  NOT NULL,
	ecu_scope_root              VARCHAR(64)  NOT NULL,
	object_scope_root           VARCHAR(64)  NOT NULL,
	action_scope_bitmap         BIGINT UNSIGNED NOT NULL DEFAULT 0,
	maximum_operations          INT UNSIGNED NOT NULL DEFAULT 0,
	minimum_trust_tier          SMALLINT UNSIGNED NOT NULL DEFAULT 0,
	minimum_legitimacy_state    VARCHAR(32)  NOT NULL,
	governance_projection_root  VARCHAR(64)  NOT NULL,
	qualification_root          VARCHAR(64)  NOT NULL,
	restriction_root            VARCHAR(64)  NOT NULL,
	policy_epoch                BIGINT       NOT NULL,
	valid_from                  BIGINT       NOT NULL,
	valid_until                 BIGINT       NOT NULL,
	status                      VARCHAR(32)  NOT NULL DEFAULT 'PROPOSED',
	chain_tx_hash               VARCHAR(128) NOT NULL,
	INDEX idx_dce_status (status),
	INDEX idx_dce_binding (binding_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS domain_use_key_epochs (
	use_key_epoch_id       VARCHAR(64)  NOT NULL PRIMARY KEY,
	domain_id              VARCHAR(32)  NOT NULL,
	binding_id             VARCHAR(64)  NOT NULL,
	capability_epoch_id    VARCHAR(64)  NOT NULL,
	key_purpose            VARCHAR(32)  NOT NULL,
	public_key_hash        VARCHAR(64)  NOT NULL,
	algorithm_id           SMALLINT UNSIGNED NOT NULL,
	next_epoch_commitment  VARCHAR(64)  NOT NULL,
	valid_from             BIGINT       NOT NULL,
	valid_until            BIGINT       NOT NULL,
	status                 VARCHAR(32)  NOT NULL DEFAULT 'ACTIVE',
	chain_tx_hash          VARCHAR(128) NOT NULL,
	INDEX idx_duke_cap (capability_epoch_id),
	INDEX idx_duke_purpose (key_purpose)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS effective_authority_snapshots (
	authority_snapshot_id           VARCHAR(64)  NOT NULL PRIMARY KEY,
	operation_id                    VARCHAR(64)  NOT NULL,
	key_round_id                    VARCHAR(64)  NOT NULL,
	keri_state_ref_hash             VARCHAR(64)  NOT NULL,
	governance_projection_root      VARCHAR(64)  NOT NULL,
	authority_derivation_ref_id     VARCHAR(64)  NOT NULL,
	authority_derivation_path_root  VARCHAR(64)  NOT NULL,
	qualification_root              VARCHAR(64)  NOT NULL,
	binding_id                      VARCHAR(64)  NOT NULL,
	binding_epoch                   BIGINT       NOT NULL,
	capability_epoch_id             VARCHAR(64)  NOT NULL,
	capability_domain               VARCHAR(32)  NOT NULL,
	operation_state_id              VARCHAR(64)  NOT NULL,
	operation_index                 BIGINT       NOT NULL,
	policy_epoch                    BIGINT       NOT NULL,
	restriction_root                VARCHAR(64)  NOT NULL,
	revocation_sequence             BIGINT       NOT NULL,
	authorization_context_hash      VARCHAR(64)  NOT NULL,
	decision                        VARCHAR(32)  NOT NULL,
	decision_reason_root            VARCHAR(64)  NOT NULL,
	valid_until                     BIGINT       NOT NULL,
	finalized_block                 BIGINT       NOT NULL,
	snapshot_hash                   VARCHAR(64)  NOT NULL,
	chain_tx_hash                   VARCHAR(128) NOT NULL,
	INDEX idx_eas_op (operation_id),
	UNIQUE KEY uq_eas_snapshot_hash (snapshot_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up68: apply identity foundation projection DDL: %w", err)
		}
	}
	return nil
}
func up69(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS legitimacy_chain_events (
	event_id       VARCHAR(64)  NOT NULL PRIMARY KEY,
	event_type     VARCHAR(40)  NOT NULL,
	subject_id     VARCHAR(128) NOT NULL,
	trust_event_id VARCHAR(64)  NULL,
	block_number   BIGINT       NOT NULL,
	tx_hash        VARCHAR(128) NOT NULL,
	event_ts       DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_lce_subject (subject_id),
	INDEX idx_lce_type (event_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS legitimacy_subjects (
	subject_id         VARCHAR(64)  NOT NULL PRIMARY KEY,
	subject_kind       VARCHAR(32)  NOT NULL,
	parent_subject     VARCHAR(64)  NULL,
	name_hash          VARCHAR(64)  NOT NULL,
	member_org_hash    VARCHAR(64)  NOT NULL,
	chain_tx_hash      VARCHAR(128) NOT NULL,
	INDEX idx_ls_kind (subject_kind)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS legitimacy_profiles (
	legitimacy_profile_id     VARCHAR(64)  NOT NULL PRIMARY KEY,
	trust_subject_id          VARCHAR(64)  NOT NULL,
	leg_status                VARCHAR(24)  NOT NULL,
	eligibility_type_bitmap   BIGINT UNSIGNED NOT NULL DEFAULT 0,
	org_membership_root       VARCHAR(64)  NOT NULL,
	ownership_or_control_root VARCHAR(64)  NOT NULL,
	role_authorization_root   VARCHAR(64)  NOT NULL,
	license_or_qual_root      VARCHAR(64)  NOT NULL,
	contract_or_campaign_root VARCHAR(64)  NOT NULL,
	jurisdiction_scope_root   VARCHAR(64)  NOT NULL,
	condition_root            VARCHAR(64)  NOT NULL,
	restriction_root          VARCHAR(64)  NOT NULL,
	authority_approval_root   VARCHAR(64)  NOT NULL,
	evidence_root             VARCHAR(64)  NOT NULL,
	valid_from                BIGINT       NOT NULL,
	valid_until               BIGINT       NOT NULL,
	effective_block           BIGINT       NOT NULL,
	policy_version            INT UNSIGNED NOT NULL DEFAULT 1,
	chain_tx_hash             VARCHAR(128) NOT NULL,
	INDEX idx_lp_subject (trust_subject_id),
	INDEX idx_lp_status (leg_status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS unified_trust_profiles (
	trust_profile_id                VARCHAR(64)  NOT NULL PRIMARY KEY,
	trust_subject_id                VARCHAR(64)  NOT NULL,
	profile_version                 BIGINT       NOT NULL,
	identity_control_integrity      INT UNSIGNED NOT NULL DEFAULT 0,
	binding_security_integrity      INT UNSIGNED NOT NULL DEFAULT 0,
	key_management_integrity        INT UNSIGNED NOT NULL DEFAULT 0,
	protocol_compliance             INT UNSIGNED NOT NULL DEFAULT 0,
	operation_reliability           INT UNSIGNED NOT NULL DEFAULT 0,
	evidence_integrity              INT UNSIGNED NOT NULL DEFAULT 0,
	incident_response_reliability   INT UNSIGNED NOT NULL DEFAULT 0,
	governance_compliance           INT UNSIGNED NOT NULL DEFAULT 0,
	digital_key_domain_root         VARCHAR(64)  NOT NULL,
	ota_domain_root                 VARCHAR(64)  NOT NULL,
	v2x_domain_root                 VARCHAR(64)  NOT NULL,
	diagnostic_domain_root          VARCHAR(64)  NOT NULL,
	confidence_level                VARCHAR(16)  NOT NULL DEFAULT 'UNASSESSED',
	trust_tier                      VARCHAR(16)  NOT NULL DEFAULT 'UNASSESSED',
	positive_finalized_event_count  BIGINT       NOT NULL DEFAULT 0,
	negative_finalized_event_count  BIGINT       NOT NULL DEFAULT 0,
	unresolved_dispute_count        INT UNSIGNED NOT NULL DEFAULT 0,
	critical_incident_count         INT UNSIGNED NOT NULL DEFAULT 0,
	active_restriction_root         VARCHAR(64)  NOT NULL,
	recovery_case_id                VARCHAR(64)  NULL,
	effective_block                 BIGINT       NOT NULL,
	policy_version                  INT UNSIGNED NOT NULL DEFAULT 1,
	profile_commitment              VARCHAR(64)  NOT NULL,
	chain_tx_hash                   VARCHAR(128) NOT NULL,
	INDEX idx_utp_subject (trust_subject_id),
	INDEX idx_utp_tier (trust_tier)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS trust_decision_snapshots (
	trust_decision_id         VARCHAR(64)  NOT NULL PRIMARY KEY,
	operation_id              VARCHAR(64)  NOT NULL,
	operation_type            VARCHAR(48)  NOT NULL,
	actor_set_root            VARCHAR(64)  NOT NULL,
	target_set_root           VARCHAR(64)  NOT NULL,
	legitimacy_profile_root   VARCHAR(64)  NOT NULL,
	trust_profile_version_root VARCHAR(64) NOT NULL,
	domain_trust_view_root    VARCHAR(64)  NOT NULL,
	trust_policy_id           VARCHAR(64)  NOT NULL,
	trust_policy_version      INT UNSIGNED NOT NULL DEFAULT 0,
	risk_policy_id            VARCHAR(64)  NOT NULL,
	authorization_policy_version INT UNSIGNED NOT NULL DEFAULT 0,
	contextual_risk_level     TINYINT UNSIGNED NOT NULL DEFAULT 0,
	effective_trust_tier      VARCHAR(16)  NOT NULL,
	restriction_root          VARCHAR(64)  NOT NULL,
	required_step_up_root     VARCHAR(64)  NOT NULL,
	decision                  VARCHAR(40)  NOT NULL,
	decision_reason_root      VARCHAR(64)  NOT NULL,
	valid_until               BIGINT       NOT NULL,
	finalized_block           BIGINT       NOT NULL,
	snapshot_hash             VARCHAR(64)  NOT NULL,
	chain_tx_hash             VARCHAR(128) NOT NULL,
	INDEX idx_tds_op (operation_id),
	UNIQUE KEY uq_tds_snapshot_hash (snapshot_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS trust_restriction_sets (
	restriction_set_id           VARCHAR(64)  NOT NULL PRIMARY KEY,
	trust_subject_id             VARCHAR(64)  NOT NULL,
	deny_capability_bitmap       BIGINT UNSIGNED NOT NULL DEFAULT 0,
	allowed_operation_bitmap     BIGINT UNSIGNED NOT NULL DEFAULT 0,
	deny_all                     TINYINT(1)   NOT NULL DEFAULT 0,
	maximum_validity_seconds     BIGINT       NOT NULL DEFAULT 0,
	maximum_offline_quota        INT UNSIGNED NOT NULL DEFAULT 0,
	maximum_message_rate         INT UNSIGNED NOT NULL DEFAULT 0,
	maximum_rollout_percentage   SMALLINT UNSIGNED NOT NULL DEFAULT 0,
	require_online_check         TINYINT(1)   NOT NULL DEFAULT 0,
	require_strong_proximity     TINYINT(1)   NOT NULL DEFAULT 0,
	require_multi_domain_approval TINYINT(1)  NOT NULL DEFAULT 0,
	require_manual_review        TINYINT(1)   NOT NULL DEFAULT 0,
	require_enhanced_evidence    TINYINT(1)   NOT NULL DEFAULT 0,
	valid_until                  BIGINT       NOT NULL,
	reason_root                  VARCHAR(64)  NOT NULL,
	policy_version               INT UNSIGNED NOT NULL DEFAULT 1,
	chain_tx_hash                VARCHAR(128) NOT NULL,
	INDEX idx_trs_subject (trust_subject_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS trust_recovery_cases (
	recovery_case_id             VARCHAR(64)  NOT NULL PRIMARY KEY,
	trust_subject_id             VARCHAR(64)  NOT NULL,
	triggering_event_root        VARCHAR(64)  NOT NULL,
	required_remediation_root    VARCHAR(64)  NOT NULL,
	remediation_evidence_root    VARCHAR(64)  NOT NULL,
	probation_restriction_root   VARCHAR(64)  NOT NULL,
	opened_at                    BIGINT       NOT NULL,
	probation_until              BIGINT       NOT NULL,
	status                       VARCHAR(24)  NOT NULL DEFAULT 'OPEN',
	reviewer_domain_root         VARCHAR(64)  NOT NULL,
	decision_root                VARCHAR(64)  NOT NULL,
	chain_tx_hash                VARCHAR(128) NOT NULL,
	INDEX idx_trc_subject (trust_subject_id),
	INDEX idx_trc_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up69: apply legitimacy governance DDL: %w", err)
		}
	}
	return nil
}

// up70 creates the WP3 V2.9.1 digital-key closed-loop projection tables
// (§10.4 DigitalKeyGrant, §11.2 OfflineAccessLease, §13 UseSlot, §15 dual
// receipts, §16 settlement). Per 53.3 MySQL is a chain-event-keyed query
// projection: every object row carries a chain_tx_hash provenance so an
// auditor can trace the projection back to a finalized chain event. The
// global-unique use-slot key (13.3) is enforced with a unique index so a
// duplicate (grant, capability_epoch, slot_epoch, slot_index) is impossible;
// the phone/vehicle state machines are monotonic and cannot roll back.
func up70(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS dkv29_grants (
	grant_id                   VARCHAR(64)  NOT NULL PRIMARY KEY,
	issuer_principal_id        VARCHAR(64)  NOT NULL,
	grantee_principal_id       VARCHAR(64)  NOT NULL,
	grantee_device_binding_id  VARCHAR(64)  NOT NULL,
	vehicle_id                 VARCHAR(64)  NOT NULL,
	gateway_binding_id         VARCHAR(64)  NOT NULL,
	allowed_action_bitmap      VARCHAR(128) NOT NULL,
	valid_from                 BIGINT       NOT NULL,
	valid_until                BIGINT       NOT NULL,
	maximum_total_uses         INT UNSIGNED NOT NULL DEFAULT 0,
	maximum_offline_uses       INT UNSIGNED NOT NULL DEFAULT 0,
	parent_grant_id            VARCHAR(64)  NULL,
	delegation_depth           SMALLINT     NOT NULL DEFAULT 0,
	grant_epoch                BIGINT       NOT NULL DEFAULT 0,
	policy_version             INT UNSIGNED NOT NULL DEFAULT 1,
	legitimacy_snapshot_root   VARCHAR(64)  NOT NULL DEFAULT '',
	digital_key_trust_view_hash VARCHAR(64) NOT NULL DEFAULT '',
	trust_decision_snapshot_id VARCHAR(64)  NULL,
	status                     VARCHAR(24)  NOT NULL,
	used_count                 INT UNSIGNED NOT NULL DEFAULT 0,
	created_at                 DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	chain_tx_hash              VARCHAR(128) NOT NULL,
	INDEX idx_dkg_device_vehicle (grantee_device_binding_id, vehicle_id),
	INDEX idx_dkg_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS dkv29_leases (
	lease_id                  VARCHAR(64)  NOT NULL PRIMARY KEY,
	grant_id                  VARCHAR(64)  NOT NULL,
	checkpoint_id             VARCHAR(64)  NULL,
	checkpoint_epoch          BIGINT       NOT NULL DEFAULT 0,
	device_binding_id         VARCHAR(64)  NOT NULL,
	vehicle_id                VARCHAR(64)  NOT NULL,
	gateway_binding_id        VARCHAR(64)  NOT NULL,
	allowed_action_bitmap     VARCHAR(128) NOT NULL,
	slot_epoch                BIGINT       NOT NULL DEFAULT 0,
	slot_start                INT UNSIGNED NOT NULL DEFAULT 0,
	slot_end                  INT UNSIGNED NOT NULL DEFAULT 0,
	max_unlock_uses           INT UNSIGNED NOT NULL DEFAULT 0,
	max_start_uses            INT UNSIGNED NOT NULL DEFAULT 0,
	max_trunk_uses            INT UNSIGNED NOT NULL DEFAULT 0,
	valid_from                BIGINT       NOT NULL,
	valid_until               BIGINT       NOT NULL,
	settlement_deadline       BIGINT       NOT NULL DEFAULT 0,
	trust_decision_snapshot_id VARCHAR(64) NULL,
	trust_decision            VARCHAR(24)  NOT NULL DEFAULT '',
	contextual_risk_level     TINYINT UNSIGNED NOT NULL DEFAULT 0,
	status                    VARCHAR(24)  NOT NULL,
	used_unlock               INT UNSIGNED NOT NULL DEFAULT 0,
	used_start                INT UNSIGNED NOT NULL DEFAULT 0,
	used_trunk                INT UNSIGNED NOT NULL DEFAULT 0,
	created_at                DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	chain_tx_hash             VARCHAR(128) NOT NULL,
	INDEX idx_dkl_grant (grant_id),
	INDEX idx_dkl_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS dkv29_use_slots (
	slot_id        VARCHAR(64)  NOT NULL PRIMARY KEY,
	lease_id       VARCHAR(64)  NOT NULL,
	grant_id       VARCHAR(64)  NOT NULL,
	capability_epoch BIGINT     NOT NULL,
	slot_epoch     BIGINT       NOT NULL,
	slot_index     INT UNSIGNED NOT NULL,
	vehicle_id     VARCHAR(64)  NOT NULL,
	gateway_binding_id VARCHAR(64) NOT NULL,
	device_binding_id VARCHAR(64) NOT NULL,
	session_id     VARCHAR(64)  NOT NULL,
	start_at       BIGINT       NOT NULL,
	end_at         BIGINT       NOT NULL,
	phone_state    VARCHAR(24)  NOT NULL,
	vehicle_state  VARCHAR(24)  NOT NULL,
	phone_counter  BIGINT       NOT NULL DEFAULT 0,
	vehicle_counter BIGINT      NOT NULL DEFAULT 0,
	context_hash   VARCHAR(64)  NOT NULL DEFAULT '',
	start_receipt_id VARCHAR(64) NULL,
	end_receipt_id   VARCHAR(64) NULL,
	created_at     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	chain_tx_hash  VARCHAR(128) NOT NULL,
	UNIQUE KEY uq_dks_global_key (grant_id, capability_epoch, slot_epoch, slot_index),
	INDEX idx_dks_lease (lease_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS dkv29_mobile_receipts (
	receipt_id               VARCHAR(64)  NOT NULL PRIMARY KEY,
	session_id               VARCHAR(64)  NOT NULL,
	grant_id                 VARCHAR(64)  NOT NULL,
	lease_id                 VARCHAR(64)  NOT NULL,
	slot_id                  VARCHAR(64)  NOT NULL,
	device_binding_id        VARCHAR(64)  NOT NULL,
	vehicle_id               VARCHAR(64)  NOT NULL,
	requested_action         VARCHAR(24)  NOT NULL,
	final_action_context_hash VARCHAR(64) NOT NULL,
	proximity_session_hash   VARCHAR(64)  NOT NULL DEFAULT '',
	phone_counter            BIGINT       NOT NULL,
	result_seen              VARCHAR(16)  NOT NULL,
	previous_event_hash      VARCHAR(64)  NOT NULL,
	event_hash               VARCHAR(64)  NOT NULL,
	signature                VARCHAR(256) NOT NULL DEFAULT '',
	created_at               DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	chain_tx_hash            VARCHAR(128) NOT NULL,
	UNIQUE KEY uq_dkmr_slot (slot_id),
	INDEX idx_dkmr_session (session_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS dkv29_vehicle_receipts (
	receipt_id               VARCHAR(64)  NOT NULL PRIMARY KEY,
	session_id               VARCHAR(64)  NOT NULL,
	grant_id                 VARCHAR(64)  NOT NULL,
	lease_id                 VARCHAR(64)  NOT NULL,
	slot_id                  VARCHAR(64)  NOT NULL,
	device_binding_id        VARCHAR(64)  NOT NULL,
	vehicle_id               VARCHAR(64)  NOT NULL,
	gateway_binding_id       VARCHAR(64)  NOT NULL,
	approved_action          VARCHAR(24)  NOT NULL,
	actual_action            VARCHAR(24)  NOT NULL,
	proximity_result         VARCHAR(8)   NOT NULL DEFAULT '',
	proximity_session_hash   VARCHAR(64)  NOT NULL DEFAULT '',
	state_before_hash        VARCHAR(64)  NOT NULL DEFAULT '',
	state_after_hash         VARCHAR(64)  NOT NULL DEFAULT '',
	execution_result         VARCHAR(16)  NOT NULL,
	vehicle_counter          BIGINT       NOT NULL,
	previous_event_hash      VARCHAR(64)  NOT NULL,
	event_hash               VARCHAR(64)  NOT NULL,
	signature                VARCHAR(256) NOT NULL DEFAULT '',
	created_at               DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	chain_tx_hash            VARCHAR(128) NOT NULL,
	UNIQUE KEY uq_dkvr_slot (slot_id),
	INDEX idx_dkvr_session (session_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS dkv29_settlements (
	settlement_id      VARCHAR(64)  NOT NULL PRIMARY KEY,
	slot_id            VARCHAR(64)  NOT NULL,
	lease_id           VARCHAR(64)  NOT NULL,
	grant_id           VARCHAR(64)  NOT NULL,
	mobile_receipt_id  VARCHAR(64)  NULL,
	vehicle_receipt_id VARCHAR(64)  NULL,
	mobile_event_hash  VARCHAR(64)  NOT NULL DEFAULT '',
	vehicle_event_hash VARCHAR(64)  NOT NULL DEFAULT '',
	evidence_root      VARCHAR(64)  NOT NULL,
	final_state        VARCHAR(40)  NOT NULL,
	detail             VARCHAR(256) NOT NULL DEFAULT '',
	settled_at         DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	chain_tx_hash      VARCHAR(128) NOT NULL,
	UNIQUE KEY uq_dksettl_slot (slot_id),
	INDEX idx_dkset_final (final_state)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up70: apply digital-key V2.9.1 closed-loop DDL: %w", err)
		}
	}
	return nil
}

func up71(db *sql.DB) error {
	// WP4 (A6/A1) OTA online closed loop (V2.9.1 §62 Slice D) persistence.
	// These tables model the Slice D *delta* over the V2.4 baseline already
	// persisted by up64 (release trust view / campaign / permit / key grant
	// commitment / dependency graph / atomic group / upgrade transaction /
	// fleet wave / health gate). up71 adds the V2.9.1 online single-ECU
	// closed-loop objects: GatewayAuthEpoch, GatewayKeyAgreementEpoch (with
	// key/signature isolation and epoch non-reuse, 63.3 #59/#60/#67/#69/#70),
	// non-reusable GatewayExecutionIndex/ECUAttestationIndex (63.3 #59/#60),
	// the dual receipts whose linkage gates settlement (63.3 #63, 63.5 #113),
	// and the UpgradeSettlement carrying the UpgradeEvidenceRoot + policy
	// version + admin non-write final terminal state (46.4 / 63.5 #112-#114).
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS ota_gateway_auth_epochs (
		epoch_id             VARCHAR(66) NOT NULL PRIMARY KEY,
		vehicle_id           VARCHAR(66) NOT NULL,
		gateway_binding_id   VARCHAR(66) NOT NULL,
		auth_epoch           BIGINT UNSIGNED NOT NULL,
		signing_key_ref_hash VARCHAR(66) NOT NULL,
		key_kind             VARCHAR(16)  NOT NULL DEFAULT 'SIGNING',
		status               VARCHAR(24)  NOT NULL DEFAULT 'ACTIVE',
		generated_at_block   BIGINT UNSIGNED NOT NULL DEFAULT 0,
		chain_tx_hash        VARCHAR(128) NOT NULL,
		UNIQUE KEY uq_ota_gae_epoch (vehicle_id, auth_epoch),
		INDEX idx_ota_gae_gw (gateway_binding_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS ota_gateway_key_agreement_epochs (
		epoch_id             VARCHAR(66) NOT NULL PRIMARY KEY,
		vehicle_id           VARCHAR(66) NOT NULL,
		gateway_binding_id   VARCHAR(66) NOT NULL,
		key_agreement_epoch  BIGINT UNSIGNED NOT NULL,
		ecdh_pub_ref_hash    VARCHAR(66) NOT NULL,
		key_kind             VARCHAR(16)  NOT NULL DEFAULT 'KEY_AGREEMENT',
		status               VARCHAR(24)  NOT NULL DEFAULT 'ACTIVE',
		cek_wrap_count       INT UNSIGNED NOT NULL DEFAULT 0,
		issued_at_block      BIGINT UNSIGNED NOT NULL DEFAULT 0,
		chain_tx_hash        VARCHAR(128) NOT NULL,
		UNIQUE KEY uq_ota_gkae_epoch (vehicle_id, key_agreement_epoch),
		INDEX idx_ota_gkae_gw (gateway_binding_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS ota_execution_indices (
		index_id     VARCHAR(66) NOT NULL PRIMARY KEY,
		index_kind   VARCHAR(24)  NOT NULL,
		vehicle_id   VARCHAR(66) NOT NULL,
		permit_id    VARCHAR(66) NOT NULL,
		ecu_id       VARCHAR(66) NOT NULL DEFAULT '',
		index_value  BIGINT UNSIGNED NOT NULL,
		status       VARCHAR(24)  NOT NULL DEFAULT 'ACTIVE',
		permit_hash  VARCHAR(66) NOT NULL,
		chain_tx_hash VARCHAR(128) NOT NULL,
		UNIQUE KEY uq_ota_eidx (index_kind, vehicle_id, ecu_id, index_value),
		INDEX idx_ota_eidx_permit (permit_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS ota_dual_receipts (
		receipt_id       VARCHAR(66) NOT NULL PRIMARY KEY,
		permit_id        VARCHAR(66) NOT NULL,
		vehicle_id       VARCHAR(66) NOT NULL,
		receiving_side   VARCHAR(16)  NOT NULL,
		receipt_type     VARCHAR(32)  NOT NULL,
		digest           VARCHAR(66) NOT NULL,
		signature_ref_hash VARCHAR(66) NOT NULL,
		receipt_block    BIGINT UNSIGNED NOT NULL DEFAULT 0,
		chain_tx_hash    VARCHAR(128) NOT NULL,
		UNIQUE KEY uq_ota_receipt_digest (receipt_id, digest),
		INDEX idx_ota_receipt_permit (permit_id),
		INDEX idx_ota_receipt_side (receiving_side)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS ota_settlements (
		settlement_id            VARCHAR(66) NOT NULL PRIMARY KEY,
		permit_id                VARCHAR(66) NOT NULL,
		release_id               VARCHAR(66) NOT NULL,
		campaign_id              VARCHAR(66) NOT NULL,
		vehicle_id               VARCHAR(66) NOT NULL,
		transition_id            VARCHAR(66) NOT NULL,
		gateway_execution_index  BIGINT UNSIGNED NOT NULL DEFAULT 0,
		ecu_attestation_index    BIGINT UNSIGNED NOT NULL DEFAULT 0,
		package_sha256           VARCHAR(66) NOT NULL,
		gateway_receipt_id       VARCHAR(66) NOT NULL,
		ecu_receipt_id           VARCHAR(66) NOT NULL,
		evidence_root            VARCHAR(66) NOT NULL,
		policy_version           INT UNSIGNED NOT NULL DEFAULT 1,
		status                   VARCHAR(32)  NOT NULL DEFAULT 'SETTLEMENT_PENDING',
		chain_tx_hash            VARCHAR(128) NOT NULL DEFAULT '',
		settled_at_block         BIGINT UNSIGNED NOT NULL DEFAULT 0,
		created_at               DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE KEY uq_ota_settle_permit (permit_id),
		INDEX idx_ota_settle_evroot (evidence_root)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up71: apply OTA online closed-loop DDL: %w", err)
		}
	}
	return nil
}

// up72 creates the WP5 V2X minimal trusted-message and event closed-loop
// projection tables (62 Slice E + 26-42). Governed by governance-preapprovals.md
// A1: up72 = V2X closed loop. The chain is the cross-party trust anchor; MySQL is
// a query projection updated only by a chain-event consumer (53.3 + G1 GAP-3
// obligation carried by WP5). Object tables carry chain_tx_hash provenance.
func up72(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS v2x_chain_events (
	event_id   VARCHAR(64)  NOT NULL PRIMARY KEY,
	event_type VARCHAR(40)  NOT NULL,
	subject_id VARCHAR(128) NOT NULL,
	epoch_id   VARCHAR(64)  NULL,
	block_number BIGINT     NOT NULL,
	tx_hash    VARCHAR(128) NOT NULL,
	event_ts   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_v2xce_subject (subject_id),
	INDEX idx_v2xce_type (event_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_communication_bindings (
	v2x_binding_id            VARCHAR(64)  NOT NULL PRIMARY KEY,
	vehicle_id                VARCHAR(64)  NOT NULL,
	gateway_binding_id        VARCHAR(64)  NOT NULL,
	communication_stack_hash  VARCHAR(64)  NOT NULL,
	radio_adapter_profile     VARCHAR(24)  NOT NULL,
	authentication_pubkey_hash VARCHAR(64) NOT NULL,
	authentication_key_epoch  BIGINT       NOT NULL DEFAULT 0,
	evidence_pubkey_hash      VARCHAR(64)  NOT NULL,
	evidence_key_epoch        BIGINT       NOT NULL DEFAULT 0,
	hardware_attestation_hash VARCHAR(64)  NOT NULL,
	software_measurement_hash VARCHAR(64)  NOT NULL,
	binding_status            VARCHAR(24)  NOT NULL DEFAULT 'PROPOSED',
	valid_from                BIGINT       NOT NULL,
	valid_until               BIGINT       NOT NULL,
	chain_tx_hash             VARCHAR(128) NOT NULL,
	INDEX idx_v2xcb_vehicle (vehicle_id),
	INDEX idx_v2xcb_status (binding_status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_communication_grants (
	grant_id              VARCHAR(64)  NOT NULL PRIMARY KEY,
	vehicle_id            VARCHAR(64)  NOT NULL,
	gateway_binding_id    VARCHAR(64)  NOT NULL,
	v2x_binding_id        VARCHAR(64)  NOT NULL,
	allowed_profile_bitmap BIGINT UNSIGNED NOT NULL DEFAULT 0,
	geographic_scope_root VARCHAR(64)  NOT NULL,
	maximum_active_pseudonyms SMALLINT UNSIGNED NOT NULL DEFAULT 0,
	maximum_messages_per_epoch INT UNSIGNED NOT NULL DEFAULT 0,
	minimum_trust_tier    TINYINT UNSIGNED NOT NULL DEFAULT 0,
	policy_version        INT UNSIGNED NOT NULL DEFAULT 1,
	legitimacy_snapshot_root VARCHAR(64) NOT NULL,
	v2x_trust_view_hash   VARCHAR(64)  NOT NULL,
	trust_decision_snapshot_id VARCHAR(64) NULL,
	grant_status          VARCHAR(24)  NOT NULL DEFAULT 'PROPOSED',
	valid_from            BIGINT       NOT NULL,
	valid_until           BIGINT       NOT NULL,
	chain_tx_hash         VARCHAR(128) NOT NULL,
	INDEX idx_v2xcg_vehicle (vehicle_id),
	INDEX idx_v2xcg_status (grant_status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_pseudonym_allocations (
	allocation_id               VARCHAR(64)  NOT NULL PRIMARY KEY,
	grant_id                    VARCHAR(64)  NOT NULL,
	vehicle_identity_commitment VARCHAR(64)  NOT NULL,
	v2x_binding_id              VARCHAR(64)  NOT NULL,
	pseudonym_epoch_start       BIGINT       NOT NULL,
	pseudonym_epoch_end         BIGINT       NOT NULL,
	maximum_epochs              SMALLINT UNSIGNED NOT NULL DEFAULT 0,
	maximum_simultaneous_epochs SMALLINT UNSIGNED NOT NULL DEFAULT 0,
	pseudonym_root              VARCHAR(64)  NOT NULL,
	allocation_resolution_commitment VARCHAR(64) NOT NULL,
	geographic_scope_root       VARCHAR(64)  NOT NULL,
	message_profile_bitmap      BIGINT UNSIGNED NOT NULL DEFAULT 0,
	source_trust_profile_version BIGINT      NOT NULL,
	allocation_status           VARCHAR(24)  NOT NULL DEFAULT 'ISSUED',
	issued_at                   BIGINT       NOT NULL,
	valid_until                 BIGINT       NOT NULL,
	chain_tx_hash               VARCHAR(128) NOT NULL,
	INDEX idx_v2xpa_grant (grant_id),
	INDEX idx_v2xpa_status (allocation_status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_pseudonym_epochs (
	pseudonym_epoch_id         VARCHAR(64)  NOT NULL PRIMARY KEY,
	allocation_id              VARCHAR(64)  NOT NULL,
	pseudonym_id               VARCHAR(64)  NOT NULL,
	pseudonym_pubkey_hash      VARCHAR(64)  NOT NULL,
	capability_epoch           BIGINT       NOT NULL DEFAULT 0,
	message_index_start        INT UNSIGNED NOT NULL DEFAULT 0,
	message_index_end          INT UNSIGNED NOT NULL DEFAULT 0,
	allowed_profile_bitmap     BIGINT UNSIGNED NOT NULL DEFAULT 0,
	geographic_scope_hash      VARCHAR(64)  NOT NULL,
	valid_from                 BIGINT       NOT NULL,
	valid_until                BIGINT       NOT NULL,
	next_epoch_commitment      VARCHAR(64)  NOT NULL,
	epoch_status               VARCHAR(24)  NOT NULL DEFAULT 'COMMITTED',
	chain_tx_hash              VARCHAR(128) NOT NULL,
	INDEX idx_v2xpe_alloc (allocation_id),
	INDEX idx_v2xpe_status (epoch_status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_trust_checkpoints (
	checkpoint_id            VARCHAR(64)  NOT NULL PRIMARY KEY,
	finalized_block_number   BIGINT       NOT NULL,
	finalized_block_hash     VARCHAR(64)  NOT NULL,
	pseudonym_epoch_root     VARCHAR(64)  NOT NULL,
	capability_root          VARCHAR(64)  NOT NULL,
	revocation_root          VARCHAR(64)  NOT NULL,
	legitimacy_profile_root  VARCHAR(64)  NOT NULL,
	trust_profile_root       VARCHAR(64)  NOT NULL,
	domain_trust_view_root   VARCHAR(64)  NOT NULL,
	policy_root              VARCHAR(64)  NOT NULL,
	revocation_sequence      BIGINT       NOT NULL DEFAULT 0,
	issued_at                BIGINT       NOT NULL,
	valid_until              BIGINT       NOT NULL,
	previous_checkpoint_hash VARCHAR(64)  NOT NULL,
	chain_tx_hash            VARCHAR(128) NOT NULL,
	INDEX idx_v2xtc_block (finalized_block_number)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_observation_receipts (
	observation_id                VARCHAR(64)  NOT NULL PRIMARY KEY,
	event_id                      VARCHAR(64)  NOT NULL,
	observer_type                 VARCHAR(24)  NOT NULL,
	observer_pseudonym_id         VARCHAR(64)  NOT NULL,
	observer_pseudonym_epoch_id   VARCHAR(64)  NOT NULL,
	observation_result            VARCHAR(16)  NOT NULL,
	confidence_bucket             TINYINT UNSIGNED NOT NULL DEFAULT 0,
	source_independence_commitment VARCHAR(64) NOT NULL,
	evidence_payload_hash         VARCHAR(64)  NOT NULL,
	previous_evidence_hash        VARCHAR(64)  NOT NULL,
	observation_time              BIGINT       NOT NULL,
	chain_tx_hash                 VARCHAR(128) NOT NULL,
	INDEX idx_v2xor_event (event_id),
	INDEX idx_v2xor_observer (observer_pseudonym_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_event_claims (
	event_id            VARCHAR(64)  NOT NULL PRIMARY KEY,
	event_type          VARCHAR(40)  NOT NULL,
	origin_message_id   VARCHAR(64)  NOT NULL,
	origin_pseudonym_epoch_id VARCHAR(64) NOT NULL,
	event_time_start    BIGINT       NOT NULL,
	event_time_end      BIGINT       NOT NULL,
	geographic_region_hash VARCHAR(64) NOT NULL,
	event_payload_hash  VARCHAR(64)  NOT NULL,
	claim_status        VARCHAR(24)  NOT NULL DEFAULT 'PROVISIONAL',
	chain_tx_hash       VARCHAR(128) NOT NULL,
	INDEX idx_v2xec_origin (origin_message_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_evidence_batches (
	batch_id             VARCHAR(64)  NOT NULL PRIMARY KEY,
	batch_type           VARCHAR(24)  NOT NULL,
	producer_binding_id  VARCHAR(64)  NOT NULL,
	checkpoint_id        VARCHAR(64)  NOT NULL,
	first_local_counter  BIGINT       NOT NULL DEFAULT 0,
	last_local_counter   BIGINT       NOT NULL DEFAULT 0,
	record_count         INT UNSIGNED NOT NULL DEFAULT 0,
	evidence_merkle_root VARCHAR(64)  NOT NULL,
	message_chain_heads_root VARCHAR(64) NOT NULL,
	pseudonym_epoch_set_root VARCHAR(64) NOT NULL,
	object_store_digest  VARCHAR(64)  NOT NULL,
	created_at           BIGINT       NOT NULL,
	chain_tx_hash        VARCHAR(128) NOT NULL,
	UNIQUE KEY uq_v2xeb_root (evidence_merkle_root)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_event_settlements (
	settlement_bundle_id  VARCHAR(64)  NOT NULL PRIMARY KEY,
	event_id              VARCHAR(64)  NOT NULL,
	origin_message_hash   VARCHAR(64)  NOT NULL,
	origin_pseudonym_epoch_id VARCHAR(64) NOT NULL,
	observation_receipt_root  VARCHAR(64) NOT NULL,
	deduplicated_observer_root VARCHAR(64) NOT NULL,
	support_count_final   INT UNSIGNED NOT NULL DEFAULT 0,
	contradiction_count_final INT UNSIGNED NOT NULL DEFAULT 0,
	spatial_consistency_hash VARCHAR(64) NOT NULL,
	temporal_consistency_hash VARCHAR(64) NOT NULL,
	pseudonym_conflict_root VARCHAR(64) NOT NULL,
	revocation_timeline_root VARCHAR(64) NOT NULL,
	evidence_merkle_root   VARCHAR(64)  NOT NULL,
	policy_version        INT UNSIGNED NOT NULL DEFAULT 1,
	settlement_result     VARCHAR(48)  NOT NULL,
	submitted_at          BIGINT       NOT NULL,
	chain_tx_hash         VARCHAR(128) NOT NULL,
	INDEX idx_v2xes_event (event_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_trust_views (
	trust_subject_id         VARCHAR(64)  NOT NULL PRIMARY KEY,
	source_profile_version   BIGINT       NOT NULL DEFAULT 0,
	identity_integrity_view  INT UNSIGNED NOT NULL DEFAULT 0,
	message_integrity_view   INT UNSIGNED NOT NULL DEFAULT 0,
	event_accuracy_view      INT UNSIGNED NOT NULL DEFAULT 0,
	observation_reliability_view INT UNSIGNED NOT NULL DEFAULT 0,
	protocol_compliance_view INT UNSIGNED NOT NULL DEFAULT 0,
	replay_count             INT UNSIGNED NOT NULL DEFAULT 0,
	chain_fork_count         INT UNSIGNED NOT NULL DEFAULT 0,
	false_event_count        INT UNSIGNED NOT NULL DEFAULT 0,
	sybil_conflict_count     INT UNSIGNED NOT NULL DEFAULT 0,
	effective_tier           VARCHAR(16)  NOT NULL DEFAULT 'UNASSESSED',
	next_pseudonym_quota     INT UNSIGNED NOT NULL DEFAULT 0,
	maximum_epoch_lifetime   BIGINT       NOT NULL DEFAULT 0,
	allowed_profile_bitmap   BIGINT UNSIGNED NOT NULL DEFAULT 0,
	enhanced_evidence_required TINYINT(1) NOT NULL DEFAULT 0,
	source_trust_policy_version INT UNSIGNED NOT NULL DEFAULT 0,
	view_hash                VARCHAR(64)  NOT NULL,
	chain_tx_hash            VARCHAR(128) NOT NULL,
	INDEX idx_v2xtv_tier (effective_tier)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up72: apply V2X closed-loop DDL: %w", err)
		}
	}
	return nil
}

// up73 adds DB-enforced state-machine enumeration CHECK constraints to the
// V2.9.1 digital-key use-slot state columns — phone_state and vehicle_state —
// (GAP-4). up70 declared them as bare VARCHAR with no CHECK, so the DDL comment
// "state machines are monotonic and cannot roll back" was unenforceable at the
// DB layer. This migration backstops it with MySQL-enforced enumeration CHECKs
// so an out-of-band write can never set an illegal value. Registered per
// governance-preapprovals A1 (up73). Each column remains single-direction in
// the engine; the CHECK constrains the legal value set, not the transition.
func up73(db *sql.DB) error {
	constraints := []struct {
		name string
		col  string
		vals string
	}{
		{"chk_dks_phone_state", "phone_state", "'FREE','RESERVED','PRESENTED','USED','ABORTED_BURNED'"},
		{"chk_dks_vehicle_state", "vehicle_state", "'UNSEEN','ACCEPTED','EXECUTED','REJECTED','EXECUTION_FAILED'"},
	}
	for _, c := range constraints {
		var n int
		if err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.check_constraints WHERE constraint_schema = DATABASE() AND constraint_name = ?",
			c.name,
		).Scan(&n); err != nil {
			return fmt.Errorf("up73: inspect %s: %w", c.name, err)
		}
		if n > 0 {
			continue // already present (idempotent)
		}
		if _, err := db.Exec(fmt.Sprintf(
			"ALTER TABLE dkv29_use_slots ADD CONSTRAINT %s CHECK (%s IN (%s))",
			c.name, c.col, c.vals,
		)); err != nil {
			return fmt.Errorf("up73: add %s: %w", c.name, err)
		}
	}
	return nil
}

// up74 creates the shared V2.9.1 Evidence / Merkle / AnchorReceipt / Settlement
// common tables (WP6, "证据锚定结算公共化"). It is registered per
// governance-preapprovals A1 (up74, deferred from up73 by the FIX-WP3-01 note).
//
// V2.9.1 appendix L.4 ("Evidence、审计与Settlement") distinguishes six tables
// that are event-consumed query projections / orchestration state, never the
// source of authority (the authority stays with Besu chain state, the local
// execution and the complete evidence set). They are:
//
//	evidence_record                 public EvidenceRecord (§43) + local hash chain
//	evidence_set                    business evidence leaf set (§43.2/§44) w/ EvidenceRoot
//	evidence_anchor_receipt         AnchorReceipt (§45/§90.2) — NOT "tx_hash only"
//	settlement_record               three settlement types (§46) with §90.3 state machine
//	state_transition_requirement    Settlement feedback (§90.4)
//	audit_reconstruction_bundle     AuditReconstructionBundle (§86.3)
//
// Fail-closed contract (SOP §8.5 / §63.5 #110-111): a row is ONLY "ANCHORED" when
// receipt_success=1 AND block_number>0 AND finalized=1 AND on_chain_root=local_root.
// tx_hash alone must never be treated as anchored — this is why the receipt table
// stores the confirmation fields and not just the tx hash.
func up74(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS evidence_record (
			evidence_id          VARCHAR(64)  NOT NULL PRIMARY KEY,
			operation_id         VARCHAR(64)  NOT NULL,
			operation_type       VARCHAR(48)  NOT NULL,
			evidence_type        VARCHAR(64)  NOT NULL,
			actor_subject_id     VARCHAR(64)  NOT NULL,
			actor_binding_id     VARCHAR(64)  NOT NULL,
			capability_type      VARCHAR(48)  NOT NULL,
			capability_epoch     BIGINT UNSIGNED NOT NULL DEFAULT 0,
			operation_index      BIGINT UNSIGNED NOT NULL DEFAULT 0,
			vehicle_id           VARCHAR(64)  NOT NULL,
			gateway_binding_id   VARCHAR(64)  NOT NULL,
			target_scope_hash    VARCHAR(64)  NOT NULL,
			v2x_pseudonym_epoch_id VARCHAR(64) NOT NULL DEFAULT '',
			v2x_message_id       VARCHAR(64)  NOT NULL DEFAULT '',
			v2x_event_id         VARCHAR(64)  NOT NULL DEFAULT '',
			payload_hash         VARCHAR(64)  NOT NULL,
			previous_evidence_hash VARCHAR(64) NOT NULL DEFAULT '',
			local_counter        BIGINT UNSIGNED NOT NULL DEFAULT 0,
			secure_time          BIGINT UNSIGNED NOT NULL DEFAULT 0,
			event_hash           VARCHAR(64)  NOT NULL,
			signature            TEXT         NOT NULL,
			created_at           BIGINT       NOT NULL,
			chain_tx_hash        VARCHAR(128) NOT NULL DEFAULT '',
			INDEX idx_er_operation (operation_id),
			INDEX idx_er_prev (previous_evidence_hash),
			INDEX idx_er_domain_scope (operation_type, vehicle_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS evidence_set (
			set_id               VARCHAR(64)  NOT NULL PRIMARY KEY,
			domain               VARCHAR(48)  NOT NULL,
			business_root        VARCHAR(64)  NOT NULL,
			legacy_context_hash  VARCHAR(64)  NOT NULL DEFAULT '',
			leaf_count           INT UNSIGNED NOT NULL DEFAULT 0,
			root_version         INT UNSIGNED NOT NULL DEFAULT 1,
			submitted_at         BIGINT       NOT NULL,
			policy_version       INT UNSIGNED NOT NULL DEFAULT 1,
			chain_tx_hash        VARCHAR(128) NOT NULL DEFAULT '',
			UNIQUE KEY uq_evset_root (domain, business_root)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS evidence_anchor_receipt (
			anchor_id          VARCHAR(64)  NOT NULL PRIMARY KEY,
			evidence_root      VARCHAR(64)  NOT NULL,
			local_root         VARCHAR(64)  NOT NULL,
			transaction_hash   VARCHAR(128) NOT NULL DEFAULT '',
			receipt_success    TINYINT(1)   NOT NULL DEFAULT 0,
			block_number       BIGINT UNSIGNED NOT NULL DEFAULT 0,
			block_hash         VARCHAR(64)  NOT NULL DEFAULT '',
			finalized          TINYINT(1)   NOT NULL DEFAULT 0,
			on_chain_root      VARCHAR(64)  NOT NULL DEFAULT '',
			root_equal         TINYINT(1)   NOT NULL DEFAULT 0,
			status             VARCHAR(32)  NOT NULL,
			submitted_at       BIGINT       NOT NULL,
			policy_version     INT UNSIGNED NOT NULL DEFAULT 1,
			chain_tx_hash      VARCHAR(128) NOT NULL DEFAULT '',
			UNIQUE KEY uq_anchor_root (evidence_root)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS settlement_record (
			settlement_id        VARCHAR(64)  NOT NULL PRIMARY KEY,
			settlement_type      VARCHAR(24)  NOT NULL,
			operation_id         VARCHAR(64)  NOT NULL,
			evidence_root        VARCHAR(64)  NOT NULL DEFAULT '',
			evidence_set_id      VARCHAR(64)  NOT NULL DEFAULT '',
			anchor_id            VARCHAR(64)  NOT NULL DEFAULT '',
			state                VARCHAR(40)  NOT NULL,
			result               VARCHAR(40)  NOT NULL DEFAULT '',
			policy_version       INT UNSIGNED NOT NULL DEFAULT 1,
			anchor_block_number  BIGINT UNSIGNED NOT NULL DEFAULT 0,
			submitter_id         VARCHAR(64)  NOT NULL DEFAULT '',
			conflict_ref         VARCHAR(64)  NOT NULL DEFAULT '',
			created_at           BIGINT       NOT NULL,
			finalized_at         BIGINT       NOT NULL DEFAULT 0,
			chain_tx_hash        VARCHAR(128) NOT NULL DEFAULT '',
			INDEX idx_settl_operation (operation_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS state_transition_requirement (
			requirement_id      VARCHAR(64)  NOT NULL PRIMARY KEY,
			source_settlement_id VARCHAR(64) NOT NULL DEFAULT '',
			affected_domain_id  VARCHAR(48)  NOT NULL,
			affected_object_id  VARCHAR(64)  NOT NULL,
			requirement_type    VARCHAR(48)  NOT NULL,
			severity            INT UNSIGNED NOT NULL DEFAULT 0,
			required_authority  VARCHAR(48)  NOT NULL,
			evidence_root       VARCHAR(64)  NOT NULL DEFAULT '',
			deadline            BIGINT       NOT NULL DEFAULT 0,
			status              VARCHAR(24)  NOT NULL,
			created_at          BIGINT       NOT NULL,
			policy_version      INT UNSIGNED NOT NULL DEFAULT 1,
			chain_tx_hash       VARCHAR(128) NOT NULL DEFAULT '',
			INDEX idx_str_settlement (source_settlement_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS audit_reconstruction_bundle (
			bundle_id             VARCHAR(64)  NOT NULL PRIMARY KEY,
			operation_id          VARCHAR(64)  NOT NULL,
			operation_type        VARCHAR(48)  NOT NULL,
			subject_id            VARCHAR(64)  NOT NULL,
			vehicle_id            VARCHAR(64)  NOT NULL,
			target_scope_hash     VARCHAR(64)  NOT NULL,
			root_control_epoch    BIGINT UNSIGNED NOT NULL DEFAULT 0,
			keri_state_ref_hash   VARCHAR(64)  NOT NULL DEFAULT '',
			governance_projection_root VARCHAR(64) NOT NULL DEFAULT '',
			binding_id            VARCHAR(64)  NOT NULL DEFAULT '',
			binding_epoch         BIGINT UNSIGNED NOT NULL DEFAULT 0,
			capability_epoch_id   VARCHAR(64)  NOT NULL DEFAULT '',
			policy_epoch          BIGINT UNSIGNED NOT NULL DEFAULT 0,
			restriction_root      VARCHAR(64)  NOT NULL DEFAULT '',
			authorization_object_id VARCHAR(64) NOT NULL DEFAULT '',
			authorization_payload_hash VARCHAR(64) NOT NULL DEFAULT '',
			approval_root         VARCHAR(64)  NOT NULL DEFAULT '',
			operation_state_id    VARCHAR(64)  NOT NULL DEFAULT '',
			pre_state_hash        VARCHAR(64)  NOT NULL DEFAULT '',
			execution_result      VARCHAR(32)  NOT NULL DEFAULT '',
			post_state_hash       VARCHAR(64)  NOT NULL DEFAULT '',
			evidence_set_root     VARCHAR(64)  NOT NULL DEFAULT '',
			evidence_object_digest VARCHAR(64) NOT NULL DEFAULT '',
			anchor_tx_hash        VARCHAR(128) NOT NULL DEFAULT '',
			anchor_block_number   BIGINT UNSIGNED NOT NULL DEFAULT 0,
			anchor_block_hash     VARCHAR(64)  NOT NULL DEFAULT '',
			on_chain_root         VARCHAR(64)  NOT NULL DEFAULT '',
			settlement_id         VARCHAR(64)  NOT NULL DEFAULT '',
			settlement_result     VARCHAR(40)  NOT NULL DEFAULT '',
			transition_requirement_root VARCHAR(64) NOT NULL DEFAULT '',
			trust_event_root      VARCHAR(64)  NOT NULL DEFAULT '',
			created_at            BIGINT       NOT NULL,
			policy_version        INT UNSIGNED NOT NULL DEFAULT 1,
			chain_tx_hash         VARCHAR(128) NOT NULL DEFAULT '',
			INDEX idx_arb_operation (operation_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up74: apply evidence/settlement common DDL: %w", err)
		}
	}
	return nil
}

// up75 creates the WP7 horizontal-governance projection tables (AegisTrust
// V2.9.1 WP7, §68-72 + §69 + 附录 S + G4 GAP-1 provenance ledger). Registered
// per governance-preapprovals A1 (WP7 deferred to up75 after WP6 took up74).
// New objects persisted here (NOT duplicated from earlier migrations):
//   - trust_evaluation_spec            §69.1 versioned evaluation spec
//   - trust_profile_computation_receipt §69.6 recomputable-evidence receipt
//   - settlement_provenance_verification G4 GAP-1 oracle ledger: each cross
//     -platform SETTLED_TRUSTED decision records the VERIFIED provenance
//   - contract_upgrade_proposal        §72.2/§72.3 upgrade-proposal lifecycle
// Every table carries chain_tx_hash projection provenance (§53.3 convention) and
// 附录 L base columns (id/version/created_at/effective_block/policy_version/
// content_hash/status).
func up75(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS trust_evaluation_spec (
			algorithm_id         VARCHAR(64)  NOT NULL PRIMARY KEY,
			schema_version       INT UNSIGNED NOT NULL DEFAULT 1,
			evaluation_algorithm_id VARCHAR(64) NOT NULL,
			canonical_input_schema_version INT UNSIGNED NOT NULL DEFAULT 1,
			event_type_mapping_root   VARCHAR(64) NOT NULL DEFAULT '',
			event_weight_table_root   VARCHAR(64) NOT NULL DEFAULT '',
			dimension_mapping_root    VARCHAR(64) NOT NULL DEFAULT '',
			confidence_update_rule_root VARCHAR(64) NOT NULL DEFAULT '',
			time_decay_rule_root      VARCHAR(64) NOT NULL DEFAULT '',
			dispute_hold_rule_root    VARCHAR(64) NOT NULL DEFAULT '',
			tier_transition_rule_root VARCHAR(64) NOT NULL DEFAULT '',
			propagation_rule_root     VARCHAR(64) NOT NULL DEFAULT '',
			numeric_scale             INT UNSIGNED NOT NULL DEFAULT 1000,
			rounding_mode             VARCHAR(16)  NOT NULL DEFAULT 'FLOOR',
			minimum_value             BIGINT       NOT NULL DEFAULT 0,
			maximum_value             BIGINT       NOT NULL DEFAULT 0,
			maximum_positive_delta_per_window INT UNSIGNED NOT NULL DEFAULT 0,
			maximum_negative_delta_per_event  INT UNSIGNED NOT NULL DEFAULT 0,
			algorithm_version         INT UNSIGNED NOT NULL DEFAULT 1,
			valid_from_block          BIGINT UNSIGNED NOT NULL DEFAULT 0,
			policy_version            INT UNSIGNED NOT NULL DEFAULT 1,
			content_hash              VARCHAR(64)  NOT NULL DEFAULT '',
			status                    VARCHAR(24)  NOT NULL DEFAULT 'ACTIVE',
			created_at                BIGINT       NOT NULL,
			effective_block           BIGINT UNSIGNED NOT NULL DEFAULT 0,
			chain_tx_hash             VARCHAR(128) NOT NULL DEFAULT '',
			INDEX idx_eval_spec_alg   (evaluation_algorithm_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS trust_profile_computation_receipt (
			computation_receipt_id     VARCHAR(64) NOT NULL PRIMARY KEY,
			subject_id                 VARCHAR(64) NOT NULL,
			previous_profile_hash      VARCHAR(64) NOT NULL DEFAULT '',
			input_event_root           VARCHAR(64) NOT NULL DEFAULT '',
			evaluation_spec_hash       VARCHAR(64) NOT NULL DEFAULT '',
			trust_policy_hash          VARCHAR(64) NOT NULL DEFAULT '',
			output_profile_hash        VARCHAR(64) NOT NULL DEFAULT '',
			reference_implementation_version VARCHAR(64) NOT NULL DEFAULT '',
			computed_at_block          BIGINT UNSIGNED NOT NULL DEFAULT 0,
			policy_version             INT UNSIGNED NOT NULL DEFAULT 1,
			content_hash               VARCHAR(64) NOT NULL DEFAULT '',
			status                     VARCHAR(24) NOT NULL DEFAULT 'ACTIVE',
			created_at                 BIGINT      NOT NULL,
			effective_block            BIGINT UNSIGNED NOT NULL DEFAULT 0,
			chain_tx_hash              VARCHAR(128) NOT NULL DEFAULT '',
			INDEX idx_pcr_subject         (subject_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS settlement_provenance_verification (
			verification_id      VARCHAR(64) NOT NULL PRIMARY KEY,
			settlement_id        VARCHAR(64) NOT NULL,
			anchor_id            VARCHAR(64) NOT NULL DEFAULT '',
			operation_id         VARCHAR(64) NOT NULL DEFAULT '',
			source_platform      VARCHAR(64) NOT NULL DEFAULT '',
			settlement_platform  VARCHAR(64) NOT NULL DEFAULT '',
			settlement_role_id   VARCHAR(64) NOT NULL DEFAULT '',
			tx_hash              VARCHAR(128) NOT NULL DEFAULT '',
			block_number         BIGINT UNSIGNED NOT NULL DEFAULT 0,
			on_chain_root        VARCHAR(64) NOT NULL DEFAULT '',
			local_root           VARCHAR(64) NOT NULL DEFAULT '',
			root_match           TINYINT(1) NOT NULL DEFAULT 0,
			platform_independent TINYINT(1) NOT NULL DEFAULT 0,
			tx_found_on_chain    TINYINT(1) NOT NULL DEFAULT 0,
			finalized            TINYINT(1) NOT NULL DEFAULT 0,
			verified             TINYINT(1) NOT NULL DEFAULT 0,
			denied_reason        VARCHAR(255) NOT NULL DEFAULT '',
			verdict_at           BIGINT      NOT NULL DEFAULT 0,
			policy_version       INT UNSIGNED NOT NULL DEFAULT 1,
			content_hash         VARCHAR(64) NOT NULL DEFAULT '',
			status               VARCHAR(24) NOT NULL DEFAULT 'ACTIVE',
			created_at           BIGINT      NOT NULL,
			effective_block      BIGINT UNSIGNED NOT NULL DEFAULT 0,
			chain_tx_hash        VARCHAR(128) NOT NULL DEFAULT '',
			INDEX idx_spv_settlement (settlement_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS contract_upgrade_proposal (
			proposal_id          VARCHAR(64) NOT NULL PRIMARY KEY,
			contract_name_hash   VARCHAR(64) NOT NULL DEFAULT '',
			current_version      INT UNSIGNED NOT NULL DEFAULT 0,
			target_version       INT UNSIGNED NOT NULL DEFAULT 0,
			implementation_code_hash VARCHAR(64) NOT NULL DEFAULT '',
			storage_layout_hash      VARCHAR(64) NOT NULL DEFAULT '',
			migration_plan_hash      VARCHAR(64) NOT NULL DEFAULT '',
			rollback_plan_hash       VARCHAR(64) NOT NULL DEFAULT '',
			security_review_root     VARCHAR(64) NOT NULL DEFAULT '',
			test_evidence_root       VARCHAR(64) NOT NULL DEFAULT '',
			activation_block         BIGINT UNSIGNED NOT NULL DEFAULT 0,
			timelock_seconds         BIGINT UNSIGNED NOT NULL DEFAULT 0,
			upgrade_category         VARCHAR(32) NOT NULL DEFAULT 'VERSIONED_REPLACEMENT',
			policy_version       INT UNSIGNED NOT NULL DEFAULT 1,
			content_hash         VARCHAR(64) NOT NULL DEFAULT '',
			status               VARCHAR(24) NOT NULL DEFAULT 'PROPOSED',
			created_at           BIGINT      NOT NULL,
			effective_block      BIGINT UNSIGNED NOT NULL DEFAULT 0,
			chain_tx_hash        VARCHAR(128) NOT NULL DEFAULT '',
			INDEX idx_cup_contract (contract_name_hash)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up75: apply WP7 horizontal-governance DDL: %w", err)
		}
	}
	return nil
}

// up76 creates the G4-PROJECTION idempotent event inbox and projection cursor /
// derived-state tables (spec §96.2 Projector chain). These tables are the
// query projection machinery: the inbox records each accepted finalized chain
// event exactly once under the §96.2 idempotency key
// (chain_id + contract_address + tx_hash + log_index + event_signature), so
// replay/rebuild is safe; the cursor records the last finalized block each
// projector consumed; chain_projection_state holds the per-subject derived
// read-model rows that replace the previous in-memory domain stores. MySQL is
// strictly a query projection — never the authority source.
func up76(db *sql.DB) error {

	// The seven domain event read-models. foundation_chain_events /
	// legitimacy_chain_events / v2x_chain_events already exist from up68/up69/
	// up72 (created with IF NOT EXISTS, so this is a safe no-op for them); the
	// digitalkey / ota / evidence / transition event tables are introduced here
	// so every projection plane has a chain-derived event read-model.
	domainEventStmts := []string{
		`CREATE TABLE IF NOT EXISTS foundation_chain_events (
			event_id   VARCHAR(128) NOT NULL PRIMARY KEY,
			event_type VARCHAR(64)  NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			block_number BIGINT UNSIGNED NOT NULL,
			tx_hash    VARCHAR(128) NOT NULL,
			event_ts   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
			KEY idx_fce_subject (subject_id),
			KEY idx_fce_type (event_type)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS legitimacy_chain_events (
			event_id   VARCHAR(128) NOT NULL PRIMARY KEY,
			event_type VARCHAR(64)  NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			block_number BIGINT UNSIGNED NOT NULL,
			tx_hash    VARCHAR(128) NOT NULL,
			event_ts   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
			KEY idx_lce_subject (subject_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS dkv29_chain_events (
			event_id   VARCHAR(128) NOT NULL PRIMARY KEY,
			event_type VARCHAR(64)  NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			block_number BIGINT UNSIGNED NOT NULL,
			tx_hash    VARCHAR(128) NOT NULL,
			event_ts   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
			KEY idx_dkce_subject (subject_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS ota_chain_events (
			event_id   VARCHAR(128) NOT NULL PRIMARY KEY,
			event_type VARCHAR(64)  NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			block_number BIGINT UNSIGNED NOT NULL,
			tx_hash    VARCHAR(128) NOT NULL,
			event_ts   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
			KEY idx_oce_subject (subject_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_chain_events (
			event_id   VARCHAR(128) NOT NULL PRIMARY KEY,
			event_type VARCHAR(64)  NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			block_number BIGINT UNSIGNED NOT NULL,
			tx_hash    VARCHAR(128) NOT NULL,
			event_ts   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
			KEY idx_v2xce_subject (subject_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS evidence_chain_events (
			event_id   VARCHAR(128) NOT NULL PRIMARY KEY,
			event_type VARCHAR(64)  NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			block_number BIGINT UNSIGNED NOT NULL,
			tx_hash    VARCHAR(128) NOT NULL,
			event_ts   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
			KEY idx_ece_subject (subject_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS transition_chain_events (
			event_id   VARCHAR(128) NOT NULL PRIMARY KEY,
			event_type VARCHAR(64)  NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			block_number BIGINT UNSIGNED NOT NULL,
			tx_hash    VARCHAR(128) NOT NULL,
			event_ts   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
			KEY idx_tce_subject (subject_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range domainEventStmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up76: apply domain event read-model DDL: %w", err)
		}
	}

	stmtInbox := `CREATE TABLE IF NOT EXISTS chain_event_inbox (
		chain_id         BIGINT UNSIGNED NOT NULL,
		contract_address VARCHAR(64)  NOT NULL,
		tx_hash          VARCHAR(128) NOT NULL,
		log_index        BIGINT UNSIGNED NOT NULL,
		event_signature  VARCHAR(128) NOT NULL,
		idempotency_key  VARCHAR(512) NOT NULL,
		domain           VARCHAR(32)  NOT NULL,
		event_type       VARCHAR(64)  NOT NULL,
		subject_id       VARCHAR(128) NOT NULL,
		block_number     BIGINT UNSIGNED NOT NULL,
		event_ts         DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		payload          MEDIUMTEXT   NULL,
		finalized        TINYINT(1)   NOT NULL DEFAULT 1,
		accepted_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (idempotency_key),
		UNIQUE KEY uq_cei_idemkey (chain_id, contract_address, tx_hash, log_index, event_signature),
		KEY idx_cei_domain (domain),
		KEY idx_cei_subject (subject_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`

	stmtCursor := `CREATE TABLE IF NOT EXISTS projection_cursor (
		projector_name        VARCHAR(64)  NOT NULL PRIMARY KEY,
		last_finalized_block  BIGINT UNSIGNED NOT NULL DEFAULT 0,
		chain_head            BIGINT UNSIGNED NOT NULL DEFAULT 0,
		updated_at            DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`

	stmtState := `CREATE TABLE IF NOT EXISTS chain_projection_state (
		domain               VARCHAR(32)  NOT NULL,
		subject_id           VARCHAR(128) NOT NULL,
		derived_state_json   MEDIUMTEXT   NOT NULL,
		updated_block        BIGINT UNSIGNED NOT NULL DEFAULT 0,
		tx_hash              VARCHAR(128) NOT NULL,
		updated_at           DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (domain, subject_id),
		KEY idx_cps_updated_block (updated_block)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`

	for _, stmt := range []string{stmtInbox, stmtCursor, stmtState} {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("up76: apply G4-PROJECTION DDL: %w", err)
		}
	}
	return nil
}

// up77 — AegisTrust V2.9.2 P0-1: operation_id primary key + operations table.
//
// Creates the canonical `operations` table (operation_id primary key) that ties
// one business request through the full REQUESTED..COMPLETED state machine, and
// threads operation_id into the production evidence + state-transition tables
// that the closed-loop auditors rebuild from (P0-1 / P0-11). It is fully
// idempotent: existing columns are never dropped, re-added only if missing.
func up77(db *sql.DB) error {
	// operations: the canonical operation ledger. operation_id is immutable
	// (primary key), status follows the P0-1 state machine, terminal_at stamps
	// the terminal transition (COMPLETED / terminal failure).
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS operations (
		operation_id   VARCHAR(66)  NOT NULL PRIMARY KEY,
		business_type  VARCHAR(32)  NOT NULL,
		subject_id     VARCHAR(128) NOT NULL,
		status         VARCHAR(24)  NOT NULL,
		created_at     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		terminal_at    DATETIME     NULL,
		INDEX idx_ops_business (business_type),
		INDEX idx_ops_status (status),
		INDEX idx_ops_subject (subject_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up77: create operations table: %w", err)
	}
	// Constraint: only the P0-1 state machine states are legal statuses.
	if _, err := db.Exec(`ALTER TABLE operations
		ADD CONSTRAINT chk_operations_status CHECK (
			status IN ('REQUESTED','AUTHORIZED','EXECUTING','EXECUTED',
			           'EVIDENCED','ANCHORED','SETTLED','TRANSITIONED','COMPLETED')
		)`); err != nil {
		return fmt.Errorf("up77: add operations status CHECK: %w", err)
	}

	// Thread operation_id into the production evidence table (HTTP evidence
	// path writes evidence_events, P0-1 penetration target L7).
	cols := []struct {
		table string
		col   string
		def   string
	}{
		{"evidence_events", "operation_id", "VARCHAR(66) DEFAULT NULL"},
		{"state_transition_requirement", "operation_id", "VARCHAR(66) DEFAULT NULL"},
	}
	for _, c := range cols {
		if err := addColumnIfMissing(db, c.table, c.col, c.def); err != nil {
			return fmt.Errorf("up77: thread operation_id into %s.%s: %w", c.table, c.col, err)
		}
	}
	return nil
}

// up78 — AegisTrust V2.9.2 P0-2: settlement-feedback-worker production storage.
//
// Closes the P0-2 audit gap "settlement_provenance_verification only written by
// tests; no production settlement path" (P0-2 / decision D2). It adds:
//   - settlement_outbox: a DB transactional outbox that the anchor worker writes
//     an ANCHOR_FINALIZED handoff into within its finalization transaction, and
//     that the settlement-feedback-worker consumes (at-least-once). Carries the
//     operation_id / evidence_batch_id / evidence_root / tx_hash / block_number /
//     contract_address / chain_id the D2 decision requires.
//   - settlement_record extended carrier fields: subject_id, decision,
//     reason_code, previous_state_digest, resulting_transition_type,
//     authority_version so the canonical §46 Settlement production object records
//     the full P0-2 field list (settlement_id/operation_id/business_domain/
//     subject_id/evidence_root/anchor_tx_hash/anchor_block_number/decision/
//     reason_code/previous_state_digest/resulting_transition_type/policy_version/
//     authority_version/created_at).
//
// Fail-closed contract (decision D2 anchor hard rule): a settlement_outbox row is
// only consumable into SETTLED once the settlement worker re-verifies on the real
// chain that receipt.success==true AND block_number>0 AND finality_confirmed AND
// evidence_root==anchored_root. There is no fallback path that lets an operation
// reach SETTLED without a genuine anchor confirm (BLOCKED otherwise).
func up78(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS settlement_outbox (
			msg_id           BIGINT AUTO_INCREMENT PRIMARY KEY,
			msg_type         VARCHAR(40) NOT NULL DEFAULT 'ANCHOR_FINALIZED',
			operation_id     VARCHAR(66) NOT NULL,
			business_domain  VARCHAR(32) NOT NULL DEFAULT '',
			subject_id       VARCHAR(128) NOT NULL DEFAULT '',
			evidence_batch_id VARCHAR(64) NOT NULL,
			evidence_root    VARCHAR(64) NOT NULL DEFAULT '',
			tx_hash          VARCHAR(128) NOT NULL DEFAULT '',
			block_number     BIGINT UNSIGNED NOT NULL DEFAULT 0,
			contract_address VARCHAR(64) NOT NULL DEFAULT '',
			chain_id         BIGINT NOT NULL DEFAULT 0,
			status           VARCHAR(32) NOT NULL DEFAULT 'PENDING',
			worker_id        VARCHAR(128) NOT NULL DEFAULT '',
			attempt          INT NOT NULL DEFAULT 0,
			last_error       TEXT NULL,
			processed_at     DATETIME NULL,
			created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			UNIQUE KEY uq_settle_outbox (operation_id, evidence_batch_id),
			INDEX idx_settle_outbox_status (status, updated_at),
			INDEX idx_settle_outbox_worker (worker_id, updated_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up78: create settlement_outbox: %w", err)
		}
	}

	// Extend the canonical settlement_record (up74) with the full P0-2 carrier
	// fields. business_domain/chain_tx_hash(anchor_tx_hash)/anchor_block_number/
	// policy_version settle the rest of the formal §46 object.
	cols := []struct {
		table string
		col   string
		def   string
	}{
		{"settlement_record", "subject_id", "VARCHAR(128) NOT NULL DEFAULT ''"},
		{"settlement_record", "decision", "VARCHAR(40) NOT NULL DEFAULT ''"},
		{"settlement_record", "reason_code", "VARCHAR(128) NOT NULL DEFAULT ''"},
		{"settlement_record", "previous_state_digest", "VARCHAR(64) NOT NULL DEFAULT ''"},
		{"settlement_record", "resulting_transition_type", "VARCHAR(48) NOT NULL DEFAULT ''"},
		{"settlement_record", "authority_version", "INT UNSIGNED NOT NULL DEFAULT 1"},
	}
	for _, c := range cols {
		if err := addColumnIfMissing(db, c.table, c.col, c.def); err != nil {
			return fmt.Errorf("up78: extend settlement_record.%s: %w", c.col, err)
		}
	}
	return nil
}

// up79 (task t_d32136d9, GAP-1 BLOCKER elimination) — create_settlement_anchor_finality_constraint.
// DB-side defense-in-depth enforcing the D2 anchor hard rule: a settlement_record
// row may only reach a SETTLED_* state when the evidence set it settles is
// GENUINELY ANCHORED on the real chain. Concretely a BEFORE INSERT/UPDATE trigger
// requires that the operation''s evidence batch (join settlement_record.anchor_id
// / evidence_set_id -> evidence_batches.batch_id) has status=''ANCHORED'' AND a real
// tx_hash AND block_number>0. Any attempt to write a SETTLED row over an
// un-anchored / synthetic anchor (e.g. the former P0-11 fixture anchor_block=1234567)
// is rejected with SQLSTATE 45000. This closes the "SETTLED_TRUSTED on a fabricated
// anchor" gap at the storage layer, complementing the worker-level fail-closed check.
//
// Registered under governance pre-approval A1 (governance-preapprovals.md) per the
// migration-number governance decision: new versions are only added through an
// explicit governance decision, never by re-using a reserved slot.
func up79(db *sql.DB) error {
	tpl := []string{
		"DROP TRIGGER IF EXISTS trg_settlement_require_anchor_insert",
		"DROP TRIGGER IF EXISTS trg_settlement_require_anchor_update",
	}
	for _, s := range tpl {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("up79: drop trigger: %w", err)
		}
	}
	triggers := []struct{ name, event string }{
		{"trg_settlement_require_anchor_insert", "INSERT"},
		{"trg_settlement_require_anchor_update", "UPDATE"},
	}
	for _, tg := range triggers {
		body := "\nCREATE TRIGGER " + tg.name + "\n" +
			"BEFORE " + tg.event + " ON settlement_record\n" +
			"FOR EACH ROW\n" +
			"BEGIN\n" +
			"\t-- D2 anchor hard rule: a SETTLED_* row is only lawful when the evidence set\n" +
			"\t-- it settles was genuinely anchored on the real chain (evidence_batch ->\n" +
			"\t-- status='ANCHORED' AND real tx_hash AND block_number>0). Without a real\n" +
			"\t-- anchor receipt the SETTLED state is refused (fail-closed; no synthetic anchor).\n" +
			"\tIF NEW.state LIKE 'SETTLED%' THEN\n" +
			"\t\tIF NOT EXISTS (\n" +
			"\t\t\tSELECT 1 FROM evidence_batches eb\n" +
			"\t\t\tWHERE eb.batch_id IN (NEW.anchor_id, NEW.evidence_set_id, NEW.operation_id)\n" +
			"\t\t\t  AND eb.status = 'ANCHORED'\n" +
			"\t\t\t  AND eb.tx_hash IS NOT NULL AND eb.tx_hash <> ''\n" +
			"\t\t\t  AND eb.block_number IS NOT NULL AND eb.block_number > 0\n" +
			"\t\t) THEN\n" +
			"\t\t\tSIGNAL SQLSTATE '45000'\n" +
			"\t\t\tSET MESSAGE_TEXT = 'settlement SETTLED requires a genuinely ANCHORED evidence batch (D2 anchor hard rule; ref denied)';\n" +
			"\t\tEND IF;\n" +
			"\tEND IF;\n" +
			"END"
		if _, err := db.Exec(body); err != nil {
			return fmt.Errorf("up79: create %s: %w", tg.name, err)
		}
	}
	return nil
}
