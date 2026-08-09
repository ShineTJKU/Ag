# RM2-07 PROPOSED 范围分析 — OTA 治理全模型（待 G4 前置达成 + 卡片冻结细化）
> PROPOSED / NOT_CANONICAL —— 非受控基线，不据此编码。仅作待冻结草案。
> run-id: evidence/rm2/rm2-07/20260809-215630 @2026-08-09T21:56 (+08:00)
> 依据（受控文档）: docs/project-history/2026-08-09_RM2_D2_design_and_implementation_baseline.md
>   §49-56（OTA 全模型/表结构/三次 Gate/Attack Case）、§462（RM2-07A..G 拆解）、§463/§58-59（相邻 DK 对齐）、
>   §474-475（E2E-05/06 blast-radius）、§119-120（纪律/20 问）；
>   docs/project-history/RM2-00B_migration_plan.md（M7=#86 PROPOSED, Gate=G4）；
>   docs/project-history/RM2-ROADMAP.md（Gate=G4 依赖图）;
>   实施现状: migration registry 实测 max=**Version 85**，up64 已存在 create_ota_governance_tables（AegisTrust V2 旧 ota 治理表）。
> 角色: backend-dev（本文件为 companion，verification-report 为主裁定报告）

## 1. 定位
OTA 治理 = 车端软件更新在**部署前/过程中/首次不可逆步骤前**三个时点的法规可计算授权闭环
（ISE-R: Identity-State-Execution-RegulatoryEvidence 主线，面向 GB 44495/44496 更新一致性）。
RM2-O7 完整模型（D2 §49）:
`Supplier → Release Proposal → OEM Approval → Target Vehicle/ECU → Pre-State → Permit →
Gateway Accept Recheck → Key Grant → Download/Verify → First Irreversible Step Recheck →
Install → Result → Evidence → Anchor → Settlement → Capability/Eligibility Feedback`。
三业务反馈闭环（G3 已 PASS）之后，本卡把 OTA **前端治理链路**（发起到首次不可逆步骤的授权门）补齐。

## 2. 边界（写死）
RM2-07 只做 **OTA 治理/授权全模型**：
- 五张治理表（§50-54）+ 三次 Gate 语义（§55）+ OTA Attack Case 反例（§56）。
- 复用已 DONE 的 RM2-04 TypedAuthorization（operation 16 态 + AuthorizeTyped + AuthoritySnapshot）、
  RM2-06 Capability 读写闭环、RM2-04P 生产接线、RM2-03A Eligibility / RM2-05A Risk 生产端口作为输入/上下文。
- **三次 Gate 不能复用旧 AuthorizationDecision（D2 §55）**：Gate A（Permit issuance）、
  Gate B（Gateway Accept → RecheckOnAccept）、Gate C（First irreversible step → VerifyPreFirstIrreversibleStep）
  各须独立取得当次授权决定；失败即 DENY，不可 fallback 到上次 ALLOW。此为本卡实现时的硬约束。
不做的：离线 DK（RM2-08）、V2X 伪名（RM2-09）、Propagation（RM2-10）、Projection/UI/API v2（RM2-11）。

## 3. 数据模型（PROPOSED——D2 §50-54，卡片冻结时复核/对齐现有 up64 表）
- **ota_suppliers**（§50）: supplier_id PK / identity_id / status / eligibility_profile_id /
  organization_digest / created_at。Supplier 可在 Identity ACTIVE 但 OTA Eligibility REVOKED → DENY（D2 §17/§210）。
- **ota_release_approvals**（§51）: approval_id / release_id / oem_identity_id / approver_identity_id /
  decision / release_digest / policy_version / signed_at / signature；
  hard rule: **仅 APPROVED 可进 Permit**；decision 应包含 oem/approver 双签字与 release_digest 绑定。
- **ota_release_targets**（§52）: target_id / release_id / vehicle_id / ecu_id / hardware_profile /
  software_from / software_to / compatibility_digest / status（target 兼容性核查）。
- **ota_pre_state_snapshots**（§53）: snapshot_id / operation_id / vehicle_id / gateway_id / ecu_id /
  battery / motion / current_sw / security_state_digest / observed_at / expires_at（首次不可逆前置状态）。
- **ota_permits**（§54）: permit_id / operation_id / supplier_id / release_id / approval_id / vehicle_id /
  gateway_id / ecu_id / pre_state_snapshot_id / capability_epoch / eligibility_version /
  authority_snapshot_id / issued_at / expires_at / status / permit_digest。
  凭 ota_permits 才能执行 Gate B/C（accept + first irreversible）。
- **对齐策略（重要）**: up64 已建 create_ota_governance_tables（AegisTrust V2 旧表）。
  RM2-07 落库沿用 migration plan M6 的"对齐现有"模式（对齐/扩展而非整表重建），
  需在卡片冻结时产出旧表→RM2-07 目标结构的字段映射与数据兼容说明，避免双表漂移。

## 4. 三次 Gate 语义（D2 §55，本卡验收核心）
| Gate | 触发点 | 校验动作 | FAIL 结果 |
|---|---|---|---|
| A | Permit issuance | approval=APPROVED + supplier eligibility + capability ACTIVE + pre-state 有效 + 目标兼容 | 不发 permit |
| B | Gateway Accept | permit 有效 + 当次 AuthorizeTyped(OTA_GATEWAY_ACCEPT) 重查（非旧 decision） | DENY accept |
| C | First irreversible step | permit 仍有效 + 当次 AuthorizeTyped(OTA_FIRST_IRREVERSIBLE_STEP) 重查 + pre-state 未过期 | DENY 首步 |
每次 Gate 必须**当次**取决定，且 decision 进 authorization_decisions（RM2-04 存量表），
可被后续 rejection/fail→Settlement→Capability SUSPEND 闭环推翻（复用 RM2-06C-B 反馈路径语义）。

## 5. OTA Attack Case（D2 §56，负向矩阵）
- T0: permit 阶段 → 触发各项校验 → 拒绝非法 permit。
- T1: capability revoked → Gate B/C accept → DENY。
- T0/T1 accept 已过 / T2 阶段 capability 被 revoke / 抵达 Gate C → DENY（首次不可逆前拦截）。
- T3: first step 阶段 → capability 再 revoke → DENY/中断。

## 6. 迁移规划（PROPOSED，卡片冻结时复核）
- RM2-00B_migration_plan: M7=**#86**（ota_suppliers / ota_release_approvals / ota_release_targets /
  ota_pre_state_snapshots / ota_permits，RM2-07A..F）状态=PROPOSED，Gate=G4。
- 实测 registry: 1..79, 82..85（80/81 保留 RM2-02 治理未注册），当前最大 **85**，**86 空闲无撞号**（与 M7 对齐）。
- **60/61/62 预留不可占**；正式占用 #86 仍需治理批准 + real-DB 集成测试（aegisdrive_rm2_test@33308）
  + up86_integration_test.go（沿用现网模式，agent 前例 RM2-03A/05A/06C-B）。
- 若实现期 M 数量/顺序变化，须更新 RM2-00B_migration_plan 并经 G0 复审，不得静默改号。

## 7. G4 门禁内容（D2 / ROADMAP，需 RM2-07 + RM2-08 + RM2-09 联合成立）
- OTA 三次 Gate 全 PASS（Gate A/B/C 各独立取决定且不可复用旧 decision）。
- 反向矩阵: Supplier/OEM/Target/PreState/Permit 任一不满足 → DENY；反馈闭环可推翻（SUSPEND）。
- E2E-06 blast radius（D2 §475）: Gateway fork → OTA/DK/V2X 新 FREEZE；V2X malicious 只降 V2X trust，
  OTA Supplier/DK owner 不受影响 —— 关联 RM2-10 Propagation。

## 8. 验收草案（卡片冻结时的起点；需 team-lead/auditor 复核）
- 五表 real-DB 迁移（up86 对齐现有表）→ 种子构造各状态。
- 三 Gate 链路集成测试: 生产入口 → AuthorizeTyped → ota_permits → Gateway/Accept/FirstStep 各取当次决定；
  每 Gate 失败路径断言 DENY + decision 落库（authorization_decisions）。
- Attack case T0-T3 负向矩阵全 PASS。
- 回归: 既有 RM2-04 e2e_typed_authorization + RM2-06C-B OTA 生产反馈闭环 + eligibility/risk 端口全 PASS。
- 20 问相关（D2 §120）: "OTA 三次门禁""Evidence 证明 AuthoritySnapshot"—— 本卡为其中 OTA 门禁全覆盖。

## 9. BLOCKED 记录（本 run 未编码）
- 无任务卡、无迁移授权、G4 前置（KERI/03/05 等）未成立 —— fail-closed，不编码。
- 本文件为 PROPOSED 草案，是否回收由 team-lead 决定；一旦 G4 前置达成且任务卡冻结，本草案可作细则底稿。

— backend-dev | 2026-08-09
