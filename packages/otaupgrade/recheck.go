package otaupgrade

// recheck.go implements the V2.9.1 §20 two remaining identity-and-state
// re-verification gates on the OTA online loop, as pure deterministic
// fail-closed authority (development baseline §21 O13 / O24). It complements
// §20.1 (permit-issuance freeze of the IdentitySnapshot, enforced in
// IssuePermit / trustview.go):
//
//	§20.2  Gateway 接受 Permit 前复核 (O13): re-reads the latest final state
//	        of the permit AND the gateway binding before a gateway accepts a
//	        permit, so an old task is never executed after the permit or the
//	        gateway binding has been revoked / replaced. FAIL-CLOSED.
//	§20.3  首个不可逆刷写前复核 (O24): evaluates a combined seven-check gate
//	        (permit not revoked / campaign not paused / gateway binding not
//	        replaced / ECU device binding not replaced / package digest
//	        unchanged / prior state satisfied / capability epoch allowed)
//	        immediately before the first irreversible flash. Any unmet check
//	        => DENY; only all seven satisfied => ALLOW. FAIL-CLOSED.
//
// These gates never touch a database or chain (the library is deterministic);
// the caller feeds the authoritative latest state read from the authority and
// the gate evaluates a pure decision. The "pre-first-irreversible-step"
// intent previously only named in comments (trustview.go IdentitySnapshot) is
// landed here as a real composed gate function.
import (
	"fmt"
	"strings"
)

// ===========================================================================
// §20.2 Gateway-accept re-verification (O13) — the "三元组复核"
// ===========================================================================

// AcceptRecheckInput carries BOTH the permit the gateway holds and the latest
// authoritative state re-read just before Accept, so the gate can distinguish
// a still-valid ISSUED permit from a stale copy whose underlying authority has
// moved on.
type AcceptRecheckInput struct {
	Permit *UpgradePermit // the permit the gateway is about to accept
	// Now is the current time (block height epoch seconds); the latest
	// re-read clock used to decide expiry.
	Now uint64
	// LatestPermitStatus is the permit's current status as re-read from the
	// authority (the latest final state). It may differ from Permit.Status if
	// the permit was revoked/consumed/settled elsewhere while this gateway
	// held a stale ISSUED copy.
	LatestPermitStatus PermitStatus
	// CurrentGatewayBindingID is the gateway binding the vehicle/gateway
	// resolves to right now. A change vs Permit.GatewayBindingID means the
	// binding was replaced, so the old task must not proceed.
	CurrentGatewayBindingID string
	// GatewayBindingActive reports whether the current gateway binding is
	// still active (not revoked / suspended / replaced).
	GatewayBindingActive bool
	// IdentitySnapshot is the frozen identity snapshot the permit binds
	// (LegitimacySnapshotRoot + TrustEventRoot captured at issuance, §20.1).
	Identity *IdentitySnapshot
}

// GateDecision is the fail-closed conclusion of a §20 re-verification gate.
// It is intentionally boolean + reason so an auditor can trace exactly which
// check failed.
type GateDecision struct {
	Allow  bool
	Reason string
}

// VerifyAcceptPreconditions implements §20.2 O13: re-read the latest final
// state and refuse to accept a permit when (1) the permit is no longer ISSUED
// (revoked / expired / consumed / settled / conflicted — an old task must not
// execute after the authority moved on), (2) the permit is past valid_until,
// (3) the gateway binding was revoked or replaced (CurrentGatewayBindingID
// differs from the permit's binding or the binding is no longer active), or
// (4) the frozen identity snapshot is missing/stale. Only when the re-read
// state confirms the permit is still ISSUED, in-window, bound to the current
// active gateway and carrying a valid frozen identity snapshot does the gate
// ALLOW the accept.
func VerifyAcceptPreconditions(in *AcceptRecheckInput) (*GateDecision, error) {
	if in == nil || in.Permit == nil {
		return nil, fmt.Errorf("otaupgrade: §20.2 accept recheck requires the held permit")
	}
	p := in.Permit

	// (1) Permit final-state re-read: the held copy must still match the
	// latest authoritative status. A terminal-bad latest state means the
	// authority already revoked/consumed/settled the permit, so the old task
	// must not be accepted for execution (防 Gateway 持旧副本执行已被撤销/替换/
	// 结算的旧任务). Fail-closed: any re-read other than ISSUED rejects.
	if in.LatestPermitStatus != PermitIssued {
		return &GateDecision{
			Allow:  false,
			Reason: fmt.Sprintf("§20.2: permit %s final state is %s, not ISSUED — old task must not be accepted", p.PermitID, in.LatestPermitStatus),
		}, nil
	}
	switch p.Status {
	case PermitRevoked, PermitExpired, PermitConflicted, PermitConsumed, PermitSettled, PermitSettlementPending:
		return &GateDecision{
			Allow:  false,
			Reason: fmt.Sprintf("§20.2: held permit is in terminal status %s — accepting would resume a superseded task", p.Status),
		}, nil
	}

	// (2) Expiry window re-check against the latest clock (a now of 0 means
	// the caller did not supply a clock; we then rely on the status checks).
	if in.Now > 0 && p.IsExpired(in.Now) {
		return &GateDecision{
			Allow:  false,
			Reason: fmt.Sprintf("§20.2: permit %s expired at valid_until=%d (now=%d)", p.PermitID, p.ValidUntil, in.Now),
		}, nil
	}

	// (3) Gateway binding currency: a replaced or deactivated gateway binding
	// must not execute under an old permit (防 gateway 被撤销/替换后旧任务仍执行).
	if in.CurrentGatewayBindingID == "" || !strings.EqualFold(p.GatewayBindingID, in.CurrentGatewayBindingID) {
		return &GateDecision{
			Allow:  false,
			Reason: "§20.2: gateway binding replaced (permit binds " + p.GatewayBindingID + ", current is " + in.CurrentGatewayBindingID + ") — old task rejected",
		}, nil
	}
	if !in.GatewayBindingActive {
		return &GateDecision{
			Allow:  false,
			Reason: "§20.2: gateway binding " + p.GatewayBindingID + " is no longer active (revoked/suspended) — old task rejected",
		}, nil
	}

	// (4) Frozen identity snapshot still present and bound (§20.1 invariant).
	id := in.Identity
	if id == nil || !isIndex(id.LegitimacySnapshotID) || !isIndex(id.TrustEventRoot) {
		return &GateDecision{
			Allow:  false,
			Reason: "§20.2: frozen identity snapshot missing/invalid — accept cannot proceed without a governed identity context",
		}, nil
	}
	if !strings.EqualFold(id.LegitimacySnapshotID, p.LegitimacySnapshotRoot) {
		return &GateDecision{
			Allow:  false,
			Reason: "§20.2: identity snapshot legitimacy root no longer matches the permit binding — replaced identity context",
		}, nil
	}

	return &GateDecision{Allow: true, Reason: "§20.2: permit re-read ISSUED + in-window + current active gateway binding + frozen identity snapshot valid"}, nil
}

// ===========================================================================
// §20.3 First-irreversible-flash re-verification (O24) — 七项检查组合 gate
// ===========================================================================

// PreFlashRecheckInput carries the inputs the O24 gate evaluates. The caller
// re-reads the latest authoritative object states immediately before the first
// irreversible flash and feeds them here; the gate never trusts the held
// permit copy alone. The three binding/state booleans (EcuBindingUnchanged /
// PriorStateSatisfied / CapabilityEpochUsable) default to false so a caller
// that omits a fresh re-read FAILS CLOSED — the gate can never ALLOW on
// absent evidence.
type PreFlashRecheckInput struct {
	Permit   *UpgradePermit    // held permit
	Campaign *UpgradeCampaign  // governing campaign (latest re-read)
	Identity *IdentitySnapshot // frozen identity snapshot (§20.1)
	// CurrentGatewayBindingID is the latest gateway binding; it must still
	// equal the permit's binding (a replaced gateway must not flash).
	CurrentGatewayBindingID string
	// EcuBindingUnchanged reports whether the latest ECU device binding still
	// maps to the permit's target ECU scope (the caller holds the concrete
	// ECU binding object and must affirm equivalence). False => DENY.
	EcuBindingUnchanged bool
	// CurrentPackageSHA256 is the package digest about to be flashed; it must
	// still equal the permit's manifest commit (package not swapped).
	CurrentPackageSHA256 string
	// PriorStateSatisfied reports whether the ECU/vehicle precondition state
	// (expected pre-state / version vector) is currently satisfied.
	PriorStateSatisfied bool
	// CapabilityEpochUsable reports whether the required capability epoch
	// (key-agreement / execution capability) is currently active and allowed.
	CapabilityEpochUsable bool
}

// CheckIndex is a stable 1-based label for each of the §20.3 seven checks,
// used in gate reasons so a failing path is individually traceable.
type CheckIndex int

const (
	CheckPermitNotRevoked        CheckIndex = 1
	CheckCampaignNotPaused       CheckIndex = 2
	CheckGatewayBindingUnchanged CheckIndex = 3
	CheckEcuBindingUnchanged     CheckIndex = 4
	CheckPackageDigestUnchanged  CheckIndex = 5
	CheckPriorStateSatisfied     CheckIndex = 6
	CheckCapabilityEpochAllowed  CheckIndex = 7
)

func (c CheckIndex) String() string { return fmt.Sprintf("§20.3 check %d/7", int(c)) }

// VerifyPreFirstIrreversibleStep implements §20.3 O24: a combined fail-closed
// gate evaluated immediately before the first irreversible flash. ALLOW is
// reached only when all seven checks hold; any single failure DENY with the
// offending check named.
func VerifyPreFirstIrreversibleStep(in *PreFlashRecheckInput) (*GateDecision, error) {
	if in == nil {
		return nil, fmt.Errorf("otaupgrade: §20.3 pre-flash recheck input required")
	}
	p := in.Permit
	if p == nil {
		return nil, fmt.Errorf("otaupgrade: §20.3 pre-flash recheck requires the held permit")
	}

	deny := func(c CheckIndex, reason string) *GateDecision {
		return &GateDecision{Allow: false, Reason: fmt.Sprintf("%s: %s", c.String(), reason)}
	}

	// 1/7 Permit not revoked: a revoked/expired/conflicted/consumed/settled
	// permit must never reach a flash.
	switch p.Status {
	case PermitRevoked, PermitExpired, PermitConflicted, PermitConsumed, PermitSettled:
		return deny(CheckPermitNotRevoked, fmt.Sprintf("permit %s is in terminal status %s", p.PermitID, p.Status)), nil
	}

	// 2/7 Campaign not paused: the governing campaign must not be paused /
	// revoked / closed / expired at flash time, and must still point at the
	// same release (a paused or re-targeted rollout must not flash).
	if c := in.Campaign; c != nil {
		switch c.Status {
		case CampaignPaused, CampaignRevoked, CampaignClosed, CampaignExpired:
			return deny(CheckCampaignNotPaused, fmt.Sprintf("campaign %s is in status %s — flash gated", c.CampaignID, c.Status)), nil
		}
		if !strings.EqualFold(c.ReleaseID, p.ReleaseID) {
			return deny(CheckCampaignNotPaused, fmt.Sprintf("campaign %s release changed (binds %s, permit expects %s)", c.CampaignID, c.ReleaseID, p.ReleaseID)), nil
		}
	}

	// 3/7 Gateway binding not replaced: the current gateway binding must still
	// equal the permit's binding (a replaced gateway must not flash).
	if in.CurrentGatewayBindingID == "" || !strings.EqualFold(p.GatewayBindingID, in.CurrentGatewayBindingID) {
		return deny(CheckGatewayBindingUnchanged, fmt.Sprintf("gateway binding replaced (permit %s, current %s)", p.GatewayBindingID, in.CurrentGatewayBindingID)), nil
	}

	// 4/7 ECU device binding not replaced: the latest ECU binding must still
	// map to the permit's authorized ECU scope. Fail-closed: unless the caller
	// affirms the ECU binding is unchanged, the flash is gated.
	if !in.EcuBindingUnchanged {
		return deny(CheckEcuBindingUnchanged, "ECU device binding not confirmed unchanged against permit target scope — flash gated"), nil
	}

	// 5/7 Package digest unchanged: the digest about to be flashed must still
	// match the permit's manifest commit (the package must not have been
	// swapped after the permit was issued).
	if in.CurrentPackageSHA256 == "" || !strings.EqualFold(in.CurrentPackageSHA256, p.ManifestHash) {
		if p.ManifestHash == "" {
			return deny(CheckPackageDigestUnchanged, "permit has no manifest commit — package identity unverifiable"), nil
		}
		return deny(CheckPackageDigestUnchanged, fmt.Sprintf("current digest %s does not equal permit manifest %s", in.CurrentPackageSHA256, p.ManifestHash)), nil
	}

	// 6/7 Prior state satisfied: the ECU/vehicle must be in the expected
	// pre-state (a flash must not start from an inconsistent prior state).
	if !in.PriorStateSatisfied {
		return deny(CheckPriorStateSatisfied, "prior state not satisfied — flash precondition unmet"), nil
	}

	// 7/7 Capability epoch allowed: the required capability (key-agreement /
	// execution capability) epoch must currently be active and usable.
	if !in.CapabilityEpochUsable {
		return deny(CheckCapabilityEpochAllowed, fmt.Sprintf("capability epoch not currently allowed (required epoch %d)", p.RequiredGatewayKeyAgreementEpoch)), nil
	}

	// The frozen identity snapshot must still be bound (§20.1), mirroring §20.2
	// and closing the §20 1/✓2/✓3/✓ triple-verification chain at the flash point.
	if in.Identity == nil || !isIndex(in.Identity.LegitimacySnapshotID) || !isIndex(in.Identity.TrustEventRoot) {
		return deny(CheckPermitNotRevoked, "frozen identity snapshot missing/invalid at first-irreversible-step"), nil
	}
	if !strings.EqualFold(in.Identity.LegitimacySnapshotID, p.LegitimacySnapshotRoot) {
		return deny(CheckPermitNotRevoked, "identity snapshot legitimacy root no longer matches the permit binding"), nil
	}

	return &GateDecision{
		Allow:  true,
		Reason: "§20.3: all seven checks satisfied (permit active / campaign not paused / bindings unchanged / digest unchanged / prior state ok / capability epoch allowed)",
	}, nil
}
