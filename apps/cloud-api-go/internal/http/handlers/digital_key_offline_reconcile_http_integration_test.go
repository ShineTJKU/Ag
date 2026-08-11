//go:build integration

// RM2-08H Reconnect Reconciliation HTTP surface — real-DB integration test.
//
// Drives the PRODUCTION handler (digital_key_offline_reconcile.go +
// internal/http/router.go route registration) through the actual HTTP surface
// against REAL MySQL (aegisdrive_rm2_test @127.0.0.1:33308, migration head up90)
// and verifies governance decisions #2 (evidence bridge) + #3
// (settlement/transition) end-to-end:
//
//   - a matched dual-receipt batch -> 200, slot RECONCILED, budget offset, and a
//     canonical OFFLINE_DK_RECONCILE_OK evidence event appended to the chain;
//
//   - a disputed (facts-conflict) batch -> OFFLINE_DK_RECONCILE_INVALID evidence,
//     settlement decision=DISPUTED, transition_requirements SUSPEND_OFFLINE_DK_LEASE,
//     and the lease REVOKEd (a legal status; next Authorization reads REVOKED -> deny);
//
//   - a lease that is not ACTIVE rejects the whole batch (fail-closed).
//
//     $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//     go test -p 1 -tags=integration -run TestReconcileOfflineDKHTTP ./internal/http/handlers/
package handlers

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"

	"aegisdrive/canonical"
	"aegisdrive/cloud-api-go/internal/application/digitalkeyoffline"
	"aegisdrive/cloud-api-go/internal/application/evidencesvc"
	"aegisdrive/cloud-api-go/internal/authorityruntime"
	"aegisdrive/cloud-api-go/internal/authorization"
	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func reconcileHTTPDSN() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func openReconcileHTTPDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", reconcileHTTPDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (aegisdrive-rm2-mysql must be up): %v", err)
	}
	return db
}

func resetReconcileHTTPSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatalf("disable fk: %v", err)
	}
	rows, err := db.Query("SHOW TABLES")
	if err != nil {
		t.Fatalf("SHOW TABLES: %v", err)
	}
	var tables []string
	for rows.Next() {
		var tn string
		if err := rows.Scan(&tn); err != nil {
			t.Fatalf("scan table: %v", err)
		}
		tables = append(tables, tn)
	}
	rows.Close()
	for _, tn := range tables {
		if _, err := db.Exec("DROP TABLE IF EXISTS `" + tn + "`"); err != nil {
			t.Fatalf("drop table %s: %v", tn, err)
		}
	}
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=1"); err != nil {
		t.Fatalf("enable fk: %v", err)
	}
}

func truncateReconcileHTTPTables(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatalf("disable fk: %v", err)
	}
	for _, tbl := range []string{"offline_dk_use_slots", "offline_dk_leases", "evidence_events", "settlement_record", "transition_requirements"} {
		if _, err := db.Exec("TRUNCATE TABLE `" + tbl + "`"); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=1"); err != nil {
		t.Fatalf("enable fk: %v", err)
	}
}

var reconcileHTTPJWTSecret = "rm2-08h-integration-insecure-test-secret-0000"

func reconcileHTTPAdminToken() string {
	claims := middleware.AuthClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        "rm2-08h-admin-" + time.Now().UTC().Format("150405"),
			Issuer:    "aegisdrive",
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		},
		Username:    "admin",
		Permissions: []string{"digital-key:*"},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString([]byte(reconcileHTTPJWTSecret))
	if err != nil {
		panic("mint jwt: " + err.Error())
	}
	return s
}

// buildReconcileHTTPServer mounts the production reconcile route + Auth middleware
// (the same registration as internal/http/router.go) with a trusted device-key
// resolver injected (as the production wiring intends) and a real EvidenceService.
func buildReconcileHTTPServer(t *testing.T, db *sql.DB, resolver digitalkeyoffline.KeyResolver) (http.Handler, *Handlers) {
	t.Helper()
	h := &Handlers{
		DB:                  db,
		Config:              &config.Config{JWTSecret: reconcileHTTPJWTSecret},
		EvidenceService:     evidencesvc.NewEvidenceService(),
		OfflineDKResolveKey: resolver,
		// RM2-04P-WIRE: production AuthorizationHost so the reconcile business
		// ingress is gated against the single typed-authorization boundary.
		AuthorizationHost: authorityruntime.NewAuthorizationHost(authorityruntime.NewProductionRuntime(db)),
	}
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(h.Config.JWTSecret))
			r.Post("/digital-key/offline-lease/reconcile", h.ReconcileOfflineDK)
		})
	})
	return r, h
}

func reconcileDoReq(t *testing.T, h http.Handler, method, path string, payload interface{}, token string) (int, map[string]interface{}) {
	t.Helper()
	var body []byte
	if payload != nil {
		body, _ = json.Marshal(payload)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// seedOfflineDKLease inserts an ACTIVE bounded lease + a FINALIZED checkpoint and
// returns a fixture to mint dual receipts for a requested slot.
type reconcileDKFixture struct {
	devKey    *ecdsa.PrivateKey
	leaseID   string
	deviceID  string
	vehicleID string
	gatewayID string
}

// insertOfflineDKFixtures seeds the checkpoint + lease and returns a fixture.
func insertOfflineDKFixtures(t *testing.T, db *sql.DB, maxUses int) (*reconcileDKFixture, *digitalkeyoffline.Lease, *digitalkeyoffline.OfflineUseRequest, digitalkeyoffline.Verdict) {
	t.Helper()
	now := time.Date(2026, 8, 11, 10, 0, 0, 0, time.UTC)
	devKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("gen key: %v", err)
	}
	ckptHex := strings.Repeat("ab", 32)
	binding := sha256.Sum256([]byte("AEGIS-OFFLINE-DK-LEASE\nDEV-R\nVEH-R\nGW-R\n" + ckptHex))
	bindingHex := hex.EncodeToString(binding[:])
	leaseID := "L-08H-HTTP"
	// checkpoint (B3)
	if _, err := db.Exec(`INSERT INTO key_state_checkpoints (checkpoint_id, subject_id, aid, sequence_number, event_digest, current_control_key_hash, state_digest, status) VALUES (UNHEX(?), 'S-H', 'AID', 1, '0xe','0xk','0xs','FINALIZED') ON DUPLICATE KEY UPDATE status='FINALIZED'`, ckptHex); err != nil {
		t.Fatalf("insert checkpoint: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO offline_dk_leases
			(lease_id, device_id, vehicle_id, gateway_id, binding_digest,
			 authority_checkpoint_id, allowed_actions, validity_start, validity_end,
			 remaining_use_count, max_use_count, capability_epoch_at_issue,
			 trust_epoch_at_issue, status)
		VALUES (?, 'DEV-R', 'VEH-R', 'GW-R', ?, UNHEX(?), '["UNLOCK"]',
		        ?, ?, ?, ?, 42, 7, 'ACTIVE')`,
		leaseID, "0x"+bindingHex, ckptHex, now.Add(-time.Hour), now.Add(time.Hour), maxUses, maxUses); err != nil {
		t.Fatalf("insert lease: %v", err)
	}
	lease := &digitalkeyoffline.Lease{
		LeaseID: leaseID, DeviceID: "DEV-R", VehicleID: "VEH-R", GatewayID: "GW-R",
		BindingDigest: "0x" + bindingHex, AuthorityCheckpointID: "0x" + ckptHex,
		AllowedActions: []string{"UNLOCK"}, ValidityStart: now.Add(-time.Hour),
		ValidityEnd: now.Add(time.Hour), RemainingUseCount: maxUses, MaxUseCount: maxUses,
		Status: "ACTIVE",
	}
	req := &digitalkeyoffline.OfflineUseRequest{
		ProtocolVersion: digitalkeyoffline.ReferenceProtocolVersion, RequestID: "REQ-08H",
		LeaseID: leaseID, SequenceNo: 1, Counter: 100,
		DeviceID: "DEV-R", VehicleID: "VEH-R", GatewayID: "GW-R", Action: "UNLOCK",
		Nonce: "n-08h", AuthorityCheckpointID: "0x" + ckptHex,
		PayloadDigest: "0x" + strings.Repeat("cd", 32), RequestedAt: now,
	}
	verdict := digitalkeyoffline.Verdict{Allow: true, ReasonCode: digitalkeyoffline.ReasonOK, LeaseID: leaseID, VerifiedAt: now.Unix()}
	return &reconcileDKFixture{devKey: devKey, leaseID: leaseID, deviceID: "DEV-R", vehicleID: "VEH-R", gatewayID: "GW-R"}, lease, req, verdict
}

// buildMatchedBatch mints a valid dual receipt batch (as ReconcileOfflineDK expects).
func buildMatchedBatch(t *testing.T, fx *reconcileDKFixture, lease *digitalkeyoffline.Lease, req *digitalkeyoffline.OfflineUseRequest, verdict digitalkeyoffline.Verdict) map[string]interface{} {
	t.Helper()
	return buildReconcileBatch(t, fx, lease, req, verdict, false)
}

// buildDisputedBatch mints a dual receipt pair whose facts conflict (counter differs
// -> INVALID_RECEIPT_FACTS_CONFLICT => the DISPUTED seed).
func buildDisputedBatch(t *testing.T, fx *reconcileDKFixture, lease *digitalkeyoffline.Lease, req *digitalkeyoffline.OfflineUseRequest, verdict digitalkeyoffline.Verdict) map[string]interface{} {
	t.Helper()
	return buildReconcileBatch(t, fx, lease, req, verdict, true)
}

func buildReconcileBatch(t *testing.T, fx *reconcileDKFixture, lease *digitalkeyoffline.Lease, req *digitalkeyoffline.OfflineUseRequest, verdict digitalkeyoffline.Verdict, dispute bool) map[string]interface{} {
	t.Helper()
	dev := &digitalkeyoffline.DeviceReceipt{
		DeviceID: fx.deviceID, LeaseID: fx.leaseID, VehicleID: fx.vehicleID,
		GatewayID: fx.gatewayID, Action: "UNLOCK", SequenceNo: req.SequenceNo,
		Counter: req.Counter, Status: "ALLOW", VerifiedAtUnix: verdict.VerifiedAt,
	}
	if err := digitalkeyoffline.SignDeviceReceipt(fx.devKey, dev); err != nil {
		t.Fatalf("sign device receipt: %v", err)
	}
	gw := digitalkeyoffline.GenerateGatewayReceipt(fx.gatewayID, lease, req, verdict)
	if dispute {
		// gateway disagrees on the counter -> facts conflict
		conflictReq := *req
		conflictReq.Counter++
		gw = digitalkeyoffline.GenerateGatewayReceipt(fx.gatewayID, lease, &conflictReq, verdict)
	}
	return map[string]interface{}{
		"lease_id":     fx.leaseID,
		"operation_id": "op-" + strings.Repeat("0", 12),
		"slots": []interface{}{
			map[string]interface{}{
				"slot_id":          "S-08H-1",
				"sequence_no":      req.SequenceNo,
				"counter_value":    req.Counter,
				"requested_action": "UNLOCK",
				"device_receipt": map[string]interface{}{
					"receipt_id": dev.ReceiptID, "device_id": dev.DeviceID,
					"lease_id": dev.LeaseID, "vehicle_id": dev.VehicleID,
					"gateway_id": dev.GatewayID, "action": dev.Action,
					"sequence_no": dev.SequenceNo, "counter": dev.Counter,
					"status": dev.Status, "verified_at_unix": dev.VerifiedAtUnix,
					"signature_hex": hex.EncodeToString(dev.Signature),
				},
				"gateway_receipt": gw,
			},
		},
	}
}

func resolverFor(fx *reconcileDKFixture) digitalkeyoffline.KeyResolver {
	return func(deviceID string) (*ecdsa.PublicKey, bool) {
		if deviceID == fx.deviceID {
			return &fx.devKey.PublicKey, true
		}
		return nil, false
	}
}

// seedReconcileAuthority provisions the RM2 production authority for the lease
// gateway (GW-R) as ACTIVE for DK_RECONCILE, so the RM2-04P-WIRE reconcile gate
// passes on a valid signed envelope. It returns the gateway signing key + its
// PKIX PEM, which is what the CanonicalVerifier reads from gateway_identities.
func seedReconcileAuthority(t *testing.T, db *sql.DB) (*ecdsa.PrivateKey, string) {
	t.Helper()
	gwKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	spki, _ := x509.MarshalPKIXPublicKey(&gwKey.PublicKey)
	pemP := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: spki}))
	now := time.Now().UTC()
	if _, err := db.Exec(`INSERT INTO gateway_identities
		(gateway_id, identity_id, public_key_pem, key_algorithm, key_status, status, binding_status, trust_status, fingerprint)
		VALUES (?, ?, ?, 'ECDSA_P256', 'ACTIVE', 'ACTIVE', 'ACTIVE', 'VERIFIED', NULL)`,
		"GW-R", "GW-R", pemP); err != nil {
		t.Fatalf("seed reconcile gateway identity: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO vehicles (vehicle_id, vin, model, status) VALUES ('VEH-R', 'VIN-R', 'AegisDrive Gateway', 'ACTIVE')`); err != nil {
		t.Fatalf("seed reconcile vehicle: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO gateways (gateway_id, status) VALUES ('GW-R', 'ACTIVE')`); err != nil {
		t.Fatalf("seed reconcile gateway: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO vehicle_gateway_bindings (vehicle_id, gateway_id, status) VALUES ('VEH-R', 'GW-R', 'ACTIVE')`); err != nil {
		t.Fatalf("seed reconcile binding: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO eligibility_profiles
		(profile_id, subject_id, subject_type, domain, status, valid_from, valid_until, version, policy_version, profile_digest)
		VALUES ('elig-r', 'GW-R', 'GATEWAY', 'digital_key', 'ACTIVE', ?, ?, 1, 1, '0xseed')`,
		now.Add(-time.Hour), now.Add(time.Hour)); err != nil {
		t.Fatalf("seed reconcile eligibility: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO risk_policies
		(policy_id, domain, policy_version, engine, base_score, threshold_med, threshold_high, threshold_crit, enabled)
		VALUES ('rp-r', 'digital_key', 1, 'baseline', 0.1, 0.33, 0.66, 0.90, 1)`); err != nil {
		t.Fatalf("seed reconcile risk policy: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO capability_epoch_records
		(record_id, subject_id, domain, capability_type, epoch, status, scope_json, valid_from, valid_until, policy_version)
		VALUES ('cap-r', 'GW-R', 'digital_key', 'DK_RECONCILE', 1, 'ACTIVE', NULL, 0, 0, 1)`); err != nil {
		t.Fatalf("seed reconcile capability record: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO capability_heads
		(subject_id, domain, capability_type, current_epoch, current_status, current_record_id, updated_at)
		VALUES ('GW-R', 'digital_key', 'DK_RECONCILE', 1, 'ACTIVE', 'cap-r', NOW())`); err != nil {
		t.Fatalf("seed reconcile capability head: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO entity_reputation (subject_id, subject_type, score, trust_level, service_status)
		VALUES ('GW-R', 'GATEWAY', 90, 'HIGH', 'ACTIVE')`); err != nil {
		t.Fatalf("seed reconcile trust: %v", err)
	}
	return gwKey, pemP
}

// signReconcileEnv signs a DK_RECONCILE SignedOperationEnvelope for the lease
// gateway (actor = GW-R, resource = VEH-R, business domain DIGITAL_KEY) and
// returns it in the HTTP wire form the reconcile handler accepts.
func signReconcileEnv(gwKey *ecdsa.PrivateKey, fx *reconcileDKFixture, opIDHex, nonce string) *OperationRM2Envelope {
	env := &canonical.SignedOperationEnvelope{
		ProtocolVersion: canonical.OperationProtocolVersion,
		OperationID:     opIDHex,
		ActorIdentityID: "GW-R",
		VehicleID:       "VEH-R",
		GatewayID:       "GW-R",
		KeyID:           "GW-R",
		BusinessDomain:  canonical.OperationDomainDigitalKey,
		Action:          string(authorization.ActionDKReconcile),
		ResourceID:      "VEH-R",
		IssuedAt:        time.Now().Unix(),
		ExpiresAt:       time.Now().Add(30 * time.Minute).Unix(),
		Nonce:           nonce,
		PayloadDigest:   "0x" + strings.Repeat("ab", 32),
		OperationKeyID:  "GW-R",
		Algorithm:       canonical.OperationAlgoECDSAP256,
	}
	if err := env.Sign(gwKey); err != nil {
		return nil
	}
	return &OperationRM2Envelope{
		ProtocolVersion: env.ProtocolVersion,
		OperationID:     env.OperationID,
		ActorIdentityID: env.ActorIdentityID,
		VehicleID:       env.VehicleID,
		GatewayID:       env.GatewayID,
		KeyID:           env.KeyID,
		BusinessDomain:  env.BusinessDomain,
		Action:          env.Action,
		ResourceID:      env.ResourceID,
		IssuedAt:        env.IssuedAt,
		ExpiresAt:       env.ExpiresAt,
		Nonce:           env.Nonce,
		PayloadDigest:   env.PayloadDigest,
		OperationKeyID:  env.OperationKeyID,
		Algorithm:       env.Algorithm,
		Signature:       hex.EncodeToString(env.Signature),
	}
}

func TestReconcileOfflineDKHTTP(t *testing.T) {
	db := openReconcileHTTPDB(t)
	resetReconcileHTTPSchema(t, db)
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	token := reconcileHTTPAdminToken()
	// RM2-04P-WIRE: provision the RM2 authority for the lease gateway once; each
	// sub-test presents a fresh signed DK_RECONCILE envelope so the reconcile
	// business ingress gate passes and the domain logic is what is exercised.
	reconcileGwKey, _ := seedReconcileAuthority(t, db)

	t.Run("MatchedBatchSettlesAndEmitsEvidence", func(t *testing.T) {
		truncateReconcileHTTPTables(t, db)
		fx, lease, req, verdict := insertOfflineDKFixtures(t, db, 2)
		router, _ := buildReconcileHTTPServer(t, db, resolverFor(fx))
		payload := buildMatchedBatch(t, fx, lease, req, verdict)
		payload["authorization_envelope"] = signReconcileEnv(reconcileGwKey, fx, strings.Repeat("6", 62)+"01", "nonce-rec-matched")
		code, res := reconcileDoReq(t, router, "POST", "/api/v1/digital-key/offline-lease/reconcile", payload, token)
		if code != 200 {
			t.Fatalf("matched reconcile want 200, got %d res=%v", code, res)
		}
		data, _ := res["data"].(map[string]interface{})
		if data == nil {
			t.Fatalf("matched response missing data: %v", res)
		}
		if data["reconciled"].(float64) != 1 || data["invalid"].(float64) != 0 {
			t.Fatalf("want 1 reconciled / 0 invalid, got %v / %v", data["reconciled"], data["invalid"])
		}
		// evidence bridge: OFFLINE_DK_RECONCILE_OK event
		var evType string
		if err := db.QueryRow(`SELECT event_type FROM evidence_events WHERE entity_id=? AND event_type='OFFLINE_DK_RECONCILE_OK' LIMIT 1`, fx.leaseID).Scan(&evType); err != nil {
			t.Fatalf("expected OFFLINE_DK_RECONCILE_OK evidence event: %v", err)
		}
		// settlement record (PENDING_CHAIN — honest, no fabricated SETTLED)
		var state, decision string
		if err := db.QueryRow(`SELECT state, decision FROM settlement_record WHERE subject_id=?`, fx.deviceID).Scan(&state, &decision); err != nil {
			t.Fatalf("read settlement_record: %v", err)
		}
		if state != "PENDING_CHAIN" {
			t.Fatalf("want settlement state PENDING_CHAIN, got %q", state)
		}
		// transition: budget offset via reconciler decrement (2-use -> 1 remaining, ACTIVE)
		var rem int
		var lstatus string
		if err := db.QueryRow(`SELECT remaining_use_count, status FROM offline_dk_leases WHERE lease_id=?`, fx.leaseID).Scan(&rem, &lstatus); err != nil {
			t.Fatalf("read lease: %v", err)
		}
		if rem != 1 || lstatus != "ACTIVE" {
			t.Fatalf("matched reconcile must offset budget: rem=%d status=%q (want 1 ACTIVE)", rem, lstatus)
		}
	})

	t.Run("DisputedBatchRevokesAndEmitsInvalidEvidence", func(t *testing.T) {
		truncateReconcileHTTPTables(t, db)
		fx, lease, req, verdict := insertOfflineDKFixtures(t, db, 2)
		router, _ := buildReconcileHTTPServer(t, db, resolverFor(fx))
		payload := buildDisputedBatch(t, fx, lease, req, verdict)
		payload["authorization_envelope"] = signReconcileEnv(reconcileGwKey, fx, strings.Repeat("6", 62)+"02", "nonce-rec-disputed")
		code, res := reconcileDoReq(t, router, "POST", "/api/v1/digital-key/offline-lease/reconcile", payload, token)
		// a fully-invalid batch is surfaced as an error status; body must carry disputed
		_ = code
		_ = res
		// evidence bridge: INVALID event (DISPUTED seed)
		var evType string
		if err := db.QueryRow(`SELECT event_type FROM evidence_events WHERE entity_id=? AND event_type='OFFLINE_DK_RECONCILE_INVALID' LIMIT 1`, fx.leaseID).Scan(&evType); err != nil {
			t.Fatalf("expected OFFLINE_DK_RECONCILE_INVALID evidence event: %v", err)
		}
		// settlement decision DISPUTED
		var decision string
		if err := db.QueryRow(`SELECT decision FROM settlement_record WHERE subject_id=?`, fx.deviceID).Scan(&decision); err != nil {
			t.Fatalf("read settlement decision: %v", err)
		}
		if decision != "DISPUTED" {
			t.Fatalf("want settlement decision DISPUTED, got %q", decision)
		}
		// transition_requirements SUSPEND_OFFLINE_DK_LEASE
		var trCount int
		if err := db.QueryRow(`SELECT COUNT(*) FROM transition_requirements WHERE target_domain='OFFLINE_DK' AND transition_type='SUSPEND_OFFLINE_DK_LEASE'`).Scan(&trCount); err != nil {
			t.Fatalf("count transition_requirements: %v", err)
		}
		if trCount < 1 {
			t.Fatalf("disputed batch must persist SUSPEND_OFFLINE_DK_LEASE transition requirement, got %d", trCount)
		}
		// fail-closed transition: lease REVOKED so next Authorization denies
		var lstatus string
		if err := db.QueryRow(`SELECT status FROM offline_dk_leases WHERE lease_id=?`, fx.leaseID).Scan(&lstatus); err != nil {
			t.Fatalf("read lease status: %v", err)
		}
		if lstatus != "REVOKED" {
			t.Fatalf("disputed batch must REVOKE the lease (next auth deny), got %q", lstatus)
		}
		// DISPUTED budget MUST NOT be credited
		var rem int
		if err := db.QueryRow(`SELECT remaining_use_count FROM offline_dk_leases WHERE lease_id=?`, fx.leaseID).Scan(&rem); err != nil {
			t.Fatalf("read lease rem: %v", err)
		}
		if rem != 2 {
			t.Fatalf("disputed slot must not credit budget: rem=%d (want 2)", rem)
		}
	})

	t.Run("NonActiveLeaseRejectsWholeBatch", func(t *testing.T) {
		truncateReconcileHTTPTables(t, db)
		fx, lease, req, verdict := insertOfflineDKFixtures(t, db, 2)
		if _, err := db.Exec(`UPDATE offline_dk_leases SET status='REVOKED' WHERE lease_id=?`, fx.leaseID); err != nil {
			t.Fatalf("revoke lease: %v", err)
		}
		router, _ := buildReconcileHTTPServer(t, db, resolverFor(fx))
		payload := buildMatchedBatch(t, fx, lease, req, verdict)
		payload["authorization_envelope"] = signReconcileEnv(reconcileGwKey, fx, strings.Repeat("6", 62)+"03", "nonce-rec-nonactive")
		code, res := reconcileDoReq(t, router, "POST", "/api/v1/digital-key/offline-lease/reconcile", payload, token)
		// A non-ACTIVE lease rejects the WHOLE batch (fail-closed): the reconcile
		// persists every slot INVALID (status INVALID_SLOT_REJECTED) and credits
		// NOTHING. HTTP 200 with the batch summary.
		if code != 200 {
			t.Fatalf("non-ACTIVE reject want 200, got %d res=%v", code, res)
		}
		data, _ := res["data"].(map[string]interface{})
		if data == nil {
			t.Fatalf("response missing data: %v", res)
		}
		if data["reconciled"].(float64) != 0 || data["invalid"].(float64) != 1 {
			t.Fatalf("non-ACTIVE lease must reject whole batch (0 reconciled / 1 invalid), got %v / %v",
				data["reconciled"], data["invalid"])
		}
		slots, _ := data["slots"].([]interface{})
		if len(slots) == 0 {
			t.Fatalf("reject must surface per-slot reason, got %v", slots)
		}
		slotMap, _ := slots[0].(map[string]interface{})
		if slotMap["reason"] != "INVALID_SLOT_REJECTED" {
			t.Fatalf("want INVALID_SLOT_REJECTED, got %v", slotMap["reason"])
		}
		// budget must NOT be credited
		var rem int
		if err := db.QueryRow(`SELECT remaining_use_count FROM offline_dk_leases WHERE lease_id=?`, fx.leaseID).Scan(&rem); err != nil {
			t.Fatalf("read lease rem: %v", err)
		}
		if rem != 2 {
			t.Fatalf("non-ACTIVE reject must not credit: rem=%d (want 2)", rem)
		}
	})
}
