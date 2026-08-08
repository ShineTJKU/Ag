# WP-FEEDBACK 最终报告（G6-FEEDBACK: Settlement 反向治理 / TransitionCoordinator）

> 任务: t_19fdca148d727 | 角色: chain-dev (实现) | 分支: main | HEAD: d9743da（本任务提交其前）
> 依据: V2.9.2 修订版 §98 TransitionCoordinator + §101.1 G6-FEEDBACK + 规范优先级 #13
> 父任务链: WP-PROJECTION(c0f6177) -> FIX-PROJECTION-01(a7aeda1/d9743da, FIND-1 CLOSED) -> WP-FEEDBACK(本任务)
> 完成标准状态语义: G6-FEEDBACK Case A 真实闭环 + SATISFIED 语义正确（Requirement 不提前满足）

## 1. 变更说明（治理依据）

### 改了什么（文件级，全部新增，未改既有权威对象）
- **endor/aegisdrive/evidencev29/coordinator.go（新增，核心）**：TransitionCoordinator（§98.1 编排器，**不是**新权威）。
  - TransitionExecutor 接口：编排边界。权威命令（Governance proposal / 新 DomainCapabilityEpoch /
    Binding / DomainUseKeyEpoch 状态形成）完全由生产主机（AuthorityRuntime）的绑定 executor 执行；协调器
    只在边界上校验 + 编排 + 复验，从不自行改状态（DEG-1 / §96.1，杜绝双轨复刻）。
  - CapabilityTransitionPlan/Result、BindingReplacementPlan/Result、UseKeyRotationPlan/Result：
    类型化执行计划与结果载体（§98.2）。
  - TransitionEvidence（新增）：反馈证据，绑定 requirement + 已形成的目标新状态 digest + 治理/链记账根，
    §101.1 硬边界 "SATISFIED 必须有 TransitionEvidence"。
  - NewStateView（域分离 digest）：目标新状态的可验证摘要，不可跨域重读。
  - NewTransitionCoordinator + FeedbackPolicy：构造 + §98.3 防反馈 DoS 策略。
  - Execute：完整闭环 Requirement -> executor 命令 -> 新状态 -> 复验 -> TransitionEvidence -> SATISFIED。
    任何失败/未形成/过期一律 fail-closed（状态停在 PROPOSED/APPROVED/EXPIRED，绝不伪造 SATISFIED）。
  - §98.3 TR-01 幂等去重（source_settlement+affected_object+type）、TR-06 过期不满足、TR-03 仅单调安全类型、
    TR-05 cooldown/rate-limit 策略字段（本任务实现 TR-01/TR-03/TR-06 的库级强制与 TR-05 配置面）。
- **endor/aegisdrive/evidencev29/coordinator_test.go（新增）**：G6-FEEDBACK 契约测试
  （见 §5 验证）。
- **internal/authorityruntime/feedback.go（新增）**：FeedbackPort + TransitionAdapter ——
  evidencev29.TransitionCoordinator 的**生产调用点**（G3-WIRING "每个 P0 规范包有生产调用点"），
  防止协调器成为死代码；RunSettlementFeedback 把已结算 settlement 映射为类型化 requirement 并驱动协调器。
  角色分离：adapter 不重实现权威语义（DEG-1），只做映射 + 委托。
- **internal/authorityruntime/feedback_test.go（新增）**：生产调用点测试（Case A 闭环 + fail-closed）。

### 治理依据
- 授权门禁：kanban 卡 t_19fdca148d727（team-lead 指派 chain-dev，supervisor 08-08 放行：FIND-1 CLOSED +
  team-lead may release WP-FEEDBACK），body 显式要求"实现 TransitionCoordinator"，硬边界"不新增权威对象 /
  不创建 hermes-verify-* / SATISFIED 必须有 TransitionEvidence"，完成标准证据七件套 + final-report。
- 无新增数据库迁移（协调器为库级编排，复用 evidencev29 既有 settlement/requirement 模型）；无公共接口/
  协议契约/依赖版本变更（本任务新增于同包内，向后兼容）。
- 未修改任何既有权威对象（Settlement / StateTransitionRequirement / AuthorityRuntime ports 均未改），
  符合 §98.1 "编排器不作为新权威"。

## 2. 信任边界与攻击面
- **编排器只做编排，不做权威**：协调器不持有任何权威对象状态，不改写 Settlement / Binding / Capability /
  UseKeyEpoch。权威命令与"新状态真实形成"仅由绑定的 TransitionExecutor 执行并回读 —— 协调器可验证但不能伪造。
- **SATISFIED 的不可伪造性**：Execute 仅在 executor 返回已形成状态（非空合法 digest + formed status，
  例如 ACTIVE/SUSPENDED/REPLACED/RETIRED，绝不允许 PROPOSED/空）且生成 TransitionEvidence 后，才把
  requirement 置为 SATISFIED。攻击面 = "executor 谎报形成"：这由 executor 的 AuthorityRuntime 侧独立复验
  （真实 re-read）保证，协调器侧以 is0x64+ormedState 双门兜底拒绝占位响应。
- **防反馈 DoS（§98.3）**：TR-01 幂等键（source_settlement+object+type 的确定性 digest）防止重复执行；
  TR-06 过期 requirement 直接 EXPIRED 而非 SATISFIED；TR-03 只有单调安全类型（冻结/收紧/撤销/要求轮换）
  进入自动化（SUSPEND/REDUCE/FREEZE/REBIND/ROTATE），扩权/恢复/人工审查类型一律 fail-closed 拒绝自动执行；
  TR-05 cooldown/manual-escalation 阈值作为策略字段预留，生产主机可配置。
- **重放/幂等**：evidence id 为 requirement+目标状态的确定性 digest，允许审计重算；重复 drive 由 TR-01 拒绝。

## 3. Case A 端到端闭环（§101.1 核心，stdout 见 stdout/03_unit_verbose.txt）
OTA Evidence 冲突（SETTLED_UNTRUSTED）-> RequireFromSettlement SUSPEND_CAPABILITY ->
TransitionCoordinator.Execute -> SuspendOrRestrictCapability（Governance proposal -> 新
DomainCapabilityEpoch ACTIVE/SUSPENDED、旧 SUPERSEDED、治理根记录）-> 复验 formed 状态 ->
TransitionEvidence（TargetNewStateView digest + ExecuteResult=SUSPENDED + GovernanceRoot）-> requirement SATISFIED。

## 4. 诚实的限制（NOT 注水）
- 权威命令的"真实形成"由生产 AuthorityRuntime 的 TransitionExecutor 提供并独立复验（本环境 AuthorityRuntime
  未接线 DB 权威层）；协调器侧以假 executor 验证闭环与 fail-closed 语义。真实 Besu/治理投影终局路径保持
  BLOCKED（环境限制），与 WP-PROJECTION/FIX-PROJECTION 一贯诚实口径一致。
- TR-04（扩权/恢复须重满足完整控制与治理条件）与 TR-05 强制冷却为策略表面（FeedbackPolicy 字段），
  TR-01/TR-03/TR-06 为库级强制。
- 本任务为库级编排器；三业务 apps 级 DB 持久化（Case A 落库新 epoch）属后续 P0-4/P1-1 生产接线范围，
  不在本卡范围。