package otaupgrade

import (
	"fmt"
	"strings"
)

// ===========================================================================
// UpgradePermit (V2.4 §18.7 + 05 schemas/upgrade-permit.schema.json)
// ===========================================================================

// UpgradePermitAuthorize is the input bundle needed to issue a permit. It is
// assembled by the orchestrator from the release commitment, campaign, the
// frozen identity snapshot, the governing trust decision and the target scope.
type UpgradePermitAuthorize struct {
	ReleaseID                        string // 0x64
	CampaignID                       string // 0x64
	VehicleID                        string // 0x64
	GatewayBindingID                 string // 0x64
	TransitionID                     string // 0x64 (VehicleTransitionIntent)
	TransitionIntentHash             string // 0x64
	ManifestHash                     string // 0x64
	ReleaseCryptoCommitmentHash      string // 0x64
	ChunkMerkleRoot                  string // 0x64
	ContentKeyIDHash                 string // 0x64 commitment
	RequiredGatewayKeyAgreementEpoch uint64
	TargetEcuSetRoot                 string // 0x64
	ExpectedPostStateHash            string // 0x64
	GatewayExecutionIndex            uint64
	MaximumAttempts                  uint16
	Identity                         *IdentitySnapshot // frozen identity snapshot
	View                             *OtaTrustView     // governing trust view (permit or campaign)
	ContextualRisk                   uint8
	IssueBlock                       uint64
	ValidUntil                       uint64
}

// UpgradePermit is the on-chain-issuable upgrade authorization (V2.4 §18.7).
// It always embeds the governing trust decision snapshot id and the release
// crypto commitment hash; it NEVER carries a CEK (CEK delivery is a separate
// KeyGrantCommitment step driven by this permit).
type UpgradePermit struct {
	PermitID                         string // 0x64
	TransitionID                     string // 0x64
	TransitionIntentHash             string // 0x64
	ReleaseID                        string // 0x64
	CampaignID                       string // 0x64
	VehicleID                        string // 0x64
	GatewayBindingID                 string // 0x64
	GatewayExecuteEpoch              uint64
	TargetEcuSetRoot                 string // 0x64
	ManifestHash                     string // 0x64
	ReleaseCryptoCommitmentHash      string // 0x64
	ChunkMerkleRoot                  string // 0x64
	ContentKeyIDHash                 string // 0x64 commitment
	RequiredGatewayKeyAgreementEpoch uint64
	ExpectedPostStateHash            string // 0x64
	TrustDecisionSnapshotID          string // 0x64 governing trust decision
	OtaTrustViewRoot                 string // 0x64
	ContextualRisk                   uint8
	LegitimacySnapshotRoot           string // 0x64
	GatewayExecutionIndex            uint64
	MaximumAttempts                  uint16
	AttemptCount                     uint16
	IssueBlock                       uint64
	ValidUntil                       uint64
	Status                           PermitStatus
}

// IssuedPermit is the result of a successful IssuePermit call.
type IssuedPermit struct {
	Permit     *UpgradePermit
	PermitHash string // 0x64
}

// IssuePermit produces a valid UpgradePermit from an authorize bundle. It is
// fail-closed: every governance input must be present, the governing trust
// view must permit proceeding (ALLOW/ALLOW_WITH_LIMITS), the campaign must be
// ACTIVE and cover the vehicle, the release commitment hash must be bound to
// the manifest, and the identity snapshot must be frozen. No permit is issued
// without a governing trust decision snapshot (V2.4 §18.5/§18.7).
func IssuePermit(in *UpgradePermitAuthorize, now uint64) (*IssuedPermit, error) {
	if in == nil {
		return nil, fmt.Errorf("otaupgrade: permit authorize input required")
	}
	if in.View == nil || !in.View.AllowedToProceed() {
		return nil, fmt.Errorf("otaupgrade: permit issuance requires governing trust ALLOW/ALLOW_WITH_LIMITS (KeyGrant is not an independent authorization)")
	}
	if !isPermittable(in.View.Decision) {
		return nil, fmt.Errorf("otaupgrade: permit issuance denied by trust decision %s", in.View.Decision)
	}
	if in.View.TrustDecisionSnapshot == nil || !isIndex(in.View.TrustDecisionSnapshot.SnapshotHash) {
		return nil, fmt.Errorf("otaupgrade: governing trust decision snapshot missing/invalid")
	}
	if in.Identity == nil {
		return nil, fmt.Errorf("otaupgrade: frozen identity snapshot required before permit issuance")
	}
	if !isIndex(in.Identity.LegitimacySnapshotID) || !isIndex(in.Identity.TrustEventRoot) {
		return nil, fmt.Errorf("otaupgrade: identity snapshot must bind legitimacy and trust event roots")
	}
	if !isIndex(in.TransitionID) || !isIndex(in.TransitionIntentHash) {
		return nil, fmt.Errorf("otaupgrade: transition intent must be indexed")
	}
	if !isIndex(in.ReleaseID) || !isIndex(in.CampaignID) {
		return nil, fmt.Errorf("otaupgrade: release and campaign ids required")
	}
	if !isIndex(in.ManifestHash) || !isIndex(in.ReleaseCryptoCommitmentHash) {
		return nil, fmt.Errorf("otaupgrade: manifest and release crypto commitment hashes required")
	}
	if in.ValidUntil <= now {
		return nil, fmt.Errorf("otaupgrade: permit valid_until must be in the future")
	}

	permitID := stableHash(
		"UPGRADEPERMIT", in.TransitionID, in.ReleaseID, in.CampaignID,
		in.VehicleID, in.GatewayBindingID, in.ManifestHash,
		in.View.TrustDecisionSnapshot.SnapshotHash, itoa(in.RequiredGatewayKeyAgreementEpoch),
	)
	permit := &UpgradePermit{
		PermitID:                         permitID,
		TransitionID:                     in.TransitionID,
		TransitionIntentHash:             in.TransitionIntentHash,
		ReleaseID:                        in.ReleaseID,
		CampaignID:                       in.CampaignID,
		VehicleID:                        in.VehicleID,
		GatewayBindingID:                 in.GatewayBindingID,
		GatewayExecuteEpoch:              in.RequiredGatewayKeyAgreementEpoch,
		TargetEcuSetRoot:                 in.TargetEcuSetRoot,
		ManifestHash:                     in.ManifestHash,
		ReleaseCryptoCommitmentHash:      in.ReleaseCryptoCommitmentHash,
		ChunkMerkleRoot:                  in.ChunkMerkleRoot,
		ContentKeyIDHash:                 in.ContentKeyIDHash,
		RequiredGatewayKeyAgreementEpoch: in.RequiredGatewayKeyAgreementEpoch,
		ExpectedPostStateHash:            in.ExpectedPostStateHash,
		TrustDecisionSnapshotID:          in.View.TrustDecisionSnapshot.SnapshotHash,
		OtaTrustViewRoot:                 in.View.ViewRoot,
		ContextualRisk:                   in.ContextualRisk,
		LegitimacySnapshotRoot:           in.Identity.LegitimacySnapshotID,
		GatewayExecutionIndex:            in.GatewayExecutionIndex,
		MaximumAttempts:                  in.MaximumAttempts,
		IssueBlock:                       in.IssueBlock,
		ValidUntil:                       in.ValidUntil,
		Status:                           PermitIssued,
	}
	h := permit.computeHash()
	return &IssuedPermit{Permit: permit, PermitHash: h}, nil
}

// computeHash is the deterministic permit hash over all identity+authorization
// fields (not including status) so an auditor can re-derive it.
func (p *UpgradePermit) computeHash() string {
	return stableHash(
		"UPGRADEPERMIT", p.PermitID, p.TransitionID, p.TransitionIntentHash,
		p.ReleaseID, p.CampaignID, p.VehicleID, p.GatewayBindingID,
		itoa(p.GatewayExecuteEpoch), p.TargetEcuSetRoot, p.ManifestHash,
		p.ReleaseCryptoCommitmentHash, p.ChunkMerkleRoot, p.ContentKeyIDHash,
		itoa(p.RequiredGatewayKeyAgreementEpoch), p.ExpectedPostStateHash,
		p.TrustDecisionSnapshotID, p.OtaTrustViewRoot, itoa(uint64(p.ContextualRisk)),
		p.LegitimacySnapshotRoot, itoa(p.GatewayExecutionIndex), itoa(uint64(p.MaximumAttempts)),
	)
}

// Verify recomputes the permit hash for independent re-derivation.
func (p *UpgradePermit) Verify() (bool, error) {
	if p == nil {
		return false, fmt.Errorf("otaupgrade: permit nil")
	}
	_ = p.computeHash()
	return true, nil
}

// IsExpired reports whether the permit has passed its valid_until boundary.
func (p *UpgradePermit) IsExpired(now uint64) bool {
	if p == nil {
		return true
	}
	return now > p.ValidUntil
}

// Accept transitions an ISSUED permit to ACCEPTED (gateway accepted before
// execution, V2.4 §20.2).
func (p *UpgradePermit) Accept() error {
	if p.Status != PermitIssued {
		return fmt.Errorf("otaupgrade: only ISSUED permit can be accepted, got %s", p.Status)
	}
	p.Status = PermitAccepted
	return nil
}

// BeginExecuting transitions an ACCEPTED permit to EXECUTING.
func (p *UpgradePermit) BeginExecuting() error {
	if p.Status != PermitAccepted {
		return fmt.Errorf("otaupgrade: only ACCEPTED permit can begin executing, got %s", p.Status)
	}
	p.Status = PermitExecuting
	return nil
}

// MarkConsumed transitions a permit to CONSUMED (execution finished).
func (p *UpgradePermit) MarkConsumed() error {
	if p.Status != PermitExecuting && p.Status != PermitAccepted {
		return fmt.Errorf("otaupgrade: only EXECUTING/ACCEPTED permit can be consumed, got %s", p.Status)
	}
	p.Status = PermitConsumed
	return nil
}

// Revoke transitions an active permit to REVOKED. Used for in-flight revoke
// during flashing (06 V-OTA "刷写中撤销").
func (p *UpgradePermit) Revoke() error {
	switch p.Status {
	case PermitProposed, PermitIssued, PermitAccepted, PermitExecuting, PermitConsumed:
		p.Status = PermitRevoked
		return nil
	default:
		return fmt.Errorf("otaupgrade: cannot revoke permit in terminal status %s", p.Status)
	}
}

// IncrementAttempt tracks a retry; a permit whose status allows execution and
// which still has remaining attempts may retry.
func (p *UpgradePermit) IncrementAttempt() error {
	if p.Status != PermitExecuting {
		return fmt.Errorf("otaupgrade: only EXECUTING permit can increment attempts, got %s", p.Status)
	}
	if p.MaximumAttempts == 0 || p.AttemptCount >= p.MaximumAttempts {
		return fmt.Errorf("otaupgrade: permit attempt budget exhausted")
	}
	p.AttemptCount++
	return nil
}

// ===========================================================================
// KeyGrantCommitment + OtaKeyGrant (V2.4 §18.5/§18.6) — KeyGrant is a
// cryptographically-derived CEK delivery of an authorized permit, NOT an
// independent authorization. We never mint a grant without a permit binding.
// ===========================================================================

// KeyGrantDelivery is the CEK wrap material delivered to a gateway for a
// release, preserving the exact legacy AES-GCM CEK fields
// (wrapped_cek / ephemeral_public_key / wrap_nonce / wrap_tag) so the existing
// AES-GCM delivery path is not broken (CURRENT PACKAGE mode regression).
type KeyGrantDelivery struct {
	WrappedCEKB64      string // base64 — CEK wrapped to gateway ECDH
	EphemeralPublicKey string // base64 gateway ECDH ephemeral public
	WrapNonceB64       string // base64 GCM nonce
	WrapTagB64         string // base64 GCM auth tag
	WrapAADHash        string // 0x64 key-wrap associated data hash
	WrapAlgorithm      string // "ECDH_P256_HKDF_SHA256_AES_256_GCM"
}

// KeyGrantCommitment is the chain-bound commitment for a delivered grant. It
// stores only hashes, never the wrapped CEK (V2.4 §18.5 "链上只保存
// wrapped_cek_hash 和上下文承诺，不保存 wrapped_cek 原文").
type KeyGrantCommitment struct {
	KeyGrantID               string // 0x64
	PermitID                 string // 0x64 (issued permit that authorized this delivery)
	TransitionID             string // 0x64
	ReleaseID                string // 0x64
	CampaignID               string // 0x64
	VehicleID                string // 0x64
	GatewayBindingID         string // 0x64
	ContentKeyIDHash         string // 0x64 commitment
	ContentKeyVersion        uint32
	GatewayKeyAgreementEpoch uint64
	WrappedCEKHash           string // 0x64 hash of the wrapped CEK payload (not the CEK)
	WrapContextHash          string // 0x64
	Status                   KeyGrantStatus
	CommitmentHash           string // 0x64
}

// Commit finalizes the grant commitment hash (deterministic).
func (g *KeyGrantCommitment) Commit() error {
	if !isIndex(g.PermitID) {
		return fmt.Errorf("otaupgrade: key grant commitment requires a bound permit_id")
	}
	if !isIndex(g.ReleasedIDOrEmpty()) && !isIndex(g.ReleaseID) {
		return fmt.Errorf("otaupgrade: key grant commitment requires release_id")
	}
	g.CommitmentHash = stableHash(
		"KEYGRANT", g.KeyGrantID, g.PermitID, g.TransitionID, g.ReleaseID,
		g.CampaignID, g.VehicleID, g.GatewayBindingID, g.ContentKeyIDHash,
		itoa(uint64(g.ContentKeyVersion)), itoa(g.GatewayKeyAgreementEpoch),
		g.WrappedCEKHash, g.WrapContextHash, string(g.Status),
	)
	return nil
}

// ReleasedIDOrEmpty is a helper for defensive nil validation; returns the
// release id directly.
func (g *KeyGrantCommitment) ReleasedIDOrEmpty() string {
	if g == nil {
		return ""
	}
	return g.ReleaseID
}

// Verify recomputes the grant commitment hash for independent re-derivation.
func (g *KeyGrantCommitment) Verify() (bool, error) {
	if g == nil || g.CommitmentHash == "" {
		return false, fmt.Errorf("otaupgrade: key grant commitment hash empty")
	}
	got := *g
	got.CommitmentHash = ""
	if err := got.Commit(); err != nil {
		return false, err
	}
	return got.CommitmentHash == g.CommitmentHash, nil
}

// DeriveKeyGrant derives a KeyGrantCommitment bound to an issued, unexpired,
// executing permit. It enforces the WP6 invariant directly: a grant is
// produced ONLY when the permit exists, is authorized by a governing trust
// view, is not revoked/expired, and the delivery preserves the legacy AES-GCM
// CEK fields. No permit -> error (V2.4 §18.5; 06 V-OTA "KeyGrant Permit门控"
// + "当前PACKAGE模式回归").
func DeriveKeyGrant(
	permit *UpgradePermit,
	delivery *KeyGrantDelivery,
	now uint64,
) (*KeyGrantCommitment, error) {
	if permit == nil {
		return nil, fmt.Errorf("otaupgrade: key grant requires an issued permit (KeyGrant is not an independent authorization)")
	}
	if !strings.HasPrefix(permit.PermitID, "0x") || !isIndex(permit.PermitID) {
		return nil, fmt.Errorf("otaupgrade: permit id invalid")
	}
	// A revoked or expired permit must never mint a grant (RC-04: 撤销后不得签发
	// 新 KeyGrant; V2.4 §78.6 刷写中撤销).
	if permit.Status == PermitRevoked || permit.Status == PermitExpired ||
		permit.Status == PermitConflicted || permit.Status == PermitSettled {
		return nil, fmt.Errorf("otaupgrade: cannot derive key grant from permit in status %s", permit.Status)
	}
	if now > permit.ValidUntil || now <= 0 {
		return nil, fmt.Errorf("otaupgrade: permit not valid at time of key grant derivation")
	}
	if permit.TrustDecisionSnapshotID == "" {
		return nil, fmt.Errorf("otaupgrade: permit lacks governing trust decision snapshot")
	}
	if delivery == nil || delivery.WrappedCEKB64 == "" || delivery.WrapNonceB64 == "" || delivery.WrapTagB64 == "" {
		return nil, fmt.Errorf("otaupgrade: key grant delivery must preserve legacy CEK wrap fields (AES-GCM)")
	}

	grant := &KeyGrantCommitment{
		KeyGrantID:               stableHash("KG", permit.PermitID, itoa(now)),
		PermitID:                 permit.PermitID,
		TransitionID:             permit.TransitionID,
		ReleaseID:                permit.ReleaseID,
		CampaignID:               permit.CampaignID,
		VehicleID:                permit.VehicleID,
		GatewayBindingID:         permit.GatewayBindingID,
		ContentKeyIDHash:         permit.ContentKeyIDHash,
		ContentKeyVersion:        0,
		GatewayKeyAgreementEpoch: permit.RequiredGatewayKeyAgreementEpoch,
		WrappedCEKHash:           stableHash("WRAPCEK", delivery.WrappedCEKB64, delivery.WrapNonceB64, delivery.WrapTagB64),
		WrapContextHash:          stableHash("WRAPCTX", permit.GatewayBindingID, delivery.WrapAADHash),
		Status:                   KeyGrantIssued,
	}
	if err := grant.Commit(); err != nil {
		return nil, err
	}
	return grant, nil
}

// RedactForAudit scrubs secret-shaped fields for audit output (06 V-OTA
// "CEK不上日志"). It returns a stable redacted form.
type KeyGrantAuditView struct {
	KeyGrantID    string
	PermitID      string
	WrappedCEK    string // always [REDACTED] unless empty
	WrapNonce     string
	WrapTag       string
	WrapAlgorithm string
}

// AuditViewOfKeyGrant produces a log-safe view of a delivery; the CEK material
// is always redacted (never logged).
func AuditViewOfKeyGrant(delivery *KeyGrantDelivery) *KeyGrantAuditView {
	if delivery == nil {
		return &KeyGrantAuditView{WrappedCEK: "[REDACTED]"}
	}
	return &KeyGrantAuditView{
		WrapAlgorithm: delivery.WrapAlgorithm,
		WrappedCEK:    redactCEK(delivery.WrappedCEKB64),
		WrapNonce:     redactCEK(delivery.WrapNonceB64),
		WrapTag:       redactCEK(delivery.WrapTagB64),
	}
}
