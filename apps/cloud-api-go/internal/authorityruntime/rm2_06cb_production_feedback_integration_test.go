//go:build integration

// RM2-06C-B (task card RM2-06C-B-PRODUCTION.md) — OTA PRODUCTION feedback loop
// closure through the RM2-04P production AuthorizationHost + the production
// twin-table CAS write, against REAL MySQL (aegisdrive_rm2_test @127.0.0.1:33308).
//
// Proves the card's mandated loop:
//
//	Operation A (real production AuthorizationHost.Authorize, ActionOTAKeyGrant)
//	  -> ALLOW (persisted decision + AuthoritySnapshot)
//	  -> settlement suspends the OTA_KEY_GRANT capability via the production
//	     atomic CAS closure (OTAProductionFeedbackClosure.SuspendOTAKeyGrant) that
//	     advances the ADR-001 twin-table head N -> N+1 SUSPENDED
//	-> Operation B (the SAME production AuthorizationHost)
//	  -> re-reads N+1 through SQLCapabilityAdapter (capability_heads)
//	  -> DENY(CAPABILITY_SUSPENDED)
//
// NO manual SQL in the feedback legs: Op A and Op B both go through the single
// RM2-04P host; the SUSPEND is written by the production CAS closure (not an
// UPDATE). The only SQL in this test is legitimate fixture setup / assertion
// reads, exactly as RM2-04P production_wiring_integration_test.go.
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestRM206CB_OTAProductionFeedback_HostDeny ./internal/authorityruntime/
package authorityruntime

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"database/sql"
	"testing"
	"time"

	"aegisdrive/cloud-api-go/internal/authorization"
)

// TestRM206CB_OTAProductionFeedback_HostDeny proves the RM2-06C-B OTA production
// feedback loop through the RM2-04P host: Op A ALLOW -> CAS SUSPEND N+1 ->
// Op B DENY(CAPABILITY_SUSPENDED).
func TestRM206CB_OTAProductionFeedback_HostDeny(t *testing.T) {
	db, err := sql.Open("mysql", prodDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	defer db.Close()
	ctx := context.Background()

	gw := "gw-rm2-06cb"
	veh := "veh-rm2-06cb"

	// clean baseline on the RM2 fixture tables (isolated test DB).
	for _, q := range []string{
		`DELETE FROM gateway_identities`,
		`DELETE FROM eligibility_profiles`,
		`DELETE FROM risk_policies`,
		`DELETE FROM capability_epoch_records`,
		`DELETE FROM capability_heads`,
		`DELETE FROM entity_reputation`,
		`DELETE FROM nonce_records`,
		`DELETE FROM vehicle_gateway_bindings`,
		`DELETE FROM authority_snapshots`,
		`DELETE FROM authorization_decisions`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("cleanup: %v", err)
		}
	}

	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	seedBaseAuthority(t, db, gw, veh, &priv.PublicKey) // seeds gateway_identities + binding + risk + capability ACTIVE head + trust
	seedEligibility(t, db, gw)

	runtime := NewProductionRuntime(db)
	host := NewAuthorizationHost(runtime)
	otaClosure := NewOTAProductionFeedbackClosure(db)

	// --- Operation A: production host authorizes the OTA KeyGrant ---
	opA := authorization.TypedAuthorizationRequest{
		OperationID: reqOpID("06CB-OPA"),
		ActionType:  authorization.ActionOTAKeyGrant,
		Actor:       authorization.SubjectRef{IdentityID: gw, OperationKeyID: gw},
		Resource:    authorization.ResourceRef{ResourceID: veh, Domain: "ota"},
		Envelope:    prodEnv(gw, veh, priv, "OTA", authorization.ActionOTAKeyGrant),
		RequestedAt: time.Now().UTC(),
	}
	resA, err := host.Authorize(ctx, opA)
	if err != nil {
		t.Fatalf("Op A unexpected err: %v", err)
	}
	if resA == nil || resA.Decision == nil {
		t.Fatalf("Op A returned nil decision")
	}
	if resA.Decision.Decision != authorization.DecisionAllow {
		t.Fatalf("Op A (OTA_KEY_GRANT, ACTIVE head) must ALLOW, got %v (%v)", resA.Decision.Decision, resA.ReasonCode)
	}
	if resA.Snapshot == nil || resA.Snapshot.SnapshotID == "" || resA.Decision.DecisionID == "" {
		t.Fatalf("Op A ALLOW must persist a decision + snapshot")
	}
	t.Logf("Op A: ALLOW (decision=%s snapshot=%s)", resA.Decision.DecisionID, resA.Snapshot.SnapshotID)

	// Read the current head epoch (N) before the settlement.
	var preEpoch int64
	var preStatus string
	if err := db.QueryRowContext(ctx, `
SELECT current_epoch, current_status FROM capability_heads
WHERE subject_id = ? AND domain = 'ota' AND capability_type = ?`,
		gw, OTAKeyGrantCapabilityType).Scan(&preEpoch, &preStatus); err != nil {
		t.Fatalf("read pre-settlement head: %v", err)
	}
	if preStatus != "ACTIVE" {
		t.Fatalf("pre-settlement head must be ACTIVE, got %s", preStatus)
	}

	// --- Settlement: the OTA untrusted settlement drives the production CAS
	// closure that persists N+1 SUSPENDED into the twin-table the host reads. ---
	adv, err := otaClosure.SuspendOTAKeyGrant(ctx, gw, "settle-rm2-06cb-opa", 1)
	if err != nil {
		t.Fatalf("settlement CAS suspend: %v", err)
	}
	if !adv.Applied {
		t.Fatalf("settlement CAS must apply (applied=%v already=%v)", adv.Applied, adv.AlreadyApplied)
	}
	if adv.NewEpoch != preEpoch+1 || adv.NewStatus != "SUSPENDED" {
		t.Fatalf("settlement CAS must advance N+1 SUSPENDED, got previous=%d new=%d(%s)", preEpoch, adv.NewEpoch, adv.NewStatus)
	}
	t.Logf("Settlement CAS: head %d(%s) -> %d SUSPENDED", preEpoch, preStatus, adv.NewEpoch)

	// --- Operation B: the SAME production host re-authorizes the OTA KeyGrant. ---
	opB := authorization.TypedAuthorizationRequest{
		OperationID: reqOpID("06CB-OPB"),
		ActionType:  authorization.ActionOTAKeyGrant,
		Actor:       authorization.SubjectRef{IdentityID: gw, OperationKeyID: gw},
		Resource:    authorization.ResourceRef{ResourceID: veh, Domain: "ota"},
		Envelope:    prodEnv(gw, veh, priv, "OTA", authorization.ActionOTAKeyGrant),
		RequestedAt: time.Now().UTC(),
	}
	resB, err := host.Authorize(ctx, opB)
	if err != nil {
		t.Fatalf("Op B unexpected err: %v", err)
	}
	if resB == nil || resB.Decision == nil {
		t.Fatalf("Op B returned nil decision")
	}
	if resB.Decision.Decision != authorization.DecisionDeny {
		t.Fatalf("Op B (capability N+1 SUSPENDED) must DENY, got %v (%v)", resB.Decision.Decision, resB.ReasonCode)
	}
	if resB.ReasonCode != authorization.ReasonCapabilitySuspended {
		t.Fatalf("Op B reason must be CAPABILITY_SUSPENDED, got %v", resB.ReasonCode)
	}
	t.Logf("Op B: DENY(CAPABILITY_SUSPENDED) — loop closed via RM2-04P host + twin-table N+1")

	// Independent read: the twin-table head re-read by SQLCapabilityAdapter is N+1 SUSPENDED.
	var postEpoch int64
	var postStatus, postRecordID string
	if err := db.QueryRowContext(ctx, `
SELECT h.current_epoch, h.current_status, h.current_record_id
FROM capability_heads h
WHERE h.subject_id = ? AND h.domain = 'ota' AND h.capability_type = ?`,
		gw, OTAKeyGrantCapabilityType).Scan(&postEpoch, &postStatus, &postRecordID); err != nil {
		t.Fatalf("read post-settlement head: %v", err)
	}
	if postEpoch != preEpoch+1 || postStatus != "SUSPENDED" {
		t.Fatalf("head must be N+1 SUSPENDED, got epoch=%d status=%s", postEpoch, postStatus)
	}
	t.Logf("confirm: capability_heads = epoch %d SUSPENDED (%s)", postEpoch, postRecordID)
}
