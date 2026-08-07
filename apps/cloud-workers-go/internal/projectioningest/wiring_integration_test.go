//go:build integration

// FIX-PROJECTION-01 real-DB integration test — production ingress + query
// wiring (closes audit FIND-1 MAJOR).
//
// Proves the production-shaped boundary end-to-end against the shared isolated
// test MySQL (aegisdrive-rm2-mysql, 127.0.0.1:33308, aegisdrive_rm2_test):
//
//  1. INGRESS: a productioningest.Ingestor consumes an archived authoritative
//     finalized-event source (the explicit "明确归档证据" path) and folds every
//     accepted event through the real projection -> MySQL read model.
//  2. QUERY: a productioningest.QueryServer (the HTTP ReadDerivedState external
//     entry) returns the derived state that the in-memory stores used to hold —
//     recovered from real MySQL.
//  3. IDEMPOTENCY: a second ingest pass projects nothing new (the DB inbox
//     unique key is the authority) — DELETE->replay->reconstruct semantics hold.
//
// REQUIRES: real MySQL reachable via AEGIS_TEST_MYSQL_DSN.
//
//	$env:AEGIS_TEST_MYSQL_DSN="aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestProjectionWire ./internal/projectioningest/ -v
package projectioningest

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/projection"
)

func wireTestDSN(t *testing.T) string {
	t.Helper()
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func openWireDB(t *testing.T, dsn string) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// wireFixture returns a committed archived finalized-event fixture covering
// the domains whose derived state a business query should recover. Reuses the
// same canonical event set as the underlying projection integration test so
// the number of expected rows is well known.
func wireFixture() *projection.Archive {
	const chainID = 1337
	const ctr = "0x23c294a664e79e9024a5a89d7282757225d4d221"
	return &projection.Archive{
		ChainID:        chainID,
		Contract:       ctr,
		FinalizedBlock: 42,
		Events: []projection.ArchivedEvent{
			{TxHash: "0xaa..0001", LogIndex: 0, Signature: "ControlVerified(bytes32,address)", Domain: projection.DomainFoundation, EventType: "CONTROL_VERIFIED", SubjectID: "did:keri:EKdr...fa1", Block: 10},
			{TxHash: "0xaa..0003", LogIndex: 0, Signature: "SettlementFinalized(bytes32,uint8)", Domain: projection.DomainLegitimacy, EventType: "SETTLEMENT_RESULT_FINALIZED", SubjectID: "subject-01", Block: 12, Payload: map[string]interface{}{"status": "GOOD_STANDING"}},
			{TxHash: "0xaa..0006", LogIndex: 0, Signature: "AllocationIssued(bytes32,bytes32)", Domain: projection.DomainV2X, EventType: "V2X_ALLOCATION_ISSUED_FINALIZED", SubjectID: "veh-002", Block: 15},
			{TxHash: "0xaa..0007", LogIndex: 0, Signature: "TrustFeedback(bytes32,i256)", Domain: projection.DomainV2X, EventType: "V2X_TRUST_FEEDBACK", SubjectID: "veh-002", Block: 16, Payload: map[string]interface{}{"tier": "HIGH"}},
			{TxHash: "0xaa..0008", LogIndex: 0, Signature: "EvidenceAnchored(bytes32,bytes32)", Domain: projection.DomainEvidence, EventType: "EVIDENCE_ANCHORED", SubjectID: "batch-01", Block: 17},
		},
	}
}

// TestProjectionWire_ProductionIngressAndQuery is the acceptance e2e for the
// FIX-PROJECTION-01 production wiring.
func TestProjectionWire_ProductionIngressAndQuery(t *testing.T) {
	db := openWireDB(t, wireTestDSN(t))
	// Recreate the projection schema (same DDL mirror as the underlying package
	// integration test) so the wire boundary is exercised against a clean read
	// model; this is the DB the deployment would also use.
	bootstrapWireSchema(t, db)
	ctx := context.Background()

	arch := wireFixture()
	src := projection.NewArchivedSource("wire-archived", arch.ChainID, arch.Contract, arch.Events)

	proj := projection.NewProjector(db)

	// ---- 1. Production ingress: Ingestor is a production caller of Project. ----
	ing := NewIngestor(proj, src, nil)
	res1, err := ing.IngestOnce(ctx)
	if err != nil {
		t.Fatalf("ingest pass1: %v", err)
	}
	if res1.Projected != len(arch.Events) {
		t.Fatalf("pass1 projected=%d want %d", res1.Projected, len(arch.Events))
	}
	if res1.Duplicates != 0 {
		t.Fatalf("pass1 duplicates=%d want 0", res1.Duplicates)
	}

	// ---- 2. Production query: QueryServer is a production caller of ReadDerivedState. ----
	qs := NewQueryServer(proj, "127.0.0.1:0", nil)
	req := httptest.NewRequest("GET", "/projection/state?domain=v2x&subject=veh-002", nil)
	rec := httptest.NewRecorder()
	qs.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("query status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("query body decode: %v", err)
	}
	st, _ := out["state"].(map[string]interface{})
	if st["tier"] != "HIGH" {
		t.Fatalf("v2x derived tier=%v want HIGH (recovered from MySQL read model)", st["tier"])
	}

	// Foundation derived state.
	req2 := httptest.NewRequest("GET", "/projection/state?domain=foundation&subject=did%3Akeri%3AEKdr...fa1", nil)
	rec2 := httptest.NewRecorder()
	qs.Handler().ServeHTTP(rec2, req2)
	var out2 map[string]interface{}
	_ = json.Unmarshal(rec2.Body.Bytes(), &out2)
	if st2, _ := out2["state"].(map[string]interface{}); st2["status"] != "KERI_VERIFIED" {
		t.Fatalf("foundation derived status=%v want KERI_VERIFIED", st2["status"])
	}

	// ---- 3. Idempotency: replay (crash-restart / rebuild) adds nothing. ----
	res2, err := ing.IngestOnce(ctx)
	if err != nil {
		t.Fatalf("ingest pass2: %v", err)
	}
	if res2.Projected != 0 {
		t.Fatalf("pass2 projected=%d want 0 (idempotent inbox)", res2.Projected)
	}
	if res2.Duplicates != len(arch.Events) {
		t.Fatalf("pass2 duplicates=%d want %d", res2.Duplicates, len(arch.Events))
	}

	// Business query still consistent after the duplicate pass (no double-fold
	// corrupted derived state).
	req3 := httptest.NewRequest("GET", "/projection/state?domain=v2x&subject=veh-002", nil)
	rec3 := httptest.NewRecorder()
	qs.Handler().ServeHTTP(rec3, req3)
	var out3 map[string]interface{}
	_ = json.Unmarshal(rec3.Body.Bytes(), &out3)
	if st3, _ := out3["state"].(map[string]interface{}); st3["tier"] != "HIGH" {
		t.Fatalf("v2x tier after replay=%v want HIGH", st3["tier"])
	}

	t.Logf("OK: ingress projected=%d duplicates(pass2)=%d query(v2x=HIGH,foundation=KERI_VERIFIED) reproducible",
		res1.Projected, res2.Duplicates)
}

// bootstrapWireSchema mirrors the projection DDL (canonical source = migration
// up76) so the worker module's production wiring is verified against the same
// isolated DB.
func bootstrapWireSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	dropOrder := []string{
		"chain_projection_state", "projection_cursor", "chain_event_inbox",
		"foundation_chain_events", "legitimacy_chain_events", "dkv29_chain_events",
		"ota_chain_events", "v2x_chain_events", "evidence_chain_events",
		"transition_chain_events",
	}
	for _, tbl := range dropOrder {
		if _, err := db.Exec("DROP TABLE IF EXISTS " + tbl); err != nil {
			t.Fatalf("drop %s: %v", tbl, err)
		}
	}
	ddl := []string{
		`CREATE TABLE IF NOT EXISTS chain_event_inbox (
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
        ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS projection_cursor (
            projector_name       VARCHAR(64)  NOT NULL PRIMARY KEY,
            last_finalized_block BIGINT UNSIGNED NOT NULL DEFAULT 0,
            chain_head           BIGINT UNSIGNED NOT NULL DEFAULT 0,
            updated_at           DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP
        ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS chain_projection_state (
            domain               VARCHAR(32)  NOT NULL,
            subject_id           VARCHAR(128) NOT NULL,
            derived_state_json   MEDIUMTEXT   NOT NULL,
            updated_block        BIGINT UNSIGNED NOT NULL DEFAULT 0,
            tx_hash              VARCHAR(128) NOT NULL,
            updated_at           DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
            PRIMARY KEY (domain, subject_id),
            KEY idx_cps_updated_block (updated_block)
        ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS foundation_chain_events (
            event_id   VARCHAR(128) NOT NULL PRIMARY KEY,
            event_type VARCHAR(64)  NOT NULL,
            subject_id VARCHAR(128) NOT NULL,
            block_number BIGINT UNSIGNED NOT NULL,
            tx_hash    VARCHAR(128) NOT NULL,
            event_ts   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
            KEY idx_fce_subject (subject_id)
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
	for _, q := range ddl {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("bootstrap DDL failed: %v\nstmt=%s", err, q)
		}
	}
}
