# AegisDrive → AegisTrust V2.9.1 差距矩阵（WP0 AS-IS 审计）

> 依据：AegisTrust V2.9.1 闭环开发基线 §67.2 状态矩阵（权威目标文档 6936 行起）
> 审计对象：C:\Users\29170\Desktop\AegisDrive（branch=main，HEAD=b780f26d6）
> 角色：auditor（只读，不修改任何代码）
> 状态语义（§3）：IMPLEMENTED | PARTIAL | NOT_IMPLEMENTED | NOT_VERIFIED
> 方法：fail-closed —— 检索不到即 NOT_IMPLEMENTED；结论以真实仓库文件 + git 提交为证据。

说明：
- §67.2 共 18 项能力行，逐行核实。
- 提交链含 WP2-lifecycle(b350655)/WP3-trust(69e6036)/WP4-mtls(8def55b)/WP5-digitalkey(b7c4ef1)/WP6-ota(8b84c59)/WP7-v2x(e86167c)/WP8-contractmigration(23b8a91,f4c1075,f7e1267)/WP9-evidence(496b073)/WP10-resilience(d732fd7)。这些即"昨晚 V2.4"实现提交，为当前可复用基线(CURRENT)。
- V2.9.1 新增规范对象（§2）按 fail-closed 全仓检索。

---

## 能力行 1：统一身份、Binding、Capability 基本模型   |  §67.2 = CURRENT-LIMITED+TARGET-SPECIFIED | 实现 = 部分存在

| 项 | 代码证据（文件:行 / 提交） | 结论 |
|---|---|---|
| 实体身份模型 | packages/identity/aegisdrive_identity/entity_model.py（EntityModel: entity_id/type/permissions/revoked/trust_score） | 存在（基础） |
| Binding 模型 | packages/lifecycle/binding.go:10（Binding: BindingID/DeviceID/VehicleID/Status/ReplacedByID）CreateBinding/ReplaceBinding；packages/workloadbinding/binding.go（ServiceBinding/WorkloadInstance） | 存在 |
| Capability 模型 | packages/workloadbinding/capability.go（CapabilityType/GrantCapability/CheckCapabilityIsolation）+ binding.go:219 | 存在 |
| 合约侧身份 | contracts/contracts/EntityIdentityRegistry.sol、IdentityLifecycleRegistry.sol | 存在 |

结论：PARTIAL。基础身份/Binding/Capability 已实现。缺失：V2.9.1 统一 GovernanceProjection/DomainCapability/KeriKeyStateRef 模型（0 命中，见行6/7/8）。
建议归属：WP1（Identity-State 重构）。

---

## 能力行 2：旧 OTA AES-GCM / KeyGrant 链路   |  §67.2 = CURRENT | 实现 = 已有后续记录

| 项 | 代码证据 | 结论 |
|---|---|---|
| AES-256-GCM 内容加密 | packages/otaupgrade/model.go（SoftwareRelease.ContentAlgorithm="AES_256_GCM"；ReleaseCryptoCommitment 只持哈希承诺 RC-01/RC-03） | 存在 |
| KeyGrant | packages/ota/aegisdrive_ota/key_grant.py、encryption.py | 存在 |
| 包裹/解包 | packages/ota/aegisdrive_ota/（manifest/chunking/chunk_verifier） | 存在 |
| 多 ECU 事务 | packages/otaupgrade/（dependencygraph/atomicgroup/rollout/permit/healthgate） | 存在 |
| 合约锚定 | contracts/contracts/OtaAccessGrantRegistry.sol、FirmwareReleaseRegistry.sol | 存在 |

结论：IMPLEMENTED（链路代码存在且覆盖语义）。验证状态"需回归"，归属后续 WP 验收。
建议归属：WP6（OTA 闭环）可复用基线。

---

## 能力行 3：数字钥匙新 Grant / Lease / UseSlot 闭环   |  §67.2 = TARGET-SPECIFIED | 实现 = NOT-IMPLEMENTED/UNKNOWN

| 项 | 代码证据 | 结论 |
|---|---|---|
| Grant/Lease 分离 | packages/digitalkey/types.go（Grant=所有权派生；Lease=引用 TrustDecisionSnapshot；RESTRICTED/DENY/FREEZE 禁离线 START） | 存在 |
| UseSlot 双端消费 | packages/digitalkey/useslot.go + types.go SlotStatus（OPEN/CLAIMED/STARTED/PENDING/SETTLED/ABORTED/EXPIRED） | 存在 |
| 双回执结算 | packages/digitalkey/evidence.go；合约 DigitalKeyGovernanceRegistry.sol:85 anchorReceipt（START/END_RECEIPT 双锚定） | 存在 |
| 链上锚定（信任锚） | DigitalKeyGovernanceRegistry.sol、DigitalKeyAccessEvidenceRegistry.sol | 存在 |
| OfflineAccessLease | packages/canonical/schema.go:24（仅 schema 名称引用） | 部分 |

结论：PARTIAL。WP5 引擎（Grant/Lease/UseSlot/双回执闭环）已实现。V2.9.1 新规范面 OfflineAccessLease/独立证据集结算仍 NOT_IMPLEMENTED。
建议归属：WP5 复用 + WP7（Settlement 重构）补 OfflineAccessLease + IndependentEvidenceSet。

---

## 能力行 4：V2X 伪名和事件结算   |  §67.2 = TARGET-SPECIFIED | 实现 = NOT-IMPLEMENTED

| 项 | 代码证据 | 结论 |
|---|---|---|
| 伪名栈 | packages/v2xlight/pseudonym.go（AllocationStatus/EpochStatus/CommunicationGrant） | 存在 |
| 事件结算 | packages/v2xlight/event.go（EventClaim/ObservationReceipt/Settlement；去重/Sybil/fork；support_count 自报无效） | 存在 |
| 实时环/重放 | packages/v2xlight/realtime.go / replay.go | 存在 |
| 信誉 | packages/v2x/aegisdrive_v2x/reputation.py + candidate_pool.py + trust_policy.py | 存在 |

结论：PARTIAL。伪名/事件/结算已实现（WP7）。缺失：真实 V2X 标准互操作（BLOCKED）与 IndependentEvidenceSet 抗共谋结算。
建议归属：WP7 复用引擎 + 补标准适配层 + 结算上链。

---

## 能力行 5：公共 Trust Governance   |  §67.2 = TARGET-SPECIFIED | 实现 = CURRENT-LIMITED

| 项 | 代码证据 | 结论 |
|---|---|---|
| 确定性 TrustDecisionSnapshot | packages/trust/decision.go（确定性计算 + profile_root + snapshot_hash 供审计者重验） | 存在 |
| fail-closed 决策 | packages/trust/decision.go（UNASSESSED/LOW 默认不 ALLOW） | 存在 |
| 规范/评估 | packages/trust/spec.go + profile.go + recompute.go + recovery.go + event.go | 存在 |
| 治理锚定 | contracts/contracts/TrustGovernanceRegistry.sol | 存在 |
| GovernanceProjection（V2.9.1） | 全仓 0 命中 | 缺失 |

结论：PARTIAL。公共 Trust 确定性决策引擎已实现（CURRENT-LIMITED）。缺失：GovernanceProjection 统一治理投影 + 门限治理。
建议归属：WP3 复用 packages/trust。

---

## 能力行 6：KERI Validator 与 KeriKeyStateRef   |  §67.2 = TARGET-SPECIFIED | 实现 = NOT-IMPLEMENTED/UNKNOWN

代码证据（fail-closed 检索）：全仓 packages,contracts,apps,src 对符号 KERI、KeriState、KeriKeyStateRef 均 0 命中（含 \b 边界正则）。

结论：NOT_IMPLEMENTED。无任何 KERI Validator 或 KeriKeyStateRef 实现。V2.9.1 公共底座"控制状态(KEL/KeriKeyStateRef)"缺失核心。
建议归属：WP1（Identity-State 重构）新建（最高优先级）。

---

## 能力行 7：RootControlEpoch、DomainGovernanceEpoch、AuthorityDerivationRef 与 EffectiveAuthoritySnapshot   |  §67.2 = TARGET-SPECIFIED | 实现 = NOT-IMPLEMENTED

代码证据（fail-closed 检索）：RootControlEpoch、DomainGovernanceEpoch、EffectiveAuthoritySnapshot、AuthorityDerivationRef、DomainCapabilityEpoch、DomainUseKeyEpoch 全仓 0 命中。

结论：NOT_IMPLEMENTED。§6 密钥/权能治理核心与 §6.5 权能对象全部缺失——"多域权能"主线空白。
建议归属：WP1/WP5 新建（最高优先级）。

---

## 能力行 8：KeyTransitionRequirement 与作用域传播   |  §67.2 = TARGET-SPECIFIED | 实现 = NOT-IMPLEMENTED

代码证据（fail-closed 检索）：KeyTransitionRequirement 全仓 0 命中；KeyTransition 亦无命中。

结论：NOT_IMPLEMENTED。密钥转移需求与作用域传播约束缺失。
建议归属：WP5（密钥治理）实现。

---

## 能力行 9：C-VAKG 对比实验   |  §67.2 = TARGET-SPECIFIED | 实现 = NOT-RUN

代码证据（fail-closed 检索）：VAKG、C-VAKG 全仓 0 命中。

结论：NOT_IMPLEMENTED（NOT-RUN）。无任何对照实验代码/脚本。依赖能力行 7 权能对象落地。
建议归属：WP5/WP9。

---

## 能力行 10：确定性 Trust 算法   |  §67.2 = TARGET-SPECIFIED | 实现 = NOT-IMPLEMENTED

| 项 | 代码证据 | 结论 |
|---|---|---|
| 确定性决策 | packages/trust/decision.go（snapshot_hash 确定性） | 存在 |
| 确定性规范 | packages/trust/spec.go（canonical severity） | 存在 |
| Canonical Encoding 基座 | packages/canonical/（cbor/envelope/schema/trustevent + cmd/emit-vector） | 存在（可复用） |
| Golden vectors | packages/ota/test_canonical_vector.py 等测试向量存在（未独立执行） | 存在 |

结论：PARTIAL（核心引擎存在）。缺失：正式跨语言 golden-vector 验证器（§67.3#3）。
建议归属：WP9 固化。

---

## 能力行 11：生命周期准入 / 转移 / 退役   |  §67.2 = TARGET-SPECIFIED | 实现 = NOT-IMPLEMENTED

| 项 | 代码证据 | 结论 |
|---|---|---|
| 准入 | packages/lifecycle/device.go（ProvisionDevice）、vehicle.go（CommissionVehicle）、organization.go（OnboardOrg） | 存在 |
| 转移 | packages/lifecycle/ownership.go（TransferOwnership）+ binding.go（ReplaceBinding） | 存在 |
| 退役+密钥销毁回执 | packages/lifecycle/decommission.go（DecommissionDevice/DecommissionVehicle/KeyDestructionReceipt/VerifyReceipt） | 存在 |
| 测试 | packages/lifecycle/lifecycle_test.go（TestLifecycle001-008） | 存在 |

结论：PARTIAL。准入/转移/退役全链路已实现（WP2）。缺失：与 RootControlEpoch/KeyTransitionRequirement 耦合的规范闭环。
建议归属：WP2 复用 + WP1 后叠加控制对象。

---

## 能力行 12：API mTLS 与工作负载身份   |  §67.2 = TARGET-SPECIFIED | 实现 = UNKNOWN

| 项 | 代码证据 | 结论 |
|---|---|---|
| mTLS 验证 | packages/workloadbinding/mtls.go:45 VerifyMTLSCertificate（TLS≥1.3、X.509、subject DN、实例活跃） | 存在 |
| 工作负载身份/Binding/Capability | packages/workloadbinding/binding.go + capability.go | 存在 |
| 签名服务请求 | packages/workloadbinding/request.go（VerifySignedServiceRequest，nonce/seq/body-hash） | 存在 |
| 管理面 | packages/workloadbinding/mgmtplane.go（RequireMFA/EvaluateApproval）+ ratelimit.go + audit.go | 存在 |

结论：IMPLEMENTED。API mTLS 与工作负载身份已实现（WP4）。验证状态 NOT-VERIFIED（归属 V-API 验收）。
建议归属：可复用基线。

---

## 能力行 13：合约和 Schema 升级治理   |  §67.2 = TARGET-SPECIFIED | 实现 = NOT-IMPLEMENTED

| 项 | 代码证据 | 结论 |
|---|---|---|
| 合约升级治理 | contracts/contracts/ContractUpgradeProposal.sol（AccessControl+Pausable+storageLayoutHash+stateRoot+timelock+rollback） | 存在 |
| 迁移状态根/守卫 | packages/contractmigration/contractmigration.go（ComputeMigrationRoot/ShadowRead/MirrorState/AnchorChainState/LoadAuthority） | 存在 |
| 迁移号治理 | apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（up63-67 链，up60-62 预留）+ 集成测试 | 存在 |

结论：IMPLEMENTED。合约升级治理（WP8）与 Schema 迁移治理已实现。验证状态 NOT-VERIFIED（迁移需 real-DB）。
建议归属：可复用基线，遵守迁移号治理（新号需治理决策）。

---

## 能力行 14：HA / DR / Observability   |  §67.2 = TARGET-SPECIFIED | 实现 = UNKNOWN

| 项 | 代码证据 | 结论 |
|---|---|---|
| DR 恢复 | apps/cloud-api-go/internal/resilience/（recovery/chain_guard/kms_guard/clock_guard/breach） | 存在 |
| Observability/SOC | apps/cloud-api-go/internal/soc/（alert/incident/metrics/outbox/reconciler/export）+ up66 | 存在 |
| 证据高可用/离线队列 | packages/evidence/aegisdrive_evidence/（offline_queue/recovery/batch_anchor） | 存在 |

结论：PARTIAL。Resilience/SOC/离线证据队列已实现（WP9/WP10）。缺失：规范化 RPO/RTO/SLA 指标对象与 HA 多副本验证。
建议归属：可复用基线；WP10 补 RPO/RTO 声明。

---

## 能力行 15：TARA / 法规追踪   |  §67.2 = TARGET-SPECIFIED | 实现 = NOT-IMPLEMENTED

| 项 | 代码证据 | 结论 |
|---|---|---|
| TARA 威胁注册 | packages/taplus/tara.go（frozen T-01..T-16 + SecurityGoal 内容寻址追踪） | 存在 |
| 隐私/留存/合规 | packages/taplus/（compliance/retention/dispute/pseudonym） | 存在 |
| 法规条款级追踪 | 无 GB/ISO/UN 条款→能力→证据法规矩阵 | 缺失 |

结论：PARTIAL。TARA/合规已实现（WP10）。缺失：逐条法规条款级追踪矩阵（GB 44495/44496、GB/T 45493、ISO/SAE 21434、UN R155/R156）。
建议归属：WP10 复用 taplus + 新增法规条款注册表。

---

## 能力行 16：真实安全硬件   |  §67.2 = BLOCKED/PROFILE-DEPENDENT | 实现 = UNKNOWN

| 项 | 代码证据 | 结论 |
|---|---|---|
| 硬件 profile | packages/adapters/hardware_profile/README.md（"Hardware profile placeholder"） | 仅占位 |
| KMS 护栏 | apps/cloud-api-go/internal/resilience/kms_guard.go（模拟护栏） | 护栏，非真实 HSM |

结论：NOT_IMPLEMENTED（BLOCKED）。真实 HSM/SecureElement 无实现。本轮记 BLOCKED（缺硬件资产），不 mock 冒充。

---

## 能力行 17：真实 V2X 标准互操作   |  §67.2 = BLOCKED | 实现 = NOT-IMPLEMENTED

代码证据：packages/v2xlight/event.go 包注释明示"real standard interop stays BLOCKED"；realtime.go 注释"模拟适配器"。无真实标准报文编解码实现。

结论：NOT_IMPLEMENTED（BLOCKED）。本轮记 BLOCKED（缺标准/硬件资产）。

---

## 能力行 18：生产合规   |  §67.2 = BLOCKED | 实现 = NOT APPLICABLE

代码证据：无独立生产合规对象。合规能力为局部追踪，未到生产级证明。

结论：NOT_IMPLEMENTED（BLOCKED/NOT APPLICABLE）。本轮记 BLOCKED，不建 mock 冒充。

---

## 差距汇总表（18 项 §67.2 能力行）

| # | §67.2 能力 | 审计结论 | 可复用 | 建议 WP 归属 |
|---|---|---|---|---|
| 1 | 统一身份/Binding/Capability | PARTIAL | 是 | WP1 重构 + GovernanceProjection/KeriKeyStateRef |
| 2 | 旧 OTA AES-GCM/KeyGrant | IMPLEMENTED | 是 | WP6 基线 |
| 3 | 数字钥匙 Grant/Lease/UseSlot | PARTIAL | 是 | WP5+WP7 补 OfflineAccessLease/Settlement |
| 4 | V2X 伪名/事件结算 | PARTIAL | 是 | WP7 补标准适配+独立证据集结算 |
| 5 | 公共 Trust Governance | PARTIAL | 是 | WP3 补 GovernanceProjection+门限 |
| 6 | KERI Validator/KeriKeyStateRef | NOT_IMPLEMENTED | 否（全空） | WP1 新建（最高优先） |
| 7 | RootControlEpoch/DomainGov/EffAuthSnap | NOT_IMPLEMENTED | 否（全空） | WP1/WP5 新建（最高优先） |
| 8 | KeyTransitionRequirement | NOT_IMPLEMENTED | 否（全空） | WP5 新建 |
| 9 | C-VAKG 对比实验 | NOT_IMPLEMENTED(NOT-RUN) | 否 | WP5/WP9 新建（依赖 7） |
| 10 | 确定性 Trust 算法 | PARTIAL | 是 | WP9 固化 golden vectors |
| 11 | 生命周期准入/转移/退役 | PARTIAL | 是 | WP2 基线 |
| 12 | API mTLS/工作负载身份 | IMPLEMENTED | 是 | V-API 基线 |
| 13 | 合约/Schema 升级治理 | IMPLEMENTED | 是 | 迁移治理基线 |
| 14 | HA/DR/Observability | PARTIAL | 是 | WP10 补 RPO/RTO |
| 15 | TARA/法规追踪 | PARTIAL | 是 | WP10 补法规条款级矩阵 |
| 16 | 真实安全硬件 | NOT_IMPLEMENTED(BLOCKED) | 否 | BLOCKED（需硬件） |
| 17 | 真实 V2X 标准互操作 | NOT_IMPLEMENTED(BLOCKED) | 否 | BLOCKED（需标准） |
| 18 | 生产合规 | NOT_IMPLEMENTED(BLOCKED) | 否 | BLOCKED |

---

## WP 拆分建议（依赖顺序）

WP1  [控制状态与治理投影] NEW：KeriKeyStateRef + KERI Validator + GovernanceProjection（能力6/7/1；最高优先，全依赖前置）
  ↓
WP5  [密钥/权能治理] RootControlEpoch/DomainGovernanceEpoch/EffectiveAuthoritySnapshot + KeyTransitionRequirement + 按需权能派生 + C-VAKG（能力7/8/9）
  ↓
WP3  [公共 Trust 治理] packages/trust 复用 + GovernanceProjection 消费 + 门限/职责分离（能力5/10）
  ↓
WP7  [三业务结算重构] 数字钥匙 OfflineAccessLease + UseSlot 接 IndependentEvidenceSet；V2X 结算接独立证据集；统一 AnchorReceipt/Settlement/AuditReconstructionBundle（能力3/4，§43-47）
  ↓
WP9  [确定性证据] 基于 canonical+evidence 固化 golden vectors + 跨语言测试向量 + Settlement 版锚定链（能力10）
  ↓
WP6  [OTA 闭环封装] otaupgrade 复用 + GovernanceProjection 授权（能力2）
  ↓
WP10 [HA/法规/合规] taplus 复用 + 法规条款级矩阵 + RPO/RTO（能力14/15/18）
  ↓
WP-BLOCKED  真实硬件/V2X 标准/生产合规（能力16/17/18）保持 BLOCKED

依赖：WP1 → WP5 → (WP3 ∥ WP7) → WP9 → WP6 → WP10
完全可复用（无重构）：能力2/12/13
需新建（全空）：能力6/7/8/9

---

### 审计者结论
- 本仓库真实基础（V2.4 work）集中在：数字钥匙 Grant/Lease/UseSlot 引擎、OTA 多ECU、V2X 伪名/事件结算、信任决策、mTLS 工作负载身份、迁移治理、Resilience/SOC/TARA。为 V2.9.1 改造提供强健可复用基线。
- V2.9.1 三类规范空白全部 NOT_IMPLEMENTED，且为所有后续包前置：
  1) 控制状态（KeriKeyStateRef/KERI Validator）—— 全空；
  2) 多域权能（RootControlEpoch/DomainGovernanceEpoch/EffectiveAuthoritySnapshot/KeyTransitionRequirement）—— 全空；
  3) 独立证据结算（IndependentEvidenceSet/AnchorReceipt/Settlement/AuditReconstructionBundle）—— 全空（仅数字钥匙槽位回执锚定）。
- 三业务闭环业务逻辑已实现，需按 V2.9.1"公共底座+独立证据+结算"重构接入。
- 建议 WP1 → WP5 → (WP3 ∥ WP7) → WP9 → WP6 → WP10；能力16/17/18 记 BLOCKED，不 mock 冒充。
