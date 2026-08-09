package authorityruntime

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"errors"
	"fmt"
	"time"

	protocol "aegisdrive/authorityprotocol"
	"aegisdrive/cloud-api-go/internal/authorization"
)

// PermitBinding carries the vehicle-side facts that are intentionally not
// persisted on the Cloud authority snapshot row.
type PermitBinding struct {
	PermitID           string
	ActorIdentityID    string
	VehicleID          string
	GatewayID          string
	Domain             string
	Action             string
	ResourceID         string
	BindingVersions    []string
	EligibilityVersion string
	KeyStateSequence   int64
	CapabilityEpoch    int64
}

// PermitIssuer turns one persisted RM2 decision/snapshot into the only public
// vehicle permit shape. It never issues a permit for DENY/FREEZE/BLOCKED and
// requires an explicit finite lifetime.
type PermitIssuer struct {
	PrivateKey  *ecdsa.PrivateKey
	SignerKeyID string
	TTL         time.Duration
	Now         func() time.Time
}

func (i PermitIssuer) Issue(snapshot *AuthoritySnapshot, decision *authorization.TypedAuthorizationDecision, binding PermitBinding) (protocol.AuthorityPermit, error) {
	if snapshot == nil || decision == nil {
		return protocol.AuthorityPermit{}, errors.New("permit issuer: snapshot and decision are required")
	}
	if i.PrivateKey == nil || i.PrivateKey.Curve != elliptic.P256() || i.SignerKeyID == "" {
		return protocol.AuthorityPermit{}, errors.New("permit issuer: P-256 signer and signer key id are required")
	}
	if i.TTL <= 0 || i.TTL > 15*time.Minute {
		return protocol.AuthorityPermit{}, errors.New("permit issuer: finite TTL must be between 1s and 15m")
	}
	now := time.Now().UTC()
	if i.Now != nil {
		now = i.Now().UTC()
	}
	if binding.Action == "" {
		binding.Action = string(decision.ActionType)
	}
	if binding.Domain == "" || binding.ResourceID == "" || binding.ActorIdentityID == "" || binding.VehicleID == "" || binding.GatewayID == "" {
		return protocol.AuthorityPermit{}, errors.New("permit issuer: binding context is incomplete")
	}
	recordSnapshot := protocol.AuthoritySnapshotRecord{
		SnapshotID: snapshot.SnapshotID, OperationID: snapshot.OperationID,
		ControlDigest: snapshot.ControlDigest, IdentityDigest: snapshot.IdentityDigest,
		BindingRoot: snapshot.BindingRoot, EligibilityDigest: snapshot.EligibilityDigest,
		CapabilityDigest: snapshot.CapabilityDigest, TrustDigest: snapshot.TrustDigest,
		RiskDigest: snapshot.RiskDigest, PolicyVersion: snapshot.PolicyVersion,
		Decision: snapshot.Decision, ReasonRoot: snapshot.ReasonRoot, SnapshotDigest: snapshot.SnapshotDigest,
		CreatedAt: now.Unix(),
	}
	recordDecision := protocol.AuthorizationDecisionRecord{
		DecisionID: decision.DecisionID, OperationID: decision.OperationID,
		ActionType: string(decision.ActionType), Decision: string(decision.Decision),
		ReasonCodes: reasonStrings(decision.ReasonCodes), Restrictions: append([]string(nil), decision.Restrictions...),
		ControlStateRef: decision.ControlStateRef, IdentityRef: decision.IdentityRef,
		BindingRefs: append([]string(nil), decision.BindingRefs...), EligibilityRef: decision.EligibilityRef,
		CapabilityRef: decision.CapabilityRef, TrustRef: decision.TrustRef, RiskRef: decision.RiskRef,
		AuthoritySnapshotDigest: decision.AuthoritySnapshotDigest, PolicyVersion: decision.PolicyVersion,
		CreatedAt: now.Unix(),
	}
	p, err := protocol.NewPermitFromRM2(recordSnapshot, recordDecision, protocol.PermitContext{
		PermitID: binding.PermitID, ActorIdentityID: binding.ActorIdentityID, VehicleID: binding.VehicleID,
		GatewayID: binding.GatewayID, Domain: binding.Domain, Action: binding.Action, ResourceID: binding.ResourceID,
		BindingVersions: append([]string(nil), binding.BindingVersions...), EligibilityVersion: binding.EligibilityVersion,
		KeyStateSequence: binding.KeyStateSequence, CapabilityEpoch: binding.CapabilityEpoch,
		IssuedAt: now.Unix(), ExpiresAt: now.Add(i.TTL).Unix(), SignerKeyID: i.SignerKeyID,
	})
	if err != nil {
		return protocol.AuthorityPermit{}, fmt.Errorf("permit issuer: map RM2 decision: %w", err)
	}
	if err := p.Sign(i.PrivateKey); err != nil {
		return protocol.AuthorityPermit{}, fmt.Errorf("permit issuer: sign: %w", err)
	}
	return p, nil
}

func reasonStrings(values []authorization.ReasonCode) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		out = append(out, string(value))
	}
	return out
}
