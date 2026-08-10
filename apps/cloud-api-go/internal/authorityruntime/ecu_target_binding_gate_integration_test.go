//go:build integration

// RM2-07C Multi-ECU Target Binding gate — real-DB negative matrix (Boundary
// B2, RM2_07_OTA_GOVERNANCE_SPLIT.md). Verifies against the live
// aegisdrive_rm2_test database (full chain up1..up88):
//
//   - coherent vehicle->gateway->ecu (ecu-adas) + matching hardware + matching
//     from_version -> BIND ALLOW (server-computed compatibility digest);
//
//   - unknown ECU in the vehicle inventory -> DENY TARGET_ECU_UNKNOWN;
//
//   - mismatched hardware profile -> DENY HARDWARE_MISMATCH;
//
//   - from_version != ECU current_version -> DENY VERSION_MISMATCH;
//
//   - vehicle not bound to a gateway / no gateway -> DENY BINDING_INVALID;
//
//   - repeat binding (same release+vehicle+ECU) -> DENY REPLAY_DETECTED;
//
//   - SIMULATED_ECU_PROVIDER executes a BOUND target -> EXECUTED; a second
//     execution (already EXECUTED) -> DENY TARGET_ECU_UNKNOWN (not live).
//
//     $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//     go test -tags=integration -run TestECUTargetBindingRealDB ./internal/authorityruntime/
package authorityruntime

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func ecuGateDSN() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func TestECUTargetBindingRealDB(t *testing.T) {
	db, err := sql.Open("mysql", ecuGateDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	ctx := context.Background()
	gate := &ECUTargetBindingGate{DB: db}

	fix := seededECUFixture(t, db)
	hw := fix.hardware
	digest := fix.digest

	// case1: coherent vehicle->gateway->ecu + hardware match + from_version match
	// -> ALLOW, server-computed compatibility digest.
	res, err := gate.BindTargetECU(ctx, ECUTargetParams{
		TargetID: fix.mkTarget("TGC-1"), ReleaseID: fix.releaseID, ReleaseDigest: digest,
		SupplierID: fix.supplierID, TargetVehicle: fix.vehicle, TargetECU: "ecu-adas",
		HardwareProfile: hw, FromVersion: "1.0.0", ToVersion: "1.1.0",
	})
	if err != nil {
		t.Fatalf("case1: unexpected error: %v", err)
	}
	if !res.Allowed {
		t.Fatalf("case1: coherent binding must ALLOW, got %+v", res)
	}
	if len(res.CompatibilityDigest) != 64 {
		t.Fatalf("case1: compatibility digest must be sha256 hex (64), got %q", res.CompatibilityDigest)
	}
	// Persisted digest must equal the server-computed value (client not trusted).
	var storedCompat string
	if err := db.QueryRowContext(ctx, `SELECT compatibility_digest FROM ota_target_ecus WHERE target_id = ?`, fix.mkTarget("TGC-1")).
		Scan(&storedCompat); err != nil {
		t.Fatalf("read stored compatibility_digest: %v", err)
	}
	if storedCompat != res.CompatibilityDigest {
		t.Fatalf("stored compatibility_digest mismatch: stored=%s computed=%s", storedCompat, res.CompatibilityDigest)
	}

	// case2: unknown ECU in the vehicle -> DENY TARGET_ECU_UNKNOWN.
	res, err = gate.BindTargetECU(ctx, ECUTargetParams{
		TargetID: fix.mkTarget("TGC-2"), ReleaseID: fix.releaseID, ReleaseDigest: digest,
		SupplierID: fix.supplierID, TargetVehicle: fix.vehicle, TargetECU: "ecu-radio", // not in inventory
		HardwareProfile: hw, FromVersion: "1.0.0", ToVersion: "1.1.0",
	})
	if err != nil {
		t.Fatalf("case2: unexpected error: %v", err)
	}
	if res.Allowed || res.Reason != ECUReasonTargetUnknown {
		t.Fatalf("case2: unknown ECU must DENY TARGET_ECU_UNKNOWN, got %+v", res)
	}

	// case3: hardware mismatch -> DENY HARDWARE_MISMATCH.
	res, err = gate.BindTargetECU(ctx, ECUTargetParams{
		TargetID: fix.mkTarget("TGC-3"), ReleaseID: fix.releaseID, ReleaseDigest: digest,
		SupplierID: fix.supplierID, TargetVehicle: fix.vehicle, TargetECU: "ecu-body",
		HardwareProfile: "wronghw", FromVersion: "1.0.0", ToVersion: "1.1.0",
	})
	if err != nil {
		t.Fatalf("case3: unexpected error: %v", err)
	}
	if res.Allowed || res.Reason != ECUReasonHardwareMismatch {
		t.Fatalf("case3: hardware mismatch must DENY HARDWARE_MISMATCH, got %+v", res)
	}

	// case4: from_version != ECU current_version -> DENY VERSION_MISMATCH.
	res, err = gate.BindTargetECU(ctx, ECUTargetParams{
		TargetID: fix.mkTarget("TGC-4"), ReleaseID: fix.releaseID, ReleaseDigest: digest,
		SupplierID: fix.supplierID, TargetVehicle: fix.vehicle, TargetECU: "ecu-body",
		HardwareProfile: hw, FromVersion: "1.5.0", ToVersion: "1.1.0",
	})
	if err != nil {
		t.Fatalf("case4: unexpected error: %v", err)
	}
	if res.Allowed || res.Reason != ECUReasonVersionMismatch {
		t.Fatalf("case4: from_version mismatch must DENY VERSION_MISMATCH, got %+v", res)
	}

	// case5: no-op upgrade (to == from) -> DENY VERSION_MISMATCH.
	res, err = gate.BindTargetECU(ctx, ECUTargetParams{
		TargetID: fix.mkTarget("TGC-5"), ReleaseID: fix.releaseID, ReleaseDigest: digest,
		SupplierID: fix.supplierID, TargetVehicle: fix.vehicle, TargetECU: "ecu-ivi",
		HardwareProfile: hw, FromVersion: "1.0.0", ToVersion: "1.0.0",
	})
	if err != nil {
		t.Fatalf("case5: unexpected error: %v", err)
	}
	if res.Allowed || res.Reason != ECUReasonVersionMismatch {
		t.Fatalf("case5: no-op upgrade must DENY VERSION_MISMATCH, got %+v", res)
	}

	// case6: vehicle with no gateway -> DENY BINDING_INVALID.
	res, err = gate.BindTargetECU(ctx, ECUTargetParams{
		TargetID: fix.mkTarget("TGC-6"), ReleaseID: fix.releaseID, ReleaseDigest: digest,
		SupplierID: fix.supplierID, TargetVehicle: fix.vehicleNoGateway, TargetECU: "ecu-adas",
		HardwareProfile: hw, FromVersion: "1.0.0", ToVersion: "1.1.0",
	})
	if err != nil {
		t.Fatalf("case6: unexpected error: %v", err)
	}
	if res.Allowed || res.Reason != ECUReasonBindingInvalid {
		t.Fatalf("case6: vehicle with no gateway must DENY BINDING_INVALID, got %+v", res)
	}

	// case7: replay (already bound in case1) -> DENY REPLAY_DETECTED.
	res, err = gate.BindTargetECU(ctx, ECUTargetParams{
		TargetID: fix.mkTarget("TGC-7"), ReleaseID: fix.releaseID, ReleaseDigest: digest,
		SupplierID: fix.supplierID, TargetVehicle: fix.vehicle, TargetECU: "ecu-adas",
		HardwareProfile: hw, FromVersion: "1.0.0", ToVersion: "1.1.0",
	})
	if err != nil {
		t.Fatalf("case7: unexpected error: %v", err)
	}
	if res.Allowed || res.Reason != ECUReasonReplayDetected {
		t.Fatalf("case7: repeat binding must DENY REPLAY_DETECTED, got %+v", res)
	}

	// case8: SIMULATED_ECU_PROVIDER executes the BOUND target -> EXECUTED.
	prov := &SimulatedECUProvider{DB: db}
	execRes, err := prov.ExecuteInstall(ctx, ECUExecutionParams{
		TargetID: fix.mkTarget("TGC-1"), TempResultID: "R-1", ReleaseID: fix.releaseID, ReleaseDigest: digest,
		TargetVehicle: fix.vehicle, TargetECU: "ecu-adas",
	})
	if err != nil {
		t.Fatalf("case8: simulated execute: %v", err)
	}
	if !execRes.Executed || execRes.Status != "SIMULATED_EXECUTED" {
		t.Fatalf("case8: expected SIMULATED_EXECUTED, got %+v", execRes)
	}
	var boundStatus string
	if err := db.QueryRowContext(ctx, `SELECT status FROM ota_target_ecus WHERE target_id = ?`, fix.mkTarget("TGC-1")).
		Scan(&boundStatus); err != nil {
		t.Fatalf("read binding status: %v", err)
	}
	if boundStatus != "EXECUTED" {
		t.Fatalf("case8: binding must be EXECUTED after provider, got %q", boundStatus)
	}

	// case9: provider on an already-EXECUTED (not live) target -> DENY.
	if _, err := prov.ExecuteInstall(ctx, ECUExecutionParams{
		TargetID: fix.mkTarget("TGC-1"), TempResultID: "R-2", ReleaseID: fix.releaseID, ReleaseDigest: digest,
		TargetVehicle: fix.vehicle, TargetECU: "ecu-adas",
	}); err == nil {
		t.Fatalf("case9: executing an already-EXECUTED target must DENY")
	} else if deny, ok := err.(*ErrECUTargetDenied); !ok || deny.Reason != ECUReasonTargetUnknown {
		t.Fatalf("case9: expected TARGET_ECU_UNKNOWN deny, got %v", err)
	}

	// case10: provider cross-vehicle execution -> DENY BINDING_INVALID.
	if _, err := prov.ExecuteInstall(ctx, ECUExecutionParams{
		TargetID: fix.mkTarget("TGC-1"), TempResultID: "R-3", ReleaseID: fix.releaseID, ReleaseDigest: digest,
		TargetVehicle: "OTHER-VEHICLE", TargetECU: "ecu-adas",
	}); err == nil {
		t.Fatalf("case10: cross-vehicle simulated execution must DENY")
	} else if deny, ok := err.(*ErrECUTargetDenied); !ok || deny.Reason != ECUReasonBindingInvalid {
		t.Fatalf("case10: expected BINDING_INVALID deny, got %v", err)
	}

	// case11: provider unknown target -> DENY TARGET_ECU_UNKNOWN.
	if _, err := prov.ExecuteInstall(ctx, ECUExecutionParams{
		TargetID: "DOES-NOT-EXIST", TempResultID: "R-4", ReleaseID: fix.releaseID, ReleaseDigest: digest,
		TargetVehicle: fix.vehicle, TargetECU: "ecu-adas",
	}); err == nil {
		t.Fatalf("case11: unknown target must DENY")
	} else if deny, ok := err.(*ErrECUTargetDenied); !ok || deny.Reason != ECUReasonTargetUnknown {
		t.Fatalf("case11: expected TARGET_ECU_UNKNOWN deny, got %v", err)
	}
}

type ecuFixture struct {
	vehicle          string
	vehicleNoGateway string
	gateway          string
	supplierID       string
	releaseID        string
	digest           string
	hardware         string
	suffix           string
}

// mkTarget returns a run-unique target id so repeated gate runs do not trip the
// DB replay guard (the binding UNIQUE key is per release+vehicle+ecu; target_id
// must also be unique across runs to allow fresh ALLOW assertions).
func (f ecuFixture) mkTarget(s string) string {
	return s + "-" + f.suffix
}

// seededECUFixture seeds a vehicle (bound to a gateway), a coherent
// vehicle->gateway->ecu inventory (ecu-adas/body/ivi, hardware hw, current 1.0.0),
// and a vehicle WITHOUT a gateway (case6).
func seededECUFixture(t *testing.T, db *sql.DB) ecuFixture {
	t.Helper()
	suffix := time.Now().UTC().Format("150405000")
	f := ecuFixture{
		vehicle:          "VEH-" + suffix,
		vehicleNoGateway: "VEH-NOGW-" + suffix,
		gateway:          "GW-" + suffix,
		supplierID:       "SUP-" + suffix,
		releaseID:        "REL-" + suffix,
		digest:           "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		hardware:         "hw-" + suffix,
		suffix:           suffix,
	}
	if _, err := db.Exec(
		`INSERT INTO vehicles (vehicle_id, vin, model, status, gateway_id) VALUES (?, ?, ?, 'ACTIVE', ?)
		 ON DUPLICATE KEY UPDATE gateway_id = VALUES(gateway_id)`,
		f.vehicle, "VIN-"+suffix, "model-x", f.gateway); err != nil {
		t.Fatalf("seed vehicle: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO vehicles (vehicle_id, vin, model, status, gateway_id) VALUES (?, ?, ?, 'ACTIVE', NULL)
		 ON DUPLICATE KEY UPDATE gateway_id = NULL`,
		f.vehicleNoGateway, "VIN-NGW-"+suffix, "model-x"); err != nil {
		t.Fatalf("seed vehicle-no-gateway: %v", err)
	}
	for _, ecu := range []struct{ id, role string }{{"ecu-adas", "ecu-adas"}, {"ecu-body", "ecu-body"}, {"ecu-ivi", "ecu-ivi"}} {
		if _, err := db.Exec(
			`INSERT INTO ota_vehicle_ecus (vehicle_id, gateway_id, ecu_id, ecu_role, hardware_profile_sha256, current_version, status)
			 VALUES (?, ?, ?, ?, ?, ?, 'ACTIVE')
			 ON DUPLICATE KEY UPDATE hardware_profile_sha256 = VALUES(hardware_profile_sha256), current_version = VALUES(current_version)`,
			f.vehicle, f.gateway, ecu.id, ecu.role, f.hardware, "1.0.0"); err != nil {
			t.Fatalf("seed ecu %s: %v", ecu.id, err)
		}
	}
	return f
}
