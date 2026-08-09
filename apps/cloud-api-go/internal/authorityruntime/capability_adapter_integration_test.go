//go:build integration

// RM2-06 (task rm2-06) production CapabilityPort adapter real-DB verification.
// The SQLCapabilityAdapter reads the ADR-001 twin-table model
// (capability_heads -> current_epoch/current_status) and maps it to the
// authorityruntime Status enum so the AuthorizeTyped CAPABILITY hard gate
// (Step 6) reads the CURRENT epoch status (not a fabricated value).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestSQLCapabilityAdapterRealDB ./internal/authorityruntime/
package authorityruntime

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func capAdapterDSN() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func seedCapHead(t *testing.T, db *sql.DB, subject, domain, capType string, epoch int64, status string, recordID string) {
	t.Helper()
	if _, err := db.Exec(`DELETE FROM capability_epoch_records`); err != nil {
		t.Fatalf("clear records: %v", err)
	}
	if _, err := db.Exec(`DELETE FROM capability_heads`); err != nil {
		t.Fatalf("clear heads: %v", err)
	}
	if _, err := db.Exec(`
INSERT INTO capability_epoch_records (record_id, subject_id, domain, capability_type, epoch, status, policy_version)
VALUES (?, ?, ?, ?, ?, ?, 1)`, recordID, subject, domain, capType, epoch, status); err != nil {
		t.Fatalf("seed record: %v", err)
	}
	if _, err := db.Exec(`
INSERT INTO capability_heads (subject_id, domain, capability_type, current_epoch, current_status, current_record_id)
VALUES (?, ?, ?, ?, ?, ?)`, subject, domain, capType, epoch, status, recordID); err != nil {
		t.Fatalf("seed head: %v", err)
	}
}

func TestSQLCapabilityAdapterRealDB(t *testing.T) {
	db, err := sql.Open("mysql", capAdapterDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}

	ctx := context.Background()
	adapter := &SQLCapabilityAdapter{DB: db}

	// 1. No head established -> open (StatusActive, epoch 0).
	if _, err := db.Exec(`DELETE FROM capability_epoch_records`); err != nil {
		t.Fatalf("clear records: %v", err)
	}
	if _, err := db.Exec(`DELETE FROM capability_heads`); err != nil {
		t.Fatalf("clear heads: %v", err)
	}
	stOpen, err := adapter.Resolve(ctx, "vehicle-cat-0", "ota", "OTA_INSTALL", 0)
	if err != nil {
		t.Fatalf("open resolve: %v", err)
	}
	if stOpen.Status != StatusActive || stOpen.CurrentEpoch != 0 {
		t.Fatalf("open capability -> %+v, want ACTIVE epoch 0", stOpen)
	}

	// 2. Established SUSPENDED epoch 3 -> StatusSuspended.
	seedCapHead(t, db, "vehicle-cat-1", "ota", "OTA_INSTALL", 3, "SUSPENDED", "rec-susp-1")
	stS, err := adapter.Resolve(ctx, "vehicle-cat-1", "ota", "OTA_INSTALL", 3)
	if err != nil {
		t.Fatalf("suspended resolve: %v", err)
	}
	if stS.Status != StatusSuspended || stS.CurrentEpoch != 3 || stS.RequestedEpoch != 3 {
		t.Fatalf("suspended capability -> %+v, want SUSPENDED epoch 3", stS)
	}

	// 3. Established ACTIVE epoch 7 with a REQUESTED stale epoch -> runtime must
	//    reject CAPABILITY_EPOCH_STALE (the adapter surfaces RequestedEpoch+CurrentEpoch).
	seedCapHead(t, db, "vehicle-cat-2", "ota", "OTA_INSTALL", 7, "ACTIVE", "rec-act-2")
	stA, err := adapter.Resolve(ctx, "vehicle-cat-2", "ota", "OTA_INSTALL", 9)
	if err != nil {
		t.Fatalf("active resolve: %v", err)
	}
	if stA.Status != StatusActive || stA.CurrentEpoch != 7 || stA.RequestedEpoch != 9 {
		t.Fatalf("active capability -> %+v, want ACTIVE epoch 7 req 9", stA)
	}

	// 4. Nil DB fails closed (StatusUnavailable via wrapped error).
	nilAdapter := &SQLCapabilityAdapter{DB: nil}
	if _, err := nilAdapter.Resolve(ctx, "x", "ota", "OTA_INSTALL", 0); err == nil {
		t.Fatalf("nil-DB adapter must fail closed (return error)")
	}
}

func TestSQLCapabilityAdapterRoundTrip(t *testing.T) {
	// Prove the production CapabilityPort read reflects the twin-table head that a
	// CAS-style transition would set: establish a head, verify Resolve surfaces it.
	db, err := sql.Open("mysql", capAdapterDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}
	ctx := context.Background()
	adapter := &SQLCapabilityAdapter{DB: db}
	seedCapHead(t, db, "vehicle-rt-1", "v2x", "V2X_ALLOCATE", 12, "RESTRICTED", "rec-rt-1")
	st, err := adapter.Resolve(ctx, "vehicle-rt-1", "v2x", "V2X_ALLOCATE", 12)
	if err != nil {
		t.Fatalf("roundtrip resolve: %v", err)
	}
	if st.Status != StatusRestricted || st.CurrentEpoch != 12 {
		t.Fatalf("roundtrip -> %+v, want RESTRICTED epoch 12", st)
	}
}
