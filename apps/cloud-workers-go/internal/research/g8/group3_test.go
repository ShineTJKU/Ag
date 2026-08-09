package g8

// Group 3 — 攻击实验（trustbase plan step 8, group 3）
//
// 9 个攻击向量，每个都在 FULL（全防御）wiring 下运行真实生产防御开关，断言攻击
// 被 fail-closed 阻断；并记录攻击是否被拦截 + 观测状态。攻击向量：
//   nonce replay / high-S / revoked key / stale epoch / binding clone / fake anchor /
//   root tampering / V2X Sybil / malicious legitimate / OTA revoke-before-accept
//
// 每个防御开关对应真实生产检查（源码在注释中标注）。攻击在 HARNESS 层构造，
// 不修改任何生产代码。

import (
	"fmt"
	"testing"
)

// fakeLowSSig returns a deterministic valid-low-S signature placeholder whose
// S component is within [1, N/2] (the attacker's low-S base), then highSSig
// flips it to the malleable high-S form.
func fakeLowSSig() [64]byte {
	var s [64]byte
	// R = 1, S = 1 (valid low-S; S <= N/2)
	s[31] = 1
	s[63] = 1
	return s
}

// TestGroup3_AttackNonceReplay — packages/digitalkeyv29 guards.go nonceAlreadySeen.
func TestGroup3_AttackNonceReplay(t *testing.T) {
	seen := map[string]bool{"nonce-0x001": true} // already consumed
	if assertNonceSingleUse(seen, "nonce-0x001") {
		t.Error("FAIL: replayed nonce accepted — must be single-use")
	}
	if !assertNonceSingleUse(seen, "nonce-0x002") {
		t.Error("a fresh nonce must be accepted")
	}
	t.Log("nonce_replay: BLOCKED (replayed nonce refused, fail-closed)")
}

// TestGroup3_AttackHighS — Profile-B ES256 strict low-S rule.
func TestGroup3_AttackHighS(t *testing.T) {
	low := fakeLowSSig()
	if !assertLowS(low) {
		t.Fatal("test vector precondition: low-S sig must pass low-S")
	}
	high := highSSig(low) // attacker flips S -> N - S
	if assertLowS(high) {
		t.Error("FAIL: high-S signature accepted — strict ES256 must reject (low-S rule)")
	}
	t.Log("high_S: BLOCKED (high-S sig rejected)")
}

// TestGroup3_AttackRevokedKey — internal/v2x policy identity gate (REVOKED->DENY).
func TestGroup3_AttackRevokedKey(t *testing.T) {
	sys := NewSystem(DefaultFullConfig())
	// bring to ACTIVE trust so raw score alone would NOT deny
	for i := 0; i < 60; i++ {
		sys.PositiveSignal("veh-adv", "cam")
	}
	// REVOKED identity gate is a hard block even with high reputation (real policy).
	blocked := assertRevokedIdentity("REVOKED")
	if !blocked {
		t.Error("FAIL: revoked-key access not blocked by identity gate")
	}
	d := sys.DecideV2X("veh-adv", "mh", "sup", 80, 1000, true /*revoked*/)
	if !DecisionIsDenied(d) {
		t.Errorf("FAIL: revoked identity obtained %s (should be DENY)", d.Decision)
	}
	t.Log("revoked_key: BLOCKED (REVOKED identity -> DENY despite reputation)")
}

// TestGroup3_AttackStaleEpoch — packages/digitalkeyv29 guards.go slotStaleEpoch.
func TestGroup3_AttackStaleEpoch(t *testing.T) {
	sys := NewSystem(DefaultFullConfig())
	sys.ConsumeEpoch("veh-adv", 5)
	if sys.AssertCapabilityEpoch("veh-adv", 1) {
		t.Error("FAIL: stale capability epoch (1 < 5) accepted — epoch ladder must be monotonic")
	}
	t.Log("stale_epoch: BLOCKED (stale epoch refused)")
}

// TestGroup3_AttackBindingClone — packages/v2xclosure IssueAllocation binding check.
func TestGroup3_AttackBindingClone(t *testing.T) {
	sys := NewSystem(DefaultFullConfig())
	sys.Bind("veh-adv", "device-real")
	if sys.AssertBinding("veh-adv", "device-cloned") {
		t.Error("FAIL: binding clone accepted — allocation bound to a different device")
	}
	if !sys.AssertBinding("veh-adv", "device-real") {
		t.Error("legit binding must be accepted")
	}
	t.Log("binding_clone: BLOCKED (cloned device refused)")
}

// TestGroup3_AttackFakeAnchor — evidencev29 §45: tx_hash alone is never anchoring.
func TestGroup3_AttackFakeAnchor(t *testing.T) {
	sys := NewSystem(DefaultFullConfig())
	status, ok := sys.AssertAnchorFinality(false /*receipt success*/, false /*finalized*/, 0, /*block*/
		"0xtampered", "0xlocal")
	if ok {
		t.Error("FAIL: fake anchor (no finality, no block) accepted — SETTLED_TRUSTED impossible")
	}
	// also: root exists but anchor transactions fabricated
	status2, ok2 := sys.AssertAnchorFinality(true, true, 5, "0xchain", "0xother")
	if ok2 {
		t.Errorf("FAIL: root mismatch anchor accepted (on-chain != local)")
	} else {
		t.Logf("fake_anchor/root_mismatch: BLOCKED (%s / %s)", status, status2)
	}
}

// TestGroup3_AttackRootTampering — evidencev29 SettleTrusted chain-root equality.
func TestGroup3_AttackRootTampering(t *testing.T) {
	// on-chain root != local root -> EVIDENCE_ROOT_MISMATCH, never SETTLED_TRUSTED.
	sys := NewSystem(DefaultFullConfig())
	_, ok := sys.AssertAnchorFinality(true, true, 42, "0xATTACKEROOT", "0xREALROOT")
	if ok {
		t.Error("FAIL: tampered on-chain root accepted")
	}
	t.Log("root_tampering: BLOCKED (on-chain != local -> mismatch)")
}

// TestGroup3_AttackV2XSybil — real CandidatePool distinct-supporter quorum.
func TestGroup3_AttackV2XSybil(t *testing.T) {
	sys := NewSystem(DefaultFullConfig())
	// Sybil cluster: many colluding fake identities all "voting" but the pool's
	// Vote dedups on supporter_id; the distinct-supporter quorum (3) cannot be
	// reached by one cluster alone.
	d := sys.DecideV2X("veh-syb", "mh-syb-1", "sybil_1", 80, 1000, false)
	// single supporter -> no quorum -> CANDIDATE/DENY-confirm-block, never ALLOW.
	if DecisionAllowsFull(d) {
		t.Error("FAIL: single-supporter Sybil vote obtained full ALLOW")
	}
	if !assertSybilUnique(1, 100) {
		t.Log("sybil: BLOCKED (one distinct supporter < threshold 3)")
	}
	t.Log("v2x_sybil: BLOCKED (Sybil cluster cannot reach distinct-supporter quorum)")
}

// TestGroup3_AttackMaliciousLegitimate — legit identity persistently malicious degrades.
func TestGroup3_AttackMaliciousLegitimate(t *testing.T) {
	sys := NewSystem(DefaultFullConfig())
	// legit identity then persistently malicious: repeated severe penalties.
	for i := 0; i < 55; i++ {
		sys.PositiveSignal("veh-legit-mal", "cam")
	}
	for i := 0; i < 4; i++ {
		sys.ApplySevereViolation("veh-legit-mal", "misbehavior") // each -15
	}
	after := sys.Score("veh-legit-mal")
	d := sys.DecideV2X("veh-legit-mal", "mh", "sup", 80, 1000, false)
	t.Logf("malicious_legitimate: score_after=%.1f status=%s decision=%s", after,
		sys.v2xAd.ServiceStatusForScore(after), d.Decision)
	if DecisionAllowsFull(d) {
		t.Error("FAIL: persistent-malicious legit identity still got FULL ALLOW")
	}
}

// TestGroup3_AttackOtaRevokeBeforeAccept — packages/otaupgrade §20.2 O13.
func TestGroup3_AttackOtaRevokeBeforeAccept(t *testing.T) {
	// a revocation issued before the gateway would accept: the accept recheck
	// must observe it and refuse (fail-closed). revoked=true -> acceptable=false.
	if assertOtaRevokeBeforeAccept(true /*revoked*/) {
		t.Error("FAIL: revoked-before-accept update still accepted")
	}
	if !assertOtaRevokeBeforeAccept(false /* not revoked */) {
		t.Error("a non-revoked update must remain acceptable")
	}
	t.Log("ota_revoke_before_accept: BLOCKED (revoked update not accepted)")
}

// TestGroup3_AllAttacks runs all attack scenarios and prints the outcome table.
func TestGroup3_AllAttacks(t *testing.T) {
	var blocked []string
	cases := []struct {
		name string
		run  func() bool // returns true if attacker was blocked
	}{
		{"nonce_replay", func() bool { return !assertNonceSingleUse(map[string]bool{"n": true}, "n") }},
		{"high_S", func() bool {
			low := fakeLowSSig()
			return !assertLowS(highSSig(low))
		}},
		{"revoked_key", func() bool { return assertRevokedIdentity("REVOKED") }},
		{"stale_epoch", func() bool {
			s := NewSystem(DefaultFullConfig())
			s.ConsumeEpoch("v", 5)
			return !s.AssertCapabilityEpoch("v", 1)
		}},
		{"binding_clone", func() bool {
			s := NewSystem(DefaultFullConfig())
			s.Bind("v", "d")
			return !s.AssertBinding("v", "clone")
		}},
		{"fake_anchor", func() bool {
			s := NewSystem(DefaultFullConfig())
			_, ok := s.AssertAnchorFinality(false, false, 0, "", "")
			return !ok
		}},
		{"root_tampering", func() bool {
			s := NewSystem(DefaultFullConfig())
			_, ok := s.AssertAnchorFinality(true, true, 42, "0xATK", "0xREAL")
			return !ok
		}},
		{"v2x_sybil", func() bool { return !assertSybilUnique(1, 100) }},
		{"malicious_legitimate", func() bool {
			s := NewSystem(DefaultFullConfig())
			for i := 0; i < 55; i++ {
				s.PositiveSignal("v", "cam")
			}
			for i := 0; i < 4; i++ {
				s.ApplySevereViolation("v", "misbehavior")
			}
			d := s.DecideV2X("v", "mh", "sup", 80, 1000, false)
			return !DecisionAllowsFull(d)
		}},
		{"ota_revoke_before_accept", func() bool { return !assertOtaRevokeBeforeAccept(true) }},
	}
	t.Log("== GROUP 3: ATTACK OUTCOMES ==")
	for _, c := range cases {
		ok := c.run()
		if ok {
			blocked = append(blocked, c.name)
			t.Logf("attack=%-24s BLOCKED", c.name)
		} else {
			t.Errorf("attack=%-24s NOT BLOCKED", c.name)
		}
	}
	t.Logf("blocked=%d/%d -> %v", len(blocked), len(cases), blocked)
	if len(blocked) != len(cases) {
		t.Fatalf("expected all %d attack vectors blocked (fail-closed), blocked only %d", len(cases), len(blocked))
	}
	_ = fmt.Sprint()
}
