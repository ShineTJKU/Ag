// Package g8 is the G8-RESEARCH experiment suite (trustbase plan step 8).
//
// HARD BOUNDARY: this suite drives the REAL production decision logic
// (evidencev29 settlement, authorityruntime V2X/Trust canonical adapters,
// internal/v2x TrustPolicy, digitalkey guards) through three experiment groups
// and measures the target metrics. It does NOT modify any production design,
// contract, chain config or migration. Ablation conditions and attack scenarios
// are constructed at the HARNESS LEVEL (feeding/omitting the real defense inputs
// a call-site would receive) — never by editing the components under test.
// Anything the harness cannot drive with real production logic is reported as a
// limitation (fail-closed), never faked.
package g8

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// Wiring enumerates the system-under-test configurations (Group 2 ablation).
type Wiring string

const (
	WiringFull          Wiring = "FULL"
	WiringNoSettlement  Wiring = "-SETTLEMENT"
	WiringNoRepFeedback Wiring = "-REPUTATION_FEEDBACK"
	WiringNoBinding     Wiring = "-BINDING"
	WiringNoCapEpoch    Wiring = "-CAPABILITY_EPOCH"
	WiringNoFinality    Wiring = "-CHAIN_FINALITY"
	WiringBaseline      Wiring = "BASELINE" // evidence->chain store only, no feedback loop
)

// AllWirings is the canonical ablation order (full first, baseline last).
var AllWirings = []Wiring{
	WiringFull, WiringNoSettlement, WiringNoRepFeedback,
	WiringNoBinding, WiringNoCapEpoch, WiringNoFinality, WiringBaseline,
}

// Config carries the experiment wiring flags fed to the harness call-sites.
// Defaults mirror FULL (all safeguards).
type Config struct {
	SettlementFeedback bool
	ReputationFeedback bool // settlement/events tighten reputation for next auth
	BindingCheck       bool
	CapabilityEpoch    bool
	ChainFinalityGate  bool // §45 finality predicate on the anchor receipt
}

// DefaultFullConfig returns the FULL (all-safeguards) configuration.
func DefaultFullConfig() Config {
	return Config{
		SettlementFeedback: true,
		ReputationFeedback: true,
		BindingCheck:       true,
		CapabilityEpoch:    true,
		ChainFinalityGate:  true,
	}
}

// ConfigForWiring maps a wiring selector to a concrete configuration.
func ConfigForWiring(w Wiring) Config {
	switch w {
	case WiringBaseline:
		return Config{} // no feedback chain at all
	case WiringNoSettlement:
		c := DefaultFullConfig()
		c.SettlementFeedback = false
		return c
	case WiringNoRepFeedback:
		c := DefaultFullConfig()
		c.ReputationFeedback = false
		return c
	case WiringNoBinding:
		c := DefaultFullConfig()
		c.BindingCheck = false
		return c
	case WiringNoCapEpoch:
		c := DefaultFullConfig()
		c.CapabilityEpoch = false
		return c
	case WiringNoFinality:
		c := DefaultFullConfig()
		c.ChainFinalityGate = false
		return c
	default: // FULL
		return DefaultFullConfig()
	}
}

// ---------------------------------------------------------------------------
// DecisionRecord / MetricCollector — measured experiment outputs.
// ---------------------------------------------------------------------------

type DecisionRecord struct {
	Step       string
	Domain     string
	Subject    string
	Decision   string // ALLOW / CANDIDATE / DENY / FROZEN / DEGRADE
	Reason     string
	ScoreAfter float64
	At         time.Time
}

// MetricCollector accumulates the target metrics for one run.
type MetricCollector struct {
	mu                  sync.Mutex
	Auth                []DecisionRecord
	SettlementSteps     []string
	TotalAuth           int
	FalseDeny           int // legitimate subject wrongly denied
	FalseTrust          int // attacker wrongly allowed/trusted
	RepeatAttackSuc     int // repeated attack still succeeded
	AuditReconstructOK  int
	AuditTotal          int
	AuthLatencyMS       []float64
	SettlementLatencyMS float64
	StatePropLatencyMS  float64
	RevocationLatencyMS float64
	CrossDomainFrozen   int // V2X issue wrongly froze DigitalKey/OTA
}

func NewMetricCollector() *MetricCollector { return &MetricCollector{} }

func (m *MetricCollector) recordAuth(d DecisionRecord) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Auth = append(m.Auth, d)
	m.TotalAuth++
	if d.Decision == "FalseDeny" {
		m.FalseDeny++
	}
	if d.Decision == "FalseTrust" {
		m.FalseTrust++
	}
}

func (m *MetricCollector) addSettlementStep(s string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.SettlementSteps = append(m.SettlementSteps, s)
}

func (m *MetricCollector) addLatency(ms float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.AuthLatencyMS = append(m.AuthLatencyMS, ms)
}

func (m *MetricCollector) settleLatency(ms float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.SettlementLatencyMS += ms
}

func (m *MetricCollector) stateProp(ms float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.StatePropLatencyMS += ms
}

func (m *MetricCollector) revokeLatency(ms float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.RevocationLatencyMS += ms
}

func (m *MetricCollector) audit(ok, total int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.AuditReconstructOK += ok
	m.AuditTotal += total
}

func (m *MetricCollector) crossDomainFreeze(n int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CrossDomainFrozen += n
}

func (m *MetricCollector) avgLatency() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.AuthLatencyMS) == 0 {
		return 0
	}
	s := 0.0
	for _, v := range m.AuthLatencyMS {
		s += v
	}
	return s / float64(len(m.AuthLatencyMS))
}

// Summary renders a compact human-readable result line.
func (m *MetricCollector) Summary() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return fmt.Sprintf(
		"auth=%d false_deny=%d false_trust=%d repeat_ok=%d audit=%d/%d avg_lat=%.1fms settle=%.1fms prop=%.1fms revoke=%.1fms cross_freeze=%d",
		m.TotalAuth, m.FalseDeny, m.FalseTrust, m.RepeatAttackSuc,
		m.AuditReconstructOK, m.AuditTotal, m.avgLatency(),
		m.SettlementLatencyMS, m.StatePropLatencyMS, m.RevocationLatencyMS,
		m.CrossDomainFrozen,
	)
}

// AblationResult is one row of the Group-2 comparison table.
type AblationResult struct {
	Wiring          Wiring
	FalseAuthRate   float64 // share of attacker requests wrongly allowed/trusted
	FalseDenyRate   float64 // share of legit requests wrongly denied
	RevokeLatencyMS float64
	RepeatSuc       int
	CrossDomainRate float64
	AuditReconRate  float64
	AvgLatencyMS    float64
}

// sortWirings keeps the ablation table in canonical order.
func sortWirings(rs []AblationResult) {
	sort.SliceStable(rs, func(i, j int) bool {
		return wiringIndex(rs[i].Wiring) < wiringIndex(rs[j].Wiring)
	})
}

func wiringIndex(w Wiring) int {
	for i, x := range AllWirings {
		if x == w {
			return i
		}
	}
	return len(AllWirings)
}
