package authorityruntime

// ota.go — UpgradePort adapter (V2.9.2 §100.1 first-priority OTA wiring).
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
// Fail-closed contract (matches the deposition/settle.go precedent):
//   - A nil input or a missing Permit returns an error (never a fabricated Allow).
//   - The caller must feed the authoritative latest re-read state; the library
//     treats missing evidence as deny.

import (
	"errors"
	"fmt"

	"aegisdrive/otaupgrade"
)

// UpgradeAdapter is a stateless UpgradePort that forwards to packages/otaupgrade.
type UpgradeAdapter struct{}

// NewUpgradeAdapter constructs the otaupgrade-backed UpgradePort.
func NewUpgradeAdapter() *UpgradeAdapter { return &UpgradeAdapter{} }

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
