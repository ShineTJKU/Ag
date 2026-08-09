# RM2 实施路线图（Roadmap）— P1/P2 分期 + 任务卡索引

> 版本: RM2-ROADMAP-v1 | 2026-08-09 | 状态: DRAFT→冻结（随 RM2-00B G0 冻结）
> 基线与 ADR: RM2-D2 + RM2-ADR-001 + RM2-00B AUTHORITY_MODEL

## 阶段定义

**P1 — 核心治理闭环（优先，直接闭合 CA/DA-01 全部 CRITICAL/MAJOR）**
- 目标: 三业务反馈闭环生产成立（Gate G3）+ 安全前置 + TypedAuthorization + Capability 读写闭环
- 时间: 尽快（Gate G3 是"是否敢宣称闭环"的唯一判据）

**P2 — 设计后段（Control Plane / 域治理扩展）**
- 目标: KERI（ADR-001 OPTION A）+ Eligibility + Risk + OTA 治理 + 离线 DK + V2X 伪名 + Propagation + Projection
- 前置: P1 Gate G3 全 PASS（RM2-D2 §113 禁止提前宣称闭环）

## P1 任务卡（tasks/active/ 已建）

| 卡 | 内容 | 依赖 | Gate |
|---|---|---|---|
| RM2-00A-SECURITY | 默认密钥 fail-closed + manifest fail-closed + 匿名读关 | — | G0 |
| RM2-00B-DESIGN-FREEZE | AUTHORITY_MODEL/协议/状态机/RTM/Migration 规划 | 00A（文档可并行） | G0 |
| RM2-04-TYPED-AUTHZ | TypedAuthorizationRequest/Decision + AuthorizeTyped + AuthoritySnapshot + operation 16 态 | 00A/00B | G2 |
| RM2-06-CAPABILITY-SETTLEMENT | capability_epoch_records+heads + CAS transition + CapabilityPort 生产读 | 00A/00B | G2/G3 |
| RM2-06C-OTA-FEEDBACK | OTA Feedback E2E + Gate B/C 生产接线 | 04, 06 | G3 |
| RM2-06D-DK-FEEDBACK | DK Feedback E2E + ReplaceBinding 生产接线 | 04, 06 | G3 |
| RM2-06E-V2X-FEEDBACK | V2X Feedback E2E + V2X settlement 生产 | 04, 06 | G3 |
| RM2-G3-FEEDBACK-GATE | 三域闭环独立门禁验收 | 06C/D/E | G3 ✅ |

## P2 任务卡（占位，P1 G3 PASS 后细化冻结）

| 卡 | 内容 | Gate |
|---|---|---|
| RM2-01-KERI | services/keri-verifier（keripy）+ ControlStatePort + E2E-01 | G1 |
| RM2-02-CHECKPOINT | control_states/events + key_state_checkpoints + 合约 + live E2E | G1 |
| RM2-03-ELIGIBILITY | eligibility_profiles + 参与授权 + transition | G2 |
| RM2-05-RISK | RiskPort + OTA/DK/V2X RiskPolicy + risk_snapshots | G2 |
| RM2-07-OTA-GOV | ota_suppliers/approvals/targets/prestate/permits + 三次 Gate 全模型 | G4 |
| RM2-08-DK-OFFLINE | 离线 lease/use-slot/双回执/reconcile + E2E-05 | G4 |
| RM2-09-V2X-PSEUDO | 伪名/allocation epoch/counter + V2X 身份分离 | G4 |
| RM2-10-PROPAGATION | risk_propagation_rules + blast-radius + E2E-06 | G4 |
| RM2-11-PROJECTION | projection-worker 部署 + governance_subject_projection + API v2 + UI | G5 |
| RM2-G6-SECURITY | 13 类攻击测试 | G6 |
| RM2-FINAL | 20 问 + fresh deploy + 报告 | 全 |

## 依赖图

```text
00A → 00B → 04 → 06 → 06C/D/E → G3
                  └→ 01/02(KERI) → 03 → 05 → 07/08/09 → 10 → 11 → G6 → FINAL
```

## 纪律（RM2-D2 §119）

- 每张卡: BASE → IMPLEMENTATION COMMIT → EVIDENCE COMMIT
- 禁止 status-only / fake authorization / 审计说 PASS 就提交
- 每张卡证据: evidence/rm2/<task>/<run-id>/ + manifest.sha256

— 起草: Hermes Agent（team-lead）| 2026-08-09
