package authorization

import "time"

// TypedAuthorizationDecision is the persisted RM2 authorization outcome
// (RM2-D2 §31 / RM2-00B §2.4). It is stored into authorization_decisions and
// the operation row's authorization_decision_id / authority_snapshot_id point
// back to it.
type TypedAuthorizationDecision struct {
	DecisionID              string       `json:"decision_id"`
	OperationID             string       `json:"operation_id"`
	ActionType              ActionType   `json:"action_type"`
	Decision                Decision     `json:"decision"`
	ReasonCodes             []ReasonCode `json:"reason_codes,omitempty"`
	Restrictions            []string     `json:"restrictions,omitempty"`
	ControlStateRef         string       `json:"control_state_ref,omitempty"`
	IdentityRef             string       `json:"identity_ref,omitempty"`
	BindingRefs             []string     `json:"binding_refs,omitempty"`
	EligibilityRef          string       `json:"eligibility_ref,omitempty"`
	CapabilityRef           string       `json:"capability_ref,omitempty"`
	TrustRef                string       `json:"trust_ref,omitempty"`
	RiskRef                 string       `json:"risk_ref,omitempty"`
	PolicyVersion           string       `json:"policy_version,omitempty"`
	AuthoritySnapshotDigest string       `json:"authority_snapshot_digest,omitempty"`
	CreatedAt               time.Time    `json:"created_at"`
}
