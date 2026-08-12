package v2x

// witness.go — RM2-12C Commit 2: LocationWitness evidence (FR-11/D8) +
// six-dimensional failure-domain keys (FR-8/INV-5) + integration with the
// 12B physical root and the 12A sensor provenance dimensions.
//
// Witness classes (frozen): RSU_SIGNED_LOCATION_WITNESS / CO_LOCATION_EDGE /
// INFRA_TRAFFIC_STATE. A witness is an EXTERNAL anchor for "self-proclaimed
// position" — never a trivial third-party claim; the SIMULATED flag is
// mandatory honest labelling.
//
// Six-dimensional evidence graph (FR-8): physical_root / admin_domain /
// credential_root / sensor_root / collection_path / derivation_root. Two
// sources sharing ANY of these dimensions are NOT failure-domain separated
// for that dimension; diversity quorum counts sources that differ on the
// effective dimension set.

// WitnessClass enumerates the LocationWitness evidence types (FR-11).
const (
	WitnessClassRSUSigned   = "RSU_SIGNED_LOCATION_WITNESS"
	WitnessClassCoLocation  = "CO_LOCATION_EDGE"
	WitnessClassInfraTraffic = "INFRA_TRAFFIC_STATE"
)

// LocationWitness is the external location-witness evidence record (FR-11).
type LocationWitness struct {
	WitnessID         string  `json:"witness_id"`
	WitnessClass      string  `json:"witness_class"`
	SubjectPseudonym  string  `json:"subject_pseudonym"`
	RoadSegment       string  `json:"road_segment"`
	ObservedAt        string  `json:"observed_at"` // RFC3339
	ObservationMethod string  `json:"observation_method"`
	UncertaintyM      float64 `json:"uncertainty_m"`
	Confidence        float64 `json:"confidence"`
	Provenance        string  `json:"provenance"`
	Signature         string  `json:"signature"`
	Simulated         bool    `json:"simulated"` // MUST be true for simulation
}

// Validate enforces the witness contract: known class + honest labelling.
func (w LocationWitness) Validate() error {
	switch w.WitnessClass {
	case WitnessClassRSUSigned, WitnessClassCoLocation, WitnessClassInfraTraffic:
	default:
		return errUnknownWitnessClass(w.WitnessClass)
	}
	if w.Simulated && w.Signature == "" {
		return errSimulatedWitnessNeedsSignature(w.WitnessID)
	}
	if w.WitnessClass == WitnessClassRSUSigned && !w.Simulated && w.Signature == "" {
		return errRSUSignatureRequired(w.WitnessID)
	}
	return nil
}

// WitnessProvider is the witness evidence boundary (SIMULATED in this task;
// a production provider would consume real RSU/road-sensor feeds).
type WitnessProvider interface {
	// Provide returns witness evidence for a subject/segment/time window.
	Provide(subject, roadSegment, observedAt string) ([]LocationWitness, error)
}

// SyntheticWitnessProvider is the labelled SIMULATED provider (FR-11).
type SyntheticWitnessProvider struct{}

var _ WitnessProvider = (*SyntheticWitnessProvider)(nil)

func (SyntheticWitnessProvider) Provide(subject, roadSegment, observedAt string) ([]LocationWitness, error) {
	return []LocationWitness{{
		WitnessID: "WIT-SIM-" + subject + "-" + roadSegment,
		WitnessClass: WitnessClassRSUSigned,
		SubjectPseudonym: subject,
		RoadSegment: roadSegment,
		ObservedAt: observedAt,
		ObservationMethod: "SIMULATED_RSU_RANGE_AND_BEARING",
		UncertaintyM: 5, Confidence: 0.9,
		Provenance: "sim://rsu",
		Signature: "sim-signature-" + subject + "-" + roadSegment,
		Simulated: true,
	}}, nil
}

// SixDimensionalKey builds the canonical failure-domain key for one source.
// The PHYSICAL ROOT is the dominant dimension (12B collapse semantics): a
// non-empty root determines the domain — same root ⇒ same domain regardless
// of credential/sensor/derivation differences. Only when the root is unknown
// does the key fall back to the remaining dimensions.
func SixDimensionalKey(physicalRoot, adminDomain, credentialRoot string, prov *SensorProvenance) string {
	if physicalRoot != "" {
		return "root:" + physicalRoot
	}
	return SixDimensionalKeyDetailed("", adminDomain, credentialRoot, prov)
}

// SixDimensionalKeyDetailed builds the full six-dimensional key (FR-8) for
// fine-grained separation checks between different physical roots.
func SixDimensionalKeyDetailed(physicalRoot, adminDomain, credentialRoot string, prov *SensorProvenance) string {
	sr, cp, dr := "<none>", "<none>", "<none>"
	if prov != nil {
		sr, cp, dr = prov.SensorRoot, prov.CollectionPath, prov.DerivationRoot
	}
	return "root:" + physicalRoot + ";admin:" + adminDomain + ";cred:" + credentialRoot +
		";sensor:" + sr + ";path:" + cp + ";deriv:" + dr
}

// SourceDims is the six-dimensional attribute set for separation checks.
type SourceDims struct {
	PhysicalRoot   string
	AdminDomain    string
	CredentialRoot string
	SensorRoot     string
	CollectionPath string
	DerivationRoot string
}

// SourcesSeparated implements INV-5 separation: two sources are
// failure-domain separated iff (a) they have DIFFERENT non-empty physical
// roots AND (b) they share NO other non-empty dimension. Same physical root,
// same admin domain, or same sensor root ⇒ NOT separated (no fabricated
// diversity).
func SourcesSeparated(a, b SourceDims) bool {
	if a.PhysicalRoot != "" && b.PhysicalRoot != "" {
		if a.PhysicalRoot == b.PhysicalRoot {
			return false
		}
	} else if a.PhysicalRoot == "" && b.PhysicalRoot == "" {
		return false // neither root resolved ⇒ cannot claim separation
	}
	share := func(x, y string) bool { return x != "" && x == y }
	if share(a.AdminDomain, b.AdminDomain) || share(a.SensorRoot, b.SensorRoot) ||
		share(a.CollectionPath, b.CollectionPath) || share(a.DerivationRoot, b.DerivationRoot) ||
		share(a.CredentialRoot, b.CredentialRoot) {
		return false
	}
	return true
}

// CountSeparatedDomains collapses a set of six-dimensional keys to the number
// of genuinely separated failure domains (INV-5): identical keys count once.
func CountSeparatedDomains(keys []string) int {
	seen := map[string]struct{}{}
	for _, k := range keys {
		seen[k] = struct{}{}
	}
	return len(seen)
}

// errUnknownWitnessClass is a sentinel for unknown witness classes.
type witnessErr string

func errUnknownWitnessClass(c string) error        { return witnessErr("unknown witness_class " + c) }
func errSimulatedWitnessNeedsSignature(id string) error {
	return witnessErr("simulated witness must carry a labelled signature: " + id)
}
func errRSUSignatureRequired(id string) error {
	return witnessErr("non-simulated RSU witness requires a signature: " + id)
}
func (e witnessErr) Error() string { return string(e) }
