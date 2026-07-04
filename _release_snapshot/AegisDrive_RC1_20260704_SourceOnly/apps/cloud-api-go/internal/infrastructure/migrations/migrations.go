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
// represents a unit of work — revoking an expired ota_key_grant, auditing an
// abnormal access attempt, or applying a reputation penalty. The worker
// claims rows atomically with FOR UPDATE SKIP LOCKED and drives them through
// the PENDING → CLAIMING → PROCESSING → PROCESSED state machine (with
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
// frequency BSM / sensor readings are NOT stored individually — they are
// aggregated by the Telemetry worker into summary rows.
//
// cloud_commands is the polling queue for the Command worker. Each row
// represents a cloud → vehicle command whose delivery/ack/timeout lifecycle is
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
	// v2x_events.reason_code — structured denial / penalty cause.
	if err := addColumnIfMissing(db, "v2x_events",
		"reason_code",
		"VARCHAR(64) DEFAULT NULL AFTER decision"); err != nil {
		return fmt.Errorf("up37: add v2x_events.reason_code: %w", err)
	}

	// v2x_reputation.identity_status — identity lifecycle gate.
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
			// index creation. Log but do not fail — the index can be added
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
// P0-6: RevokeAuthorization must not hard-DELETE bindings — it must set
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
// tables. This is the P1-1 compat stage — it does NOT break the running OTA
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
		// Index may already exist from a prior partial run — not fatal.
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
// This migration is purely additive — no existing column is renamed or dropped,
// and historical batch_root values remain untouched. The OTA/Evidence main chain
// continues to work; new batches simply populate additional fields.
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
	// either empty or identical to batch_root (i.e. the field holds a concat-hash
	// rather than a true Merkle root). New batches written after this migration
	// will set is_legacy_merkle=0 explicitly.
	if _, err := db.Exec(`
UPDATE evidence_batches
SET is_legacy_merkle = 1
WHERE merkle_root = '' OR merkle_root = batch_root
`); err != nil {
		return fmt.Errorf("up44: backfill is_legacy_merkle: %w", err)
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

func bootstrapAdminPassword() (string, error) {
	if password := os.Getenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD"); password != "" {
		return password, nil
	}
	if password := os.Getenv("ADMIN_BOOTSTRAP_PASSWORD"); password != "" {
		return password, nil
	}
	return "", fmt.Errorf("up22: AEGIS_BOOTSTRAP_ADMIN_PASSWORD must be set before seeding the admin user")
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
	// 确保 vehicle_id 列存在（迁移 14 可能未执行或被旧表替代）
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
	// 确保 vehicle_id 列存在（迁移 14 可能未执行或被旧表替代）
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

	// Backfill: copy last_heartbeat_at → last_seen_at for existing rows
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
			batch_root VARCHAR(128),
			event_count INT NOT NULL DEFAULT 0,
			status VARCHAR(32) NOT NULL DEFAULT 'BATCHED',
			tx_hash VARCHAR(128),
			block_number BIGINT NULL,
			anchor_error TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			anchored_at DATETIME NULL,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			UNIQUE KEY uniq_evidence_batches_root (batch_root),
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
		{"batch_root", "VARCHAR(128)"},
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
