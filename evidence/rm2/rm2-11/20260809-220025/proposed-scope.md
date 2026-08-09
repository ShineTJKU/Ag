# RM2-11 PROPOSED 范围分析 — Projection/API v2/UI（待 G4 前置 + RM2-10 达成 + 卡片冻结细化）
> PROPOSED / NOT_CANONICAL —— 非受控基线，不据此编码。仅作待冻结草案。
> run-id: evidence/rm2/rm2-11/20260809-220025 @2026-08-09T22:00 (+08:00)
> 依据（受控文档）: docs/project-history/2026-08-09_RM2_D2_design_and_implementation_baseline.md
>   §77-87（Projection 部署/governance read model/API v2/UI）、§96（RM2-11A..E 拆解）、
>   §482（G5 Platform）、§469-475（E2E 与 blast-radius）、§119-120（纪律/20 问）；
>   docs/project-history/RM2-00B_migration_plan.md（Projection 不占业务迁移号）；
>   docs/project-history/RM2-ROADMAP.md（Gate=G5 依赖图: ...→10→11→G6→FINAL）。
> 角色: integrator（集成验证官，本文件为 companion；verification-report 为主裁定报告）

## 1. 定位
Projection/UI = 面向法规可计算可信闭环（ISE-R: Identity-State-Execution-RegulatoryEvidence）
的**统一治理读全景**：把各权威域（CONTROL/IDENTITY/BINDINGS/ELIGIBILITY/CAPABILITY/TRUST/RISK/
SETTLEMENT/TRANSITION）的最终状态物化为一张可查询、可审计、可展示的派生读模型，并暴露 API v2 +
统一 Entity Panorama。它是 **query projection / 派生态，永远不是 Authority**（D2 §148）。
G3 三业务反馈闭环已 PASS，本卡把这些状态的"可读可审计面"补齐；并为 G5 Platform
（fresh clone / deployment / recovery）与 RM2-FINAL 的审计可追溯提供事实源。

## 2. 边界（写死）
RM2-11 只做 **Projection 正式部署 + governance read model + API v2 + UI + replay rebuild**：
- RM2-11A deployment: projection-worker 作为 docker compose 正式 service 部署（D2 §77）。
- RM2-11B governance read model: governance_subject_projection（READ MODEL ONLY，D2 §78）。
- RM2-11C replay rebuild: 历史事件流 → 物化读模型的确定性回放/重建（D2 §96）。
- RM2-11D API v2: 新增 /api/v2/*（不破坏 v1；D2 §79-85）。
- RM2-11E UI: 统一 Entity Panorama，真值颜色来自状态（D2 §86-87）。
不做的：KERI/ControlState/Checkpoint 本体（RM2-01/02）、Eligibility/Risk 本体（03/05）、
OTA/DK/V2X 域治理本体（07/08/09）、Propagation 引擎本体（10）——本卡只读这些域的结果状态。

## 3. 数据模型（PROPOSED——D2 §78，卡片冻结时复核）
governance_subject_projection（READ MODEL ONLY，不占业务迁移号；物化窗口复用 M1..M6 既有表）:
```
subject_id          /* 治理主体 */
control_status      /* ACTIVE/ROTATING/DISPUTED/FORKED/RECOVERY_REQUIRED/REVOKED/CLOSED (KERI) */
identity_status     /* 身份层状态（继承 identity 权威域） */
binding_epoch       /* 当前绑定版本（versioned Binding） */
eligibility_status  /* 参与授权状态（eligibility_profiles，RM2-03A 生产源） */
ota_capability_epoch | dk_capability_epoch | v2x_capability_epoch   /* CapabilityEpoch N..N+1（RM2-06） */
ota_trust | dk_trust | v2x_trust          /* 各自信任/信誉等级 */
latest_settlement_id                      /* 最近 settlement 引用 */
updated_block                             /* 最近触发 block */
updated_at
```
边界说明（实测）：当前代码库既存 `chain_projection_state`（up76）是 per-domain 事件 fold 读模型
（foundation/legitimacy/v2x/digitalkey），与本节 subject-centric 的 governance_subject_projection
**不同构**。卡片冻结时必须裁定二者关系（对齐/替换/并存），避免双读模型漂移。

## 4. API v2 草案（D2 §79-85，不破坏 v1，仅新增 /api/v2/*）
| 端点 | 语义 |
|---|---|
| POST /api/v2/control/events | 控制事件投递（Control API） |
| GET /api/v2/control/subjects/{id} | 主体控制状态 |
| GET /api/v2/control/aids/{aid} | AID→ 控制状态 |
| GET /api/v2/key-state-checkpoints/{id} | Checkpoint 详情 |
| GET /api/v2/subjects/{id}/key-state-checkpoint | 主体最新 checkpoint |
| GET /api/v2/subjects/{id}/eligibility|capabilities|trust|governance | Governance 读接口 |
| POST /api/v2/authorizations/evaluate | 授权评估（调试/运营；业务服务内部仍走 AuthorityRuntime） |
| GET /api/v2/operations/{operation_id} | 操作全景（operation/authorization/execution/evidence/anchor/settlement/transition） |
| GET /api/v2/operations/{operation_id}/audit-bundle | WHO/KEY/BINDING/CAPABILITY/ELIGIBILITY/TRUST/RISK/POLICY/WHY/EXECUTED/EVIDENCE/FINALITY/SETTLEMENT/TRANSITION |
实测：cloud-api-go router 目前仅 /api/v1/*，无上述端点 → 全部为新增，须不破坏 v1 兼容。

## 5. UI（D2 §86-87）
统一 Entity Panorama 面板：CONTROL/IDENTITY/BINDINGS/ELIGIBILITY/CAPABILITY/TRUST/RISK/
RECENT AUTH/SETTLEMENT/TRANSITION。
硬约束（§87）：真值颜色必须来自状态（FINALIZED/PENDING/DISPUTED/BLOCKED/NOT_IMPLEMENTED），
不得 UI 猜 tx_hash→green。当前 console-web 无对应视图。

## 6. 部署与回放（D2 §77 / §96 RM2-11C）
projection-worker 作为 compose 正式 service；事件源（producer 事件流/归档）→ 幂等 inbox →
域投影 → MySQL 读模型；支持确定性 replay rebuild（含 fresh clone 场景）。
实测：projection-worker 已在 main（apps/cloud-workers-go/cmd/projection-worker）且 tracked，
但 infra/docker/*.yml 无引用 → 正式部署未落地。

## 7. 迁移规划（PROPOSED；本卡不占业务迁移号）
- RM2-00B_migration_plan §二尾部: "Projection（governance_subject_projection, READ MODEL ONLY）
  不占业务迁移号：归 RM2-11A 的 projection-worker 读取模型，复用 M1..M6 既有表 +
  独立 projection 脚本/物化窗口，详见 D2 §77-78。"
- 因此不申请 M11 迁移号；但 READ MODEL 物化脚本与刷新触发需治理确认（fresh clone / replay）。
- 现有 up76 `chain_projection_state` 与本卡 §78 模型的关系须在卡片冻结时澄清。

## 8. 验收草案（卡片冻结时的起点；需 team-lead/auditor 复核）
- compose 正式 service 部署 projection-worker（可 fresh 拉起 + 干净 stop）。
- governance_subject_projection 物化成功且字段对 D2 §78 逐一合格（subject-centric；非事件 fold）。
- API v2 各端点对 v1 零破坏（回归 v1）且新增端点行为正确。
- UI Panorama 各面板真值颜色来自状态（§87 负例: 不猜 tx_hash→green）。
- replay rebuild: 同一事件源两次重建结果一致（确定性）。
- 回归: 既有三域反馈闭环 e2e（RM2-06C-B/D/E）+ RM2-04/03A/05A 全 PASS。
- 20 问相关（D2 §120）: "Projection 只是派生态?"——需证明 read model 非 authority、可被权威重新物化。

## 9. BLOCKED 记录（本 run 未编码）
- 无任务卡、G4 前置域/RM2-10 未达成、G5 Gate 未到、核心交付物未实现 —— fail-closed，不编码。
- 本文件为 PROPOSED 草案；G4+RM2-10 达成且任务卡冻结后可作细则底稿。

— integrator（集成验证官） | 2026-08-09
