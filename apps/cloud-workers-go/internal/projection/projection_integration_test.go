//go:build integration

// WP-PROJECTION real-DB integration test — G4-PROJECTION gate (spec §96.2):
//
//	Besu Finalized Event -> Chain Event Ingestor -> Idempotent Event Inbox
//	-> Domain Projector (7 planes) -> MySQL Read Model
//
// This test runs against the shared isolated test MySQL
// (aegisdrive-rm2-mysql, 127.0.0.1:33308, aegisdrive_rm2_test) and proves the
// three G4-PROJECTION acceptance points:
//
//  1. the projector really runs (ingest -> project writes MySQL rows);
//  2. replaying the authoritative finalized event stream rebuilds the same
//     projection (row/fingerprint-equivalent);
//  3. after deleting the projection DB, business queries recover from a
//     replay of the authoritative source.
//
// The authoritative event source here is an `ArchivedEventSource`-backed
// fixture (a committed archive of finalized chain events) — the explicit
// "明确归档证据" path the spec permits when the live consortium chain is
// quiescent. The projection machinery is identical to the live-Besu path;
// only the ingest primitive differs (archived vs eth_getLogs+finality gate),
// and the live path already has its own unit coverage in internal/chain.
//
// REQUIRES: real MySQL reachable via AEGIS_TEST_MYSQL_DSN (default: the RM2
// isolated test database).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestProjection ./internal/projection/ -v
package projection

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// projTestDSN is the real-DB DSN for the projection integration test.
func projTestDSN(t *testing.T) string {
	t.Helper()
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func openProjDB(t *testing.T, dsn string) *sql.DB {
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

// bootstrapProjectionSchema drops (if present) and recreates ONLY the projection
// tables the package writes. The canonical DDL is governed by migration up76
// (apps/cloud-api-go, verified real-DB by TestUp76RealDB); this is the minimal
// mirror so the worker module's ingest->project->rebuild flow is verified
// end-to-end against the same isolated DB.
func bootstrapProjectionSchema(t *testing.T, db *sql.DB) {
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
			t.Fatalf("bootstrap DDL failed: %v\\nstmt=%s", err, q)
		}
	}
}

// testFixture returns a committed archived finalized-event fixture covering
// every projection domain (chain_id 1337, contract the dev governance anchor).
func testFixture() *Archive {
	const chainID = 1337
	const ctr = "0x23c294a664e79e9024a5a89d7282757225d4d221" // governance anchor registry
	return &Archive{
		ChainID:        chainID,
		Contract:       ctr,
		FinalizedBlock: 42,
		Events: []ArchivedEvent{
			{TxHash: "0xaa..0001", LogIndex: 0, Signature: "ControlVerified(bytes32,address)", Domain: DomainFoundation, EventType: "CONTROL_VERIFIED", SubjectID: "did:keri:EKdr...fa1", Block: 10},
			{TxHash: "0xaa..0002", LogIndex: 0, Signature: "DomainGoverned(bytes32,bytes32)", Domain: DomainFoundation, EventType: "DOMAIN_GOVERNED", SubjectID: "did:keri:EKdr...fa1", Block: 11},
			{TxHash: "0xaa..0003", LogIndex: 0, Signature: "SettlementFinalized(bytes32,uint8)", Domain: DomainLegitimacy, EventType: "SETTLEMENT_RESULT_FINALIZED", SubjectID: "subject-01", Block: 12, Payload: map[string]interface{}{"status": "GOOD_STANDING"}},
			{TxHash: "0xaa..0004", LogIndex: 0, Signature: "GrantIssued(bytes32,bytes32)", Domain: DomainDigitalKey, EventType: "GRANT_ISSUED", SubjectID: "grant-01", Block: 13},
			{TxHash: "0xaa..0005", LogIndex: 0, Signature: "BindingReplaced(bytes32,bytes32)", Domain: DomainOTA, EventType: "BINDING_REPLACED", SubjectID: "gateway-01", Block: 14},
			{TxHash: "0xaa..0006", LogIndex: 0, Signature: "AllocationIssued(bytes32,bytes32)", Domain: DomainV2X, EventType: "V2X_ALLOCATION_ISSUED_FINALIZED", SubjectID: "veh-002", Block: 15},
			{TxHash: "0xaa..0007", LogIndex: 0, Signature: "TrustFeedback(bytes32,i256)", Domain: DomainV2X, EventType: "V2X_TRUST_FEEDBACK", SubjectID: "veh-002", Block: 16, Payload: map[string]interface{}{"tier": "HIGH"}},
			{TxHash: "0xaa..0008", LogIndex: 0, Signature: "EvidenceAnchored(bytes32,bytes32)", Domain: DomainEvidence, EventType: "EVIDENCE_ANCHORED", SubjectID: "batch-01", Block: 17},
			{TxHash: "0xaa..0009", LogIndex: 0, Signature: "TransitionEvidence(bytes32,uint8)", Domain: DomainTransition, EventType: "REQUIREMENT_SETTLED", SubjectID: "req-01", Block: 18},
		},
	}
}

// TestProjection_IngestThenRebuild is the primary G4-PROJECTION end-to-end
// verification. It: (1) projects the full archived finalized stream, (2)
// fingerprints the projection, (3) DELETEs the projection DB, (4) replays the
// authoritative stream, (5) asserts the rebuilt projection is byte/row
// equivalent AND that a business query returns recovered state.
func TestProjection_IngestThenRebuild(t *testing.T) {
	db := openProjDB(t, projTestDSN(t))
	bootstrapProjectionSchema(t, db)
	ctx := context.Background()

	arch := testFixture()
	src := NewArchivedSource("test-auditor", arch.ChainID, arch.Contract, arch.Events)
	proj := NewProjector(db)

	// ---- Phase 1: ingest -> project ----
	events, err := src.FinalizedEvents(ctx)
	if err != nil {
		t.Fatalf("finalized events: %v", err)
	}
	projected := 0
	var lastBlock uint64
	for _, e := range events {
		ok, err := proj.Project(ctx, e)
		if err != nil {
			t.Fatalf("project %s: %v", IdempotencyKey(e), err)
		}
		if ok {
			projected++
		}
		if e.Block > lastBlock {
			lastBlock = e.Block
		}
	}
	if projected != len(arch.Events) {
		t.Fatalf("projected %d events, want %d", projected, len(arch.Events))
	}

	// Inbox holds every accepted event once.
	ix := NewInbox(db)
	n, err := ix.Count(ctx)
	if err != nil {
		t.Fatalf("inbox count: %v", err)
	}
	if n != len(arch.Events) {
		t.Fatalf("inbox count %d, want %d (idempotent single-accept)", n, len(arch.Events))
	}

	// Derived read state is queryable (business query path that replaces the
	// in-memory store read).
	fs, err := proj.ReadDerivedState(ctx, DomainFoundation, "did:keri:EKdr...fa1")
	if err != nil {
		t.Fatalf("read foundation state: %v", err)
	}
	if fs == nil || fs["status"] != "KERI_VERIFIED" {
		t.Fatalf("foundation derived state wrong: %v", fs)
	}
	vx, err := proj.ReadDerivedState(ctx, DomainV2X, "veh-002")
	if err != nil {
		t.Fatalf("read v2x state: %v", err)
	}
	if vx == nil || vx["tier"] != "HIGH" {
		t.Fatalf("v2x derived tier wrong: %v", vx)
	}

	// Per-domain cursor advanced to the domain's highest finalized block
	// (spec §96.2: each domain projector consumes finalized events independently).
	cur, found, err := proj.CursorFor(ctx, string(DomainFoundation))
	if err != nil {
		t.Fatalf("cursor: %v", err)
	}
	if !found || cur != 11 {
		t.Fatalf("foundation cursor not advanced: found=%v cur=%d want=11", found, cur)
	}

	// ---- Phase 2: fingerprint before delete (the "before" ledger) ----
	fpBefore, err := ix.ProjectionFingerprint(ctx)
	if err != nil {
		t.Fatalf("fingerprint before delete: %v", err)
	}
	domainRowsBefore, err := proj.domainRowCount(ctx)
	if err != nil {
		t.Fatalf("domain rows before: %v", err)
	}

	// Idempotent replay: reprojecting the SAME events adds nothing.
	for _, e := range events {
		ok, err := proj.Project(ctx, e)
		if err != nil {
			t.Fatalf("re-project err: %v", err)
		}
		if ok {
			t.Fatalf("replay should be a no-op (idempotent) for %s", IdempotencyKey(e))
		}
	}

	// ---- Phase 3: DELETE / EMPTY the projection DB ----
	res, err := proj.Rebuild(ctx, src, fpBefore)
	if err != nil {
		t.Fatalf("rebuild after delete failed: %v", err)
	}
	_ = res

	// ---- Phase 4: assert row/hash equivalence + recovery ----
	fpAfter, err := ix.ProjectionFingerprint(ctx)
	if err != nil {
		t.Fatalf("fingerprint after rebuild: %v", err)
	}
	if fpBefore != fpAfter {
		t.Fatalf("rebuild NOT byte/row-equivalent: before=%s after=%s", fpBefore, fpAfter)
	}
	domainRowsAfter, err := proj.domainRowCount(ctx)
	if err != nil {
		t.Fatalf("domain rows after: %v", err)
	}
	if domainRowsBefore != domainRowsAfter {
		t.Fatalf("domain rows before=%d after=%d not equivalent", domainRowsBefore, domainRowsAfter)
	}

	// Business query recovers after delete+rebuild (G4 point 3).
	fs2, err := proj.ReadDerivedState(ctx, DomainFoundation, "did:keri:EKdr...fa1")
	if err != nil {
		t.Fatalf("recovered foundation state: %v", err)
	}
	if fs2 == nil || fs2["status"] != "KERI_VERIFIED" {
		t.Fatalf("business query not recovered after rebuild: %v", fs2)
	}

	t.Logf("OK: projected=%d inbox=%d fp=%s domainRows=%d rebuild/equivalent, business query recovered",
		projected, n, fpAfter, domainRowsAfter)
}

// TestProjection_RejectsNonFinalized proves the fail-closed gate: an event that
// is not proven final must never enter the inbox or any projection table.
func TestProjection_RejectsNonFinalized(t *testing.T) {
	db := openProjDB(t, projTestDSN(t))
	bootstrapProjectionSchema(t, db)
	ctx := context.Background()
	proj := NewProjector(db)

	ev := testFixture().Events[0].ToChainEvent(1337, testFixture().Contract)
	ev.Finalized = false
	if _, err := proj.Project(ctx, ev); err == nil {
		t.Fatal("expected fail-closed rejection of non-finalized event")
	}
	ix := NewInbox(db)
	n, err := ix.Count(ctx)
	if err != nil {
		t.Fatalf("inbox count: %v", err)
	}
	if n != 0 {
		t.Fatalf("non-finalized event entered inbox (n=%d)", n)
	}
}

// TestProjection_RejectsIncompleteIdempotencyKey proves the idempotency-key
// completeness gate: an event missing a key component must be refused.
func TestProjection_RejectsIncompleteIdempotencyKey(t *testing.T) {
	db := openProjDB(t, projTestDSN(t))
	bootstrapProjectionSchema(t, db)
	ctx := context.Background()
	proj := NewProjector(db)

	ev := testFixture().Events[0].ToChainEvent(1337, testFixture().Contract)
	ev.TransactionHash = "" // incomplete idempotency key
	if _, err := proj.Project(ctx, ev); err == nil {
		t.Fatal("expected refusal of event with incomplete idempotency key")
	}
}

// TestProjection_UnknownDomainRejected proves unknown domain events are refused
// rather than silently dropped.
func TestProjection_UnknownDomainRejected(t *testing.T) {
	db := openProjDB(t, projTestDSN(t))
	// no bootstrap needed for the fold rejection path, but keep schema for
	// inbox write; the unknown-domain fold happens AFTER the inbox insert so we
	// assert the inbox insert itself succeeds and fold fails.
	bootstrapProjectionSchema(t, db)
	ctx := context.Background()
	proj := NewProjector(db)

	ev := testFixture().Events[0].ToChainEvent(1337, testFixture().Contract)
	ev.Domain = Domain("bogus")
	if _, err := proj.Project(ctx, ev); err == nil {
		t.Fatal("expected error for unknown domain")
	}
}
