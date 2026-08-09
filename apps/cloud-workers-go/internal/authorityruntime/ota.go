package authorityruntime

// ota.go — UpgradePort adapter (V2.9.2 §100.1 first-priority OTA wiring) +
// RM2-06C-A OTA capability feedback read (twin-table CapabilityPort).
//
// This adapter is the production boundary that forwards the two §20 OTA
// governance gates to the single-source spec library packages/otaupgrade:
//
//	§20.2 VerifyAcceptPreconditions     (O13) — gateway accepts a Permit
//	§20.3 VerifyPreFirstIrreversibleStep (O24) — just before first irreversible flash
//
// The adapter deliberately does NOT re-implement any gate logic: it validates
// inputs fail-closed and forwards straight to otaupgrade. This gives
// packages/otaupgrade a production call-point and satisfies G3-WIRING
// ("每个 P0 规范包有生产调用点") while eliminating any worker-side re-derivation
// of the §20 gate decisions (DEG-1).
//
// RM2-06C-A adds the OTA capability feedback leg: the OTA authorization path
// consumes the authoritative twin-table CapabilityEpoch status
// (capability_heads -> capability_epoch_records, migration up85) through the
// statefeedback.CapabilityReader — the same real SQL read side the
// Settlement->Transition engine writes. A persisted SUSPENDED / REVOKED
// capability epoch flips the OTA decision to DENY (fail-closed); absence (NONE)
// is neutral-allow. No decision is fabricated from an unavailable authority.
//
// Fail-closed contract (matches the deposition/settle.go precedent):
//   - A nil input or a missing Permit returns an error (never a fabricated Allow).
//   - A nil / unavailable CapabilityPort yields a DENY for the capability read
//     (never a fabricated Allow).
//   - The caller must feed the authoritative latest re-read state; the library
//     treats missing evidence as deny.

import (
	"context"
	"errors"
	"fmt"

	"aegisdrive/cloud-workers-go/internal/statefeedback"
	"aegisdrive/otaupgrade"
)

// UpgradeAdapter is a stateless UpgradePort that forwards to packages/otaupgrade,
// and (RM2-06C-A) consumes the twin-table CapabilityPort for the OTA capability
// feedback read.
type UpgradeAdapter struct {
	capability statefeedback.CapabilityPort
}

// NewUpgradeAdapter constructs the otaupgrade-backed UpgradePort.
func NewUpgradeAdapter() *UpgradeAdapter { return &UpgradeAdapter{} }

// WithCapabilityReader binds the authoritative twin-table CapabilityPort that
// the OTA capability feedback read uses. A nil (or unbound) reader yields a
// fail-closed DENY for the capability read.
func (a *UpgradeAdapter) WithCapabilityReader(r statefeedback.CapabilityPort) *UpgradeAdapter {
	if a != nil {
		a.capability = r
	}
	return a
}

var _ UpgradePort = (*UpgradeAdapter)(nil)

// VerifyAcceptPreconditions forwards the §20.2 O13 gate to otaupgrade.
func (a *UpgradeAdapter) VerifyAcceptPreconditions(in *otaupgrade.AcceptRecheckInput) (*otaupgrade.GateDecision, error) {
	if in == nil || in.Permit == nil {
		return nil, errors.New("authorityruntime: §20.2 accept recheck requires the held permit (fail-closed)")
	}
	if in.Now == 0 {
		return nil, fmt.Errorf("authorityruntime: §20.2 accept recheck requires a non-zero clock (Now) — fail-closed")
	}
	return otaupgrade.VerifyAcceptPreconditions(in)
}

// VerifyPreFirstIrreversibleStep forwards the §20.3 O24 gate to otaupgrade.
func (a *UpgradeAdapter) VerifyPreFirstIrreversibleStep(in *otaupgrade.PreFlashRecheckInput) (*otaupgrade.GateDecision, error) {
	if in == nil || in.Permit == nil {
		return nil, errors.New("authorityruntime: §20.3 pre-flash recheck requires the held permit (fail-closed)")
	}
	return otaupgrade.VerifyPreFirstIrreversibleStep(in)
}

// CapabilityState resolves the current twin-table OTA capability epoch status
// for a subject/domain/capability type (the RM2-06C-A OTA feedback read). It
// returns the authoritative status (ACTIVE / SUSPENDED / REVOKED / ... / NONE)
// and a fail-closed Allow decision: only ACTIVE or NONE yields Allow; any
// restrictive/terminal state (SUSPENDED / RESTRICTED / REVOKED / EXPIRED) and
// any unavailable authority is DENY.
func (a *UpgradeAdapter) CapabilityState(ctx context.Context, subjectID, domain, capabilityType string) (statefeedback.CapabilityDecision, error) {
	if a == nil || a.capability == nil {
		return statefeedback.CapabilityDecision{}, errors.New("authorityruntime: no CapabilityPort bound for OTA capability read — DENY (fail-closed)")
	}
	st, err := a.capability.Resolve(ctx, subjectID, domain, capabilityType)
	if err != nil {
		return statefeedback.CapabilityDecision{}, fmt.Errorf("authorityruntime: OTA capability read failed: %w (fail-closed)", err)
	}
	return statefeedback.DecisionFor(st), nil
}
