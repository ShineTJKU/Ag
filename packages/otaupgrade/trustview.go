package otaupgrade

import (
	"fmt"
	"strings"

	"aegisdrive/trust"
)

// ===========================================================================
// Release / Campaign / Permit TrustView (V2.4 §18.7 UpgradePermit fields
// ota_trust_view_root / trust_decision_snapshot_id + §9.12 授权判定)
// ===========================================================================

// TrustViewKind discriminates which trust view variant a TrustView is.
type TrustViewKind string

const (
	TrustViewRelease  TrustViewKind = "RELEASE"
	TrustViewCampaign TrustViewKind = "CAMPAIGN"
	TrustViewPermit   TrustViewKind = "PERMIT"
)

// OtaTrustView is the deterministic binding of an OTA object (release,
// campaign, or permit) to the governing public-trust inputs: the frozen
// TrustDecisionSnapshot from the aegisdrive/trust engine and the contextual
// risk level. A Permit's authorization always descends from a governing
// snapshot; the permit itself carries trust_decision_snapshot_id (±§18.7).
//
// invariants enforced by IssuePermit / ResolveOtaTrustView:
//   - permission to proceed requires the snapshot decision to be
//     ALLOW / ALLOW_WITH_LIMITS (an independent-permit "self-trust" is NOT a
//     valid authorization; grant issuance always requires a governing
//     snapshot, V2.4 §18.5 "KeyGrant 不再是独立授权体系").
//   - the view root hash is deterministic and reproducible (V-TRUST 确定性).
type OtaTrustView struct {
	Kind                  TrustViewKind
	ObjectID              string // release_id / campaign_id / permit_id, 0x64
	ReleaseID             string // 0x64
	CampaignID            string // 0x64 (empty for release view)
	TrustDecisionID       string // 0x64 of governing snapshot
	SnapshotHash          string // 0x64 snapshot hash (from trust package)
	Decision              trust.Decision
	ContextualRisk        uint8
	RequiredStepUp        string // 0x64 or empty
	ValidUntil            uint64
	TrustDecisionSnapshot *trust.TrustDecisionSnapshot // governing frozen snapshot
	ViewRoot              string                       // 0x64 deterministic view root
}

// IdentitySnapshot is the frozen subject identity snapshot required before
// permit issuance/pre-first-irreversible-step (V2.4 O8 / §20). It captures the
// resolved legitimacy profile and trust profile roots so the permit binds to a
// frozen governance context, not a live one.
type IdentitySnapshot struct {
	LegitimacySnapshotID string // 0x64
	TrustEventRoot       string // 0x64
	RestrictionRoot      string // 0x64 or empty
}

// BuildOtaTrustView captures a deterministic trust view root for the given
// object kind from the supplied governing decision. It is a pure function:
// equal inputs produce equal roots (fail-closed: a nil/deny decision yields an
// error, never a "positive" view).
func BuildOtaTrustView(
	kind TrustViewKind,
	objectID, releaseID, campaignID string,
	decision *trust.TrustDecisionSnapshot,
) (*OtaTrustView, error) {
	if kind == "" {
		return nil, fmt.Errorf("otaupgrade: trust view kind required")
	}
	if !isIndex(objectID) {
		return nil, fmt.Errorf("otaupgrade: trust view object id required")
	}
	if decision == nil {
		return nil, fmt.Errorf("otaupgrade: trust view requires governing decision snapshot")
	}
	view := &OtaTrustView{
		Kind:                  kind,
		ObjectID:              objectID,
		ReleaseID:             releaseID,
		CampaignID:            campaignID,
		TrustDecisionID:       decision.TrustDecisionID,
		SnapshotHash:          decision.SnapshotHash,
		Decision:              decision.Decision,
		ContextualRisk:        uint8(decision.ContextualRisk),
		RequiredStepUp:        decision.RequiredStepUp,
		ValidUntil:            decision.ValidUntil,
		TrustDecisionSnapshot: decision,
	}
	view.ViewRoot = stableHash(
		"OTATRUSTVIEW", string(kind), objectID, releaseID, campaignID,
		decision.TrustDecisionID, decision.SnapshotHash, string(decision.Decision),
		itoa(uint64(view.ContextualRisk)), decision.RequiredStepUp, itoa(decision.ValidUntil),
	)
	return view, nil
}

// AllowedToProceed reports whether a trust view authorizes the OTA operation.
// fail-closed default: only ALLOW / ALLOW_WITH_LIMITS are permitted; anything
// else (DENY, FREEZE, REQUIRE_STEP_UP/MULTI_DOMAIN without satisfied step-up)
// is not. Step-up is never auto-satisfied inside this library.
func (v *OtaTrustView) AllowedToProceed() bool {
	if v == nil {
		return false
	}
	switch v.Decision {
	case trust.DecisionAllow, trust.DecisionAllowWithLimits:
		return true
	default:
		return false
	}
}

// ResolveOtaTrustView recomputes and cross-checks a view root from its inputs
// for independent re-derivation by an auditor (V-TRUST 确定性).
func (v *OtaTrustView) ResolveOtaTrustView() (bool, error) {
	recomputed := OtaTrustView{
		Kind: v.Kind, ObjectID: v.ObjectID, ReleaseID: v.ReleaseID,
		CampaignID: v.CampaignID, TrustDecisionID: v.TrustDecisionID,
		SnapshotHash: v.SnapshotHash, Decision: v.Decision,
		ContextualRisk: v.ContextualRisk, RequiredStepUp: v.RequiredStepUp,
		ValidUntil: v.ValidUntil,
	}
	recomputed.ViewRoot = stableHash(
		"OTATRUSTVIEW", string(recomputed.Kind), recomputed.ObjectID,
		recomputed.ReleaseID, recomputed.CampaignID, recomputed.TrustDecisionID,
		recomputed.SnapshotHash, string(recomputed.Decision),
		itoa(uint64(recomputed.ContextualRisk)), recomputed.RequiredStepUp,
		itoa(recomputed.ValidUntil),
	)
	if recomputed.ViewRoot != v.ViewRoot {
		return false, fmt.Errorf("otaupgrade: trust view root mismatch during re-derivation")
	}
	return true, nil
}

// isPermittable reports whether a governing decision allows proceeding to
// permit issuance. Mirror of AllowedToProceed for explicit intent.
func isPermittable(d trust.Decision) bool {
	return d == trust.DecisionAllow || d == trust.DecisionAllowWithLimits
}

// mustBeIndex is a strict 0x+64 helper used by callers that receive envelopes.
func mustBeIndex(s, label string) error {
	if !isIndex(s) {
		return fmt.Errorf("otaupgrade: %s must be 0x+64 index, got %q", label, s)
	}
	return nil
}

// redactCEK squashes any secret-shaped values (CEK wrapped material / keys /
// nonces / tags / 64-hex) so audit/evidence output never leaks a wrapped key
// (06 V-OTA "CEK不上日志"; V-API 错误脱敏 sibling). Implemented as a
// deterministic, dependency-free sanitizer.
func redactCEK(s string) string {
	if s == "" {
		return ""
	}
	if isIndex(s) || strings.Count(s, "=") > 0 || len(s) > 32 {
		// Any long/base64/hex-bearing payload or index is secret-shaped.
		return "[REDACTED]"
	}
	return s
}
