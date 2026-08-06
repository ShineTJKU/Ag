package otaupgrade

import (
	"fmt"
	"sort"
	"strings"
)

// ===========================================================================
// ECUUpdateDependencyGraph (V2.4 §78.1)
// ===========================================================================

// EcuNode is a single ECU firmware component in an update dependency graph.
type EcuNode struct {
	EcuID           string // 0x64
	IsGatewaySelf   bool   // gateway self-update node (V2.4 §78.4)
	IsPrimary       bool   // primary required ECU (for QUORUM/PRIMARY_REQUIRED)
	AtomicGroupID   string // 0x64 group this ECU belongs to, if any
	RollbackGroupID string // 0x64 rollback group, if any
}

// DependencyEdge is a directed dependency: Requires(dep) runs before (EcuID).
type DependencyEdge struct {
	From string // 0x64 dependent (runs later)
	To   string // 0x64 prerequisite (runs first)
}

// EcuUpdateDependencyGraph models inter-ECU update dependencies declared by the
// OEM for a vehicle platform and release (V2.4 §78.1).
type EcuUpdateDependencyGraph struct {
	GraphID              string // 0x64
	ReleaseID            string // 0x64
	VehiclePlatformID    string // 0x64
	Nodes                []EcuNode
	Edges                []DependencyEdge
	AtomicGroupRoot      string // 0x64
	RollbackGroupRoot    string // 0x64
	PowerConditionPolicy string // 0x64 or empty
	GraphVersion         uint32
	NodeSetRoot          string // 0x64 deterministic
	DependencyEdgeRoot   string // 0x64 deterministic
}

// Normalize sorts nodes and edges for deterministic hashing.
func (g *EcuUpdateDependencyGraph) Normalize() {
	sort.Slice(g.Nodes, func(i, j int) bool { return g.Nodes[i].EcuID < g.Nodes[j].EcuID })
	dedupEdges := map[string]bool{}
	unique := g.Edges[:0]
	for _, e := range g.Edges {
		key := e.From + ">" + e.To
		if !dedupEdges[key] {
			dedupEdges[key] = true
			unique = append(unique, e)
		}
	}
	g.Edges = unique
	sort.Slice(g.Edges, func(i, j int) bool {
		if g.Edges[i].From != g.Edges[j].From {
			return g.Edges[i].From < g.Edges[j].From
		}
		return g.Edges[i].To < g.Edges[j].To
	})
}

// nodeSetRoot derives the deterministic node-set root.
func nodeSetRoot(nodes []EcuNode) string {
	h := newHasher()
	h.writeString("NODESET")
	for _, n := range nodes {
		h.writeString(n.EcuID)
		h.writeString(n.AtomicGroupID)
		h.writeString(n.RollbackGroupID)
		if n.IsGatewaySelf {
			h.writeString("SELF")
		}
		if n.IsPrimary {
			h.writeString("PRIMARY")
		}
	}
	return hex0x(h.sum())
}

// dependencyEdgeRoot derives the deterministic edge root.
func dependencyEdgeRoot(edges []DependencyEdge) string {
	h := newHasher()
	h.writeString("EDGES")
	for _, e := range edges {
		h.writeString(e.From)
		h.writeString(e.To)
	}
	return hex0x(h.sum())
}

// Seal computes the deterministic roots for an ECU update graph.
func (g *EcuUpdateDependencyGraph) Seal() error {
	if g == nil {
		return fmt.Errorf("otaupgrade: graph nil")
	}
	g.Normalize()
	if g.ReleaseID == "" || !strings.Contains(g.ReleaseID, "0x") {
		return fmt.Errorf("otaupgrade: graph release_id required")
	}
	g.GraphID = stableHash("ECUGRAPH", g.ReleaseID, g.VehiclePlatformID, itoa(uint64(g.GraphVersion)))
	g.NodeSetRoot = nodeSetRoot(g.Nodes)
	g.DependencyEdgeRoot = dependencyEdgeRoot(g.Edges)
	return nil
}

// HasCycle reports whether the dependency graph contains a cycle. A cycle
// would make a valid deterministic execution order impossible (06 V-OTA
// "多ECU依赖" negative case). Uses Kahn's algorithm with in-degree counting.
func (g *EcuUpdateDependencyGraph) HasCycle() bool {
	// adjacency: from -> set of dependents (nodes that depend on from run later)
	adj := map[string][]string{}
	indeg := map[string]int{}
	ids := map[string]bool{}
	for _, n := range g.Nodes {
		ids[n.EcuID] = true
		if _, ok := indeg[n.EcuID]; !ok {
			indeg[n.EcuID] = 0
		}
	}
	for _, e := range g.Edges {
		// e.From depends on e.To => e.To is prerequisite of e.From
		ids[e.From] = true
		ids[e.To] = true
		adj[e.To] = append(adj[e.To], e.From)
		indeg[e.From]++
	}
	queue := []string{}
	for id := range ids {
		if indeg[id] == 0 {
			queue = append(queue, id)
		}
	}
	visited := 0
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		visited++
		for _, dep := range adj[cur] {
			indeg[dep]--
			if indeg[dep] == 0 {
				queue = append(queue, dep)
			}
		}
	}
	return visited != len(ids)
}

// TopologicalOrder returns the safe execution order (prerequisites first).
// It errors if the graph has a cycle (fail-closed: no order for a cyclic graph).
func (g *EcuUpdateDependencyGraph) TopologicalOrder() ([]string, error) {
	if g.HasCycle() {
		return nil, fmt.Errorf("otaupgrade: ECU dependency graph contains a cycle; no safe order")
	}
	adj := map[string][]string{}
	indeg := map[string]int{}
	ids := map[string]bool{}
	for _, n := range g.Nodes {
		ids[n.EcuID] = true
		if _, ok := indeg[n.EcuID]; !ok {
			indeg[n.EcuID] = 0
		}
	}
	for _, e := range g.Edges {
		ids[e.From] = true
		ids[e.To] = true
		adj[e.To] = append(adj[e.To], e.From)
		indeg[e.From]++
	}
	queue := []string{}
	for id := range ids {
		if indeg[id] == 0 {
			queue = append(queue, id)
		}
	}
	order := []string{}
	for len(queue) > 0 {
		sort.Strings(queue) // deterministic order
		cur := queue[0]
		queue = queue[1:]
		order = append(order, cur)
		for _, dep := range adj[cur] {
			indeg[dep]--
			if indeg[dep] == 0 {
				queue = append(queue, dep)
			}
		}
	}
	return order, nil
}

// Validate ensures the graph has no cycle and every edge references a known
// node (fail-closed: dangling prerequisites are rejected).
func (g *EcuUpdateDependencyGraph) Validate() error {
	if g == nil {
		return fmt.Errorf("otaupgrade: graph nil")
	}
	ids := map[string]bool{}
	for _, n := range g.Nodes {
		if !isIndex(n.EcuID) {
			return fmt.Errorf("otaupgrade: graph node %q must be 0x+64", n.EcuID)
		}
		ids[n.EcuID] = true
	}
	for _, e := range g.Edges {
		if !ids[e.From] || !ids[e.To] {
			return fmt.Errorf("otaupgrade: dependency edge %s->%s references unknown ECU", e.From, e.To)
		}
	}
	if g.HasCycle() {
		return fmt.Errorf("otaupgrade: cyclic ECU dependency graph")
	}
	return nil
}

// GatewaySelfUpdateEcu returns the gateway-self-update ECU id if the graph has
// one, or "".
func (g *EcuUpdateDependencyGraph) GatewaySelfUpdateEcu() string {
	for _, n := range g.Nodes {
		if n.IsGatewaySelf {
			return n.EcuID
		}
	}
	return ""
}
