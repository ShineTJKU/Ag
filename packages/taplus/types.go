// Package taplus implements the public TARA / Privacy / Compliance core for
// AegisTrust V2.4 (04 §WP10 / 06 V-RESILIENCE + V-PRIVACY-COMPLIANCE /
// preview.md §81-§82). It is the OFF-CHAIN deterministic engine for:
//
//   - TARA (threat registry T-01..T-16) and SecurityGoal threat-to-goal tracing
//   - ComplianceTraceRecord  standard/regulation clause traceability that MUST
//     stay UNASSESSED until a formal per-clause verification exists
//   - DataClassification / DataProcessingRecord / RetentionPolicy  per-data-type
//     privacy + retention governance
//   - PseudonymResolverGovernance  isolated, purpose-scoped, audited pseudonym
//     resolution (multi-domain approval, result never written to public profile)
//   - Dispute / Correction / Appeal  data-subject error correction and appeal of
//     automated decisions (via Reversal), on-chain history never silently deleted
//
// Design rule (CR-AT-011): ComplianceTrace MUST NOT report anything other than
// UNASSESSED until a formal, evidence-backed per-clause trace exists. The block
// chain / besu stays a trust anchor, never an authentication substitute; these
// records are Anchored by hash where applicable (see TrustAnchoringRegistry)
// but verification and classification happen here.
package taplus

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// DataCategory is the frozen privacy classification enum (preview.md §82.1).
type DataCategory string

const (
	CategoryPublic            DataCategory = "PUBLIC"
	CategoryInternal          DataCategory = "INTERNAL"
	CategoryConfidential      DataCategory = "CONFIDENTIAL"
	CategoryPersonal          DataCategory = "PERSONAL"
	CategorySensitivePersonal DataCategory = "SENSITIVE_PERSONAL"
	CategoryVehicleSecret     DataCategory = "VEHICLE_SECURITY_SECRET"
	CategoryCryptoSecret      DataCategory = "CRYPTOGRAPHIC_SECRET"
	CategoryRegulatedEvidence DataCategory = "REGULATED_EVIDENCE"
)

// allCategories is the frozen category enum used for validation.
var allCategories = []DataCategory{
	CategoryPublic, CategoryInternal, CategoryConfidential,
	CategoryPersonal, CategorySensitivePersonal,
	CategoryVehicleSecret, CategoryCryptoSecret, CategoryRegulatedEvidence,
}

// ValidCategory reports whether c is a member of the frozen enum.
func ValidCategory(c DataCategory) bool {
	for _, v := range allCategories {
		if v == c {
			return true
		}
	}
	return false
}

// AssessmentStatus is the compliance assessment state machine (preview.md §81.5).
// The ONLY permitted cold-start value is UNASSESSED.
type AssessmentStatus string

const (
	StatusUnassessed       AssessmentStatus = "UNASSESSED"
	StatusDesigned         AssessmentStatus = "DESIGNED"
	StatusImplemented      AssessmentStatus = "IMPLEMENTED"
	StatusVerified         AssessmentStatus = "VERIFIED"
	StatusExternalAssessed AssessmentStatus = "EXTERNALLY_ASSESSED"
)

// Applicability is the trace applicability enum (preview.md §81.5).
type Applicability string

const (
	ApplicabilityNotApplicable Applicability = "NOT_APPLICABLE"
	ApplicabilityPartial       Applicability = "PARTIAL"
	ApplicabilityApplicable    Applicability = "APPLICABLE"
	ApplicabilityUnknown       Applicability = "UNKNOWN"
)

// allApplicability is the frozen enum for validation.
var allApplicability = []Applicability{
	ApplicabilityNotApplicable, ApplicabilityPartial,
	ApplicabilityApplicable, ApplicabilityUnknown,
}

// ValidApplicability reports whether a is a member of the frozen enum.
func ValidApplicability(a Applicability) bool {
	for _, v := range allApplicability {
		if v == a {
			return true
		}
	}
	return false
}

// SecurityProperty is a protected security property for a SecurityGoal
// (preview.md §81.4).
type SecurityProperty string

const (
	PropertyAuthenticity   SecurityProperty = "AUTHENTICITY"
	PropertyIntegrity      SecurityProperty = "INTEGRITY"
	PropertyConfidential   SecurityProperty = "CONFIDENTIALITY"
	PropertyAvailability   SecurityProperty = "AVAILABILITY"
	PropertyNonRepudiation SecurityProperty = "NON_REPUDIATION"
	PropertyPrivacy        SecurityProperty = "PRIVACY"
	PropertySafety         SecurityProperty = "SAFETY"
)

// GoalStatus is the SecurityGoal lifecycle enum (preview.md §81.4).
type GoalStatus string

const (
	GoalProposed         GoalStatus = "PROPOSED"
	GoalApproved         GoalStatus = "APPROVED"
	GoalVerified         GoalStatus = "VERIFIED"
	GoalAcceptedWithRisk GoalStatus = "ACCEPTED_WITH_RISK"
)

// sha256Hex returns the lowercase hex sha256 of b (deterministic digest used
// for ids / roots in this package).
func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// HashOfCanonical builds a deterministic content-addressed id from the joined
// parts (fmt.Sprintf with explicit separators) so identical inputs yield a
// byte-identical digest. This is the off-chain analogue of the canonical Hash
// Envelope used by packages/canonical.
func HashOfCanonical(parts ...string) string {
	return sha256Hex([]byte(strings.Join(parts, "\x1f")))
}

// validGoalStatus reports whether s is a member of the frozen GoalStatus enum.
func validGoalStatus(s GoalStatus) bool {
	switch s {
	case GoalProposed, GoalApproved, GoalVerified, GoalAcceptedWithRisk:
		return true
	}
	return false
}

// validAssessmentStatus reports whether s is a member of the frozen enum.
func validAssessmentStatus(s AssessmentStatus) bool {
	switch s {
	case StatusUnassessed, StatusDesigned, StatusImplemented, StatusVerified, StatusExternalAssessed:
		return true
	}
	return false
}

func requiref(cond bool, format string, args ...interface{}) error {
	if !cond {
		return fmt.Errorf(format, args...)
	}
	return nil
}
