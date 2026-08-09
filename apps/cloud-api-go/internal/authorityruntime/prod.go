package authorityruntime

import "database/sql"

// prod.go — RM2-04P production adapter assembly. This is the single place that
// wires the production adapter set (the "adapter 装配" of the RM2-04P task
// card). It replaces the RM2-04 fail-closed NotWired stand-ins for the
// authorities this round production-wires:
//
//	Control     -> SQLControlAdapter   (gateway_identities CURRENT control profile)
//	Identity    -> SQLIdentityAdapter  (gateway_identities.key_status, existing)
//	Binding     -> SQLBindingAdapter   (vehicle_gateway_bindings, existing)
//	Eligibility -> SQLEligibilityAdapter (RM2-03A, eligibility_profiles)
//	Capability  -> SQLCapabilityAdapter  (RM2-06, capability_heads twin-table)
//	Trust       -> SQLTrustAdapter      (entity_reputation, INPUT)
//	Risk        -> SQLRiskAdapter       (RM2-05A, risk_policies + risk_snapshots)
//	Policy      -> RM2BasePolicyAdapter (minimal typed policy, step 9)
//	Decisions   -> MySQLDecisionStore   (authority_snapshots + authorization_decisions)
//	Nonce       -> MySQLNonceStore      (nonce_records replay guard)
//
// NO mock / default-ALLOW fallback (RM2-06C DECISION 9): every adapter is a
// production SQL-backed authority or fails closed with ErrAuthorityUnavailable,
// which the runtime resolves to BLOCKED + DEPENDENCY_UNAVAILABLE.

// ProductionPorts assembles the full RM2 production Ports for a runtime.
func ProductionPorts(db *sql.DB) Ports {
	return Ports{
		ControlState: &SQLControlAdapter{DB: db},
		Identity:     &SQLIdentityAdapter{DB: db},
		Binding:      &SQLBindingAdapter{DB: db},
		Eligibility:  &SQLEligibilityAdapter{DB: db},
		Capability:   &SQLCapabilityAdapter{DB: db},
		Trust:        &SQLTrustAdapter{DB: db},
		Risk:         &SQLRiskAdapter{DB: db},
		Policy:       &RM2BasePolicyAdapter{DB: db},
		Decisions:    &MySQLDecisionStore{DB: db},
		Nonce:        &MySQLNonceStore{DB: db},
	}
}

// NewProductionRuntime builds the RM2 production AuthorityRuntime: the full
// production Ports + the real ECDSA P-256 CanonicalVerifier over
// gateway_identities.public_key_pem. A nil *sql.DB fails closed (every port is
// nil-DB and every verify is a no-match), never a fabricated ALLOW.
func NewProductionRuntime(db *sql.DB) *Runtime {
	if db == nil {
		return NewRuntime(Ports{}, nil)
	}
	return NewRuntime(ProductionPorts(db), &CanonicalVerifier{DB: db}).WithPolicyVersion("v1-rm2base")
}
