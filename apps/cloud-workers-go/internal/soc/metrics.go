// Package soc implements the WP9 Evidence / Observability / SOC capabilities
// (04 §WP9 / kanban t_3aba016d): a durable evidence outbox, an anchor
// reconciler that makes missing objects discoverable, Prometheus-renderable
// metrics, routeable alerts, incident cases, and independently-verifiable
// audit export bundles.
package soc

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// metricLabel is a key/value label attached to a metric sample.
type metricLabel struct{ k, v string }

// metricSample is one rendered value with its labels.
type metricSample struct {
	name   string
	help   string
	typ    string
	labels []metricLabel
	value  float64
}

// Metrics is a small dependency-free registry that renders Prometheus text
// format. It intentionally avoids pulling an external Prometheus client so the
// SOC package builds and tests offline; the output is valid for a /metrics
// endpoint exposed by the cloud API.
type Metrics struct {
	mu      sync.Mutex
	samples []metricSample
}

// NewMetrics returns an empty Metrics registry.
func NewMetrics() *Metrics { return &Metrics{} }

// Counter increments (or sets) a named counter sample.
func (m *Metrics) Counter(name, help string, value float64, labels map[string]string) {
	m.set(name, help, "counter", value, labels)
}

// Gauge sets a named gauge sample.
func (m *Metrics) Gauge(name, help string, value float64, labels map[string]string) {
	m.set(name, help, "gauge", value, labels)
}

func (m *Metrics) set(name, help, typ string, value float64, labels map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ls := make([]metricLabel, 0, len(labels))
	for k, v := range labels {
		ls = append(ls, metricLabel{k, v})
	}
	m.samples = append(m.samples, metricSample{name: name, help: help, typ: typ, labels: ls, value: value})
}

// Render produces Prometheus text-format output (sorted by name+labels for
// determinism so audits can diff a snapshot).
func (m *Metrics) Render() string {
	m.mu.Lock()
	cp := make([]metricSample, len(m.samples))
	copy(cp, m.samples)
	m.mu.Unlock()

	sort.SliceStable(cp, func(i, j int) bool {
		if cp[i].name != cp[j].name {
			return cp[i].name < cp[j].name
		}
		var il, jl []string
		for _, l := range cp[i].labels {
			il = append(il, fmt.Sprintf("%s=%q", l.k, l.v))
		}
		for _, l := range cp[j].labels {
			jl = append(jl, fmt.Sprintf("%s=%q", l.k, l.v))
		}
		return strings.Join(il, ",") < strings.Join(jl, ",")
	})

	var b strings.Builder
	seen := map[string]bool{}
	for _, s := range cp {
		if !seen[s.name] {
			fmt.Fprintf(&b, "# HELP %s %s\n", s.name, s.help)
			fmt.Fprintf(&b, "# TYPE %s %s\n", s.name, s.typ)
			seen[s.name] = true
		}
		b.WriteString(s.name)
		if len(s.labels) > 0 {
			var parts []string
			for _, l := range s.labels {
				parts = append(parts, fmt.Sprintf("%s=%q", l.k, l.v))
			}
			b.WriteString("{" + strings.Join(parts, ",") + "}")
		}
		fmt.Fprintf(&b, " %g\n", s.value)
	}
	return b.String()
}
