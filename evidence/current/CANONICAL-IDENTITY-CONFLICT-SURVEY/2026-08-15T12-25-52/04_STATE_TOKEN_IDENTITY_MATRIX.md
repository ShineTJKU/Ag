# 04 — STATE TOKEN IDENTITY MATRIX（AREA D）

> 任务: CANONICAL-IDENTITY-CONFLICT-SURVEY / AREA D — STATE TOKEN IDENTITIES
> 模式: STRICT READ-ONLY（只调查，不修复，不选 canonical）
> 调查基线: feature/rm2-01b-keri-go @ 67e8ef23（会话内被推进至 fdf9dc3a，均为 governance docs 提交，不影响本调查代码结论）; live DB: docker aegisdrive-rm2-mysql :33308 / aegisdrive_rm2_test（已应用 kb 变体 103-108 + 109）; kb 线 refs: kb01..kb10（HEAD 940024dc..df85ffe3）; backend-bugfix-wave-a @ 7cba8c91
> 方法: 全仓状态词 grep（DB CHECK / Go enum / C++ header / API DTO / frontend type / docs contract / worker 常量），逐列核对 writer/reader/DDL，并对照 live DB information_schema（CHECK / column / trigger）
> 说明: migration 103–108 在 kb01..kb10 内同名文件逐版本 SHA256 一致（up103=18ed627a…, up104=8b201ff2…, up105=0831bd88…, up106=68529794…, up107=7e0e0eb4…, up108=ab295e1e…），变体表现为"哪些分支登记了哪些版本号"（kb01-04 止于 104，kb05 止于 106，kb06-07 止于 107，kb08-10 止于 108）而非同名文件内容分叉；up109 仅存在于 backend-bugfix-wave-a。该问题属 migration 身份域（另域），此处仅记录 103-108 引入的状态列。

---

## 1. 状态词族总览（token → 出现面）

| Token | DB/Go/C++/前端/Docs 出现面（节选） | 是否同义 | 判断 |
|---|---|---|---|
| STARTED | ①ota_campaigns.status 写者(HTTP StartCampaign) ②frontend CampaignStatus ③CR-009/CR-14 文档 | ②③认 STARTED 为 campaign 运行态；①是唯一写者但③文档称应淘汰 | SAME_ID_DIFFERENT_CONTENT（同列双状态机） |
| RUNNING | ①ota_campaigns.status 写者(ApplyAction START/RESUME) ②healthmatrixsvc 读者 ③frontend InstallTaskStatus ④docs 规范表(READY→RUNNING) | ①与①自相矛盾（同列两写者）；②读 RUNNING 但前端 CampaignStatus 无 RUNNING | SAME_ID_DIFFERENT_CONTENT |
| PENDING | evidence_events.anchor_status 默认 / keri_governance_projection.projection_status 默认 / governance_authorization_grants.chain_status 默认 / ota_install_tasks 任务态 / settlement_record 前置态(evidencev29) | 各表自洽，token 复用但语义随表不同 | NAMESPACE_SAFE_REUSE（token 级） |
| PENDING_CHAIN / PENDING_RECEIPT / PENDING_CHAIN_REGISTRATION / CHAIN_UNAVAILABLE | 见 §2.3 | 同一"链上绑定未确认"语义 4 种 token | SAME_ID_DIFFERENT_CONTENT（同域 token 分叉） |
| ACTIVE | vehicles/gateways/gateway_identities/digital_key_grants/eligibility_profiles/offline_dk_leases/v2x_allocations/control_states/keri_control_transitions | 表内自洽；跨表通用词 | NAMESPACE_SAFE_REUSE（通用词） |
| ANCHORED | evidence_events.anchor_status / evidence_batches.status / settlement_record.state(evidencev29) / operations.status(16态) / firmware_releases.status / chain_anchors.anchor_status / gateway OTA 阶段(kOTAPhaseAnchored) | 每列一个语义，token 相同 | NAMESPACE_SAFE_REUSE（token 级）+ 见 §2.6 例外 |
| BLOCKED | operations.status(16态=终态) / keri_control_transitions.status(链步态) / settlement_outbox.status / authorityprotocol(中段退出) | BLOCKED 在 operations 是终态异常汇，在 kct 是链步中间态，在 authorityprotocol 是授权中段退出 | SAME_VERSION_DIFFERENT_SEMANTICS（同 token 不同图位置） |
| FAILED | operations.status / evidence_events.anchor_status / evidence_batches.status / ota_campaigns.status(frontend) / OVB 会话 | 通用异常词 | NAMESPACE_SAFE_REUSE |
| FROZEN | authorityprotocol.OperationState(StateFrozen) / CR-14(otainstalltaskssvc FROZEN 阻塞 CLOSE) / OVB 会话 | 仅 authorityprotocol + 文档；cloud DB CHECK 不含 FROZEN | SAME_ID_DIFFERENT_CONTENT（一库认可、一库拒绝） |
| CREATED | ota_campaigns.status 默认 / evidence_events.status 默认 / frontend CampaignStatus | 两处自洽 | NAMESPACE_SAFE_REUSE |
| VERIFIED / UNVERIFIED | gateways.trust_status 写者(vehicle.go) / gateway_identities.trust_status | 后端写 VERIFIED；前端 TrustStatus 用 TRUSTED/UNTRUSTED | SAME_ID_DIFFERENT_CONTENT（前后端词汇错位） |
| LOCAL_ONLY | C++ evidence_policy.hpp 默认 / frontend EvidenceAnchorStatus / evidence_extra.go WHERE 子句 | 网关本地锚状态；cloud DB 默认 PENDING，写者用 UPLOADED | SAME_ID_DIFFERENT_CONTENT（锚状态入口词不一致） |
| WAITING_GATEWAY | vehicle_gateway_bindings.status DB 默认 / C++ binding_status 默认 | 一致 | IDENTICAL_COPY |
| BOUND | gateways.status 提升态(vehicle.go) | 单写者 | 单源 |
| CLOSED | ota_campaigns.status(otainstalltaskssvc CLOSE) / control_states.status(7态) / OVB | 各表自洽 | NAMESPACE_SAFE_REUSE |

---

## 2. 冲突明细

### 2.1 D-1 ota_campaigns.status — 同列双状态机（STARTED vs RUNNING）【OTA-F04 独立复核：确认存在】

| 面 | 证据 |
|---|---|
| DB DDL | up27 默认 'CREATED'（apps/cloud-api-go/internal/infrastructure/migrations/migrations.go:2097-2115）；live DB 无 CHECK、无枚举约束 |
| 写者A(HTTP) | StartCampaign 写 'STARTED'/'STARTED_WITH_ERRORS'（apps/cloud-api-go/internal/http/handlers/ota_extra.go:591-599 注释、:714-727 UPDATE） |
| 写者B(服务) | ApplyAction START/PAUSE/RESUME 写 'RUNNING'/'PAUSED'，REVOKE→'REVOKED'，CLOSE→'CLOSED'（apps/cloud-api-go/internal/application/otainstalltaskssvc/service.go:600-605、:620、:716） |
| 读者1 | healthmatrixsvc 计数 status='RUNNING'（apps/cloud-api-go/internal/application/healthmatrixsvc/service.go:345） |
| 读者2 | keygrantsvc 白名单 status IN ('CREATED','STARTED','PAUSED')（apps/cloud-api-go/internal/application/keygrantsvc/service.go:168、:355）→ RUNNING/STARTED_WITH_ERRORS 拿不到 key-grant（死锁，文档点名） |
| 前端 | CampaignStatus = 'CREATED'|'STARTED'|'PAUSED'|'COMPLETED'|'REVOKED'|'FAILED'|'UNKNOWN'（apps/console-web/src/types/api/ota.ts:12；OtaCampaignView.vue:621-625）— 无 RUNNING/STARTED_WITH_ERRORS/CLOSED |
| 文档契约 | CR-009:25（OTA-F04 双状态机）、CR-009:59（收敛为 DRAFT/READY/RUNNING/PAUSED/COMPLETED/FAILED/CANCELLED）；BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:852-856（READY→RUNNING→PAUSED/COMPLETED/FAILED）、:872（不做简单 STARTED→RUNNING 全表替换）、:928（STARTED/RUNNING 不再并存）；CR-14:12（双状态机致 keygrantsvc 白名单死锁，RUNNING/STARTED_WITH_ERRORS 永远拿不到 key-grant） |

结论: 同一对象（ota_campaigns.status）两个写者分别用 STARTED 与 RUNNING 表达"已启动"，且 DB 无 CHECK 仲裁；读者/前端/文档三方各认一半词汇 → SAME_ID_DIFFERENT_CONTENT，HIGH（跨节点行为不同 + 授权死锁）。

### 2.2 D-2 operations.status / operations.state — 三套"Operation 状态机"并存

| 面 | 证据 |
|---|---|
| 9态(历史) | up77 chk_operations_status: REQUESTED/AUTHORIZED/EXECUTING/EXECUTED/EVIDENCED/ANCHORED/SETTLED/TRANSITIONED/COMPLETED（migrations.go:4352-4360） |
| 16态(DB/规范) | up83 chk_operations_status_16: RECEIVED…COMPLETED + BLOCKED/FAILED（up83.go:109-122）；live DB 即 16 态 |
| 规范A | packages/canonical/operationstate/operationstate.go:16 态 + Order（自称 "SINGLE canonical Operation Lifecycle"） |
| 规范B | packages/authorityprotocol/protocol.go:412-435 — 22 态 OperationState（+FROZEN/ACCEPT_RECHECK/ACCEPTED/UPLOAD_PENDING/UPLOADED）；:438-455 转移图 BLOCKED/FROZEN 为 AUTHORIZING 的中段退出（非终态） |
| 第三实现 | apps/aegistrust-gateway-go SQLite operations.state（journal.go:57-76 DDL；:135/:161 写者）用 authorityprotocol 词汇；internal/operation/operation.go:21-24 又定义 RECEIVED/ANCHORED/SETTLED/TRANSITIONED 子集 |
| 写者 | operationssvc 入口 RECEIVED（operationssvc/service.go:67）；digital_key_offline_reconcile.go:192/:534；gateway_execution_result.go:136；settlement worker 推进至 COMPLETED（settlement/store.go:249） |

结论: 两个 Go 包都自称 operation 状态机权威（MULTI_CANONICAL）；DB CHECK 只认 16 态；aegistrust 网关（SQLite 独立库）可持有 FROZEN/UPLOAD_PENDING 等 16 态不认的 token → 跨节点状态语义可分叉。HIGH。

### 2.3 D-3 车辆↔网关绑定域 — 4 种"链上绑定未确认"token + 幻影列读取

| token | 出现面 |
|---|---|
| PENDING_CHAIN | governance_authorization_grants.state 默认（up102.go:19）；vehicle.go:449-466 冲突检查读 gateway_identities.key_status IN ('ACTIVE','PENDING_CHAIN')；runtime_status_contract.md:39（规范 #1） |
| PENDING_RECEIPT | vehicle.go:489-500 绑定写者实际写入（bindingStatus="PENDING_RECEIPT"/"CHAIN_UNAVAILABLE"）；vehicle.go:471-475 绑定冲突检查读 status IN ('ACTIVE','PENDING_RECEIPT')；runtime_status_contract.md:40（规范 #2） |
| PENDING_CHAIN_REGISTRATION | gateway_identities.chain_registration_status 默认与写者（vehicle.go:556-558；live DB 默认） |
| CHAIN_UNAVAILABLE | vehicle.go:495 bindingStatus；gateway_identities.chain_registration_status；evidence_extra.go 锚状态 |

幻影列: otaprechecksvc 读 vehicle_gateway_bindings.binding_status（service.go:200/:319/:336/:391/:393）与 gateway_identities.identity_status/:revoked（service.go:353）——live DB 与全部 ref 的 DDL 均无这些列（live DB vehicle_gateway_bindings 只有 status；gateway_identities 无 identity_status/revoked）→ 查询必报 1054，走 isTableMissing 之外的错误分支返回 NOT_CHECKED（service.go:364-367），绑定/身份门禁实际失效。RUNTIME_SOURCE_DRIFT + SAME_ID_DIFFERENT_CONTENT，HIGH（授权门静默降级）。

### 2.4 D-4 gateways 四状态列 — 前后端词汇错位

| 列 | 后端写者/读者 | 前端类型 | 冲突 |
|---|---|---|---|
| status | ACTIVE(默认/outbox.go:585)、BOUND(vehicle.go:606-610)、REVOKED(governance.go:364) | (fleet.ts 未直接映射) | 单列多值，前端无 BOUND |
| online_status | ONLINE/OFFLINE（vehicle.go:553/:608/:679/:687） | OnlineStatus='ONLINE'\|'OFFLINE'\|'PROFILE_STALE'\|'UNAVAILABLE'（fleet.ts:16） | 后端子集 ⊂ 前端 |
| trust_status | UNVERIFIED/VERIFIED（vehicle.go:544-548/:608） | TrustStatus='TRUSTED'\|'UNTRUSTED'\|'UNVERIFIED'\|'PROFILE_STALE'（fleet.ts:19） | **TRUSTED/UNTRUSTED 后端从不写；VERIFIED 前端类型没有** → SAME_ID_DIFFERENT_CONTENT |
| runtime_status | IDLE 默认（migrations.go:2066） | 前端 runtime.ts RuntimeStatus='PASS'\|'FAIL'\|…（验证结果语义，同名不同义） | token 名撞车，语义无关 |

### 2.5 D-5 vehicles.status / vehicles.ota_status

- status 写者: 'ACTIVE'（vehicle.go:69/:596，outbox.go:603）、'REVOKED'（governance.go:353）；读者: ACTIVE/INACTIVE/MAINTENANCE（fleet.go:17/:20）。
- 前端 VehicleStatus='ACTIVE'\|'INACTIVE'\|'MAINTENANCE'\|'UNKNOWN'（fleet.ts:10）— **无 REVOKED**，governance.ts GovernanceEntityStatus 又是 'ACTIVE'\|'DISABLED'\|'REVOKED' — 同一实体两套前端词汇。
- ota_status 写者: 'INSTALLED'（evidence.go:195）；读者: PENDING/RECEIVED/COMPLETED/FAILED（fleet.go:32-42）；前端 OtaStatus（fleet.ts:13）含 UP_TO_DATE/SIMULATOR_UNAVAILABLE 且无 COMPLETED → SAME_ID_DIFFERENT_CONTENT（MAJOR，UI 真值偏离）。

### 2.6 D-6 evidence_events — 双状态列 + anchor_status 入口词分叉

- 双列: `status`（默认 CREATED，up14）+ `anchor_status`（默认 PENDING，live DB）。live DB 数据实测 status∈{CREATED,UPLOADED}、anchor_status 空。
- anchor_status 写者: evidencesvc:125、raw.go:376、command/worker.go:548、digitalkey/worker.go:805 一律 'UPLOADED'；evidence worker BATCHING/BATCHED/UPLOADED；anchor worker ANCHORED/FAILED/PENDING_RECEIPT（worker.go:158/:519/:742）；evidence_extra.go:515/:566/:579/:593。
- 读者额外认 PENDING_RECEIPT/UPLOADED/BATCHED（opssvc:452）、LOCAL_ONLY（evidence_extra.go:289 WHERE 子句）。
- C++ 网关默认 LOCAL_ONLY（evidence_policy.hpp:21）；前端 EvidenceAnchorStatus 含 LOCAL_ONLY/PENDING_RECEIPT/CHAIN_UNAVAILABLE/HASH_CHAIN_BROKEN/MOCK_ONLY（evidence.ts:9）。
- 结论: 同一表两套状态列（status vs anchor_status）；anchor_status 入口词（PENDING 默认 vs UPLOADED 写者 vs LOCAL_ONLY 设备态 vs PENDING_RECEIPT 读者）不一致 → MAJOR（SAME_ID_DIFFERENT_CONTENT；无 CHECK 允许全部共存）。

### 2.7 D-7 firmware_releases.status — 双生命周期覆盖（CR-14 独立复核：确认）

- 写者: 'UPLOADED'(INSERT, otasvc:254) → 'PUBLISHED'（otasvc:319，仅 UPLOADED 可发布）；链回写 'ANCHORED'（ota.go:355）、'PENDING_RECEIPT'（ota.go:363）。
- 前端 FirmwareStatus='UPLOADED'\|'PUBLISHED'\|'ANCHORED'\|'PARTIAL'\|'REVOKED'（ota.ts:9）— PENDING_RECEIPT 前端不认；CR-14:12 点名 ANCHORED 覆盖 PUBLISHED 不可恢复。MAJOR。

### 2.8 D-8 digital_key_grants.status / offline_dk_leases（双实现）

- digital_key_grants.status: 写者 ACTIVE(INSERT,digitalkeyopssvc:297)/REVOKED(:334)/EXPIRED(:366)；live DB 默认 ACTIVE，无 CHECK；小状态机自洽。NAMESPACE_SAFE_REUSE。
- offline_dk_leases: MySQL 有 CHECK chk_odkl_status（ACTIVE/CONSUMED/EXPIRED/REVOKED/EXHAUSTED，live DB）；aegistrust-gateway-go SQLite 同名单表 status TEXT 无约束（journal.go DDL）→ 同逻辑对象双实现、约束强度不同 → SHADOW_AUTHORITY（HIGH，离线钥匙授权权威分裂）。

### 2.9 D-9 control_states.status + keri 链态

- up80 CHECK 7 态（ACTIVE/ROTATING/DISPUTED/FORKED/RECOVERY_REQUIRED/REVOKED/CLOSED）；live DB 一致。
- 写者: cloud-workers-go/internal/controlstate/sql_store.go:151/:234/:283（含**自建同名表 DDL + 同 CHECK**，sql_store.go:54 —— worker 侧影子 DDL，无 up103/106 的 kel_* / chain_* 列）；keri/rebuild.go:157。
- 读者: aegistrust authority.go:163 只认 status=="ACTIVE"。
- keri_control_transitions.status（up105）CHECK: CRYPTO_VERIFIED/PROPOSED/BACKER_QUORUM/FINALIZED_PENDING_ACK/ACTIVE/ERROR/BLOCKED/FORKED；BLOCKED/FORKED 与 operations 的 BLOCKED/FAILED 终态语义不同 → SAME_VERSION_DIFFERENT_SEMANTICS（token 级）。control_states.chain_status / keri_governance_projection.projection_status（up106/107）无 CHECK。MAJOR（治理/registry doc provenance）。

### 2.10 D-10 settlement_record.state/result/decision

- state 词汇 = evidencev29.SettlementState 9 态（settlement.go:38-46: PROPOSED…ANCHOR_PENDING/ANCHORED/EVALUATING/SETTLED_TRUSTED/SETTLED_UNTRUSTED），无 DB CHECK（live DB）；up79 trigger 强制 SETTLED* 须有真锚（live DB 触发器中存在）。
- ANCHORED/ANCHOR_PENDING token 与 evidence_events.anchor_status、operations.status 同 token 不同义 → token 级 NAMESPACE_SAFE_REUSE，但 result/decision 与 state 三列并存且语义重叠（worker.go:290-306 decision=s.Result）。MAJOR。

### 2.11 D-11 gateway_identities — 5 个状态列 + key_status 语义过载

- 列: key_status / status / binding_status / trust_status / chain_registration_status（up50 + up53/up102；live DB 一致）。
- 过载: enrollment 把 key_status=status=binding_status=bindingStatus（vehicle.go:562-575），bindingStatus 可为 PENDING_RECEIPT/CHAIN_UNAVAILABLE → key_status 被写入绑定状态而非钥匙生命周期态；而冲突检查按 key_status IN ('ACTIVE','PENDING_CHAIN') 匹配（vehicle.go:449-466）→ PENDING_CHAIN 永远匹配不到（写入的是 PENDING_RECEIPT）→ 重复指纹/重复绑定防护失效。HIGH。

---

## 3. 结论

- Q5（同状态列不同状态机）: **有，且为硬事实** — ①ota_campaigns.status（STARTED 写者 vs RUNNING 写者 vs 前端 7 词），②operations.status（9 态→16 态 迁移 + operationstate 16 态 vs authorityprotocol 22 态 vs aegistrust 子集），③gateway 绑定域（PENDING_CHAIN/PENDING_RECEIPT/PENDING_CHAIN_REGISTRATION/CHAIN_UNAVAILABLE），④evidence_events.status vs anchor_status 双列双生命周期，⑤firmware_releases.status 双生命周期（PUBLISHED 被 ANCHORED 覆盖），⑥gateways.trust_status 后端 VERIFIED 系 vs 前端 TRUSTED 系。
- 无 CHECK 约束的高风险状态列（live DB）: ota_campaigns.status、vehicles.status、gateways.*（4 列）、vehicle_gateway_bindings.status、evidence_events.status/anchor_status、digital_key_grants.status、settlement_record.state/result/decision、control_states.chain_status、gateway_identities.* — 状态词法完全靠代码纪律，当前代码纪律已被 2.1/2.3/2.6/2.11 证伪。
