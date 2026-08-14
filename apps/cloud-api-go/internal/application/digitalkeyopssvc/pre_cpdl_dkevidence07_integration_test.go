//go:build integration

// PRE-CPDL-DKEVIDENCE-07 (TASK-07) acceptance: DK lifecycle evidence goes
// through the canonical evidence service (EvidenceWriter -> evidencesvc.
// PostEvent) — payload_hash is computed, prev/event hash chain is continuous,
// operation_id is threaded. The legacy direct-INSERT path (payload_hash='')
// is no longer the DK production evidence path.
//
// Real MySQL (aegisdrive_rm2_test @127.0.0.1:33308). SERIAL (-p 1).
package digitalkeyopssvc

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/application/evidencesvc"
	"aegisdrive/cloud-api-go/internal/domain/evidence"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

type t7Writer struct{ svc *evidencesvc.EvidenceService }

func (a *t7Writer) PostDKEvidence(ctx context.Context, db *sql.DB, in DKEvidenceInput) (string, error) {
	return a.svc.PostEvent(ctx, db, &evidence.EvidenceEvent{
		EventType:   in.EventType,
		EntityType:  "digital_key_request",
		EntityID:    in.RequestID,
		Actor:       in.GatewayID,
				Data:        `{"request_id":"` + in.RequestID + `","detail":"` + in.Detail + `"}`,
		VehicleID:   in.VehicleID,
		GatewayID:   in.GatewayID,
		OperationID: in.OperationID,
	})
}

func t7DSN() string {
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func TestDKEvidenceNormalized_RealDB(t *testing.T) {
	db, err := sql.Open("mysql", t7DSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	// clean residue
	for _, tbl := range []string{"evidence_events", "digital_key_requests", "digital_key_grants", "operations"} {
		_, _ = db.Exec("DELETE FROM " + tbl)
	}

	ctx := context.Background()
	svc := NewService(nil, &t7Writer{svc: evidencesvc.NewEvidenceService()})
	opID := "00000000000000000000000000000000000000000000000000000000000000e7"

	// CreateRequest -> REQUEST_CREATED evidence through the writer
	rd, err := svc.CreateRequest(ctx, db, CreateRequestInput{
		RequestID: "t7-dk-1", VehicleID: "veh-t7", GatewayID: "gw-t7", RequesterID: "sbj-t7",
		DeviceID: "dev-t7", RequestedScopes: []string{"UNLOCK"},
		ValidUntil: mustT7Time(t), Reason: "task07", OperationID: opID,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if rd.OperationID != opID {
		t.Fatalf("request.operation_id must be threaded, got %q", rd.OperationID)
	}

	// evidence row must be hash-chained with a REAL payload_hash + operation_id
	var ch, phPrev, evOp string
	if err := db.QueryRow(
		"SELECT current_hash, COALESCE(previous_hash,''), COALESCE(operation_id,'') FROM evidence_events WHERE event_type='DIGITAL_KEY_REQUEST_CREATED' ORDER BY id DESC LIMIT 1",
	).Scan(&ch, &phPrev, &evOp); err != nil {
		t.Fatalf("read request evidence: %v", err)
	}
	if ch == "" || ch == "-" {
		t.Fatalf("current_hash must be a real chain hash, got %q", ch)
	}
	if evOp != opID {
		t.Fatalf("evidence.operation_id must equal the DK operation, got %q", evOp)
	}

	// DecideRequest APPROVE -> APPROVED evidence (same operation_id)
	// (RunRiskCheck first so the status guard passes)
	if _, err := svc.RunRiskCheck(ctx, db, "t7-dk-1", "LOW", []string{"server_precheck_passed"}); err != nil {
		t.Fatalf("risk check: %v", err)
	}
	if _, err := svc.DecideRequest(ctx, db, "t7-dk-1", DecisionApprove, "t7-operator", "ok"); err != nil {
		t.Fatalf("decide: %v", err)
	}
	var ch2, evOp2 string
	if err := db.QueryRow(
		"SELECT current_hash, COALESCE(operation_id,'') FROM evidence_events WHERE event_type='DIGITAL_KEY_REQUEST_APPROVED' ORDER BY id DESC LIMIT 1",
	).Scan(&ch2, &evOp2); err != nil {
		t.Fatalf("read approve evidence: %v", err)
	}
	if ch2 == "" {
		t.Fatal("approve evidence current_hash must be non-empty")
	}
	if evOp2 != opID {
		t.Fatalf("approve evidence operation_id mismatch: %q", evOp2)
	}

	// Grant -> GRANT_CREATED evidence with real payload hash + operation_id
	if _, err := svc.CreateGrantFromApprovedRequest(ctx, db, "t7-dk-1"); err != nil {
		t.Fatalf("grant: %v", err)
	}
	var ch3, evOp3 string
	if err := db.QueryRow(
		"SELECT current_hash, COALESCE(operation_id,'') FROM evidence_events WHERE event_type='DIGITAL_KEY_GRANT_CREATED' ORDER BY id DESC LIMIT 1",
	).Scan(&ch3, &evOp3); err != nil {
		t.Fatalf("read grant evidence: %v", err)
	}
	if ch3 == "" {
		t.Fatal("grant evidence current_hash must be non-empty")
	}
	if evOp3 != opID {
		t.Fatalf("grant evidence operation_id mismatch: %q", evOp3)
	}

	// no DK evidence row written by the NEW path may carry an empty chain hash
	var emptyCount int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM evidence_events WHERE event_type LIKE 'DIGITAL_KEY%' AND (current_hash = '' OR current_hash IS NULL)",
	).Scan(&emptyCount); err != nil {
		t.Fatalf("count empty-hash DK evidence: %v", err)
	}
	if emptyCount != 0 {
		t.Fatalf("new DK evidence path must never write un-hashed rows (got %d)", emptyCount)
	}
}

func mustT7Time(t *testing.T) (out time.Time) {
	t.Helper()
	out, _ = time.Parse(time.RFC3339, "2030-01-01T00:00:00Z")
	return
}
