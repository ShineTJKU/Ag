//go:build integration

// PRE-CPDL-V2XEVIDENCE-08 (TASK-08) acceptance: the V2X final decision
// establishes candidate -> evidence -> anchor chain. The decision evidence's
// REAL evidence_id is written back to v2x_candidates.evidence_id, so
// EXPORT_EVIDENCE / candidate detail return a real id (never empty) and the
// anchor status is readable through the candidate row.
//
// Real MySQL (aegisdrive_rm2_test @127.0.0.1:33308). SERIAL (-p 1).
package v2xopssvc

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/application/evidencesvc"
	"aegisdrive/cloud-api-go/internal/domain/evidence"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)


type t8Writer struct{ svc *evidencesvc.EvidenceService }

func (a *t8Writer) PostV2XEvidence(ctx context.Context, db *sql.DB, in V2XEvidenceInput) (string, error) {
	return a.svc.PostEvent(ctx, db, &evidence.EvidenceEvent{
		EventType:   in.EventType,
		EntityType:  "v2x_candidate",
		EntityID:    in.CandidateID,
		Actor:       in.GatewayID,
				Data:        fmt.Sprintf(`{"candidate_id":"%s","subject_id":"%s"}`, in.CandidateID, in.SubjectID),
		VehicleID:   in.VehicleID,
		GatewayID:   in.GatewayID,
		OperationID: in.OperationID,
	})
}

func t8DSN() string {
	if v := os.Getenv("AEGIS_TEST_MYSQL_DSN"); v != "" {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func TestV2XCandidateEvidenceChain_RealDB(t *testing.T) {
	db, err := sql.Open("mysql", t8DSN())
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
	_, _ = db.Exec("DELETE FROM v2x_candidates")
	_, _ = db.Exec("DELETE FROM evidence_events WHERE event_type LIKE 'V2X%'")

	ctx := context.Background()
	svc := NewService(nil, &t8Writer{svc: evidencesvc.NewEvidenceService()})

	// candidate starts CANDIDATE_PENDING, then final decision TRUSTED
	if _, err := svc.IngestCandidate(ctx, db, IngestCandidateInput{
		CandidateID: "cand-t8", EventID: "evt-t8", SubjectID: "sbj-t8",
		VehicleID: "veh-t8", GatewayID: "gw-t8", EventType: "V2X_VEHICLE_BEHAVIOR",
		PayloadHash: "0x" + stringOfT8("cd"), RiskLevel: "LOW", Threshold: 3,
	}); err != nil {
		t.Fatalf("ingest: %v", err)
	}
	// threshold reached (support) so EvaluateCandidate is allowed
	if _, err := db.Exec("UPDATE v2x_candidates SET status = 'THRESHOLD_REACHED', support_count = 3 WHERE candidate_id = 'cand-t8'"); err != nil {
		t.Fatalf("bump candidate: %v", err)
	}

	cd, err := svc.EvaluateCandidate(ctx, db, "cand-t8", DecisionTrusted, "confirm")
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if cd.EvidenceID == "" {
		t.Fatal("final-decision candidate must carry a REAL evidence_id (write-back), got empty")
	}

	// the evidence row exists with a real chain hash
	var ch string
	if err := db.QueryRow("SELECT current_hash FROM evidence_events WHERE evidence_id = ?", cd.EvidenceID).Scan(&ch); err != nil {
		t.Fatalf("read decision evidence %s: %v", cd.EvidenceID, err)
	}
	if ch == "" || ch == "-" {
		t.Fatalf("decision evidence current_hash invalid: %q", ch)
	}

	// EXPORT_EVIDENCE semantics: candidate detail returns the same real id
	cd2, err := svc.GetCandidateDetail(ctx, db, "cand-t8")
	if err != nil {
		t.Fatalf("get detail: %v", err)
	}
	if cd2.EvidenceID != cd.EvidenceID {
		t.Fatalf("EXPORT must return the persisted evidence_id (got %q want %q)", cd2.EvidenceID, cd.EvidenceID)
	}
}

func stringOfT8(hex string) string {
	out := ""
	for i := 0; i < 32; i++ {
		out += hex
	}
	return out
}

var _ = time.Now