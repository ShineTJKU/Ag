# AegisTrust V2.9.1 WP2 公共信誉合法性最小闭环 — 开工声明与 Gate 处置（FAIL-CLOSED）

> 日期：2026-08-07 03:10 | 任务：t_0bf63c12（WP2，run #8，本会话）| 角色：chain-dev（联盟链开发工程师）
> 分支：main | HEAD：c6b01d7 | 工作树：dir @ C:\Users\29170\Desktop\AegisDrive
> 模式：只读核对 + 规范原文抽取 + 设计草案（PROPOSED）。**未修改任何合约/迁移/链配置代码；未启动容器；未 git 写操作。**

## 0. 开工前必须做的核对（本报告即核对产出，含一次如实订正）

按团队守则规则 #6（开工先读）与 #1（范围来源唯一），本文档记录开工前的受控文档起点与 Gate 状态裁决。
**订正声明**：初版本文档曾记"§62 Slice B 主文档不在受控目录"。加载 SOP aegistrust-v29-remodel 后确认
**权威主文档存在于桌面绝对路径**（264,599 字节，9,991 行）：`C:\Users\29170\Desktop\AegisTrust 连续控制、多域权能、
可信操作结算与区块链审计三业务闭环开发基线.md`（不在 git worktree 内，故仓库内检索 0 命中）。现据此文档
§62 Slice B / §9 / §69.2 / §63.1 抽取规范原文（见下 §2）。该订正不改变 Gate 处置结论（G1 NOT_VERIFIED 依旧成立）。

## 1. 范围与治理确认（授权门禁）

- **任务卡含开发授权字样**（body："实现 Slice B... 合约/迁移按预批准 A1（up69 优先）；docker 实跑自测"）。
- **但直接父 Gate 未放行下游**：
  - 父卡 t_94aee28a（G1 身份底座 Gate）状态 done，**审计结论 = NOT_VERIFIED**（auditor 评论 + evidence/v29/gate-approval.md G1 节）。
  - G1 明确结论：**"两 MAJOR 未决 → 本 Gate 不解锁下游（WP2）"**。
  - 两 MAJOR = GAP-4（治理预批准登记文件缺失）+ GAP-3（Slice A 点5 运行时 chain→MySQL consumer 未交付，延后 WP5）。
- **GAP-4 直接命中本卡依赖**：本卡 body 引用的"预批准 A1"登记文件 `evidence/v29/governance-preapprovals.md`
  经全仓检索 **0 命中（确认缺失）**。SOP §5 迁移治理：新号需治理；workbreakdown plan 预批准表记录了 A1（up68+ 由
  team-lead 分配登记）意图，但**登记文件未落盘** → 治理可审计性降级（audit GAP-4 原文）。

## 2. 规范原文抽取（权威主文档，9,991 行）

### §62 Slice B：公共信誉与合法性最小闭环（行 6468-6484）
对象清单（规范）：一个 Organization、Principal、DeviceBinding、Vehicle、Gateway；一个 LegitimacyProfile；
一个 UNASSESSED UnifiedTrustProfile；一个正常 Settlement Event；一个 CRITICAL Binding Conflict Event；
一个 TrustDecisionSnapshot；一个 RestrictionSet；一个 RecoveryCase；一次 Probation 与 RESTORED 终局。
必须证明：**高信誉不能覆盖 REVOKED、Profile 只由 FINALIZED 事件更新、负面事件立即收紧、恢复需要补救证据和缓刑。**

### §9 数据模型（字段为规范原文）
- §9.4 LegitimacyProfile：legitimacy_profile_id/trust_subject_id/eligibility_type_bitmap/组织与权属/角色/许可/合同/司法管辖区 root/
  condition_root/restriction_root/valid_from/valid_until/effective_block/status
  (UNVERIFIED|ELIGIBLE|CONDITIONAL|SUSPENDED|REVOKED|EXPIRED|DISPUTED|CLOSED)/authority_approval_root/evidence_root/policy_version。
- §9.5 UnifiedTrustProfile：非单一总分；8 维 integrity uint32；4 域 root；正/负 finalized 计数；dispute/incident 计数；
  confidence(UNASSESSED|LOW|MEDIUM|HIGH)；trust_tier(UNASSESSED|NORMAL|OBSERVED|RESTRICTED|HIGH_RISK|FROZEN)；
  active_restriction_root/recovery_case_id/effective_block/policy_version/profile_commitment。**必要维度低于门槛不能被高分平均抵消。**
- §9.7 TrustEvent：event_type(SETTLEMENT_RESULT|IDENTITY_CONFLICT|BINDING_INCIDENT|KEY_INCIDENT|REVOCATION_VIOLATION|
  EVIDENCE_FAILURE|RECOVERY_RESULT|DISPUTE_RESULT|GOVERNANCE_ACTION|REGULATORY_ASSERTION)；severity/confidence/
  impact_dimension_bitmap/evidence_root/occurred_at/effective_block/status(PROVISIONAL|VALIDATED|FINALIZED|REJECTED|REVERSED)。
  **PROVISIONAL 只能临时收紧；只有 FINALIZED 可形成新 Profile 版本；反转追加 REVERSED 事件，不删历史。**
- §9.8 TrustDecisionSnapshot：operation/actor/target root；legitimacy/trust/domain root；policy/risk id；contextual_risk_level；
  effective_trust_tier；restriction/step_up root；decision(ALLOW|ALLOW_WITH_LIMITS|REQUIRE_STEP_UP|REQUIRE_MULTI_DOMAIN_APPROVAL|
  DENY|FREEZE)；finalized_block/snapshot_hash。高风险业务须冻结快照以复现决策。
- §9.10 TrustRestrictionSet：deny_capability_bitmap/allowed_operation_bitmap/最大有效期/离线额度/消息率/回滚%/online/proximity/
  多域/人工/增强证据要求/valid_until/reason_root/policy_version。
- §9.15 TrustRecoveryCase：required_remediation_root/remediation_evidence_root/probation_restriction_root/opened_at/
  probation_until/status(OPEN|REMEDIATION_PENDING|EVIDENCE_REVIEW|PROBATION|RESTORED|REJECTED|CLOSED)/reviewer_domain_root/
  decision_root。**"管理员直接点击恢复正常 → 禁止"**；须密钥轮换+替换Binding+安全证明+受限Probation+逐步恢复。

### §69.2 确定性更新（行 7163-7193）
Profile(n+1)=Evaluate(previous_profile_version, FinalizedTrustEvents sorted by effective_block,transaction_index,log_index,
trust_event_id, active TrustPolicy, active TrustEvaluationSpecification)。必须固定：输入排序/整数尺度/舍入/饱和上下界/
时间窗口/事件去重/传播边界/Tier 转换条件/版本号。**禁止浮点算法直接决定链上信誉终态。**

### §63.1 首轮统一验收矩阵（行 6571-6604）→ 本 WP 相关验收点
#1 身份/Binding/Capability/Legitimacy/Trust/Risk/Authorization 分离；#2 REVOKED/SUSPENDED 不能被高信誉覆盖；
#3 UNASSESSED 不能获高风险权限；#4 LegitimacyProfile 引用资格/条件/批准根；#5 UnifiedTrustProfile 非单一总分；
#7 Profile 变化引用 FINALIZED TrustEvent；#8 PROVISIONAL 仅临时收紧；#9 反转追加不删历史；#10 高风险业务引用 Snapshot；
#11 Snapshot 绑定 Profile/策略/风险/限制；#12 同输入同策略确定性决策；#13 必要维度不被平均抵消；#17 单一管理员不能改分/Tier；
#18 Recovery 含补救证据+Probation；#19 申诉不删原始事件；#20 敏感资格材料不上公开链；#22 RestrictionSet 真实改变授权；
#23 TrustPolicy 版本化；#28 Profile 版本 append-only；#30 治理负向测试 fail-closed。

## 3. 技术基线确认（供实现）

- 迁移注册链（apps/cloud-api-go/internal/infrastructure/migrations/migrations.go）当前最高 = **Version 68**（up68）；
  全量 = 1..59 ∪ 64..68。**up69 不存在**（0 命中）。SOP/ISE-R 迁移治理：新号 up69 需治理批准（登记缺 = GAP-4）。
- WP1 身份底座代码存在（HEAD c6b01d7）：packages/identityfoundation/。
- 本卡 Slice B 承接点为新 packages/legitimacy（参考 WP1 模式）或补齐 package trust；字段模型以 §9.4/9.5/9.7/9.8/9.10/9.15 为准。
- 反模式红线：区块链不进数字钥匙/V2X/实时控制关键路径；AnchorReceipt 禁止只靠 tx_hash；Evidence/Settlement 角色分离。

## 4. 处置：BLOCKED（FAIL-CLOSED）

**不在未放行的 Gate 下写代码。** 理由（二元，不注水）：
1. 父 Gate G1 结论 = NOT_VERIFIED 且明示"不解锁下游"，supervisor 亦警示"G1 放行 WP2 前须完成 GAP-3/GAP-4 决议"。
2. 本卡依赖的治理预批准登记文件（GAP-4）缺失；up69 迁移无治理登记依据。
3. 依质量门禁方案 B（BLOCKER/MAJOR → block 卡、下游不解锁）与链上"升级必走治理"铁律：无治理依据不编码。

**解锁前置条件（满足后本实现可立即开工，设计草案已备）：**
- [ ] GAP-4：team-lead 补建 `evidence/v29/governance-preapprovals.md`，登记 A1（up69 迁移分配）/ A3（KERI §5.8），
      并显式放行 WP2（G1 复审转 PASS 或 integrator/team-lead 决议）。
- [ ] 放行后：按 §62 Slice B + §9 数据模型 + §69.2 确定性规则 + §63.1 验收点实现，含 up69 DDL + 单元/集成测试 +
      docker 实跑自测（真实 MySQL/链），stdout 落盘证据。

## 5. 交付物（含订正）

- 本报告（开工声明 + Gate 处置 + 规范抽取）→ evidence/v29/wp2/20260807-030341/final-report.md
- Slice B 设计草案（PROPOSED/NOT_CANONICAL，按规范原文更新）→ 同目录 slice-b-design-proposed.md
- stdout/probes.txt

## 6. 审计不变性声明

- 本会话仅：受控文档/证据只读核对 + 规范原文抽取 + 报告与设计草案落盘（evidence 交付物）。
- 未修改任何代码/迁移/链配置/容器；未 git add/commit/push/reset/checkout；未创建 hermes-verify-* 临时脚本。
- 现场命令：git（status/rev-parse/log/cat-file/ls-files）只读、Select-String 检索、Get-Content 读取、skill 加载。
