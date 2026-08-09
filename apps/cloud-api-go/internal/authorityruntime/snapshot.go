package authorityruntime

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"aegisdrive/cloud-api-go/internal/authorization"
)

// AuthoritySnapshot is the frozen EffectiveAuthoritySnapshot captured for one
// authorization (RM2-D2 §36 / RM2-00B §2.4, persisted to authority_snapshots).
// Every component is a canonical SHA-256 digest so an auditor can rebuild the
// authorization fact from the refs alone; snapshot_digest is the root over the
// component digests (lexicographic tag:value concatenation) — a change to any
// component invalidates the root.
type AuthoritySnapshot struct {
	SnapshotID        string `json:"snapshot_id"`
	OperationID       string `json:"operation_id"`
	ControlDigest     string `json:"control_digest"`
	IdentityDigest    string `json:"identity_digest"`
	BindingRoot       string `json:"binding_root"`
	EligibilityDigest string `json:"eligibility_digest"`
	CapabilityDigest  string `json:"capability_digest"`
	TrustDigest       string `json:"trust_digest"`
	RiskDigest        string `json:"risk_digest"`
	PolicyVersion     string `json:"policy_version"`
	Decision          string `json:"decision"`
	ReasonRoot        string `json:"reason_root"`
	SnapshotDigest    string `json:"snapshot_digest"`
}

// digestHex hashes a string payload with SHA-256 and returns 0x-hex.
func digestHex(payload []byte) string {
	sum := sha256.Sum256(payload)
	return "0x" + hex.EncodeToString(sum[:])
}

// DigestText is a convenience for hashing a text component.
func DigestText(s string) string { return digestHex([]byte(s)) }

// BuildAuthoritySnapshot computes the EffectiveAuthoritySnapshot and its root
// snapshot_digest from the resolved authority components and the decision.
func BuildAuthoritySnapshot(operationID string, ctl ControlState, idStatus Status,
	bindings []BindingRef, elig EligibilityState, cap CapabilityState,
	trust TrustState, risk RiskState, decision authorization.Decision,
	reasons []authorization.ReasonCode, policyVersion string) *AuthoritySnapshot {

	bindingParts := make([]string, 0, len(bindings))
	for _, b := range bindings {
		bindingParts = append(bindingParts, fmt.Sprintf("%s:%d:%s", b.BindingID, b.Version, b.Status))
	}
	sort.Strings(bindingParts)

	// reason root: sorted codes joined by ':'
	rc := make([]string, 0, len(reasons))
	for _, r := range reasons {
		rc = append(rc, string(r))
	}
	sort.Strings(rc)

	snapshot := &AuthoritySnapshot{
		OperationID:       operationID,
		ControlDigest:     DigestText("ctl:" + string(ctl.Status) + ":" + fmt.Sprint(ctl.KeyStateSeq)),
		IdentityDigest:    DigestText("id:" + string(idStatus)),
		BindingRoot:       DigestText("binding:" + strings.Join(bindingParts, ",")),
		EligibilityDigest: DigestText("elig:" + string(elig.Status) + ":" + elig.Profile),
		CapabilityDigest:  DigestText("cap:" + string(cap.Status) + ":" + fmt.Sprint(cap.CurrentEpoch)),
		TrustDigest:       DigestText("trust:" + fmt.Sprintf("%.4f", trust.Score) + ":" + trust.Level),
		RiskDigest:        DigestText("risk:" + risk.Policy + ":" + fmt.Sprintf("%.4f", risk.Score)),
		PolicyVersion:     policyVersion,
		Decision:          string(decision),
		ReasonRoot:        DigestText("reasons:" + strings.Join(rc, ",")),
	}

	// Root digest over the full component set (lexicographic by tag).
	root := strings.Join([]string{
		"binding=" + snapshot.BindingRoot,
		"cap=" + snapshot.CapabilityDigest,
		"control=" + snapshot.ControlDigest,
		"decision=" + snapshot.Decision,
		"elig=" + snapshot.EligibilityDigest,
		"id=" + snapshot.IdentityDigest,
		"policy=" + snapshot.PolicyVersion,
		"reasons=" + snapshot.ReasonRoot,
		"risk=" + snapshot.RiskDigest,
		"trust=" + snapshot.TrustDigest,
	}, "&")
	snapshot.SnapshotDigest = DigestText(root)
	return snapshot
}
