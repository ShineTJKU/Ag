//go:build integration

// acceptgate_integration_test.go — P0-5 OTA §20.2 Gateway-Accept recheck, real-DB.
//
// Drives the production OTA worker gateway-accept call-point (Worker.CheckGatewayAccept
// -> RecheckOnAccept / packages/otaupgrade.VerifyAcceptPreconditions) against the
// isolated test MySQL, proving the §20.2 O13 gate is wired to authoritative state:
//
//	Authorize -> Grant issued -> Gateway ACCEPT -> RecheckOnAccept -> truly allow execution
//
// Scenarios:
//  1. ACTIVE grant + active gateway + binding      -> ACCEPT ALLOW
//  2. Grant REVOKED in DB after issuance            -> ACCEPT DENY  (P0-5 core: grant->revoke->DENY)
//  3. Gateway revoked after issuance                -> ACCEPT DENY
//  4. Vehicle-gateway binding removed               -> ACCEPT DENY
//  5. Worker without an accept authority bound      -> ACCEPT DENY (fail-closed)
//
// Real-DB authoritative re-read comes from the canonical ota_access_grants /
// gateways / vehicle_gateway_bindings tables.
//
// REQUIRES: real MySQL via $AEGIS_TEST_MYSQL_DSN (default RM2 isolated test DB).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestGatewayAcceptRecheck ^$env:DSN ./internal/ota/ -v
package ota

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"aegisdrive/cloud-workers-go/internal/config"
)

// bootstrapAcceptGateSchema recreates the canonical OTA authorization tables the
// §20.2 reader SELECTs from (matching up8/up9/up41 DDL in apps/cloud-api-go).
func bootstrapAcceptGateSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS ota_access_grants (
			grant_id VARCHAR(128) NOT NULL PRIMARY KEY,
			release_id VARCHAR(128) NOT NULL,
			campaign_id VARCHAR(128) NOT NULL DEFAULT '',
			vehicle_id VARCHAR(128) NOT NULL,
			gateway_id VARCHAR(128) NOT NULL DEFAULT '',
			scope VARCHAR(32) NOT NULL,
			status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			expires_at DATETIME NULL,
			revoked_at DATETIME NULL,
			revoked_reason VARCHAR(255) NULL,
			used_at DATETIME NULL,
			idempotency_key VARCHAR(255) NOT NULL DEFAULT '',
			audit_event_id VARCHAR(128) NULL,
			UNIQUE KEY uq_oag_scope_acceptgate (campaign_id, release_id, vehicle_id, gateway_id, scope),
			KEY idx_oag_acceptgate (grant_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS gateways (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			gateway_id VARCHAR(128) UNIQUE NOT NULL,
			runtime_instance_id VARCHAR(128),
			status VARCHAR(32) DEFAULT 'ACTIVE',
			enrolled_at DATETIME,
			last_heartbeat_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS vehicle_gateway_bindings (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			vehicle_id VARCHAR(128),
			gateway_id VARCHAR(128),
			bound_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE KEY uq_vgb_acceptgate (vehicle_id, gateway_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("bootstrap accept-gate schema: %v\nstmt:\n%s", err, s)
		}
	}
}

func insertActiveGrant(t *testing.T, db *sql.DB, grant, release, vehicle, gateway string, validUntil int64) {
	t.Helper()
	expires := "NULL"
	if validUntil > 0 {
		expires = fmt.Sprintf("FROM_UNIXTIME(%d)", validUntil)
	}
	q := fmt.Sprintf(`REPLACE INTO ota_access_grants
		(grant_id, release_id, campaign_id, vehicle_id, gateway_id, scope, status, expires_at, revoked_at)
		VALUES ('%s','%s','camp-1','%s','%s','KEY_DECRYPT','ACTIVE',%s,NULL)`,
		grant, release, vehicle, gateway, expires)
	if _, err := db.Exec(q); err != nil {
		t.Fatalf("insert active grant %s: %v", grant, err)
	}
}

func revokeGrant(t *testing.T, db *sql.DB, grant string) {
	t.Helper()
	if _, err := db.Exec(`UPDATE ota_access_grants
		SET status='REVOKED', revoked_at=NOW() WHERE grant_id = ?`, grant); err != nil {
		t.Fatalf("revoke grant %s: %v", grant, err)
	}
}

func insertGateway(t *testing.T, db *sql.DB, gateway, status string) {
	t.Helper()
	// gateways.gateway_id is UNIQUE; use INSERT .. ON DUPLICATE so re-runs are safe.
	if _, err := db.Exec(`INSERT INTO gateways (gateway_id, status) VALUES (?, ?)
		ON DUPLICATE KEY UPDATE status = VALUES(status)`, gateway, status); err != nil {
		t.Fatalf("insert gateway %s: %v", gateway, err)
	}
}

func insertBinding(t *testing.T, db *sql.DB, vehicle, gateway string) {
	t.Helper()
	if _, err := db.Exec(`INSERT IGNORE INTO vehicle_gateway_bindings (vehicle_id, gateway_id)
		VALUES (?, ?)`, vehicle, gateway); err != nil {
		t.Fatalf("insert binding %s/%s: %v", vehicle, gateway, err)
	}
}

func deleteBinding(t *testing.T, db *sql.DB, vehicle, gateway string) {
	t.Helper()
	if _, err := db.Exec(`DELETE FROM vehicle_gateway_bindings WHERE vehicle_id = ? AND gateway_id = ?`, vehicle, gateway); err != nil {
		t.Fatalf("delete binding %s/%s: %v", vehicle, gateway, err)
	}
}

// TestGatewayAcceptRecheck_P0_5 proves the §20.2 O13 gate on the production
// worker accept call-point re-reads authoritative DB state (grant / gateway /
// binding) and DENIES an accept when the state changed after grant-issuance.
func TestGatewayAcceptRecheck_P0_5(t *testing.T) {
	db := openE2EDB(t)
	bootstrapAcceptGateSchema(t, db)
	ctx := context.Background()

	const (
		release = "rel-p05"
		vehicle = "veh-p05"
		gateway = "gw-p05"
	)

	// seed a healthy environment
	insertGateway(t, db, gateway, "ACTIVE")
	insertBinding(t, db, vehicle, gateway)

	// (1) ACTIVE grant -> ACCEPT ALLOW
	insertActiveGrant(t, db, "grant-ok", release, vehicle, gateway, 0)
	w := NewWorker(config.Config{}, nil, &memoryStore{}, nil)
	w = w.WithAcceptAuthority(NewAcceptAuthorityReader(db))
	dec, err := w.CheckGatewayAccept(ctx, GatewayAcceptRequest{
		GrantID: "grant-ok", ReleaseID: release, VehicleID: vehicle, GatewayID: gateway,
	})
	if err != nil {
		t.Fatalf("CheckGatewayAccept(active) unexpected err: %v", err)
	}
	if !dec.Allow {
		t.Fatalf("expected ALLOW for active grant, got DENY: %s", dec.Reason)
	}

	// (2) P0-5 core: grant REVOKED after issuance -> ACCEPT DENY
	revokeGrant(t, db, "grant-ok")
	dec, err = w.CheckGatewayAccept(ctx, GatewayAcceptRequest{
		GrantID: "grant-ok", ReleaseID: release, VehicleID: vehicle, GatewayID: gateway,
	})
	if err != nil {
		t.Fatalf("CheckGatewayAccept(revoked) unexpected err: %v", err)
	}
	if dec.Allow {
		t.Fatalf("expected DENY after grant revoked (P0-5 grant->revoke->DENY), got ALLOW")
	}
	if !strings.Contains(dec.Reason, "final state is REVOKED") && !strings.Contains(dec.Reason, "not ISSUED") {
		t.Fatalf("denial should name the revoked final state, got: %s", dec.Reason)
	}

	// (3) grant still active but gateway REVOKED -> ACCEPT DENY
	insertActiveGrant(t, db, "grant-gwrev", release, vehicle, gateway, 0)
	insertGateway(t, db, gateway, "REVOKED")
	dec, err = w.CheckGatewayAccept(ctx, GatewayAcceptRequest{
		GrantID: "grant-gwrev", ReleaseID: release, VehicleID: vehicle, GatewayID: gateway,
	})
	if err != nil {
		t.Fatalf("CheckGatewayAccept(gw-revoked) unexpected err: %v", err)
	}
	if dec.Allow {
		t.Fatalf("expected DENY after gateway revoked, got ALLOW")
	}

	// restore gateway for the rest
	insertGateway(t, db, gateway, "ACTIVE")

	// (4) binding removed while grant active -> ACCEPT DENY
	insertActiveGrant(t, db, "grant-nobind", release, vehicle, gateway, 0)
	deleteBinding(t, db, vehicle, gateway)
	dec, err = w.CheckGatewayAccept(ctx, GatewayAcceptRequest{
		GrantID: "grant-nobind", ReleaseID: release, VehicleID: vehicle, GatewayID: gateway,
	})
	if err != nil {
		t.Fatalf("CheckGatewayAccept(no-binding) unexpected err: %v", err)
	}
	if dec.Allow {
		t.Fatalf("expected DENY after binding removed, got ALLOW")
	}

	// (5) worker with NO accept authority bound -> fail-closed DENY
	insertBinding(t, db, vehicle, gateway)
	w0 := NewWorker(config.Config{}, nil, &memoryStore{}, nil) // no WithAcceptAuthority
	dec, err = w0.CheckGatewayAccept(ctx, GatewayAcceptRequest{
		GrantID: "grant-ok", ReleaseID: release, VehicleID: vehicle, GatewayID: gateway,
	})
	if err != nil {
		t.Fatalf("CheckGatewayAccept(no-auth) unexpected err: %v", err)
	}
	if dec.Allow {
		t.Fatalf("expected fail-closed DENY when no accept authority bound, got ALLOW")
	}
}
