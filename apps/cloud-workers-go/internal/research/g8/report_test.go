package g8

// report_test.go — emits the G8 experiment comparison tables so the evidence
// bundle can capture a stable, plain-text report produced from the SAME test
// run that produced the metrics (no separate "fake" generator).

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// writeReport writes the three-group comparison report to the given directory.
func writeReport(outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	var b strings.Builder

	b.WriteString("AegisDrive ISE-R G8-RESEARCH 科研实验套件 — 对比报告\n")
	b.WriteString(fmt.Sprintf("generated: %s\n\n", time.Now().Format(time.RFC3339)))

	// Group 1
	b.WriteString("== 组1 Settlement 反馈价值：攻击一次后下一次请求 ==\n")
	b.WriteString("wiring        attack  next-decision  next-reason\n")
	for _, w := range []Wiring{WiringFull, WiringBaseline} {
		next, out := runGroup1(w, 3, true)
		reason := strings.ReplaceAll(next.Reason, "\n", " ")
		b.WriteString(fmt.Sprintf("%-12s spoofing %-14s %s\n", w, next.Decision, reason))
		_ = out
	}
	b.WriteString("\n")

	// Group 2
	b.WriteString("== 组2 消融：错误授权率 / 错误拒绝率 / 重复攻击成功 / 跨域误伤 / 审计重建 / 时延 ==\n")
	b.WriteString(fmt.Sprintf("%-24s %-9s %-9s %-9s %-9s %-9s %-9s %-9s\n", "wiring", "falseAuth", "falseDeny", "repeatSuc", "crossFx", "audit", "revokeLat", "avgAuthLat"))
	for _, r := range runAblation() {
		b.WriteString(fmt.Sprintf("%-24s %.4f   %.4f   %-6d   %.3f   %.3f   %.2fms   %.3fms\n",
			r.Wiring, r.FalseAuthRate, r.FalseDenyRate, r.RepeatSuc, r.CrossDomainRate, r.AuditReconRate, r.RevokeLatencyMS, r.AvgLatencyMS))
	}
	b.WriteString("\n")

	// Group 3
	b.WriteString("== 组3 攻击：10 个向量在 FULL（全防御）下的阻断结果 ==\n")
	b.WriteString("attack                     blocked\n")
	cases := []struct {
		name string
		run  func() bool
	}{
		{"nonce_replay", func() bool { return !assertNonceSingleUse(map[string]bool{"n": true}, "n") }},
		{"high_S", func() bool { low := fakeLowSSig(); return !assertLowS(highSSig(low)) }},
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
			return !DecisionAllowsFull(s.DecideV2X("v", "mh", "sup", 80, 1000, false))
		}},
		{"ota_revoke_before_accept", func() bool { return !assertOtaRevokeBeforeAccept(true) }},
	}
	for _, c := range cases {
		blk := c.run()
		b.WriteString(fmt.Sprintf("%-28s %v\n", c.name, blk))
	}

	return os.WriteFile(filepath.Join(outDir, "g8-comparison-report.txt"), []byte(b.String()), 0o644)
}

// TestEmitReport emits the report into the evidence bundle directory given by
// G8_EVIDENCE_DIR (or ./g8-out when unset). Kept as a test so the same binary
// that validates the assertions also produces the captured artifact.
func TestEmitReport(t *testing.T) {
	outDir := os.Getenv("G8_EVIDENCE_DIR")
	if outDir == "" {
		outDir = filepath.Join("g8-out")
	}
	if err := writeReport(outDir); err != nil {
		t.Fatalf("write report: %v", err)
	}
	t.Logf("report written to %s", outDir)
}
