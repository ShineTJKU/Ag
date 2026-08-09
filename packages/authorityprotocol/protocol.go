// Package authorityprotocol contains the stable, vehicle-facing AegisTrust
// Gateway V2 protocol types. It deliberately does not implement Cloud
// Authority or any business-domain policy.
package authorityprotocol

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/asn1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	"aegisdrive/canonical"
)

const (
	ProtocolVersion = "gateway-v2"
	AlgorithmP256   = "ECDSA_P256"

	DomainOTA        = canonical.OperationDomainOTA
	DomainDigitalKey = canonical.OperationDomainDigitalKey
	DomainV2X        = canonical.OperationDomainV2X
)

// SignedOperationEnvelope aliases the canonical signing contract. Keeping the
// canonical implementation in one package prevents protocol drift between
// Cloud, Gateway, and future adapters.
type SignedOperationEnvelope = canonical.SignedOperationEnvelope

func NewEnvelope() SignedOperationEnvelope {
	return SignedOperationEnvelope{ProtocolVersion: canonical.OperationProtocolVersion, Algorithm: canonical.OperationAlgoECDSAP256}
}

func PayloadDigest(payload any) (string, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("payload digest: %w", err)
	}
	h := sha256.Sum256(b)
	return "0x" + hex.EncodeToString(h[:]), nil
}

// DigestText is the RM2 component-digest profile used by authority snapshots
// (0x-prefixed SHA-256 over the tagged text representation).
func DigestText(value string) string {
	sum := sha256.Sum256([]byte(value))
	return "0x" + hex.EncodeToString(sum[:])
}

// ReasonRootFromCodes reproduces RM2 BuildAuthoritySnapshot's reason-root
// rule, including sorted reason vocabulary.
func ReasonRootFromCodes(codes []string) string {
	ordered := append([]string(nil), codes...)
	sort.Strings(ordered)
	return DigestText("reasons:" + strings.Join(ordered, ","))
}

// AuthorityPermit is a short-lived Cloud authorization snapshot. The Gateway
// may verify and consume it, but never mint or broaden it.
type AuthorityPermit struct {
	PermitID                string   `json:"permit_id"`
	OperationID             string   `json:"operation_id"`
	DecisionID              string   `json:"decision_id"`
	AuthoritySnapshotID     string   `json:"authority_snapshot_id,omitempty"`
	AuthoritySnapshotDigest string   `json:"authority_snapshot_digest"`
	ActorIdentityID         string   `json:"actor_identity_id"`
	VehicleID               string   `json:"vehicle_id"`
	GatewayID               string   `json:"gateway_id"`
	Domain                  string   `json:"domain"`
	Action                  string   `json:"action_type"`
	ResourceID              string   `json:"resource_id"`
	ControlStateDigest      string   `json:"control_state_digest"`
	KeyStateSequence        int64    `json:"key_state_sequence"`
	BindingVersions         []string `json:"binding_versions"`
	EligibilityVersion      string   `json:"eligibility_version"`
	CapabilityEpoch         int64    `json:"capability_epoch"`
	TrustRef                string   `json:"trust_ref"`
	RiskRef                 string   `json:"risk_ref"`
	Decision                string   `json:"decision,omitempty"`
	ReasonCodes             []string `json:"reason_codes,omitempty"`
	Restrictions            []string `json:"restrictions"`
	IssuedAt                int64    `json:"issued_at"`
	ExpiresAt               int64    `json:"expires_at"`
	PolicyVersion           string   `json:"policy_version"`
	SignerKeyID             string   `json:"signer_key_id"`
	Signature               []byte   `json:"signature,omitempty"`
}

// AuthoritySnapshotRecord mirrors the RM2-04P authority_snapshots row without
// importing Cloud internal packages. It is the compatibility boundary between
// Cloud AuthorityRuntime and the vehicle-facing permit adapter.
type AuthoritySnapshotRecord struct {
	SnapshotID        string `json:"snapshot_id"`
	OperationID       string `json:"operation_id"`
	ControlDigest     string `json:"control_digest"`
	IdentityDigest    string `json:"identity_digest"`
	BindingRoot       string `json:"binding_root"`
	EligibilityDigest string `json:"eligibility_digest"`
	CapabilityDigest  string `json:"capability_digest"`
	TrustDigest       string `json:"trust_digest"`
	RiskDigest        string `json:"risk_digest"`
	PolicyVersion     string `json:"policy_version"`
	Decision          string `json:"decision"`
	ReasonRoot        string `json:"reason_root"`
	SnapshotDigest    string `json:"snapshot_digest"`
	CreatedAt         int64  `json:"created_at"`
}

// AuthorizationDecisionRecord mirrors the RM2-04P
// authorization_decisions row plus its typed decision JSON fields. The flat
// reference fields match TypedAuthorizationDecision exactly; this keeps the
// Cloud→Gateway adapter explicit and prevents a second vocabulary.
type AuthorizationDecisionRecord struct {
	DecisionID              string   `json:"decision_id"`
	OperationID             string   `json:"operation_id"`
	ActionType              string   `json:"action_type"`
	Decision                string   `json:"decision"`
	ReasonCodes             []string `json:"reason_codes,omitempty"`
	Restrictions            []string `json:"restrictions,omitempty"`
	ControlStateRef         string   `json:"control_state_ref,omitempty"`
	IdentityRef             string   `json:"identity_ref,omitempty"`
	BindingRefs             []string `json:"binding_refs,omitempty"`
	EligibilityRef          string   `json:"eligibility_ref,omitempty"`
	CapabilityRef           string   `json:"capability_ref,omitempty"`
	TrustRef                string   `json:"trust_ref,omitempty"`
	RiskRef                 string   `json:"risk_ref,omitempty"`
	AuthoritySnapshotDigest string   `json:"authority_snapshot_digest,omitempty"`
	PolicyVersion           string   `json:"policy_version"`
	CreatedAt               int64    `json:"created_at"`
}

// PermitContext contains the vehicle/gateway binding that RM2 does not store
// on the authority snapshot row. It is supplied by the Cloud permit issuer.
type PermitContext struct {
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
	IssuedAt           int64
	ExpiresAt          int64
	SignerKeyID        string
}

func (s AuthoritySnapshotRecord) Validate() error {
	if s.SnapshotID == "" || s.OperationID == "" || s.SnapshotDigest == "" {
		return errors.New("authority snapshot: snapshot_id, operation_id, snapshot_digest are required")
	}
	if s.PolicyVersion == "" || s.Decision == "" {
		return errors.New("authority snapshot: policy_version and decision are required")
	}
	if s.ReasonRoot == "" {
		return errors.New("authority snapshot: reason_root is required")
	}
	return nil
}

func (d AuthorizationDecisionRecord) Validate() error {
	if d.DecisionID == "" || d.OperationID == "" || d.ActionType == "" || d.Decision == "" {
		return errors.New("authorization decision: decision_id, operation_id, action_type, decision are required")
	}
	if d.PolicyVersion == "" {
		return errors.New("authorization decision: policy_version is required")
	}
	return nil
}

// NewPermitFromRM2 is the only supported conversion from a Cloud authority
// decision to a vehicle permit. It verifies that the decision and snapshot
// point at the same operation and digest before copying the stable refs.
func NewPermitFromRM2(snapshot AuthoritySnapshotRecord, decision AuthorizationDecisionRecord, ctx PermitContext) (AuthorityPermit, error) {
	if err := snapshot.Validate(); err != nil {
		return AuthorityPermit{}, err
	}
	if err := decision.Validate(); err != nil {
		return AuthorityPermit{}, err
	}
	if snapshot.OperationID != decision.OperationID {
		return AuthorityPermit{}, errors.New("authority permit: snapshot/decision operation mismatch")
	}
	if snapshot.Decision != decision.Decision {
		return AuthorityPermit{}, errors.New("authority permit: snapshot/decision outcome mismatch")
	}
	if decision.PolicyVersion != "" && snapshot.PolicyVersion != decision.PolicyVersion {
		return AuthorityPermit{}, errors.New("authority permit: snapshot/decision policy mismatch")
	}
	if decision.AuthoritySnapshotDigest != "" && decision.AuthoritySnapshotDigest != snapshot.SnapshotDigest {
		return AuthorityPermit{}, errors.New("authority permit: snapshot digest mismatch")
	}
	if snapshot.ReasonRoot != ReasonRootFromCodes(decision.ReasonCodes) {
		return AuthorityPermit{}, errors.New("authority permit: snapshot reason root mismatch")
	}
	if decision.Decision != "ALLOW" && decision.Decision != "ALLOW_RESTRICTED" {
		return AuthorityPermit{}, fmt.Errorf("authority permit: decision %q cannot issue a permit", decision.Decision)
	}
	if ctx.Action == "" {
		ctx.Action = decision.ActionType
	}
	if ctx.Action != decision.ActionType {
		return AuthorityPermit{}, errors.New("authority permit: decision/action mismatch")
	}
	if ctx.ActorIdentityID == "" || ctx.VehicleID == "" || ctx.GatewayID == "" || ctx.Domain == "" || ctx.ResourceID == "" {
		return AuthorityPermit{}, errors.New("authority permit: binding context is incomplete")
	}
	if ctx.IssuedAt <= 0 || ctx.ExpiresAt <= ctx.IssuedAt || ctx.SignerKeyID == "" {
		return AuthorityPermit{}, errors.New("authority permit: invalid lifetime or signer")
	}
	p := AuthorityPermit{
		PermitID:                firstNonEmpty(ctx.PermitID, "permit:"+decision.DecisionID),
		OperationID:             snapshot.OperationID,
		DecisionID:              decision.DecisionID,
		AuthoritySnapshotID:     snapshot.SnapshotID,
		AuthoritySnapshotDigest: snapshot.SnapshotDigest,
		ActorIdentityID:         ctx.ActorIdentityID,
		VehicleID:               ctx.VehicleID,
		GatewayID:               ctx.GatewayID,
		Domain:                  ctx.Domain,
		Action:                  ctx.Action,
		ResourceID:              ctx.ResourceID,
		ControlStateDigest:      snapshot.ControlDigest,
		KeyStateSequence:        ctx.KeyStateSequence,
		BindingVersions:         append([]string(nil), ctx.BindingVersions...),
		EligibilityVersion:      ctx.EligibilityVersion,
		CapabilityEpoch:         ctx.CapabilityEpoch,
		TrustRef:                firstNonEmpty(decision.TrustRef, snapshot.TrustDigest),
		RiskRef:                 firstNonEmpty(decision.RiskRef, snapshot.RiskDigest),
		Decision:                decision.Decision,
		ReasonCodes:             append([]string(nil), decision.ReasonCodes...),
		Restrictions:            append([]string(nil), decision.Restrictions...),
		IssuedAt:                ctx.IssuedAt,
		ExpiresAt:               ctx.ExpiresAt,
		PolicyVersion:           firstNonEmpty(decision.PolicyVersion, snapshot.PolicyVersion),
		SignerKeyID:             ctx.SignerKeyID,
	}
	if err := p.Validate(time.Unix(ctx.IssuedAt, 0)); err != nil {
		return AuthorityPermit{}, err
	}
	return p, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func (p AuthorityPermit) Validate(now time.Time) error {
	if p.PermitID == "" || p.OperationID == "" || p.DecisionID == "" {
		return errors.New("permit: permit_id, operation_id, decision_id are required")
	}
	if p.ActorIdentityID == "" || p.VehicleID == "" || p.GatewayID == "" || p.Domain == "" || p.Action == "" {
		return errors.New("permit: actor, vehicle, gateway, domain, and action are required")
	}
	if p.ExpiresAt <= 0 || p.IssuedAt <= 0 || p.ExpiresAt < p.IssuedAt {
		return errors.New("permit: invalid issued_at/expires_at")
	}
	if now.Unix() >= p.ExpiresAt {
		return errors.New("permit: expired")
	}
	if p.KeyStateSequence < 0 || p.CapabilityEpoch < 0 {
		return errors.New("permit: sequence and epoch cannot be negative")
	}
	switch p.Domain {
	case DomainOTA, DomainDigitalKey, DomainV2X:
	default:
		return fmt.Errorf("permit: unsupported domain %q", p.Domain)
	}
	if p.SignerKeyID == "" {
		return errors.New("permit: signer_key_id is required")
	}
	if p.AuthoritySnapshotDigest == "" {
		return errors.New("permit: authority_snapshot_digest is required")
	}
	if p.PolicyVersion == "" {
		return errors.New("permit: policy_version is required")
	}
	if p.Decision != "" && p.Decision != "ALLOW" && p.Decision != "ALLOW_RESTRICTED" {
		return fmt.Errorf("permit: non-issuing decision %q", p.Decision)
	}
	return nil
}

func (p AuthorityPermit) canonicalBytes() ([]byte, error) {
	if err := p.Validate(time.Unix(p.IssuedAt, 0)); err != nil {
		// Validate with the permit's own issued time so an expired permit can
		// still be serialized for audit/rejection without being re-signed.
		if !strings.Contains(err.Error(), "expired") {
			return nil, err
		}
	}
	fields := map[string][]byte{
		"permit_id":                 canonical.EncodeText(p.PermitID),
		"operation_id":              canonical.EncodeText(p.OperationID),
		"decision_id":               canonical.EncodeText(p.DecisionID),
		"authority_snapshot_digest": canonical.EncodeText(p.AuthoritySnapshotDigest),
		"actor_identity_id":         canonical.EncodeText(p.ActorIdentityID),
		"vehicle_id":                canonical.EncodeText(p.VehicleID),
		"gateway_id":                canonical.EncodeText(p.GatewayID),
		"domain":                    canonical.EncodeText(p.Domain),
		"action_type":               canonical.EncodeText(p.Action),
		"resource_id":               canonical.EncodeText(p.ResourceID),
		"control_state_digest":      canonical.EncodeText(p.ControlStateDigest),
		"key_state_sequence":        canonical.EncodeUint(uint64(p.KeyStateSequence)),
		"binding_versions":          encodeTextArray(p.BindingVersions),
		"eligibility_version":       canonical.EncodeText(p.EligibilityVersion),
		"capability_epoch":          canonical.EncodeUint(uint64(p.CapabilityEpoch)),
		"trust_ref":                 canonical.EncodeText(p.TrustRef),
		"risk_ref":                  canonical.EncodeText(p.RiskRef),
		"restrictions":              encodeTextArray(p.Restrictions),
		"issued_at":                 canonical.EncodeUint(uint64(p.IssuedAt)),
		"expires_at":                canonical.EncodeUint(uint64(p.ExpiresAt)),
		"policy_version":            canonical.EncodeText(p.PolicyVersion),
		"signer_key_id":             canonical.EncodeText(p.SignerKeyID),
	}
	if p.AuthoritySnapshotID != "" {
		fields["authority_snapshot_id"] = canonical.EncodeText(p.AuthoritySnapshotID)
	}
	if p.Decision != "" {
		fields["decision"] = canonical.EncodeText(p.Decision)
	}
	if len(p.ReasonCodes) > 0 {
		fields["reason_codes"] = encodeTextArray(p.ReasonCodes)
	}
	return canonical.Object(fields), nil
}

func encodeTextArray(values []string) []byte {
	if values == nil {
		values = []string{}
	}
	var out bytes.Buffer
	out.Write(canonical.EncodeArray(len(values)))
	for _, value := range values {
		out.Write(canonical.EncodeText(value))
	}
	return out.Bytes()
}

func (p AuthorityPermit) digest() ([]byte, error) {
	b, err := p.canonicalBytes()
	if err != nil {
		return nil, err
	}
	h := sha256.Sum256(append([]byte("AEGIS:AUTHORITY-PERMIT:v1\x00"), b...))
	return h[:], nil
}

func (p *AuthorityPermit) Sign(priv *ecdsa.PrivateKey) error {
	if priv == nil || priv.Curve != elliptic.P256() {
		return errors.New("permit: P-256 private key required")
	}
	h, err := p.digest()
	if err != nil {
		return err
	}
	r, s, err := ecdsa.Sign(rand.Reader, priv, h)
	if err != nil {
		return fmt.Errorf("permit: sign: %w", err)
	}
	if s.Cmp(new(big.Int).Rsh(priv.Curve.Params().N, 1)) > 0 {
		s.Sub(priv.Curve.Params().N, s)
	}
	p.Signature, err = asn1.Marshal(struct{ R, S *big.Int }{r, s})
	return err
}

func (p AuthorityPermit) Verify(pub *ecdsa.PublicKey, now time.Time) error {
	if pub == nil || pub.Curve != elliptic.P256() {
		return errors.New("permit: P-256 public key required")
	}
	if err := p.Validate(now); err != nil {
		return err
	}
	if len(p.Signature) == 0 {
		return errors.New("permit: missing signature")
	}
	var sig struct{ R, S *big.Int }
	if _, err := asn1.Unmarshal(p.Signature, &sig); err != nil || sig.R == nil || sig.S == nil {
		return errors.New("permit: malformed signature")
	}
	if sig.R.Sign() <= 0 || sig.S.Sign() <= 0 || sig.S.Cmp(new(big.Int).Rsh(pub.Curve.Params().N, 1)) > 0 {
		return errors.New("permit: invalid or high-S signature")
	}
	h, err := p.digest()
	if err != nil {
		return err
	}
	if !ecdsa.Verify(pub, h, sig.R, sig.S) {
		return errors.New("permit: signature verification failed")
	}
	return nil
}

type OperationState string

const (
	StateReceived          OperationState = "RECEIVED"
	StateAuthorizing       OperationState = "AUTHORIZING"
	StateAuthorized        OperationState = "AUTHORIZED"
	StateDenied            OperationState = "DENIED"
	StateBlocked           OperationState = "BLOCKED"
	StateFrozen            OperationState = "FROZEN"
	StateAcceptRecheck     OperationState = "ACCEPT_RECHECK"
	StateAccepted          OperationState = "ACCEPTED"
	StateExecuting         OperationState = "EXECUTING"
	StateExecuted          OperationState = "EXECUTED"
	StateFailed            OperationState = "FAILED"
	StateEvidenced         OperationState = "EVIDENCED"
	StateUploadPending     OperationState = "UPLOAD_PENDING"
	StateUploaded          OperationState = "UPLOADED"
	StateAnchorPending     OperationState = "ANCHOR_PENDING"
	StateAnchored          OperationState = "ANCHORED"
	StateSettlementPending OperationState = "SETTLEMENT_PENDING"
	StateSettled           OperationState = "SETTLED"
	StateTransitionPending OperationState = "TRANSITION_PENDING"
	StateTransitioned      OperationState = "TRANSITIONED"
	StateCompleted         OperationState = "COMPLETED"
)

var transitions = map[OperationState]map[OperationState]struct{}{
	StateReceived:          {StateAuthorizing: {}},
	StateAuthorizing:       {StateAuthorized: {}, StateDenied: {}, StateBlocked: {}, StateFrozen: {}},
	StateAuthorized:        {StateAcceptRecheck: {}},
	StateAcceptRecheck:     {StateAccepted: {}, StateDenied: {}, StateBlocked: {}},
	StateAccepted:          {StateExecuting: {}},
	StateExecuting:         {StateExecuted: {}, StateFailed: {}},
	StateExecuted:          {StateEvidenced: {}},
	StateEvidenced:         {StateUploadPending: {}},
	StateUploadPending:     {StateUploaded: {}},
	StateUploaded:          {StateAnchorPending: {}},
	StateAnchorPending:     {StateAnchored: {}},
	StateAnchored:          {StateSettlementPending: {}},
	StateSettlementPending: {StateSettled: {}},
	StateSettled:           {StateTransitionPending: {}},
	StateTransitionPending: {StateTransitioned: {}},
	StateTransitioned:      {StateCompleted: {}},
}

func CanTransition(from, to OperationState) bool {
	_, ok := transitions[from][to]
	return ok
}

func ValidateTransition(from, to OperationState) error {
	if !CanTransition(from, to) {
		return fmt.Errorf("operation: illegal transition %s -> %s", from, to)
	}
	return nil
}

type PresentationSnapshot struct {
	OperationID      string                 `json:"operation_id"`
	Domain           string                 `json:"domain"`
	Action           string                 `json:"action"`
	Phase            OperationState         `json:"phase"`
	Decision         string                 `json:"decision"`
	ReasonCodes      []string               `json:"reason_codes"`
	VehicleState     map[string]string      `json:"vehicle_state"`
	GatewayState     string                 `json:"gateway_state"`
	AuthorityRefs    map[string]string      `json:"authority_refs"`
	ExecutionResult  map[string]interface{} `json:"execution_result"`
	EvidenceStatus   string                 `json:"evidence_status"`
	AnchorStatus     string                 `json:"anchor_status"`
	SettlementStatus string                 `json:"settlement_status"`
	TransitionStatus string                 `json:"transition_status"`
	Source           string                 `json:"source"`
	ObservedAt       time.Time              `json:"observed_at"`
	StaleAfter       time.Time              `json:"stale_after"`
}

func (p PresentationSnapshot) Validate() error {
	if p.OperationID == "" || p.Source == "" || p.ObservedAt.IsZero() || p.StaleAfter.Before(p.ObservedAt) {
		return errors.New("presentation: operation_id, source, and valid observed/stale times required")
	}
	if p.Phase == StateCompleted && (p.AnchorStatus != "ANCHORED" || p.SettlementStatus != "SETTLED" || p.TransitionStatus != "TRANSITIONED") {
		return errors.New("presentation: completed requires anchored, settled, and transitioned facts")
	}
	return nil
}

type PresentationEvent struct {
	Sequence   int64                `json:"sequence"`
	Snapshot   PresentationSnapshot `json:"snapshot"`
	OccurredAt time.Time            `json:"occurred_at"`
}
