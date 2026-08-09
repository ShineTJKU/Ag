# AegisTrust V2.9.1 — 技术实现文档（纯代码部分）

> 日期：2026-08-07 | 任务：kanban t_19fdb623b4e22（doc-v29技术实现文档）| 角色：docwriter（文档工程师）
> 分支：main | 范围提交链：b780f26..9369636（V2.9.1 闭环改造）| HEAD 参照：9369636
> 工作区：C:\Users\29170\Desktop\AegisDrive

> **打开契约**：本文件是**纯代码实现的技术实现文档**，回答"V2.9.1 改造具体怎么实现的"。
> 事实来源**仅**：git 提交链 + 仓库真实源码 + `evidence/v29/` 下归档证据（G0-G5 + G-Final + fix-*）。
> 硬边界：本节只读代码写文档；不臆造实现细节；无 `hermes-verify-*` 临时脚本；不修改任何代码/迁移/测试文件。
> 状态语义（沿用 V2.9.1 SOP §3 + 本任务卡要求）：`IMPLEMENTED+TESTED`（有代码+测试，且测试可运行或已有归档证据）/
> `DEGRADED`（实现但受硬件/能力降级限制）/ `NOT_USED`（实现但无生产/业务调用点，如纯库、内存投影、预留接口）。
> 当对象处于"纯库、有测试、但当前无 apps/ 生产调用点"时，本文件如实标 `NOT_USED (production)`，不注水为已上线。

---

## 0. 范围与核对起点声明

### 0.1 本文件范围（任务卡原文摘录）
覆盖 V2.9.1 改造的**纯代码部分**：
- `packages/identityfoundation`（WP1）
- `packages/digitalkeyv29`（WP3）
- `packages/legitimacy`（WP2）
- `packages/v2xclosure`（WP5）
- `packages/evidencev29`（WP6+FIX）
- `packages/trust` + `packages/contractmigration`（WP7）
- 迁移 `up68`–`up75`（8 张表组 DDL）
- `apps/cloud-workers-go/internal/deposition`（G4 GAP-1 生产接线）
- 附带：`packages/otaupgrade`（WP4 Slice D + §20 复核），因 OTA 三次复核是本改造核心安全流程之一。

### 0.2 核对起点（按团队守则第 6 条）
- 开工先读：`evidence/v29/final-acceptance.md`（G-Final）、`evidence/v29/gate-approval.md`（G0..G5）、
  `evidence/v29/g-final-impl/20260807-160816/final-report.md`（GAP-1 接线）、各 WP/fix-* 七件套 final-report（分属各 WP 目录）。
- 授权状态：本卡为**文档角色**，无实现性编码授权；只产出本 md 文档。
- 范围来源唯一：以提交链 `b780f26..9369636` + 上述 evidence 为准，不凭阶段名/字母序猜测。

### 0.3 关键事实速览（引用均带路径）
| 项 | 事实 | 依据 |
|---|---|---|
| GAP-1 生产接线 | `apps/cloud-workers-go/internal/deposition/` 落地，真实 Besu 交叉核验 `SETTLED_TRUSTED` | `g-final-impl/.../final-report.md §4`；源码 `deposition/settle.go`、`chainreader.go` |
| 证据/结算角色分离 | `SETTLED_TRUSTED` 仅经 `VerifyAnchorProvenance` 真链核验可达，同平台自装配被拒 | `evidencev29/orchestration.go` `SettleTrusted`；`settlement.go` `ApplyAnchor` fail-closed 三连 |
| 库 vs 生产接线 | 多数 v29 包为**独立 Go module 库**，`apps/` 下仅 evidencev29 有接线（经 deposition） | 全仓 import 扫描（见 §12 方法学）|
| 迁移 | up68-up75 共 8 张表组，real-DB 集成测试归档 | `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` + `upNN_integration_test.go` |

### 0.4 一个重要边界（诚实披露）
V2.9.1 各业务闭环包（identityfoundation / digitalkeyv29 / legitimacy / v2xclosure / otaupgrade / contractmigration）当前是**独立 module 库**，
`apps/` 业务层未全部接线（`evidencev29` 已由 deposition 接线）。因此这些包的状态按对象标注为 `IMPLEMENTED+TESTED` +
`NOT_USED(production)`（库级实现与测试齐全，但尚无 apps/ 生产调用点）。这不是缺陷隐瞒，而是本改造分阶段落地的真实状态——
主文档 §67.3 冻结出口在 G-Final 已作 NOT_VERIFIED 归因并在限制清单如实披露。详见 §12.


---

## 1. 公共身份底座 `packages/identityfoundation`（WP1 / §62 Slice A）

### 1.1 职责
实现 V2.9.1 公有身份底座：`KeriKeyStateRef → GovernanceProjection → Root/Domain 治理 epoch → DomainCapabilityEpoch / DomainUseKeyEpoch → EffectiveAuthoritySnapshot`。
它是**无 DB、无链耦合的纯确定性状态机库**，供数字钥匙 / OTA / V2X 三个闭环共享（`types.go` 包注释）。

按预批准 A3 KERI 适配策略，`KeriKeyStateRef` 是**状态引用对象**而非完整 KEL 重放：完整 KEL / witness / 委托证明在 KERI 节点 / 受控审计存储，Besu 与 MySQL 只持有验证引用与治理状态（`kerikeystate.go` 注释）。

### 1.2 关键对象与状态机
| 对象 | 源文件 | 状态机 / 要点 | 状态 |
|---|---|---|---|
| `KeriKeyStateRef` | `kerikeystate.go` | `PROPOSED→KERI_VERIFIED→FINALIZED`；`(PROPOSED|KERI_VERIFIED)→CONFLICTED`；`(VERIFIED|FINALIZED)→SUPERSEDED`。`ValidForControl()` 仅 `FINALIZED` 可用于形成投影（AD-01/AD-09 不可复活历史状态） | IMPLEMENTED+TESTED；NOT_USED(production) |
| `GovernanceProjection` | `governance.go` | `PROPOSED→FINALIZED`（须质询+策略根）→`SUPERSEDED`；任点→`REVOKED`。`NewGovernanceProjection` 强制 AD-05（引用唯一已 FINALIZED 且非冲突的 KeriKeyStateRef） | 同上 |
| `RootControlEpoch` | `epoch.go` | `VERIFIED→FORKED→RECOVERY_REQUIRED`；`FORKED` 不可直接 `SUPERSEDED`（先解决恢复）；→`SUPERSEDED` | 同上 |
| `DomainGovernanceEpoch` | `epoch.go` | `PROPOSED→ACTIVE`（须投影根+限制根）；`ACTIVE→RESTRICTED`；→`FROZEN`；`(ACTIVE|RESTRICTED)→SUPERSEDED` | 同上 |
| `DomainDependencyRef` | `epoch.go` | 跨域传播判定 `ScopeAffected`：`DOMAIN_LOCAL` 只影响目标域；`SHARED_*`/`ROOT_CONTROL`/`ORG_QUALIFICATION` 按显式依赖传播 | 同上 |
| `DomainCapabilityEpoch` | `capability.go` | 权限/范围/配额/策略对象（不含私钥）。`Activate` 需 6.5 全部前置（KERI VERIFIED + 投影 FINALIZED + Binding ACTIVE + scope + policy + 无阻断限制 + 批准）——任一缺失 fail-closed，无部分激活 | 同上 |
| `DomainUseKeyEpoch` | `capability.go` | 目的分离的短生命周期业务密钥（`AUTH_SIGN`/`KEY_AGREEMENT`/`V2X_PSEUDONYM`/`EVIDENCE_SIGN`）。引用 capability 但不等于权限本身（6.2/6.5）。`Activate`/`Revoke`/`Retire` | 同上 |
| `EffectiveAuthoritySnapshot` | `snapshot.go` | `Evaluate(input)` 冻结 6.8 权威决定：任何上游失效→`DENY`/`FREEZE`，撤销/冲突→硬 `DENY`；`SnapshotHash` 确定性，`Verify()` 独立再推导 | 同上 |
| `FoundationStore`（接口） + `memoryStore` | `store.go` | 链事件投影契约 `Apply(ChainEvent)`，MySQL=链事件消费后的投影（53.3）。**当前实现为内存投影（测试替身）**，无真实 MySQL 投影 consumer | NOT_USED(production)（任务卡点名示例） |

### 1.3 核心函数签名
```go
// kerikeystate.go
func (k *KeriKeyStateRef) StateRefDigest() (string, error)   // 确定性控制引用摘要（AD-05 绑定值）
func (k *KeriKeyStateRef) MarkVerified() error               // PROPOSED→KERI_VERIFIED（须 state_ref_hash/keyset/witness）
func (k *KeriKeyStateRef) Finalize() error                    // KERI_VERIFIED→FINALIZED（不可逆）
func (k *KeriKeyStateRef) ValidForControl() bool              // 仅 FINALIZED
// governance.go
func NewGovernanceProjection(gp *GovernanceProjection, kep *KeriKeyStateRef) error  // AD-05
func (gp *GovernanceProjection) Finalize() / Revoke() / Supersede() error
func (gp *GovernanceProjection) UsableForBinding() bool
// epoch.go
func NewRootControlEpoch(r *RootControlEpoch, kep *KeriKeyStateRef) error
func (d *DomainGovernanceEpoch) Activate() / Restrict() / Freeze() / Supersede() error
func (d *DomainDependencyRef) ScopeAffected(sourceObjectID, subjectDomain string) bool
// capability.go
func (c *DomainCapabilityEpoch) Activate(req ActivationRequirement) error  // 全前置 fail-closed
func (u *DomainUseKeyEpoch) Activate() error
// snapshot.go
func (s *EffectiveAuthoritySnapshot) Evaluate(in SnapshotInput) error      // 冻结权威决定
func (s *EffectiveAuthoritySnapshot) Verify() (bool, error)
// store.go
type FoundationStore interface { Apply(ChainEvent) error; Keri(...) ... }
```

### 1.4 数据流 / 调用链
```text
受信 KERI Validator 独立验证 KEL
   └─ KeriKeyStateRef.Finalize() ── 形成 GovernanceProjection（AD-05 保证唯一/非冲突）
        └─ RootControlEpoch / DomainGovernanceEpoch（跨域治理，DomainDependencyRef 传播）
             └─ DomainCapabilityEpoch（权限/配额/策略，6.5 激活条件）
                  └─ DomainUseKeyEpoch（目的分离业务密钥，6.5 K2）
                       └─ EffectiveAuthoritySnapshot.Evaluate()（高价值操作冻结权威，6.8）
                            └─ 决策 ALLOW/ALLOW_WITH_LIMITS/REQUIRE_STEP_UP/DENY/FREEZE
```
`FoundationStore.Apply(ChainEvent)` 记录每条变更都源自链事件（53.3 投影不变量）；memoryStore 是测试替身。

### 1.5 测试
- `foundation_test.go`（包内单元）。迁移的 real-DB 集成在 `apps/cloud-api-go/internal/infrastructure/migrations/up68_integration_test.go`。


---

## 2. 公共信誉与合法性 `packages/legitimacy`（WP2 / §62 Slice B + §9）

### 2.1 职责
实现 V2.9.1 公有信誉合法性最小闭环：`LegitimacyProfile（9.4）→ UnifiedTrustProfile（9.5，非单一总分 8 维度）→ DomainTrustView（9.6）`，
配 `TrustEvent`（9.7 PROVISIONAL/FINALIZED/REVERSED）、`TrustDecisionSnapshot`（9.8）、`TrustRestrictionSet`（9.10）、`TrustRecoveryCase`（9.15）。
纯确定性库（无 DB/链耦合）；链只锚定状态/证据哈希，不当认证替代。

### 2.2 状态机与要点
| 对象 | 要点 | 状态 |
|---|---|---|
| `LegitimacyProfile` | 状态 `UNVERIFIED/ELIGIBLE/CONDITIONAL/SUSPENDED/REVOKED/EXPIRED/DISPUTED/CLOSED`。`REVOKED/SUSPENDED` **吸收式**——高信誉不可翻案（TG-01）。`HardDenied(now)` fail-closed | IMPLEMENTED+TESTED；NOT_USED(production) |
| `UnifiedTrustProfile` | **非单一总分**：8 个独立 `uint32` integrity 维度（identity_control/binding_security/key_management/protocol_compliance/operation_reliability/evidence_integrity/incident_response/governance_compliance），必需维度不能被他维高分平均掉（63.1 #13）。`Confidence`（UNASSESSED..HIGH）+ `Tier`（UNASSESSED/NORMAL/OBSERVED/RESTRICTED/HIGH_RISK/FROZEN）。`HighRiskOnUassessed` 拒绝 UNASSESSED 高风险（63.1 #3） | 同上 |
| `TrustDecisionSnapshot` | 9.8 冻结决策。`Evaluate` 顺序 fail-closed：legitimacy 硬拒绝→无 profile→FROZEN→UNASSESSED 高风险→维度低于阈值→tier 不达标(§2.3)→限制→步升→ALLOW。`SnapshotHash` 确定性 + `Verify()` | 同上 |
| `TrustRecoveryCase` | 9.15 恢复：`OPEN→REMEDIATION_PENDING→EVIDENCE_REVIEW→PROBATION→RESTORED`（终态）或 `→REJECTED/CLOSED`（`recovery.go`） | 同上 |

### 2.3 `tierAtLeast` 语义修复（FIX-WP2-01，提交 `eef0266`）
这是审计 G2 MAJOR-1 修复：原映射把 `RESTRICTED/HIGH_RISK` 排在 `NORMAL` 之上，导致降级主体仍能过 `>= NORMAL` 而被 ALLOW。
修复后在 `snapshot.go` 中按 V2.9.1 严重性梯子归一化排序：
```go
tierRank := map[TrustTier]int{
    TierObserved: 4, TierNormal: 3, TierUnassessed: 2,
    TierRestricted: 1, TierHighRisk: 0, TierFrozen: -1,
}
// ALLOW 门槛默认 NORMAL；仅 NORMAL/OBSERVED 可过；RESTRICTED/HIGH_RISK/FROZEN 拒绝
func tierAtLeast(actual, required TrustTier) bool
```
调这条的决定逻辑：`Evaluate()`（`snapshot.go`）步骤 5 `if !tierAtLeast(s.EffectiveTrustTier, in.RequiredTierForAllow)` → `DENY`。测试 `tier_gate_test.go`。

### 2.4 确定性更新（`evaluate.go` §69.2）
- `Evaluate(prev, events, spec)` 仅以 **FINALIZED** 事件折叠出新 profile 版本（9.7 #7）；PROVISIONAL 只临时收紧、不形成永久版本（#8）；CRITICAL 负面事件立即收紧。
- 事件排序键 `(effective_block, transaction_index, log_index, trust_event_id)`（确定性）；按 `trust_event_id` 去重（69.4）。
- 纯整数运算（禁浮点决定链上信誉终态）；`ProfileCommitment` 确定性摘要。

### 2.5 测试
`legitimacy_test.go`、`sliceb_scenario_test.go`、`tier_gate_test.go`；迁移 real-DB 集成 `up69_integration_test.go`。FIX-WP2-01 证据 `evidence/v29/fix-wp2-01/.../final-report.md`。

---

## 3. 数字钥匙最小闭环 `packages/digitalkeyv29`（WP3 / §62 Slice C + §10-16）

### 3.1 职责
车端离线的**权威引擎**（off-chain）：`DigitalKeyGrant`（s10.4）→ `OfflineAccessLease`（s11.2）→ `UseSlot` 双端状态机（s13）→
`DigitalKeyContextHash`（s14.2）→ 双回执（s15）→ 网络化结算（s16）。链只锚确定性哈希（信任锚，非认证替代），签名/校验在本引擎内完成。

### 3.2 关键状态机（双端）+ 全局唯一键
- **手机端 UseSlot（13.1）**：`FREE→RESERVED→PRESENTED→USED`；`ABORTED_BURNED` 为回退态；`RESERVED/PRESENTED` 不可回到 `FREE`（63.2 #40，**不可回滚**）。
- **车端 UseSlot（13.2）**：`UNSEEN→ACCEPTED→EXECUTED`；`REJECTED` / `EXECUTION_FAILED`。
- **全局唯一键（13.3）**：`grant_id + capability_epoch + slot_epoch + slot_index`——双重消费同键触发 `DOUBLE_USE_CONFLICT`，冻结 Grant + TrustView（63.2 #44）。

```mermaid
stateDiagram-v2
    [*] --> FREE: phone
    FREE --> RESERVED: ReserveSlot(手机先占)
    RESERVED --> PRESENTED: PresentSlot(出示签名能力证明 M5)
    PRESENTED --> USED: ExecuteSlot(success)
    PRESENTED --> ABORTED_BURNED: abort
    state vehicle {
        [*] --> UNSEEN
        UNSEEN --> ACCEPTED: AcceptSlot(须电话已 PRESENTED)
        ACCEPTED --> EXECUTED: ExecuteSlot(success)
        ACCEPTED --> EXECUTION_FAILED: ExecuteSlot(fail)
        ACCEPTED --> REJECTED: reject
    }
```

### 3.3 核心引擎流程（`engine.go`）
- `RequestGrant`：创建 `PROPOSED`（请求不等于批准）。`ApproveGrant(grantID, tv)`：仅当治理 trust view 为 ALLOW 族且非 RESTRICTED 才置 `ACTIVE`；否则停留 `APPROVED`（拒绝绝不伪造 active grant）。
- `IssueLease` / `InstallLease` / `AuthorizeLeaseFinal`：租约 `PROPOSED→ISSUED→INSTALLED→ACTIVE`；RESTRICTED 视图阻止离线 START（63.2 #34）。`AuthorizeLeaseFinal` 是通往 ACTIVE 的唯一门。
- `ReserveSlot`：手机先消费，绑定全局唯一键；对已消费键复用→`SuspendGrantOnConflict`+拒。
- `PresentSlot` / `AcceptSlot`：单向推进 + 强制"电话先验车"顺序（车辆端须 `PhonePresented` 后才可 ACCEPTED，63.2 #41）。
- `ExecuteSlot`：成功则 `Phone=USED, Vehicle=EXECUTED`；失败置 `EXECUTION_FAILED`。
- `MobileUseFlow`：一次离线使用 = reserve+present+context hash（M1..M3 闭合）。

### 3.4 安全守卫（`guards.go`，FIX-WP3-01 GAP-1..3）
| 守卫 | 作用 |
|---|---|
| `leaseExpired` | 租约 `ValidUntil`/slot `SlotEnd` 到达即 fail-closed 拒绝（GAP-1） |
| `slotStaleEpoch` | slot 不能回退 capability/slot epoch 阶梯，旧 epoch → `STALE_CHECKPOINT_USE`（GAP-2） |
| `nonceAlreadySeen` / `appendSeen` | 手机/车辆 nonce 单次使用，重放拒绝（13.1/13.2 nonce 单调）（GAP-3） |
| `decisionAllowsOffline` | 仅 ALLOW 族 + 非 RESTRICTED 允许离线 START（63.2 #34） |

### 3.5 双回执与结算（`engine.go` Settle / s15-s16）
手机回执 `MobileUseReceipt` + 车辆回执 `VehicleUseReceipt`。`Settle(slotID)` 强制：**双回执都在**（43：单端不可 `SETTLED_VALID`）、session/grant/lease/slot/device 一致性（15.3）、requested==approved==actual、proximity。
终态枚举见 `types.go`（`SETTLED_VALID/_WITH_WARNING/_STALE_CHECKPOINT_USE/_REVOKED_BEFORE_USE/_DOUBLE_USE_CONFLICT/_DEVICE_CLONE_SUSPECTED/_ACTION_SCOPE_VIOLATION/_ACTION_EVIDENCE_MISMATCH/_PROXIMITY_EVIDENCE_INVALID/_EVIDENCE_INCOMPLETE/_LATE_SETTLEMENT/_REJECTED`）。
`computeEvidenceRoot` 确定性组合双回执 EventHash（16.1）。

### 3.6 ContextHash（`contexthash.go` s14.2 M1..M3）
`ContextHasher.Hash()` 把 grant/lease/设备/车辆/gateway/action(63.2 #38)/capability/slot 角标/phone+vehicle nonce+ephemeral/计数器/proximity(PASS|FAIL + session hash)(63.2 #39) 全部确定性折入 `DigitalKeyContextHash`；`FinalActionContextHash` 再折入 proximity session hash。

### 3.7 测试
`engine_test.go`、`guards_test.go`；迁移 real-DB 集成 `up70_integration_test.go`、`up73_guard_test.go`/`up73_integration_test.go`。FIX-WP3-01 证据 `evidence/v29/fix-wp3-01/.../final-report.md`。


---

## 4. OTA 在线闭环 `packages/otaupgrade`（WP4 / §62 Slice D + §17-25）

### 4.1 职责
单 ECU 在线 OTA 闭环的**纯确定性离线权威**（对上承接 `up71` 持久化）。核心新增对象（`slice_d.go`）：`GatewayAuthEpoch`（SIGNING 签名密钥隔离）、
`GatewayKeyAgreementEpoch`（ECDH/KEK 派生，封装 CEK）、`ExecutionIndex`（GatewayExecutionIndex / ECUAttestationIndex 单次不可复用，63.3 #59/#60）、
`OtaReceipt`（网关/ECU 双回执，63.3 #63）、`OtaSettlement`（仅双回执+digest 一致+锚定证据根→`SETTLED_TRUSTED`，63.3 #64/63.5 #112-#114）。CEK 永不出现在 DB/日志/证据/链上（63.3 #66）；签名密钥与密钥协商密钥隔离（63.3 #67）；KeyGrant 绑定 GatewayKeyAgreementEpoch（63.3 #69）；旧/耗尽 epoch 不可再派新 CEK（63.3 #70）；CEK unwrap 失败不可继续解密（63.3 #74）。

### 4.2 三次复核（§20.2 / §20.3，`recheck.go`）—— 本关核心安全流程
| Gate | 阶段 | 规则 |
|---|---|---|
| `VerifyAcceptPreconditions`（§20.2 O13） | **Gateway 接受 Permit 前** | 重读 permit 最新终态须为 `ISSUED`；permit 未被撤销/过期/结算/冲突；gateway binding 未替换且仍 active；冻结身份快照仍在且合法性根匹配（§20.1）。任一否→DENY |
| `VerifyPreFirstIrreversibleStep`（§20.3 O24） | **首个不可逆刷写前** | **七项检查**：①permit 未撤销 ②campaign 未暂停/未重启/release 未变 ③gateway binding 未替换 ④ECU device binding 未替换（缺省 false，fail-closed）⑤包 digest 未变（=manifest commit）⑥prior state 满足 ⑦capability epoch 可用；另补冻结身份快照。**全部七项才 ALLOW，任一失败 DENY（带 check 编号）** |

这两个 gate 都不碰 DB/链（纯决策），调用方在权威数据源重读最新状态再喂入；缺省 bool 为 false → 未提供新鲜重读即 fail-closed。

### 4.3 执行索引 / 双回执 / 结算
```go
// slice_d.go
func AllocateGatewayExecutionIndex(vehicleID, permitID, permitHash string, lastUsed uint64) (*ExecutionIndex, error)
func AllocateEcuAttestationIndex(vehicleID, ecuID, permitID, permitHash string, lastUsed uint64) (*ExecutionIndex, error)
func (x *ExecutionIndex) MarkUsed() error          // ACTIVE→USED，单次不可再用
func NewGatewayReceipt(...) / NewEcuReceipt(...)   // 双回执
func EvaluateOtaSettlement(in *OtaSettlementInput) (*OtaSettlement, error)
```
`EvaluateOtaSettlement` 仅在：双回执都在且各自 side 正确、网关与 ECU digest 都等于包 digest（后测一致 63.3 #64）、证据根存在、锚定（`Anchored`）、TrustEvent 源存在（63.5 #114）→ `SETTLED_TRUSTED`；否则 `DENIED`/`SETTLEMENT_PENDING`/`CONFLICTED`。

### 4.4 测试
`slice_d_test.go`、`recheck_test.go`、`otaupgrade_test.go`、`evidence_test.go`；迁移 real-DB 集成 `up71_integration_test.go`。FIX-WP4-01（79b4e18）证据 `evidence/v29/fix-wp4-01/.../final-report.md`。

---

## 5. V2X 最小可信消息与事件闭环 `packages/v2xclosure`（WP5 / §62 Slice E + §26-42）

### 5.1 职责
V2X 最小可信消息 + 事件闭环：伪名分配/伪名 epoch（29）、V2XTrustCheckpoint（30）、消息信封（31）、本地接收验证管线（33 R0-R13）、本地决策（34）、
事件声明 + 独立观察去重（35）、证据/批次（36）、**事件去重 + 结算**（`event.go`，35/38）、V2XTrustView（38.3 派生）。

### 5.2 伪名分配与消息验证
- `IssueAllocation(grant, binding, up, now)`：仅 ACTIVE grant + 活性 binding + subject tier ≥ grant 最低 tier（`effectiveTierRank`）可发；HIGH_RISK 暂停新分配、FROZEN 撤销 grant（≥HIGH_RISK 不再发）。配额 `MaximumActivePseudonyms` 拦截。
- `NewPseudonymEpoch`：每个 epoch 生成短生命期 P-256 ECDSA 签名密钥（随机 ephemeral，28.4 BASELINE），`PseudonymPublicKey` 为压缩公钥；`ActivateEpoch` 使 `COMMITTED→ACTIVE`。
- `BuildCredentialBundle` / `CredentialBundleHash`：离线可验证的凭证束（checkpoint + pseudonym 成员证明 + grant scope + capability + 非撤销 + tier + policy 证明），证明为 hash/commitment（模拟适配器；真实 V2X 栈会用 Merkle 成员证明）。
- **接收验证管线 `Verify`（`verify.go`，R1-R12，26.2 本地离线，不碰链）**：
  `R1 结构 → R2 checkpoint 接受 → R3 伪名证明(epoch active) → R4 capability/profile 允许 → R6 signature(P-256 压缩公钥验签) → R7 freshness → R8 replay(ReplayKeyOf) → R9 sequence/chain(no rollback/counter-reuse/fork) → R10 地理范围 → R12 本地策略决策`。
  **CRYPTO_VALID ≠ CONTENT_TRUE ≠ SAFE_TO_ACT**（26.3）；单条实时消息永不建 TrustOperation（31.2）。

### 5.3 事件观察去重 + 结算（`event.go` —— 本关重点）
- `DeduplicateObservers(receipts)`：同一观察者伪名 + 伪名 epoch + 事件 → `DuplicateCount++` 并跳过（95/96/63.4 #95-97），其余按 `ObservationResult` 累计 SUPPORT/CONTRADICT/UNKNOWN。只数**独立去重后的** observer。
- `SettleEvent(bundle, dedup, threshold, ts)`：**绝不信任 sender 自报 support_count（35.1/94）**，只用去重后的独立计数：
  - contradiction≥support → `SETTLED_EVENT_CONFLICTED`；
  - support≥threshold 且无矛盾 → `SETTLED_EVENT_CONFIRMED`；
  - ←阈值→支持但含矛盾 → `_CONFIRMED_WITH_WARNING`；
  - 无支持 → `SETTLED_EVIDENCE_INCOMPLETE`；否则 `_UNCONFIRMED`。
  threshold 是策略提供（非 sender 提供）。

### 5.4 证据批次 Merkle（`event.go` MerkleRoot，36）
`V2XEvidenceBatch` 把多条 `V2XMessageEvidence` 聚合出确定性 Merkle root（order-sensitive + odd-duplicate-last，101/63.4 #101 可重算）；仅 root+state 摘要上链，单条消息永不直接上链（100）。

### 5.5 测试
`acceptance_test.go`、`slicee_scenario_test.go`；迁移 real-DB 集成 `up72_integration_test.go`/`up72_migration_test.go`/`up72_livecheck_test.go`。WP5 证据 `evidence/v29/wp5/.../final-report.md`。

---

## 6. 证据 / 锚定 / 结算公共层 `packages/evidencev29`（WP6+FIX / §43-47 + §90）

### 6.1 职责
跨业务共享的「公共 EvidenceRecord / 本地证据链 / Merkle / AnchorReceipt / 三类 Settlement / AuditReconstructionBundle / StateTransitionRequirement」层（WP6 核心，提交 `2d3f53c` → `7b32b9a/7544cde` FIX）。**Evidence/Settlement 角色分离**：结算只引用证据根与锚，不替代自行生成。

### 6.2 对象与状态机
| 对象 | 源文件 | 要点 |
|---|---|---|
| `EvidenceRecord` | `evidence_record.go` | `event_hash = H("AEGIS:EVIDENCE:v2" \|\| canonical_without_signature)`（确定性、域隔离）；`AppendToChain(prev)` 链式绑定前序 hash，重启跨进程可重建（63.5 #107） |
| `Leaf` / `MerkleRoot` / `EvidenceSet` | `merkle.go` + `hashes.go` | 每个业务域独立哈希域（`AEGIS:DK:*`/`OTA:*`/`V2X:*`/`STATE`/`PERMIT`/`SETTLEMENT`），域间不可碰撞（44.4）；叶子排序后建树 → 顺序无关（63.5 #109）；空集返回非空域承诺（fail-closed） |
| `AnchorReceipt` | `anchor_receipt.go` | `ANCHORED` 需**完整 §45 确认**：`receipt.success && block_number>0 && finalized && on_chain_root==local_root && RootEqual`。**仅 tx_hash 永不视为锚定**（SOP §8.5 / 63.5 #110）。`StatusOf()` 返回 `PENDING_RECEIPT/ANCHOR_PENDING/ANCHOR_FAILED/EVIDENCE_ROOT_MISMATCH/ANCHORED/CONFLICTED` |
| `Settlement` | `settlement.go` | §90.3 状态机 `PROPOSED→EVIDENCE_COLLECTING→EVIDENCE_COMPLETE|EVIDENCE_CONFLICTED→ANCHOR_PENDING→ANCHORED→EVALUATING→SETTLED_TRUSTED|SETTLED_UNTRUSTED|EFFECT_UNKNOWN|DISPUTED|RECOVERY_REQUIRED`。硬不变量 §46.4 在此强制（见下） |
| `AuditReconstructionBundle` | `audit_bundle.go` | 串联授权/执行/证据/锚定/结算/反馈（§86.3）；`FromSettlement` 从结算取权威证据根+锚；`Anchored()` 要求独立 source + 真实 tx/block>0 + on-chain root==证据根（不再硬编码自证） |
| `StateTransitionRequirement` | `state_transition.go` | §90.4 结算生成的受限反馈；只能引用源结算/争议并以其证据根+策略版本（§46.4 #5） |

### 6.3 §46.4 硬不变量（`settlement.go`，fail-closed）
1. **未锚定证据不能 `SETTLED_TRUSTED`** → `Finalize` 要求 `Anchored()` 全确认。
2. **管理员不能直接写最终终态** → `Finalize(result)` 是唯一到达终态的途径，结果派生非人工设。
3. **唯一索引冲突→CONFLICTED** → `Conflict(ref)`。
4. **Settlement 必须引用策略版本** → `Propose` 强制 `PolicyVersion>=1`。
5. **Trust 变化必须引用 Settlement/Dispute** → `RequireFromSettlement` / `state_transition.go`。

### 6.4 同平台拒绝（G4 GAP-1，`settlement.go` + `orchestration.go`）
- **库级**：`ApplyAnchor` fail-closed 三连——`AuthDomain==""`→拒；`Source==""`→拒；`Source==AuthDomain`（同平台自锚）→`DENIED`；随后才 `s.Anchor=a`、`a.Anchored()`。`Finalize(SETTLED_TRUSTED)` 纵深再查 Source≠AuthDomain。
- **编排边界**：`VerifyAnchorProvenance(ctx, reader, role, a)` 在真实链上交叉核验：anchor §45 全确认→Source 非空→role.PlatformID≠a.Source（独立结算角色）→tx 真在链上→receipt success+finalized→block 相符→链上证据根==local root；任一 doubt→`error`。
- `SettleTrusted` **仅当** `VerifyAnchorProvenance` 全过才 `s.Finalize(SETTLED_TRUSTED, now)`；否则返回 error，绝不设置可信终态（G-Final 独立复核 32 项库测 + 7 项 orchestration 真实可复现）。

### 6.5 测试
`evidence_record_test.go`、`merkle_test.go`、`anchor_receipt_test.go`、`settlement_test.go`、`audit_bundle_test.go`、`orchestration_test.go`；迁移 real-DB 集成 `up74_integration_test.go`/`up74_guard_test.go`。FIX-WP6-01（7b32b9a/ed3feea）31 PASS 独立复核；G4 GAP-1 编排 7 PASS。


---

## 7. WP7 横向工程：`packages/trust` + `packages/contractmigration`

### 7.1 确定性信任 `packages/trust`（WP7 INC-1/INC-2：`7544cde`/`99fb456`）
- `TrustEvaluationSpecification`（`spec.go`）：版本化、不可变的评估策略；**全整数权重**（活动/暴露权重），`GlobalTrustEvaluationSpecV1()` 冻结默认策略——正向刷分有限（LOW 事件无法刷到 HIGH）与共谋背书有上界。`Validate` 要求每个 severity 显式覆盖。
- `TrustEventDeduplicator / AuthorityVerifier / PositiveEventRateLimiter / CorrelatedEventDetector / TrustPoisoningDetector / CollusionInvestigationService / ProvisionalEventFloodGuard`（`antimanipulation.go`，§69.5）：**接入边界**防刷分/防投毒/防共谋。`Screen(inputs, policy)` 纯整数规则，源须有独立 identity/Binding/Capability；CRITICAL 事件需更高权限 capability；被拒事件**不进入打分**。
- 打分引擎 `AggregateEvents` / `Recompute`（`recompute.go`/`event.go`）：`FINALIZED`-only 聚合、`trust_event_id` 幂等去重、正向活动有上界、负向暴露封顶。`MakeTrustDecision`（`decision.go`）冻结 `TrustDecisionSnapshot` 的决策（ALLOW 需 tier/level 门槛）。确定性：`same input → byte-identical`。

### 7.2 合约升级治理 `packages/contractmigration`（WP7 INC-4：`493e45f`）
- `ContractUpgradeProposal`（`govproposal.go`，§72.1-72.3）：每个合约须选升级类别（`IMMUTABLE_CONTRACT / VERSIONED_REPLACEMENT / PROXY_UPGRADEABLE / DATA_MIGRATION_ONLY / API_COMPATIBILITY_ADAPTER`），不得默认代理升级。单调状态机：
  `PROPOSED → REVIEWED → APPROVED → TIMELOCKED → ACTIVATED`（`↘ ROLLED_BACK`；`PROPOSED/REVIEWED → REJECTED`）。
  `Activate` 仅当：TIMELOCKED + timelock 已过（`now>=ApprovedAt+TimelockSeconds`）+ activation_block 已设。
- `contractmigration.go`（§WP8 V-CONTRACT-MIGRATION）：MySQL=镜像、链为真源。`ComputeMigrationRoot` 确定性根；`ShadowRead` 扩/缩 shadow 对比；`ExpandContract`/`ContractPhase`（先扩后缩）；`RebuildProjection` 确定性投影重建；**权限护栏** `MirrorState` / `AnchorChainState`——`LoadAuthority` 按 `CHAIN>MIRROR>LEGACY` 排序，MySQL 不得 override 链权威（`ErrNotAuthority`）。

### 7.3 测试
`trust_test.go`、`antimanipulation_test.go`；`contractmigration_test.go` + `contractmigration_integration_test.go`（real-DB）、`govproposal_test.go`；迁移 real-DB 集成 `up75_integration_test.go`。WP7 证据 `evidence/v29/wp7/.../final-report.md`，审计 `evidence/v29/audit/audit-report-wp7.md`。

---

## 8. 数据库迁移 `up68`–`up75`（8 张表组）

全部登记在 `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go`（版本注册表见 L86-94），每个 `upNN` 都有 real-DB 集成测试（`upNN_integration_test.go` / `upNN_guard_test.go`）。迁移号治理延续 ISE-R 链 `1..59∪63..67`，up68+ 由 team-lead 分配并登记在 `evidence/v29/governance-preapprovals.md`。

| 迁移 | WP | 表组（CREATE TABLE）| 要点 |
|---|---|---|---|
| **up68** | WP1 | `foundation_chain_events, keri_key_state_refs, governance_projections, root_control_epochs, domain_governance_epochs, domain_capability_epochs, domain_use_key_epochs, effective_authority_snapshots` | 身份底座投影；`governance_projections` 有 `UNIQUE uq_gp_keri_ref (keri_state_ref_hash)`（AD-05）、`effective_authority_snapshots` 有 `UNIQUE uq_eas_snapshot_hash` |
| **up69** | WP2 | `legitimacy_chain_events, legitimacy_subjects, legitimacy_profiles, unified_trust_profiles, trust_decision_snapshots, trust_restriction_sets, trust_recovery_cases` | 信誉合法性治理投影 |
| **up70** | WP3 | `dkv29_grants, dkv29_leases, dkv29_use_slots, dkv29_mobile_receipts, dkv29_vehicle_receipts, dkv29_settlements` | 数字钥匙闭环表（up73 补 CHECK 约束） |
| **up71** | WP4 | `ota_gateway_auth_epochs, ota_gateway_key_agreement_epochs, ota_execution_indices, ota_dual_receipts, ota_settlements` | OTA 在线闭环；`ota_execution_indices` 唯一索引防重用（63.3 #59/#60） |
| **up72** | WP5 | `v2x_chain_events, v2x_communication_bindings, v2x_communication_grants, v2x_pseudonym_allocations, v2x_pseudonym_epochs, v2x_trust_checkpoints, v2x_observation_receipts, v2x_event_claims, v2x_evidence_batches, v2x_event_settlements, v2x_trust_views` | V2X 闭环（11 表，最大一组） |
| **up73** | WP3+FIX | （对 up70 表**追加** state-enum CHECK 约束） | 为 dkv29 双端状态机列（phone/vehicle UseSlot、grant/lease status 等）加 `CHECK (state IN (...))`，防带外写非法值（GAP-4） |
| **up74** | WP6 | `evidence_record, evidence_set, evidence_anchor_receipt, settlement_record, state_transition_requirement, audit_reconstruction_bundle` | 证据/锚定/结算公共化表组（§43-47） |
| **up75** | WP7 | `trust_evaluation_spec, trust_profile_computation_receipt, settlement_provenance_verification, contract_upgrade_proposal` | WP7 横向治理 + G4 GAP-1 出处台账 + 合约升级提案 |

> 注：迁移 DDL 统一用 `CREATE TABLE IF NOT EXISTS` + 显式 `PRIMARY KEY`/`UNIQUE KEY`/`INDEX`，列名风格 `VARCHAR(64)` 存 0x64 摘要、`*_id` 主键。up73 是**追加式约束**（不改表列）。


---

## 9. G4 GAP-1 生产接线 `apps/cloud-workers-go/internal/deposition`（提交 `9369636` = HEAD）

### 9.1 角色
在此之前，`SettleTrusted`/`VerifyAnchorProvenance` 在 `apps/` 有 **0 生产调用点**（GAP-1 MAJOR）。`deposition` 包闭合该缺口：把 `evidencev29.ChainReader` 契约在 Apps 层以**真实 Besu** 实现，并暴露生产结算调用点。`evidencev29` 库层 orchestration/settlement 语义**零改动**（`g-final-impl/.../final-report.md §2.3`）。

### 9.2 结构
| 文件 | 内容 |
|---|---|
| `chainreader.go` | `RealChainReader` 实现 `evidencev29.ChainReader`：`GetTransactionReceipt`（真实链读 + `FinalityDepth` 块深构成 finality；链不可达/未挖/块 0/非 success → Found/Success/Finalized=false，fail-closed）；`GetOnChainRoot`（`chain.Client.GetBatchOnChain(anchorID)` 链上 merkleRoot；缺失返回 `""`）。nil client → 全部读失败，绝不假 trusted |
| `settle.go` | `RebuildAnchorReceiptFromChain`（**确认字段全部从真实链重读**，不信任调用方自报）；`ProduceSettledTrusted`（生产调用点：装配 Settlement 状态机 → 真链重建锚 → `SettleTrusted`，仅真链交叉核验后达 `SETTLED_TRUSTED`，无真链 reader 即拒）；`VerifyProvenance`（只读路径） |
| `settle_test.go` | 8 项 fail-closed 单测（nil reader / 同平台自造 / 空 source / fabricated tx / 未 finalize / root 不匹配 / 真链允许 / nil reader provenance） |
| `chainreader_realchain_test.go` | 2 项真实 Besu E2E：`TestRealChainWiring_AnchoredSettlesTrusted`（真锚→SETTLED_TRUSTED PASS）、`TestRealChainWiring_SamePlatformSelfMade_Denied`（即便 tx 真实在链上，同平台自报亦 DENIED） |

### 9.3 调用链（生产结算）
```text
生产 worker/operator
   └─ deposition.ProduceSettledTrusted(ctx, RealChainReader, SettlementRole, AnchorCandidate, policy, now)
        ├─ evidencev29.Propose → CollectEvidence → CompleteEvidence → AnchorPending
        ├─ RebuildAnchorReceiptFromChain(reader, cand)   // 真链重读 tx/root/block/finality
        ├─ evidencev29.Settle.ApplyAnchor(rc)             // 库级同平台三连拒
        └─ evidencev29.SettleTrusted(reader, role, s, now)
             └─ VerifyAnchorProvenance 全过 ⇒ s.Finalize(SETTLED_TRUSTED)   // 唯一可信终态路径
```
`RealChainReader` 只读断言：`var _ evidencev29.ChainReader = (*RealChainReader)(nil)`（`chainreader.go`）。

### 9.4 验证（`g-final-impl/.../final-report.md §4`，正式命令 + 真实落盘）
- `go build ./...` / `go vet --...`（cloud-workers-go）exit 0。
- `go test ./internal/deposition/...`（无 live 链）= **8 PASS / 2 SKIP**。
- `-run TestRealChainWiring`（live Besu）= **2 PASS**。
- `evidencev29` 库层 `TestSettleTrusted|TestVerifyAnchor` = **7 PASS**（未回归）。
- 真实链上合约 `contract_address=0x8464…c318bc block=23`、`ANCHOR_WRITER_ROLE block=24`。
- 证据防注水：`checksums.sha256 17/17 Get-FileHash` 重算 MATCH；artifacts 4 `.go` SHA == 已提交源码。

---

## 10. 四类关键流程精要（实现层面）

### 10.1 数字钥匙离线闭环 M1-M3（`digitalkeyv29`）
```text
M1 手机发起离线使用：ReserveSlot(FREE→RESERVED,绑定全局唯一键) + 计次耗尽检查
M2 计算 DigitalKeyContextHash(Contexthasher)+PresentSlot(RESERVED→PRESENTED)   // M5 出示签名能力证明
M3 车辆 AcceptSlot(UNSEEN→ACCEPTED,须电话已 PRESENTED) → ExecuteSlot(ACCEPTED→EXECUTED)
结算 Settle: 双回执(mobile+vehicle)+一致性(15.3)+action 匹配+proximity ⇒ EvidenceRoot
链路只锚该 EvidenceRoot（16.2 settlement final）；双端不可回滚
```
守卫：lease expiry / stale epoch / nonce 重放 / double-use conflict（见 §3.4）。

### 10.2 OTA 三次复核（`otaupgrade/recheck.go` §20.2/§20.3）
`§20.1 签发冻结身份快照 → §20.2 Gateway 接受前复核(O13) → §20.3 首个不可逆刷写前七项检查(O24)`。
每道都是 fail-closed：新鲜重读、缺省 false、任一失败 DENY（带原因/check 编号）。

### 10.3 V2X 事件去重与结算（`v2xclosure/event.go` §35/38）
`DeduplicateObservers` 去除重复观察者（同 pseudonym+epoch+event）→ 只数独立 SUPPORT/CONTRADICT → `SettleEvent` 用独立计数裁决（不信任 sender 自报）。

### 10.4 锚定出处强制（`evidencev29` §46.4/G4 GAP-1）
`SETTLED_TRUSTED` = 证据根经真实链交叉核验（receipt+block+finality+root）+ 结算角色平台独立于锚源平台 + 库级同平台三连拒。**同平台自装配永远无法自证**。

---

## 11. 实现状态总表（逐包/逐对象）

| 包 | 对象 | 状态 | 生产接线 |
|---|---|---|---|
| identityfoundation | KeriKeyStateRef / GovernanceProjection / Root/Domain epochs / Capability / UseKey / EffectiveAuthoritySnapshot | IMPLEMENTED+TESTED | 无（apps/ 未接线）|
| 〃 | `FoundationStore`（memoryStore） | IMPLEMENTED（内存投影 / 测试替身） | **NOT_USED**（任务卡点名的无生产 consumer 示例）|
| digitalkeyv29 | Grant / OfflineAccessLease / UseSlot 双端 / Receipts / Settlement 引擎 | IMPLEMENTED+TESTED | 无（apps/ 未接线）|
| legitimacy | LegitimacyProfile / UnifiedTrustProfile / TrustDecisionSnapshot / RecoveryCase / tierAtLeast | IMPLEMENTED+TESTED | 无 |
| v2xclosure | 伪名/事件/验证管线/去重/结算 | IMPLEMENTED+TESTED | 无 |
| otaupgrade | AuthEpoch / KeyAgreementEpoch / ExecutionIndex / 双回执 / OtaSettlement / §20 复核 | IMPLEMENTED+TESTED | 无 |
| evidencev29 | EvidenceRecord / Merkle / AnchorReceipt / Settlement / AuditBundle / StateTransition / orchestration | IMPLEMENTED+TESTED | **有**（经 deposition，真链 E2E）|
| trust | Spec / Aggregate / Decision / antimanipulation | IMPLEMENTED+TESTED | 被 v29 兄弟库引用；无 apps/ 直接接线 |
| contractmigration | ContractUpgradeProposal / Mirror/Anchor/ShadowRead | IMPLEMENTED+TESTED | 无 |
| migrations up68-up75 | 8 张表组 DDL | IMPLEMENTED+TESTED（real-DB 集成测试） | 生产迁移链中注册 |

> **诚实披露**：除 `evidencev29`（由 deposition 接线到真实链）外，其余 v29 库当前为「库级实现+测试齐全，但无 apps/ 生产调用点」。
> G-Final 统一验收（`evidence/v29/final-acceptance.md`）已把这类"接线未落地"状态按 §67.3 出口 #1/#4/#6 归因为 NOT_VERIFIED 并在限制清单如实披露；
> 本表格如实标注 `NOT_USED(production)`，不把"有测试的库"注水为"已上线"。

---

## 12. 方法学与待补清单

### 12.1 方法学（本文件事实如何得出）
- 逐个包读源码（`types.go` 包注释 + 状态机常量 + 核心函数），整理职责/对象/状态机/函数签名/调用链。
- 全仓 import 扫描（`Get-ChildItem -Recurse -Filter *.go | Select-String '"aegisdrive/<pkg>"'`，排除 archive/_archived/node_modules）判定生产接线：仅 evidencev29 被 apps/ 引用（deposition）。
- 状态取自 `git log b780f26..9369636` + `evidence/v29/` 下各 WP/fix*/G-Final evidence（含独立重跑的正式命令输出与 checksums）。
- **fail-closed**：任何我在证据/源码中查无实据的结论不写入；`NOT_USED(production)` 处有 import 扫描作负证据。

### 12.2 未含 / 待补清单（如实）
- [待补] 区块链 Solidity 合约本体（`contracts/`）与链端锚定 worker 的逐函数细节——本文件聚焦 Go 库/迁移/接线，合约实现细节未逐行展开（如需另出 doc）。
- [待补] `apps/cloud-api-go` 各 HTTP handler 是否已消费上述库的调用点——全仓扫描显示多数库`未接线`，但 cloud-api-go handler 目录存在新增文件，未逐一展开；建议后续 doc 覆盖"业务层如何把这些库接入 API"。
- [未验证/待补] 真实 MySQL 迁移链 up68-up75 在**干净环境**的一次性端到端 DDL 实跑（本文件引用各 `upNN_integration_test.go` 归档，但未在本卡重新起新容器重跑）。
- [备忘] 迁移 up73 为追加 CHECK 约束的 guard 测试已归档（`up73_guard_test.go`），实际约束集合清单在迁移源码内，未逐条列表于此。
