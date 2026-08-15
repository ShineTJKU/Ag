# Change Request 注册表

Last updated: 2026-08-15

所有影响公共边界的变更必须在此注册。编号规则：`CR-XXX`，按创建顺序递增。

## CR 模板

见 `docs/governance/templates/CR-template.md`。

## 授权状态

```text
DRAFTED → SUBMITTED → AUTHORIZED → IMPLEMENTED → VERIFIED → CLOSED
                                        └→ REJECTED
                                        └→ WITHDRAWN
```

## 注册表

| ID | 标题 | 影响域 | 授权状态 | 关联任务 | 证据 |
|----|------|--------|----------|----------|------|
| CR-001 | Evidence Merkle 全量迁移 | 证据格式 / 链上锚定 | CLOSED | — | `docs/reports/evidence_merkle_full_migration_report.md` |
| CR-002 | 治理框架落地（基线/能力/任务/证据五层） | 仓库治理 / 文档结构 | AUTHORIZED | TASK-001 | `docs/audit/2026-08-06_governance_framework_audit.md` |
| CR-003 | 根目录工作树分类（WS1 延续） | 仓库结构 / Git 状态 | SUBMITTED | TASK-002 | 待审计 |
| CR-004 | AegisTrust Gateway V2 重建 | Gateway / 协议 / 安全边界 / AAOS | AUTHORIZED | TASK-013..020（逐级释放） | 2026-08-09 授权；实现未开始 |
| CR-005 | AegisDrive Automotive Shell（AAOS Level 2.5） | AAOS Home / VHAL / 车辆状态 / 系统事件 | AUTHORIZED | TASK-038..041（逐级释放） | 2026-08-10 授权；TASK-038 首发 |
| CR-006 | AegisDrive OEM HMI 壳层与应用一体化 | CarSystemUI / Car UI / AAOS Product Image / 系统应用 | AUTHORIZED | TASK-043..048（逐级释放） | `ff4e414`；TASK-043 已授权，实现未开始 |
| CR-007 | AegisDrive OpenVehicleBench 生产适配器（OVB Production Adapter） | vehicle-simulator / vehicle signal / UDS diagnostic / OVB 集成 | AUTHORIZED | G2-M13（单任务） | 见 `CR-007-ovb-production-adapter.md`；证据 `evidence/current/CR007-OVB-PRODUCTION-ADAPTER/` |
| CR-008 | AegisDrive KERI-Besu 双最终性控制平面 | 控制状态治理 / 授权边界 / 链上状态机 | AUTHORIZED | KB-00（KB-01..KB-10 逐包释放） | docs/keri-besu/ + docs/audit/AUDIT_KERI_WITNESS_LEDGER.md |
| CR-009 | Backend Truth Protocol Set v1（后端真实性整改协议冻结） | 协议契约 / 状态机 / 数据模型 / 公共接口 / 安全边界 | **AUTHORIZED** | CR-010..015 + ADR-013 逐项评审 | `docs/governance/change-requests/BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md` |

| CR-010 | T1 Anchor Finality（锚定最终性契约修订） | runtime_status_contract / chain_write_boundary / AnchorFinalityProofV1 | SUBMITTED | Wave 0 PF-01 | 规范 §4 |
| CR-011 | T2 Evidence Ingress Authority（证据写者权威修订） | evidence_integrity_contract / EvidenceWriter 单写口 | SUBMITTED | Wave 0 PF-02 | 规范 §5 |
| CR-012 | T3 Backend Truth Semantics（后端真值语义新建） | 新建 truth 协议 / Fact<T> / reason codes | SUBMITTED | Wave 0 PF-03 | 规范 §6 |
| CR-013 | T4 Vehicle Lifecycle（车辆生命周期分离新建） | 新建 vehicle lifecycle / 收窄 runtime contract | SUBMITTED | Wave 0 PF-04 | 规范 §7 |
| CR-014 | T5 OTA Campaign Lifecycle（活动生命周期新建） | 新建 campaign 协议 / install-response scope 澄清 | SUBMITTED | Wave 0 PF-05 | 规范 §8 |
| CR-015 | T6 Critical Side-Effect Semantics（关键副作用语义新建） | 新建 side-effect 协议 / Action Matrix | SUBMITTED | Wave 0 PF-06 | 规范 §9 |

## 历史变更回溯登记（2026-08-06）

以下变更发生在治理框架建立之前，已按报告追溯登记为事实记录（不重新审计，
仅用于可追溯性）：

| 变更 | 时间 | 事实来源 | 状态 |
|------|------|----------|------|
| Evidence Merkle 迁移（worker 链上锚定重构） | 2026-07~08 | evidence_merkle_full_migration_report.md | 追溯为 CR-001 |
| 批量安全修复（2026-08-02） | 2026-08-02 | docs/audit/AegisDrive_Batch_Remediation_2026-08-02.md | 历史记录 |
| 治理框架建立 | 2026-08-06 | 本次 | CR-002 |

> 追溯登记不赋予历史提交新的合法状态；它们的工程事实以报告为准。