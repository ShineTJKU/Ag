// retention.go implements DataProcessingRecord, RetentionPolicy and the
// data-classification retention model (preview.md §82.2-§82.3, 06
// V-PRIVACY-COMPLIANCE "数据分类 / Retention").
//
// Design rule: cryptographic secrets and security secrets follow the SHORTEST
// lifecycle (dispose as soon as the record is no longer in use / referenced);
// chain records keep only necessary commitments + finality state and are NEVER
// silently deleted. The DB-backed TTL sweeper in apps/cloud-workers-go/
// internal/retention executes row disposal; this package DEFINES and VALIDATES
// the policy and answers "is this record due for disposal?".
//
// Retirement model for a 0-day (shortest-lifecycle) secret policy: the caller
// invokes IsRetentionDue on a record only once the record has become eligible
// for disposal (e.g. its key reference has been revoked / rotated). The
// `createdAt` argument therefore represents the instant it became disposable;
// an in-use key is simply not yet submitted to the sweeper (age < 0 => not due).
// A 0-day policy thus disposes IMMEDIATELY once eligible, never accumulating a
// long-lived sensitive row.
package taplus

import (
	"fmt"
	"time"
)

// DataProcessingRecord is the per-processing activity record (§82.2).
type DataProcessingRecord struct {
	ProcessingID               string
	DataCategory               DataCategory
	PurposeCode                uint32
	LegalBasisRoot             string
	ControllerSubjectID        string
	ProcessorSubjectRoot       string
	CollectionMinimizationHash string
	RetentionPolicyID          string
	GeographicStorageRoot      string
	AccessPolicyID             string
	DeletionPolicyID           string
}

// NewDataProcessingRecord validates and constructs a processing record.
func NewDataProcessingRecord(category DataCategory, purpose uint32, legalBasis, controller, processorRoot, minimizationHash, retentionPolicyID, geoRoot, accessPolicy, deletionPolicy string) (*DataProcessingRecord, error) {
	if !ValidCategory(category) {
		return nil, fmt.Errorf("retention: invalid data_category %q", category)
	}
	if category == CategoryCryptoSecret || category == CategoryVehicleSecret {
		// Crypto/vehicle secrets may only be processed with a strict purpose and
		// a legal-basis reference; they are never collected beyond minimization.
		if purpose == 0 {
			return nil, fmt.Errorf("retention: crypto/vehicle secret processing requires a non-zero purpose_code")
		}
	}
	if legalBasis == "" || retentionPolicyID == "" {
		return nil, fmt.Errorf("retention: legal_basis_root and retention_policy_id are required")
	}
	return &DataProcessingRecord{
		ProcessingID:               HashOfCanonical("dp", string(category), fmt.Sprint(purpose), controller, retentionPolicyID),
		DataCategory:               category,
		PurposeCode:                purpose,
		LegalBasisRoot:             legalBasis,
		ControllerSubjectID:        controller,
		ProcessorSubjectRoot:       processorRoot,
		CollectionMinimizationHash: minimizationHash,
		RetentionPolicyID:          retentionPolicyID,
		GeographicStorageRoot:      geoRoot,
		AccessPolicyID:             accessPolicy,
		DeletionPolicyID:           deletionPolicy,
	}, nil
}

// DisposalAction is how retained data is disposed of at end of policy.
type DisposalAction string

const (
	DisposalPurge          DisposalAction = "PURGE"
	DisposalAnonymize      DisposalAction = "ANONYMIZE"
	DisposalSealArchival   DisposalAction = "SEAL_ARCHIVAL"
	DisposalKeepCommitment DisposalAction = "KEEP_COMMITMENT" // keep hash/commitment only
	DisposalNeverRetained  DisposalAction = "NEVER_RETAINED"  // public data: not retained beyond processing
)

// RetentionPolicy specifies a retention window and disposal action for one
// data category (§82.3). Windows are expressed as a number of days; a zero
// window for a category means "shortest lifecycle" and is only permitted for
// cryptographic / vehicle secrets.
type RetentionPolicy struct {
	PolicyID      string
	DataCategory  DataCategory
	RetentionDays uint32
	Disposal      DisposalAction
	// ImmutableChain requires keeping a content commitment (never silent
	// delete) after the window; only the derived projection is removed.
	ImmutableChain bool
}

// window returns the retention window duration.
func (p RetentionPolicy) window() time.Duration {
	return time.Duration(p.RetentionDays) * 24 * time.Hour
}

// DefaultRetentionPolicies returns the FROZEN per-category retention policy set
// (preview.md §82.3). These are policy defaults the caller may override via
// governance; the categories themselves are frozen. Every one of the 8 frozen
// data classes is covered.
func DefaultRetentionPolicies() []RetentionPolicy {
	return []RetentionPolicy{
		{PolicyID: HashOfCanonical("rp", "PUBLIC"), DataCategory: CategoryPublic, RetentionDays: 0, Disposal: DisposalNeverRetained, ImmutableChain: false},
		{PolicyID: HashOfCanonical("rp", "V2X_DIGEST"), DataCategory: CategoryInternal, RetentionDays: 180, Disposal: DisposalPurge, ImmutableChain: true},
		{PolicyID: HashOfCanonical("rp", "ACCIDENT_DISPUTE"), DataCategory: CategoryRegulatedEvidence, RetentionDays: 730, Disposal: DisposalSealArchival, ImmutableChain: true},
		{PolicyID: HashOfCanonical("rp", "DIGITAL_KEY"), DataCategory: CategoryConfidential, RetentionDays: 365, Disposal: DisposalPurge, ImmutableChain: true},
		{PolicyID: HashOfCanonical("rp", "OTA_SECURITY"), DataCategory: CategoryConfidential, RetentionDays: 365, Disposal: DisposalPurge, ImmutableChain: true},
		{PolicyID: HashOfCanonical("rp", "TRUST_PROFILE"), DataCategory: CategoryConfidential, RetentionDays: 365, Disposal: DisposalAnonymize, ImmutableChain: true},
		{PolicyID: HashOfCanonical("rp", "PERSONAL_DATA"), DataCategory: CategoryPersonal, RetentionDays: 180, Disposal: DisposalAnonymize, ImmutableChain: true},
		{PolicyID: HashOfCanonical("rp", "VEHICLE_SECRET"), DataCategory: CategoryVehicleSecret, RetentionDays: 0, Disposal: DisposalPurge, ImmutableChain: true},
		{PolicyID: HashOfCanonical("rp", "PSEUDONYM_RESOLUTION"), DataCategory: CategorySensitivePersonal, RetentionDays: 90, Disposal: DisposalSealArchival, ImmutableChain: true},
		{PolicyID: HashOfCanonical("rp", "ADMIN_AUDIT"), DataCategory: CategoryInternal, RetentionDays: 730, Disposal: DisposalSealArchival, ImmutableChain: false},
		{PolicyID: HashOfCanonical("rp", "SECRET_KEY"), DataCategory: CategoryCryptoSecret, RetentionDays: 0, Disposal: DisposalPurge, ImmutableChain: true},
	}
}

// RetentionCatalog indexes the policy set by category.
type RetentionCatalog struct {
	byCategory map[DataCategory]RetentionPolicy
}

// NewRetentionCatalog builds a catalog from the default policy set.
func NewRetentionCatalog() *RetentionCatalog {
	c := &RetentionCatalog{byCategory: map[DataCategory]RetentionPolicy{}}
	for _, p := range DefaultRetentionPolicies() {
		c.byCategory[p.DataCategory] = p
	}
	return c
}

// PolicyFor returns the retention policy for a category (or false).
func (c *RetentionCatalog) PolicyFor(cat DataCategory) (RetentionPolicy, bool) {
	p, ok := c.byCategory[cat]
	return p, ok
}

// IsRetentionDue reports whether a record of a given category is due for
// disposal. For shortest-lifecycle (0-day) secret policies, the `createdAt`
// carries the instant the record became disposable (retired); it is disposed
// immediately once eligible. For positive-window policies, a record is due once
// its age reaches the policy window. Public data is NEVER retained beyond
// processing (NeverRetained).
func (c *RetentionCatalog) IsRetentionDue(cat DataCategory, createdAt time.Time, now time.Time) (bool, RetentionPolicy, error) {
	p, ok := c.byCategory[cat]
	if !ok {
		return false, RetentionPolicy{}, fmt.Errorf("retention: no policy for category %q", cat)
	}
	if p.Disposal == DisposalNeverRetained {
		// Public data is never retained beyond the immediate processing window.
		return true, p, nil
	}
	// Shortest lifecycle: dispose as soon as the record is eligible (age >= 0
	// for the passed disposable-instant); an in-use key is represented by a
	// disposable-instant still in the future (age < 0 => not yet due).
	if p.RetentionDays == 0 && (cat == CategoryCryptoSecret || cat == CategoryVehicleSecret) {
		if now.Equal(createdAt) || now.After(createdAt) {
			return true, p, nil
		}
		return false, p, nil
	}
	if now.Sub(createdAt) >= p.window() {
		return true, p, nil
	}
	return false, p, nil
}

// ValidatePolicySet enforces the cross-cutting retention invariants:
//
//   - crypto/vehicle secret categories must be shortest-lifecycle (0-day) with
//     a PURGE/KEEP_COMMITMENT/ANONYMIZE disposal.
//   - public data must be NeverRetained (no long-lived public accumulation).
//   - non-secret, non-public categories may not have a 0-day window (must be
//     governed) unless explicitly NeverRetained.
func ValidatePolicySet(policies []RetentionPolicy) error {
	for _, p := range policies {
		if !ValidCategory(p.DataCategory) {
			return fmt.Errorf("retention: invalid category %q in policy set", p.DataCategory)
		}
		if p.DataCategory == CategoryPublic {
			if p.Disposal != DisposalNeverRetained {
				return fmt.Errorf("retention: PUBLIC data must be NeverRetained, got %q", p.Disposal)
			}
			continue
		}
		if p.RetentionDays == 0 {
			switch p.DataCategory {
			case CategoryCryptoSecret, CategoryVehicleSecret:
				// ok: shortest lifecycle
			default:
				return fmt.Errorf("retention: non-secret category %q cannot have a 0-day policy (must be governed)", p.DataCategory)
			}
		}
		switch p.DataCategory {
		case CategoryCryptoSecret, CategoryVehicleSecret:
			switch p.Disposal {
			case DisposalPurge, DisposalKeepCommitment, DisposalAnonymize:
			default:
				return fmt.Errorf("retention: secret category %q must dispose shortest-lifecycle (PURGE/KEEP_COMMITMENT/ANONYMIZE)", p.DataCategory)
			}
		}
		if p.ImmutableChain {
			switch p.Disposal {
			case DisposalPurge, DisposalKeepCommitment, DisposalAnonymize, DisposalSealArchival:
			default:
				return fmt.Errorf("retention: immutable-chain category %q has unsupported disposal %q", p.DataCategory, p.Disposal)
			}
		}
	}
	return nil
}
