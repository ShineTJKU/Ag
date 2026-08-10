// Protocol test vectors (RM2-08B "protocol vectors" deliverable).
//
// These freeze the reference's deterministic signing digest and verdict for a
// FIXED request and FIXED key, so the C++ Gateway verifier (08C) and the full
// offline E2E (08H) can be conformance-tested against the exact reference
// decision the Go gateway produces. ECDSA signing is randomised, so the
// signature R/S itself is not a golden constant across runs -- but the canonical
// SIGNING DIGEST is deterministic and is the single contract every signer must
// reproduce byte-for-byte. Low-S normalisation and the reference reason codes
// are the rest of the contract.
package digitalkeyoffline

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/hex"
	"math/big"
	"testing"
	"time"
)

// fixedVectorKey hex (raw P-256 private scalar, d). Used only in this test to
// produce a reproducible digest vector. NOT a production key.
const vectorKeyDHex = "c9afa9d845ba75166b5c215767b1d6934e50c3db36e89b127b8a622b120f6721"

func vectorKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	d := new(big.Int)
	if _, ok := d.SetString(vectorKeyDHex, 16); !ok || d.Sign() <= 0 {
		t.Fatalf("bad vector key d")
	}
	priv := &ecdsa.PrivateKey{PublicKey: ecdsa.PublicKey{Curve: elliptic.P256()}, D: d}
	x, y := elliptic.P256().ScalarBaseMult(d.Bytes())
	priv.PublicKey.X, priv.PublicKey.Y = x, y
	if !priv.PublicKey.Curve.IsOnCurve(x, y) {
		t.Fatalf("vector key not on curve")
	}
	return priv
}

// TestProtocolVectorDeterministicDigest freezes the canonical signing digest for
// a fixed request. A C++ verifier must derive the same digest for the same JSON.
func TestProtocolVectorDeterministicDigest(t *testing.T) {
	req := &OfflineUseRequest{
		ProtocolVersion:       "v1",
		RequestID:             "REQ-VECTOR-1",
		LeaseID:               "L-VECTOR",
		SequenceNo:            7,
		Counter:               11,
		DeviceID:              "DEV-VECTOR",
		VehicleID:             "VEH-VECTOR",
		GatewayID:             "GW-VECTOR",
		Action:                "UNLOCK",
		Nonce:                 "nonce-vector-42",
		AuthorityCheckpointID: "0x" + "AB",
		PayloadDigest:         "0x" + "CD",
		RequestedAt:           time.Date(2026, 8, 10, 10, 0, 0, 0, time.UTC),
	}
	digest, err := RequestSigningDigest(req)
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	// Golden hash — any change to the signable JSON schema (field name/order/type)
	// alters this and breaks the frozen vector. If you intentionally bump the
	// protocol, regenerate this golden value and record it in the evidence.
	want := "b5d862f03a78750786b68027b9160e37f63099ff87d33a67aee2d2a6b4a8e6f9"
	got := hex.EncodeToString(digest)
	if got != want {
		t.Fatalf("protocol vector digest mismatch:\n  got  %s\n  want %s", got, want)
	}
}

// TestProtocolVectorVerdictFreeze asserts that a validly-signed fixed request
// yields the frozen ALLOW verdict and that a lower counter yields the frozen
// COUNTER_ROLLBACK_DENIED — proving the reference decision (not crypto mutability)
// is deterministic for the C++ conformance suite.
func TestProtocolVectorVerdictFreeze(t *testing.T) {
	key := vectorKey(t)
	now := time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)
	lease := &Lease{
		LeaseID:               "L-VECTOR",
		DeviceID:              "DEV-VECTOR",
		VehicleID:             "VEH-VECTOR",
		GatewayID:             "GW-VECTOR",
		AuthorityCheckpointID: "0x" + "ab",
		AllowedActions:        []string{"UNLOCK"},
		ValidityStart:         now.Add(-time.Hour),
		ValidityEnd:           now.Add(time.Hour),
		RemainingUseCount:     2,
		MaxUseCount:           2,
		Status:                "ACTIVE",
	}
	// compute binding digest with the fixed checkpoint for this vector.
	b := sha256sum("AEGIS-OFFLINE-DK-LEASE\nDEV-VECTOR\nVEH-VECTOR\nGW-VECTOR\nab")
	lease.BindingDigest = "0x" + b

	req := &OfflineUseRequest{
		ProtocolVersion:       "v1",
		RequestID:             "REQ-VECTOR-2",
		LeaseID:               "L-VECTOR",
		SequenceNo:            1,
		Counter:               1,
		DeviceID:              "DEV-VECTOR",
		VehicleID:             "VEH-VECTOR",
		GatewayID:             "GW-VECTOR",
		Action:                "UNLOCK",
		Nonce:                 "nonce-vector-43",
		AuthorityCheckpointID: "0x" + "ab",
		PayloadDigest:         "0x" + "CD",
		RequestedAt:           now,
	}
	signReq(t, key, req)

	ver := NewVerifier(func(deviceID string) (*ecdsa.PublicKey, bool) {
		if deviceID == "DEV-VECTOR" {
			return &key.PublicKey, true
		}
		return nil, false
	})

	// 1) valid -> frozen ALLOW
	v := ver.VerifyOfflineUse(lease, req, &ConsumptionLedger{}, now)
	if !v.Allow || v.ReasonCode != ReasonOK {
		t.Fatalf("vector allow: got allow=%v reason=%s", v.Allow, v.ReasonCode)
	}

	// 2) lower counter -> frozen COUNTER_ROLLBACK_DENIED (the mandatory reason)
	ledger := &ConsumptionLedger{HighestConsumedCounter: 5}
	req.Counter = 3
	signReq(t, key, req)
	v = ver.VerifyOfflineUse(lease, req, ledger, now)
	if v.Allow || v.ReasonCode != ReasonCounterRollback {
		t.Fatalf("vector rollback: got allow=%v reason=%s", v.Allow, v.ReasonCode)
	}

	// 3) checkpoint mismatch -> frozen CHECKPOINT_MISMATCH
	req2 := *req
	req2.Counter = 6
	signReq(t, key, &req2)
	req3 := req2
	req3.AuthorityCheckpointID = "0xFF"
	signReq(t, key, &req3)
	v = ver.VerifyOfflineUse(lease, &req3, ledger, now)
	if v.Allow || v.ReasonCode != ReasonCheckpointMismatch {
		t.Fatalf("vector checkpoint: got allow=%v reason=%s", v.Allow, v.ReasonCode)
	}
}

func sha256sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
