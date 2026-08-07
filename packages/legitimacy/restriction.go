// restriction.go implements the V2.9.1 TrustRestrictionSet (9.10). A
// restriction set genuinely changes what an authorized subject may do (63.1
// #22): it can deny whole capability classes, restrict the allowed operations,
// cap validity, offline quota, message rate and rollout rollback, and demand
// online / proximity / multi-domain / manual / enhanced-evidence controls.
package legitimacy

import "fmt"

// TrustRestrictionSet is the 9.10 restriction set attached to a trust subject.
type TrustRestrictionSet struct {
    RestrictionSetID string
    TrustSubjectID   string

    DenyCapabilityBitmap   uint64 // deny_capability_bitmap
    AllowedOperationBitmap uint64 // allowed_operation_bitmap

    // DenyAll is a shortcut for a fully-blocking restriction (hard refuse).
    DenyAll bool

    MaximumValiditySeconds uint64
    MaximumOfflineQuota    uint32
    MaximumMessageRate     uint32
    MaximumRolloutPercentage uint16

    RequireOnlineCheck         bool
    RequireStrongProximity     bool
    RequireMultiDomainApproval bool
    RequireManualReview        bool
    RequireEnhancedEvidence    bool

    ValidUntil   uint64
    ReasonRoot   string
    PolicyVersion uint32
}

// Active reports whether the restriction set is in force at block `at`.
func (r *TrustRestrictionSet) Active(at uint64) bool {
    if r == nil {
        return false
    }
    if r.ValidUntil == 0 {
        return true
    }
    return at <= r.ValidUntil
}

// RestrictionRoot deterministically digests the set so a decision snapshot can
// reference the exact restriction policy in force.
func (r *TrustRestrictionSet) RestrictionRoot() string {
    if r == nil {
        return "0x0"
    }
    h := newHasher()
    h.writeString("AEGIS:TRUST:RESTRICTION:v1")
    h.writeString(r.RestrictionSetID)
    h.writeString(r.TrustSubjectID)
    h.writeU64(r.DenyCapabilityBitmap)
    h.writeU64(r.AllowedOperationBitmap)
    h.writeBool(r.DenyAll)
    h.writeU64(r.MaximumValiditySeconds)
    h.writeU32(r.MaximumOfflineQuota)
    h.writeU32(r.MaximumMessageRate)
    h.writeU16(r.MaximumRolloutPercentage)
    h.writeBool(r.RequireOnlineCheck)
    h.writeBool(r.RequireStrongProximity)
    h.writeBool(r.RequireMultiDomainApproval)
    h.writeBool(r.RequireManualReview)
    h.writeBool(r.RequireEnhancedEvidence)
    h.writeU64(r.ValidUntil)
    h.writeString(r.ReasonRoot)
    h.writeU32(r.PolicyVersion)
    return "0x" + fmt.Sprintf("%x", h.sum())
}
