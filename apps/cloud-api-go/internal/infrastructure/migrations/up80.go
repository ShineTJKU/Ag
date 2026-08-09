package migrations

import (
	"database/sql"
	"fmt"
)

// up80 — RM2-01 Control State persistence (RM2-D2 §9-§10 + RM2-ADR-001
// DECISION-02 + RM2-00B AUTHORITY_MODEL §1 + RM2_P2_SCOPE_DECISIONS A/B/C/D).
// Migration plan RM2-00B MIG v1: "M1=80 | Control State | control_states /
// control_events | RM2-02A" — the M1 domain slot, claimed by RM2-01 (KERI
// verifier). Slot 80 is the vacant M1 slot in the registry (79 -> 82; 80/81
// unreserved; see up82.go governance disclosure for the confirmed 82=M3,
// 83=M4, 84=M5, 85=M6 order).
//
// control_state is the verified KERI continuous-control authority for a
// governance actor (AUTHORITY_MODEL §1: authority = verified KEL, persistence
// = control_state snapshot, projection = MySQL snapshot). It records the
// VERIFIED VERDICT of the keri-verifier service — never an invented status.
//
// control_events is the append-only KEL-derived event history. The UNIQUE
// (aid, sequence_number, event_digest) key makes fork detection stateful: a
// second event claiming the same (aid, sequence_number) with a different
// event_digest cannot be inserted and MUST be surfaced by the caller as a
// CONTROL_FORK (status transition to FORKED in control_states). The
// keri-verifier engine is the writer; AuthorizeTyped step 2 (RM2-01/02
// ControlStatePort) is the reader.
//
// Fail-closed contract: control_states is written ONLY after keri-verifier
// returns valid=true; a forked / disputed / recovery_required / revoked state
// maps to a non-Active Status so the runtime FREEZEs (never a fabricated
// ACTIVE from an absent row — RM2-06C DECISION 9).
func up80(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS control_states (
		subject_id             VARCHAR(128) NOT NULL PRIMARY KEY,
		aid                    VARCHAR(64)  NOT NULL,
		sequence_number        BIGINT       NOT NULL,
		latest_event_digest    VARCHAR(64)  NOT NULL,
		previous_event_digest  VARCHAR(64)  NOT NULL DEFAULT '',
		current_key_digest     VARCHAR(64)  NOT NULL,
		next_key_commitment    VARCHAR(64)  NOT NULL DEFAULT '',
		witness_state_digest   VARCHAR(64)  NOT NULL DEFAULT '',
		status                 VARCHAR(24)  NOT NULL,
		verified_at            DATETIME     NOT NULL,
		verification_source    VARCHAR(64)  NOT NULL DEFAULT 'keri-verifier',
		version                BIGINT       NOT NULL DEFAULT 1,
		created_at             DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at             DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uq_control_states_aid (aid),
		KEY idx_control_states_status (status),
		KEY idx_control_states_seq (sequence_number),
		CONSTRAINT chk_control_states_status CHECK (
			status IN ('ACTIVE','ROTATING','DISPUTED','FORKED','RECOVERY_REQUIRED','REVOKED','CLOSED')
		)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up80: create control_states: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS control_events (
		id                   BIGINT       AUTO_INCREMENT PRIMARY KEY,
		aid                  VARCHAR(64)  NOT NULL,
		sequence_number      BIGINT       NOT NULL,
		event_digest         VARCHAR(64)  NOT NULL,
		previous_event_digest VARCHAR(64) NOT NULL DEFAULT '',
		ilk                  VARCHAR(16)  NOT NULL,
		keys_json            JSON         NOT NULL,
		next_commitment_json JSON         NOT NULL,
		key_digest           VARCHAR(64)  NOT NULL,
		signatures_json      JSON         NULL,
		receipts_json        JSON         NULL,
		verified             TINYINT(1)   NOT NULL DEFAULT 1,
		verified_at          DATETIME     NOT NULL,
		created_at           DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE KEY uq_control_events_aid_seq_digest (aid, sequence_number, event_digest),
		KEY idx_control_events_aid_seq (aid, sequence_number)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up80: create control_events: %w", err)
	}

	return nil
}
