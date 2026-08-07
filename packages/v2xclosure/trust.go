package v2xclosure

// ---------------------------------------------------------------------------
// 38.3 V2XTrustView (derived from UnifiedTrustProfile + V2X TrustPolicy)
// ---------------------------------------------------------------------------

// V2XTrustView is the per-subject V2X trust view. It is derived from the unified
// (cross-domain) trust profile and the V2X trust policy, NOT a standalone score
// that can drift out of sync with the global profile (38.3 / 63.4 #85).
type V2XTrustView struct {
	TrustSubjectID             string
	SourceProfileVersion       uint64
	IdentityIntegrityView      uint32
	MessageIntegrityView       uint32
	EventAccuracyView          uint32
	ObservationReliabilityView uint32
	ProtocolComplianceView     uint32
	ReplayCount                uint32
	ChainForkCount             uint32
	FalseEventCount            uint32
	SybilConflictCount         uint32
	EffectiveTier              TrustTier
	NextPseudonymQuota         uint32
	MaximumEpochLifetime       uint64
	AllowedProfileBitmap       uint64
	EnhancedEvidenceRequired   bool
	SourceTrustPolicyVersion   uint32
	ViewHash                   string
}

// ViewHash computes the deterministic verifiable view hash (63.4 #85: V2XTrustView
// references the unified profile; a changed unified profile changes the view hash).
func (v *V2XTrustView) DeriveViewHash() string {
	return h256("AEGIS:V2X:TRUSTVIEW",
		bytes32(v.TrustSubjectID),
		be64(v.SourceProfileVersion),
		be32(v.IdentityIntegrityView),
		be32(v.MessageIntegrityView),
		be32(v.EventAccuracyView),
		be32(v.ObservationReliabilityView),
		be32(v.ProtocolComplianceView),
		be32(v.ReplayCount),
		be32(v.ChainForkCount),
		be32(v.FalseEventCount),
		be32(v.SybilConflictCount),
		bytes32(string(v.EffectiveTier)),
		be32(v.NextPseudonymQuota),
		be64(v.MaximumEpochLifetime),
		be64(v.AllowedProfileBitmap),
		// bool -> 1/0
		[]byte{boolByte(v.EnhancedEvidenceRequired)},
		be32(v.SourceTrustPolicyVersion),
	)
}

func boolByte(b bool) byte {
	if b {
		return 1
	}
	return 0
}

// UnifiedV2XContext models the minimal cross-domain trust state a V2X driver
// consumes to constrain grants and allocations (81 / 105 / 63.4 #85, #105).
type UnifiedV2XContext struct {
	SubjectTiers        map[string]TrustTier // long-term vehicle_id -> effective tier
	ActiveAllocations   map[string]int       // grant_id -> active allocation count
	TrustViews          map[string]*V2XTrustView
	SourcePolicyVersion uint32
}

// NewUnifiedV2XContext returns an empty context with default tiers.
func NewUnifiedV2XContext() *UnifiedV2XContext {
	return &UnifiedV2XContext{
		SubjectTiers:        map[string]TrustTier{},
		ActiveAllocations:   map[string]int{},
		TrustViews:          map[string]*V2XTrustView{},
		SourcePolicyVersion: 1,
	}
}

// SetTier records a subject's effective tier and refreshes a derived view.
func (u *UnifiedV2XContext) SetTier(subject string, tier TrustTier) {
	u.SubjectTiers[subject] = tier
}

// SetView stores a subject's V2XTrustView.
func (u *UnifiedV2XContext) SetView(subject string, v *V2XTrustView) {
	u.TrustViews[subject] = v
}

// tierRank maps the effective tier ladder (9.5 / 38.4). Ordering intentionally
// matches V2.9.1: UNASSESSED < NORMAL < OBSERVED < RESTRICTED < HIGH_RISK < FROZEN
// (higher = more restrictive). Uses rank >= checks so worse/equal restrictions
// are NOT cleared by lower (better) tiers (TG / 63.1 #2-3, #13).
func tierRank(t TrustTier) int {
	switch t {
	case TierUnassessed:
		return 0
	case TierNormal:
		return 1
	case TierObserved:
		return 2
	case TierRestricted:
		return 3
	case TierHighRisk:
		return 4
	case TierFrozen:
		return 5
	default:
		return 0
	}
}

// TierFromRank maps an ordinal back to the tier literal.
func TierFromRank(r int) TrustTier {
	switch r {
	case 0:
		return TierUnassessed
	case 1:
		return TierNormal
	case 2:
		return TierObserved
	case 3:
		return TierRestricted
	case 4:
		return TierHighRisk
	case 5:
		return TierFrozen
	default:
		return TierUnassessed
	}
}

// EffectiveTierRank returns the numeric rank of a subject's effective tier
// (0 = UNASSESSED ... 5 = FROZEN). Unknown subjects are UNASSESSED (63.1 #3:
// unassessed subjects cannot get high-risk privilege).
func (u *UnifiedV2XContext) EffectiveTierRank(subject string) int {
	t, ok := u.SubjectTiers[subject]
	if !ok {
		return 0
	}
	return tierRank(t)
}

// upActiveAllocations counts the active allocations for a grant.
func upActiveAllocations(u *UnifiedV2XContext, grantID string) int {
	if u == nil {
		return 0
	}
	return u.ActiveAllocations[grantID]
}

// 38.4 V2X restriction mapping: each tier yields a bounded pseudonym quota and
// epoch lifetime and allowed (low/high-impact) profile bitmap.
const (
	quotaUnassessed = 1
	quotaNormal     = 4
	quotaObserved   = 2
	quotaRestricted = 1
	quotaHighRisk   = 0 // 38.4: HIGH_RISK pauses new allocations (106)
	quotaFrozen     = 0 // 38.4: FROZEN revokes CommunicationGrant -> recovery
)

// ProfileForTier returns (nextPseudonymQuota, maxEpochLifetime). HIGH_RISK/FROZEN
// quota 0 enumerates the "new Allocations paused / revoked" requirement (106 / #105).
func ProfileForTier(tier TrustTier) (quota uint32, epochLifetime uint64) {
	switch tier {
	case TierUnassessed:
		return quotaUnassessed, 600
	case TierNormal:
		return quotaNormal, 1200
	case TierObserved:
		return quotaObserved, 600
	case TierRestricted:
		return quotaRestricted, 300
	case TierHighRisk:
		return quotaHighRisk, 0
	case TierFrozen:
		return quotaFrozen, 0
	default:
		return quotaUnassessed, 600
	}
}
