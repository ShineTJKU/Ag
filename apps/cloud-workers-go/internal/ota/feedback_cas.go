// feedback_cas.go — RM2-06C-B OTA Production Feedback CLOSURE (write-side).
//
// Work package RM2-06C-B (card tasks/active/RM2-06C-B-PRODUCTION.md):
//
//	Operation A (production HTTP/worker ingress) -> ALLOW -> execution-failure
//	-> Evidence -> Anchor -> Settlement -> CapabilityEpoch N+1 SUSPENDED
//	  (transitionexec CAS) -> Operation B (same RM2-04P production
//	  authorization host) -> read N+1 -> DENY(CAPABILITY_SUSPENDED).
//
// The settlement-feedback path writes the SUSPENDED capability into the legacy
// projection table domain_capability_epochs via executor.SuspendOrRestrictCapability
// (that is the domain_capability_epochs read the OTA orchestrator's own
// authorize() consumes). The RM2-04P production AuthorizationHost reads the
// ADR-001 twin-table (capability_epoch_records + capability_heads, migration up85)
// via SQLCapabilityAdapter. To close the loop through the RM2-04P host the SAME
// settlement must ALSO advance the twin-table head N -> N+1 SUSPENDED through the
// production CAS engine (transitionexec.ApplyCapabilityEpochCAS) keyed to the
// gateway actor / domain "ota" / capability "OTA_KEY_GRANT" that the host resolves.
//
// NO manual SQL in the feedback leg: the twin-table advance is the atomic,
// CAS-guarded, consume-once production executor. Crash re-delivery of the same
// settlement cannot advance the head twice (SourceSettlementID immutable guard).
// Fail-closed: a missing settlement / actor / CAS executor returns an error
// (never a fabricated write).
package ota

import (
	"context"
	"fmt"

	"aegisdrive/cloud-workers-go/internal/transitionexec"
)

// OTAKeyGrantCapabilityType is the ADR-001 capability_type that the RM2-04P
// AuthorizationHost (cloud-api SQLCapabilityAdapter) resolves for an
// ActionOTAKeyGrant. It MUST match cloud-api authorityruntime.capabilityName:
//
//	return string(t)   // t == authorization.ActionOTAKeyGrant == "OTA_KEY_GRANT"
const OTAKeyGrantCapabilityType = "OTA_KEY_GRANT"

// OTAFeedbackCASClosure is the production write-side closure the OTA worker
// runs when an OTA settlement lands untrusted: it advances the ADR-001
// twin-table head for the gateway's OTA_KEY_GRANT capability to N+1 SUSPENDED so
// the next RM2-04P host authorization reads N+1 and DENYs.
type OTAFeedbackCASClosure struct {
	cas *transitionexec.Executor
}

// NewOTAFeedbackCASClosure binds the production transitionexec CAS engine.
// A nil executor yields a fail-closed closure (any Advance returns an error).
func NewOTAFeedbackCASClosure(exec *transitionexec.Executor) *OTAFeedbackCASClosure {
	return &OTAFeedbackCASClosure{cas: exec}
}

// CapabilityEpochAdvanceResult reports the outcome of the twin-table advance.
type CapabilityEpochAdvanceResult struct {
	Applied        bool
	NewEpoch       int64
	PreviousEpoch  int64
	NewStatus      string
	AlreadyApplied bool
}

// AdvanceSuspendsOTAKeyGrant drives the atomic twin-table CAS transition for the
// gateway's OTA_KEY_GRANT capability to N+1 SUSPENDED, keyed to the production
// subject the RM2-04P host resolves (req.Actor.IdentityID = gateway, domain "ota").
//
// It returns (Applied=true) only when the head genuinely advanced to N+1
// SUSPENDED. A prior consumption of the same SourceSettlementID returns
// AlreadyApplied=true (idempotent crash replay; never a second epoch advance).
func (c *OTAFeedbackCASClosure) AdvanceSuspendsOTAKeyGrant(ctx context.Context, gatewayID, settlementID string, policyVersion int64) (CapabilityEpochAdvanceResult, error) {
	if c == nil || c.cas == nil {
		return CapabilityEpochAdvanceResult{}, fmt.Errorf("ota-cas: no transitionexec CAS bound for OTA capability advance (fail-closed)")
	}
	if gatewayID == "" || settlementID == "" {
		return CapabilityEpochAdvanceResult{}, fmt.Errorf("ota-cas: gateway actor and settlement id are mandatory (fail-closed)")
	}
	res, err := c.cas.ApplyCapabilityEpochCAS(ctx, transitionexec.CapabilityEpochCASParts{
		SubjectID:             gatewayID,
		Domain:                "ota",
		CapabilityType:        OTAKeyGrantCapabilityType,
		ExpectedPreviousEpoch: 0, // advance from the current head whatever it is (N -> N+1); CAS still guards concurrency
		NewStatus:             "SUSPENDED",
		SourceSettlementID:    settlementID,
		PolicyVersion:         policyVersion,
	})
	if err != nil {
		return CapabilityEpochAdvanceResult{}, fmt.Errorf("ota-cas: twin-table capability advance: %w", err)
	}
	return CapabilityEpochAdvanceResult{
		Applied:        res.Applied,
		NewEpoch:       res.NewEpoch,
		PreviousEpoch:  res.PreviousEpoch,
		NewStatus:      res.NewStatus,
		AlreadyApplied: res.Code == transitionexec.CASAlreadyApplied,
	}, nil
}
