// tara.go implements the TARA threat registry and SecurityGoal tracking
// (preview.md §81.2-§81.4, 04 §WP10 Threat/Goal追踪, 06 V-PRIVACY-COMPLIANCE).
//
// The threat scenarios T-01..T-16 are FROZEN from preview.md §81.3. A
// SecurityGoal binds one threat to a protected asset root and a security
// property, and carries mitigation / verification case roots so the
// threat→goal→verification trace is content-addressed and auditable.
package taplus

import "fmt"

// Threat defines a known adversarial scenario in the AegisTrust threat model.
type Threat struct {
	// ThreatID is the frozen identifier, e.g. "T-01".
	ThreatID string
	// Title is the short human-readable name.
	Title string
	// Description is the adversarial scenario.
	Description string
}

// SecurityGoal binds a threat to a protected asset and a security property with
// traceable mitigation / verification roots (preview.md §81.4).
type SecurityGoal struct {
	GoalID                    string           `json:"goal_id"`
	ThreatID                  string           `json:"threat_id"`
	ProtectedAssetRoot        string           `json:"protected_asset_root"`
	SecurityProperty          SecurityProperty `json:"security_property"`
	MitigationRequirementRoot string           `json:"mitigation_requirement_root"`
	VerificationCaseRoot      string           `json:"verification_case_root"`
	ResidualRisk              uint8            `json:"residual_risk"`
	Status                    GoalStatus       `json:"status"`
}

// frozenThreats is the FROZEN threat catalog from preview.md §81.3. It must not
// be reordered or renumbered; downstream tracing keys on the stable T-xx id.
var frozenThreats = []Threat{
	{ThreatID: "T-01", Title: "控制密钥接管", Description: "Attacker takes over an Organization control key."},
	{ThreatID: "T-02", Title: "Binding替换劫持", Description: "Attacker hijacks a Binding replacement to impersonate a legit device/service."},
	{ThreatID: "T-03", Title: "Capability越权", Description: "A caller exercises a capability it was not granted."},
	{ThreatID: "T-04", Title: "离线Lease克隆和双花", Description: "Offline lease is cloned / double-spent."},
	{ThreatID: "T-05", Title: "Gateway伪造车辆动作", Description: "Compromised Gateway fabricates vehicle-side actions."},
	{ThreatID: "T-06", Title: "OTA包替换和KeyGrant误发", Description: "OTA package is substituted or a KeyGrant is wrongly issued."},
	{ThreatID: "T-07", Title: "ECU伪造安装回执", Description: "An ECU forges an installation receipt."},
	{ThreatID: "T-08", Title: "多ECU部分成功造成不一致", Description: "Partial multi-ECU success leaves inconsistent state."},
	{ThreatID: "T-09", Title: "V2X重放/Sybil/虚假事件", Description: "V2X replay, Sybil or fabricated events."},
	{ThreatID: "T-10", Title: "TrustEvent投毒和刷分", Description: "TrustEvent poisoning / score inflation."},
	{ThreatID: "T-11", Title: "治理门限绕过", Description: "Governance threshold bypass."},
	{ThreatID: "T-12", Title: "合约升级或Schema迁移破坏状态", Description: "Contract upgrade / schema migration breaks state."},
	{ThreatID: "T-13", Title: "Evidence删除或替换", Description: "Evidence is deleted or replaced."},
	{ThreatID: "T-14", Title: "时间回拨和GPS欺骗", Description: "Clock rollback / GPS spoofing."},
	{ThreatID: "T-15", Title: "API服务身份伪造", Description: "API service identity is forged."},
	{ThreatID: "T-16", Title: "链失去法定人数或恢复分叉", Description: "Chain loses quorum or recovery forks."},
}

// Threats returns a copy of the frozen threat catalog.
func Threats() []Threat {
	out := make([]Threat, len(frozenThreats))
	copy(out, frozenThreats)
	return out
}

// ThreatByID returns the frozen threat with the given id, or false.
func ThreatByID(id string) (Threat, bool) {
	for _, t := range frozenThreats {
		if t.ThreatID == id {
			return t, true
		}
	}
	return Threat{}, false
}

// ValidSecurityProperty reports whether p is a member of the frozen enum.
func ValidSecurityProperty(p SecurityProperty) bool {
	switch p {
	case PropertyAuthenticity, PropertyIntegrity, PropertyConfidential,
		PropertyAvailability, PropertyNonRepudiation, PropertyPrivacy, PropertySafety:
		return true
	}
	return false
}

// NewSecurityGoal validates and constructs a SecurityGoal. The goal id is a
// deterministic content hash over (threat, asset root, property,
// mitigation root, verification root) so identical goals dedupe.
func NewSecurityGoal(threatID, assetRoot, prop string, mitigationRoot, verificationRoot string, residualRisk uint8, status GoalStatus) (*SecurityGoal, error) {
	if _, ok := ThreatByID(threatID); !ok {
		return nil, fmt.Errorf("tara: unknown threat_id %q", threatID)
	}
	p := SecurityProperty(prop)
	if !ValidSecurityProperty(p) {
		return nil, fmt.Errorf("tara: invalid security_property %q", prop)
	}
	if assetRoot == "" || mitigationRoot == "" || verificationRoot == "" {
		return nil, fmt.Errorf("tara: asset/mitigation/verification roots must be non-empty")
	}
	if !validGoalStatus(status) {
		return nil, fmt.Errorf("tara: invalid goal status %q", status)
	}
	// Convenience mapping: threat -> default security property (not a hard rule,
	// only used for a documented default; callers should pass the explicit prop).
	g := &SecurityGoal{
		GoalID:                    HashOfCanonical("goal", threatID, assetRoot, string(p), mitigationRoot, verificationRoot),
		ThreatID:                  threatID,
		ProtectedAssetRoot:        assetRoot,
		SecurityProperty:          p,
		MitigationRequirementRoot: mitigationRoot,
		VerificationCaseRoot:      verificationRoot,
		ResidualRisk:              residualRisk,
		Status:                    status,
	}
	return g, nil
}

// Clone returns a copy of the goal (safe to mutate).
func (g *SecurityGoal) Clone() *SecurityGoal {
	c := *g
	return &c
}

// SameIdentity reports whether two goals would produce the same GoalID
// (used to reject duplicate registrations of the same threat/property pair).
func (g *SecurityGoal) SameIdentity(o *SecurityGoal) bool {
	return g.GoalID == o.GoalID
}

// TARARegistry tracks SecurityGoal coverage per threat id. It is a pure,
// deterministic in-memory store (no external state).
type TARARegistry struct {
	goals map[string]*SecurityGoal // by GoalID
}

// NewTARARegistry returns an empty registry.
func NewTARARegistry() *TARARegistry {
	return &TARARegistry{goals: map[string]*SecurityGoal{}}
}

// Register adds a goal after validating identity-uniqueness per
// (threat_id).
func (r *TARARegistry) Register(g *SecurityGoal) error {
	if _, exists := r.goals[g.GoalID]; exists {
		return fmt.Errorf("tara: goal %s already registered", g.GoalID)
	}
	for _, existing := range r.goals {
		if existing.ThreatID == g.ThreatID {
			return fmt.Errorf("tara: threat %s already has a goal; a threat maps to one SecurityGoal", g.ThreatID)
		}
	}
	r.goals[g.GoalID] = g
	return nil
}

// GoalsForThreat lists goals bound to a threat id.
func (r *TARARegistry) GoalsForThreat(threatID string) []*SecurityGoal {
	out := []*SecurityGoal{}
	for _, g := range r.goals {
		if g.ThreatID == threatID {
			out = append(out, g.Clone())
		}
	}
	return out
}

// GoalByID returns the registered goal, or nil.
func (r *TARARegistry) GoalByID(goalID string) *SecurityGoal {
	if g, ok := r.goals[goalID]; ok {
		return g.Clone()
	}
	return nil
}

// CoverageSummary reports how many of the 16 frozen threats have at least one
// SecurityGoal. A value < 16 means threat coverage is incomplete and callers
// MUST report that (fail-closed: do NOT claim full TARA coverage).
func (r *TARARegistry) CoverageSummary() (covered int, total int) {
	coveredSet := map[string]bool{}
	for _, g := range r.goals {
		coveredSet[g.ThreatID] = true
	}
	return len(coveredSet), len(frozenThreats)
}
