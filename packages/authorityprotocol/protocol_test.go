package authorityprotocol

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/asn1"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

func testEnvelope() SignedOperationEnvelope {
	return SignedOperationEnvelope{
		ProtocolVersion: canonicalVersion(),
		OperationID:     "00000000000000000000000000000000000000000000000000000000000000a1",
		ActorIdentityID: "actor-1", VehicleID: "vehicle-1", GatewayID: "gateway-1", KeyID: "key-1",
		BusinessDomain: DomainOTA, Action: "firmware_install", ResourceID: "release-1",
		IssuedAt: time.Now().Add(-time.Minute).Unix(), ExpiresAt: time.Now().Add(time.Hour).Unix(),
		Nonce: "nonce-1", PayloadDigest: "0x" + hex.EncodeToString(make([]byte, 32)), Algorithm: AlgorithmP256,
	}
}

func canonicalVersion() string { return "v1" }

func TestPermitSignVerifyAndTamper(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p := AuthorityPermit{PermitID: "permit-1", OperationID: "op-1", DecisionID: "decision-1", AuthoritySnapshotDigest: "0xsnapshot", ActorIdentityID: "actor-1", VehicleID: "vehicle-1", GatewayID: "gateway-1", Domain: DomainOTA, Action: "install", ResourceID: "release-1", IssuedAt: time.Now().Add(-time.Minute).Unix(), ExpiresAt: time.Now().Add(time.Hour).Unix(), PolicyVersion: "v1", SignerKeyID: "authority-key-1"}
	if err := p.Sign(priv); err != nil {
		t.Fatal(err)
	}
	if err := p.Verify(&priv.PublicKey, time.Now()); err != nil {
		t.Fatalf("verify: %v", err)
	}
	p.Action = "unlock"
	if err := p.Verify(&priv.PublicKey, time.Now()); err == nil {
		t.Fatal("tampered permit must be denied")
	}
}

func TestPermitRejectsHighS(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p := AuthorityPermit{PermitID: "permit-2", OperationID: "op-2", DecisionID: "decision-2", AuthoritySnapshotDigest: "0xsnapshot", ActorIdentityID: "actor-1", VehicleID: "vehicle-1", GatewayID: "gateway-1", Domain: DomainV2X, Action: "report", IssuedAt: time.Now().Add(-time.Minute).Unix(), ExpiresAt: time.Now().Add(time.Hour).Unix(), PolicyVersion: "v1", SignerKeyID: "authority-key-1"}
	if err := p.Sign(priv); err != nil {
		t.Fatal(err)
	}
	var sig struct{ R, S *big.Int }
	if _, err := asn1.Unmarshal(p.Signature, &sig); err != nil {
		t.Fatal(err)
	}
	// Re-encode S as N-S to make a mathematically valid high-S signature.
	if sig.R == nil || sig.S == nil {
		t.Fatal("signature missing values")
	}
	sig.S = new(big.Int).Sub(priv.Curve.Params().N, sig.S)
	highS, err := asn1.Marshal(sig)
	if err != nil {
		t.Fatal(err)
	}
	p.Signature = highS
	if err := p.Verify(&priv.PublicKey, time.Now()); err == nil {
		t.Fatal("high-S permit must be denied")
	}
}

func TestRM2RecordsMapToIssuablePermit(t *testing.T) {
	now := time.Now().UTC()
	snapshot := AuthoritySnapshotRecord{
		SnapshotID: "snap-1", OperationID: "op-1", ControlDigest: "0xcontrol",
		IdentityDigest: "0xidentity", BindingRoot: "0xbinding", EligibilityDigest: "0xelig",
		CapabilityDigest: "0xcap", TrustDigest: "0xtrust", RiskDigest: "0xrisk",
		PolicyVersion: "v1", Decision: "ALLOW_RESTRICTED", ReasonRoot: ReasonRootFromCodes(nil),
		SnapshotDigest: "0xroot", CreatedAt: now.Unix(),
	}
	decision := AuthorizationDecisionRecord{
		DecisionID: "decision-1", OperationID: "op-1", ActionType: "install",
		Decision: "ALLOW_RESTRICTED", Restrictions: []string{"maintenance_window"},
		AuthoritySnapshotDigest: "0xroot", PolicyVersion: "v1", CreatedAt: now.Unix(),
	}
	p, err := NewPermitFromRM2(snapshot, decision, PermitContext{
		ActorIdentityID: "actor-1", VehicleID: "vehicle-1", GatewayID: "gateway-1",
		Domain: DomainOTA, Action: "install", ResourceID: "release-1",
		IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Hour).Unix(), SignerKeyID: "authority-key-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if p.AuthoritySnapshotDigest != snapshot.SnapshotDigest || p.ControlStateDigest != snapshot.ControlDigest {
		t.Fatalf("snapshot refs not carried into permit: %+v", p)
	}
	if p.Decision != "ALLOW_RESTRICTED" || len(p.Restrictions) != 1 {
		t.Fatalf("typed decision not carried into permit: %+v", p)
	}
	if err := p.Validate(now); err != nil {
		t.Fatal(err)
	}
}

func TestRM2PermitRejectsDecisionSnapshotDrift(t *testing.T) {
	snapshot := AuthoritySnapshotRecord{SnapshotID: "snap-1", OperationID: "op-1", PolicyVersion: "v1", Decision: "ALLOW", ReasonRoot: "0xreason", SnapshotDigest: "0xroot"}
	decision := AuthorizationDecisionRecord{DecisionID: "decision-1", OperationID: "op-2", ActionType: "install", Decision: "ALLOW", PolicyVersion: "v1"}
	_, err := NewPermitFromRM2(snapshot, decision, PermitContext{})
	if err == nil || !strings.Contains(err.Error(), "operation mismatch") {
		t.Fatalf("expected operation mismatch, got %v", err)
	}
}

func TestPermitCanonicalEncodingIsCBORMap(t *testing.T) {
	now := time.Now().UTC()
	p := AuthorityPermit{PermitID: "permit-1", OperationID: "op-1", DecisionID: "decision-1", AuthoritySnapshotDigest: "0xroot", ActorIdentityID: "actor-1", VehicleID: "vehicle-1", GatewayID: "gateway-1", Domain: DomainOTA, Action: "install", ResourceID: "release-1", IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Hour).Unix(), PolicyVersion: "v1", SignerKeyID: "authority-key-1"}
	b, err := p.canonicalBytes()
	if err != nil {
		t.Fatal(err)
	}
	if len(b) == 0 || b[0]&0xe0 != 0xa0 {
		t.Fatalf("permit canonical form must be a CBOR map, got %x", b)
	}
}

// Keep the public-key encoding contract exercised by the foundation package;
// identity registry binding is deliberately deferred to TASK-014.
func TestPublicKeyPKIXEncoding(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	b, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: b}) == nil {
		t.Fatal("expected PEM")
	}
}

func TestIllegalOperationTransitions(t *testing.T) {
	if err := ValidateTransition(StateReceived, StateCompleted); err == nil {
		t.Fatal("illegal transition accepted")
	}
	if err := ValidateTransition(StateReceived, StateAuthorizing); err != nil {
		t.Fatal(err)
	}
	if err := ValidateTransition(StateCompleted, StateExecuting); err == nil {
		t.Fatal("terminal transition accepted")
	}
}

func TestCompletedPresentationRequiresEvidenceFinality(t *testing.T) {
	now := time.Now().UTC()
	p := PresentationSnapshot{OperationID: "op-1", Source: "gateway-journal", Phase: StateCompleted, ObservedAt: now, StaleAfter: now.Add(time.Minute)}
	if err := p.Validate(); err == nil {
		t.Fatal("completed projection without finality must be rejected")
	}
	p.AnchorStatus, p.SettlementStatus, p.TransitionStatus = "ANCHORED", "SETTLED", "TRANSITIONED"
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
}
