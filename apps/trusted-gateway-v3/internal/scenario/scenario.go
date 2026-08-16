// Package scenario defines the demo scenarios (design book §9-10) and
// applies them to the demo truth state. Scenarios mutate the SIMULATED
// truth so the console can replay the exact attack/closed-loop stories the
// design book specifies. Every scenario keeps source=simulated.
package scenario

import (
	"fmt"

	"aegisdrive/trusted-gateway-v3/internal/truth"
)

// Definition describes one selectable demo scenario.
type Definition struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Expected is the decision the scenario is designed to produce
	// (informational; the real verdict comes from the chain).
	Expected string `json:"expected"`
	// Apply mutates the demo truth state. Excluded from JSON (func type).
	Apply func(*truth.DemoState) `json:"-"`
}

// Library is the fixed scenario set from the design book.
func Library() []Definition {
	return []Definition{
		{
			ID:          "normal-ota",
			Name:        "正常 OTA（全部通过）",
			Description: "KERI PASS + Governance PASS + Binding PASS + Trust PASS + Policy PASS → ALLOW",
			Expected:    "ALLOW",
			Apply:       func(s *truth.DemoState) { *s = *truth.NewDemoState() },
		},
		{
			ID:          "governance-revoked",
			Name:        "治理权限已撤销",
			Description: "身份有效、签名正确，但 OTA_ADMIN 能力已被撤销 → DENY（身份可信 ≠ 行为被授权）",
			Expected:    "DENY",
			Apply: func(s *truth.DemoState) {
				*s = *truth.NewDemoState()
				s.ChainStatus = "SUSPENDED"
				s.ChainTxHash = "0xdemo-revoke-tx"
			},
		},
		{
			ID:          "keri-stale",
			Name:        "KERI 控制状态异常",
			Description: "治理权限存在，但 KERI 控制状态 STALE/REVOKED → DENY（有权限≠当前控制者有效）",
			Expected:    "DENY",
			Apply: func(s *truth.DemoState) {
				*s = *truth.NewDemoState()
				s.KeriStatus = "REVOKED"
			},
		},
		{
			ID:          "keri-identity-unknown",
			Name:        "KERI 身份不存在",
			Description: "AID 未在 KEL 中解析（identity_resolution 失败）→ DENY",
			Expected:    "DENY",
			Apply: func(s *truth.DemoState) {
				*s = *truth.NewDemoState()
				s.KeriAIDKnown = false
			},
		},
		{
			ID:          "keri-said-missing",
			Name:        "KEL 头 SAID 缺失",
			Description: "KEL head event digest 为空，无法与链上 SAID 比对（event_said 失败）→ DENY",
			Expected:    "DENY",
			Apply: func(s *truth.DemoState) {
				*s = *truth.NewDemoState()
				s.KeriEventDigest = ""
				s.ChainEventSaidRef = ""
			},
		},
		{
			ID:          "chain-said-mismatch",
			Name:        "链上 SAID 与本地 KEL 不一致",
			Description: "chain event_said_ref ≠ local KEL event digest（chain_said 失败）→ DENY",
			Expected:    "DENY",
			Apply: func(s *truth.DemoState) {
				*s = *truth.NewDemoState()
				s.ChainEventSaidRef = "0x-different-said"
			},
		},
		{
			ID:          "chain-receipt-failed",
			Name:        "链上最终性回执失败",
			Description: "Besu 最终性 receipt FAILED（chain_receipt 失败）→ DENY，不进入业务 ACTIVE",
			Expected:    "DENY",
			Apply: func(s *truth.DemoState) {
				*s = *truth.NewDemoState()
				s.ChainReceipt = "FAILED"
			},
		},
		{
			ID:          "chain-pending-governance",
			Name:        "链上治理未最终化",
			Description: "链不可达/未最终化时新控制状态 PENDING_GOVERNANCE（chain_head_status 失败）→ DENY",
			Expected:    "DENY",
			Apply: func(s *truth.DemoState) {
				*s = *truth.NewDemoState()
				s.ChainStatus = "PENDING_GOVERNANCE"
			},
		},
		{
			ID:          "illegal-binding",
			Name:        "非法 Gateway/Vehicle Binding",
			Description: "合法请求 + 合法身份，但 GW-02 试图控制 VEHICLE-01（预期 GW-01）→ DENY",
			Expected:    "DENY",
			Apply: func(s *truth.DemoState) {
				*s = *truth.NewDemoState()
				// The request gateway (gw-02) differs from the expected
				// gateway (gw-01) bound to the vehicle.
				s.ExpectedGatewayID = "gw-01"
			},
		},
		{
			ID:          "low-trust",
			Name:        "低信任分数",
			Description: "身份/治理/绑定都通过，但 Trust 60 < Required 80 → DENY",
			Expected:    "DENY",
			Apply: func(s *truth.DemoState) {
				*s = *truth.NewDemoState()
				s.TrustScore = 60
				s.SecurityEvents = 1
			},
		},
		{
			ID:          "trust-recovery",
			Name:        "动态信誉闭环（先事件后恢复）",
			Description: "第一次异常事件 92→58；恢复后可再次尝试（本场景展示事件计数与分数联动）",
			Expected:    "DENY（事件后）",
			Apply: func(s *truth.DemoState) {
				*s = *truth.NewDemoState()
				s.TrustScore = 58
				s.TrustRequired = 80
				s.SecurityEvents = 1
			},
		},
	}
}

// ByID returns the scenario with the given id.
func ByID(id string) (Definition, error) {
	for _, d := range Library() {
		if d.ID == id {
			return d, nil
		}
	}
	return Definition{}, fmt.Errorf("scenario: unknown id %q", id)
}

// ApplyTo resets the demo state and applies the scenario mutation.
func (d Definition) ApplyTo(state *truth.DemoState) {
	if d.Apply == nil {
		*state = *truth.NewDemoState()
		return
	}
	d.Apply(state)
}
