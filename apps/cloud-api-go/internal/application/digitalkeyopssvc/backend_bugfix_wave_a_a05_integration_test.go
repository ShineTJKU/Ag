//go:build integration

// BACKEND-BUGFIX-WAVE-A A05 (DK-F8): RowsAffected==0 must never be a silent
// 200. The service classifies a zero-row state transition by re-reading the
// SAME object identity:
//   - row absent             -> ErrNotFound   (HTTP 404 NOT_FOUND)
//   - row present, wrong state -> ErrConflict  (HTTP 409 STATE_CONFLICT)
//
// Real MySQL (aegisdrive_rm2_test). SERIAL (-p 1).
package digitalkeyopssvc

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/application/evidencesvc"
	"aegisdrive/cloud-api-go/internal/domain/evidence"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func a05DSN() string {
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

type a05Writer struct{ svc *evidencesvc.EvidenceService }

func (a *a05Writer) PostDKEvidence(ctx context.Context, db *sql.DB, in DKEvidenceInput) (string, error) {
	return a.svc.PostEvent(ctx, db, &evidence.EvidenceEvent{
		EventType:  in.EventType,
		EntityType: "digital_key_request",
		EntityID:   in.RequestID,
		Actor:      in.GatewayID,
		Data:       `{"request_id":"` + in.RequestID + `","detail":"` + in.Detail + `"}`,
		VehicleID:  in.VehicleID,
		GatewayID:  in.GatewayID,
		OperationID: in.OperationID,
	})
}

func a05Svc() *Service {
	return NewService(nil, &a05Writer{svc: evidencesvc.NewEvidenceService()})
}

func a05Time(t *testing.T) time.Time {
	t.Helper()
	return time.Now().Add(24 * time.Hour).UTC()
}

func TestA05RowsAffectedClassifiesStateConflictAndNotFound_RealDB(t *testing.T) {
	db, err := sql.Open("mysql", a05DSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (aegisdrive-rm2-mysql :33308): %v", err)
	}
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	for _, tbl := range []string{"evidence_events", "digital_key_requests", "digital_key_grants", "operations"} {
		_, _ = db.Exec("DELETE FROM " + tbl)
	}
	ctx := context.Background()
	svc := a05Svc()
	opID := "00000000000000000000000000000000000000000000000000000000000000a5"

	// --- setup: one request flows REQUEST_CREATED -> PENDING_APPROVAL -> APPROVED ---
	rd, err := svc.CreateRequest(ctx, db, CreateRequestInput{
		RequestID: "a05-req-1", VehicleID: "veh-a05", GatewayID: "gw-a05", RequesterID: "sbj-a05",
		DeviceID: "dev-a05", RequestedScopes: []string{"UNLOCK"},
		ValidUntil: a05Time(t), Reason: "a05", OperationID: opID,
	})
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	if _, err := svc.RunRiskCheck(ctx, db, rd.RequestID, "LOW", nil); err != nil {
		t.Fatalf("risk check: %v", err)
	}
	if _, err := svc.DecideRequest(ctx, db, rd.RequestID, DecisionApprove, "op-a05", "ok"); err != nil {
		t.Fatalf("decide: %v", err)
	}

	// --- CASE: DecideRequest again (row exists, state APPROVED != PENDING_APPROVAL) -> ErrConflict ---
	_, err = svc.DecideRequest(ctx, db, rd.RequestID, DecisionReject, "op-a05", "retry")
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("re-decide on non-PENDING_APPROVAL must be ErrConflict, got %v", err)
	}

	// --- CASE: DecideRequest on a missing request -> ErrNotFound ---
	_, err = svc.DecideRequest(ctx, db, "a05-req-missing", DecisionApprove, "op-a05", "x")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("decide missing request must be ErrNotFound, got %v", err)
	}

	// --- CASE: RunRiskCheck again (row exists, state APPROVED != REQUEST_CREATED) -> ErrConflict ---
	_, err = svc.RunRiskCheck(ctx, db, rd.RequestID, "HIGH", []string{"x"})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("re-risk-check on non-REQUEST_CREATED must be ErrConflict, got %v", err)
	}

	// --- setup: grant from an approved request ---
	rd2, err := svc.CreateRequest(ctx, db, CreateRequestInput{
		RequestID: "a05-req-2", VehicleID: "veh-a05", GatewayID: "gw-a05", RequesterID: "sbj-a05",
		DeviceID: "dev-a05", RequestedScopes: []string{"UNLOCK"},
		ValidUntil: a05Time(t), Reason: "a05", OperationID: opID,
	})
	if err != nil {
		t.Fatalf("create request 2: %v", err)
	}
	if _, err := svc.RunRiskCheck(ctx, db, rd2.RequestID, "LOW", nil); err != nil {
		t.Fatalf("risk check 2: %v", err)
	}
	if _, err := svc.DecideRequest(ctx, db, rd2.RequestID, DecisionApprove, "op-a05", "ok"); err != nil {
		t.Fatalf("decide 2: %v", err)
	}
	g, err := svc.CreateGrantFromApprovedRequest(ctx, db, rd2.RequestID)
	if err != nil {
		t.Fatalf("create grant: %v", err)
	}
	if _, err := svc.RevokeGrant(ctx, db, g.GrantID, "op-a05", "misuse"); err != nil {
		t.Fatalf("revoke grant: %v", err)
	}

	// --- CASE: RevokeGrant again (row exists, state REVOKED != ACTIVE) -> ErrConflict ---
	_, err = svc.RevokeGrant(ctx, db, g.GrantID, "op-a05", "again")
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("re-revoke must be ErrConflict, got %v", err)
	}

	// --- CASE: RevokeGrant on a missing grant -> ErrNotFound ---
	_, err = svc.RevokeGrant(ctx, db, "a05-grant-missing", "op-a05", "x")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("revoke missing grant must be ErrNotFound, got %v", err)
	}
}

// TestA05ClassifierRaceSafe proves the zero-row classifier never returns a
// silent success even when the row appears concurrently: every outcome is
// either ErrNotFound (row not yet visible) or ErrConflict (row now present in
// a non-expected state) — never nil.
func TestA05ClassifierRaceSafe_RealDB(t *testing.T) {
	db, err := sql.Open("mysql", a05DSN())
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
	_, _ = db.Exec("DELETE FROM digital_key_requests")
	ctx := context.Background()
	svc := a05Svc()
	reqID := fmt.Sprintf("a05-race-%d", time.Now().UnixNano())

	var wg sync.WaitGroup
	errs := make(chan error, 64)
	// inserter: creates the row in APPROVED state (never REQUEST_CREATED)
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(2 * time.Millisecond) // let classifier race ahead
		_, err := db.Exec(`INSERT INTO digital_key_requests
			(request_id, vehicle_id, gateway_id, requester_id, device_id, requested_scopes, status,
			 risk_level, reason, valid_from, valid_until, created_at, updated_at)
			VALUES (?, 'veh-a05', 'gw-a05', 'sbj-a05', 'dev-a05', '["UNLOCK"]', 'APPROVED',
			        'LOW', 'race', NOW(), DATE_ADD(NOW(), INTERVAL 1 DAY), NOW(), NOW())`, reqID)
		if err != nil {
			errs <- err
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 40; i++ {
			err := svc.classifyRequestState(ctx, db, reqID, "REQUEST_CREATED")
			if err == nil {
				errs <- fmt.Errorf("classifier returned nil (silent success) at iteration %d", i)
				return
			}
			if !errors.Is(err, ErrNotFound) && !errors.Is(err, ErrConflict) {
				errs <- fmt.Errorf("classifier returned unexpected error %v at iteration %d", err, i)
				return
			}
		}
	}()
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("race classifier: %v", err)
	}
}
