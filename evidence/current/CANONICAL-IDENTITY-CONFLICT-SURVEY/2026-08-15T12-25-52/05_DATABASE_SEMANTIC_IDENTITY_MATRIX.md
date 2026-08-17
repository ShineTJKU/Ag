# 05 — DATABASE SEMANTIC IDENTITY MATRIX（AREA E）

> 任务: CANONICAL-IDENTITY-CONFLICT-SURVEY / AREA E — DATABASE COLUMN SEMANTICS
> 模式: STRICT READ-ONLY（只调查，不修复，不选 canonical）
> 基线: feature/rm2-01b-keri-go @ 67e8ef23/fdf9dc3a; live DB: aegisdrive-rm2-mysql :33308 / aegisdrive_rm2_test（kb 变体 103-108 + 109 已应用）; kb 线 kb01..kb10; backend-bugfix-wave-a @ 7cba8c91
> 方法: 对每个高风险列采集 live DB information_schema（type/default/CHECK/trigger）+ HEAD 全仓 writer/reader SQL + Go DTO/enum + C++ header + frontend type + docs contract，比对同一列在不同调用方手中是否被赋予同一 canonical 意义。

---

## 1. 逐列语义矩阵（A 组：任务点名的重点列）

| 列 | DB（live） | 写者（证据 ref） | 读者（证据 ref） | DTO/协议/前端 | Canonical 意义 | 冲突/分类/严重度 |
|---|---|---|---|---|---|---|
| vehicles.status | varchar(32) NULL 默认 ACTIVE，无 CHECK | 'ACTIVE' vehicle.go:69/:596、outbox.go:603；'REVOKED' governance.go:353 | ACTIVE healthmatrixsvc:208；INACTIVE/MAINTENANCE fleet.go:20 | 前端 VehicleStatus=ACTIVE\|INACTIVE\|MAINTENANCE\|UNKNOWN（fleet.ts:10）；GovernanceEntityStatus=ACTIVE\|DISABLED\|REVOKED（governance.ts:12） | 车辆生命周期 | REVOKED 写者 vs 前端类型缺失；前端两套词汇 → SAME_ID_DIFFERENT_CONTENT / MAJOR |
| vehicles.ota_status | varchar(32) NULL 默认 IDLE，无 CHECK | 'INSTALLED' evidence.go:195 | PENDING/RECEIVED/COMPLETED/FAILED fleet.go:32-42 | 前端 OtaStatus 含 UP_TO_DATE/SIMULATOR_UNAVAILABLE、无 COMPLETED（fleet.ts:13） | 车辆 OTA 进展 | 读者/前端词汇集不一致 → SAME_ID_DIFFERENT_CONTENT / MAJOR |
| gateways.status | varchar(32) NULL 默认 ACTIVE，无 CHECK | ACTIVE（默认/outbox.go:585）；BOUND（vehicle.go:606-610 提升）；REVOKED（governance.go:364） | console/healthmatrix 读者 | — | 网关生命周期 | BOUND 无前端词；多写者无 CHECK → MAJOR |
| gateways.online_status | varchar(32) NULL 默认 OFFLINE，无 CHECK | ONLINE/OFFLINE vehicle.go:553/:608/:679/:687 | — | OnlineStatus（fleet.ts:16）含 PROFILE_STALE/UNAVAILABLE | 在线心跳 | 后端子集⊂前端 → MINOR/MAJOR |
| gateways.trust_status | varchar(32) NULL 默认 UNVERIFIED，无 CHECK | UNVERIFIED/VERIFIED vehicle.go:544-548/:608 | otaprechecksvc 期望 VERIFIED | TrustStatus=TRUSTED\|UNTRUSTED\|UNVERIFIED\|PROFILE_STALE（fleet.ts:19） | 身份证明信任 | 后端 VERIFIED vs 前端 TRUSTED 系 → SAME_ID_DIFFERENT_CONTENT / MAJOR |
| gateways.runtime_status | varchar(32) NULL 默认 IDLE，无 CHECK | 写者未见（默认 IDLE） | vehicle.go:137/:151 读取 | 前端 RuntimeStatus（runtime.ts:1）=PASS\|FAIL\|PARTIAL\|SKIPPED\|EMPTY\|CLEARED（验证结果语义） | 网关运行态 | 同名不同义（token 撞车）→ MAJOR（doc/type provenance） |
| vehicle_gateway_bindings.status | varchar(32) NOT NULL 默认 WAITING_GATEWAY，无 CHECK | WAITING_GATEWAY（默认/up28）；PENDING_RECEIPT、CHAIN_UNAVAILABLE（vehicle.go:489-500）；ACTIVE（outbox 写回）；REVOKED（governance.go:474、up40） | console.go:56/:141、ota_extra.go（status='ACTIVE'）；vehicle.go:471（ACTIVE/PENDING_RECEIPT） | C++ binding_status 默认 WAITING_GATEWAY（gateway_identity_manager.hpp:18） | 车辆-网关绑定生命周期 | **otaprechecksvc 读幻影列 binding_status**（service.go:200/:319/:336/:391/:393）→ 1054 → NOT_CHECKED 静默降级 → RUNTIME_SOURCE_DRIFT / HIGH |
| evidence_events.status | varchar(32) NULL 默认 CREATED，无 CHECK | 默认 CREATED；live 数据实测含 UPLOADED | — | — | （历史）证据状态 | 与 anchor_status 双列并存 → 双生命周期 / MAJOR |
| evidence_events.anchor_status | varchar(32) NULL 默认 PENDING，无 CHECK | 'UPLOADED' evidencesvc:125、raw.go:376、command/worker.go:548、digitalkey/worker.go:805；BATCHING/BATCHED/UPLOADED evidence worker；ANCHORED/FAILED/PENDING_RECEIPT anchor worker:158/:519/:742；evidence_extra.go:515/:566/:579/:593 | healthmatrixsvc:246-248（ANCHORED/PENDING/FAILED）；opssvc:452（+UPLOADED/BATCHED/PENDING_RECEIPT）；evidence_extra.go:289（+LOCAL_ONLY） | EvidenceAnchorStatus（evidence.ts:9）含 LOCAL_ONLY/CHAIN_UNAVAILABLE/HASH_CHAIN_BROKEN/MOCK_ONLY；C++ 默认 LOCAL_ONLY（evidence_policy.hpp:21） | 证据上链状态 | 入口词分裂（PENDING 默认 vs UPLOADED 写者 vs LOCAL_ONLY 设备态 vs PENDING_RECEIPT 读者）→ SAME_ID_DIFFERENT_CONTENT / MAJOR |
| ota_campaigns.status | varchar(32) NOT NULL 默认 CREATED，无 CHECK | 'STARTED'/'STARTED_WITH_ERRORS' ota_extra.go:714-727；'RUNNING'/'PAUSED'/'REVOKED'/'CLOSED' otainstalltaskssvc:600-620/:716 | RUNNING healthmatrixsvc:345；CREATED/STARTED/PAUSED keygrantsvc:168/:355 | CampaignStatus 7 词（ota.ts:12） | campaign 生命周期 | **同列双状态机（STARTED vs RUNNING）** → SAME_ID_DIFFERENT_CONTENT / HIGH（OTA-F04 确认） |
| digital_key_grants.status | varchar(64) NOT NULL 默认 ACTIVE，无 CHECK | ACTIVE digitalkeyopssvc:297；REVOKED :334；EXPIRED :366 | GetGrantDetail 读者 | — | 钥匙授权生命周期 | 单写者小状态机自洽 → NAMESPACE_SAFE_REUSE；anchor_status 列同表另存（NULL 默认）→ 双列并存 MINOR |
| control_states.status | varchar(24) NOT NULL 无默认，**CHECK 7 态**（chk_control_states_status，up80，live 一致） | sql_store.go:151/:234/:283（FORKED :283）；keri/rebuild.go:157 | aegistrust authority.go:163（==ACTIVE） | — | KERI 连续控制权威 | 有 CHECK 无冲突；但 sql_store.go:54 有 worker 侧影子 DDL（缺 kel_*/chain_* 列）→ RUNTIME_SOURCE_DRIFT / MAJOR |
| control_states.chain_status | varchar(32) NULL，无 CHECK | up106 新增；keri-besu 桥写（ACTIVE/…） | — | — | 链终局绑定 | 无词汇约束（文档以 keri_control_transitions CHECK 为准）→ MINOR/MAJOR |
| operations.status | varchar(24) NOT NULL，**CHECK 16 态**（chk_operations_status_16，up83，live 一致） | operationssvc:67（RECEIVED 入口）、:98；digital_key_offline_reconcile.go:192/:534；gateway_execution_result.go:136；settlement/store.go:249（→COMPLETED） | 各 ops API | canonical/operationstate（16 态）；authorityprotocol（22 态）；aegistrust SQLite operations.state | operation 责任链 | 9 态(up77)→16 态(up83) 原位替换（本线自洽）；但 authorityprotocol 22 态 + FROZEN/UPLOAD_PENDING 等 token 与 DB CHECK 不一致（MULTI_CANONICAL）→ HIGH |
| settlement_record.state | varchar(40) NOT NULL，无 CHECK | evidencev29.SettlementState 9 态（settlement.go:38-46）；worker.go:290 INSERT | operationssvc 测试（'SETTLED_TRUSTED'）；up79 trigger 强制 SETTLED* 须真锚（live 存在） | — | settlement 证据裁决 | 无 CHECK；ANCHORED/ANCHOR_PENDING token 与 ops/evidence 同 token 不同义 → MAJOR |
| settlement_record.result / decision | varchar(40) NOT NULL 默认 ''，无 CHECK | decision=s.Result（worker.go:290-306） | — | — | 结果/裁决 | state/result/decision 三列语义重叠 → MAJOR（doc provenance） |

## 2. 逐列语义矩阵（B 组：同名字段不同语义 / 跨库双实现）

| 列/对象 | 语义 A | 语义 B | 分类/严重度 |
|---|---|---|---|
| operations.state（aegistrust SQLite） | 网关本地 operation 责任链（authorityprotocol 22 态） | 与 cloud MySQL operations.status（16 态）同名不同库不同词表 | NAMESPACE_SAFE_REUSE（不同引擎）+ 跨节点语义分叉风险 → HIGH（跨节点行为不同） |
| offline_dk_leases.status | MySQL: CHECK 5 态（ACTIVE/CONSUMED/EXPIRED/REVOKED/EXHAUSTED） | aegistrust SQLite: status TEXT 无约束 + lease_json | SHADOW_AUTHORITY（离线授权双实现，约束强度不同）→ HIGH |
| offline_dk_use_slots.status | MySQL CHECK（UNUSED/CONSUMED/RECONCILED/INVALID） | aegistrust SQLite use_slots 无 status 列（lease_id+slot 主键） | SHADOW_AUTHORITY → HIGH |
| v2x_allocations.status | MySQL CHECK（ACTIVE/EXHAUSTED/EXPIRED/REVOKED） | aegistrust SQLite 无 status（allocation_json 内嵌） | SHADOW_AUTHORITY → HIGH |
| governance_authorization_grants.state / chain_status | state 默认 'PENDING_CHAIN'、chain_status 默认 'PENDING'（up102.go:19-20） | 与 vehicle.go 写入的 PENDING_RECEIPT、gateway_identities.chain_registration_status(PENDING_CHAIN_REGISTRATION) 同为"链上待确认" | SAME_ID_DIFFERENT_CONTENT（4 变体）→ HIGH |
| gateway_identities.key_status | 钥匙生命周期（ACTIVE/REVOKED/ROTATED，up50 默认 ACTIVE） | 被 vehicle.go:562-575 写入 bindingStatus（PENDING_RECEIPT/CHAIN_UNAVAILABLE）→ 语义过载；冲突检查按 'PENDING_CHAIN' 匹配（vehicle.go:449-466）永远命中不了 | SAME_ID_DIFFERENT_CONTENT / RUNTIME_SOURCE_DRIFT → HIGH |
| gateway_identities.identity_status | otaprechecksvc:353 查询（不存在列） | live DB 无此列 | RUNTIME_SOURCE_DRIFT（幻影列）→ HIGH |
| evidence_batches.status | BATCHED/PENDING_RECEIPT/ANCHORED/FAILED（worker + evidence_extra.go:509/:563/:576/:590；anchor worker:219/:229/:263/:268） | 前端另含 TX_SUBMITTED/CHAIN_UNAVAILABLE/MOCK_ONLY（evidence.ts:12）；auditunifiedsvc:300 读 TX_SUBMITTED 无写者 | SAME_ID_DIFFERENT_CONTENT（读无写者 token）→ MAJOR |
| settlement_outbox.status | PENDING(INSERT)/SETTLED(store.go:212)/BLOCKED(store.go:224) | 自洽 | NAMESPACE_SAFE_REUSE |
| evidence_anchor_receipt.status | varchar(32) NOT NULL 无默认无 CHECK（up74） | 写者未审计到（up74 建表） | UNKNOWN_PROVENANCE → MAJOR |
| keri_control_transitions.status | CHECK 8 态（CRYPTO_VERIFIED/PROPOSED/BACKER_QUORUM/FINALIZED_PENDING_ACK/ACTIVE/ERROR/BLOCKED/FORKED，up105） | BLOCKED/FORKED 与 operations 终态 BLOCKED/FAILED 不同义 | SAME_VERSION_DIFFERENT_SEMANTICS（token 级）→ MAJOR |
| control_remediation_requirements.status | CHECK（OPEN/SATISFIED/EXPIRED/SUPERSEDED，up108）；minimum_action CHECK（ROTATE/RECOVER/SUSPEND/REVOKE_CAPABILITY） | 自洽 | NAMESPACE_SAFE_REUSE |
| eligibility_profiles.status | CHECK（ACTIVE/RESTRICTED/PROBATION/SUSPENDED/REVOKED/EXPIRED，up82） | 自洽 | NAMESPACE_SAFE_REUSE |
| ota_access_grants.status | 'ACTIVE'（ota_extra.go:690 INSERT） | CR-14:12 点名"ota_access_grants 无 revoke 写者" | STALE_COPY/写者缺失 → MAJOR |
| dkv29_use_slots.vehicle_state / phone_state | CHECK（UNSEEN/ACCEPTED/EXECUTED/REJECTED/EXECUTION_FAILED；FREE/RESERVED/PRESENTED/USED/ABORTED_BURNED） | 自洽（up70） | NAMESPACE_SAFE_REUSE |
| v2x_observation_locations.location_integrity_state / trajectory_state | CHECK（TRUSTED/DEGRADED/SUSPECT/UNTRUSTED；PLAUSIBLE/DEGRADED/IMPLAUSIBLE/INSUFFICIENT_DATA，up84） | TRUSTED token 与 gateways.trust_status 的 VERIFIED 系、前端 TrustStatus 的 TRUSTED 系三方不一致 | token 级冲突 → MAJOR |

## 3. 通用字段语义要点（status/state/active/verified/trusted/finalized/epoch/sequence/version/hash/owner/source/authority/created_at/updated_at）

- `status` vs `state`: 同仓库内同一语义（operation 生命周期）被命名为 status（MySQL operations）与 state（aegistrust SQLite operations、settlement_record.state、governance_authorization_grants.state）→ 列名语义身份不统一（ORDERING_CONFLICT 级命名分歧，owner 需定命名规范）。
- `verified`（布尔, control_events）vs `VERIFIED`（字符串, trust_status）vs `verified_at`: 三处不同型别/语义。
- `finalized`（布尔, evidence_anchor_receipt）vs `finalized_at`（时间, settlement_record）: 同名根词两义。
- `epoch`: chain_control_epoch / capability_epoch / binding_epoch / v2x epoch 各表独立自洽（token 复用）。
- `sequence`/`version`: 乐观锁版本（control_states.version=1、policy_version、authority_version）与链序列（sequence_number、kel_sequence）混用，无统一前缀 — MINOR。
- `hash`/`digest`: event_hash/current_hash/latest_event_digest/previous_state_digest/snapshot_digest 各域独立，SHA-256 语义一致 — NAMESPACE_SAFE_REUSE。
- `owner`/`source`/`authority`: vehicles.owner（字符串）、settlement_record.submitter_id、control_states.source_verifier_instance、gateway_identities（无 owner 列）— "权威来源"语义分散在多个列名，无统一身份 → MINOR/MAJOR。
- `created_at`/`updated_at`: 一致惯例 — IDENTICAL_COPY。

## 4. 结论（Area E）

- Q5 交叉确认: 同状态列不同状态机存在于 6 处（见 04 矩阵 §3）；本矩阵补充证据: 同一列被不同调用方赋予不同意义的最硬案例 = ①ota_campaigns.status（STARTED vs RUNNING）、②gateway_identities.key_status（钥匙态 vs 绑定态）、③gateway 绑定域的 binding_status（幻影列）vs status（真列）、④evidence_events.status/anchor_status 双列、⑤firmware_releases.status 双生命周期、⑥gateways.trust_status 后端 VERIFIED vs 前端 TRUSTED。
- 高风险通用字段（status/state/verified/trusted/finalized）在库内无统一 registry 管辖；live DB 中 16 个点名状态列仅 operations/control_states/keri_control_transitions/control_remediation_requirements/eligibility_profiles/offline_dk_* /v2x_* 等有 CHECK，其余靠代码纪律，且纪律已被证伪。
- 跨库双实现（cloud MySQL vs aegistrust SQLite 的 offline_dk_leases/use_slots/v2x_allocations/operations）构成 SHADOW_AUTHORITY 级风险：同逻辑对象两处存储、约束与词表不同，需 owner 裁定唯一权威库。
