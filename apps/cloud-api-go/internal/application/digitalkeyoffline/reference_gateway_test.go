package digitalkeyoffline

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"
	"time"
)

// ---- shared fixtures used by every test below ---- //

type fixture struct {
	lease         *Lease
	req           *OfflineUseRequest
	ver           *Verifier
	now           time.Time
	dev           *ecdsa.PrivateKey
	checkpointHex string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	checkpointHex := strings.Repeat("ab", 32)
	deviceKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate device key: %v", err)
	}
	now := time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)
	lease := &Lease{
		LeaseID:                "L-08B-1",
		DeviceID:               "DEV-1",
		VehicleID:              "VEH-1",
		GatewayID:              "GW-1",
		AuthorityCheckpointID:  "0x" + checkpointHex,
		AllowedActions:         []string{"UNLOCK", "LOCK"},
		ValidityStart:          now.Add(-time.Hour),
		ValidityEnd:            now.Add(time.Hour),
		RemainingUseCount:      3,
		MaxUseCount:            3,
		CapabilityEpochAtIssue: 42,
		TrustEpochAtIssue:      7,
		Status:                 "ACTIVE",
	}
	digest := sha256.Sum256([]byte("AEGIS-OFFLINE-DK-LEASE\n" +
		lease.DeviceID + "\n" + lease.VehicleID + "\n" + lease.GatewayID + "\n" + checkpointHex))
	lease.BindingDigest = "0x" + hex.EncodeToString(digest[:])

	req := &OfflineUseRequest{
		ProtocolVersion:       ReferenceProtocolVersion,
		RequestID:             "REQ-1",
		LeaseID:               lease.LeaseID,
		SequenceNo:            1,
		Counter:               1,
		DeviceID:              lease.DeviceID,
		VehicleID:             lease.VehicleID,
		GatewayID:             lease.GatewayID,
		Action:                "UNLOCK",
		Nonce:                 "a-nonce",
		AuthorityCheckpointID: lease.AuthorityCheckpointID,
		PayloadDigest:         "0x" + strings.Repeat("cd", 32),
		RequestedAt:           now,
	}
	signReq(t, deviceKey, req)

	return &fixture{
		lease: lease,
		req:   req,
		ver: NewVerifier(func(deviceID string) (*ecdsa.PublicKey, bool) {
			if deviceID == lease.DeviceID {
				return &deviceKey.PublicKey, true
			}
			return nil, false
		}),
		now:           now,
		dev:           deviceKey,
		checkpointHex: checkpointHex,
	}
}

// signReq computes the request digest and signs it (low-S ECDSA P-256),
// storing the DER-encoded signature back on the request.
func signReq(t *testing.T, priv *ecdsa.PrivateKey, req *OfflineUseRequest) {
	t.Helper()
	digest, err := RequestSigningDigest(req)
	if err != nil {
		t.Fatalf("signing digest: %v", err)
	}
	r, s, err := ecdsa.Sign(rand.Reader, priv, digest)
	if err != nil {
		t.Fatalf("ecdsa sign: %v", err)
	}
	n := priv.Curve.Params().N
	if s.Cmp(new(big.Int).Rsh(n, 1)) > 0 {
		s = new(big.Int).Sub(n, s)
	}
	req.Signature = derRS(r, s)
}

// derRS encodes (r,s) as ASN.1 DER SEQUENCE { INTEGER r, INTEGER s }.
func derRS(r, s *big.Int) []byte {
	ri := derIntBytes(r)
	si := derIntBytes(s)
	out := []byte{0x30}
	out = append(out, byte(len(ri)+len(si)), 0x02, byte(len(ri)))
	out = append(out, ri...)
	out = append(out, 0x02, byte(len(si)))
	out = append(out, si...)
	return out
}

func derIntBytes(x *big.Int) []byte {
	b := x.Bytes()
	if b[0]&0x80 != 0 {
		b = append([]byte{0x00}, b...)
	}
	return b
}

// ---- reference gateway decision tests ---- //

func TestHappyPathAllows(t *testing.T) {
	f := newFixture(t)
	v := f.ver.VerifyOfflineUse(f.lease, f.req, &ConsumptionLedger{}, f.now)
	if !v.Allow || v.ReasonCode != ReasonOK {
		t.Fatalf("expected ALLOW, got allow=%v reason=%s", v.Allow, v.ReasonCode)
	}
}

func TestLeaseNotActiveDenied(t *testing.T) {
	f := newFixture(t)
	f.lease.Status = "REVOKED"
	v := f.ver.VerifyOfflineUse(f.lease, f.req, &ConsumptionLedger{}, f.now)
	if v.Allow || v.ReasonCode != ReasonLeaseStatus {
		t.Fatalf("expected LEASE_NOT_ACTIVE, got %s", v.ReasonCode)
	}
}

func TestBindingTripleMismatchDenied(t *testing.T) {
	f := newFixture(t)
	f.req.VehicleID = "VEH-OTHER"
	v := f.ver.VerifyOfflineUse(f.lease, f.req, &ConsumptionLedger{}, f.now)
	if v.Allow || v.ReasonCode != ReasonBindingMismatch {
		t.Fatalf("expected BINDING_MISMATCH on vehicle, got %s", v.ReasonCode)
	}
}

func TestKeyUnresolvedDenied(t *testing.T) {
	f := newFixture(t)
	ver := NewVerifier(func(string) (*ecdsa.PublicKey, bool) { return nil, false })
	v := ver.VerifyOfflineUse(f.lease, f.req, &ConsumptionLedger{}, f.now)
	if v.Allow || v.ReasonCode != ReasonKeyResolution {
		t.Fatalf("expected DEVICE_KEY_UNRESOLVED, got %s", v.ReasonCode)
	}
}

func TestTamperedSignatureDenied(t *testing.T) {
	f := newFixture(t)
	f.req.Action = "TRUNK" // action not part of digest? it IS: recompute digest, tamper sig
	// re-sign for a DIFFERENT message then reset action to make the signature stale
	signReq(t, f.dev, f.req) // sign over the TRUNK action
	f.req.Action = "UNLOCK"  // now the stored signature no longer matches the canonical digest
	v := f.ver.VerifyOfflineUse(f.lease, f.req, &ConsumptionLedger{}, f.now)
	if v.Allow || v.ReasonCode != ReasonRequestSignature {
		t.Fatalf("expected REQ_SIGNATURE_INVALID, got %s", v.ReasonCode)
	}
}

func TestBindingDigestMismatchDenied(t *testing.T) {
	f := newFixture(t)
	f.lease.BindingDigest = "0x" + strings.Repeat("11", 32)
	v := f.ver.VerifyOfflineUse(f.lease, f.req, &ConsumptionLedger{}, f.now)
	if v.Allow || v.ReasonCode != ReasonBindingMismatch {
		t.Fatalf("expected BINDING_MISMATCH on digest, got %s", v.ReasonCode)
	}
}

func TestCheckpointMismatchDenied(t *testing.T) {
	f := newFixture(t)
	f.req.AuthorityCheckpointID = "0x" + strings.Repeat("ff", 32)
	signReq(t, f.dev, f.req) // checkpoint is part of the signing digest; re-sign
	v := f.ver.VerifyOfflineUse(f.lease, f.req, &ConsumptionLedger{}, f.now)
	if v.Allow || v.ReasonCode != ReasonCheckpointMismatch {
		t.Fatalf("expected CHECKPOINT_MISMATCH, got %s", v.ReasonCode)
	}
}

func TestOutsideValidityDenied(t *testing.T) {
	f := newFixture(t)
	later := f.now.Add(2 * time.Hour) // beyond validity_end
	v := f.ver.VerifyOfflineUse(f.lease, f.req, &ConsumptionLedger{}, later)
	if v.Allow || v.ReasonCode != ReasonOutsideValidity {
		t.Fatalf("expected OUTSIDE_VALIDITY, got %s", v.ReasonCode)
	}
}

func TestActionNotAllowedDenied(t *testing.T) {
	f := newFixture(t)
	f.req.Action = "TRUNK"
	signReq(t, f.dev, f.req)
	v := f.ver.VerifyOfflineUse(f.lease, f.req, &ConsumptionLedger{}, f.now)
	if v.Allow || v.ReasonCode != ReasonActionNotAllowed {
		t.Fatalf("expected ACTION_NOT_ALLOWED, got %s", v.ReasonCode)
	}
}

func TestBudgetExhaustedDenied(t *testing.T) {
	f := newFixture(t)
	f.lease.RemainingUseCount = 0
	v := f.ver.VerifyOfflineUse(f.lease, f.req, &ConsumptionLedger{}, f.now)
	if v.Allow || v.ReasonCode != ReasonBudgetExhausted {
		t.Fatalf("expected USE_BUDGET_EXHAUSTED, got %s", v.ReasonCode)
	}
}

func TestCounterRollbackDenied(t *testing.T) {
	f := newFixture(t)
	ledger := &ConsumptionLedger{HighestConsumedCounter: 5}
	f.req.Counter = 3 // lower than highest consumed -> rollback
	signReq(t, f.dev, f.req)
	v := f.ver.VerifyOfflineUse(f.lease, f.req, ledger, f.now)
	if v.Allow || v.ReasonCode != ReasonCounterRollback {
		t.Fatalf("expected COUNTER_ROLLBACK_DENIED, got %s", v.ReasonCode)
	}
}

func TestEqualCounterReplayedDenied(t *testing.T) {
	f := newFixture(t)
	ledger := &ConsumptionLedger{HighestConsumedCounter: 4}
	f.req.Counter = 4 // equal = same counter replay
	signReq(t, f.dev, f.req)
	v := f.ver.VerifyOfflineUse(f.lease, f.req, ledger, f.now)
	if v.Allow || v.ReasonCode != ReasonCounterRollback {
		t.Fatalf("expected COUNTER_ROLLBACK_DENIED (equal counter), got %s", v.ReasonCode)
	}
}

func TestSlotDoubleConsumeDenied(t *testing.T) {
	f := newFixture(t)
	ledger := &ConsumptionLedger{ConsumedSequences: map[string]bool{seqKey(f.lease.LeaseID, 1): true}}
	v := f.ver.VerifyOfflineUse(f.lease, f.req, ledger, f.now)
	if v.Allow || v.ReasonCode != ReasonSlotReplay {
		t.Fatalf("expected SLOT_REPLAY_DENIED (double-consume), got %s", v.ReasonCode)
	}
}

func TestMarkConsumedIncrementsAndRejectsReplay(t *testing.T) {
	f := newFixture(t)
	ledger := &ConsumptionLedger{}
	MarkConsumed(ledger, f.lease.LeaseID, 1, 1)
	if ledger.HighestConsumedCounter != 1 {
		t.Fatalf("expected highest counter 1, got %d", ledger.HighestConsumedCounter)
	}
	if !ledger.ConsumedSequences[seqKey(f.lease.LeaseID, 1)] {
		t.Fatalf("expected sequence 1 consumed")
	}

	// double-consume: reuse seq 1 but with a STRICTLY higher counter (2). The
	// counter check passes (2 > 1) and the (lease, seq) tuple is already consumed
	// -> SLOT_REPLAY_DENIED (double-consume rejected).
	f.req.SequenceNo = 1
	f.req.Counter = 2
	signReq(t, f.dev, f.req)
	v := f.ver.VerifyOfflineUse(f.lease, f.req, ledger, f.now)
	if v.Allow || v.ReasonCode != ReasonSlotReplay {
		t.Fatalf("expected SLOT_REPLAY_DENIED (double-consume seq 1), got %s", v.ReasonCode)
	}

	// a fresh sequence with an even higher counter is allowed.
	f.req.SequenceNo = 2
	f.req.Counter = 3
	signReq(t, f.dev, f.req)
	v = f.ver.VerifyOfflineUse(f.lease, f.req, ledger, f.now)
	if !v.Allow {
		t.Fatalf("expected ALLOW for fresh seq, got %s", v.ReasonCode)
	}
}

func TestLowSEnforcedOnVerify(t *testing.T) {
	f := newFixture(t)
	// valid low-S signature first
	signReq(t, f.dev, f.req)
	lowR, lowS, err := derRSFrom(f.req.Signature)
	if err != nil {
		t.Fatalf("decode low sig: %v", err)
	}
	n := f.dev.Curve.Params().N
	half := new(big.Int).Rsh(new(big.Int).Sub(n, big.NewInt(1)), 1)
	if lowS.Cmp(half) > 0 {
		t.Fatalf("fixture signature should already be low-S")
	}
	// S' = n - lowS is the HIGH-S twin (> n/2 unless lowS == n/2 exactly).
	highS := new(big.Int).Sub(n, lowS)
	if highS.Cmp(half) <= 0 {
		// n is odd so n/2 floor; if lowS == floor(n/2), n-lowS == ceil(n/2) which
		// the verifier still accepts as "not > n/2" -- force a strictly high one.
		highS.Add(highS, big.NewInt(1))
	}
	f.req.Signature = derRS(lowR, highS)
	v := f.ver.VerifyOfflineUse(f.lease, f.req, &ConsumptionLedger{}, f.now)
	if v.Allow {
		t.Fatalf("high-S signature must be DENIED (got ALLOW)")
	}
	if v.ReasonCode != ReasonRequestSignature {
		t.Fatalf("expected REQ_SIGNATURE_INVALID for high-S, got %s", v.ReasonCode)
	}
}

// derRSFrom extracts (r, s) from a DER signature our helpers produced.
func derRSFrom(der []byte) (*big.Int, *big.Int, error) {
	return derToRS(der, elliptic.P256().Params().N)
}

func mustDigest(t *testing.T, req *OfflineUseRequest) []byte {
	t.Helper()
	d, err := RequestSigningDigest(req)
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	return d
}
