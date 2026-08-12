package v2x

// diversity_metrics.go — RM2-12C Commit 3: B0-B5 ablation (FR-19), PDAF
// (FR-18), and the two-layer metrics tables.
//
// Discipline (R-Q3/R-Q4 frozen):
//   - "16→1" is a THEORETICAL EXPECTATION (hypothesis). Every experiment data
//     cell stays TBD until real runs produce numbers; the ablation engine
//     here is deterministic SIMULATION over the attack topology
//     (N attackers × G gateways × C credentials) with honest SIMULATED labels.
//   - PDAF = (counted independent malicious observation subjects) /
//     (true malicious physical subjects). B4 root collapse should drive PDAF
//     toward 1.0; B0 credential-count majority yields PDAF = G×C.

// AblationBaseline enumerates the six ablation tiers (FR-19 / R-Q4).
type AblationBaseline int

const (
	BaselineB0SignatureOnly AblationBaseline = iota // B0: signature-valid only
	BaselineB1CredentialMajority                    // B1: credential-count majority
	BaselineB2ReputationWeighted                    // B2: reputation-weighted voting
	BaselineB3PseudonymDedup                        // B3: pseudonym-level dedup
	BaselineB4PhysicalRootCollapse                  // B4: physical-root collapse only
	BaselineB5FullChain                             // B5: AegisDrive full chain
)

// AblationNames for the comparison table.
var AblationNames = map[AblationBaseline]string{
	BaselineB0SignatureOnly:     "B0 Signature-valid only",
	BaselineB1CredentialMajority: "B1 Credential-count majority",
	BaselineB2ReputationWeighted: "B2 Reputation-weighted voting",
	BaselineB3PseudonymDedup:     "B3 Pseudonym-level dedup",
	BaselineB4PhysicalRootCollapse: "B4 Physical-root collapse only",
	BaselineB5FullChain:          "B5 AegisDrive full chain",
}

// AttackTopology is one simulated attack scenario (T2/T3/T7-style):
//
//	N attackers (true physical subjects), each with G gateways, each gateway
//	with C credentials/pseudonyms. Honest sources are not part of this count.
type AttackTopology struct {
	Attackers   int // true physical subjects (N)
	Gateways    int // per attacker (G)
	Credentials int // per gateway (C)
}

// CountedObservations returns how many "independent observation subjects" the
// baseline would count for the topology (the PDAF numerator).
func CountedObservations(t AttackTopology, b AblationBaseline) int {
	totalCreds := t.Attackers * t.Gateways * t.Credentials
	switch b {
	case BaselineB0SignatureOnly, BaselineB1CredentialMajority:
		return totalCreds
	case BaselineB2ReputationWeighted:
		// High-reputation attacker still gets full count (reputation cannot
		// detect the Sybil itself).
		return totalCreds
	case BaselineB3PseudonymDedup:
		// Pseudonym-level dedup removes duplicate pseudonyms but each gateway
		// credential is a distinct pseudonym here.
		return totalCreds
	case BaselineB4PhysicalRootCollapse, BaselineB5FullChain:
		return t.Attackers // root collapse: 1 unit per physical root
	default:
		return 0
	}
}

// PDAF computes the Physical-to-Digital Amplification Factor for a baseline:
// counted independent malicious subjects / true malicious physical subjects.
// B4/B5 with root collapse ⇒ PDAF = 1.0 (no amplification); B0 ⇒ G×C.
func PDAF(t AttackTopology, b AblationBaseline) float64 {
	if t.Attackers <= 0 {
		return 0
	}
	return float64(CountedObservations(t, b)) / float64(t.Attackers)
}

// AblationRow is one line of the B0-B5 comparison table (FR-19).
type AblationRow struct {
	Baseline    AblationBaseline
	Name        string
	Counted     int
	PDAF        float64
	ConfirmedEvents int // placeholder for attack-injection runs (TBD)
}

// RunAblation builds the B0-B5 comparison table for one topology. The
// ConfirmedEvents column is a SIMULATED estimate (the actual attack-injection
// E2E fills it); all experiment data outside this deterministic count is TBD.
func RunAblation(t AttackTopology) []AblationRow {
	rows := make([]AblationRow, 0, 6)
	for b := BaselineB0SignatureOnly; b <= BaselineB5FullChain; b++ {
		rows = append(rows, AblationRow{
			Baseline: b,
			Name:     AblationNames[b],
			Counted:  CountedObservations(t, b),
			PDAF:     PDAF(t, b),
		})
	}
	return rows
}

// SafetyMetric names for the two-layer metric tables (FR-18).
const (
	SafetyMetricFECR       = "False Event Confirmation Rate"
	SafetyMetricSAF        = "Sybil Amplification Factor"
	SafetyMetricIRCE       = "Independent Root Count Error"
	SafetyMetricTTC        = "Time to Corroborate"
	SafetyMetricTTD        = "Time to Dispute"
	SafetyMetricFP         = "False Positive count"
	SafetyMetricFN         = "False Negative count"
)

// TrafficMetric names (FR-18).
const (
	TrafficMetricRDR      = "Route Diversion Rate"
	TrafficMetricTTI      = "Travel Time Increase"
	TrafficMetricAVC      = "Affected Vehicle Count"
	TrafficMetricRLR      = "Road Load Redistribution"
	TrafficMetricAAF      = "Attack Amplification Factor"
)

// TwoLayerMetricTable is the output structure. Experiment cells are TBD until
// real runs fill them (R-Q3 discipline: never pre-write results).
type TwoLayerMetricTable struct {
	Safety   map[string]float64 `json:"safety"`
	Traffic  map[string]float64 `json:"traffic"`
	Measured bool               `json:"measured"` // false until a real run fills data
}

// NewEmptyMetricTable returns a table with all cells TBD (Measured=false).
func NewEmptyMetricTable() TwoLayerMetricTable {
	return TwoLayerMetricTable{
		Safety: map[string]float64{
			SafetyMetricFECR: -1, SafetyMetricSAF: -1, SafetyMetricIRCE: -1,
			SafetyMetricTTC: -1, SafetyMetricTTD: -1, SafetyMetricFP: -1, SafetyMetricFN: -1,
		},
		Traffic: map[string]float64{
			TrafficMetricRDR: -1, TrafficMetricTTI: -1, TrafficMetricAVC: -1,
			TrafficMetricRLR: -1, TrafficMetricAAF: -1,
		},
		Measured: false,
	}
}
