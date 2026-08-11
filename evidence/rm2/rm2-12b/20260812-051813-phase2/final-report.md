# RM2-12B Phase-2 final-report — Root governance + eager materialization

> 日期: 2026-08-12 | run-id: evidence/rm2/rm2-12b/20260812-051813-phase2
> 分支: feature/rm2-12b-v2x-physical-root @ aa0a1c3（phase-1 7ec4679 + 42cb0e5）

## 用户裁决 A（2026-08-12，冻结）

双反馈分离：
- Behavior feedback → v2x_reputation（RM2-06E，本任务不动）
- Physical-source governance → PhysicalObservationRoot.root_status（RM2-12B）
- **No capability_v2x_epoch advancement is claimed by RM2-12B**（审计证据 phase2-audit-blocker/）

## 交付

- ③ RootStateTransition adapter（internal/v2x/root_governance.go）：
  ApplyAdverseSettlement = authority 解析 → ACTIVE→MONITORED→SUSPENDED（仅前向 + settlement_id 幂等 + CAS 保护 + evidence_events 证据含 reason）；
  RegisterRoot / RegisterGatewayBinding = eager 注册（Q-A）；未知/未注册根 = 显式 UNRESOLVED no-op（绝不自我造根）。
  组合根接线 = cmd/settlement-feedback-worker dualFeedback（避免 authorityruntime↔v2x import cycle）。
- ④ Q-A eager：RootResolver 只读（缺根行 → UNRESOLVED/INV-6）；根行仅由 RegisterRoot 在签发/绑定时创建。
- ⑤ 反事实测试（核心科研点）：P1/P2/G1/G2→R1；SUSPEND R1；P1→P3 轮换后仍解析回 R1 且 SUSPENDED、零 quorum 贡献 —— **pseudonym rotation cannot escape physical-root governance**。

## 验收（真实 DB 33308）

e2e_v2x_physical_root_test.py：**PASS=9 FAIL=0**（up95 / INV-01 / INV-02 / F13 / F6 / LEGACY / Q-A eager / governance 状态机 / 轮换反事实）

## 全量回归 ⑥

| 套件 | 结果 | 说明 |
|------|------|------|
| RM2-09 pseudonym | 12/0 PASS | |
| RM2-09 v2x_chain | **BLOCKED(env)** | cloud-api 8000 未起（besu 栈未恢复），12 FAIL 全为 /health 级联；2 PASS 为 DB 级；与 12B 变更无关（既有环境 blocker） |
| RM2-10 propagation | 7/0 PASS | |
| RM2-11 projection | 9/0 PASS | |
| RM2-06E v2x feedback | 5/0 PASS | |
| RM2-12B | 9/0 PASS | |

## 状态

RM2-12B = IN_PROGRESS / PHASE-1 VALIDATED / PHASE-2 (③④⑤) COMMITTED aa0a1c3；
剩余：⑦ independent audit；v2x_chain 回归待 besu 栈恢复后补跑。
