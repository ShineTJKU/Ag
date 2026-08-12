package v2x

import "fmt"

// location_contract.go — RM2-12A V2X Location Integrity domain contract
// (ADR-010 v0.3 RATIFIED; design §1.3 FR-1/2/3/15/16; task RM2-12A).
//
// This file is the FROZEN data contract: named enums and plain structs only.
// It intentionally contains NO decision logic — the evaluator (Sensor
// Provenance + consistency digest, commit B) and the trajectory plausibility
// rules (commit C) live in separate files so each implementation commit stays
// reviewable. The governance exit is always the DISCRETE state, never a
// numeric "truthfulness score" (FR-1; a score may exist later as a secondary
// feature only).
//
// Paper anchor (must hold in code, §0.2 / FR-15):
//
//	Sensor Consistency ≠ Sensor Independence
//
// sensor_root / collection_path / derivation_root exist precisely so that
// two internally-consistent results from ONE failure domain are NOT
// represented as independent corroboration (INV-7 / S3-S4).

// LocationIntegrityState is the normalized location-truthfulness governance
// state produced for one observation (FR-1). FROZEN enum — no numeric
// comparison anywhere.
type LocationIntegrityState string

const (
	// LocationTrusted: fresh data, basic kinematic constraints hold, no strong
	// input conflict.
	LocationTrusted LocationIntegrityState = "TRUSTED"
	// LocationDegraded: quality reduced / some sources missing / uncertainty
	// increased, but no strong evidence the position is wrong.
	LocationDegraded LocationIntegrityState = "DEGRADED"
	// LocationSuspect: a clear but not-yet-malicious conflict (e.g. GNSS vs
	// kinematics/map strongly disagree).
	LocationSuspect LocationIntegrityState = "SUSPECT"
	// LocationUntrusted: strong invariant violated / severe timing anomaly /
	// physically impossible motion / authoritative provider declares untrusted.
	LocationUntrusted LocationIntegrityState = "UNTRUSTED"
)

// ValidLocationIntegrityStates is the complete frozen vocabulary (schema CHECK
// chk_loc_state mirrors this).
var ValidLocationIntegrityStates = []LocationIntegrityState{
	LocationTrusted, LocationDegraded, LocationSuspect, LocationUntrusted,
}

// TrajectoryState is the trajectory-plausibility gate outcome (FR-3).
// INSUFFICIENT_DATA must NEVER be silently mapped to PLAUSIBLE.
type TrajectoryState string

const (
	TrajectoryPlausible        TrajectoryState = "PLAUSIBLE"
	TrajectoryDegraded         TrajectoryState = "DEGRADED"
	TrajectoryImplausible      TrajectoryState = "IMPLAUSIBLE"
	TrajectoryInsufficientData TrajectoryState = "INSUFFICIENT_DATA"
)

// ValidTrajectoryStates mirrors schema CHECK chk_traj_state.
var ValidTrajectoryStates = []TrajectoryState{
	TrajectoryPlausible, TrajectoryDegraded, TrajectoryImplausible, TrajectoryInsufficientData,
}

// EventRiskClass is the event risk classification (FR-16):
//   - R1Normal: low-impact informational event (road condition hint, routine
//     broadcast) — DEGRADED may still propagate with reduced influence.
//   - R2HighImpact: accident / road blockage / emergency / high-impact
//     congestion / routing-critical — SUSPECT/UNTRUSTED sources may be
//     broadcast (UNVERIFIED/TENTATIVE) but must NEVER enter the
//     EVENT_CONFIRMED quorum.
//
// Frozen principle: "allowed to report ≠ allowed to influence global fact".
type EventRiskClass string

const (
	EventRiskR1Normal     EventRiskClass = "R1_NORMAL"
	EventRiskR2HighImpact EventRiskClass = "R2_HIGH_IMPACT"
)

// ValidEventRiskClasses mirrors schema CHECK chk_risk_class.
var ValidEventRiskClasses = []EventRiskClass{EventRiskR1Normal, EventRiskR2HighImpact}

// AttestationState grades the sensor/software environment (FR-15):
// A0 none → A3 hardware-backed attestation. Software environments are CAPPED
// at A2 — a pure-software stack can never claim hardware-anchored provenance.
type AttestationState string

const (
	AttestationNone      AttestationState = "A0"
	AttestationBasic     AttestationState = "A1"
	AttestationSoftware  AttestationState = "A2"
	AttestationHardware  AttestationState = "A3"
)

// AttestationState is the software-environment cap (frozen): software cannot
// exceed A2 even if it reports A3.
const MaxSoftwareAttestation = AttestationSoftware

// SensorSourceType enumerates the input channels for one observation.
const (
	SourceGNSS      = "GNSS"
	SourceIMU       = "IMU"
	SourceWheelSpeed = "WHEEL_SPEED"
	SourceYawRate   = "YAW_RATE"
	SourceMapMatch  = "MAP_MATCH"
	SourceCamera    = "CAMERA"
	SourceLiDAR     = "LIDAR"
	SourceSynthetic = "SYNTHETIC" // simulation / generated input — must be labelled
)

// FreshnessClass grades how fresh the input is.
const (
	FreshnessFresh   = "FRESH"
	FreshnessStale   = "STALE"
	FreshnessExpired = "EXPIRED"
)

// SensorProvenance records the origin of one sensor input (FR-15). The three
// root fields sensor_root / collection_path / derivation_root are the keys
// for failure-domain independence: two sources sharing a root are NOT
// independent, no matter how consistent their values look (INV-7).
type SensorProvenance struct {
	SourceType      string    `json:"source_type"`      // GNSS/IMU/WHEEL_SPEED/YAW_RATE/MAP_MATCH/CAMERA/LIDAR/SYNTHETIC
	ProviderID      string    `json:"provider_id"`      // authority-known provider id
	TrustDomain     string    `json:"trust_domain"`     // failure domain (e.g. "gnss-provider-A", "vehicle-ecu-suite")
	SensorRoot      string    `json:"sensor_root"`      // same root ⇒ same failure domain
	CollectionPath  string    `json:"collection_path"`  // hardware/software path that collected the sample
	DerivationRoot  string    `json:"derivation_root"`  // algorithm/derivation lineage root
	AttestationState string   `json:"attestation_state"` // A0..A3 (software capped at A2)
	ObservedAt      string    `json:"observed_at"`      // RFC3339
	Freshness       string    `json:"freshness"`        // FRESH/STALE/EXPIRED
	Simulated       bool      `json:"simulated"`        // MUST be true for synthetic input (honest labelling)
}

// LocationObservation is the normalized location claim contract (12A-01).
// It is the INPUT to the LocationIntegrity evaluator; the state/digest fields
// are the assessment OUTPUT recorded by the evaluator (commit B/C).
type LocationObservation struct {
	ObservationID  string             `json:"observation_id"`
	SubjectID      string             `json:"subject_id"`
	PseudonymID    string             `json:"pseudonym_id"`
	ProviderID     string             `json:"provider_id"`
	Timestamp      string             `json:"timestamp"` // RFC3339
	Latitude       float64            `json:"latitude"`
	Longitude      float64            `json:"longitude"`
	SpeedMPS       float64            `json:"speed_mps"`
	HeadingDeg     float64            `json:"heading_deg"`
	AccelerationMPS2 float64          `json:"acceleration_mps2"`
	YawRateRadPS   float64            `json:"yaw_rate_radps"`
	UncertaintyM   float64            `json:"uncertainty_m"`
	Freshness      string             `json:"freshness"` // FRESH/STALE/EXPIRED
	ProvenanceRef  string             `json:"provenance_ref"`
	// Provenance carries the per-source provenance (FR-15). The raw sample
	// VALUES are NEVER serialized outbound — only provenance + digests.
	Provenance []SensorProvenance `json:"provenance,omitempty"`
}

// Validate enforces the FROZEN contract invariants on a provenance record:
//   - source_type must be a known channel;
//   - SYNTHETIC input MUST set Simulated=true (honest labelling NFR);
//   - attestation_state cannot exceed the software cap (A2) without a
//     hardware attestation path (this contract caps at the string level).
//
// It is a pure field validator — it contains NO trust decision.
func (p SensorProvenance) Validate() error {
	switch p.SourceType {
	case SourceGNSS, SourceIMU, SourceWheelSpeed, SourceYawRate, SourceMapMatch,
		SourceCamera, SourceLiDAR, SourceSynthetic:
	default:
		return fmt.Errorf("location contract: unknown source_type %q", p.SourceType)
	}
	if p.SourceType == SourceSynthetic && !p.Simulated {
		return fmt.Errorf("location contract: SYNTHETIC source must set Simulated=true (honest labelling)")
	}
	if p.AttestationState != "" && p.AttestationState > string(MaxSoftwareAttestation) {
		return fmt.Errorf("location contract: attestation_state %q exceeds software cap A2 without hardware path", p.AttestationState)
	}
	return nil
}

// TrajectoryAssessment is the deterministic, reproducible output of the
// trajectory plausibility gate (FR-3, 12A-03). Rule-based and explainable;
// never a black-box score.
type TrajectoryAssessment struct {
	State         TrajectoryState `json:"state"`
	ViolatedRules []string        `json:"violated_rules,omitempty"` // e.g. "MAX_SPEED", "POSITION_JUMP", "TIMESTAMP_MONOTONICITY"
	Confidence    float64         `json:"confidence"`
	Uncertainty   float64         `json:"uncertainty"`
	WindowStart   string          `json:"window_start"` // RFC3339 of P(t-n)
	WindowEnd     string          `json:"window_end"`   // RFC3339 of P(t)
	InputDigest   string          `json:"input_digest"` // digest of the window inputs used
}

// TrustFactorType enumerates the Hard Gates / Soft Evidence factors stored in
// v2x_trust_factors (FR-7). Table created by 12A; the decision path that
// consumes these is implemented by 12C.
const (
	FactorCredentialState          = "CREDENTIAL_STATE"
	FactorLocationIntegrity        = "LOCATION_INTEGRITY"
	FactorPhysicalIndependence     = "PHYSICAL_INDEPENDENCE"
	FactorFreshnessReplayRevocation = "FRESHNESS_REPLAY_REVOCATION"
	FactorBehavioralReputation     = "BEHAVIORAL_REPUTATION"
	FactorEventConsistency         = "EVENT_CONSISTENCY"
	FactorContextualConfidence     = "CONTEXTUAL_CONFIDENCE"
)
