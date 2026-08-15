# AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 — BINDING

```text
STATUS            = BINDING
VERSION           = V1
OWNER_ADJUDICATION = 2026-08-15（19/19 决策卡拍板，PENDING=0）
AUDIT_HEAD        = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BASELINE_COMMIT   = fdf9dc3a（治理基线：CR-009..015 + ADR-013 受控）
GENERATED         = 2026-08-15
EFFECTIVE         = IMMEDIATELY
```

> 本表是 AegisDrive 后端唯一治理事实源。任何 Agent 想改动表中任一对象的语义/写者/状态/协议，
> 必须先查本表并按 `CHANGE_CONTROL` 走流程。**规则怎么定已结束**；后面只允许按本表实现与验收，
> 禁止口头换定义。表内每个对象的 `IMPLEMENTATION_STATE` 如实反映当前实现现状，禁止冒充已实现。

---

## §0 十二条铁律（Owner 预声明，全部冻结）

```text
1.  ONE FACT → ONE AUTHORITY
2.  ONE AUTHORITATIVE OBJECT → ONE CANONICAL SEMANTIC WRITER
3.  ONE LIFECYCLE → ONE TRANSITION OWNER
4.  UNKNOWN MUST NOT BE SYNTHESIZED INTO SUCCESS
5.  HTTP 200 != BUSINESS SUCCESS
6.  TX HASH != ANCHORED
7.  CODE EXISTS != DEPLOYED != VERIFIED
8.  FRONTEND / CPDL MUST NOT REDEFINE BACKEND AUTHORITY
9.  UPSTREAM-OWNED FACT MUST NOT BE REDEFINED DOWNSTREAM
10. SAME ID + DIFFERENT CONTENT = GOVERNANCE CONFLICT
11. CHANGE OF FROZEN SEMANTICS REQUIRES CR/ADR
12. HISTORICAL EVIDENCE MUST NOT BE REWRITTEN TO LOOK CANONICAL
```

## §1 IMPLEMENTATION_STATE 词汇（每个对象必填，禁止冒充）

```text
NOT_REMEDIATED                     # 现状与冻结规则不符，尚未修复
REMEDIATED_CANDIDATE_NOT_INTEGRATED # 已有修复候选（如 Wave-A 分支），未合入 canonical HEAD
INTEGRATED_NOT_VALIDATED            # 已合入，未通过验收
VALIDATED                           # 已通过对应验收层级
ACCEPTED                            # 独立审计通过 + 证据完整 + 受控提交
BLOCKED_BY_RUNTIME                  # 规则已冻结，但运行时依赖缺失（如未部署 worker）
BLOCKED_BY_UPSTREAM                 # 规则已冻结，依赖上游（KERI）未就绪
```

---

## §2 Owner 决策卡注册表（19/19 冻结，约束原文）

### CARD-01 — A+ — A_WITH_FINALITY_PROOF_CONSTRAINTS（Evidence ANCHORED）

`ANCHORED` iff：

```text
chain identity is verified
AND configured contract address != zero
AND expected contract code/deployment identity is verified
AND tx.to == expected contract
AND receipt.status == success
AND block_number > 0
AND expected event/log exists
AND event binds the exact evidence/batch digest
AND finality proof belongs to the current chain instance
AND, if the contract exposes authoritative state, readback matches
```

纯 event/stateless 合约不强求 readback，用事件+digest+contract identity 证明替代。
交易已发送只能进入 `ANCHOR_PENDING/ANCHORING` 前最终性状态；**禁止新造假 ANCHORED**。
`TX HASH != ANCHORED`（铁律 #6）。实现现状：无 code guard + handler bypass（NOT_REMEDIATED）。

### CARD-02 — A+ — A_WITH_CR011_FROZEN_CONSTRAINTS（Evidence 单一写口）

```text
Canonical writer = EvidenceWriter.PostEvent（唯一语义写口）
SequenceScope    = GLOBAL
Concurrency      = Transactional Global Chain Head
atomic boundary  = read/lock head + allocate sequence + bind prev_hash
                   + calculate hashes + insert event + advance head
Idempotency      = producer identity + idempotency_key + logical request digest
STRICT           = caller supplied sequence/hash/evidence_id/anchor_status → REJECT
Historical noncanonical evidence → PRESERVE（never fabricate canonicality）
```

其它服务可调用 PostEvent，但不能成为新的 canonical writer。现状：≥8 写路径（NOT_REMEDIATED）。

### CARD-03 — A* — A_WITH_SEPARATED_LIFECYCLES（Vehicle/Binding）

```text
VehicleRegistrationState = REGISTERED / SUSPENDED / DECOMMISSIONED
GatewayBindingState      = UNBOUND / PENDING / BOUND / FAILED / REVOKED / UNKNOWN
VehicleAvailability      = AVAILABLE / UNAVAILABLE / UNKNOWN

铁律：REGISTERED != BOUND != AVAILABLE != AUTHORIZED
Receipt/finality 驱动 binding/chain registration，不是车辆库存注册。
vehicles.status 禁止被 fleet 当“在线”，更禁止当授权依据。
DDL 禁止 DEFAULT ACTIVE 类成功默认值；初始状态由 canonical lifecycle service 显式写入。
```

现状：vehicles.status 5 写路径、binding 6 写路径、强制 ACTIVE（NOT_REMEDIATED）。

### CARD-04 — A+ — A_WITH_CANONICAL_CAMPAIGN_ENUM（OTA Campaign）

```text
OtaCampaignState      = DRAFT / READY / RUNNING / PAUSED / COMPLETED / FAILED / CANCELLED
OtaAuthorizationState = UNKNOWN / PENDING / GRANTED / DENIED / BLOCKED   （正交维度）
不再有 canonical STARTED。
START: READY + Authorization=GRANTED → RUNNING
/start、/actions START、worker 必须调用同一个 transition service。
Key grant 在 READY/PAUSED 等授权准备阶段产生（不得要求先进 RUNNING，避免循环依赖）。
历史 STARTED/RUNNING 旧值迁移必须基于上下文，禁止无脑批量替换。
```

现状：双状态机 + key-grant 403（NOT_REMEDIATED）。

### CARD-05 — A+B — A_PLUS_B_DERIVED_CONTROL_CACHE（Effective Authority / control_states）

```text
KEL/KERI          = cryptographic authority（根权威）
control_states    = DERIVED CACHE，never root authority
console / CPDL    = consumer only

EffectiveAuthorityStatus → Platform Control & Semantic Layer
CryptographicControlStatus → KERI workline
GovernanceFinalityStatus   → Besu governance

control_states.ACTIVE != EffectiveAuthority.ACTIVE
普通 Console 读取不要求每 GET 同步调 verifier，但必须有 provenance/freshness；
过期或无法确认 → UNKNOWN/STALE。
业务授权路径必须用 canonical control/authorization gate，禁止读 Console projection 授权。
```

现状：console.go:151-161 有行即标 AUTHORITATIVE（NOT_REMEDIATED）。

### CARD-06 — A — A_WITH_DERIVED_HEALTH_EXCEPTION（Chain truth 字段）

```text
chain_connected → actual RPC observation
chain_confirmed → exact verifiable chain proof
contract deployed → manifest + runtime code identity
peer identity    → actual RPC source
valid_until absent → absent/UNKNOWN（never now()+30d）

HealthMatrix 可聚合，但必须 authority=DERIVED + source_ref + freshness；不得自称链上权威事实。
```

现状：vehicle.go:917/924、chain.go:21-23/113-118、healthmatrixsvc:267 硬编码/编造（NOT_REMEDIATED）。

### CARD-07 — A+ — A_WITH_GLOBAL_MIGRATION_REGISTRY（Migration）

```text
仓库级 migration registry：version / owner / canonical path / canonical commit / checksum / dependencies / status
规则：same version + different checksum = HARD GOVERNANCE CONFLICT
     applied migration = immutable
     version allocation = central registry only
     parallel branch cannot self-allocate reserved ID

60-63   = RESERVED / DO NOT REUSE（live DB 未复测前保留 provenance warning，但不可重新占用）
103-108 = OWNER=KERI_WORKLINE，STATUS=CANONICAL_NOT_FROZEN
          由 KERI 线给出唯一 path/commit/checksum/order/superseded variants
109     = OWNER=BACKEND / Wave-A
后续新号一律从中央 registry 分配。
```

现状：无 registry、无 checksum 跟踪（NOT_REMEDIATED；KERI 侧 BLOCKED_BY_UPSTREAM）。

### CARD-08 — A* — A_WITH_RELEASE_GATE_SEPARATION（Settlement）

```text
OWNER = Settlement Domain
CANONICAL WRITER = settlement worker
OTHER WRITERS = forbidden

BLOCKS_GOVERNANCE_FREEZE = NO
BLOCKS_RUNTIME_RELEASE = YES

12 态 vs DB 持久态最终 vocabulary：CHANGE_CONTROL = CR_REQUIRED；CAPABILITY = NOT_RELEASED
在 dedicated settlement contract 收口前不得宣布生产可用。
```

现状：compose 定义存在（infra/docker/docker-compose.aegisdrive-final.yml:282），部署未复测（BLOCKED_BY_RUNTIME）。

### CARD-09 — A+ — A_WITH_TRACKED_DOC_AUTHORITY（治理资产）→ CLOSED

```text
Tracked CR/ADR body = governance authority
README registry     = DERIVED INDEX
untracked proposal  = NO GOVERNANCE EFFECT

自动一致性门：CR body status vs registry status；不一致即 REGISTRY_DRIFT；README 无权反过来授权 CR。
```

现状：fdf9dc3a 已受控（CLOSED）。

### CARD-10 — A（RBAC 敏感读，deny-by-default）

```text
/auth/users|roles|permissions → user:manage
fleet / gateway runtime       → fleet:read
runtime/deployment/panorama/
operations/health-matrix      → governance:read
reports                       → audit:read

默认：sensitive read = DENY unless mapped permission；admin = permissions superset；admin != bypass
Wave-A 实现记录为 REMEDIATED_CANDIDATE_NOT_INTEGRATED（避免修第二遍）。
```

### CARD-11 — A（OTA mutation 鉴权）

```text
bind-target / release-proposals → Auth + ota:manage
execute-sim                     → NO PRODUCTION ROUTE（test/internal only）
```

现状：三条路由仍在鉴权边界外（canonical 分支未合入 → REMEDIATED_CANDIDATE_NOT_INTEGRATED）。

### CARD-12 — A* — A_WITH_NO_DUPLICATE_EVIDENCE_TRUTH（DK truth）

```text
chain_confirmed MUST identify: which object / which tx/finality proof / which chain instance / which contract
无完整 proof → UNKNOWN / UNAVAILABLE（不是 false 也不是 true）
digital_key_grants.evidence_id = allowed as reference
digital_key_grants.anchor_status = NOT an independent authority（Evidence 最终性必须从 Evidence 域查询/投影，
                                   禁止在 DK 表维护第二份 anchor truth）
valid_until = NULL → NULL remains NULL/UNKNOWN（never +30 days）
RowsAffected == 0 → 必须区分 NOT_FOUND / STATE_CONFLICT，不得成功
```

### CARD-13 — A* — A_WITH_TRUST_DOMAIN_LOG_SCOPE（trust_events）

```text
trust_events = Trust/V2X domain canonical event log（不是全局 canonical audit timeline）
TrustEventWriter.Post(...) = single semantic writer；V2X/Governance 决策调用它，不直接 INSERT

trust_events = domain truth log
evidence_events = evidence integrity log
operations = business operation lifecycle
三者不能互相冒充。

旧 trust_event dead table（up57）→ DEPRECATION，不得与 trust_events 双轨。
```

### CARD-14 — B+ — B_WITH_UPSTREAM_PRIVATE_BOUNDARY（keri_control_outbox）【唯一 B 卡】

```text
keri_control_outbox = UPSTREAM_PRIVATE
OWNER = KERI_WORKLINE
Backend MAY NOT: write it / repair it / settle it / reinterpret it / depend on its raw rows as product truth
Backend 只允许消费稳定输出：ControlAuthoritySnapshot / finalized control API / governed projection
若 KERI 明确委托 outbox consumer 给 Backend → 新 UPSTREAM_COORDINATION + CR_REQUIRED
```

### CARD-15 — A+ — A_WITH_T6_RESULT_MODEL（Failure semantics）

```text
三类副作用：
A. ATOMIC_MANDATORY      → 本地效果同一事务；任何失败 = rollback/non-2xx
B. DURABLE_EXTERNAL      → durable intent/outbox 先提交；HTTP 202 + PENDING；finality later
C. BEST_EFFORT_OBSERVABILITY → 可失败不回滚；MUST log/metric；MUST NOT 决定权威状态

统一业务结果：APPLIED / PENDING / BLOCKED / FAILED
RowsAffected == 0 不得成功。
```

### CARD-16 — A+B — A_PLUS_B_DERIVED_REGISTRY（API registry）

```text
Production router/schema = AUTHORITATIVE
API registry             = DERIVED_DOC
自动生成/CI diff：router → OpenAPI/route inventory → registry → frontend registry check
人工文档不得覆盖真实 route/auth/DTO。
```

### CARD-17 — A* — A_WITH_MODE_OUTCOME_EVIDENCE_SPLIT（Execution truth）

```text
ExecutionMode      = REAL / SIMULATED
ExecutionOutcome   = SUCCEEDED / FAILED / BLOCKED / UNKNOWN
EvidenceAvailability = PRESENT / ABSENT / UNKNOWN

SIMULATED + SUCCEEDED != REAL execution
evidence_id absent → MUST NOT report EVIDENCED
若保留 legacy EXECUTED 字段，必须同时携带 execution_mode；上层禁止解释成真实车辆执行。
```

现状：执行器全 SIMULATED（NOT_REMEDIATED）。

### CARD-18 — A* — A_WITH_KERI_SCHEMA_OWNERSHIP（control_states / kel_*）

```text
control_states = derived cache
VerifiedControlStateSink = sole backend semantic writer
synthetic production rows = forbidden

kel_* OWNER = KERI_WORKLINE
→ 必须进入 KERI 自己的受控 schema/migration provenance，
  或统一 repo registry 中明确的 OWNER=KERI_WORKLINE namespace。
  禁止因 Backend Governance 收走 KERI 私有 schema ownership。
若 KERI 与 cloud-api 共享同一 physical MySQL/schema → 中央 registry 协调 version allocation，
  但 semantic owner 仍为 KERI。
```

### CARD-19 — A（protocol 单一源）

```text
packages/protocol = SINGLE GO PROTOCOL IMPLEMENTATION SOURCE
cloud-api / cloud-workers → import packages/protocol
应用私有 alias 只能放 compat/legacy namespace，并明确 NOT_CANONICAL
禁止复制 canonical enum 再自称 authoritative
```

现状：双 internal/protocol/states.go 逐字重复（NOT_REMEDIATED）。

---

## §2.1 Owner Decision Addendum — 2026-08-15（RATIFIED，OPEN OWNER DECISIONS = 0）

### DEC-06 RevokeEntity 吊销语义（不自动退役）

```text
GovernanceSubjectStatus.REVOKED → EffectiveAuthority = DENY/BLOCKED
VehicleRegistrationState 保持原状态（REGISTERED != REVOKED）
只有显式动作 DecommissionVehicle 才能：REGISTERED/SUSPENDED → DECOMMISSIONED
RevokeEntity MUST NOT silently decommission vehicle
被吊销 gateway binding → GatewayBindingState → REVOKED
被吊销 capability/authorization → 只影响对应授权维度
```

### DEC-07 GatewayBindingState 采用 BOUND（binding namespace 内淘汰 ACTIVE）

```text
GatewayBindingState = UNBOUND / PENDING / BOUND / FAILED / REVOKED / UNKNOWN
迁移规则：legacy binding ACTIVE → BOUND（仅限 binding namespace，禁止全仓 ACTIVE→BOUND，
          如 chain_registration_status.ACTIVE 仍可合法）
实施：1 新代码停止写 binding ACTIVE；2 read adapter 临时兼容 ACTIVE→BOUND；
      3 migration（up113）转换现存行；4 DB CHECK 用新 enum；
      5 compatibility window 结束后删除 ACTIVE alias；6 negative test 拒绝新写 ACTIVE
```

### DEC-08 纯 event 合约 ANCHORED = Event Finality Proof（不虚构 readback）

```text
ANCHORED iff: ChainInstance identity + contract addr != 0 + eth_getCode != 0x +
  tx.to == expected contract + receipt.status success + block > 0 +
  receipt/block 属于当前 chain instance + log.address == expected contract +
  event signature/topic == expected canonical event + ABI decode succeeds +
  decoded payload 绑定 EXACT evidence_id/batch_id + anchored_digest/merkle_root +
  满足 required finality policy
event-only/stateless 合约：满足以上即 ANCHORED，不强求不存在的 contract state readback
真实 ABI 无 digest/batch root/evidence identity → 不得硬判 ANCHORED →
  ANCHOR_PENDING / BLOCKED + 合约兼容整改
「确认真实 ABI」= IMPLEMENTATION VERIFICATION（P4），不再是 Owner 语义 blocker
```

---

## §3 治理对象矩阵（BINDING；字段 17 列）

列定义：OBJECT | NAMESPACE | AUTHORITY | OWNER | CANONICAL_WRITER | TRANSITION_OWNER | STORAGE_OWNER |
API_OWNER | READERS | ALLOWED_DERIVATION | FORBIDDEN_INFERENCE | STATE_MODEL | FAILURE_MODEL |
ACCEPTANCE_LEVEL | CHANGE_CONTROL | CANONICAL_SOURCE | IMPLEMENTATION_STATE

### 3.1 Vehicle

| OBJECT | NAMESPACE | AUTHORITY | OWNER | CANONICAL_WRITER | TRANSITION_OWNER | STORAGE_OWNER | API_OWNER | READERS | ALLOWED_DERIVATION | FORBIDDEN_INFERENCE | STATE_MODEL | FAILURE_MODEL | ACCEPTANCE_LEVEL | CHANGE_CONTROL | CANONICAL_SOURCE | IMPLEMENTATION_STATE |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| VehicleRegistrationState | vehicle | CARD-03 + CR-013(T4) | Vehicle Lifecycle（T4 后命名） | canonical lifecycle service（唯一） | 同左 | vehicle 域 | cloud-api | fleet/console/CPDL | 派生展示 | handler/DB default 不得自置 ACTIVE | REGISTERED/SUSPENDED/DECOMMISSIONED | ATOMIC_MANDATORY | CLAIMED_IMPLEMENTED | CR_REQUIRED | CR-013 T4；runtime_status_contract §9 | NOT_REMEDIATED |
| GatewayBindingState | vehicle | CARD-03 + runtime_status_contract §9 | Vehicle Lifecycle | 单一 binding 服务（receipt 驱动） | 同左 | vehicle 域 | cloud-api | console/CPDL | 派生展示 | 无 receipt 不得 BOUND | UNBOUND/PENDING/BOUND/FAILED/REVOKED/UNKNOWN | ATOMIC_MANDATORY（receipt 门控） | CLAIMED_IMPLEMENTED | CR_REQUIRED | runtime_status_contract §9.2 | NOT_REMEDIATED |
| VehicleAvailability | vehicle | CARD-03 | Vehicle Lifecycle | 派生（禁止写 vehicles.status） | — | vehicle 域 | cloud-api | fleet/console | 派生 AVAILABLE/UNAVAILABLE/UNKNOWN | fleet 不得用 vehicles.status 当在线/授权 | AVAILABLE/UNAVAILABLE/UNKNOWN | BEST_EFFORT_OBSERVABILITY | CLAIMED_IMPLEMENTED | CR_REQUIRED | CARD-03 | NOT_REMEDIATED |
| Vehicle identity projection | vehicle/control | CARD-05 + KERI 上游 | Platform Control & Semantic Layer | 投影（标注 DERIVED） | — | 控制面 | cloud-api console | console/CPDL | 展示（带 provenance/freshness） | 不得标 AUTHORITATIVE（未 verifier 校验） | — | 过期/无法确认 → UNKNOWN/STALE | CLAIMED_IMPLEMENTED | UPSTREAM_COORDINATION + CR_REQUIRED | ADR-012；CARD-05 | INTEGRATED_NOT_VALIDATED（TASK-RM3-04，fix 042d50ed） |
| VehicleRegistrationState(库存注册) | vehicle | CARD-03 | Vehicle Lifecycle | lifecycle service（显式写入初始态） | 同左 | vehicle 域 | cloud-api | 全部 | — | DDL 禁止 DEFAULT ACTIVE | REGISTERED/SUSPENDED/DECOMMISSIONED | ATOMIC_MANDATORY | CLAIMED_IMPLEMENTED | CR_REQUIRED + MIGRATION_GOVERNANCE | CARD-03 | NOT_REMEDIATED |

### 3.2 Control / Authority

| OBJECT | NAMESPACE | AUTHORITY | OWNER | CANONICAL_WRITER | TRANSITION_OWNER | STORAGE_OWNER | API_OWNER | READERS | ALLOWED_DERIVATION | FORBIDDEN_INFERENCE | STATE_MODEL | FAILURE_MODEL | ACCEPTANCE_LEVEL | CHANGE_CONTROL | CANONICAL_SOURCE | IMPLEMENTATION_STATE |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| CryptographicControlStatus | control | KERI/KEL（根权威） | KERI_WORKLINE | 上游 | 上游 | KERI | 控制面 | 控制面/console | 消费 canonical output | 后端不得合成/重定义 | KERI 语义 | 上游不可达 → UNKNOWN | — | UPSTREAM_COORDINATION | CR-009 §1.2；ADR-012 | BLOCKED_BY_UPSTREAM |
| GovernanceFinalityStatus | control | Besu governance | Besu 治理线 | 链 | 链 | 链 | 控制面 | 控制面 | 消费 | 后端不得重定义 | — | — | — | UPSTREAM_COORDINATION | ADR-012 | BLOCKED_BY_UPSTREAM |
| EffectiveAuthorityStatus | control | CARD-05 | Platform Control & Semantic Layer | 平台控制层（独立于 control_states） | 同左 | 平台 | 控制面 | console/CPDL | 展示（provenance） | 不得从 control_states.ACTIVE 推导 | control_states.ACTIVE != EffectiveAuthority.ACTIVE | 未确认 → UNKNOWN | — | UPSTREAM_COORDINATION + CR_REQUIRED | CARD-05；ADR-012 | INTEGRATED_NOT_VALIDATED（P3-04：生产 runtime 接线核验 ✓；快照 → authority_snapshots/up83；up68 effective_authority_snapshots = LEGACY_DEAD 无写者，不 DROP） |
| control_states | control | CARD-05 | Platform Control & Semantic Layer | VerifiedControlStateSink（唯一） | sink | 控制面 | 控制面 | console/CPDL | DERIVED CACHE 展示 | never root authority；不得标 AUTHORITATIVE | 派生缓存 | 残留清理 | — | UPSTREAM_COORDINATION + CR_REQUIRED | ADR-012；CARD-05/18 | INTEGRATED_NOT_VALIDATED（TASK-RM3-04，fix 042d50ed：投影 DERIVED + freshness + 不标权威） |

### 3.3 Digital Key

| OBJECT | NAMESPACE | AUTHORITY | OWNER | CANONICAL_WRITER | TRANSITION_OWNER | STORAGE_OWNER | API_OWNER | READERS | ALLOWED_DERIVATION | FORBIDDEN_INFERENCE | STATE_MODEL | FAILURE_MODEL | ACCEPTANCE_LEVEL | CHANGE_CONTROL | CANONICAL_SOURCE | IMPLEMENTATION_STATE |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| DK grant | digital-key | CARD-12 | DK Domain | ops 服务（唯一；RowsAffected 校验） | 同左 | DK 域 | cloud-api | 网关 profile/console | evidence_id 引用 | chain_confirmed 无 proof 不得 true/false → UNKNOWN/UNAVAILABLE | 授权态 | RowsAffected==0 → NOT_FOUND/STATE_CONFLICT | CLAIMED_IMPLEMENTED | CR_REQUIRED + DIRECT_BUGFIX | CARD-12；up47 | NOT_REMEDIATED |
| DK request | digital-key | CARD-12 | DK Domain | ops 服务 | 同左 | DK 域 | cloud-api | 内部 | — | — | 申请态 | 同上 | CLAIMED_IMPLEMENTED | CR_REQUIRED | up47 | NOT_REMEDIATED |
| DK lease | digital-key | CARD-12 | DK Domain | ops 服务（唯一） | 同左 | DK 域 | cloud-api | status 聚合 | — | 列名漂移须修复（validity_start/end） | 租约态 | 同上 | CLAIMED_IMPLEMENTED | CR_REQUIRED + DIRECT_BUGFIX | up90；CARD-12 | NOT_REMEDIATED |
| DK revoke | digital-key | CARD-12 | DK Domain | ops 服务（唯一） | 同左 | DK 域 | cloud-api | 网关 | — | — | REVOKED | RowsAffected 校验 | CLAIMED_IMPLEMENTED | CR_REQUIRED + DIRECT_BUGFIX | CARD-12 | NOT_REMEDIATED |
| DK status | digital-key | CARD-12 | DK Domain | status 聚合（派生） | — | DK 域 | cloud-api | 网关 profile/console | 派生展示 | 无 proof 不得 chain_confirmed | 聚合态 | 查询失败不得 200 吞错 | CLAIMED_IMPLEMENTED | CR_REQUIRED | CARD-12 | NOT_REMEDIATED |
| DK offline lease | digital-key | CARD-12 | DK Domain | offline 服务 | 同左 | DK 域 | cloud-api | 网关 | — | 不得复制 evidence truth | 租约态 | 同上 | TEST_ONLY | CR_REQUIRED | up90；CARD-12 | NOT_REMEDIATED |
| DK capability binding | digital-key | CARD-12 | DK Domain | ops 服务 | 同左 | DK 域 | cloud-api | 网关 | 引用 evidence_id | anchor_status 非独立权威 | — | — | CLAIMED_IMPLEMENTED | CR_REQUIRED | CARD-12 | NOT_REMEDIATED |

### 3.4 OTA

| OBJECT | NAMESPACE | AUTHORITY | OWNER | CANONICAL_WRITER | TRANSITION_OWNER | STORAGE_OWNER | API_OWNER | READERS | ALLOWED_DERIVATION | FORBIDDEN_INFERENCE | STATE_MODEL | FAILURE_MODEL | ACCEPTANCE_LEVEL | CHANGE_CONTROL | CANONICAL_SOURCE | IMPLEMENTATION_STATE |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| OTA campaign | ota | CARD-04 + CR-014(T5) | OTA Domain | 单一 transition service（唯一） | 同左 | OTA 域 | cloud-api | console/CPDL | 派生展示 | 双 handler 不得直写 status | DRAFT/READY/RUNNING/PAUSED/COMPLETED/FAILED/CANCELLED | ATOMIC_MANDATORY | CLAIMED_IMPLEMENTED | CR_REQUIRED + MIGRATION_GOVERNANCE | CR-014 T5；CARD-04 | NOT_REMEDIATED |
| OTA campaign authorization | ota | CARD-04 | OTA Domain | authorization 服务 | 同左 | OTA 域 | cloud-api | 安装流 | — | 不得用 campaign 状态代替授权 | UNKNOWN/PENDING/GRANTED/DENIED/BLOCKED | ATOMIC_MANDATORY | CLAIMED_IMPLEMENTED | CR_REQUIRED | CARD-04 | NOT_REMEDIATED |
| OTA release | ota | — | OTA Domain | release 服务 | 同左 | OTA/MinIO | cloud-api | 安装流 | — | 未证明存储不得声称已发布 | — | DURABLE_EXTERNAL（对象存储） | CLAIMED_IMPLEMENTED | CR_REQUIRED | — | BLOCKED_BY_RUNTIME |
| OTA install task | ota | ota_install_response_contract（scope 澄清后） | OTA Domain | otasvc/安装状态机 | 同左 | OTA 域 | cloud-api | console ops | 派生展示 | worker 不得直写 status（FROZEN 未文档化） | 契约词汇（收口后） | ATOMIC_MANDATORY | CLAIMED_IMPLEMENTED | CR_REQUIRED | CR-014；契约 | NOT_REMEDIATED |
| OTA permit | ota | 上游 checkpoint | OTA Domain + KERI | permit gate | 同左 | — | cloud-api | 安装流 | 消费上游 | 不得本地推导 KERI checkpoint | FINALIZED/VERIFIED（上游） | 上游未就绪 → UNKNOWN | BLOCKED_BY_EXTERNAL | UPSTREAM_COORDINATION | CR-009 §1.2 | BLOCKED_BY_UPSTREAM |
| OTA key grant | ota | CARD-04 | OTA Domain | keygrantsvc（按冻结枚举） | 同左 | OTA 域 | cloud-api | 安装流 | — | 不得要求先进 RUNNING 才 grant | 与授权状态正交 | ATOMIC_MANDATORY | CLAIMED_IMPLEMENTED | CR_REQUIRED | CARD-04 | NOT_REMEDIATED |
| OTA install response | ota | ota_install_response_contract | OTA Domain | 网关上报 | 同左 | OTA 域 | cloud-api | cloud-api | — | scope 未澄清前不得扩展 | 契约词汇 | DURABLE_EXTERNAL | — | CR_REQUIRED | CR-014 | NOT_REMEDIATED |

### 3.5 V2X / Trust

| OBJECT | NAMESPACE | AUTHORITY | OWNER | CANONICAL_WRITER | TRANSITION_OWNER | STORAGE_OWNER | API_OWNER | READERS | ALLOWED_DERIVATION | FORBIDDEN_INFERENCE | STATE_MODEL | FAILURE_MODEL | ACCEPTANCE_LEVEL | CHANGE_CONTROL | CANONICAL_SOURCE | IMPLEMENTATION_STATE |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| V2X candidate | v2x | — | V2X Domain | ops 状态机（唯一） | 同左 | V2X 域 | cloud-api | console | 派生 | MARK_RISK 不得只写审计 | 候选态（up48） | ATOMIC_MANDATORY | CLAIMED_IMPLEMENTED | CR_REQUIRED | up48 | NOT_REMEDIATED |
| V2X decision | v2x | — | V2X Domain | EvaluateCandidate → TrustEventWriter.Post | 同左 | V2X 域 | cloud-api | 声誉/证据 | — | 决策不得绕过 trust log | TRUSTED/REJECTED | ATOMIC_MANDATORY | CLAIMED_IMPLEMENTED | CR_REQUIRED | CARD-13 | VALIDATED（TASK-P3-05 + P4 验收 2026-08-15：v2x-e2e-driver signed V2X_PUBLISH/V2X_CONFIRM → ingest/list/MARK_TRUSTED 200，candidate TRUSTED，trust_events V2X_CANDIDATE_TRUSTED 由 trusteventsvc.Post 写入，candidate evidence ANCHORED；证据 evidence/current/P4-RUNTIME-ACCEPTANCE/） |
| trust_events | v2x/trust | CARD-13 | Trust/V2X Domain | TrustEventWriter.Post（唯一） | 同左 | Trust 域 | cloud-api | /governance/trust-events | domain truth log 展示 | 不得冒充 evidence_events/operations | 信任事件态 | BEST_EFFORT（MUST log） | CLAIMED_IMPLEMENTED | CR_REQUIRED | CARD-13 | VALIDATED（TASK-P3-05 + P4 验收 2026-08-15 + TASK-P4-CARD19 2026-08-16：单写者收敛为 packages/trustevents 共享单源（CARD-19）——cloud-api trusteventsvc 委托、worker OTA e2e_store 经共享 Post（幂等 upsert，确定性 hexID 重放安全）；两 app 无直写；OTA E2E 集成 PASS（trust_events 3 行全 distinct）；证据 evidence/current/P4-RUNTIME-ACCEPTANCE/ + TASK-P4-CARD19/） |
| trust_event（up57 旧表） | v2x/trust | CARD-13 | Trust/V2X Domain | 无（DEPRECATION） | — | Trust 域 | — | — | — | 不得双轨 | — | — | — | CR_REQUIRED | CARD-13 | INTEGRATED_NOT_VALIDATED（TASK-P3-05：守卫测试强制无写者；registry up57 弃用备注；P4 验证待办） |
| reputation | v2x | — | V2X Domain | reputationsvc（唯一） | 同左 | V2X 域 | cloud-api | console | 派生 | 空 payload_hash 不得写入 | 声誉带 | ATOMIC_MANDATORY | CLAIMED_IMPLEMENTED | CR_REQUIRED | up33/up49 合并裁定 | NOT_REMEDIATED |
| witness evidence | v2x | — | V2X Domain | 无（需裁定写者） | — | V2X 域 | — | 共识 | — | 测试写者不得当生产 | — | — | — | CR_REQUIRED | — | NOT_REMEDIATED |
| risk | v2x | — | V2X Domain | ops 状态机（真写 risk_level） | 同左 | V2X 域 | cloud-api | console | 派生 | 不得只写审计不改状态 | — | ATOMIC_MANDATORY | CLAIMED_IMPLEMENTED | CR_REQUIRED | CARD-13 关联 | NOT_REMEDIATED |
| settlement input | v2x | — | V2X/Settlement | 裁定写者 | — | V2X 域 | — | settlement | — | schema-only 不得当实现 | — | — | — | CR_REQUIRED | up72 | NOT_REMEDIATED |

### 3.6 Evidence

| OBJECT | NAMESPACE | AUTHORITY | OWNER | CANONICAL_WRITER | TRANSITION_OWNER | STORAGE_OWNER | API_OWNER | READERS | ALLOWED_DERIVATION | FORBIDDEN_INFERENCE | STATE_MODEL | FAILURE_MODEL | ACCEPTANCE_LEVEL | CHANGE_CONTROL | CANONICAL_SOURCE | IMPLEMENTATION_STATE |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| evidence event | evidence | CARD-02 + CR-011(T2) | Evidence Domain | EvidenceWriter.PostEvent（唯一） | 同左 | Evidence 域 | cloud-api | 审计/console | 读取派生 | 其它写路径禁止（raw INSERT 违规） | CREATED→…→ANCHORED | ATOMIC_MANDATORY | CLAIMED_IMPLEMENTED | CR_REQUIRED | CR-011；CARD-02 | VALIDATED（TASK-RM3-02 fix e44b9f5a + P4 验收 2026-08-15：evidence-submit-tool 3 events 200 → batch → anchor 全部 ANCHORED（blocks 7620-7623）→ merkle proof API 核验；证据 evidence/current/P4-RUNTIME-ACCEPTANCE/） |
| sequence/prev_hash/event_hash | evidence | CARD-02 | Evidence Domain | PostEvent（全局链头内） | 同左 | Evidence 域 | — | 审计 | — | caller supplied → REJECT | 全局序列 | ATOMIC_MANDATORY | CLAIMED_IMPLEMENTED | CR_REQUIRED | CR-011 | NOT_REMEDIATED |
| batch / Merkle root | evidence | CR-001 + 契约 | Evidence Domain | evidence worker（唯一） | 同左 | Evidence 域 | — | 审计 | 派生 | 错误不得 200 [] | BATCHED→ANCHORED | DURABLE_EXTERNAL | CLAIMED_IMPLEMENTED | CR_REQUIRED | CR-001 | VALIDATED（P4 验收 2026-08-15：evidence-worker 真实分批，merkle_root 持久化，batch → anchor 全链 ANCHORED + merkle-proof API leaf_hash/root 核验；证据 evidence/current/P4-RUNTIME-ACCEPTANCE/） |
| anchor / anchor status | evidence | CARD-01 + CR-010(T1) | Evidence Domain | anchor worker（唯一；code guard） | 同左 | Evidence 域 | cloud-api | 审计/console | 派生展示 | handler/DB 不得直写 ANCHORED | ANCHORED iff（CARD-01） | ATOMIC_MANDATORY + fail-closed | CLAIMED_IMPLEMENTED | CR_REQUIRED | CR-010；CARD-01 | VALIDATED（TASK-RM3-01 fix f1be0d03 + P4 验收 2026-08-15：anchor-worker 真实锚定 GatewayEvidenceAnchorRegistry 0x23c294…，tx status 0x1 + 3 contract logs；Besu down 时 /evidence/anchor 410 ANCHORING_MOVED_TO_WORKER，无 false ANCHORED；证据 evidence/current/P4-RUNTIME-ACCEPTANCE/） |
| integrity classification | evidence | 契约（T2 修订后） | Evidence Domain | 读取派生 | — | Evidence 域 | cloud-api | 审计 | 派生 | chain_connected 不得硬编码 | — | BEST_EFFORT | CLAIMED_IMPLEMENTED | CR_REQUIRED | CR-011 | NOT_REMEDIATED |

### 3.7 Operations / Governance / Settlement

| OBJECT | NAMESPACE | AUTHORITY | OWNER | CANONICAL_WRITER | TRANSITION_OWNER | STORAGE_OWNER | API_OWNER | READERS | ALLOWED_DERIVATION | FORBIDDEN_INFERENCE | STATE_MODEL | FAILURE_MODEL | ACCEPTANCE_LEVEL | CHANGE_CONTROL | CANONICAL_SOURCE | IMPLEMENTATION_STATE |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| operation | operations | operationstate（CANONICAL_CODE）+ up83 CHECK | Operations Domain | operationssvc.Transition（唯一） | 同左 | Operations 域 | cloud-api | console/CPDL | 派生 | 内联 order 表禁止（e2e_opid/dk offline） | 16 态（RECEIVED..COMPLETED/BLOCKED/FAILED） | ATOMIC_MANDATORY | REAL_DB | CR_REQUIRED | packages/canonical/operationstate；up83 | PARTIALLY_REMEDIATED（T5/T6 残留）→ 记 NOT_REMEDIATED |
| governance grant | governance | CR-002 + TASK-09 | Governance Domain | grant 服务（outbox+receipt 门控，唯一） | 同左 | Governance 域 | cloud-api | console/CPDL | 派生 | 无 receipt 不得 ACTIVE | PENDING_CHAIN→ACTIVE/FAILED | DURABLE_EXTERNAL | REAL_DB | CR_REQUIRED | up102；TASK-09 | INTEGRATED_NOT_VALIDATED |
| RBAC/permissions | governance | CARD-10 + CR-002 | Governance Domain | 认证服务（中间件） | — | Governance 域 | cloud-api | 全部 | 权限评估 | sensitive read 未映射 = DENY | deny-by-default | — | REAL_DB（种子） | CR_REQUIRED | CARD-10 | REMEDIATED_CANDIDATE_NOT_INTEGRATED（Wave-A） |
| registry/README | governance | CARD-09 | Governance Domain | 治理流程 | — | Governance 域 | — | 治理 | DERIVED INDEX | 不得授权 CR | — | — | — | CR_REQUIRED | CARD-09 | CLOSED |
| actor/provenance | governance | — | Governance Domain | operatoraudit（唯一） | — | Governance 域 | cloud-api | 审计 | — | 默认 SYSTEM 需修复 | — | ATOMIC_MANDATORY | — | CR_REQUIRED | — | NOT_REMEDIATED |
| settlement record/outbox | settlement | CARD-08 | Settlement Domain | settlement worker（唯一） | 同左 | Settlement 域 | — | operations | 派生 | 其它写者 forbidden | 12 态 vs 2 值（CR_REQUIRED 收口） | DURABLE_EXTERNAL | CODE 存在 | CR_REQUIRED | CARD-08 | BLOCKED_BY_RUNTIME |
| remediation requirement | settlement | — | Settlement Domain | 无（需裁定） | — | Settlement 域 | — | — | — | — | — | — | — | CR_REQUIRED | — | NOT_REMEDIATED |

### 3.8 Truth / Runtime / API / Protocol

| OBJECT | NAMESPACE | AUTHORITY | OWNER | CANONICAL_WRITER | TRANSITION_OWNER | STORAGE_OWNER | API_OWNER | READERS | ALLOWED_DERIVATION | FORBIDDEN_INFERENCE | STATE_MODEL | FAILURE_MODEL | ACCEPTANCE_LEVEL | CHANGE_CONTROL | CANONICAL_SOURCE | IMPLEMENTATION_STATE |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| chain_connected | truth | CARD-06 | Platform | RPC 探测（唯一） | — | — | cloud-api | ops | HealthMatrix DERIVED | 不得硬编码 true | — | — | — | CR_REQUIRED | CARD-06 | INTEGRATED_NOT_VALIDATED（TASK-RM3-03，fix eb65a0c9：真实 RPC 观测 + status） |
| chain_confirmed | truth | CARD-06/12 | Platform | 链上 proof（唯一） | — | — | cloud-api | 网关 | 派生（带 proof refs） | 无 proof 不得 true/false → UNKNOWN | proof = object+tx+chain+contract | — | — | CR_REQUIRED | CARD-06/12 | INTEGRATED_NOT_VALIDATED（TASK-RM3-03：vehicle.go 输出 UNKNOWN + reason） |
| peer identity | truth | CARD-06 | Platform | RPC source（唯一） | — | — | cloud-api | ops | 派生 | 不得编造 peer-N | — | — | — | CR_REQUIRED | CARD-06 | INTEGRATED_NOT_VALIDATED（TASK-RM3-03：peer-N 移除，peers_available=false） |
| valid_until | truth | CARD-06/12 | Platform | 数据源（唯一） | — | — | cloud-api | 网关 | — | NULL 保持 NULL；never +30d | — | — | — | CR_REQUIRED + DIRECT_BUGFIX | CARD-06/12 | INTEGRATED_NOT_VALIDATED（TASK-RM3-03：now()+30d 伪造移除） |
| UNKNOWN/UNAVAILABLE/STALE/CONFIGURED/DERIVED/AUTHORITATIVE | truth | CR-012(T3) | Platform | 各服务（按 T3 语义） | — | — | 全部 | 全部 | 按 T3 定义 | 禁止合成成功 | T3 语义 | — | — | CR_AND_ADR | CR-012 | NOT_REMEDIATED |
| worker states | runtime | — | 各 worker 域 | 各 worker（部署后） | — | — | — | ops | 派生 | 未部署不得声称运行 | — | — | — | DEPLOYMENT_ONLY + CR | 11 号矩阵 | BLOCKED_BY_RUNTIME |
| contract availability | runtime | CARD-01/06 | Platform | manifest + eth_getCode（唯一） | — | — | cloud-api | ops | 派生 | 无 code 不得 ANCHORED/已部署 | — | — | — | CR_REQUIRED | CARD-01 | INTEGRATED_NOT_VALIDATED（TASK-RM3-03：GetChainContracts code_verified 实时探测） |
| deployment readiness | runtime | 铁律 #7 | Platform | 真实部署状态（唯一） | — | — | cloud-api | ops | 派生 | 文件存在 ≠ 已部署 | — | — | — | CR_REQUIRED | 铁律 #7 | NOT_REMEDIATED |
| process readiness | runtime | 铁律 #7 | Platform | 真实自检（唯一） | — | — | cloud-api | ops | 派生 | 自检不得硬编码 PASS | — | — | — | CR_REQUIRED | 铁律 #7 | NOT_REMEDIATED |
| API registry | api | CARD-16 | API Domain | 自动生成（router→registry） | — | — | — | 前端/CPDL | DERIVED_DOC | 人工文档不得覆盖 router/auth/DTO | — | — | — | CR_REQUIRED | CARD-16 | NOT_REMEDIATED |
| OTA mutation auth | api | CARD-11 | API/Security | 中间件（Auth+ota:manage） | — | — | cloud-api | 授权调用者 | — | execute-sim 无生产路由 | — | — | — | CR_REQUIRED + DIRECT_BUGFIX | CARD-11 | REMEDIATED_CANDIDATE_NOT_INTEGRATED（Wave-A） |
| execution result | gateway | CARD-17 | Gateway Domain | 执行服务（唯一；携带 mode） | 同左 | Gateway 域 | gateway-go | cloud-api | 派生展示 | SIMULATED 不得当真实；无 evidence 不得 EVIDENCED | Mode/Outcome/Evidence 三维 | ATOMIC_MANDATORY | — | CR_REQUIRED | CARD-17 | NOT_REMEDIATED |
| protocol source | protocol | CARD-19 | Protocol Domain | packages/protocol（唯一） | — | — | — | cloud-api/workers | import | 禁止复制 enum 自称权威 | — | — | — | ADR_REQUIRED（PIA-01） | CARD-19；CR-009 | NOT_REMEDIATED |

---

## §4 Migration 治理（BINDING 登记）

| VERSION | OWNER | STATUS | 规则 |
|---|---|---|---|
| 60-63 | RESERVED | RESERVED / DO NOT REUSE | 禁止任何分支占用；live DB 复测前保留 provenance warning |
| 103-108 | KERI_WORKLINE | CANONICAL_NOT_FROZEN | KERI 线给出唯一 path/commit/checksum/order/superseded variants |
| 109 | BACKEND / Wave-A | CANONICAL_NOT_FROZEN | 纳入统一 registry |
| >=110 | 中央 registry 分配 | — | 禁止并行取号 |

全局：same version + different checksum = HARD GOVERNANCE CONFLICT；applied = immutable；版本分配只经中央 registry。

## §5 变更纪律（冻结后唯一合法变更路径）

```text
CHANGE_CONTROL = CR_REQUIRED       → 无 CR 不得改
CHANGE_CONTROL = ADR_REQUIRED      → 需 ADR（架构级）
CHANGE_CONTROL = UPSTREAM_COORDINATION → 后端无权单方定义（KERI/Besu 上游）
CHANGE_CONTROL = MIGRATION_GOVERNANCE → 版本号/迁移只经中央 registry
CHANGE_CONTROL = DIRECT_BUGFIX     → 仅限不改语义的实现缺陷（列名、RowsAffected 校验等）

OWNER = KERI_WORKLINE    → Backend Agent 无权定义
CANONICAL_WRITER = X     → 其它 direct INSERT = 违规
IMPLEMENTATION_STATE     → 如实填写；禁止把 NOT_REMEDIATED 声称成 VALIDATED/ACCEPTED
```

## §6 状态

```text
FACT DISCOVERY       = COMPLETE
GOVERNANCE INVENTORY = COMPLETE
CONFLICT DISCOVERY   = COMPLETE
OWNER ADJUDICATION   = COMPLETE（19/19，PENDING=0，2026-08-15）
PROTOCOL FREEZE      = COMPLETE（规则层面）
BINDING MATRIX       = GENERATED（本文件，STATUS=BINDING）
实现/验收            = 按 IMPLEMENTATION_STATE 逐对象推进（另立任务，不在本表范围）
```
