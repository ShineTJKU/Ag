package otaupgrade

import (
	"strings"
	"testing"
)

// ===========================================================================
// §20.2 Gateway-accept re-verification (O13) — 三元组复核
// ===========================================================================

// A held ISSUED permit copy must not be accepted when the authority's latest
// re-read final state shows the permit was revoked (防撤销后旧任务仍执行).
func TestRecheck_AcceptDeniedWhenPermitRevokedOnAuthority(t *testing.T) {
	p := testPermit(t, "o13-revoke")
	gd, err := VerifyAcceptPreconditions(&AcceptRecheckInput{
		Permit:                  p,
		Now:                     6000,
		LatestPermitStatus:      PermitRevoked, // authority re-read
		CurrentGatewayBindingID: p.GatewayBindingID,
		GatewayBindingActive:    true,
		Identity:                &IdentitySnapshot{LegitimacySnapshotID: p.LegitimacySnapshotRoot, TrustEventRoot: idx("t-root")},
	})
	if err != nil {
		t.Fatalf("VerifyAcceptPreconditions: %v", err)
	}
	if gd.Allow {
		t.Fatal("§20.2: a permit whose latest authority state is REVOKED must not be accepted")
	}
	if !strings.Contains(gd.Reason, "not ISSUED") {
		t.Fatalf("§20.2: reason should flag final state not ISSUED, got %q", gd.Reason)
	}
}

// Equally, a held EXECUTING/CONSUMED/SETTLED copy must not be accepted (the
// old task must not resume after the authority moved it to a terminal state).
func TestRecheck_AcceptDeniedWhenPermitConsumedOnAuthority(t *testing.T) {
	p := testPermit(t, "o13-consumed")
	gd, err := VerifyAcceptPreconditions(&AcceptRecheckInput{
		Permit:                  p,
		Now:                     6000,
		LatestPermitStatus:      PermitConsumed, // authority re-read
		CurrentGatewayBindingID: p.GatewayBindingID,
		GatewayBindingActive:    true,
		Identity:                &IdentitySnapshot{LegitimacySnapshotID: p.LegitimacySnapshotRoot, TrustEventRoot: idx("t-root")},
	})
	if err != nil {
		t.Fatalf("VerifyAcceptPreconditions: %v", err)
	}
	if gd.Allow {
		t.Fatal("§20.2: a permit whose latest authority state is CONSUMED must not be accepted")
	}
}

// Expired permits must be rejected at accept time.
func TestRecheck_AcceptDeniedWhenPermitExpired(t *testing.T) {
	p := testPermit(t, "o13-expiry") // ValidUntil=9000 in testPermit
	gd, err := VerifyAcceptPreconditions(&AcceptRecheckInput{
		Permit:                  p,
		Now:                     10_000, // > ValidUntil
		LatestPermitStatus:      PermitIssued,
		CurrentGatewayBindingID: p.GatewayBindingID,
		GatewayBindingActive:    true,
		Identity:                &IdentitySnapshot{LegitimacySnapshotID: p.LegitimacySnapshotRoot, TrustEventRoot: idx("t-root")},
	})
	if err != nil {
		t.Fatalf("VerifyAcceptPreconditions: %v", err)
	}
	if gd.Allow {
		t.Fatal("§20.2: an expired permit must not be accepted")
	}
	if !strings.Contains(gd.Reason, "expired") {
		t.Fatalf("§20.2: reason should mention expiry, got %q", gd.Reason)
	}
}

// A replaced gateway binding must reject the old task (防 gateway 被替换后旧任务
// 仍执行).
func TestRecheck_AcceptDeniedWhenGatewayBindingReplaced(t *testing.T) {
	p := testPermit(t, "o13-gepl")
	gd, err := VerifyAcceptPreconditions(&AcceptRecheckInput{
		Permit:                  p,
		Now:                     6000,
		LatestPermitStatus:      PermitIssued,
		CurrentGatewayBindingID: idx("gateway-NEW"), // different from p.GatewayBindingID
		GatewayBindingActive:    true,
		Identity:                &IdentitySnapshot{LegitimacySnapshotID: p.LegitimacySnapshotRoot, TrustEventRoot: idx("t-root")},
	})
	if err != nil {
		t.Fatalf("VerifyAcceptPreconditions: %v", err)
	}
	if gd.Allow {
		t.Fatal("§20.2: a permit for a replaced gateway binding must not be accepted")
	}
	if !strings.Contains(gd.Reason, "gateway binding replaced") {
		t.Fatalf("§20.2: reason should flag gateway binding replaced, got %q", gd.Reason)
	}
}

// A gateway binding that is no longer active (revoked/suspended) must reject.
func TestRecheck_AcceptDeniedWhenGatewayBindingInactive(t *testing.T) {
	p := testPermit(t, "o13-ginactive")
	gd, err := VerifyAcceptPreconditions(&AcceptRecheckInput{
		Permit:                  p,
		Now:                     6000,
		LatestPermitStatus:      PermitIssued,
		CurrentGatewayBindingID: p.GatewayBindingID,
		GatewayBindingActive:    false,
		Identity:                &IdentitySnapshot{LegitimacySnapshotID: p.LegitimacySnapshotRoot, TrustEventRoot: idx("t-root")},
	})
	if err != nil {
		t.Fatalf("VerifyAcceptPreconditions: %v", err)
	}
	if gd.Allow {
		t.Fatal("§20.2: an inactive (revoked/suspended) gateway binding must not accept")
	}
}

// A missing/stale frozen identity snapshot must reject (fail-closed).
func TestRecheck_AcceptDeniedWhenIdentitySnapshotMissing(t *testing.T) {
	p := testPermit(t, "o13-noid")
	gd, err := VerifyAcceptPreconditions(&AcceptRecheckInput{
		Permit:                  p,
		Now:                     6000,
		LatestPermitStatus:      PermitIssued,
		CurrentGatewayBindingID: p.GatewayBindingID,
		GatewayBindingActive:    true,
		Identity:                nil,
	})
	if err != nil {
		t.Fatalf("VerifyAcceptPreconditions: %v", err)
	}
	if gd.Allow {
		t.Fatal("§20.2: missing frozen identity snapshot must reject the accept")
	}
}

// All re-read preconditions satisfied => ALLOW.
func TestRecheck_AcceptAllowedWhenAllRecheckPass(t *testing.T) {
	p := testPermit(t, "o13-ok")
	gd, err := VerifyAcceptPreconditions(&AcceptRecheckInput{
		Permit:                  p,
		Now:                     6000,
		LatestPermitStatus:      PermitIssued,
		CurrentGatewayBindingID: p.GatewayBindingID,
		GatewayBindingActive:    true,
		Identity:                &IdentitySnapshot{LegitimacySnapshotID: p.LegitimacySnapshotRoot, TrustEventRoot: idx("t-root")},
	})
	if err != nil {
		t.Fatalf("VerifyAcceptPreconditions: %v", err)
	}
	if !gd.Allow {
		t.Fatalf("§20.2: all recheck preconditions satisfied should ALLOW, got reason %q", gd.Reason)
	}
}

// ===========================================================================
// §20.3 First-irreversible-flash re-verification (O24) — 七项检查组合 gate
// ===========================================================================

// buildPreFlash builds the minimal all-satisfied §20.3 input from a permit.
func buildPreFlash(t *testing.T, label string) *PreFlashRecheckInput {
	t.Helper()
	p := testPermit(t, label)
	return &PreFlashRecheckInput{
		Permit:                  p,
		Campaign:                &UpgradeCampaign{CampaignID: p.CampaignID, ReleaseID: p.ReleaseID, Status: CampaignActive},
		Identity:                &IdentitySnapshot{LegitimacySnapshotID: p.LegitimacySnapshotRoot, TrustEventRoot: idx("t-root")},
		CurrentGatewayBindingID: p.GatewayBindingID,
		EcuBindingUnchanged:     true,
		CurrentPackageSHA256:    p.ManifestHash,
		PriorStateSatisfied:     true,
		CapabilityEpochUsable:   true,
	}
}

// Check 1/7: a revoked permit must DENY at the first-irreversible-flash gate.
func TestRecheck_PreFlash_Check1_PermitRevoked(t *testing.T) {
	in := buildPreFlash(t, "o24-c1")
	in.Permit.Status = PermitRevoked
	gd, err := VerifyPreFirstIrreversibleStep(in)
	if err != nil {
		t.Fatalf("VerifyPreFirstIrreversibleStep: %v", err)
	}
	if gd.Allow || !strings.Contains(gd.Reason, "check 1/7") {
		t.Fatalf("§20.3 check 1/7 must DENY a revoked permit, got allow=%v reason=%q", gd.Allow, gd.Reason)
	}
}

// Check 2/7: a paused campaign must DENY.
func TestRecheck_PreFlash_Check2_CampaignPaused(t *testing.T) {
	in := buildPreFlash(t, "o24-c2")
	in.Campaign.Status = CampaignPaused
	gd, err := VerifyPreFirstIrreversibleStep(in)
	if err != nil {
		t.Fatalf("VerifyPreFirstIrreversibleStep: %v", err)
	}
	if gd.Allow || !strings.Contains(gd.Reason, "check 2/7") {
		t.Fatalf("§20.3 check 2/7 must DENY a paused campaign, got allow=%v reason=%q", gd.Allow, gd.Reason)
	}
}

// Check 3/7: a replaced gateway binding must DENY.
func TestRecheck_PreFlash_Check3_GatewayBindingReplaced(t *testing.T) {
	in := buildPreFlash(t, "o24-c3")
	in.CurrentGatewayBindingID = idx("gateway-NEW")
	gd, err := VerifyPreFirstIrreversibleStep(in)
	if err != nil {
		t.Fatalf("VerifyPreFirstIrreversibleStep: %v", err)
	}
	if gd.Allow || !strings.Contains(gd.Reason, "check 3/7") {
		t.Fatalf("§20.3 check 3/7 must DENY a replaced gateway binding, got allow=%v reason=%q", gd.Allow, gd.Reason)
	}
}

// Check 4/7: an ECU device binding that is not confirmed unchanged must DENY
// (fail-closed default false).
func TestRecheck_PreFlash_Check4_EcuBindingChanged(t *testing.T) {
	in := buildPreFlash(t, "o24-c4")
	in.EcuBindingUnchanged = false
	gd, err := VerifyPreFirstIrreversibleStep(in)
	if err != nil {
		t.Fatalf("VerifyPreFirstIrreversibleStep: %v", err)
	}
	if gd.Allow || !strings.Contains(gd.Reason, "check 4/7") {
		t.Fatalf("§20.3 check 4/7 must DENY an unconfirmed ECU binding, got allow=%v reason=%q", gd.Allow, gd.Reason)
	}
}

// Check 5/7: a package digest that changed since issuance must DENY.
func TestRecheck_PreFlash_Check5_PackageDigestChanged(t *testing.T) {
	in := buildPreFlash(t, "o24-c5")
	in.CurrentPackageSHA256 = idx("swapped-digest") // != p.ManifestHash
	gd, err := VerifyPreFirstIrreversibleStep(in)
	if err != nil {
		t.Fatalf("VerifyPreFirstIrreversibleStep: %v", err)
	}
	if gd.Allow || !strings.Contains(gd.Reason, "check 5/7") {
		t.Fatalf("§20.3 check 5/7 must DENY a mismatched package digest, got allow=%v reason=%q", gd.Allow, gd.Reason)
	}
}

// Check 6/7: an unsatisfied prior state must DENY.
func TestRecheck_PreFlash_Check6_PriorStateUnsatisfied(t *testing.T) {
	in := buildPreFlash(t, "o24-c6")
	in.PriorStateSatisfied = false
	gd, err := VerifyPreFirstIrreversibleStep(in)
	if err != nil {
		t.Fatalf("VerifyPreFirstIrreversibleStep: %v", err)
	}
	if gd.Allow || !strings.Contains(gd.Reason, "check 6/7") {
		t.Fatalf("§20.3 check 6/7 must DENY an unsatisfied prior state, got allow=%v reason=%q", gd.Allow, gd.Reason)
	}
}

// Check 7/7: a capability epoch that is not currently allowed must DENY.
func TestRecheck_PreFlash_Check7_CapabilityEpochNotAllowed(t *testing.T) {
	in := buildPreFlash(t, "o24-c7")
	in.CapabilityEpochUsable = false
	gd, err := VerifyPreFirstIrreversibleStep(in)
	if err != nil {
		t.Fatalf("VerifyPreFirstIrreversibleStep: %v", err)
	}
	if gd.Allow || !strings.Contains(gd.Reason, "check 7/7") {
		t.Fatalf("§20.3 check 7/7 must DENY a disallowed capability epoch, got allow=%v reason=%q", gd.Allow, gd.Reason)
	}
}

// A missing frozen identity snapshot (extra guard closing §20.1+§20.3) DENY.
func TestRecheck_PreFlash_MissingIdentitySnapshotDenied(t *testing.T) {
	in := buildPreFlash(t, "o24-noid")
	in.Identity = nil
	gd, err := VerifyPreFirstIrreversibleStep(in)
	if err != nil {
		t.Fatalf("VerifyPreFirstIrreversibleStep: %v", err)
	}
	if gd.Allow {
		t.Fatal("§20.3: missing frozen identity snapshot must DENY the flash")
	}
}

// All seven checks satisfied => ALLOW.
func TestRecheck_PreFlash_AllSevenSatisfied_Allow(t *testing.T) {
	in := buildPreFlash(t, "o24-all")
	gd, err := VerifyPreFirstIrreversibleStep(in)
	if err != nil {
		t.Fatalf("VerifyPreFirstIrreversibleStep: %v", err)
	}
	if !gd.Allow {
		t.Fatalf("§20.3: all seven checks satisfied should ALLOW, got reason %q", gd.Reason)
	}
}

// Nil input must error (fail-closed, not a panic).
func TestRecheck_PreFlash_NilInputErrors(t *testing.T) {
	if _, err := VerifyPreFirstIrreversibleStep(nil); err == nil {
		t.Fatal("§20.3: nil input must return an error")
	}
}
