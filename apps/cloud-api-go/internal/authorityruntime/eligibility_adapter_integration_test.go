//go:build integration

// RM2-03A (task rm2-03a) production Eligibility EligibilityPort adapter
// real-DB verification. SQLEligibilityAdapter reads the newest versioned
// eligibility_profiles row for (subject, domain-from-action) and maps its
// §3.3 status to the runtime enum, so AuthorizeTyped step 5 reads a REAL
// eligibility verdict — never a fabricated ACTIVE.
//
// Requires migration up82 in the test DB (run TestUp82RealDB first or rely on
// the persistent aegisdrive_rm2_test database already carrying the RM2 chain).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestSQLEligibilityAdapterRealDB ./internal/authorityruntime/
package authorityruntime

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/authorization"
)

func eligibilityAdapterDSN() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func seedEligibilityProfile(t *testing.T, db *sql.DB, profileID, subjectID, domain, status string, version int64, validFrom, validUntil time.Time) {
	t.Helper()
	var vf interface{} = validFrom
	var vu interface{} = validUntil
	if validUntil.IsZero() {
		vu = nil
	}
	if _, err := db.Exec(`
INSERT INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status, valid_from, valid_until, version, policy_version, profile_digest)
VALUES (?, ?, 'GATEWAY', ?, ?, ?, ?, ?, 1, '0xseed')`,
		profileID, subjectID, domain, status, vf, vu, version); err != nil {
		t.Fatalf("seed eligibility profile %s: %v", profileID, err)
	}
}

func TestSQLEligibilityAdapterRealDB(t *testing.T) {
	db, err := sql.Open("mysql", eligibilityAdapterDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	ctx := context.Background()
	adapter := &SQLEligibilityAdapter{DB: db}

	now := time.Now().UTC()

	// 1. Fail-closed: a (subject, domain) with NO profile -> ErrAuthorityUnavailable
	//    (BLOCKED by the runtime), NEVER a default-ACTIVE.
	if _, err := adapter.Resolve(ctx, "gw-no-profile", authorization.ActionOTAPermitIssue); !errors.Is(err, ErrAuthorityUnavailable) {
		t.Fatalf("no-profile must fail closed with ErrAuthorityUnavailable, got %v", err)
	}

	// 2. nil-DB -> ErrAuthorityUnavailable.
	if _, err := (&SQLEligibilityAdapter{DB: nil}).Resolve(ctx, "x", authorization.ActionOTAPermitIssue); !errors.Is(err, ErrAuthorityUnavailable) {
		t.Fatalf("nil-DB adapter must fail closed with ErrAuthorityUnavailable, got %v", err)
	}

	// 3. Unknown/malformed action (no domain mapping) -> ErrAuthorityUnavailable.
	if _, err := adapter.Resolve(ctx, "gw-1", authorization.ActionType("BOGUS")); !errors.Is(err, ErrAuthorityUnavailable) {
		t.Fatalf("unknown action must fail closed with ErrAuthorityUnavailable, got %v", err)
	}

	// 4. ACTIVE profile -> StatusActive (passes the hard gate).
	seedEligibilityProfile(t, db, "elig-act-1", "gw-act", "ota", "ACTIVE", 1, now.Add(-24*time.Hour), now.Add(24*time.Hour))
	st, err := adapter.Resolve(ctx, "gw-act", authorization.ActionOTAPermitIssue)
	if err != nil {
		t.Fatalf("ACTIVE resolve: %v", err)
	}
	if st.Status != StatusActive {
		t.Fatalf("ACTIVE profile -> StatusActive, got %v", st.Status)
	}

	// 5. SUSPENDED -> StatusSuspended (runtime FREEZEs with ELIGIBILITY_REVOKED).
	seedEligibilityProfile(t, db, "elig-susp-1", "gw-susp", "ota", "SUSPENDED", 1, now.Add(-24*time.Hour), now.Add(24*time.Hour))
	st, err = adapter.Resolve(ctx, "gw-susp", authorization.ActionOTAPermitIssue)
	if err != nil {
		t.Fatalf("SUSPENDED resolve: %v", err)
	}
	if st.Status != StatusSuspended {
		t.Fatalf("SUSPENDED profile -> StatusSuspended, got %v", st.Status)
	}

	// 6. REVOKED -> StatusRevoked (runtime DENYs with ELIGIBILITY_REVOKED).
	seedEligibilityProfile(t, db, "elig-rev-1", "gw-rev", "ota", "REVOKED", 1, now.Add(-24*time.Hour), now.Add(24*time.Hour))
	st, err = adapter.Resolve(ctx, "gw-rev", authorization.ActionOTAPermitIssue)
	if err != nil {
		t.Fatalf("REVOKED resolve: %v", err)
	}
	if st.Status != StatusRevoked {
		t.Fatalf("REVOKED profile -> StatusRevoked, got %v", st.Status)
	}

	// 7. Expired window -> StatusExpired (deny), regardless of stored status.
	seedEligibilityProfile(t, db, "elig-exp-1", "gw-exp", "ota", "ACTIVE", 1, now.Add(-48*time.Hour), now.Add(-24*time.Hour))
	st, err = adapter.Resolve(ctx, "gw-exp", authorization.ActionOTAPermitIssue)
	if err != nil {
		t.Fatalf("EXPIRED resolve: %v", err)
	}
	if st.Status != StatusExpired {
		t.Fatalf("expired-window ACTIVE profile -> StatusExpired, got %v", st.Status)
	}

	// 8. Versioning: newest version wins (version 2 ACTIVE after version 1 REVOKED).
	seedEligibilityProfile(t, db, "elig-v1", "gw-ver", "ota", "REVOKED", 1, now.Add(-24*time.Hour), now.Add(24*time.Hour))
	seedEligibilityProfile(t, db, "elig-v2", "gw-ver", "ota", "ACTIVE", 2, now.Add(-24*time.Hour), now.Add(24*time.Hour))
	st, err = adapter.Resolve(ctx, "gw-ver", authorization.ActionOTAPermitIssue)
	if err != nil {
		t.Fatalf("versioned resolve: %v", err)
	}
	if st.Status != StatusActive {
		t.Fatalf("version-2 ACTIVE must win over version-1 REVOKED, got %v", st.Status)
	}

	// 9. V2X action maps to v2x domain: a digital_key-domain-only subject has no
	// V2X profile -> BLOCKED (fail-closed cross-domain).
	seedEligibilityProfile(t, db, "elig-dk-1", "gw-dk", "digital_key", "ACTIVE", 1, now.Add(-24*time.Hour), now.Add(24*time.Hour))
	if _, err := adapter.Resolve(ctx, "gw-dk", authorization.ActionV2XAllocate); !errors.Is(err, ErrAuthorityUnavailable) {
		t.Fatalf("subject with only digital_key profile must BLOCK on v2x action, got %v", err)
	}
}
