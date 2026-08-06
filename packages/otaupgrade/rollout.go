package otaupgrade

import "fmt"

// ===========================================================================
// FleetRolloutWave (V2.4 §78.5)
// ===========================================================================

// RolloutObservation is one fleet-level outcome used to decide wave health.
type RolloutObservation struct {
	VehicleID    string // 0x64
	Succeeded    bool
	CriticalFail bool // e.g. measurement divergence, safety alert, rollback required
}

// FleetRolloutWave is a bounded fleet rollout segment (V2.4 §78.5). It is the
// carrier of automatic-pause policy: when critical failures cross the
// critical_failure_threshold, the wave auto-pauses and the campaign must stop
// the next wave (no manual-frontend-only override, §78.6).
type FleetRolloutWave struct {
	WaveID                   string // 0x64
	CampaignID               string // 0x64
	VehicleScopeRoot         string // 0x64
	MaxPercentagePct         uint16 // maximum_percentage
	MinObservationWindow     uint64 // minimum_observation_window (seconds)
	SuccessThreshold         uint32
	CriticalFailureThreshold uint32
	AutomaticPausePolicyID   string // 0x64
	Status                   WaveStatus
	Observed                 []RolloutObservation
	ObservedSince            uint64 // first observation unix
}

// RecordObservation appends a fleet outcome and re-evaluates the wave.
func (w *FleetRolloutWave) RecordObservation(obs RolloutObservation, now uint64) error {
	if w == nil {
		return fmt.Errorf("otaupgrade: wave nil")
	}
	if w.Status != WaveActive && w.Status != WaveObserving {
		return fmt.Errorf("otaupgrade: cannot record observation while wave status is %s", w.Status)
	}
	if w.ObservedSince == 0 {
		w.ObservedSince = now
	}
	w.Observed = append(w.Observed, obs)
	return nil
}

// Evaluate decides the wave state from accumulated observations per §78.5/§78.6:
//   - once critical failures reach critical_failure_threshold => PAUSED (and
//     the caller MUST stop the next wave; no manual-frontend-only override).
//   - otherwise if success count reaches success_threshold && minimum
//     observation window elapsed => PASSED (may close).
//   - else OBSERVING.
func (w *FleetRolloutWave) Evaluate(now uint64) WaveStatus {
	if w == nil {
		return WaveFailed
	}
	var success, critical int
	for _, o := range w.Observed {
		if o.CriticalFail {
			critical++
		}
		if o.Succeeded {
			success++
		}
	}
	if w.CriticalFailureThreshold > 0 && uint32(critical) >= w.CriticalFailureThreshold {
		w.Status = WavePaused
		return w.Status
	}
	if w.MinObservationWindow > 0 && now < w.ObservedSince+w.MinObservationWindow {
		w.Status = WaveObserving
		return w.Status
	}
	if uint32(success) >= w.SuccessThreshold {
		w.Status = WavePassed
		return w.Status
	}
	w.Status = WaveObserving
	return w.Status
}

// ValidatePermitsNextWave returns an error if the wave's health gate fails
// such that the next wave must not start. A PAUSED wave or any critical
// failure at/over threshold blocks the next wave (V2.4 §78.6: Gate失败后停止
// 下一波，不得只靠人工前端按钮继续).
func (w *FleetRolloutWave) ValidatePermitsNextWave() error {
	if w == nil {
		return nil // no prior wave => fresh campaign may start
	}
	if w.Status == WavePaused || w.Status == WaveFailed {
		return fmt.Errorf("otaupgrade: wave %s blocked next wave (campaign must not continue until health gate passes)", w.Status)
	}
	return nil
}

// AutoPauseTriggered reports whether the wave auto-paused due to critical
// failures (not an operator action).
func (w *FleetRolloutWave) AutoPauseTriggered() bool {
	if w == nil {
		return false
	}
	if w.Status != WavePaused {
		return false
	}
	var critical int
	for _, o := range w.Observed {
		if o.CriticalFail {
			critical++
		}
	}
	return w.CriticalFailureThreshold > 0 && uint32(critical) >= w.CriticalFailureThreshold
}

// MarkClosed closes a passed wave.
func (w *FleetRolloutWave) MarkClosed() error {
	if w.Status != WavePassed {
		return fmt.Errorf("otaupgrade: only PASSED wave can be closed, got %s", w.Status)
	}
	w.Status = WaveClosed
	return nil
}

// CampaignRolloutState ties a campaign to its sequence of waves and enforces
// that the next wave is only released once the health gate permits.
type CampaignRolloutState struct {
	CampaignID string // 0x64
	Waves      []*FleetRolloutWave
	Seq        uint32
}

// NextWavePlanned returns a new wave in PLANNED state if the previous wave's
// health gate permits continuation.
func (c *CampaignRolloutState) NextWavePlanned(maxPct uint16, successThresh, critThresh uint32, window uint64, pausePolicyID string) (*FleetRolloutWave, error) {
	if c == nil {
		return nil, fmt.Errorf("otaupgrade: rollout state nil")
	}
	// The immediately preceding wave (if any) must permit the next wave.
	if len(c.Waves) > 0 {
		if err := c.Waves[len(c.Waves)-1].ValidatePermitsNextWave(); err != nil {
			return nil, err
		}
	}
	c.Seq++
	w := &FleetRolloutWave{
		WaveID:                   stableHash("WAVE", c.CampaignID, itoa(uint64(c.Seq))),
		CampaignID:               c.CampaignID,
		MaxPercentagePct:         maxPct,
		MinObservationWindow:     window,
		SuccessThreshold:         successThresh,
		CriticalFailureThreshold: critThresh,
		AutomaticPausePolicyID:   pausePolicyID,
		Status:                   WavePlanned,
	}
	c.Waves = append(c.Waves, w)
	return w, nil
}
