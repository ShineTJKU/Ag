package v2x

// location_provenance.go — RM2-12A Commit B: Sensor Provenance processing +
// sensor_consistency_digest (FR-2 / FR-15) + failure-domain independence
// assessment (INV-7).
//
// Paper anchor (must hold in code, §0.2 / FR-15):
//
//	Sensor Consistency ≠ Sensor Independence
//
// sensor_consistency_digest commits to WHICH inputs and WHICH rules produced a
// LocationIntegrityState — it proves "the system used these inputs/rules to
// reach this state", it does NOT prove "the sensors told the truth".
//
// AssessProvenanceIndependence detects pseudo-independence: two sources that
// share a sensor_root / trust_domain / derivation_root are ONE failure domain
// no matter how consistent their values look (S3 same-provider falsification,
// S4 whole-provider compromise). Raw sample VALUES never enter any digest.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// ConsistencyDigestDomainSep is the frozen domain-separation prefix for
// sensor consistency digests (design §3.5 / FR-2).
const ConsistencyDigestDomainSep = "aegisdrive-v2x-sensor-consistency-v1\x00"

// ConsistencyDigest computes the deterministic, non-reversible digest that
// commits to the exact input set (provenance) and rule set used to derive a
// LocationIntegrityState. Deterministic: identical inputs ⇒ identical digest
// (restart/replay determinism). Non-reversible: it contains provider
// metadata + freshness classes + uncertainty classes + provenance roots —
// never raw sensor sample values.
func ConsistencyDigest(provenance []SensorProvenance, rules []string, state LocationIntegrityState) string {
	h := sha256.New()
	h.Write([]byte(ConsistencyDigestDomainSep))
	// Provenance is hashed in a canonical order (sorted by source_type then
	// provider_id) so map/collection ordering can never change the digest.
	pp := append([]SensorProvenance(nil), provenance...)
	sort.Slice(pp, func(i, j int) bool {
		if pp[i].SourceType != pp[j].SourceType {
			return pp[i].SourceType < pp[j].SourceType
		}
		return pp[i].ProviderID < pp[j].ProviderID
	})
	for _, p := range pp {
		h.Write([]byte(p.SourceType))
		h.Write([]byte{0})
		h.Write([]byte(p.ProviderID))
		h.Write([]byte{0})
		h.Write([]byte(p.TrustDomain))
		h.Write([]byte{0})
		h.Write([]byte(p.SensorRoot))
		h.Write([]byte{0})
		h.Write([]byte(p.CollectionPath))
		h.Write([]byte{0})
		h.Write([]byte(p.DerivationRoot))
		h.Write([]byte{0})
		h.Write([]byte(p.AttestationState))
		h.Write([]byte{0})
		h.Write([]byte(p.Freshness))
		h.Write([]byte{0})
		h.Write([]byte(fmt.Sprintf("%t", p.Simulated)))
		h.Write([]byte{0})
		h.Write([]byte(p.ObservedAt))
		h.Write([]byte{0})
	}
	// Rules (canonical order) + resulting state are committed too: the digest
	// proves which rules ran, not that the rules were "right".
	rs := append([]string(nil), rules...)
	sort.Strings(rs)
	for _, r := range rs {
		h.Write([]byte("rule:"))
		h.Write([]byte(r))
		h.Write([]byte{0})
	}
	h.Write([]byte("state:"))
	h.Write([]byte(string(state)))
	return hex.EncodeToString(h.Sum(nil))
}

// IndependenceSummary quantifies the failure-domain structure of a provenance
// set (INV-7 / FR-15). The DISTINCT FAILURE DOMAIN count is the number of
// genuinely independent observation sources — NOT the number of messages.
type IndependenceSummary struct {
	SourceCount               int // total sources
	DistinctSensorRoots       int
	DistinctTrustDomains      int
	DistinctDerivationRoots   int
	DistinctFailureDomains    int // unique (sensor_root, trust_domain, derivation_root) combos
	PseudoIndependentSources  int // sources sharing a domain with another (counted as "independent" naively)
}

// AssessProvenanceIndependence classifies how many truly independent failure
// domains a provenance set represents. Two sources with the same
// sensor_root (or same trust_domain AND derivation_root) are ONE domain:
// internally consistent values from them are NOT independent corroboration
// (S3 same-provider falsification; S4 whole-provider compromise).
func AssessProvenanceIndependence(provenance []SensorProvenance) IndependenceSummary {
	res := IndependenceSummary{SourceCount: len(provenance)}
	roots := map[string]struct{}{}
	domains := map[string]struct{}{}
	derivs := map[string]struct{}{}
	combos := map[string]struct{}{}
	for _, p := range provenance {
		r := p.SensorRoot
		if r == "" {
			r = "<empty>"
		}
		roots[r] = struct{}{}
		domains[p.TrustDomain] = struct{}{}
		d := p.DerivationRoot
		if d == "" {
			d = "<empty>"
		}
		derivs[d] = struct{}{}
		// Failure-domain key: a non-empty sensor_root ALWAYS dominates (same
		// physical source root ⇒ same failure domain, even with different
		// derivation algorithms — a compromised provider can run any
		// algorithms, S3/S4). Only when sensor_root is absent do we fall back
		// to (trust_domain, derivation_root).
		var key string
		if p.SensorRoot != "" {
			key = "root:" + p.SensorRoot
		} else {
			key = "td:" + p.TrustDomain + "\x00deriv:" + p.DerivationRoot
		}
		combos[key] = struct{}{}
	}
	res.DistinctSensorRoots = len(roots)
	res.DistinctTrustDomains = len(domains)
	res.DistinctDerivationRoots = len(derivs)
	res.DistinctFailureDomains = len(combos)
	if res.DistinctFailureDomains < res.SourceCount {
		res.PseudoIndependentSources = res.SourceCount - res.DistinctFailureDomains
	}
	return res
}

// IsPseudoIndependent reports whether two sources share a failure domain.
func IsPseudoIndependent(a, b SensorProvenance) bool {
	if a.SensorRoot != "" && a.SensorRoot == b.SensorRoot {
		return true
	}
	if a.DerivationRoot != "" && a.DerivationRoot == b.DerivationRoot &&
		a.TrustDomain != "" && a.TrustDomain == b.TrustDomain {
		return true
	}
	return false
}

// FailureDomainKey is the canonical string form used by 12C's six-dimensional
// evidence graph (physical_root / admin_domain / credential_root / sensor_root
// / collection_path / derivation_root). The sensor dimension key is derived
// here so 12C can reuse it without re-deriving.
func FailureDomainKey(p SensorProvenance) string {
	var b strings.Builder
	b.WriteString("sensor_root=")
	b.WriteString(p.SensorRoot)
	b.WriteString(";trust_domain=")
	b.WriteString(p.TrustDomain)
	b.WriteString(";collection_path=")
	b.WriteString(p.CollectionPath)
	b.WriteString(";derivation_root=")
	b.WriteString(p.DerivationRoot)
	return b.String()
}
