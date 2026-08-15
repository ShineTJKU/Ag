# AegisDrive Backend Truth Protocol Set v1

## 后端真实性整改方案与协议冻结规范（PROPOSED）

**文档状态**：PROPOSED — PRE-IMPLEMENTATION / NOT IMPLEMENTED / NOT ACCEPTED  
**用途**：作为 AegisDrive 后端真实性整改、CR/ADR 评审、实现任务拆分、独立验收的规范输入。  
**参考审计基线**：`5e55621f296eee7b8229007ff71e7e792e3378ea`（审计时 HEAD；实施前必须重新记录实际 BASE/HEAD）。  
**来源**：
- `AEGISDRIVE-BACKEND-PRODUCTION-REALITY-AUDIT-20260815`
- `AegisDrive 后端审计 — 根因分析（Root Cause Analysis）`
- `BACKEND-TRUTH-PROTOCOL-SURVEY / AegisDrive 协议层勘察报告`

> **重要声明**：本文件定义的是拟冻结的修复后协议和整改约束，不代表当前仓库已经实现这些规则。任何 `PASS / ACCEPTED / PRODUCTION_VERIFIED` 必须由后续代码、真实运行时、外部依赖、重启与负向测试证据证明。

---

# 0. 决策摘要

协议层勘察已经确认：AegisDrive 当前没有完整的 Backend Truth Protocol Set；六个核心语义域中，Evidence Anchor Finality 与 Vehicle Lifecycle 只有部分定义，Evidence Ingress、Backend Truth、OTA Campaign Lifecycle、Critical Side-Effect Semantics 没有完整统一协议。同时，绝大多数审计发现属于普通实现、接线或部署缺陷，不能用“协议不清楚”掩盖。

本规范将整改拆为三个互不混淆的层次：

1. **协议/语义层**：先定义“什么才算真、谁有权写、状态怎么变化、失败意味着什么”。
2. **工程实现层**：SQL、鉴权、中间件、零地址、占位 hash、RowsAffected、错误吞掉等必须按已冻结协议直接修复，不允许实现 Agent 临场重新定义业务语义。
3. **运行时/部署层**：合约、worker、Cloud API、Redis、MinIO、Settlement 等必须进入权威部署拓扑并通过 REAL_PROCESS / REAL_EXTERNAL / RESTART 验收。

本文件定义以下 6 个协议：

| ID | 名称 | 动作 | 主要职责 |
|---|---|---|---|
| T1 | Anchor Finality | AMEND existing contracts | 什么时候 Evidence 才能称为真正 ANCHORED |
| T2 | Evidence Ingress Authority | AMEND `evidence_integrity_contract` | 谁唯一有权创建正式 evidence_events |
| T3 | Backend Truth Semantics | CREATE NEW | UNKNOWN/UNAVAILABLE/STALE/配置值/权威值如何表达，禁止造真值 |
| T4 | Vehicle Lifecycle | CREATE NEW + narrow legacy contract scope | 注册、绑定、运行可用性分离，不再用一个 ACTIVE 混义 |
| T5 | OTA Campaign Lifecycle | CREATE NEW | Campaign 单一状态机、单一 transition writer、授权状态正交 |
| T6 | Critical Side-Effect Semantics | CREATE NEW | 主操作、Audit、Evidence、Outbox、外部调用失败时如何判定结果 |

此外单独定义：

- **PIA-01 Protocol Implementation Architecture**：`packages/protocol` 单一 Go 实现源 + machine-readable error-code registry + 去除双份 internal/protocol 语义漂移。

---

# 1. 范围与非范围

## 1.1 In Scope

本规范覆盖：

- Vehicle inventory / Gateway Binding 的非 KERI 生命周期语义；
- Evidence ingress、hash 链、batch/anchor finality；
- OTA Campaign 生命周期；
- 后端所有安全相关 API 字段的真实性语义；
- 主业务 mutation 的副作用、事务、Outbox 与失败语义；
- 协议实现的共享包与错误码单一真源；
- 相关 legacy 数据迁移、API 映射、部署门禁、验收等级。

## 1.2 Explicitly Out of Scope

以下由另一工作线负责，本规范不得重新定义：

- KERI cryptographic control semantics；
- KEL validity / fork / recovery；
- Registrar / Registrar Backer；
- KeriControlRegistry；
- EffectiveAuthority；
- RootControlEpoch；
- KERI Recovery final state；
- KERI ↔ Besu dual authorization final semantics。

若本规范中的 Vehicle、OTA、DK、V2X 需要这些上游事实，只能消费其冻结后的 canonical output；在上游未就绪时必须输出 `UNKNOWN / UNAVAILABLE / BLOCKED_BY_EXTERNAL`，不得本地推导。

---

# 2. 规范性语言

本文件采用：

- **MUST / 必须**：违反即协议违约，不能通过验收。
- **MUST NOT / 禁止**：违反即协议违约。
- **SHOULD / 应当**：除非有记录充分理由，否则必须遵守。
- **MAY / 可以**：可选实现。

所有状态、字段和 API 必须区分：

- **业务对象的存储状态**；
- **派生/展示状态**；
- **外部最终性状态**；
- **运行可用性状态**。

不得因为字符串同为 `ACTIVE / PENDING / FAILED` 就认为语义相同。

---

# 3. 全局不变量（Global Invariants）

以下规则适用于 T1–T6：

### GI-01 单一权威写者
一个安全关键 canonical state MUST 有且只有一个 canonical writer/transition owner。多个 HTTP handler 可以存在，但 MUST 进入同一个 command/service。

### GI-02 无权威事实不得补值
无事实 MUST 返回 `UNKNOWN / UNAVAILABLE / null + reason`，MUST NOT 合成 `true / ACTIVE / NORMAL / LOW / now+30d`。

### GI-03 外部最终性必须有 proof
任何链、对象存储、Gateway、Settlement 等外部副作用的最终状态 MUST 有可重放 proof；“调用过”或“拿到 tx hash”不等于完成。

### GI-04 协议状态不得靠 UI 推导
前端 MUST NOT 从 raw field 推导业务 final state，例如 `tx_hash != "" -> ANCHORED`。

### GI-05 关键副作用禁止静默失败
Mandatory audit/evidence/outbox/persistence 失败 MUST 不得被吞；按 T6 返回 FAILED/BLOCKED/PENDING。

### GI-06 CODE != PRODUCTION
存在 handler/service/test 只证明代码存在。最终能力验收必须分别声明：

`CODE / REAL_DB / REAL_PROCESS / REAL_EXTERNAL / RESTART / FAILURE_INJECTION`。

### GI-07 每个安全字段必须可溯源
每个安全相关 API 字段 MUST 能追到：

`producer -> authority -> persistence -> observed_at/freshness -> reason/proof`。

### GI-08 legacy ambiguity fail-closed
旧数据若无法无歧义迁移到新语义，MUST 标记 `UNKNOWN / MIGRATION_REVIEW_REQUIRED / NON_AUTHORITATIVE`，禁止猜测映射。

---

# 4. T1 — Anchor Finality Protocol

## 4.1 规范动作

不新造一套互相竞争的顶层 Anchor 协议，而是：

1. **AMEND `runtime_status_contract`**：收窄并明确 anchor finality 状态与词汇；
2. **AMEND `cloud_api_chain_write_boundary`**：加入链身份、合约存在性、事件与 readback 验证；
3. 定义 canonical proof data model `AnchorFinalityProofV1`；
4. 修订所有 handler/worker/UI 只能消费该 proof 或其 canonical projection。

## 4.2 关键区分

必须把以下两个维度分开：

### Evidence Processing Stage

用于描述 Evidence 在本地处理链中的阶段，例如：

- `SEALED`
- `BATCHED`

### Anchor Finality State

用于描述链上最终性：

```text
NOT_REQUESTED
PENDING
ANCHORED
FAILED
BLOCKED
UNKNOWN
```

`BATCHED` MUST NOT 再与 `ANCHORED` 争用同一个 status 字段。

## 4.3 ANCHORED 唯一判定

`ANCHORED` 仅当以下条件全部成立：

```text
current_chain_identity_verified == true
AND configured_contract_address != ZERO_ADDRESS
AND eth_getCode(configured_contract_address) != 0x
AND deployed_contract_identity matches expected deployment manifest
AND tx.to == configured_contract_address
AND receipt.status == SUCCESS
AND block_number > 0
AND block_hash is known
AND expected contract event exists
AND event payload binds exact evidence/batch digest
AND event chainId == expected chainId
AND event contract == configured contract
AND contract readback confirms exact anchored object/digest
AND proof belongs to current chain instance
```

以下事实单独出现均 **不足以** 判 `ANCHORED`：

- 有 `tx_hash`；
- receipt `status=1`；
- 有 `block_number`；
- RPC 调用成功；
- 交易发往 EOA/无代码地址；
- 历史旧链 receipt 可查询。

## 4.4 Chain Instance Identity

为解决链重建后旧 receipt 被误当当前证明的问题，必须定义：

```text
ChainInstanceIdentityV1 {
  chain_id
  genesis_hash_or_network_identity
  deployment_manifest_digest
  registry_contract_address
  registry_contract_code_hash
  deployment_epoch_or_instance_id
}
```

旧 proof 若：

```text
proof.chain_instance_id != current.chain_instance_id
```

则状态 MUST NOT 继续为当前 `ANCHORED`。可标记：

- `HISTORICAL_PROOF`
- `UNVERIFIABLE_ON_CURRENT_CHAIN`

具体展示词可由 API presentation 层定义，但不能当 current finality。

## 4.5 AnchorFinalityProofV1

```text
AnchorFinalityProofV1 {
  proof_version
  chain_instance_id
  chain_id

  contract_address
  contract_code_hash
  deployment_manifest_digest

  tx_hash
  block_number
  block_hash
  log_index

  subject_type          // EVIDENCE | BATCH
  subject_id
  anchored_digest

  event_signature
  event_payload_digest
  readback_digest

  verified_at
}
```

任何 `ANCHORED` projection MUST 可回溯到 proof。

## 4.6 Canonical Writer

只有正式 `anchor/finality service` 可以把 anchor finality 提升到 `ANCHORED`。

HTTP handler、UI、Evidence query、OTA release handler MUST NOT 直接：

```text
UPDATE ... SET anchor_status='ANCHORED'
```

它们只能：

1. 创建 anchor request；
2. 写 durable outbox；
3. 等 worker 获取 receipt/event/readback；
4. 由 finality service 生成 proof 并投影 ANCHORED。

## 4.7 Failure Semantics

| 情况 | 状态 |
|---|---|
| contract 未配置 | BLOCKED |
| zero address | BLOCKED |
| `eth_getCode=0x` | BLOCKED |
| wrong chain | BLOCKED |
| tx revert | FAILED |
| receipt pending | PENDING |
| event 不存在 | FAILED/BLOCKED（按是否可重试） |
| event digest mismatch | FAILED（security failure） |
| readback mismatch | FAILED（security failure） |
| RPC unavailable | PENDING/UNAVAILABLE，不得 ANCHORED |
| old chain proof | historical only，不得 current ANCHORED |

## 4.8 修复映射

T1 直接约束：

- EV-01：无合约仍 ANCHORED；
- EV-02：零地址；
- EV-04：`chain_connected=true` 类假真值（与 T3 联合）；
- EV-06：占位 hash；
- WG-06：旧链历史 proof 不可复现；
- AnchorRelease 审计时序（与 T6 联合）。

## 4.9 Negative Tests

必须至少覆盖：

1. zero address；
2. address 无代码；
3. wrong code hash；
4. wrong chainId；
5. wrong manifest；
6. receipt revert；
7. receipt success 但无 expected event；
8. event digest mismatch；
9. readback mismatch；
10. old-chain receipt replay；
11. RPC unavailable；
12. tx hash only；
13. block number only；
14. wrong contract event replay。

## 4.10 Acceptance

T1 只有同时满足以下条件才能 PASS：

- REAL_BESU contract deployed；
- contract code existence verified；
- REAL tx + REAL event + REAL readback；
- restart 后 proof 可读取；
- wrong-chain / no-code / wrong-event 等负向测试 fail-closed；
- 无任何生产代码可绕过 finality service 直接写 ANCHORED。

---

# 5. T2 — Evidence Ingress Authority Protocol

## 5.1 规范动作

**AMEND `evidence_integrity_contract`**，新增 Evidence Ingress Authority 章节。

现有 Merkle/hash 算法规则继续保留；本协议不重新发明 hash 算法，只规定谁有权创建 canonical evidence event，以及哪些字段必须由服务端计算。

## 5.2 单一权威入口

唯一 canonical ingress：

```text
EvidenceWriter.PostEvent(...)
```

正式生产模块：

- Vehicle
- Digital Key
- OTA
- V2X
- Governance
- Settlement
- workers/admin handlers

MUST 通过该入口创建正式 Evidence。

## 5.3 EvidenceEventInputV1

调用方可以提供：

```text
EvidenceEventInputV1 {
  operation_id
  domain
  event_type
  subject_type
  subject_id
  actor_ref
  occurred_at
  payload
  idempotency_key
}
```

调用方 MUST NOT 作为权威输入提供：

```text
sequence
prev_hash
payload_hash
event_hash
anchor_status
```

即使 wire message 中历史兼容字段存在，server MUST 重算并忽略/校验 caller 提供的 hash，不能直接信任。

## 5.4 服务端生成规则

```text
canonicalize(payload)
  -> payload_hash
  -> allocate global/domain sequence according to existing evidence contract
  -> load authoritative prev_hash
  -> event_hash
  -> INSERT evidence_events
  -> return canonical EvidenceRecord
```

实际 canonicalization/hash 公式 MUST 复用现有 `evidence_integrity_contract` 与共享 `packages/protocol` 实现。

## 5.5 Canonical Writer Boundary

禁止：

```text
domain service -> INSERT INTO evidence_events
worker -> raw INSERT evidence_events
reputation service -> INSERT empty payload_hash
admin handler -> custom evidence row
```

底层 Evidence repository 的 create/insert 方法 SHOULD 变为 Evidence package 内部能力，其他 package 不得直接依赖。

## 5.6 Idempotency

每个外部/异步 Evidence 生产动作必须有稳定 `idempotency_key`。

重复提交：

- MUST 不产生第二条逻辑 Evidence；
- MUST 返回同一 canonical record 或明确 DUPLICATE 结果；
- MUST 不破坏 sequence/hash chain。

## 5.7 Transaction Coupling

业务 mutation 需要 mandatory evidence 时，必须按 T6：

- 同 DB transaction 创建业务状态 + evidence intent/event；或
- 同事务写 durable evidence outbox，后续由单一 EvidenceWriter 完成。

不得“业务成功 + evidence 写失败静默”。

## 5.8 修复映射

T2 直接约束：

- EV-03：多写路径；
- V2X-F06：reputation 直插空 hash；
- DK-F5/F6/F7：Evidence 缺失/死列（具体业务是否 mandatory 由 T6 action matrix 决定）；
- ingest-worker 信任发送方 hash/seq；
- command/telemetry/v2x worker 的平行写法。

## 5.9 Acceptance

- repository-wide production code search 中，`evidence_events` canonical insert 只剩 Evidence package 单一路径；
- 所有生产 writer 走 PostEvent 或 durable evidence outbox；
- payload_hash 不可为空；
- caller hash tampering 被拒绝或重算；
- idempotency 重放不产生第二条逻辑事件；
- REAL_DB chain continuity test PASS；
- restart 后 chain 可继续。

---

# 6. T3 — Backend Truth Semantics Protocol

## 6.1 规范动作

**CREATE NEW**：`BACKEND_TRUTH_SEMANTICS_V1`。

目标：统一“事实是什么、事实是否可用、事实是否新鲜、事实由谁产生”，杜绝 handler 为了 DTO 完整而合成安全真值。

## 6.2 Truth Model

概念模型：

```text
Fact<T> {
  value
  availability
  freshness
  authority
  reason_code
  source_ref
  observed_at
}
```

不要求所有 API 机械包一层 `Fact<T>` JSON；但所有安全相关字段的语义必须可等价表达。

## 6.3 Availability

```text
AVAILABLE
UNAVAILABLE
UNKNOWN
NOT_APPLICABLE
```

定义：

- `AVAILABLE`：权威来源成功返回该事实；
- `UNAVAILABLE`：已知来源存在，但当前不可访问/依赖不可用；
- `UNKNOWN`：没有足够证据确认值；
- `NOT_APPLICABLE`：该字段对当前对象不适用。

## 6.4 Freshness

```text
CURRENT
STALE
UNKNOWN
```

不得由前端自行用 `Date.now()-updatedAt` 发明 stale 阈值。

任何 `CURRENT` 必须有：

- 正式 domain policy；
- observed_at；
- threshold/version；
- 可测试的 freshness rule。

否则返回 `UNKNOWN`。

## 6.5 Authority Class

```text
AUTHORITATIVE
DERIVED
AGGREGATED
CONFIGURED
UNKNOWN
```

- `AUTHORITATIVE`：来自该语义对象的权威 producer；
- `DERIVED`：由权威状态确定性派生；
- `AGGREGATED`：聚合多个来源；
- `CONFIGURED`：部署/配置元数据，不是 live observation；
- `UNKNOWN`：无法证明来源。

## 6.6 Boolean Truth

严格要求：

```text
KNOWN FALSE != UNKNOWN
```

无数据时：

```text
value = null
availability = UNKNOWN/UNAVAILABLE
```

禁止：

```text
missing -> true
missing -> false
```

除非协议明确规定默认值本身是 authoritative policy，而不是“没有数据”。

## 6.7 禁止合成的安全真值

以下模式全局禁止：

```text
missing -> ACTIVE
missing -> NORMAL
missing -> LOW
missing -> TRUSTED
missing -> chain_confirmed=true
missing -> chain_connected=true
missing expiry -> now + 30 days
missing peer id -> peer-N
blocks -> total_tx
no runtime probe -> PASS
```

## 6.8 Source and Reason

所有安全关键 unknown/unavailable 必须提供 canonical reason，例如：

```text
NO_AUTHORITATIVE_SOURCE
DEPENDENCY_UNAVAILABLE
NO_FINALITY_PROOF
STALE_OBSERVATION
UNMAPPED_IDENTITY
NOT_CONFIGURED
MIGRATION_REVIEW_REQUIRED
```

错误码/ReasonCode 的最终 machine-readable registry 由 PIA-01 管理。

## 6.9 配置值

配置元数据可以展示，但必须标：

```text
authority = CONFIGURED
```

例如部署区域、期望 validator 数量、配置的 contract address，不能伪装成 live runtime result。

## 6.10 修复映射

T3 直接约束：

- DK-F2 `chain_confirmed:true`；
- DK-F3 fake +30d expiry；
- EV-04 `chain_connected:true`；
- EV-05 fake peers / total_tx；
- VEH-F11 runtime self-check；
- VEH-F02 vehicle ACTIVE 的 truth 部分（生命周期本身由 T4）；
- Audit actor 默认 SYSTEM 的“有真实 operator 却不读取”的情况；
- Frontend fake success toast（presentation 层）。

## 6.11 Acceptance

- repository-wide scan 不存在未授权安全 `true/ACTIVE/NORMAL/LOW` fallback；
- known false 与 unknown 有独立测试；
- dependency down 不返回正常/成功真值；
- configured metadata 与 observed live state 可区分；
- F1 前端的 UNKNOWN/UNAVAILABLE 语义可以端到端消费后端真值。

---

# 7. T4 — Vehicle Lifecycle Protocol

## 7.1 规范动作

**CREATE NEW**：`VEHICLE_LIFECYCLE_V1`。

同时：

- AMEND `runtime_status_contract`，移除/收窄 Vehicle inventory 生命周期所有权；
- 保留 Gateway Binding 已有受控语义，但解决 `BOUND` token 反转与 `ACTIVE` 混义；
- 明确本协议不拥有 Identity/EffectiveAuthority。

## 7.2 状态维度必须正交

Vehicle 不再用一个 `status=ACTIVE` 表示多种事实。

至少拆分：

### VehicleInventoryState

```text
REGISTERED
SUSPENDED
DECOMMISSIONED
```

说明：

- `REGISTERED` 仅表示 inventory 中存在正式记录；
- `SUSPENDED` 表示 inventory/业务层停用；
- `DECOMMISSIONED` 表示生命周期结束。

**禁止使用 `ACTIVE` 作为 Vehicle inventory 的 canonical 新语义。**

### GatewayBindingState

规范词汇：

```text
UNBOUND
PENDING_RECEIPT
ACTIVE
FAILED
REVOKED
UNKNOWN
```

其中 `ACTIVE` 仅属于 Gateway Binding 语义，并且必须由受控 binding receipt/finality producer 写入。

Legacy `BOUND` 由于现有契约/代码语义反转，标记 **DEPRECATED_AMBIGUOUS**。

迁移时禁止盲目：

```text
BOUND -> ACTIVE
```

必须根据 receipt/provenance 重分类；不能证明则 `UNKNOWN/MIGRATION_REVIEW_REQUIRED`。

### RuntimeAvailability

```text
AVAILABLE
UNAVAILABLE
UNKNOWN
```

只表示运行状态观测，不表示 inventory、binding 或 identity trust。

## 7.3 Explicit Separation

必须永久成立：

```text
VehicleInventoryState
!= GatewayBindingState
!= RuntimeAvailability
!= IdentityAuthority
!= EffectiveAuthority
```

特别：

```text
REGISTERED != BOUND
REGISTERED != TRUSTED
REGISTERED != EFFECTIVE_ACTIVE
```

## 7.4 Canonical Writers

| 语义 | Canonical Writer |
|---|---|
| VehicleInventoryState | vehicle enrollment/lifecycle service |
| GatewayBindingState | binding command + outbox/finality callback service |
| RuntimeAvailability | runtime observation/projection service |
| Identity/Effective Authority | OUT OF SCOPE / upstream KERI-owned |

Enrollment handler MUST NOT 直接把 binding/authority 写成 ACTIVE。

## 7.5 Legacy Migration

当前 legacy `vehicles.status='ACTIVE'`：

- 只可解释为 legacy inventory-enabled 值；
- MUST NOT 被 authorization/binding/trust consumer 当成权威；
- 新写入路径停止产生 `ACTIVE` inventory token；
- 迁移为 `REGISTERED` 或 `SUSPENDED/DECOMMISSIONED` 必须依据真实业务字段/记录；
- 不可判定则 quarantine/review，不得猜。

## 7.6 API Mapping

Vehicle360/API 必须分别暴露：

```text
inventory_state
binding_state
runtime_availability
identity_state        // upstream/UNKNOWN allowed
```

禁止重新合成：

```text
vehicle.status = ACTIVE
```

作为全局“车辆正常”结论。

## 7.7 修复映射

- VEH-F02 强制 ACTIVE；
- VEH-F08 DDL default ACTIVE；
- BOUND token reversal；
- Vehicle360/overview 对 Vehicle 状态的混义；
- runtime_states writer 缺失属于后续 wiring，不属于协议本身。

## 7.8 Negative Tests

1. registration success + binding pending -> inventory REGISTERED, binding PENDING_RECEIPT；
2. chain unavailable -> inventory 不变，binding 不得 ACTIVE；
3. runtime unavailable -> 不改变 inventory/binding；
4. legacy ACTIVE row 不得授权；
5. ambiguous BOUND row -> UNKNOWN/MIGRATION_REVIEW_REQUIRED；
6. revoked binding -> inventory 可继续 REGISTERED，但 binding REVOKED。

---

# 8. T5 — OTA Campaign Lifecycle Protocol

## 8.1 规范动作

**CREATE NEW**：`OTA_CAMPAIGN_LIFECYCLE_V1`。

同时 AMEND `ota_install_response_contract`，明确其 scope 仅为 install response，不拥有 Campaign 生命周期。

## 8.2 Campaign 与 Authorization 必须分离

### OtaCampaignState

```text
DRAFT
READY
RUNNING
PAUSED
COMPLETED
FAILED
CANCELLED
```

### OtaAuthorizationState

```text
UNKNOWN
PENDING
GRANTED
DENIED
BLOCKED
```

示例：

```text
campaign_state = READY
authorization_state = BLOCKED
```

表示 Campaign 本身准备完成，但安全/密钥/上游授权未满足。

不得为了外部依赖阻塞再造一堆 Campaign state。

## 8.3 Canonical Commands

```text
CreateCampaign
PrepareCampaign
StartCampaign
PauseCampaign
ResumeCampaign
CompleteCampaign
FailCampaign
CancelCampaign
```

所有 HTTP route / worker / admin action MUST 调用同一个 canonical command service。

例如：

```text
POST /start
POST /actions { action: START }
worker-triggered start
```

全部 MUST 进入：

```text
StartCampaign(...)
```

禁止 handler 直接 SQL 修改 campaign status。

## 8.4 Transition Table

| Current | Command | Guard | Next |
|---|---|---|---|
| none | CreateCampaign | valid request | DRAFT |
| DRAFT | PrepareCampaign | metadata/artifact valid | READY |
| READY | StartCampaign | authorization=GRANTED + package/release valid | RUNNING |
| RUNNING | PauseCampaign | allowed by policy | PAUSED |
| PAUSED | ResumeCampaign | authorization=GRANTED | RUNNING |
| RUNNING | CompleteCampaign | all required terminal tasks valid | COMPLETED |
| RUNNING | FailCampaign | terminal execution failure | FAILED |
| DRAFT/READY/PAUSED | CancelCampaign | no irreversible terminal execution | CANCELLED |

非法 transition MUST 返回 `STATE_CONFLICT`，不能 silently coerce。

## 8.5 Legacy Tokens

以下 token 不作为新 canonical campaign state：

```text
STARTED
STARTED_WITH_ERRORS
```

迁移时：

- 不做简单 `STARTED -> RUNNING` 全表替换；
- 必须根据 install task / operation / authorization / timestamps 等证据确定；
- 无法判定则 `MIGRATION_REVIEW_REQUIRED`；
- keygrantsvc、worker、API、前端只认新 canonical enum。

## 8.6 Authorization Guard

`StartCampaign` 必须显式检查：

```text
authorization_state == GRANTED
AND required package/release state valid
AND target selection valid
AND mandatory security prerequisites available
```

如果 KERI/其他上游尚未就绪：

```text
authorization_state = BLOCKED
reason = UPSTREAM_KERI_DEPENDENCY / NOT_READY
```

不得把 Campaign 自己写成假的 RUNNING。

## 8.7 Release Lifecycle Separation

firmware release 的 publication/anchor 状态 MUST 与 campaign execution 状态分离。

禁止：

```text
release.status = ANCHORED
```

覆盖掉原本 `PUBLISHED` 等业务生命周期并导致不可恢复。

应使用独立：

```text
release_lifecycle_state
anchor_finality_state
```

## 8.8 修复映射

- OTA-F04 双状态机；
- STARTED/RUNNING keygrant 死锁；
- firmware_releases 双生命周期覆盖；
- ota_access_grants revoke 缺失应归授权子模型实现；
- FROZEN/summary/close 等 task state 冲突需按对象分层清理。

## 8.9 Acceptance

- 全仓只有一个 Campaign transition service；
- 任何 route/worker 不直接写 campaign state；
- STARTED/RUNNING 不再并存；
- StartCampaign 在 authorization BLOCKED 时 fail-closed；
- REAL_DB 多 transition + restart；
- 并发 start 幂等/冲突测试；
- F4 前端只消费 canonical campaign state。

---

# 9. T6 — Critical Side-Effect Semantics Protocol

## 9.1 规范动作

**CREATE NEW**：`CRITICAL_SIDE_EFFECT_SEMANTICS_V1`。

目标：统一“请求成功到底意味着什么”，禁止业务状态、Audit、Evidence、Outbox、外部副作用之间出现静默部分成功。

## 9.2 Side-Effect Classes

### Class A — TRANSACTIONAL_MANDATORY

安全治理 mutation 的本地 mandatory effects，例如：

- primary business mutation；
- Operation 创建/状态变化；
- mandatory audit intent/record；
- mandatory evidence event/intent；
- durable outbox intent。

这些 effect MUST：

- 在同一个 DB transaction 原子提交；或
- 在同一 transaction 中写 durable outbox/intents，保证后续可恢复。

任一 mandatory local write 失败：

```text
ROLLBACK
result = FAILED
```

禁止：

```text
business mutation committed
+ mandatory evidence failed
+ HTTP success
```

### Class B — DURABLE_EXTERNAL

外部副作用：

- Besu transaction；
- MinIO/object storage final operation；
- Gateway/device execution；
- Settlement downstream；
- 其他跨进程服务。

不得把外部网络调用硬塞进长 DB transaction。

标准模式：

```text
DB transaction:
  local state = PENDING_EXTERNAL
  durable outbox = persisted
COMMIT
  -> worker
  -> external action
  -> receipt/readback/proof
  -> terminal state
```

在 external finality 完成前 MUST NOT 提前宣称：

- `ANCHORED`
- `ACTIVE`
- `COMPLETED`
- `SETTLED`
- `EXECUTED`

### Class C — BEST_EFFORT_OBSERVABILITY

只有非权威 observability 可以 best-effort：

- metrics；
- debug log；
- non-authoritative telemetry。

失败 MAY 不改变主业务结果，但 MUST 产生可观测告警/metric，不能完全静默。

## 9.3 Canonical Business Result

所有 governed mutation 的语义结果：

```text
APPLIED
PENDING
BLOCKED
FAILED
```

定义：

- `APPLIED`：当前阶段所有 mandatory local effects 已完成；若该操作要求外部最终性，则只有终态 proof 完成后才可返回业务终态；
- `PENDING`：本地 durable intent 已提交，等待 external finality；
- `BLOCKED`：前置条件或 mandatory authority/evidence 当前不可满足；
- `FAILED`：执行失败或 security verification 失败。

HTTP status MUST 与 canonical error/result registry 映射，禁止“HTTP 200 = 业务成功”的隐式假设。

## 9.4 RowsAffected Rule

对于期望修改已存在对象的 mutation：

```text
RowsAffected == 0
```

MUST NOT silent success。

必须分类：

- NOT_FOUND；
- STATE_CONFLICT；
- ALREADY_APPLIED（仅有明确幂等语义时）；
- FAILED。

## 9.5 Audit Semantics

有已认证 operator 的 mutation：

- actor MUST 来自认证上下文；
- 禁止默认 `SYSTEM` 覆盖真实 actor；
- system/worker action 必须明确 `actor_type=SYSTEM/WORKER` + producer identity。

Audit 的 mandatory 等级由 action matrix 决定；安全治理 mutation 默认 mandatory。

## 9.6 Evidence Semantics

对于协议要求 mandatory Evidence 的 action：

- Evidence write/intent 必须与 business mutation 同事务；
- EvidenceService nil/unavailable 不得返回 `EVIDENCED`；
- Evidence failure 不得静默。

## 9.7 Outbox Semantics

任何需要外部最终性的 action MUST 使用 durable outbox 或等价可恢复机制。

Outbox state 至少可区分：

```text
PENDING
PROCESSING
SUCCEEDED
FAILED_RETRYABLE
FAILED_TERMINAL
```

具体既有枚举可复用，但必须表达等价语义。

## 9.8 Action Matrix（最低要求）

实施 CR 时必须为以下动作填表：

| Action | Primary Mutation | Audit | Evidence | Outbox | External | Expected Result Before External Finality |
|---|---|---|---|---|---|---|
| Vehicle Register | mandatory | mandatory | policy-defined | binding if needed | optional | APPLIED/PENDING |
| Gateway Bind | mandatory | mandatory | mandatory if governed | mandatory | Besu | PENDING |
| DK Grant/Revoke | mandatory | mandatory | mandatory | domain-dependent | optional | APPLIED/PENDING |
| OTA Campaign Start | mandatory | mandatory | policy-defined | if external dispatch | Gateway/worker | PENDING/RUNNING only after guard |
| Evidence Ingest | mandatory | operation-linked | self | none | none | APPLIED |
| Evidence Anchor | request mandatory | mandatory | existing evidence | mandatory | Besu | PENDING |
| Governance Grant | mandatory | mandatory | policy-defined | mandatory | Besu | PENDING |
| Settlement | mandatory | mandatory | mandatory | downstream if needed | worker/Besu | PENDING/APPLIED |

## 9.9 修复映射

- EV-04 吞错；
- EV-08 部分副作用；
- OTA-F05 链尝试前写 anchored audit；
- OTA-F08 审计失败被吞；
- OTA-F09 nil EvidenceService 仍返回 EVIDENCED；
- V2X-F07 evidence failure swallowed；
- DK-F8 RowsAffected 不检查。

## 9.10 Acceptance

- mandatory failure 无 silent success；
- external down -> PENDING/BLOCKED/FAILED，不得 final success；
- restart 后 outbox 可恢复；
- duplicate worker delivery 幂等；
- audit/evidence actor/provenance 正确；
- failure injection 覆盖 DB、Evidence、Outbox、Besu、MinIO、Gateway。

---

# 10. PIA-01 — Protocol Implementation Architecture

## 10.1 目标

解决：

- `cloud-api-go/internal/protocol` 与 `cloud-workers-go/internal/protocol` 双份实现；
- `states.go` 已分叉；
- `errors.go` 漂移；
- 三套错误码词汇；
- canonical package 引用不存在的 registry 文件。

## 10.2 单一共享 Go 包

创建/收敛：

```text
packages/protocol/
```

作为以下原语的唯一 Go 实现源：

```text
canonical_json
evidence_hash
merkle
signature
fingerprint
shared protocol states where truly cross-process
protocol validation helpers
```

`packages/canonical/` 继续保留其已有 CBOR/OperationState 等职责；不能为了“统一”强行把两者混成一个万能包。

## 10.3 迁移策略

1. 把语义完全相同的 internal/protocol 实现抽到 `packages/protocol`；
2. cloud-api/cloud-workers 先通过 import/alias 迁移；
3. 运行 parity tests；
4. 删除副本；
5. CI 禁止重新出现同名复制实现。

## 10.4 Error Code Registry

建立 machine-readable 单一源，例如：

```text
docs/protocols/registries/error_codes.yaml
```

字段至少：

```text
code
name
category
http_mapping
retryable
default_message
owner
introduced_version
deprecated
```

由 registry 生成/校验：

```text
packages/protocol/errorcodes_gen.go
```

禁止继续手写维护三套不同词汇表。

## 10.5 State Registry Rule

只有真正跨进程且语义相同的 enum 才进入 shared protocol。

禁止把：

- Vehicle ACTIVE；
- Binding ACTIVE；
- Governance ACTIVE；
- KERI ACTIVE；

因为 token 一样就放入一个 shared `Status` enum。

状态必须以对象命名：

```text
GatewayBindingState
OtaCampaignState
AnchorFinalityState
...
```

## 10.6 Acceptance

- 两份 internal/protocol 不再维护重复 canonical implementation；
- error code 只有一个 machine-readable registry；
- generated/compiled constants 与 docs 一致；
- parity/golden tests PASS；
- no semantic drift CI check PASS。

---

# 11. 纯实现缺陷：禁止借机改协议

以下属于 **IMPLEMENTATION_DEFECT_ONLY 或主要为工程实现缺陷**，在上述协议冻结后直接修，禁止实现 Agent 再发明业务语义。

## 11.1 DK-F1 SQL 1054

修复：

- query 字段与 live/repo schema 一致；
- `queryMaps` 不得吞 SQL error；
- REAL_DB 插入非空 lease fixture；
- status API 必须读取真实 lease；
- restart/new connection readback；
- schema rename 进入 migration/contract test。

## 11.2 EV-02 Zero Address

修复：

- 从权威 deployment config/manifest 解析真实 registry address；
- ZERO_ADDRESS 在 request 前直接 BLOCKED；
- 按 T1 继续 code/event/readback 验证。

## 11.3 EV-06 Placeholder Hashes

修复：

- gatewayIDHash/policyHash/signatureHash 必须来自真实 canonical material；
- 无法获得材料 -> BLOCKED；
- 禁止 64-zero placeholder 通过“格式合法”检查。

## 11.4 OTA-F02 未鉴权 Mutation

逐路由：

- `bind-target`：若为正式业务，JWT/GatewaySignature + RBAC + Audit；
- `release-proposals`：若为正式 OEM 业务，Auth + RBAC + Audit；
- `execute-sim`：若为模拟/实验能力，从 production Cloud API router 下线/隔离到 local test boundary；不能只补 JWT 后继续宣称正式能力。

同时新增全路由鉴权矩阵测试：

- 所有 mutation 必须 Auth；
- 敏感读必须 RequirePermission；
- 注释不得替代中间件事实。

## 11.5 DK-F2 / DK-F3 假字段

- 删除 hard-coded `chain_confirmed:true`；
- 无 finality proof -> UNKNOWN/PENDING；
- 缺 `valid_until` -> null/UNKNOWN；
- 禁止 now+30d。

## 11.6 V2X-F01 MARK_RISK

二选一：

1. 真 mutation：同事务修改 canonical risk state + Audit + required Evidence；或
2. 如果只是 annotation，重命名/改契约，不得叫 MARK_RISK mutation。

## 11.7 GOV-AUTHZ

- `/auth/users|roles|permissions` 加相应管理/读权限；
- 17 个敏感读端点按 fleet/governance/audit/system 权限补 RBAC；
- JWT revoke 改 durable DB/Redis，不得重启失效；
- permissioning API 要么真实 RPC + Auth，要么删除 fake success。

## 11.8 Migration Drift

`live max=104 vs repo=102` 不能“补一个差不多”的 103/104。

必须：

1. 导出 live migration inventory/checksum；
2. 找出 103/104、60-63 来源；
3. 对比 schema diff；
4. 决定：纳入 repo、重新编号、或重建测试 DB；
5. 形成 migration provenance evidence；
6. release gate 校验 DB migration chain == repository chain。

---

# 12. Runtime / Deployment 修复

协议和代码修好后，以下能力仍不能自动判完成。

## 12.1 单一权威部署拓扑

必须决定唯一 release topology，避免多个 compose 各自代表“最终版”。

权威拓扑必须明确：

```text
Cloud API
Gateway/API boundary
MySQL
Redis (if required)
MinIO
Besu validators
Anchor/Outbox workers
Settlement worker
Projection worker
OTA/DK/V2X workers that are actually product-required
```

不部署的组件必须标 `NOT_DEPLOYED/PLANNED`，不得仍在 capabilities 中写 completed。

## 12.2 Chain Reset Gate

链重建必须原子执行：

```text
reset/new chain
-> deploy required contracts
-> generate signed/hashed deployment manifest
-> verify eth_getCode
-> verify chain identity
-> publish runtime config
-> only then start anchor/governance workers
```

任何一步失败：服务启动/anchor worker MUST fail closed。

## 12.3 Settlement

不碰 KERI 反向治理，本阶段只完成当前业务 Settlement runtime：

```text
finalized eligible input
-> settlement worker
-> settlement_record
-> audit/evidence
-> terminal business result
-> restart/readback
```

若上游 Anchor finality 未就绪：Settlement 应 BLOCKED/PENDING，而不是假 SETTLED。

## 12.4 MinIO

OTA upload runtime acceptance 必须证明：

```text
API upload
-> real object Put
-> object exists
-> digest readback matches
-> DB metadata matches
-> restart/new process can retrieve
```

bucket 存在但 0 对象不算 OTA upload verified。

---

# 13. 数据迁移与兼容规则

## 13.1 No Blind Rewrite

以下 legacy token 不能直接批量猜映射：

- Vehicle `ACTIVE`；
- Binding `BOUND`；
- OTA `STARTED / STARTED_WITH_ERRORS`；
- Evidence 即席 anchor_status；
- 任何旧链 ANCHORED 记录。

## 13.2 Migration Classifier

迁移工具必须为每条记录输出：

```text
SOURCE_STATE
TARGET_STATE
PROVENANCE
CLASSIFICATION_REASON
CONFIDENCE = PROVEN | AMBIGUOUS
```

只有 `PROVEN` 自动迁移。

`AMBIGUOUS`：

```text
UNKNOWN / MIGRATION_REVIEW_REQUIRED
```

## 13.3 Historical Evidence Preservation

旧数据不得删除来制造一致性。必须先 evidence capture，再 quarantine/deprecate。

---

# 14. API / CPDL 规则

## 14.1 CPDL 不拥有安全真值

CPDL 只聚合已确定语义，不自行决定：

- ANCHORED；
- Vehicle trusted；
- OTA authorized；
- KERI Effective Authority。

## 14.2 Vehicle360

未来 Vehicle360 至少分字段：

```text
vehicle.inventory_state
binding.state
runtime.availability
identity.*       // upstream / UNKNOWN allowed
digital_key.*
ota.*
v2x.*
evidence.*
operations.*
```

缺块返回 UNKNOWN/NOT_AVAILABLE，不得填“正常”。

## 14.3 Frontend Contract

F1 现有：

- UNKNOWN；
- UNAVAILABLE；
- STALE；
- no KERI inference；
- tx_hash != ANCHORED；

必须继续保留。

---

# 15. CR / ADR 建议

以下仅为治理建议，具体编号由仓库 registry 分配，禁止预占已有编号。

## CR-A — Anchor Finality Contract Amendment

Scope：T1。  
涉及：runtime status、chain write boundary、anchor worker、evidence handler、deployment manifest。  

## CR-B — Evidence Ingress Authority Amendment

Scope：T2。  
涉及：evidence integrity contract、EvidenceWriter、ingest/reputation/workers。  

## CR-C — Backend Truth Semantics

Scope：T3。  
新建跨域 truth protocol。

## CR-D — Vehicle Lifecycle Separation

Scope：T4。  
新建 Vehicle lifecycle + 收窄 runtime contract。

## CR-E — OTA Campaign Lifecycle

Scope：T5。  
新建 campaign protocol + install-response scope clarification。

## CR-F — Critical Side-Effect Semantics

Scope：T6。  
新建 cross-domain side-effect/failure protocol。

## ADR-PIA — Protocol Shared Implementation

决定：`packages/protocol` 单一 Go 实现源、error code registry、生成/校验机制。

这些 CR/ADR 在实现前必须经过独立 pre-implementation audit，确认：

- 无重叠 authority；
- 无循环状态；
- 无两个 canonical writer；
- legacy migration 可执行；
- 不侵入 KERI 工作线。

---

# 16. 实施任务拆分

## Wave 0 — Protocol Freeze

### PF-01 T1 Anchor Finality
### PF-02 T2 Evidence Ingress
### PF-03 T3 Backend Truth
### PF-04 T4 Vehicle Lifecycle
### PF-05 T5 OTA Campaign
### PF-06 T6 Side-Effect
### PF-07 PIA-01 Shared Protocol Architecture

输出：协议文档、状态图、transition table、writer matrix、negative-test matrix、migration plan。

**Wave 0 禁止生产代码修复。**

---

## Wave 1 — P0 Security / Truth Bugs

可并行：

### W1-A Auth/RBAC
- OTA-F02
- GOV-AUTHZ
- JWT revoke persistence

### W1-B Simple Truth Bugs
- DK-F1
- DK-F2/F3
- EV-02
- EV-06
- DK-F8
- MARK_RISK

### W1-C Chain Deployment Foundation
- required contracts deploy
- chain instance identity
- manifest
- startup gate

### W1-D Migration Provenance
- 103/104, 60-63 provenance
- schema drift resolution

---

## Wave 2 — Canonical Path Remediation

### W2-A Evidence Single Writer
迁移所有生产 writer 到 EvidenceWriter。

### W2-B Anchor Finality Implementation
real contract/event/readback/proof。

### W2-C Vehicle Lifecycle
停止 inventory ACTIVE 混义，binding/runtime 分离。

### W2-D OTA Lifecycle
统一 StartCampaign、迁移 token、修 keygrant deadlock。

### W2-E Side-Effect/Error Discipline
统一 transaction/outbox/audit/evidence failure handling。

### W2-F Protocol Package Unification
移除 internal/protocol 双份语义与错误码漂移。

---

## Wave 3 — Runtime Wiring

- Cloud API
- required workers
- Redis
- MinIO
- Besu contracts
- Anchor worker
- Settlement worker
- Projection/runtime writers

所有能力在 `capabilities`/release status 中按真实部署标注。

---

## Wave 4 — Runtime Acceptance

真实运行：

```text
Vehicle register/read/bind
DK grant/revoke/status
OTA upload/campaign/start
V2X candidate/decision/risk
Evidence PostEvent
Evidence batch
REAL Besu anchor
Settlement
Governance grant
restart/readback
failure injection
```

---

# 17. 验收等级模型

每个 capability 必须有独立列：

| Level | 含义 |
|---|---|
| CODE | 代码/路由/服务存在 |
| REAL_DB | 对真实 MySQL 做行为读写验证 |
| REAL_PROCESS | 正式进程/容器运行路径验证 |
| REAL_EXTERNAL | MinIO/Besu/Gateway 等真实外部依赖验证 |
| RESTART | 重启后状态/幂等/恢复验证 |
| FAILURE_INJECTION | dependency/error path fail-closed 验证 |

禁止把六列合并成一个 `PASS`。

---

# 18. 协议级最终验收矩阵

## T1 Anchor Finality

- [ ] no-contract -> BLOCKED
- [ ] zero-address -> BLOCKED
- [ ] wrong-chain -> BLOCKED
- [ ] tx revert -> FAILED
- [ ] receipt success/no event -> not ANCHORED
- [ ] wrong digest -> FAILED
- [ ] readback mismatch -> FAILED
- [ ] old-chain receipt -> historical only
- [ ] real contract/event/readback -> ANCHORED
- [ ] restart proof readback

## T2 Evidence Ingress

- [ ] single writer only
- [ ] server recomputes hash
- [ ] no empty payload_hash
- [ ] no direct domain insert
- [ ] idempotent replay
- [ ] restart chain continuity

## T3 Backend Truth

- [ ] missing != false
- [ ] missing != true
- [ ] missing != ACTIVE/NORMAL
- [ ] no fake expiry
- [ ] configured != observed
- [ ] unavailable dependency surfaced honestly

## T4 Vehicle Lifecycle

- [ ] registration != binding
- [ ] binding != runtime
- [ ] inventory state not used as trust authority
- [ ] legacy ACTIVE non-authoritative for auth
- [ ] BOUND ambiguity migration fail-closed

## T5 OTA Campaign

- [ ] one transition service
- [ ] no STARTED/RUNNING split
- [ ] authorization orthogonal
- [ ] invalid transition rejected
- [ ] upstream blocked -> not RUNNING
- [ ] restart state valid

## T6 Side-Effect

- [ ] mandatory local write atomic
- [ ] external finality uses durable outbox
- [ ] pending is not final success
- [ ] RowsAffected zero not silent
- [ ] evidence/audit failure not swallowed
- [ ] restart worker retry/idempotency

## PIA-01

- [ ] shared package single source
- [ ] one error registry
- [ ] generated/validated constants
- [ ] duplicate code removed
- [ ] parity/golden tests

---

# 19. 产品解锁条件

## F2 Vehicle Center FULL RELEASE

至少：

- T3/T4 implemented；
- Vehicle360 字段有真实 source/UNKNOWN；
- identity 继续遵守 upstream KERI boundary；
- runtime read path verified。

## F3 Activity + Evidence FULL RELEASE

至少：

- T1/T2/T6 implemented；
- Evidence read/hash/anchor proof 可追溯；
- 不再展示 fake chain_connected/ANCHORED；
- Settlement 若展示终态必须 REAL_PROCESS verified。

## F4 OTA FULL RELEASE

至少：

- OTA unauth routes closed；
- T3/T5/T6 implemented；
- REAL MinIO upload；
- campaign transition real DB/process；
- permit 上游依赖诚实 BLOCKED/AVAILABLE。

## F5 Overview FULL RELEASE

至少：

- T3 implemented；
- chain/validator/contract health 全为真实探测或 NOT_CONFIGURED/UNKNOWN；
- DK status query repaired；
- Settlement/Anchor 不得用 code existence 代替 runtime proof。

---

# 20. 禁止事项

实施 Agent 禁止：

1. 为了快速 PASS 修改协议含义；
2. 用 seed/mock 填充 live DB 制造 runtime proof；
3. 以 tx hash / receipt success 代替 finality proof；
4. 对 ambiguous legacy state 做盲目批量映射；
5. 继续新增新的 `ACTIVE/PENDING/FAILED` 通用 enum；
6. 直接修改 KERI/EffectiveAuthority/RootControlEpoch；
7. 修完自己的代码后自己把任务直接宣称 ACCEPTED；
8. 把 unit/integration PASS 写成 REAL_EXTERNAL PASS；
9. 遇到 external unavailable 自动 fallback fake success；
10. 为了页面好看补假字段。

---

# 21. 最终 Definition of Done

只有当以下条件全部满足，才能把本轮后端真实性整改标记为完成：

```text
T1-T6 protocol freeze accepted
AND PIA-01 accepted
AND protocol-driven implementation complete
AND pure implementation defects remediated
AND auth/RBAC matrix accepted
AND migration provenance reconciled
AND authoritative runtime topology running
AND real Besu contracts deployed
AND real MinIO flow verified
AND required workers deployed
AND Settlement runtime verified or explicitly NOT_DEPLOYED/BLOCKED
AND restart verified
AND failure injection verified
AND independent final audit finds no fake ACTIVE/ANCHORED/SUCCESS path
```

最终报告不得只写 `PASS`，必须输出：

```text
CODE =
REAL_DB =
REAL_PROCESS =
REAL_EXTERNAL =
RESTART =
FAILURE_INJECTION =

ANCHOR FINALITY =
EVIDENCE INGRESS =
BACKEND TRUTH =
VEHICLE LIFECYCLE =
OTA CAMPAIGN =
SIDE EFFECT SEMANTICS =
PROTOCOL IMPLEMENTATION ARCHITECTURE =

KERI MODIFIED = NO

FINAL VERDICT =
```

允许最终 verdict：

```text
BACKEND_TRUTH_PROTOCOL_ACCEPTED
BACKEND_PRODUCT_READY_WITH_GAPS
BACKEND_PRODUCT_READY
BLOCKED
FAILED
```

具体项目级 Product Ready 仍需结合非本规范范围能力判断。

---

# 22. 实施前最后检查

任何 Agent 开始生产代码前必须先回答：

1. 此 finding 属于哪一个 protocol？
2. protocol 是否已经冻结？
3. 谁是 canonical writer？
4. 需要修改的是语义、代码、接线还是部署？
5. 有没有第二个 writer/第二套 enum？
6. 缺数据时返回什么？
7. 外部依赖失败时返回什么？
8. restart 后如何证明？
9. 真实外部依赖如何验收？
10. 是否误触 KERI 工作线？

如果无法回答，任务不得直接进入实现。

---

# 23. 建议的下一步

第一步不是直接修 52 个 bug，而是：

```text
BACKEND-TRUTH-PROTOCOL-FREEZE
  -> T1
  -> T2
  -> T3
  -> T4
  -> T5
  -> T6
  -> PIA-01 ADR
```

随后进行一次独立只读 pre-implementation audit。

只有协议冻结通过后，才按 Wave 1–4 执行代码、部署和运行时整改。

---

**END OF PROPOSED SPECIFICATION**
