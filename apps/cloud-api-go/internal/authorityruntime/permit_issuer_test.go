package authorityruntime

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"testing"
	"time"

	"aegisdrive/cloud-api-go/internal/authorization"
)

func TestPermitIssuerMapsAndSignsRM2Decision(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	snap := BuildAuthoritySnapshot("op-1", ControlState{Status: StatusActive, KeyStateSeq: 7}, StatusActive,
		[]BindingRef{{BindingID: "binding-1", Version: 4, Status: StatusActive}},
		EligibilityState{Status: StatusActive, Profile: "ota", Version: 2},
		CapabilityState{Status: StatusActive, CurrentEpoch: 3, RequestedEpoch: 3},
		TrustState{Score: 90, Level: "HIGH"}, RiskState{Score: 0.1, Policy: "ota"},
		authorization.DecisionAllow, nil, "v1")
	snap.SnapshotID = "snap-1"
	decision := &authorization.TypedAuthorizationDecision{
		DecisionID: "decision-1", OperationID: "op-1", ActionType: authorization.ActionOTAKeyGrant,
		Decision: authorization.DecisionAllow, PolicyVersion: "v1", AuthoritySnapshotDigest: snap.SnapshotDigest,
		CreatedAt: time.Now().UTC(),
	}
	issuer := PermitIssuer{PrivateKey: key, SignerKeyID: "cloud-key", TTL: 5 * time.Minute, Now: func() time.Time { return time.Unix(1_700_000_000, 0).UTC() }}
	p, err := issuer.Issue(snap, decision, PermitBinding{PermitID: "permit-1", ActorIdentityID: "actor-1", VehicleID: "vehicle-1", GatewayID: "gateway-1", Domain: "OTA", Action: string(authorization.ActionOTAKeyGrant), ResourceID: "vehicle-1", KeyStateSequence: 7, CapabilityEpoch: 3})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Verify(&key.PublicKey, time.Unix(1_700_000_001, 0)); err != nil {
		t.Fatalf("permit verify: %v", err)
	}
	if p.AuthoritySnapshotDigest != snap.SnapshotDigest || p.Decision != "ALLOW" {
		t.Fatalf("permit mapping lost RM2 refs: %+v", p)
	}
}

func TestPermitIssuerNeverIssuesDenyOrInfiniteTTL(t *testing.T) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	snap := &AuthoritySnapshot{SnapshotID: "snap-1", OperationID: "op-1", PolicyVersion: "v1", Decision: "DENY", ReasonRoot: "0xreason", SnapshotDigest: "0xroot"}
	decision := &authorization.TypedAuthorizationDecision{DecisionID: "decision-1", OperationID: "op-1", ActionType: authorization.ActionOTAKeyGrant, Decision: authorization.DecisionDeny, PolicyVersion: "v1", AuthoritySnapshotDigest: "0xroot"}
	for _, ttl := range []time.Duration{0, 20 * time.Minute} {
		_, err := (PermitIssuer{PrivateKey: key, SignerKeyID: "cloud-key", TTL: ttl}).Issue(snap, decision, PermitBinding{ActorIdentityID: "actor-1", VehicleID: "vehicle-1", GatewayID: "gateway-1", Domain: "OTA", ResourceID: "vehicle-1"})
		if err == nil {
			t.Fatalf("TTL %s must be rejected", ttl)
		}
	}
}
