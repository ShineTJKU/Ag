package otaupgrade

import "fmt"

// ===========================================================================
// CampaignHealthGate (V2.4 §78.6)
// ===========================================================================

// CampaignHealth is the aggregated fleet-health signal feeding the gate.
// All signals are fail-open-safe: a high (bad) value drives the gate to pause.
type CampaignHealth struct {
	ProcessedVehicles   uint32 // vehicles observed in the gate window
	InstallSuccess      uint32 // successfully installed
	RollbackCount       uint32 // vehicles that required rollback
	EcuMeasurementDiff  uint32 // measurement divergence detections
	NewFaultCodes       uint32 // newly surfaced fault codes
	VehicleAvailability uint32 // vehicles unavailable / offline unexpectedly
	AdverseTrustEvents  uint32 // adverse or critical TrustEvents from aegisdrive/trust
	SafetyAlerts        uint32 // incidents / safety alerts (highest weight)
}

// CampaignHealthGate evaluates a campaign's health from fleet signals and
// decides whether the rollout may continue. Per §78.6 the decision feeds the
// wave gate — a failure stops the next wave and MUST NOT be overridden by a
// manual frontend button alone.
//
// Policy is expressed as ratios (0..1, fail-open: >= threshold => fail) and an
// absolute critical threshold for safety alerts.
type CampaignHealthGate struct {
	MaxRollbackRate        float64 // rollback_count / processed
	MaxMeasurementDiffRate float64 // ecu_measurement_diff / processed
	MaxNewFaultRate        float64 // new_fault_codes / processed
	MaxUnavailableRate     float64 // vehicle_unavailable / processed
	MaxAdverseEventRate    float64 // adverse_trust_events / processed
	CriticalSafetyAlerts   uint32  // any safety alert >= this is FAIL (auto-pause)
	MinProcessed           uint32  // below this, no exposure => treat as observing
}

// Evaluate returns the health verdict from the supplied fleet signals.
//
// Verdict semantics:
//   - HealthPause : an auto-pause-worthy degradation (one of the ratio
//     thresholds crossed, or a critical safety alert). The wave must stop.
//   - HealthFail  : reserved for catastrophic signals (safety alert beyond
//     critical). In this library both Pause and Fail gate the next wave.
//   - HealthPass  : healthy within window bounds.
func (g *CampaignHealthGate) Evaluate(h *CampaignHealth) HealthVerdict {
	if g == nil || h == nil {
		return HealthFail
	}
	if h.ProcessedVehicles < g.MinProcessed {
		// Insufficient exposure to make a stable call — keep observing.
		return HealthPass
	}
	if h.SafetyAlerts >= g.CriticalSafetyAlerts && g.CriticalSafetyAlerts > 0 {
		return HealthFail
	}
	proc := float64(h.ProcessedVehicles)
	if frac(h.RollbackCount, proc, g.MaxRollbackRate) ||
		frac(h.EcuMeasurementDiff, proc, g.MaxMeasurementDiffRate) ||
		frac(h.NewFaultCodes, proc, g.MaxNewFaultRate) ||
		frac(h.VehicleAvailability, proc, g.MaxUnavailableRate) ||
		frac(h.AdverseTrustEvents, proc, g.MaxAdverseEventRate) {
		return HealthPause
	}
	return HealthPass
}

// frac reports whether rate >= threshold (fail-open: any threshold <= 0 is
// treated as "no limit", i.e. false).
func frac(count uint32, proc float64, threshold float64) bool {
	if threshold <= 0 {
		return false
	}
	if proc <= 0 {
		return false
	}
	return float64(count)/proc >= threshold
}

// GateIsPassing reports whether the health gate lets the rollout continue.
func (g *CampaignHealthGate) GateIsPassing(v HealthVerdict) bool {
	return v == HealthPass
}

// CampaignHealthAutoPause couples the health gate to the campaign: when the
// gate pauses, the campaign transitions to PAUSED (downstream waves blocked).
func HealthAutoPauseCampaign(c *UpgradeCampaign, g *CampaignHealthGate, h *CampaignHealth) (HealthVerdict, error) {
	if c == nil || g == nil || h == nil {
		return HealthFail, fmt.Errorf("otaupgrade: campaign, gate and health signals required")
	}
	v := g.Evaluate(h)
	if v == HealthPause || v == HealthFail {
		// Gate failure stops the campaign independent of any frontend button.
		if err := c.PauseCampaign(); err != nil {
			return v, fmt.Errorf("otaupgrade: health gate pause campaign: %w", err)
		}
	}
	return v, nil
}

// CampaignHealthReport is the auditor-facing snapshot of a health evaluation.
type CampaignHealthReport struct {
	CampaignID    string // 0x64
	WaveID        string // 0x64
	Verdict       HealthVerdict
	Processed     uint32
	RollbackCount uint32
	SafetyAlerts  uint32
}

// BuildCampaignHealthReport summarizes a gate evaluation into an auditable
// record.
func (g *CampaignHealthGate) BuildCampaignHealthReport(campaignID, waveID string, h *CampaignHealth) *CampaignHealthReport {
	v := HealthPass
	if h != nil {
		v = g.Evaluate(h)
	}
	r := &CampaignHealthReport{
		CampaignID: campaignID,
		WaveID:     waveID,
		Verdict:    v,
	}
	if h != nil {
		r.Processed = h.ProcessedVehicles
		r.RollbackCount = h.RollbackCount
		r.SafetyAlerts = h.SafetyAlerts
	}
	return r
}
