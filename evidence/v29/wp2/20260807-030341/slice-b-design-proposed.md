# Slice B 设计草案（PROPOSED / NOT_CANONICAL）— Gate 解锁后作为实现输入

> 状态：**PROPOSED**。非已批准范围；本卡被 G1 Gate 判 BLOCKED（见 final-report.md）。本草案为 Gate 解锁后立即开工的实现蓝图。
> 依据：权威主文档（264KB/9991 行）§62 Slice B + §9.4/9.5/9.7/9.8/9.10/9.15 + §69.2 + §63.1。字段名/枚举/语义均为规范原文。
> 角色口径：区块链=跨主体信任锚，非认证替代；链上只做可验证状态与证据锚定，判断在端。

## 1. 架构定位（链上锚定面，非认证替代）

- 状态确定性与证据锚定：Trust 状态由 FINALIZED 事件确定性派生（§69.2）；链上锚定状态哈希与事件序列；认证/判定在端。
- 敏感资格材料不上公开链（§63.1 #20）：链上只存 root/commitment，不存裸材料。

## 2. 对象数据模型（规范原文 → 提议 Go/Solidity 结构，PROPOSED 映射）

| §62 对象 | §9 规范模型 | 提议载体（PROPOSED） |
|---|---|---|
| Organization/Principal/DeviceBinding/Vehicle/Gateway | 场景身份（§9.3-9.4 trust_subject） | packages/legitimacy/subject.go |
| LegitimacyProfile | §9.4（status: UNVERIFIED\|ELIGIBLE\|CONDITIONAL\|SUSPENDED\|REVOKED\|EXPIRED\|DISPUTED\|CLOSED） | packages/legitimacy/profile.go |
| UnifiedTrustProfile（UNASSESSED 初始） | §9.5（8 维 integrity；confidence/trust_tier；非单一总分） | packages/legitimacy/unified.go |
| Settlement Event（正常） | §9.7 event_type=SETTLEMENT_RESULT（FINALIZED） | packages/legitimacy/event.go |
| CRITICAL Binding Conflict Event | §9.7 event_type=BINDING_INCIDENT，severity=CRITICAL（负面立即收紧） | packages/legitimacy/event.go |
| TrustDecisionSnapshot | §9.8（ALLOW\|ALLOW_WITH_LIMITS\|REQUIRE_STEP_UP\|REQUIRE_MULTI_DOMAIN_APPROVAL\|DENY\|FREEZE） | packages/legitimacy/snapshot.go |
| RestrictionSet | §9.10（bitmap/额度/回滚%/生效要求） | packages/legitimacy/restriction.go |
| RecoveryCase | §9.15（status: ...PROBATION→RESTORED 终局） | packages/legitimacy/recovery.go |
| Probation→RESTORED | §9.15（补救证据+缓刑，禁直接回正常） | packages/legitimacy/recovery.go |

## 3. 确定性 Trust 更新（§69.2，规范）

Profile(n+1)=Evaluate(previous_profile_version, FinalizedTrustEvents sorted by
effective_block, transaction_index, log_index, trust_event_id, active TrustPolicy, active TrustEvaluationSpecification)。
固定：输入排序/整数尺度/舍入/饱和上下界/时间窗口/事件去重/传播边界/Tier 转换条件/版本号。

- **准入**：仅 FINALIZED 事件可形成新 Profile 版本（§9.7 #7/#8）。
- **负面立即收紧**：CRITICAL/负面事件（PROVISIONAL 亦触发临时收紧）不需要等 FINALIZED。
- **高信誉不能覆盖 REVOKED**：REVOKED/SUSPENDED 为吸收态，任何高分不能翻转（§63.1 #2）。
- **恢复终局 RESTORED**：RecoveryCase 需 remediation_evidence_root（安全证明）+ probation_restriction_root（受限缓刑）→ PROBATION → RESTORED；禁止管理员直接恢复正常（§9.15）。
- **反转**：追加 REVERSED 事件，不删除历史；Profile 版本 append-only（§63.1 #9/#28）。

## 4. 迁移 up69（治理依赖：预批准 A1，登记缺失 = GAP-4 阻断）

- 版本号 69 未占用（当前最高 68）。**前置：team-lead 补建 evidence/v29/governance-preapprovals.md 登记 A1(up69) 并放行 WP2。**
- 提议表（PROPOSED，待审计）：legitimacy_profiles / legitimacy_events / trust_decision_snapshots /
  restriction_sets / recovery_cases —— 含 chain_tx_hash 投影语义（复用 WP1 up68 模式）；证据落地用正式迁移+真实 MySQL DDL。

## 5. 测试计划（Gate 解锁后执行）

- 单元（状态机守卫）：FINALIZED-only 更新；负面立即收紧；PROVISIONAL 仅临时；REVOKED 不可被高信誉覆盖；
  Recovery 终局 RESTORED；反转追加不删历史；相同输入同 snapshot_hash（§69.2 确定性 + §63.1 #12）。
- 集成：up69 真实 MySQL DDL 幂等 + 投影列（复用隔离容器）。
- docker 实跑自测；stdout 落盘 evidence 七件套。

## 6. 反模式红线（SOP §8 / workbreakdown plan §4，规范）

- 区块链不进数字钥匙/V2X/实时控制关键路径；AnchorReceipt 禁止只靠 tx_hash；Evidence/Settlement 角色分离；
  VehicleKeyGovernanceRound/CapabilityKeyEpoch 不作新实现对象；禁止 Mock 冒充；禁止浮点直接决定信誉终态。

## 7. 声明

本草案为 PROPOSED 设计输入，非对 §62 Slice B 验收点的最终裁定；以权威主文档 §62/§9/§69.2/§63.1 原文为准。
**本草案不触发任何代码变更。**
