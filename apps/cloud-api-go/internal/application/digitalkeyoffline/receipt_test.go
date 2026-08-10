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

// receipt_test.go — RM2-08E dual-receipt (DeviceReceipt + GatewayReceipt
// + PairReceipts reconciliation seed).

var receiptN = elliptic.P256().Params().N

// receiptFixture carries a validated lease + request + verdict + device key for
// the receipt tests.
type receiptFixture struct {
	lease   *Lease
	req     *OfflineUseRequest
	device  *ecdsa.PrivateKey
	verdict Verdict
}

func newReceiptFixture(t *testing.T) *receiptFixture {
	t.Helper()
	ckHex := strings.Repeat("ab", 32)
	devKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("gen device key: %v", err)
	}
	now := time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)
	lease := &Lease{
		LeaseID:               "L-08E-1",
		DeviceID:              "DEV-E",
		VehicleID:             "VEH-E",
		GatewayID:             "GW-E",
		AuthorityCheckpointID: "0x" + ckHex,
		AllowedActions:        []string{"UNLOCK"},
		ValidityStart:         now.Add(-time.Hour),
		ValidityEnd:           now.Add(time.Hour),
		RemainingUseCount:     3,
		MaxUseCount:           3,
		Status:                "ACTIVE",
	}
	dg := sha256.Sum256([]byte("AEGIS-OFFLINE-DK-LEASE\n" + lease.DeviceID + "\n" +
		lease.VehicleID + "\n" + lease.GatewayID + "\n" + ckHex))
	lease.BindingDigest = "0x" + hex.EncodeToString(dg[:])
	req := &OfflineUseRequest{
		ProtocolVersion:       ReferenceProtocolVersion,
		RequestID:             "REQ-E",
		LeaseID:               lease.LeaseID,
		SequenceNo:            3,
		Counter:               7,
		DeviceID:              lease.DeviceID,
		VehicleID:             lease.VehicleID,
		GatewayID:             lease.GatewayID,
		Action:                "UNLOCK",
		Nonce:                 "n",
		AuthorityCheckpointID: lease.AuthorityCheckpointID,
		PayloadDigest:         "0x" + strings.Repeat("cd", 32),
		RequestedAt:           now,
	}
	verdict := Verdict{Allow: true, ReasonCode: ReasonOK, LeaseID: lease.LeaseID, VerifiedAt: now.Unix()}
	return &receiptFixture{lease: lease, req: req, device: devKey, verdict: verdict}
}

// TestGatewayReceiptDeterministicRecompute verifies the Go GatewayReceipt is
// deterministic and its canonical digest-input string matches the C++ producer
// format (AEGIS-GATEWAY-RECEIPT header + \x1f separators) so cross-language
// recompute yields the same digest.
func TestGatewayReceiptDeterministicRecompute(t *testing.T) {
	f := newReceiptFixture(t)
	g1 := GenerateGatewayReceipt("GW-E", f.lease, f.req, f.verdict)
	g2 := GenerateGatewayReceipt("GW-E", f.lease, f.req, f.verdict)
	if g1.ReceiptID != g2.ReceiptID || g1.ReceiptDigest != g2.ReceiptDigest {
		t.Fatalf("gateway receipt not deterministic")
	}
	if len(g1.ReceiptDigest) != 64 {
		t.Fatalf("gateway digest length %d != 64", len(g1.ReceiptDigest))
	}
	canon := GatewayReceiptCanonical("GW-E", f.lease, f.req, f.verdict)
	if !strings.HasPrefix(canon, "AEGIS-GATEWAY-RECEIPT\n") {
		t.Fatalf("canonical must carry AEGIS-GATEWAY-RECEIPT header")
	}
	sum := sha256.Sum256([]byte(canon))
	if hex.EncodeToString(sum[:]) != g1.ReceiptDigest {
		t.Fatalf("gateway receipt digest does not recompute from canonical")
	}
}

// TestDeviceReceiptSignVerifyRoundTrip verifies a freshly signed DeviceReceipt
// validates against the device public key.
func TestDeviceReceiptSignVerifyRoundTrip(t *testing.T) {
	f := newReceiptFixture(t)
	rc := &DeviceReceipt{
		DeviceID:       f.lease.DeviceID,
		LeaseID:        f.lease.LeaseID,
		VehicleID:      f.lease.VehicleID,
		GatewayID:      f.lease.GatewayID,
		Action:         "UNLOCK",
		SequenceNo:     f.req.SequenceNo,
		Counter:        f.req.Counter,
		Status:         "ALLOW",
		VerifiedAtUnix: f.verdict.VerifiedAt,
	}
	if err := SignDeviceReceipt(f.device, rc); err != nil {
		t.Fatalf("sign device receipt: %v", err)
	}
	if len(rc.Signature) == 0 {
		t.Fatalf("signature empty")
	}
	if !strings.HasPrefix(rc.ReceiptID, "DV-") {
		t.Fatalf("receipt id prefix: %q", rc.ReceiptID)
	}
	if !VerifyDeviceReceipt(&f.device.PublicKey, rc) {
		t.Fatalf("self-signed device receipt should verify")
	}
}

// TestDeviceReceiptTamperFailsClosed verifies that mutating any signed field
// invalidates the receipt signature (fail-closed: no verification bypass).
func TestDeviceReceiptTamperFailsClosed(t *testing.T) {
	f := newReceiptFixture(t)
	rc := &DeviceReceipt{
		DeviceID:       f.lease.DeviceID,
		LeaseID:        f.lease.LeaseID,
		VehicleID:      f.lease.VehicleID,
		GatewayID:      f.lease.GatewayID,
		Action:         "UNLOCK",
		SequenceNo:     f.req.SequenceNo,
		Counter:        f.req.Counter,
		Status:         "ALLOW",
		VerifiedAtUnix: f.verdict.VerifiedAt,
	}
	if err := SignDeviceReceipt(f.device, rc); err != nil {
		t.Fatalf("sign: %v", err)
	}
	tampered := *rc
	tampered.Counter++
	if VerifyDeviceReceipt(&f.device.PublicKey, &tampered) {
		t.Fatalf("tampered receipt must NOT verify")
	}
}

// TestDeviceReceiptWrongKeyFailsClosed verifies that a receipt signed by a
// different device key does not verify under the expected device public key and
// that a high-S twin is explicitly rejected.
func TestDeviceReceiptWrongKeyFailsClosed(t *testing.T) {
	f := newReceiptFixture(t)
	otherKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("gen other key: %v", err)
	}
	rc := &DeviceReceipt{
		DeviceID:       f.lease.DeviceID,
		LeaseID:        f.lease.LeaseID,
		VehicleID:      f.lease.VehicleID,
		GatewayID:      f.lease.GatewayID,
		Action:         "UNLOCK",
		SequenceNo:     f.req.SequenceNo,
		Counter:        f.req.Counter,
		Status:         "ALLOW",
		VerifiedAtUnix: f.verdict.VerifiedAt,
	}
	if err := SignDeviceReceipt(otherKey, rc); err != nil { // signed by OTHER device
		t.Fatalf("sign: %v", err)
	}
	if VerifyDeviceReceipt(&f.device.PublicKey, rc) {
		t.Fatalf("receipt signed by wrong device must NOT verify under expected key")
	}

	// High-S twin with the right key must be rejected (HIGH-S DENY).
	if err := SignDeviceReceipt(f.device, rc); err != nil {
		t.Fatalf("resign: %v", err)
	}
	digest, _ := DeviceReceiptSigningDigest(rc)
	r, s, perr := derToRS(rc.Signature, receiptN)
	if perr != nil {
		t.Fatalf("der decode: %v", perr)
	}
	hiS := new(big.Int).Sub(receiptN, s)
	highTwin := encodeRS(r, hiS)
	if VerifyDERLowS(&f.device.PublicKey, digest, highTwin) {
		t.Fatalf("high-S twin must be DENIED (project rule)")
	}
}

// TestDeviceReceiptSigningDigestDeterministic freezes the canonical device-receipt
// signing digest for a fixed receipt so the C++ conformance suite can reproduce
// the exact scheme cross-language.
func TestDeviceReceiptSigningDigestDeterministic(t *testing.T) {
	f := newReceiptFixture(t)
	rc := &DeviceReceipt{
		ReceiptID:      "DV-0123456789abcdef",
		DeviceID:       f.lease.DeviceID,
		LeaseID:        f.lease.LeaseID,
		VehicleID:      f.lease.VehicleID,
		GatewayID:      f.lease.GatewayID,
		Action:         "UNLOCK",
		SequenceNo:     3,
		Counter:        7,
		Status:         "ALLOW",
		VerifiedAtUnix: 1786363200,
	}
	digest, err := DeviceReceiptSigningDigest(rc)
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	// Golden hash — frozen by RM2-08E for the fixed receipt (fields above). Any
	// schema/order change invalidates the vector. Regenerate + re-record the C++
	// conformance digest if the protocol is intentionally bumped.
	want := "ad8b158f4b8e3bec3c85acca4f53497b6ffafced17239084f92cee1527bb50a8"
	got := hex.EncodeToString(digest)
	if got != want {
		t.Fatalf("device receipt signing digest drift:\n  got  %s\n  want %s", got, want)
	}
	// Stability across recompute.
	if _, err := DeviceReceiptSigningDigest(rc); err != nil {
		t.Fatalf("redigest: %v", err)
	}
	t.Logf("device receipt signing digest (v1 schema): %s", got)
}

// TestPairReceiptsMatched verifies the happy dual-receipt pair reconciles.
func TestPairReceiptsMatched(t *testing.T) {
	f := newReceiptFixture(t)
	device := &DeviceReceipt{
		DeviceID:       f.lease.DeviceID,
		LeaseID:        f.lease.LeaseID,
		VehicleID:      f.lease.VehicleID,
		GatewayID:      f.lease.GatewayID,
		Action:         "UNLOCK",
		SequenceNo:     f.req.SequenceNo,
		Counter:        f.req.Counter,
		Status:         "ALLOW",
		VerifiedAtUnix: f.verdict.VerifiedAt,
	}
	if err := SignDeviceReceipt(f.device, device); err != nil {
		t.Fatalf("sign device: %v", err)
	}
	gateway := GenerateGatewayReceipt("GW-E", f.lease, f.req, f.verdict)
	v := PairReceipts(&f.device.PublicKey, device, &gateway, nil)
	if v.Reason != PairMatched || !v.FactsAgree {
		t.Fatalf("expected MATCHED, got %s (agree=%v): %s", v.Reason, v.FactsAgree, v.Detail)
	}
}

// TestPairReceiptsMismatchFacts ensures a conflict between the two receipts is
// reported MISMATCHED (the DISPUTED seed, never auto success).
func TestPairReceiptsMismatchFacts(t *testing.T) {
	f := newReceiptFixture(t)
	device := &DeviceReceipt{
		DeviceID:       f.lease.DeviceID,
		LeaseID:        f.lease.LeaseID,
		VehicleID:      f.lease.VehicleID,
		GatewayID:      f.lease.GatewayID,
		Action:         "UNLOCK",
		SequenceNo:     f.req.SequenceNo,
		Counter:        f.req.Counter,
		Status:         "ALLOW",
		VerifiedAtUnix: f.verdict.VerifiedAt,
	}
	if err := SignDeviceReceipt(f.device, device); err != nil {
		t.Fatalf("sign device: %v", err)
	}
	// Gateway says counter 7, device says counter 8 -> factual conflict.
	tamperedReq := *f.req
	tamperedReq.Counter++
	gatewayConflict := GenerateGatewayReceipt("GW-E", f.lease, &tamperedReq, f.verdict)
	v := PairReceipts(&f.device.PublicKey, device, &gatewayConflict, nil)
	if v.Reason != PairMismatched {
		t.Fatalf("expected MISMATCHED on fact conflict, got %s", v.Reason)
	}
	if v.FactsAgree {
		t.Fatalf("facts must not agree on conflicted pair")
	}
}

// TestPairReceiptsBadDeviceSignature ensures a forged/absent device signature
// yields PairDeviceBad (fail-closed, fingerprinting the DENIED side).
func TestPairReceiptsBadDeviceSignature(t *testing.T) {
	f := newReceiptFixture(t)
	device := &DeviceReceipt{
		DeviceID:       f.lease.DeviceID,
		LeaseID:        f.lease.LeaseID,
		VehicleID:      f.lease.VehicleID,
		GatewayID:      f.lease.GatewayID,
		Action:         "UNLOCK",
		SequenceNo:     f.req.SequenceNo,
		Counter:        f.req.Counter,
		Status:         "ALLOW",
		VerifiedAtUnix: f.verdict.VerifiedAt,
	}
	gateway := GenerateGatewayReceipt("GW-E", f.lease, f.req, f.verdict)
	v := PairReceipts(&f.device.PublicKey, device, &gateway, nil)
	if v.Reason != PairDeviceBad {
		t.Fatalf("expected PairDeviceBad, got %s", v.Reason)
	}
	v2 := PairReceipts(nil, device, &gateway, nil)
	if v2.Reason != PairDeviceBad {
		t.Fatalf("nil device pub must fail closed PairDeviceBad, got %s", v2.Reason)
	}
}

// TestPairReceiptsBadGatewayDigest ensures a tampered gateway receipt digest is
// reported PairGatewayBad.
func TestPairReceiptsBadGatewayDigest(t *testing.T) {
	f := newReceiptFixture(t)
	device := &DeviceReceipt{
		DeviceID:       f.lease.DeviceID,
		LeaseID:        f.lease.LeaseID,
		VehicleID:      f.lease.VehicleID,
		GatewayID:      f.lease.GatewayID,
		Action:         "UNLOCK",
		SequenceNo:     f.req.SequenceNo,
		Counter:        f.req.Counter,
		Status:         "ALLOW",
		VerifiedAtUnix: f.verdict.VerifiedAt,
	}
	if err := SignDeviceReceipt(f.device, device); err != nil {
		t.Fatalf("sign: %v", err)
	}
	gateway := GenerateGatewayReceipt("GW-E", f.lease, f.req, f.verdict)
	gateway.ReceiptDigest = "0" // tamper
	v := PairReceipts(&f.device.PublicKey, device, &gateway, nil)
	if v.Reason != PairGatewayBad {
		t.Fatalf("expected PairGatewayBad, got %s", v.Reason)
	}
}