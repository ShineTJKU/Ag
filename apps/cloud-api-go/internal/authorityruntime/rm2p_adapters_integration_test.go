//go:build integration

// RM2-04P new production adapter real-DB tests: SQLControlAdapter,
// SQLTrustAdapter, MySQLNonceStore, RM2BasePolicyAdapter. Each exercises the
// fail-closed contract against real MySQL. Duplicate prodDSN helper would be
// preferred package-private; we reuse the package-level prodDSN().
package authorityruntime

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/canonical"
	"aegisdrive/cloud-api-go/internal/authorization"
)

func TestRM2PNewAdaptersRealDB(t *testing.T) {
	db, err := sql.Open("mysql", prodDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}
	ctx := context.Background()
	gw := "gw-adp-test"

	// clean
	for _, q := range []string{
		`DELETE FROM gateway_identities WHERE gateway_id = ?`,
		`DELETE FROM entity_reputation WHERE subject_id = ?`,
		`DELETE FROM nonce_records WHERE gateway_id = ?`,
	} {
		if _, err := db.Exec(q, gw); err != nil {
			t.Fatalf("cleanup: %v", err)
		}
	}

	// --- Control ---
	ctl := &SQLControlAdapter{DB: db}
	if _, err := ctl.Resolve(ctx, gw, 0); !errors.Is(err, ErrAuthorityUnavailable) {
		t.Fatalf("control no-profile must BLOCK (ErrAuthorityUnavailable), got %v", err)
	}
	if _, err := (&SQLControlAdapter{DB: nil}).Resolve(ctx, gw, 0); !errors.Is(err, ErrAuthorityUnavailable) {
		t.Fatalf("control nil-DB must BLOCK, got %v", err)
	}
	if _, err := db.Exec(`INSERT INTO gateway_identities (gateway_id, public_key_pem, key_algorithm, key_status) VALUES (?, NULL, 'ECDSA_P256', 'ACTIVE')`, gw); err != nil {
		t.Fatalf("seed control identity: %v", err)
	}
	cs, err := ctl.Resolve(ctx, gw, 0)
	if err != nil || cs.Status != StatusActive {
		t.Fatalf("control ACTIVE expected StatusActive, got %+v err=%v", cs, err)
	}
	if _, err := db.Exec(`UPDATE gateway_identities SET key_status='ROTATING' WHERE gateway_id=?`, gw); err != nil {
		t.Fatalf("rotating: %v", err)
	}
	cs, err = ctl.Resolve(ctx, gw, 0)
	if err != nil || cs.Status != StatusRotating {
		t.Fatalf("control ROTATING expected StatusRotating, got %+v err=%v", cs, err)
	}
	if _, err := db.Exec(`UPDATE gateway_identities SET key_status='REVOKED' WHERE gateway_id=?`, gw); err != nil {
		t.Fatalf("revoked: %v", err)
	}
	cs, err = ctl.Resolve(ctx, gw, 0)
	if err != nil || cs.Status != StatusRevoked {
		t.Fatalf("control REVOKED expected StatusRevoked, got %+v err=%v", cs, err)
	}

	// --- Trust (INPUT) ---
	tr := &SQLTrustAdapter{DB: db}
	if _, err := tr.Resolve(ctx, gw, "ota"); !errors.Is(err, ErrAuthorityUnavailable) {
		t.Fatalf("trust no-profile must BLOCK, got %v", err)
	}
	if _, err := db.Exec(`INSERT INTO entity_reputation (subject_id, subject_type, score, trust_level, service_status) VALUES (?, 'GATEWAY', 95, 'HIGH', 'ACTIVE')`, gw); err != nil {
		t.Fatalf("seed trust: %v", err)
	}
	ts, err := tr.Resolve(ctx, gw, "ota")
	if err != nil || ts.Score != 95 || ts.Level != "HIGH" {
		t.Fatalf("trust expected (95,HIGH), got %+v err=%v", ts, err)
	}

	// --- Nonce replay ---
	ns := &MySQLNonceStore{DB: db}
	if err := (&MySQLNonceStore{DB: nil}).CheckReplay(ctx, gw, canonical.SignedOperationEnvelope{Nonce: "n"}); !errors.Is(err, ErrAuthorityUnavailable) {
		t.Fatalf("nonce nil-DB must fail-closed, got %v", err)
	}
	if err := ns.CheckReplay(ctx, gw, canonical.SignedOperationEnvelope{Nonce: "rm2p-nonce-1"}); err != nil {
		t.Fatalf("first nonce use must succeed, got %v", err)
	}
	if err := ns.CheckReplay(ctx, gw, canonical.SignedOperationEnvelope{Nonce: "rm2p-nonce-1"}); !errors.Is(err, ErrNonceReplay) {
		t.Fatalf("replayed nonce must be ErrNonceReplay, got %v", err)
	}
	if err := ns.CheckReplay(ctx, gw, canonical.SignedOperationEnvelope{Nonce: "rm2p-nonce-2"}); err != nil {
		t.Fatalf("second distinct nonce must succeed, got %v", err)
	}

	// --- Policy (minimal base) ---
	pol := &RM2BasePolicyAdapter{DB: db}
	if _, err := pol.Evaluate(ctx, authorization.TypedAuthorizationRequest{}, CapabilityState{Status: StatusActive}); err != nil {
		t.Fatalf("policy ACTIVE must not error, got %v", err)
	}
	if _, err := (&RM2BasePolicyAdapter{DB: nil}).Evaluate(ctx, authorization.TypedAuthorizationRequest{}, CapabilityState{Status: StatusActive}); !errors.Is(err, ErrAuthorityUnavailable) {
		t.Fatalf("policy nil-DB must BLOCK, got %v", err)
	}
	pr, err := pol.Evaluate(ctx, authorization.TypedAuthorizationRequest{}, CapabilityState{Status: StatusActive})
	if err != nil || pr.Decision != authorization.DecisionAllow {
		t.Fatalf("policy ACTIVE expected ALLOW, got %+v err=%v", pr, err)
	}
	pr, _ = pol.Evaluate(ctx, authorization.TypedAuthorizationRequest{}, CapabilityState{Status: StatusRestricted})
	if pr.Decision != authorization.DecisionAllowRestricted {
		t.Fatalf("policy RESTRICTED expected ALLOW_RESTRICTED, got %v", pr.Decision)
	}
	pr, _ = pol.Evaluate(ctx, authorization.TypedAuthorizationRequest{}, CapabilityState{Status: StatusSuspended})
	if pr.Decision != authorization.DecisionDeny || pr.ReasonCodes[0] != authorization.ReasonPolicyDeny {
		t.Fatalf("policy SUSPENDED expected DENY POLICY_DENY, got %v", pr.Decision)
	}
}
