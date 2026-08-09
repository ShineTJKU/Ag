//go:build integration

// RM2-07A Supplier Identity & Eligibility gate — real-DB negative matrix
// (Boundary B1, RM2_07_OTA_GOVERNANCE_SPLIT.md). Verifies against the live
// aegisdrive_rm2_test database:
//
//   - Supplier ACTIVE + valid low-S signature + ACTIVE OTA-domain profile -> ALLOW;
//   - Supplier REVOKED + VALID low-S signature -> DENY ELIGIBILITY_REVOKED
//     (fail-closed: the cryptographically valid signature does NOT rescue a
//     REVOKED supplier);
//   - admin/operator JWT session claiming a supplier -> DENY IDENTITY_TYPE_MISMATCH
//     (B1: no admin(role=supplier) impersonation);
//   - a gateway-only / unregistered identity -> DENY IDENTITY_TYPE_MISMATCH.
//
// Requires up86 (ota_suppliers) + up82 (eligibility_profiles) in the DB.
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestSupplierGateRealDB ./internal/authorityruntime/
package authorityruntime

import (
	"context"
	"database/sql"
	"encoding/hex"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func supplierGateDSN() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

// seedSupplier inserts an ota_suppliers row.
func seedSupplier(t *testing.T, db *sql.DB, supplierID, identityID, status string) {
	t.Helper()
	if _, err := db.Exec(`
INSERT INTO ota_suppliers (supplier_id, identity_id, status, eligibility_profile_id, organization_digest)
VALUES (?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE status = VALUES(status)`,
		supplierID, identityID, status, "ep-"+identityID, "0xorg-"+identityID); err != nil {
		t.Fatalf("seed supplier %s: %v", supplierID, err)
	}
}

// seedSupplierEligibility inserts a SUPPLIER OTA-domain eligibility profile
// with a near past valid_from so the time-window guard keeps it ACTIVE.
func seedSupplierEligibility(t *testing.T, db *sql.DB, profileID, subjectID, status string) {
	t.Helper()
	now := time.Now().UTC()
	if _, err := db.Exec(`
INSERT INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status, valid_from, valid_until, version, policy_version, profile_digest)
VALUES (?, ?, 'SUPPLIER', 'ota', ?, ?, DATE_ADD(?, INTERVAL 30 DAY), 1, 1, '0xsup')`,
		profileID, subjectID, status, now.Add(-24*time.Hour), now); err != nil {
		t.Fatalf("seed supplier eligibility %s: %v", profileID, err)
	}
}

func TestSupplierGateRealDB(t *testing.T) {
	db, err := sql.Open("mysql", supplierGateDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	ctx := context.Background()
	ob := &SupplierGate{DB: db}

	suffix := time.Now().UTC().Format("150405")
	supplierID := "SUP-GATE-" + suffix
	supplierIDRevoked := "SUP-GATE-RVK-" + suffix
	identityActive := "SUPPLIER_GATE_A_" + suffix
	identityRevoked := "SUPPLIER_GATE_R_" + suffix

	privActive, pubActive := testSupplierP256(t)
	privRevoked, pubRevoked := testSupplierP256(t)
	releaseID := "REL-GATE-" + suffix
	digestHex := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

	sigActive := signProposal(t, privActive, supplierID, identityActive, releaseID, digestHex)
	sigRevoked := signProposal(t, privRevoked, supplierIDRevoked, identityRevoked, releaseID, digestHex)

	// case1: ACTIVE supplier + ACTIVE OTA eligibility -> ALLOW (valid signature).
	seedSupplier(t, db, supplierID, identityActive, "ACTIVE")
	seedSupplierEligibility(t, db, "ep-"+identityActive, identityActive, "ACTIVE")
	res, err := ob.AuthorizeProposal(ctx, false, supplierID, identityActive, releaseID, digestHex, pubActive, hex.EncodeToString(sigActive))
	if err != nil {
		t.Fatalf("case1: unexpected error: %v", err)
	}
	if !res.Allowed {
		t.Fatalf("case1: ACTIVE supplier + valid signature + ACTIVE eligibility must ALLOW, got %+v", res)
	}

	// case2: REVOKED supplier + VALID signature -> DENY ELIGIBILITY_REVOKED (fail-closed).
	seedSupplier(t, db, supplierIDRevoked, identityRevoked, "REVOKED")
	seedSupplierEligibility(t, db, "ep-"+identityRevoked, identityRevoked, "ACTIVE")
	res, err = ob.AuthorizeProposal(ctx, false, supplierIDRevoked, identityRevoked, releaseID, digestHex, pubRevoked, hex.EncodeToString(sigRevoked))
	if err != nil {
		t.Fatalf("case2: unexpected error: %v", err)
	}
	if res.Allowed {
		t.Fatalf("case2: REVOKED supplier must DENY even with a VALID signature")
	}
	if res.Reason != SupplierReasonEligibilityRevoked {
		t.Fatalf("case2: want ELIGIBILITY_REVOKED, got %s", res.Reason)
	}
	if !res.SignatureValid {
		t.Fatalf("case2: deny must record the signature was VALID (fail-closed, not a verify failure)")
	}

	// case3: admin/operator JWT session claiming a supplier -> DENY IDENTITY_TYPE_MISMATCH.
	res, err = ob.AuthorizeProposal(ctx, true, supplierID, identityActive, releaseID, digestHex, pubActive, hex.EncodeToString(sigActive))
	if err != nil {
		t.Fatalf("case3: unexpected error: %v", err)
	}
	if res.Allowed || res.Reason != SupplierReasonIdentityTypeMismatch {
		t.Fatalf("case3: admin impersonation must DENY with IDENTITY_TYPE_MISMATCH, got %+v", res)
	}

	// case4: a gateway-only / unregistered identity -> DENY IDENTITY_TYPE_MISMATCH.
	unregisteredID := "GATEWAY_NOT_A_SUPPLIER_" + suffix
	sigNonSup := signProposal(t, privActive, supplierID, unregisteredID, releaseID, digestHex)
	res, err = ob.AuthorizeProposal(ctx, false, supplierID, unregisteredID, releaseID, digestHex, pubActive, hex.EncodeToString(sigNonSup))
	if err != nil {
		t.Fatalf("case4: unexpected error: %v", err)
	}
	if res.Allowed || res.Reason != SupplierReasonIdentityTypeMismatch {
		t.Fatalf("case4: a non-supplier identity must DENY with IDENTITY_TYPE_MISMATCH, got %+v", res)
	}
}
