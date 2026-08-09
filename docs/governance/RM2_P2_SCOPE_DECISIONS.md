# RM2 P2 SCOPE DECISIONS（A–P 全部拍板）

> 状态: **RATIFIED** | 2026-08-09 | 决策者: 甲方技术负责人（用户）| 记录: Hermes Agent team-lead
> 关联: RM2-D2、RM2-ADR-001、RM2_06C_DEPENDENCY_REMEDIATION、RM2_ROADMAP
> 性质: P2 范围/技术路线全部决策；**KERI 与 KeyStateCheckpoint 从"可选 P2"升级为 CORE DESIGN WORK**

## 决策表（正式拍板，worker 不得自由解释）

| 决策 | 拍板结果 |
|---|---|
| A KERI 环境 | 独立容器/venv + 版本锁定，不依赖宿主 Python 3.14 |
| B KERI 事件源 | 先真实 keripy 本地生成 KEL；随后接 Gateway/controller 作为生产事件源 |
| C KERI 范围 | 必须做真实 Inception / Rotation / Fork / Recovery；Witness 先做本地可验证 profile，不做公网 witness 网络 |
| D Checkpoint 上链 | 上链，必须做 `KeyStateCheckpointRegistry` + 真实 QBFT |
| E 顺序 | RM2-01 → RM2-02，严格先 KERI 后 Checkpoint |
| F Supplier/OEM | 做真实角色/资格模型，不允许 admin 冒充 Supplier/OEM |
| G ECU | 先支持多 ECU 数据模型和 Target Binding，实际执行可使用 Simulated ECU Provider |
| H Offline DK | 做 |
| I Offline DK 车端 | 最终 verifier 必须在 Gateway/C++ 侧；Go 可有 reference simulator，但不能拿 Go 模拟宣称车端完成 |
| J V2X pseudonym | 做新 profile；保留 `LEGACY_PROFILE` 兼容旧 sender_id==vehicle_id |
| K V2X 范围 | 做到完整 pseudonym + AllocationEpoch + counter/quota 生命周期；不做真实 PC5 PHY/MAC |
| L 跨域传播 | 采用 RM2-D2 默认矩阵，且显式 bounded |
| M UI | 做，但只做治理全景和证据可解释性，不做大规模美化重构 |
| N API v2 | 必须，做 governance/control/authorization/operation/audit 核心子集 |
| O G6 | 对所有"已实现并宣称 CURRENT"的能力全测；未实现的 TARGET 不伪造测试 |
| P 最终报告 | 继续双轨：甲方交付验收 + AegisTrust 架构符合性终审 |

## KERI 最低完成范围（RM2-01 固定）

```text
INCEPTION → ACTIVE
ROTATION → seq N → N+1 → old key DENY → new key ALLOW
FORK → same sequence / conflicting event → FORKED → business FREEZE
RECOVERY → verified recovery → new ACTIVE state
```
禁止只做 `POST /verify → valid=true` 的 verifier demo。

KERI 真实生产链最终形态：
```text
Gateway/controller → KERI event → keripy verifier → VerifiedControlState
→ Go ControlStatePort → AuthorizeTyped
```
Witness 本轮不建公网基础设施，但测试 profile 必须能验证 witness/receipt 语义，不得完全忽略。

## Checkpoint 必须上真实 QBFT（RM2-02）

```text
KEL → verify → VerifiedControlState → KeyStateCheckpoint → QBFT Finalized
```
业务授权仍需同时满足：`KERI current state valid AND governance checkpoint/state acceptable`。
**链上 Checkpoint 不替代 KEL。**

## OTA Supplier/OEM 真实治理（RM2-07）

```text
SupplierIdentity / SupplierEligibility
OEMIdentity / OEMApproverBinding
Supplier → Release Proposal
OEM → Approval
Approval + Release → OTAPermit
```
禁止 admin 冒充。不必复杂企业组织系统，但主体必须是真实独立治理对象。

## ECU（RM2-07）

多 ECU 数据模型：Vehicle └─ Gateway ├─ ECU-A ├─ ECU-B └─ ECU-C；Release 绑定
vehicle_id/ecu_id/hardware_profile/from_version/to_version/compatibility_digest。
执行阶段 ExecutionProvider = SIMULATED_ECU_PROVIDER；Evidence 必须诚实记录
`EXECUTION_SOURCE = SIMULATED_ECU_PROVIDER`，不得称真实量产 ECU attestation。

## Offline DK（RM2-08）

最终架构：
```text
Cloud/Go → issue bounded lease
Gateway/C++ → offline verify → consume slot → execute → receipt
Device → signed request → receipt
Reconnect → Go reconciliation → Evidence → Settlement
```
Go 可先实现 ReferenceOfflineGateway 用于协议验证/E2E；最终验收 C++ Gateway offline verifier 必须存在，
否则只能 `OFFLINE_DK_REFERENCE_MODEL = PASS / OFFLINE_DK_GATEWAY_PRODUCTION = NOT_IMPLEMENTED`，不得整体 PASS。

## V2X（RM2-09）

不做 PHY/MAC/PC5 channel/C-V2X modem。做身份与治理层：
VehicleIdentity → PseudonymAllocation（pseudonym_id/allocation_epoch/validity/counter range/quota/
capability epoch/trust epoch）；消息含 pseudonym/epoch/counter/timestamp/payload digest/signature；
支持 expired epoch DENY / counter replay DENY / quota exhausted DENY / allocation revoked DENY。

## 跨域传播（RM2-10，采用默认矩阵，显式 bounded）

```text
Gateway Control Fork → OTA new authorization FREEZE / DK new lease FREEZE / V2X new allocation FREEZE
V2X malicious → V2X trust ↓（OTA Supplier unaffected / DK Owner unaffected）
Device compromise → DK affected（OTA Supplier unaffected / V2X VehicleIdentity unaffected）
```
= 有界风险传播，不是万能信誉分。

## RM2-11 scope（拆窄）

必做：Projection Worker 正式部署 → QBFT finalized event → MySQL read model → API v2 → Entity Panorama。
API v2 核心子集：
```text
GET /api/v2/control/subjects/{id}
GET /api/v2/subjects/{id}/governance
GET /api/v2/subjects/{id}/capabilities
GET /api/v2/subjects/{id}/eligibility
GET /api/v2/authorizations/{id}
GET /api/v2/operations/{operation_id}
GET /api/v2/operations/{operation_id}/audit-bundle
```
+ 必要 control-event ingress。不复制整个 /api/v1/*。
UI 只做一个强页面：ENTITY PANORAMA（Control/Identity/Binding/Eligibility/Capability/Trust/Risk →
Recent Authorization → Execution → Evidence → Anchor → Settlement → Transition）。

## 看板分类（最终）

```text
CORE:  RM2-01, RM2-02, RM2-03A, RM2-05A, RM2-04P, RM2-06C-B, RM2-06D, RM2-06E, RM2-G3
DOMAIN: RM2-07, RM2-08, RM2-09, RM2-10
PRODUCT: RM2-11
FINAL:  RM2-FINAL
```

## 调度纪律

- **不恢复 8 张卡一起派发**
- 下一步只细化并解锁：RM2-01 → RM2-02（严格顺序）
- G3 所需（03A/05A/04P/06C-B）维持现状（已完成）
- 07–11 保持 blocked；等 G3 真 PASS 后逐张开放
- 避免多 worker 同时抢 shared worktree / 占迁移号 / 写一半互相打坏

— 甲方技术负责人（用户）拍板 | Hermes Agent 记录 | 2026-08-09
