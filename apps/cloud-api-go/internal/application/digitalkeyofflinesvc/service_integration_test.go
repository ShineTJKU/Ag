//go:build integration

// RM2-08B server-side development integration test. Proves the Evaluator reads
// the actual offline_dk_leases row (RM2-08A up90) — the binding fields, the
// HEX-authority_checkpoint read-back, the validity window, the bounded budget
// and the status CHECK — and runs the ReferenceOfflineGateway decision against
// it (happy + DENY paths).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestDigitalKeyOfflineServiceRealDB ./internal/application/digitalkeyofflinesvc/
package digitalkeyofflinesvc

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"math/big"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/application/digitalkeyoffline"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func offlineSvcTestDSN() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func resetSchemaLocal(t *testing.T, db *sql.DB) {
	t.Helper()
	// Drop the ENTIRE schema so the full chain up1..up90 runs against a fresh DB
	// (a partial reset leaves stale indexes/tables that break non-idempotent
	// migrations such as up52). Mirrors the migrations package resetSchema.
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatalf("disable fk: %v", err)
	}
	rows, err := db.Query("SHOW TABLES")
	if err != nil {
		t.Fatalf("SHOW TABLES: %v", err)
	}
	var tables []string
	for rows.Next() {
		var tname string
		if err := rows.Scan(&tname); err != nil {
			t.Fatalf("scan table: %v", err)
		}
		tables = append(tables, tname)
	}
	rows.Close()
	for _, tname := range tables {
		if _, err := db.Exec("DROP TABLE IF EXISTS `" + tname + "`"); err != nil {
			t.Fatalf("drop table %s: %v", tname, err)
		}
	}
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=1"); err != nil {
		t.Fatalf("enable fk: %v", err)
	}
}

func TestDigitalKeyOfflineServiceRealDB(t *testing.T) {
	db, err := sql.Open("mysql", offlineSvcTestDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (aegisdrive-rm2-mysql must be up): %v", err)
	}
	resetSchemaLocal(t, db)
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	// ---- build device key + fixed checkpoint ----
	devKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("gen key: %v", err)
	}
	checkpointHex := strings.Repeat("ab", 32)
	now := time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)

	// ---- insert a valid ACTIVE lease with the deterministic binding digest ----
	binding := sha256.Sum256([]byte("AEGIS-OFFLINE-DK-LEASE\nDEV-1\nVEH-1\nGW-1\n" + checkpointHex))
	bindingHex := hex.EncodeToString(binding[:])
	leaseID := "L-08B-IT-1"
	if _, err := db.Exec(`
		INSERT INTO offline_dk_leases
			(lease_id, device_id, vehicle_id, gateway_id, binding_digest,
			 authority_checkpoint_id, allowed_actions, validity_start, validity_end,
			 remaining_use_count, max_use_count, capability_epoch_at_issue,
			 trust_epoch_at_issue, status)
		VALUES (?, ?, ?, ?, ?, UNHEX(?), '["UNLOCK", "LOCK"]',
		        ?, ?, 2, 2, 42, 7, 'ACTIVE')`,
		leaseID, "DEV-1", "VEH-1", "GW-1", "0x"+bindingHex, checkpointHex,
		now.Add(-time.Hour), now.Add(time.Hour)); err != nil {
		t.Fatalf("insert lease: %v", err)
	}

	// ---- sign an offline use request with the reference scheme ----
	req := &digitalkeyoffline.OfflineUseRequest{
		ProtocolVersion:       digitalkeyoffline.ReferenceProtocolVersion,
		RequestID:             "REQ-IT-1",
		LeaseID:               leaseID,
		SequenceNo:            1,
		Counter:               1,
		DeviceID:              "DEV-1",
		VehicleID:             "VEH-1",
		GatewayID:             "GW-1",
		Action:                "UNLOCK",
		Nonce:                 "nonce-it",
		AuthorityCheckpointID: "0x" + checkpointHex,
		PayloadDigest:         "0x" + strings.Repeat("cd", 32),
		RequestedAt:           now,
	}
	signOfflineReq(t, devKey, req)

	ev := NewEvaluatorWithClock(func(id string) (*ecdsa.PublicKey, bool) {
		if id == "DEV-1" {
			return &devKey.PublicKey, true
		}
		return nil, false
	}, func() time.Time { return now })

	in := EvaluateInput{
		LeaseID:               leaseID,
		ProtocolVersion:       req.ProtocolVersion,
		RequestID:             req.RequestID,
		SequenceNo:            req.SequenceNo,
		Counter:               req.Counter,
		DeviceID:              req.DeviceID,
		VehicleID:             req.VehicleID,
		GatewayID:             req.GatewayID,
		Action:                req.Action,
		Nonce:                 req.Nonce,
		AuthorityCheckpointID: req.AuthorityCheckpointID,
		PayloadDigest:         req.PayloadDigest,
		RequestedAt:           req.RequestedAt,
		Signature:             req.Signature,
		Now:                   now,
	}

	// 1) happy: the loaded lease + valid request -> ALLOW
	v, err := ev.Evaluate(dbCtx(), db, in)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if !v.Allow || v.ReasonCode != digitalkeyoffline.ReasonOK {
		t.Fatalf("expected ALLOW, got allow=%v reason=%s", v.Allow, v.ReasonCode)
	}

	// 2) trusted key source cannot resolve the device -> DEVICE_KEY_UNRESOLVED.
	//    (DeviceID stays bound to the lease so the binding-triple check passes and
	//    the failing resolver is what yields the DEVICE_KEY_UNRESOLVED verdict.)
	noKey := NewEvaluatorWithClock(func(string) (*ecdsa.PublicKey, bool) { return nil, false },
		func() time.Time { return now })
	v, err = noKey.Evaluate(dbCtx(), db, in)
	if err != nil {
		t.Fatalf("evaluate no-key: %v", err)
	}
	if v.Allow || v.ReasonCode != digitalkeyoffline.ReasonKeyResolution {
		t.Fatalf("expected DEVICE_KEY_UNRESOLVED, got %s", v.ReasonCode)
	}

	// 3) tampered payload (signature stale) -> REQ_SIGNATURE_INVALID: sign over a
	//    different action then restore to UNLOCK so the stored signature no longer
	//    matches the canonical digest.
	tampered := *req
	tampered.Action = "TRUNK"
	signOfflineReq(t, devKey, &tampered)
	inter := in
	inter.Signature = tampered.Signature
	inter.Action = "UNLOCK"
	v, err = ev.Evaluate(dbCtx(), db, inter)
	if err != nil {
		t.Fatalf("evaluate tampered: %v", err)
	}
	if v.Allow || v.ReasonCode != digitalkeyoffline.ReasonRequestSignature {
		t.Fatalf("expected REQ_SIGNATURE_INVALID, got %s", v.ReasonCode)
	}
}

func dbCtx() context.Context {
	return context.Background()
}

func signOfflineReq(t *testing.T, priv *ecdsa.PrivateKey, req *digitalkeyoffline.OfflineUseRequest) {
	t.Helper()
	d, err := digitalkeyoffline.RequestSigningDigest(req)
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	rr, ss, err := ecdsa.Sign(rand.Reader, priv, d)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	// low-S normalize (the reference verifier rejects high-S by design): the
	// test signer must emit a conforming signature like a real device would.
	n := priv.Curve.Params().N
	if ss.Cmp(new(big.Int).Rsh(n, 1)) > 0 {
		ss = new(big.Int).Sub(n, ss)
	}
	req.Signature = derRSBytes(rr, ss)
}

func derRSBytes(r, s *big.Int) []byte {
	rs := rsIntBytes(r)
	ss2 := rsIntBytes(s)
	seqLen := len(rs) + len(ss2) + 4
	out := []byte{0x30, byte(seqLen)}
	out = append(out, 0x02, byte(len(rs)))
	out = append(out, rs...)
	out = append(out, 0x02, byte(len(ss2)))
	out = append(out, ss2...)
	return out
}

func rsIntBytes(x *big.Int) []byte {
	b := x.Bytes()
	if b[0]&0x80 != 0 {
		b = append([]byte{0x00}, b...)
	}
	return b
}
