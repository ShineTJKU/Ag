//go:build integration

// RM2-04P production TypedAuthorization wiring — real-DB verification.
//
// Drives the FULL production host (NewProductionRuntime + AuthorizationHost)
// against real MySQL: a signed RM2 envelope is verified by the real ECDSA
// CanonicalVerifier, every authority reads its real production source, and the
// ALLOW decision + AuthoritySnapshot are persisted into authorization_decisions
// / authority_snapshots. A missing mandatory authority is shown to resolve to
// BLOCKED (DEPENDENCY_UNAVAILABLE) — never a fabricated default-ALLOW.
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestProductionWiringRealDB ./internal/authorityruntime/
package authorityruntime

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/canonical"
	"aegisdrive/cloud-api-go/internal/authorization"
)

func prodDSN() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func pkmPEM(t *testing.T, pub *ecdsa.PublicKey) string {
	t.Helper()
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatalf("marshal pkix: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

// seedBaseAuthority provisions the non-eligibility authorities: control/identity
// (gateway_identities + verifier key), binding, risk, capability, trust. OMIT the
// eligibility profile so a caller can probe the eligibility-missing BLOCKED gate.
func seedBaseAuthority(t *testing.T, db *sql.DB, gatewayID, vehicleID string, pub *ecdsa.PublicKey) {
	t.Helper()
	now := time.Now().UTC()
	if _, err := db.Exec(`INSERT INTO gateway_identities (gateway_id, public_key_pem, key_algorithm, key_status)
		VALUES (?, ?, 'ECDSA_P256', 'ACTIVE')`, gatewayID, pkmPEM(t, pub)); err != nil {
		t.Fatalf("seed gateway_identities: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO vehicle_gateway_bindings (vehicle_id, gateway_id, status)
		VALUES (?, ?, 'BOUND')`, vehicleID, gatewayID); err != nil {
		t.Fatalf("seed binding: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO risk_policies
		(policy_id, domain, policy_version, engine, base_score, threshold_med, threshold_high, threshold_crit, enabled)
		VALUES (?, 'ota', 1, 'baseline', 0.1, 0.33, 0.66, 0.90, 1)`, "rp-ota-1"); err != nil {
		t.Fatalf("seed risk policy: %v", err)
	}
	capType := string(authorization.ActionOTAKeyGrant)
	if _, err := db.Exec(`INSERT IGNORE INTO capability_epoch_records
		(record_id, subject_id, domain, capability_type, epoch, status, scope_json, valid_from, valid_until, policy_version)
		VALUES (?, ?, 'ota', ?, 1, 'ACTIVE', NULL, 0, 0, 1)`,
		"cap-rec-"+gatewayID, gatewayID, capType); err != nil {
		t.Fatalf("seed capability record: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO capability_heads
		(subject_id, domain, capability_type, current_epoch, current_status, current_record_id, updated_at)
		VALUES (?, 'ota', ?, 1, 'ACTIVE', ?, NOW())`,
		gatewayID, capType, "cap-rec-"+gatewayID); err != nil {
		t.Fatalf("seed capability head: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO entity_reputation (subject_id, subject_type, score, trust_level, service_status)
		VALUES (?, 'GATEWAY', 90, 'HIGH', 'ACTIVE')`, gatewayID); err != nil {
		t.Fatalf("seed trust: %v", err)
	}
	_ = now
}

// seedEligibility provisions the RM2-03A ACTIVE eligibility profile.
func seedEligibility(t *testing.T, db *sql.DB, gatewayID string) {
	t.Helper()
	now := time.Now().UTC()
	if _, err := db.Exec(`INSERT IGNORE INTO eligibility_profiles
		(profile_id, subject_id, subject_type, domain, status, valid_from, valid_until, version, policy_version, profile_digest)
		VALUES (?, ?, 'GATEWAY', 'ota', 'ACTIVE', ?, ?, 1, 1, '0xseed')`,
		"elig-"+gatewayID, gatewayID, now.Add(-time.Hour), now.Add(time.Hour)); err != nil {
		t.Fatalf("seed eligibility: %v", err)
	}
}

func randomNonce() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("nonce-%x", b)
}

func prodEnv(gatewayID, vehicleID string, priv *ecdsa.PrivateKey, domain string, action authorization.ActionType) canonical.SignedOperationEnvelope {
	op := make([]byte, 32)
	rand.Read(op)
	opHex := fmt.Sprintf("%064x", op)
	env := canonical.SignedOperationEnvelope{
		ProtocolVersion:  canonical.OperationProtocolVersion,
		OperationID:      opHex,
		ActorIdentityID:  gatewayID,
		VehicleID:        vehicleID,
		GatewayID:        gatewayID,
		KeyID:            gatewayID,
		BusinessDomain:   domain,
		Action:           string(action),
		ResourceID:       vehicleID,
		IssuedAt:         time.Now().Unix(),
		ExpiresAt:        time.Now().Add(30 * time.Minute).Unix(),
		Nonce:            randomNonce(),
		PayloadDigest:    "0x" + fmt.Sprintf("%064x", 1),
		OperationKeyID:   gatewayID,
		KeyStateSequence: 0,
		CapabilityEpoch:  0,
		Algorithm:        canonical.OperationAlgoECDSAP256,
	}
	_ = env.Sign(priv)
	return env
}

func TestProductionWiringRealDB(t *testing.T) {
	db, err := sql.Open("mysql", prodDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	ctx := context.Background()

	gw := "gw-rm2p-1"
	veh := "veh-rm2p-1"
	capType := string(authorization.ActionOTAKeyGrant)

	// clean baseline fixtures — unconditional on the RM2 fixture tables so the
	// production wiring test is isolated from any sibling test / prior-run state
	// (aegisdrive_rm2_test is a dedicated RM2 integration fixture DB).
	for _, q := range []string{
		`DELETE FROM gateway_identities`,
		`DELETE FROM eligibility_profiles`,
		`DELETE FROM risk_policies`,
		`DELETE FROM risk_snapshots`,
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

	// Gate 0: signable gateway but NO eligibility profile -> the production host
	// MUST resolve to BLOCKED (DEPENDENCY_UNAVAILABLE), never a fabricated ALLOW
	// (RM2-06C DECISION 9). The gateway identity + key exist so signature verifies
	// and the missing mandatory authority (RM2-03A eligibility) is surfaced.
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	seedBaseAuthority(t, db, gw, veh, &priv.PublicKey) // no eligibility yet
	runtime := NewProductionRuntime(db)
	host := NewAuthorizationHost(runtime)
	blockedReq := authorization.TypedAuthorizationRequest{
		OperationID: reqOpID("A1"),
		ActionType:  authorization.ActionOTAKeyGrant,
		Actor:       authorization.SubjectRef{IdentityID: gw, OperationKeyID: gw},
		Resource:    authorization.ResourceRef{ResourceID: veh, Domain: "ota"},
		Envelope:    prodEnv(gw, veh, priv, "OTA", authorization.ActionOTAKeyGrant),
		RequestedAt: time.Now().UTC(),
	}
	res, err := host.Authorize(ctx, blockedReq)
	_ = err
	if res == nil || res.Decision == nil || res.Decision.Decision != authorization.DecisionBlocked {
		t.Fatalf("missing eligibility must be BLOCKED, got decision=%v reason=%v", res, resReason(res))
	}
	if res.ReasonCode != authorization.ReasonDependencyUnavailable {
		t.Fatalf("missing eligibility must yield DEPENDENCY_UNAVAILABLE, got %v", res.ReasonCode)
	}
	t.Logf("GATE-0 ok: missing eligibility -> BLOCKED(%s)", res.ReasonCode)

	// now add the eligibility profile so the full chain can ALLOW
	seedEligibility(t, db, gw)

	// full-chain ALLOW op: OTA_KEY_GRANT via production host
	allowEnv := prodEnv(gw, veh, priv, "OTA", authorization.ActionOTAKeyGrant)
	allowReq := authorization.TypedAuthorizationRequest{
		OperationID: reqOpID("A2"),
		ActionType:  authorization.ActionOTAKeyGrant,
		Actor:       authorization.SubjectRef{IdentityID: gw, OperationKeyID: gw},
		Resource:    authorization.ResourceRef{ResourceID: veh, Domain: "ota"},
		Envelope:    allowEnv,
		RequestedAt: time.Now().UTC(),
	}
	res2, err := host.Authorize(ctx, allowReq)
	if err != nil {
		t.Fatalf("allow op unexpected err: %v", err)
	}
	if res2.Decision.Decision != authorization.DecisionAllow {
		t.Fatalf("fully-wired OTA op must ALLOW, got %v (%v)", res2.Decision.Decision, res2.ReasonCode)
	}
	if res2.Snapshot == nil || res2.Snapshot.SnapshotID == "" {
		t.Fatalf("ALLOW path must return a persisted AuthoritySnapshot")
	}
	// decision + snapshot persisted in real DB
	if res2.Decision.DecisionID == "" {
		t.Fatalf("ALLOW path must return a persisted DecisionID")
	}
	var decCount int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM authorization_decisions WHERE decision_id = ?`, res2.Decision.DecisionID).Scan(&decCount); err != nil || decCount != 1 {
		t.Fatalf("authorization_decisions must contain the persisted decision (count=%d err=%v)", decCount, err)
	}
	var snapCount int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM authority_snapshots WHERE snapshot_id = ?`, res2.Snapshot.SnapshotID).Scan(&snapCount); err != nil || snapCount != 1 {
		t.Fatalf("authority_snapshots must contain the persisted snapshot (count=%d err=%v)", snapCount, err)
	}
	t.Logf("GATE-1 ok: fully-wired OTA -> ALLOW; decision=%s snapshot=%s persisted", res2.Decision.DecisionID, res2.Snapshot.SnapshotID)

	// capability denied after settle -> DENY(CAPABILITY_SUSPENDED) fail-closed
	if _, err := db.ExecContext(ctx, `UPDATE capability_heads SET current_status='SUSPENDED' WHERE subject_id = ? AND capability_type = ?`,
		gw, capType); err != nil {
		t.Fatalf("set capability suspended: %v", err)
	}
	denyReq := allowReq
	denyReq.OperationID = reqOpID("A3")
	denyReq.Envelope = prodEnv(gw, veh, priv, "OTA", authorization.ActionOTAKeyGrant)
	res3, err := host.Authorize(ctx, denyReq)
	_ = err
	if res3 == nil || res3.Decision == nil || res3.Decision.Decision != authorization.DecisionDeny {
		t.Fatalf("capability SUSPENDED must DENY, got %v", resReason(res3))
	}
	if res3.ReasonCode != authorization.ReasonCapabilitySuspended {
		t.Fatalf("capability SUSPENDED reason must be CAPABILITY_SUSPENDED, got %v", res3.ReasonCode)
	}
	t.Logf("GATE-2 ok: capability SUSPENDED -> DENY(%s)", res3.ReasonCode)
	_ = capType
}

func reqOpID(marker string) [32]byte {
	var op [32]byte
	msg := []byte("rm2p-" + marker)
	copy(op[:], msg)
	return op
}

func resReason(res *AuthorizationResult) string {
	if res == nil {
		return "<nil>"
	}
	if res.Decision == nil {
		return "<nil decision>"
	}
	return fmt.Sprintf("%v", res.ReasonCode)
}

var _ = bytes.Compare

func init() { _ = errors.Is }
