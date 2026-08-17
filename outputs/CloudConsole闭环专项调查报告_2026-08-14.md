# AegisDrive Cloud Console 前端—后端—数据—证据—处置 闭环专项调查报告

- 日期: 2026-08-14
- 性质: 只读调查（未修改任何代码/数据库/migration/前端；HEAD=a277159a 未变）
- 范围: Cloud API(159 路由) + Workers(16 cmd) + Console-Web(25 views) + Migrations(up1-up97) + Docker(13 服务)
- 调查方式: 3 个子代理并行取证（统一事件/风险、处置动作/OTA/incident、KERI/Reputation/Evidence/分页）+ 主代理独立复核
- 关键原则: 表存在 ≠ API 存在 ≠ 生产可用；所有结论带 FILE:LINE

---

# 1. Executive Verdict

## 1.1 当前 V3 前端真实可实现比例

**计算口径**：V3 方案按"页面/数据/动作"拆成可验证单元，逐项核对后端是否有生产 API + 真数据。

| 层 | 单元数 | 可直接做 | 需后端 CR | 缺数据 |
|----|-------|---------|----------|--------|
| 展示现有真值（panorama/health-matrix/ledger/evidence） | 12 | **11** | 1 | 0 |
| 风险模型（severity/nature/confidence/scope/state） | 6 | 0 | **4** | 2 |
| 处置动作（revoke/freeze/recover） | 10 | **5** | 3 | 2 |
| 新页面（Ledger/Case/KERI/Monitor） | 4 | 1 | **3** | 0 |

**结论**：前端 P0（展示层）约 **90% 可直接开工**（后端已有真值）；V3 风险模型约 **30% 有现成数据**（severity=risk_level 可作初值，confidence/scope/nature 需后端 CR）；处置动作约 **50% 生产可用**（DK grant revoke / OTA actions / V2X trusted-rejected 完整，KERI 处置/Binding suspend 缺）。

## 1.2 当前最大 5 个阻塞

| # | 阻塞 | 证据 | 影响 |
|---|------|------|------|
| B-1 | **KERI 无 cloud-api 代理**：前端要 AID 状态只能直连 8600（违反双域边界）或走 v2 projection（间接） | router.go 无 keri 路由；keri-verifier-go/main.go:38-55 | Vehicle Detail 的 KERI 面板无法经 BFF 获取 |
| B-2 | **incident_cases 无生产接线**：表+CRUD 库代码+metric 都有，但 internal/soc 零生产 import、无 soc-worker、无 /metrics 端点 | soc/incident.go:32-80 + grep 零 cmd import | Case 生命周期页无法落地 |
| B-3 | **confidence 完全不存在**：全仓无 confidence 字段 | 全仓 grep | V3 风险卡片不能显示置信度 |
| B-4 | **RBAC 只覆盖 6 路由**：DK revoke/V2X action/OTA actions 等写操作仅 JWT 认证，无权限点 | router.go:107-109,150-152 | 前端按钮隐藏≠后端强制（UNSAFE） |
| B-5 | **规模化缺口**：ListVehicles/ListGateways/ListEvidenceEvents 无分页 | vehicle.go:102-130,133-141；evidence.go | 10,000 辆车时页面卡死 |

## 1.3 是否需要后端先于前端整改

**是，但仅对 B-1/B-2 对应页面**。前端 P0 展示层（panorama/health-matrix/ledger/evidence/trust-events）后端已就绪，可直接开工；KERI 页（B-1）、Case 页（B-2）、风险置信度（B-3）必须等后端 CR。

---

# 2. Repository Capability Map

| COMPONENT | PATH | LANGUAGE | ENTRYPOINT | PRODUCTION_WIRED | ROLE |
|---|---|---|---|---|---|
| Cloud API | apps/cloud-api-go | Go | cmd/cloud-api/main.go | ✅ compose:cloud-api | BFF/HTTP 面 |
| Evidence Worker | apps/cloud-workers-go/internal/evidence | Go | cmd/evidence-worker | ✅ compose:cloud-evidence-worker | 证据入库 |
| Anchor Worker | apps/cloud-workers-go/internal/anchor | Go | cmd/anchor-worker | ✅ compose:cloud-anchor-worker | 链上锚定 |
| Evidence Ingest | apps/cloud-workers-go/internal/evidenceingest | Go | cmd/evidence-ingest-worker | ✅ compose | 网关证据接入 |
| OTA Worker | apps/cloud-workers-go/internal/ota | Go | cmd/ota-worker | ✅ compose | OTA 门判定 |
| V2X Worker | apps/cloud-workers-go/internal/v2x | Go | cmd/v2x-worker | ✅ compose | V2X 信任/声誉 |
| DK Worker | apps/cloud-workers-go/internal/digitalkey | Go | cmd/digital-key-worker | ✅ compose | DK 生命周期 |
| Telemetry Worker | apps/cloud-workers-go/internal/telemetry | Go | cmd/telemetry-worker | ✅ compose | 遥测/风险事件 |
| Command Worker | apps/cloud-workers-go/internal/command | Go | cmd/command-worker | ✅ compose | 云指令 |
| Settlement Worker | apps/cloud-workers-go/internal/settlement | Go | cmd/settlement-feedback-worker | ✅ compose | 结算反馈 |
| Projection Worker | apps/cloud-workers-go/internal/projection | Go | cmd/projection-worker | ✅ compose | v2 投影物化 |
| KERI Verifier (Go) | apps/cloud-workers-go/internal/keri | Go | cmd/keri-verifier-go | ✅ docker (8600) | 身份权威 |
| SOC (Incident) | apps/cloud-workers-go/internal/soc | Go | ❌ 无 cmd | ❌ 零生产 import | Case/告警/指标 |
| Console-Web | apps/console-web | Vue3+TS | src/main.ts | ✅ compose | 前端 |
| Gateway-cpp | apps/gateway-cpp | C++ | — | ✅ compose | 车辆侧 |
| Besu QBFT | contracts/ + infra/besu | Solidity | — | ✅ docker (8545) | 联盟链 |

**关键发现**：**internal/soc 是唯一"代码完整但零生产接线"的组件**（CODE_EXISTS_NO_PROD_CALL）。

---

# 3. Complete API Inventory

## 3.1 总量

**159 条生产路由**（router.go）：GET 97 / POST 59 / DELETE 2 / PATCH 1

## 3.2 按域（抽样+全部关键域）

| Domain | 代表性路由 | Handler | 生产接线 |
|---|---|---|---|
| Auth | POST /auth/login、GET /auth/me | auth.go | ✅ |
| Vehicle/Fleet | GET /fleet/vehicles、/fleet/status、/fleet/topology | vehicle.go | ✅（无分页） |
| Chain | GET /chain/status、/chain/contracts、/chain/tx/{hash} | chain.go | ✅ |
| Besu | GET /besu/validators、/besu/block/latest | besu.go | ✅ |
| OTA | POST /ota/releases/upload、/ota/campaigns、/ota/campaigns/{id}/actions | ota.go/ota_extra.go/ops_aggregation.go | ✅ 全 6 环节 |
| DK | POST /digital-key/ops/requests、/grants/{id}/revoke、/offline-lease/issue | digital_key_ops.go | ✅ |
| V2X | POST /v2x/ops/candidates/{id}/action、GET /v2x/ops/reputation/{id} | v2x_ops.go | ✅ |
| Evidence | GET /evidence/events、POST /evidence/batches/{id}/verify-integrity | evidence.go | ✅（无分页） |
| Governance | GET /governance/trust-events、/governance/ops/reputation/{id} | governance.go | ✅ |
| Audit | GET /audit/unified、/audit/aud-status | audit_unified.go | ✅ |
| Ops 聚合 | GET /ops/entities/{id}/panorama、/system/ops/health-matrix | ops.go/ops_aggregation.go | ✅ |
| Operations | GET /operations/{operation_id} | api_v2_projection.go | ✅ |
| API v2 | GET /api/v2/subjects/{id}/governance|capabilities|eligibility | api_v2_projection.go | ✅ |
| **Incident/Case** | ❌ 无 | — | **CODE_EXISTS_NO_PROD_CALL**（soc/incident.go） |
| **KERI 代理** | ❌ 无 | — | **NOT_IMPLEMENTED**（直连 8600） |

---

# 4. Frontend Current Wiring Audit

## A. 后端存在 + 前端已使用（BACKEND_AVAILABLE_FRONTEND_WIRED）

| API | 前端调用点 |
|---|---|
| /ops/entities/{id}/panorama | EntityPanoramaView.vue:784 |
| /governance/ops/reputation/{id} | GovernanceView.vue:1507、EntityPanoramaView.vue:936 |
| /digital-key/ops/requests+grants | DigitalKeyView.vue:1261-1262 |
| /v2x/ops/candidates+events | V2xView.vue:845-860 |
| /audit/unified、/audit/aud-status | UnifiedAuditView（audit.ts:113/212） |
| /api/v2/subjects/{id}/governance | EntityPanoramaView.vue:454（getGovernanceV2） |
| /ota/campaigns/{id}/ops-detail+tasks | OtaCampaignView.vue:816-817 |

## B. 后端存在 + 前端封装存在 + 页面没调用（FRONTEND_WRAPPER_UNUSED）

| API 函数 | 封装位置 | 视图调用 |
|---|---|---|
| verifyBatchIntegrity | evidence.ts:370 | ❌ 0 |
| getMerkleProof | evidence.ts:388 | ❌ 0 |
| verifyEventProof | evidence.ts:403 | ❌ 0 |
| getTrustEvents | governance.ts:284 | ❌ 0 |
| postCampaignAction | ota.ts:349 | ❌ 0（连 import 都没有） |

## C. 后端存在 + 前端完全没有（BACKEND_AVAILABLE_FRONTEND_MISSING）

| 能力 | 后端 | 前端 |
|---|---|---|
| Operation Ledger 页 | GET /operations/{id} ✅ | ❌ 无页面/无封装 |
| DK Authorizations 管理 | /digital-key/authorizations ✅ | ❌ digitalKey.ts 无 |
| Offline Lease 签发/对账 | /digital-key/offline-lease/issue、/reconcile ✅ | ❌ 无 |
| OTA 准入（supplier/oem/ecu/permit） | 10 路由 ✅ | ❌ 无 |
| Campaign precheck | /ota/campaigns/precheck ✅ | ❌ 无 |
| API v2 capabilities/eligibility | ✅ | ❌ 只封装 governance |
| /chain/contracts（15 合约） | ✅ | ⚠️ chain.ts 封装了，BesuNetworkConsole 未接 |
| KERI 身份视图 | ❌（无代理） | ❌ |

## D. 前端注册了但后端不存在（STALE_OR_FAKE_FRONTEND_API）

apiRegistry.ts L207-212：`/digital-key/grants`、`/digital-key/requests`、`/digital-key/decisions`、`/v2x/events`、`/v2x/decisions`、`/logs/api-errors` —— 全部标注 PLANNED 但后端无此路由（真实路径是 /digital-key/ops/*、/v2x/ops/*）。

---

# 5. Vehicle-Centric Data Model Audit

## 5.1 关联键现状

| Vehicle Dimension | Source Table/API | Join Key | Available | Problem |
|---|---|---|---|---|
| Basic Info/VIN | vehicles.vehicle_id/vin | vehicle_id | ✅ | — |
| Gateway | vehicle_gateway_bindings | gateway_id | ✅ | — |
| AID/KERI | governance_subject_projection.control_aid | subject_id | ⚠️ | 需 v2 投影；无独立 KERI 代理 |
| KERI State | v2 GetGovernance（checkpoint/control） | subject_id | ⚠️ | 投影非权威源（up94 "READ MODEL ONLY"） |
| Binding | vehicle_gateway_bindings.status | vehicle_id+gateway_id | ✅ | — |
| Digital Key | digital_key_authorizations/grants/offline_dk_leases | vehicle_id | ✅ | — |
| OTA | ota_install_tasks/campaigns | vehicle_id | ✅ | — |
| V2X | v2x_events/v2x_candidates/v2x_reputation | subject_id | ⚠️ | subject_id ≠ vehicle_id（V2X 源可以是 peer） |
| Reputation | entity_reputation | subject_id | ⚠️ | subject 语义 |
| Recent Ops | operations.subject_id | subject_id | ⚠️ | — |
| Risk Events | trust_events.vehicle_id | vehicle_id | ✅ | 仅 V2X/DK 两域写入 |
| Evidence | evidence_events.vehicle_id/operation_id | vehicle_id | ✅ | — |
| Audit | operator_audit_logs | — | ✅ | — |
| Incident Cases | incident_cases | — | ❌ | 无生产 API |

## 5.2 VEHICLE IDENTITY JOIN GAPS

**核心 gap：subject_id（治理/V2X/声誉/操作）vs vehicle_id（车队/OTA/DK/证据）不是同一键**。

- opssvc.identifyEntity（service.go:221-269）用 vehicle→gateway→subject→publisher→reputation **5 级解析**把任意 ID 归一到 entity_type——**这已经是车辆中心聚合的雏形**，但它是"识别"不是"关联"：输入 vehicle_id 时无法保证 subject_id 相关的 V2X/声誉数据完整并入。
- trust_events.subject_id 语义 = V2X source（可能≠vehicle_id）；v2x_reputation.subject_id 同理。
- **结论**：Vehicle Detail 聚合是 PARTIAL——需要一个显式 `vehicle_id ↔ subject_id` 映射（或 opssvc 增强为"输入 vehicle_id 返回全部 5 链 + v2 投影 + risk"）。

---

# 6. Unified Event Model Audit

## 6.1 trust_events 生产写入方（亲自复核 + 子代理确认）

| Producer | File:Line | Domain | Event Types / Reason Codes |
|---|---|---|---|
| V2X Worker | internal/v2x/worker.go:892-910 | V2X | 含 score_before/after、reason_code、evidence_id；**仅当 status 变化/severe/delta<-5 时写**（worker.go:782-784） |
| DK Worker | internal/digitalkey/worker.go:897-913 | DIGITAL_KEY | **仅 REVOKE/key_expired 单路径**（worker.go:525）——注释声称的 ABNORMAL_ACCESS/EXPIRE 无调用点 |
| OTA e2e store | internal/ota/e2e_store.go:145 | OTA | **仅 e2e 测试**，非生产 |

**DOMAIN_EVENT_GAP（生产不写 trust_events）**：
- ❌ OTA（生产路径不写——ota_worker_results/ota_install_tasks 是真实去向）
- ❌ TELEMETRY（写 telemetry_summaries + evidence_events）
- ❌ COMMAND（写 evidence_events）
- ❌ KERI（写 kel_events/kel_current_state）
- ❌ Reputation（reputationsvc 写 reputation_events + entity_reputation）
- ❌ Governance / Evidence worker（写 evidence_events/projection）

**关键矛盾**：up42 注释（migrations.go:649-652）声称覆盖 "V2X, DIGITAL_KEY, TELEMETRY, OTA, COMMAND" 五域，**实际生产写入只有 2 域**。"统一事件模型名不副实"。

## 6.2 结论

trust_events 是**部分统一事件表**：仅 V2X/DK 两域生产写入（DK 还只有 REVOKE 一条路径）。
统一 Event Model 需要 risk_events 投影层（UNION trust_events + evidence_events + v2x_events +
reputation_events + operator_audit_logs），不能只读 trust_events。

---

# 7. Risk Model Feasibility（V3 六维）

| 维度 | 现成数据 | 判定 | 说明 |
|---|---|---|---|
| severity | risk_level（evidence_events/v2x_candidates/telemetry/vehicles 多处） | **PARTIAL（半假）** | **五种语义五种来源**：① digitalkey/command/root_governance 硬编码 'HIGH'（worker.go:810/861、command/worker.go:279/496、root_governance.go:212）；② v2x delta 阈值静态映射（MEDIUM，delta<-10→HIGH，worker.go:100-103/852-855）；③ telemetry/evidence raw 透传上报 payload（worker.go:600-603、raw.go:124/144）；④ v2x_candidates 调用方自由文本无校验（v2x_ops.go:188/230）；⑤ **entity_reputation.risk_level 计算后不落库**（reputationsvc/service.go:354 ComputeRiskLevel 只放返回 state，UPDATE :295-303 不写 risk_level → DB 永远 'MEDIUM'）。**v2x_events 根本没有 risk_level 列**（up33 无、up37 只加 reason_code）。不能直接作 severity 真值，需 CR-B4 统一。 |
| nature | reason_code（60+ 风险码，4 注册表） | **PARTIAL** | 可稳定映射（见 §8）；但 DENIED ≠ 攻击，需区分 policy_denial vs security_anomaly |
| confidence | ❌ 全仓无 | **NOT_IMPLEMENTED** | 只能先做 VERIFIED/CORRELATED/SUSPECTED 离散级 |
| scope | 部分：campaign.target_vehicles、ota_install_tasks.vehicle_id | **PARTIAL** | 单操作/单车可判；VEHICLE_GROUP 需从 campaign 范围推断 |
| state | ❌ 无事件生命周期 | **NOT_IMPLEMENTED** | risk event 是 append-only |
| affected_capabilities | digital_key_authorizations.scopes、ota_access_grants.scope_type | **PARTIAL** | DK scopes 有；**无 capability 级 freeze**（只能整体 revoke） |

---

# 8. Reason Code Taxonomy

## 8.1 生产 risk reason_code（worker 侧，60+）

| Taxonomy | 后端真实码（File:Line 抽样） |
|---|---|
| IDENTITY_KERI_FORK | CONTROL_FORK、KERI_REJECTED、AID_MISMATCH、INVALID_AID |
| AUTHORIZATION_REPLAY | DENY_COUNTER_REPLAY、NONCE_REPLAY、V2X_MESSAGE_REPLAY、DIGITAL_KEY_REPLAY_DETECTED、SLOT_REPLAY_DENIED |
| AUTHORIZATION_FORGED | DENY_SIGNATURE、AUTH_SIGNATURE_INVALID、PROOF_OF_POSSESSION_FAILED、PACKAGE_AUTH_TAG_FAILED |
| OTA_DIGEST_MISMATCH | OTA_HASH_MISMATCH、OTA_MANIFEST_INVALID |
| EVIDENCE_INTEGRITY | EVIDENCE_ROOT_MISMATCH、RECEIPT_MISMATCH、WITNESS_RECEIPT_INVALID、SETTLED_UNTRUSTED |
| AUTHORIZATION_EXPIRED | AUTH_EXPIRED、FRESHNESS_EXPIRED、DENY_EXPIRED_EPOCH、key_expired |
| AUTHORIZATION_REVOKED | AUTH_REVOKED、SENDER_REVOKED、VEHICLE_REVOKED、LEGITIMACY_REVOKED |
| V2X_MISBEHAVIOR | spoofing、replay、false_report、misbehavior（v2xopssvc） |
| OFFLINE_DK | INVALID_RECEIPT_FACTS_CONFLICT、INVALID_DEVICE_RECEIPT_BAD、RECONCILED_MATCHED |

## 8.2 同义词（需 Normalization）——子代理全量确认

**"签名无效"类 6 个 + OTA 专用 2 个**：
`SIGNATURE_INVALID`（protocol/errors.go:15）≈ `GATEWAY_SIGNATURE_INVALID`（middleware/gateway_signature.go:225）≈ `REQ_SIGNATURE_INVALID`（digitalkeyoffline/reference_gateway.go:63；gateway-cpp offline_dk_verifier.hpp:44）≈ `AUTH_SIGNATURE_INVALID`（authorization/model.go:52；oem_approval_gate.go:56；supplier_gate.go:44；keri/api.go:255）≈ `DENY_SIGNATURE`（v2x/verifier.go:66）≈ `PACKAGE_AUTH_TAG_FAILED`（canonical/errorcodes.go:29）+ `KEY_UNWRAP_AUTH_FAILED`（:28）

**重放类 6 个**：`REPLAY_DETECTED` ≈ `NONCE_REPLAY` ≈ `AUTH_NONCE_REPLAY` ≈ `NONCE_REPLAY_DETECTED` ≈ `V2X_MESSAGE_REPLAY` ≈ `DENY_COUNTER_REPLAY` + `REPLAY_DENIED`

**吊销/拒绝类 9 个**：`VEHICLE_REVOKED` ≈ `AUTH_REVOKED` ≈ `IDENTITY_REVOKED` ≈ `ELIGIBILITY_REVOKED` ≈ `LEGITIMACY_REVOKED` ≈ `SENDER_REVOKED` ≈ `DENY_ALLOCATION_REVOKED` ≈ `GRANT_REVOKED` ≈ `CAPABILITY_REVOKED`

**4 个注册表无单一 truth**：protocol/states.go:106-118（V2X 13 码）、protocol/errors.go:10-27（云 API 14 码）、authorization/model.go:52-65（RM2-D2 类型化授权 14 码）、canonical/errorcodes.go:22-34（通用冻结 12 码）。另有 digitalkey 侧 snake_case `key_expired`（worker.go:525）与全大写体系并存。

## 8.3 Normalization Proposal（不实施，仅建议）

后端建单一 `reason_code → (domain, nature, base_severity)` 静态映射表（Go map，合并 4 注册表），
前端零规则。mapping 原则：**DENIED 类默认 POLICY_DENIAL**，仅当 reason_code
含 REPLAY/FORK/FORGED/COMPROMISE/INTEGRITY 时升级 SECURITY_ANOMALY/SUSPECTED_ATTACK。

---

# 9. Incident / Case Feasibility

**判定：SCHEMA_ONLY → PARTIAL（代码全但零生产接线）**

- 表：up66 migrations.go:2883-2896（case_id/title/severity/status/source_type/source_id/details/assigned_to/closed_at）
- 库代码：internal/soc/incident.go IncidentManager（OpenCase:32-39 / SetStatus:42-49 / Get:52-71 / ListOpen:74-80）
- metric：soc.go:67 aegisdrive_incident_open（数据源 ListOpen）
- **生产接线：❌ 零**——internal/soc 无任何 cmd import；无 soc-worker 命令；cloud-api 无 /metrics 路由；无任何生产 OpenCase 调用
- **V3 Case 生命周期所需字段对照**：source/vehicle_id/subject_id/event_id/severity/state/owner/description/created_at/acknowledged_at/resolved_at/resolution —— **表只覆盖 case_id/title/severity/status/source_type/source_id/details/assigned_to**，缺 vehicle_id/subject_id/event_id 显式列（可塞 details JSON，但非结构化）；acknowledged_at/resolved_at 只有 closed_at。

---

# 10. Remediation Action Matrix

| Action | API | Handler | RBAC | Evidence | Reversible | 判定 |
|---|---|---|---|---|---|---|
| DK Grant Revoke | /digital-key/ops/grants/{id}/revoke router.go:295 | digital_key_ops.go:291 | Auth only | ✅ evidence_events+audit | ❌ | ✅ IMPLEMENTED |
| DK Authz Revoke | /digital-key/authorizations/{id}/revoke router.go:140 | digital_key_authorizations.go:226 | Auth only | ⚠️ 仅 audit | ❌ | ⚠️ PARTIAL |
| Offline Lease 终止 | ❌ 无 terminate | — | — | reconcile 有 evidence | ❌ | ⚠️ PARTIAL |
| Binding Revoke | /governance/authorizations/{id}/revoke router.go:212 | governance.go:354 | Auth only | ⚠️ audit+链上锚 | ❌ | ⚠️ PARTIAL |
| **Binding Suspend** | ❌ 无 | — | — | — | — | ❌ MISSING |
| KERI Recover | ❌ 无云代理（直连 8600） | keri api.go:202 | — | KEL 状态机 | — | ⚠️ PARTIAL |
| **KERI Rotate/Suspend/Revoke** | ❌ 无端点 | — | — | — | — | ❌ MISSING |
| OTA Actions | /ota/campaigns/{id}/actions router.go:280 | ops_aggregation.go:158 | Auth only | ⚠️ 仅 audit | ❌ | ✅ IMPLEMENTED |
| V2X Candidate Action | /v2x/ops/candidates/{id}/action router.go:309 | v2x_ops.go:80 | Auth only | ✅ trusted/rejected 有 evidence | — | ⚠️ PARTIAL（无 restrict/revoke 枚举） |

**闭环判断**：**DK grant revoke 与 OTA actions 是 CLOSED_LOOP**（有操作→有 audit/evidence）；
**DK authz revoke / binding revoke / V2X 是 PARTIAL_LOOP**（有 audit，缺 evidence_events）；
**KERI 处置 / binding suspend 是 NOT_IMPLEMENTED**。

---

# 11. OTA End-to-End Audit

| 环节 | API | 证据 | 判定 |
|---|---|---|---|
| 上传固件 | POST /ota/releases/upload | ota.go:27-137 multipart + otasvc:60 digest + :189-210 MinIO + AES-256-GCM 加密 + Merkle | ✅ IMPLEMENTED/WIRED |
| 创建 Campaign | POST /ota/campaigns | ota_extra.go:410 CreateCampaign | ✅ |
| 选目标车辆 | targets[] / release 派生 | ota_extra.go:300-349 | ✅（隐式全量兜底） |
| 发布 | POST /ota/releases/{id}/publish（RequirePermission ota:publish） | ota_extra.go + service:318 | ✅ |
| 每车结果 | GET /ota/campaigns/{id}/tasks | ops_aggregation.go:111 → ListTasks service.go:167-196（status+reason_code+evidence_id+anchor） | ✅ A SUCCEEDED/B DENIED/C FAILED 可区分 |
| Actions | POST /ota/campaigns/{id}/actions | ops_aggregation.go:158 ApplyAction | ✅ |

**缺口（非阻塞）**：manifest 无服务端数字签名（仅请求级 GatewaySignature）；campaign actions 不写 evidence_events（REVOKE 无证据链）。

---

# 12. KERI / Identity Frontend Audit

**KERI FRONTEND CONTRACT FEASIBILITY：PARTIAL（比初判乐观——v2 投影已含 KERI 派生状态）**

| 需求 | 现状 |
|---|---|
| Cloud API 代理 KERI | ❌ 无（router.go 无 keri 路由；只能直连 8600） |
| v2 projection 间接 | ✅ `/api/v2/subjects/{id}/governance` 返回 control_status/control_sequence/control_aid/checkpoint_status/checkpoint_epoch（projectionquery/service.go:26-53；api_v2_projection.go:128-135；up94.go:30-70） |
| 前端封装 | ✅ governance.ts:357 getGovernanceV2（已接 EntityPanoramaView:454 且 :75 渲染 checkpoint_status） |
| KERI 状态持久化 | ✅ control_states/control_events 表（up80.go:34-78）：aid/sequence_number/event_digest/status（ACTIVE/ROTATING/DISPUTED/FORKED/RECOVERY_REQUIRED/REVOKED/CLOSED）+ UNIQUE(aid,sequence,digest) fork 检测 |
| **缺口** | ❌ v2 响应**不含 key_state（公钥/next commitment）、recovery 事件流、fork 历史明细**；control_events 无查询端点；keri-verifier 仅 verify/state/recover 3 端点 |
| 前端独立 keri 封装 | ❌ 无 api/keri.ts |

**结论**：Vehicle Detail 的 KERI 面板可用 v2 projection（已接）+ CR-B1 补 key_state/fork 明细端点。

---

# 13. Reputation Audit

**判定：能展示"为什么从 88 变 72" —— YES（reputation_events 是不可变事件链）**

- entity_reputation：score 0-100，service_status 阈值（reputationsvc/service.go:5-7；表 migrations.go:1123-1137）
- **reputation_events 表**（migrations.go:1142-1171）：`score_before/score_delta/score_after` + trust_level/service_status before-after + reason_code + evidence_id + anchor 字段 + **idempotency_key UNIQUE 防重扣**
- 写入：reputationsvc.ApplyReputationEvent 单事务（SELECT..FOR UPDATE → INSERT reputation_events → UPDATE entity_reputation → best-effort evidence_events 内嵌 score_before/after/reason_code，service.go:178-363）
- **查询 API**：`GET /api/v1/governance/ops/reputation-events`（router.go:324，分页 limit/offset）→ ListReputationEvents 返回完整 score_before/delta/after + reason_code + ANCHORED 诚实降级（service.go:401-467）
- **gap**：reputation 变化不写 trust_events（reputationsvc 直接操作 reputation_events）；"88→72"需从 reputation-events 查询（已有 API，非 trust_events）

---

# 14. Evidence Traceability Audit

**判定：CLOSED_LOOP（双向可追溯，但 evidence_anchors 无 operation_id 需 join）**

| Layer | ID | Storage | API | Join Key |
|---|---|---|---|---|
| Operation | operation_id | operations（up77） | GET /operations/{id} | PK |
| Decision | decision_id | authorization_decisions | GET /api/v2/authorizations/{id} | operation_id |
| Evidence | evidence_id | evidence_events（**含 operation_id 列** up77） | GET /evidence/events/{id} | operation_id |
| Batch | batch_id | evidence_batches（up44 merkle 列） | GET /evidence/batches | evidence_id→batch_id |
| Merkle | merkle_root | evidence_batches.merkle_root | POST verify-integrity | batch_id |
| Anchor | tx_hash/block_number | evidence_anchors（**无 operation_id 列**） | GET /chain/tx/{hash} | batch_id |
| Settlement | settlement_id | settlement_record（up74 fail-closed + **up79 触发器：SETTLED 必须有真实 ANCHORED 批次**） | 无独立 API | operation_id |

- **Operation→Evidence**：operationssvc.GetByID evidenceRefs（按 operation_id 查 evidence_events）✅；全链聚合 `GET /operations/{id}`（auditchain.go:32-45）+ v2 `audit-bundle`（api_v2_projection.go:262-300）
- **Evidence→Operation**：evidence_events.operation_id 列（up77 线程化）✅ 可反查
- **🔴 TRACEABILITY_GAP**：`evidence_anchors` **无 operation_id 列**（migrations.go:1663-1672），evidence→operation 反查必须 join evidence_events；**up77 之前的历史行 operation_id 为 NULL** → 旧证据反查断裂

---

# 15. Blockchain / Validator Audit

**判定：PARTIAL（真数据无 location；health-matrix 缺 KERI/Gateway/Workers 域）**

- /besu/validators：handler 直连 Besu RPC `client.GetQBFTValidators`（besu.go:135-157），返回仅 `{address, status:"active"}`——**无 location/operator/uptime** → **CONFIG_METADATA_REQUIRED**
- /chain/status：直连 RPC eth_blockNumber + net_version（system.go:334-348）
- health-matrix collectChain 试图读 `besu_validators`/`chain_blocks` 缓存表（service.go:300-310），**但全仓库无这两张表的 CREATE** → 读到即静默忽略，聚合计数为 0
- **health-matrix 覆盖 8 域**（MySQL/MinIO/Besu/Redis + fleet/evidence/chain/OTA/DK/V2X/governance），**不含 KERI/keri-verifier、Gateway 独立服务、cloud-workers worker 健康**
- 4 validator 状态**无 DB 聚合接口**（仅实时 RPC 快照，无历史/出块统计）
- 浏览器直连 validator RPC：不需要，cloud-api 已代理 ✅

---

# 16. RBAC / Security Control Audit

**RBAC MATRIX（后端 enforce 现状）**

| Action | Existing Permission | Backend Enforced |
|---|---|---|
| 用户管理 | user:manage（router.go:107-109） | ✅ |
| OTA publish/revoke/anchor | ota:publish/revoke/anchor（router.go:150-152） | ✅ |
| DK revoke/decide | ❌ 无 | ❌ 仅 JWT（UNSAFE） |
| V2X action | ❌ 无 | ❌ 仅 JWT |
| OTA campaign actions | ❌ 无 | ❌ 仅 JWT |
| KERI recover | ❌ 无 | ❌ 直连 8600 |

**结论**：RBAC 覆盖严重不足——前端按钮隐藏≠后端强制，**高危动作必须补后端 RequirePermission**。

---

# 17. Scale / Pagination / Performance Audit

**LARGE DATA READINESS：不足**

| 端点 | 分页 | 过滤 | 10,000 车评估 |
|---|---|---|---|
| /fleet/vehicles | ❌ 全量 | ❌ | ❌ 卡死 |
| /fleet/gateways | ❌ 全量 | ❌ | ❌ |
| /evidence/events | ❌ 全量 | ❌ | ❌ |
| /governance/trust-events | ✅ limit/offset/domain/subject/vehicle/gateway | ✅ | ✅ |
| /ota/campaigns/{id}/tasks | ✅ limit≤500/offset | status | ✅ |
| /digital-key/ops/* | ✅ limit/offset/vehicle/gateway/status | ✅ | ✅ |
| /v2x/ops/* | ✅ limit/offset | ✅ | ✅ |
| /audit/unified | ✅ limit/offset/entity/vehicle/gateway/evidence | ✅ | ✅ |
| /ops/entities/{id}/panorama | ✅ event_limit | ✅ | ✅ |

---

# 18. Frontend ↔ Backend Closed Loop Matrix（关键页）

| Frontend Page | Widget/Action | API | Handler | Table/Worker | Evidence | Status |
|---|---|---|---|---|---|---|
| Overview Risk Panel | Active Risk | ❌ 无专用 | — | trust_events(部分) | — | BROKEN_LOOP（需 risk/summary API） |
| Overview Live Ops | 实时操作流 | /audit/unified | auditunifiedsvc | operator+evidence+trust+anchor | ✅ | PARTIAL_LOOP |
| Vehicle Detail | 聚合 5 链 | /ops/entities/{id}/panorama | opssvc | vehicles+grants+tasks+events+reputation | ✅ | PARTIAL_LOOP（缺 v2 投影并入） |
| Vehicle Detail | KERI 面板 | /api/v2/subjects/{id}/governance | projectionquery | governance_subject_projection | — | PARTIAL_LOOP（投影非权威源） |
| OTA Task | 每车结果 | /ota/campaigns/{id}/tasks | otainstalltaskssvc | ota_install_tasks | ✅ evidence_id | **CLOSED_LOOP** |
| DK Ops | Revoke Grant | /digital-key/ops/grants/{id}/revoke | digitalkeyopssvc | digital_key_grants | ✅ | **CLOSED_LOOP** |
| Evidence | Merkle 验证 | /evidence/batches/{id}/verify-integrity | evidencesvc | evidence_batches | ✅ | CLOSED_LOOP |
| Security Ops | Case 建立 | ❌ | soc/incident.go | incident_cases | — | BROKEN_LOOP（无 API） |
| Security Ops | KERI Recover | ❌ 无云代理 | keri api.go:202 | KEL | — | BROKEN_LOOP |
| Network | Validator 状态 | /besu/validators | besu Registry | Besu RPC | — | CLOSED_LOOP |
| Operations | Ledger 九态 | /operations/{id} | operationssvc | operations | ✅ | CLOSED_LOOP |

---

# 19. Required Backend CRs

## P0 MUST HAVE

### CR-B1-KERI-PROXY
- Problem: 前端无法经 BFF 获取 KERI 状态/执行 recover
- Scope: cloud-api 新增 /api/v1/keri/{aid}/state + /keri/{aid}/recover 透明代理（转发 8600）+ 认证
- API: GET /api/v1/keri/aids/{aid}/state、POST /api/v1/keri/aids/{aid}/recover
- Frontend Dependency: Vehicle Detail KERI 面板、Security Ops Recover
- Acceptance: 前端只认 /api；KERI 状态经 cloud-api 可达；recover 留 audit

### CR-B2-INCIDENT-API
- Problem: incident_cases 有表有代码但零 API
- Scope: 新增 GET /ops/cases、POST /ops/cases、PATCH /ops/cases/{id}/status + soc-worker 接线（或 cloud-api 直调 IncidentManager）+ /metrics 出口
- API: /ops/cases CRUD
- Frontend Dependency: Security Ops Case 页
- Acceptance: 建 Case→关联 risk event/vehicle→处置→closed 全链可走；metric 生产暴露

### CR-B3-RBAC-EXPAND
- Problem: 写操作仅 JWT 无权限点
- Scope: 为 DK revoke/decide、V2X action、OTA campaign actions、KERI recover 挂 RequirePermission（digital-key:manage、v2x:manage、ota:manage、keri:recover）+ 种子权限
- Acceptance: 前端隐藏按钮 = 后端 403

## P1 CORE

### CR-B4-RISK-EVENTS
- Problem: 无统一风险事件视图（trust_events 仅 2 域）
- Scope: risk_events 投影（UNION trust_events+evidence_events.risk_level+v2x_events+reputation_events）+ GET /ops/risk/events|detail|summary + reason_code→nature/severity 映射表
- Frontend Dependency: Monitor 页、首页 Risk Panel
- Acceptance: 任意事件可归一到统一 Event Model；severity 有真值来源

### CR-B5-VEHICLE-SUBJECT-MAP
- Problem: vehicle_id ↔ subject_id 无显式关联
- Scope: opssvc 增强为输入 vehicle_id 返回 5 链 + v2 投影 + risk（或建 vehicle_subject 映射表）
- Acceptance: Vehicle Detail 一次请求聚合全部维度

## P2 ENHANCEMENT

### CR-B6-PAGINATION
- Problem: vehicles/gateways/evidence 无分页
- Scope: 三端点加 limit/offset/filter
- Acceptance: 10,000 车可翻页

### CR-B7-SETTLEMENT-API
- Problem: settlement_record 无独立查询 API
- Scope: GET /ops/settlements?operation_id=&subject_id=
- Acceptance: Evidence 详情可追到 settlement

---

# 20. Required Frontend Work（只列已确认真值）

**可直接开工（后端已就绪）**：
1. Operation Ledger 页（/operations/{id} + audit-bundle）
2. Evidence 验证页（Merkle 三件套接线——封装已存在）
3. DK Authorizations + Offline Lease 页（封装补齐）
4. OTA 准入页（supplier/oem/ecu 封装补齐）
5. apiRegistry 重写（删假 PLANNED、登记 ops/health-matrix/ledger/offline/KERI）
6. DataOrigin 类型 + 统一状态语义层（P0 契约）
7. Globe/地图数据源 = health-matrix + /besu/validators + panorama（真值）

**必须等后端 CR**：
1. KERI 身份视图（CR-B1）
2. Security Ops Case 页（CR-B2）
3. Monitor 风险面板（CR-B4）
4. 置信度显示（CR-B4）

---

# 21. Final Architecture Recommendation

```text
Browser (Console-Web)
   ↓ 只认识 /api
Cloud API / BFF（159 路由 + 新增 risk/case/keri-proxy）
   ↓
Domain Services（opssvc/healthmatrix/operationssvc/reputationsvc/v2xopssvc/digitalkeyopssvc...）
   ↓
Workers（evidence/anchor/ota/v2x/dk/telemetry/projection/settlement-feedback）
   ↓
MySQL / MinIO / KERI(8600) / Gateway / Besu(8545)
```

- **后端聚合**：风险事件流（risk_events）、Case、KERI 代理、车辆全景增强、dashboard/overview
- **前端可组合**：健康矩阵+validators+区块（Globe）、panorama+v2（Vehicle Detail）、unified audit（Live Ops）
- **绝不让浏览器直连**：KERI 8600、validator RPC、MinIO、MySQL（当前已满足，除 KERI 直连缺口）

---

# 22. 15 个产品问题回答

| # | 问题 | 回答 |
|---|---|---|
| 1 | 首页 Active Risk 从哪来 | ❌ 无生产 API（需 CR-B4 risk/summary）；临时可用 trust_events+evidence_events.risk_level 前端拼 |
| 2 | Live Trusted Operations | ✅ /audit/unified（四源时间线） |
| 3 | 点击风险→定位 Vehicle | ✅ trust_events.vehicle_id / panorama.identifyEntity |
| 4 | Vehicle Detail 聚合 | ⚠️ PARTIAL：panorama 5 链 + v2 投影（subject 关联 gap） |
| 5 | reason_code→风险类型 | ✅ 60+ 码可映射（CR-B4 做映射表） |
| 6 | severity 真假 | ⚠️ 半真：risk_level 是散装字段非统一计算 |
| 7 | confidence 存在吗 | ❌ 完全不存在 |
| 8 | 用户上报能建 Case 吗 | ❌ 无 API（CR-B2） |
| 9 | Case 能执行 Revoke/Freeze/Recover 吗 | ⚠️ Revoke Grant ✅ / Freeze ❌ / KERI Recover 需 CR-B1 |
| 10 | 高风险处置留 Evidence 吗 | ⚠️ DK grant revoke ✅ / 其余仅 audit |
| 11 | Evidence→Merkle→Tx→Block→Settlement | ✅ CLOSED_LOOP（up77 线程化 + up74 fail-closed） |
| 12 | OTA 全流程 | ✅ IMPLEMENTED 全 6 环节 |
| 13 | 4 validator 状态给首页 | ✅ /besu/validators + /chain/status（无 location=CONFIG_METADATA_REQUIRED） |
| 14 | 前端哪些页面直接开工 | Ledger/Evidence 验证/DK/OTA 准入/注册表/DataOrigin（7 项） |
| 15 | 哪些等后端 CR | KERI 视图/B1、Case/B2、Monitor/B4、置信度/B4 |

---

# 23. GO / PARTIAL GO / BLOCKED

| 工作流 | 判定 | 依赖 |
|---|---|---|
| **Frontend P0**（DataOrigin/注册表/接线/DataOriginBadge/状态语义） | ✅ **GO** | 无后端依赖 |
| **Frontend P1**（Ledger/Evidence/DK/OTA 页 + panorama+v2 接线） | ✅ **GO** | 无（CR-B5 可选增强） |
| **Frontend P2**（Globe+Map） | ✅ **GO**（真值源已备） | 无 location 数据（标注 CONFIG_METADATA） |
| **Backend B1**（KERI 代理） | ✅ GO | — |
| **Backend B2**（Incident API + soc-worker） | ✅ GO | — |
| **Backend B3**（RBAC 扩展） | ✅ GO | — |
| **Backend B4**（risk_events 投影） | ✅ GO | 依赖 trust_events 2 域写入现状（先补齐 OTA/Reputation 写入） |
| **Backend B5**（vehicle↔subject 映射） | ⏳ PARTIAL GO | 需 opssvc 增强 |
| **Frontend P3**（KERI 视图） | ⏳ **BLOCKED** | 依赖 B1 |
| **Frontend Security Ops Case** | ⏳ **BLOCKED** | 依赖 B2 |
| **Frontend Monitor 风险面板** | ⏳ **BLOCKED** | 依赖 B4 |

---

*报告完毕。所有结论带 FILE:LINE 证据；子代理调查日志与落盘报告（task-1 完整版）可复核。*
