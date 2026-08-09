# 运维控制台后端聚合 API 补齐报告

> **状态**: PARTIAL_PASS
> **生成时间**: 2026-07-04 (更新于 2026-07-04 OTA install task 闭环)
> **范围**: Console Web 运维验收页面改为后端聚合 API 驱动 + OTA Campaign 运维闭环 (ota_install_tasks)
> **结论**: 三个 P0 后端聚合 API 已闭环；OTA Campaign 运维聚合 (ops-detail / tasks / actions) 从 501 stub 升级为真实数据模型；前端 EntityPanorama / UnifiedAudit / HealthSummary 已切换为后端聚合主路径 + 前端 fallback；OtaCampaignView 已接入 ops-detail/tasks 主路径 + BACKEND_REQUIRED 显式提示；AUD 状态由后端 `audstatussvc` 权威输出。Command AUD-09/10/11 仍为 PLANNED，容量压测 READY_FOR_LOADTEST，Contracts SKIPPED，Gateway CTest NOT_EXECUTED，Git metadata BROKEN。

---

## 0. 本轮新增：OTA install task 真实数据模型 (Campaign 运维闭环)

### 0.1 新增 `ota_install_tasks` 表 (migration up46)

**Migration**: `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` `up46_create_ota_install_tasks`

字段:
- 主键: `id BIGINT AUTO_INCREMENT`, 唯一键: `task_id VARCHAR(128) UNIQUE`
- 关联: `campaign_id`, `release_id`, `vehicle_id`, `gateway_id`
- 版本: `current_version`, `target_version`
- 生命周期: `phase`, `status`, `progress` (INT, 0-100)
- 失败: `reason_code`, `error_message`
- 证据/锚定: `evidence_id`, `batch_id`, `merkle_root`, `anchor_status`, `tx_hash`, `block_number`
- Precheck: `precheck_status`, `precheck_result_json` (JSON)
- 时间: `started_at`, `completed_at`, `created_at`, `updated_at`

索引: `campaign_id` / `release_id` / `vehicle_id` / `gateway_id` / `status` / `phase` / `evidence_id` / `anchor_status`
唯一约束: `uq_oit_task (campaign_id, vehicle_id, gateway_id)` — 幂等创建保障

**状态枚举** (server-side `otainstalltaskssvc`):
- `PENDING` / `PRECHECKING` / `READY` / `RUNNING` / `INSTALL_SUCCESS` / `INSTALL_FAILED` / `SKIPPED` / `REVOKED`
- Terminal: `INSTALL_SUCCESS` / `INSTALL_FAILED` / `SKIPPED` / `REVOKED`

**Phase 枚举**:
- `PENDING` / `PRECHECKING` / `MANIFEST_PULLING` / `CHUNK_DOWNLOADING` / `KEY_GRANT_REQUESTING` / `DECRYPTING` / `HASH_VERIFYING` / `INSTALLING` / `INSTALL_SUCCESS` / `INSTALL_FAILED` / `EVIDENCE_PENDING` / `EVIDENCE_ANCHORED`

### 0.2 Campaign 创建时生成 install tasks

**Handler**: `apps/cloud-api-go/internal/http/handlers/ota_extra.go` `CreateCampaign`

行为:
- CreateCampaign payload 新增 `Targets []struct{ VehicleID, GatewayID string }`
- Campaign INSERT 成功后，调用 `otainstalltaskssvc.CreateTasksForCampaign`
- 每个 target 生成一条 task: `status=PENDING`, `phase=PENDING`, `progress=0`
- 使用 `INSERT IGNORE` + `uq_oit_task` 唯一约束保证幂等
- 显式 targets 缺失时，从 release metadata 推导 (不伪造车辆)
- 响应新增 `install_tasks_created/existing/failed` 计数

### 0.3 真实聚合 API (替换 501 stub)

| API | Method | 路径 | 状态变化 | 服务层 |
|---|---|---|---|---|
| Campaign Ops-Detail | GET | `/api/v1/ota/campaigns/{campaignId}/ops-detail` | **501 stub → 真实聚合** | `otainstalltaskssvc.GetOpsDetail` |
| Campaign Tasks | GET | `/api/v1/ota/campaigns/{campaignId}/tasks` | **501 stub → 真实任务列表** | `otainstalltaskssvc.ListTasks` |
| Campaign Actions | POST | `/api/v1/ota/campaigns/{campaignId}/actions` | **新增** | `otainstalltaskssvc.ApplyAction` |

#### 0.3.1 GET `/ota/campaigns/{id}/ops-detail` (真实聚合)

**Handler**: `apps/cloud-api-go/internal/http/handlers/ops_aggregation.go` `GetCampaignOpsDetail`

聚合内容:
1. Campaign 基本信息 (`ota_campaigns`)
2. Release 信息 (`firmware_releases`)
3. Task summary (按 status 分桶: pending/running/success/failed/skipped/revoked)
4. Target 资格 (total/eligible/blocked)
5. Evidence summary (events/anchored/pending_receipt/latest_batch_id/latest_merkle_root)
6. Failure distribution (按 `reason_code` 分组)
7. Timeline (最近 20 条 operator_audit_logs)

**ANCHORED 诚实性**: `anchor_status='ANCHORED'` 但 `tx_hash` 为空或 `block_number<=0` 时，API 投影降级为 `PENDING_RECEIPT` (DB 行不被读路径修改)。

**表缺失策略**: `ota_install_tasks` 表不存在时返回 `501 NOT_IMPLEMENTED` (前端显示 BACKEND_REQUIRED)，不伪造空数据。

#### 0.3.2 GET `/ota/campaigns/{id}/tasks` (真实任务列表)

**Handler**: `apps/cloud-api-go/internal/http/handlers/ops_aggregation.go` `ListCampaignTasks`

Query 参数: `status` / `phase` / `vehicle_id` / `gateway_id` / `limit` (默认 50, 最大 500) / `offset`

响应:
- `campaign_id`, `total`, `limit`, `offset`
- `summary` (TaskSummary — 始终全 campaign 统计，不受 status filter 影响)
- `items` []TaskItem — 每行包含 `task_id` / `phase` / `status` / `progress` / `reason_code` / `error_message` / `evidence_id` / `batch_id` / `merkle_root` / `anchor_status` / `tx_hash` / `block_number` / `updated_at`

**ANCHORED 降级**: 同 0.3.1，ListTasks 在投影时执行降级逻辑。

#### 0.3.3 POST `/ota/campaigns/{id}/actions` (Campaign 操作)

**Handler**: `apps/cloud-api-go/internal/http/handlers/ops_aggregation.go` `PostCampaignAction`

支持 action:

| Action | 实现 | 规则 |
|---|---|---|
| `START` | ✅ 已实现 | Campaign 状态 → RUNNING；写 audit |
| `PAUSE` | ✅ 已实现 | Campaign 状态 → PAUSED；不修改 task 状态；写 audit |
| `RESUME` | ✅ 已实现 | Campaign 状态 → RUNNING；写 audit |
| `RETRY_FAILED` | ✅ 已实现 | 仅作用于 `INSTALL_FAILED` task；非 failed task 返回 409；重置 task 为 PENDING；写 audit |
| `REVOKE` | ✅ 已实现 | 必须提供 `reason` (空 reason 返回 400)；Campaign → REVOKED；非 terminal task → REVOKED；写 audit |
| `CLOSE` | ✅ 已实现 | 所有 task 必须 terminal (非 terminal 存在时返回 409)；Campaign → CLOSED；写 audit |

错误码映射:
- `ErrValidation` → HTTP 400 (REVOKE 无 reason / 未知 action / 空 campaign_id)
- `ErrConflict` → HTTP 409 (RETRY_FAILED 作用于非 failed task / CLOSE 时存在非 terminal task)
- `ErrCampaignNotFound` → HTTP 404
- `ErrTableMissing` → HTTP 501 (ota_install_tasks 表未配置)

所有 action 写入 `operator_audit_logs` (target_type='campaign', target_id=campaign_id)。

### 0.4 Precheck 接入 install tasks

**Handler**: `apps/cloud-api-go/internal/http/handlers/ops_aggregation.go` `PrecheckCampaign`

行为变化:
- PrecheckRequest 新增 `CampaignID` 字段 (可选)
- 当 `campaign_id` 提供时，precheck 结果写入 `ota_install_tasks.precheck_status` 与 `precheck_result_json`
- 写入按 `(campaign_id, vehicle_id)` 精确匹配，不模糊关联

**真实检查 vs NOT_CHECKED**:

| 检查项 | 真实性 | 说明 |
|---|---|---|
| `gateway_active` | ✅ 真实 | 查询 `gateways` + `gateway_identities`，校验 `status=ACTIVE` (binding_status=ACTIVE + trust_status=VERIFIED + 未撤销 + 未过期 + fingerprint 匹配) |
| `binding_active` | ✅ 真实 | 查询 `vehicle_gateway_bindings`，校验 `status=ACTIVE` |
| `version_compatible` | ✅ 真实 | 比对 `vehicles.current_version` 与 release `min_upgrade_version` |
| `profile_synced` | ✅ 真实 | 校验 gateway profile fingerprint 与 `gateway_identities` 一致 |
| `key_grant_ready` | NOT_CHECKED | 当前未查询 `ota_access_grants`，标 NOT_CHECKED 而非假 PASS |
| `no_conflicting_campaign` | NOT_CHECKED | 当前未查询并行 campaign 冲突，标 NOT_CHECKED |
| `simulator_reachable` | NOT_CHECKED | 无 simulator 接入，标 NOT_CHECKED |
| `storage_available` | NOT_CHECKED | 无 storage 容量查询，标 NOT_CHECKED |

不可升级目标返回 `block_reasons`，可升级目标 `status=READY`。

### 0.5 Gateway install result 回写 task

**Handler**: `apps/cloud-api-go/internal/http/handlers/evidence.go` `applyGatewayEvidenceSideEffects`

行为:
- 从 evidence event raw payload 提取 `campaign_id` / `vehicle_id` / `gateway_id` / `evidence_id` / `decision` / `reason_code` / `simulator_result` / `error_message`
- 当 `campaign_id` 存在且 `OtaInstallTaskSvc` 配置后，调用 `UpdateFromGatewayInstallResult`
- 写入: `phase` / `status` / `progress` / `reason_code` / `error_message` / `evidence_id` / `completed_at`
- 关联键: `(campaign_id, vehicle_id, gateway_id)` — 不依赖模糊匹配
- 失败处理: 任务更新失败为非致命 (slog.Warn 记录)，不阻塞 evidence 写入

状态映射:
- `decision=ALLOW` + `reason_code=INSTALL_OK` + `simulator_result=INSTALLED` → `INSTALL_SUCCESS` / `INSTALL_SUCCESS` / progress=100
- 其他 → `INSTALL_FAILED` / `INSTALL_FAILED` / progress=100

Evidence worker 生成 batch 后，task 的 `batch_id` / `merkle_root` / `anchor_status` / `tx_hash` / `block_number` 由后续 anchor 写回路径补齐 (本轮未实现自动写回，标 BACKEND_REQUIRED)。

### 0.6 前端接入

**View**: `apps/console-web/src/views/ota/OtaCampaignView.vue`

新增内容:
- 调用 `getCampaignOpsDetail(id)` + `listCampaignTasks(id, {limit:100})` (Promise.allSettled)
- 新增 "Campaign 运维聚合" 面板: task summary / target 资格 / evidence summary / failure summary
- 新增 "安装任务列表" 面板: 每行显示 `vehicle_id` / `gateway_id` / `current_version→target_version` / `phase` / `status` / `progress` / `reason_code` / `error_message` / `evidence_id` / `merkle_root` / `anchor_status` / `tx_hash` / `block_number`
- 501 NOT_IMPLEMENTED 时显示 BACKEND_REQUIRED 提示 (黄色高亮)，不伪造任务数据
- ANCHORED 客户端二次校验: 即便服务端误返 ANCHORED，`tx_hash` 空或 `block_number<=0` 时仍降级为 PENDING_RECEIPT 颜色

**API client**: `apps/console-web/src/api/ota.ts` 新增 `listCampaignTasks` / `getCampaignOpsDetail` / `postCampaignAction`

**类型**: `apps/console-web/src/types/api/ota.ts` 新增 `InstallTaskItem` / `InstallTaskSummary` / `CampaignOpsDetailResponse` / `CampaignActionRequest` / `CampaignActionResponse` 等

---

## 1. 新增后端聚合 API 清单

| API | Method | 路径 | 服务层 | Handler | 鉴权 |
|---|---|---|---|---|---|
| Entity Panorama | GET | `/api/v1/ops/entities/{entity_id}/panorama` | `opssvc.Service` | `Handlers.GetEntityPanorama` | JWT |
| Unified Audit | GET | `/api/v1/audit/unified` | `auditunifiedsvc.Service` | `Handlers.GetUnifiedAudit` | JWT |
| AUD Status | GET | `/api/v1/audit/aud-status` | `audstatussvc.Service` | `Handlers.GetAudStatus` | JWT |
| Health Matrix | GET | `/api/v1/system/ops/health-matrix` | `healthmatrixsvc.Service` | `Handlers.GetHealthMatrix` | JWT |
| OTA Precheck | POST | `/api/v1/ota/campaigns/precheck` | `otaprechecksvc.Service` | `Handlers.PrecheckCampaign` | JWT |
| Campaign Ops-Detail | GET | `/api/v1/ota/campaigns/{campaignId}/ops-detail` | `otainstalltaskssvc.Service` | `Handlers.GetCampaignOpsDetail` | JWT |
| Campaign Tasks | GET | `/api/v1/ota/campaigns/{campaignId}/tasks` | `otainstalltaskssvc.Service` | `Handlers.ListCampaignTasks` | JWT |
| Campaign Actions | POST | `/api/v1/ota/campaigns/{campaignId}/actions` | `otainstalltaskssvc.Service` | `Handlers.PostCampaignAction` | JWT |

路由注册位置：`apps/cloud-api-go/internal/http/router.go` 内 JWT 保护分组下。

### 1.1 Entity Panorama — `/ops/entities/{entity_id}/panorama`

**用途**: 输入 vehicle_id / gateway_id / publisher_id / subject_id，一次返回该实体在 OTA、Digital Key、V2X、Evidence、Governance 中的状态。

**查询参数**:
- `limit` (int, 默认 50) — recent_events 上限
- `event_limit` (int, 默认 50) — 别名
- `include_payload` (bool, 默认 false) — 前向兼容

**响应结构** (字段定义见 `apps/console-web/src/api/ops.ts` 与 `opssvc/service.go`):

```text
EntityPanoramaResponse
├── entity_id           string
├── entity_type         vehicle | gateway | publisher | subject | unknown
├── generated_at        RFC3339
├── summary             EntityPanoramaSummary
│   ├── overall_status  OK | WARNING | ERROR | PARTIAL | UNKNOWN
│   ├── has_anchored_evidence  bool
│   ├── pending_evidence_count int
│   ├── risk_level      LOW | MEDIUM | HIGH | CRITICAL | UNKNOWN
│   └── last_activity_at *time.Time
├── chains              EntityPanoramaChains
│   ├── ota             OTAChainState
│   ├── digital_key     DigitalKeyChainState
│   ├── v2x             V2XChainState
│   ├── evidence        EvidenceChainState
│   └── governance      GovernanceState
├── recent_events       []PanoramaEvent
└── diagnostics         []PanoramaDiagnostic
```

每条链统一字段：`status` / `status_reason` / `last_event_at` / `evidence_id` / `anchor_status` / `tx_hash` / `block_number`。

**数据来源** (来自 `opssvc/service.go`):
- `vehicles` (vehicle_id 识别)
- `gateways` + `gateway_identities` + `vehicle_gateway_bindings` (gateway 识别 + 治理状态)
- `firmware_releases` / `ota_campaigns` / OTA install result (OTA 链)
- `digital_key_authorizations` (Digital Key 链)
- `v2x_reputation` / `v2x_events` / `v2x_candidates` (V2X 链)
- `evidence_events` / `evidence_batches` / `chain_anchors` (Evidence 链)
- `trust_events` / operator audit logs (recent_events 聚合)

**实体识别优先级**: vehicle_id > gateway_id > subject_id > publisher_id > unknown。无法识别返回 `404 ENTITY_NOT_FOUND`。

**单链失败策略**: 单个子域查询失败不整体 500；该链 `status=UNKNOWN`，失败原因写入 `diagnostics`，整体 `overall_status=PARTIAL`。

### 1.2 Unified Audit — `/audit/unified`

**用途**: 通过一条时间线查看系统所有关键审计事件，避免前端分别拉取多个来源再拼接。

**查询参数**:
- `domain` (all | ota | digital_key | v2x | governance | evidence | system | chain)
- `source` (all | operator_audit | evidence_event | trust_event | anchor)
- `status` (all | SUCCESS | FAILED | ANCHORED | PENDING_RECEIPT | PLANNED | SKIPPED | NOT_EXECUTED)
- `entity_id`, `vehicle_id`, `gateway_id`, `evidence_id`
- `from`, `to` (RFC3339)
- `limit` (默认 100, 最大 500), `offset`

**响应结构**:

```text
UnifiedAuditResponse
├── total          int
├── limit          int
├── offset         int
├── generated_at   RFC3339
├── entries        []UnifiedAuditEntry
│   ├── id, source, domain, action, actor
│   ├── target_type, target_id
│   ├── vehicle_id, gateway_id (可选)
│   ├── status, status_reason, detail
│   ├── evidence_id, batch_id, merkle_root, tx_hash, block_number
│   └── timestamp
└── sources        []UnifiedAuditSourceState
    ├── source     operator_audit | evidence_event | trust_event | anchor
    ├── status     OK | EMPTY | PARTIAL | ERROR | NOT_CONFIGURED
    ├── count      int
    └── error      string (可选)
```

**聚合来源** (来自 `auditunifiedsvc/service.go`):
1. `user_operation_audit_logs` (operator_audit)
2. `evidence_events` (evidence_event)
3. `evidence_batches` + `chain_anchors` (anchor)
4. `trust_events` (trust_event) — 当前 PLANNED/NOT_CONFIGURED，因为后端 trust events 查询尚未稳定接入。

**单源失败策略**: 某个来源表不存在或查询失败时，`sources` 中标 `PARTIAL` 或 `ERROR`，整体仍返回 200；除非所有来源都失败。

### 1.3 AUD Status — `/audit/aud-status`

**用途**: 运维验收控制台展示 AUD-01..AUD-16 的权威状态以及 release gate 摘要。前端不再硬编码 AUD 表。

**响应结构**:

```text
AudStatusResponse
├── overall        FULL_PASS | PARTIAL_PASS | FAIL
├── generated_at   RFC3339
├── source         DB | STATIC_SNAPSHOT | REPORT_DERIVED
├── summary        AudSummary { closed, planned, partial, failed, total }
├── items          []AudStatusItem
│   ├── aud_id, title, status, severity
│   ├── description, evidence_refs
│   ├── last_verified_at *time.Time
│   └── notes
└── release_gate   ReleaseGateSummary
    ├── git_metadata    OK | BROKEN
    ├── release_tag     AVAILABLE | BLOCKED
    ├── clean_snapshot  AVAILABLE | PARTIAL_VALID | NOT_AVAILABLE
    ├── capacity_test   PASS | READY_FOR_LOADTEST | NOT_EXECUTED
    ├── contracts_test  PASS | SKIPPED | NOT_EXECUTED
    ├── gateway_ctest   PASS | NOT_EXECUTED
    └── overall         FULL_PASS | PARTIAL_PASS | FAIL
```

**当前权威状态** (`audstatussvc/service.go` 内静态表):

| AUD ID | 标题 | 状态 | 说明 |
|---|---|---|---|
| AUD-01 | Cloud API health & JWT auth | CLOSED | verify_full.ps1 login |
| AUD-02 | Gateway enrollment & identity binding | CLOSED | proof-of-possession + ACTIVE 门禁 |
| AUD-03 | Evidence event ingress & hash chain | CLOSED | 7-field EventHash |
| AUD-04 | Merkle Tree batch integrity (off-chain) | CLOSED | merkle_root 唯一完整性根 |
| AUD-05 | Evidence on-chain anchor (Besu) | CLOSED | block_number > 0 |
| AUD-06 | OTA E2E | CLOSED | verify_ota_e2e.py |
| AUD-07 | Digital Key server-authoritative | CLOSED | DB 为权威 |
| AUD-08 | V2X trust policy & candidate pool | CLOSED | TrustPolicy.Evaluate + Vote |
| AUD-09 | Command worker create/poll/ack full chain | **PLANNED** | 未实现，BACKEND_REQUIRED |
| AUD-10 | Command delivery & timeout lifecycle | **PLANNED** | 依赖 AUD-09 |
| AUD-11 | Command audit & evidence correlation | **PLANNED** | 依赖 AUD-09/10 |
| AUD-12 | Gateway governance audit | CLOSED | 正确 method/path + 签名 |
| AUD-13 | Live ingress security boundary | CLOSED | 仅 ACTIVE 准入 |
| AUD-14 | RevokeAuthorization soft delete | CLOSED | UPDATE 而非 DELETE |
| AUD-15 | Console Web Docker service-name networking | CLOSED | 不再用 127.0.0.1 |
| AUD-16 | Merkle full migration | CLOSED | batch_root 已退出主链路 |

**汇总**: total=16, closed=13, planned=3, partial=0, failed=0, overall=**PARTIAL_PASS**。

**Release Gate**:

| 字段 | 值 | 说明 |
|---|---|---|
| GitMetadata | **BROKEN** | git 元数据损坏，无法打 release tag |
| ReleaseTag | **BLOCKED** | 由 GitMetadata BROKEN 阻塞 |
| CleanSnapshot | AVAILABLE | 干净源码归档可用，但无 git tag |
| CapacityTest | **READY_FOR_LOADTEST** | 未跑真实 100/500/1000 gateway 压测 |
| ContractsTest | **SKIPPED** | Hardhat node_modules 缺失 |
| GatewayCTest | **NOT_EXECUTED** | CTest "No tests were found" |
| Overall | **PARTIAL_PASS** | 受 PLANNED + BROKEN 阻塞 |

`source=STATIC_SNAPSHOT`：第一阶段使用代码内静态权威表；后续可改为读取 `docs/reports` 或 DB，无需改前端契约。

---

## 2. 前端页面切换情况

| 页面 | 主路径 | Fallback | Fallback 标识 |
|---|---|---|---|
| `EntityPanoramaView.vue` | `opsApi.getEntityPanorama(entityId)` | 旧 `Promise.allSettled` 拼 fleet/digitalKey/v2x/evidence | 顶部黄色 `fallback aggregation` badge |
| `UnifiedAuditView.vue` | `auditApi.getUnifiedAudit({limit:200})` | 旧 `Promise.allSettled` 拼 user-operations/evidence-batches | 顶部黄色 `fallback aggregation` badge + 标题加 `(fallback)` |
| `HealthSummaryView.vue` | `auditApi.getAudStatus()` | 无 fallback（后端未接入时显示 `ApiErrorBlock` 显式提示 NOT_IMPLEMENTED） | 错误块提示等待 audstatussvc 启用 |

**Fallback 触发条件**: 后端返回 `501 NOT_IMPLEMENTED` (服务未接入)。其他错误（500/网络错误等）直接走 `ApiErrorBlock` 显式展示，不静默降级。

**前端硬编码 AUD 表已移除**: `HealthSummaryView.vue` 不再在前端写死 AUD-01..16 状态，全部来自 `getAudStatus()`。

**Merkle 口径**: Unified Audit 的 timeline 条目只展示 `merkle_root`，不再展示 `batch_root`；Entity Panorama 的 Evidence 链展示 `latest_merkle_root` + `off_chain_merkle_ok` / `on_chain_checked` / `on_chain_root_match` 四个布尔值，`on_chain_checked=false` 时直接展示 `NOT_CHECKED`，不伪造 PASS。

---

## 3. 仍为 Fallback 的数据

| 数据 | 当前状态 | 原因 |
|---|---|---|
| EntityPanoramaView 当后端 501 时 | 前端 Promise.allSettled fallback | 仅当 `opssvc` 未启用时触发；正常部署后端启用即走主路径 |
| UnifiedAuditView 当后端 501 时 | 前端 Promise.allSettled fallback | 仅当 `auditunifiedsvc` 未启用时触发 |
| UnifiedAuditView 的 trust_event 来源 | PLANNED | `auditunifiedsvc` 中 trust_events 查询尚未稳定接入，sources 中标 PLANNED/NOT_CONFIGURED |

---

## 4. 仍为 PLANNED / BACKEND_REQUIRED 的能力

| 能力 | 状态 | 依赖 |
|---|---|---|
| AUD-09 Command worker create/poll/ack full chain | PLANNED | 后端需实现 command 模块完整链路 |
| AUD-10 Command delivery & timeout lifecycle | PLANNED | 依赖 AUD-09 |
| AUD-11 Command audit & evidence correlation | PLANNED | 依赖 AUD-09/10 |
| Trust events 在 Unified Audit 中的稳定接入 | BACKEND_REQUIRED | `auditunifiedsvc` 需补 trust_events 查询 |
| AUD Status 由 STATIC_SNAPSHOT 升级为 DB | BACKEND_REQUIRED | 后续可改为读取 DB 或 docs/reports |
| OTA precheck 4 项 NOT_CHECKED 检查项 | BACKEND_REQUIRED | key_grant_ready / no_conflicting_campaign / simulator_reachable / storage_available 需补真实查询 |
| OTA install task 的 batch/anchor 自动写回 | BACKEND_REQUIRED | evidence/anchor worker 在 batch 完成时按 (campaign_id, vehicle_id, gateway_id) 关联写回 task |
| OTA install task 的 cloud→gateway 下发链路 | BACKEND_REQUIRED | 需补 cloud command worker (依赖 AUD-09) |
| 容量压测 100/500/1000 gateway | READY_FOR_LOADTEST | 未跑真实压测 |
| Contracts Hardhat 测试 | SKIPPED | node_modules 缺失 |
| Gateway CTest | NOT_EXECUTED | CTest "No tests were found" |
| Git release tag | BLOCKED | Git metadata BROKEN |

---

## 5. 测试命令与 Exit Code

### 5.1 后端 (Go)

| 命令 | Exit Code | 说明 |
|---|---|---|
| `cd apps/cloud-api-go && go test -buildvcs=false ./...` | 0 | 含 opssvc / auditunifiedsvc / audstatussvc / otainstalltaskssvc 单元测试 |
| `cd apps/cloud-api-go && go vet -buildvcs=false ./...` | 0 | 无告警 |
| `cd apps/cloud-api-go && go build -buildvcs=false ./...` | 0 | 编译通过 |

新增 service 测试覆盖：
- `opssvc/service_test.go`: NilDB / EmptyEntityID / EntityNotFoundError / IsTableMissingError / GovernanceState.RiskLevel / computeSummary 多场景 (OK / ERROR / Evidence 错误 / 诊断强制 PARTIAL / REVOKED 治理为 CRITICAL / 已锚定证据标志)
- `auditunifiedsvc/service_test.go`: NilDB / 默认 limit / 排序 / 过滤 / 域推断 / 表缺失错误识别 / 过滤拼接
- `audstatussvc/service_test.go`: 权威计数 (16/13/3) / AUD-09/10/11 为 PLANNED / Release Gate 真实性 (BROKEN/BLOCKED/READY_FOR_LOADTEST/SKIPPED/NOT_EXECUTED) / Source=STATIC_SNAPSHOT / 所有 item 状态合法
- `otainstalltaskssvc/service_test.go` (本轮新增): 12 个测试
  - TestCreateTasksForCampaignGeneratesPendingTasks — INSERT IGNORE + status=PENDING/phase=PENDING/progress=0 + 拒绝空 vehicle_id/gateway_id
  - TestUpdatePrecheckResultPersistsJson — precheck_status / precheck_result_json 写入 + (campaign_id, vehicle_id) 精确匹配
  - TestListTasksSupportsStatusFilterAndPagination — status/phase/vehicle_id/gateway_id 过滤 + LIMIT/OFFSET + 默认 50
  - TestGetOpsDetailSummaryCounts — GROUP BY status + 6 个分桶 (pending/running/success/failed/skipped/revoked)
  - TestListTasksDowngradesAnchoredWithoutTxHashOrBlockNumber — ANCHORED 降级 PENDING_RECEIPT 客户端契约
  - TestRevokeWithoutReasonReturnsValidation — REVOKE 空 reason → ErrValidation (HTTP 400)
  - TestRetryFailedRejectsNonFailedTask — RETRY_FAILED 非 INSTALL_FAILED → ErrConflict (HTTP 409)
  - TestCloseRejectsNonTerminalTasks — CLOSE 存在非 terminal task → ErrConflict (HTTP 409)
  - TestIsTerminalCoversFourStates — 4 个 terminal / 5 个非 terminal 状态
  - TestSentinelErrorsAreDistinct — 4 个 sentinel error 互不混淆
  - TestApplyActionRejectsUnknownAction — 未知 action → ErrValidation
  - TestApplyActionRejectsEmptyCampaignID — 空 campaign_id → ErrValidation

### 5.2 前端 (Console Web)

| 命令 | Exit Code | 说明 |
|---|---|---|
| `cd apps/console-web && npm run typecheck` | 0 | vue-tsc --noEmit 通过 (含新 OTA install task 类型) |
| `cd apps/console-web && npm run build` | 0 | vite build 通过，587 modules transformed，OtaCampaignView chunk 19.83 kB |
| `cd apps/console-web && npm test -- --run` | 0 | 33 tests passed |

---

## 6. 关键文件变更

### 6.1 后端 (新增)

- `apps/cloud-api-go/internal/application/opssvc/service.go` — Entity Panorama 聚合服务
- `apps/cloud-api-go/internal/application/opssvc/service_test.go`
- `apps/cloud-api-go/internal/application/auditunifiedsvc/service.go` — Unified Audit 聚合服务
- `apps/cloud-api-go/internal/application/auditunifiedsvc/service_test.go`
- `apps/cloud-api-go/internal/application/audstatussvc/service.go` — AUD 权威状态服务
- `apps/cloud-api-go/internal/application/audstatussvc/service_test.go`
- `apps/cloud-api-go/internal/application/healthmatrixsvc/service.go` — System Health Matrix 聚合服务
- `apps/cloud-api-go/internal/application/otaprechecksvc/service.go` — OTA Precheck 服务 (含 CampaignID 字段)
- `apps/cloud-api-go/internal/application/otainstalltaskssvc/service.go` — **本轮新增** OTA install task 聚合服务 (ListTasks / GetOpsDetail / ApplyAction / CreateTasksForCampaign / UpdatePrecheckResult / UpdateFromGatewayInstallResult)
- `apps/cloud-api-go/internal/application/otainstalltaskssvc/service_test.go` — **本轮新增** 12 个单元测试
- `apps/cloud-api-go/internal/http/handlers/ops.go` — Entity Panorama handler
- `apps/cloud-api-go/internal/http/handlers/audit_unified.go` — Unified Audit handler
- `apps/cloud-api-go/internal/http/handlers/aud_status.go` — AUD Status handler
- `apps/cloud-api-go/internal/http/handlers/ops_aggregation.go` — **本轮重写** Campaign ops-detail / tasks / actions / precheck handlers (替换 501 stub)

### 6.2 后端 (修改)

- `apps/cloud-api-go/internal/http/handlers/handlers.go` — Handlers 结构体新增 service 字段 (含 OtaInstallTaskSvc)
- `apps/cloud-api-go/internal/http/router.go` — 注册 JWT 保护路由 (含 /ota/campaigns/{id}/actions)
- `apps/cloud-api-go/cmd/cloud-api/main.go` — 构造并注入所有 service (含 otainstalltaskssvc)
- `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` — **本轮新增** up46_create_ota_install_tasks
- `apps/cloud-api-go/internal/http/handlers/ota_extra.go` — **本轮修改** CreateCampaign 生成 install tasks
- `apps/cloud-api-go/internal/http/handlers/evidence.go` — **本轮修改** Gateway install result 回写 ota_install_tasks

### 6.3 前端 (新增)

- `apps/console-web/src/api/ops.ts` — Entity Panorama API client + 类型定义 + NOT_IMPLEMENTED/ENTITY_NOT_FOUND 检测

### 6.4 前端 (修改)

- `apps/console-web/src/api/audit.ts` — 新增 getUnifiedAudit / getAudStatus + 类型定义
- `apps/console-web/src/api/ota.ts` — **本轮新增** listCampaignTasks / getCampaignOpsDetail / postCampaignAction API client
- `apps/console-web/src/types/api/ota.ts` — **本轮新增** InstallTaskItem / InstallTaskSummary / CampaignOpsDetailResponse / CampaignActionRequest / CampaignActionResponse 等类型
- `apps/console-web/src/views/audit/EntityPanoramaView.vue` — 主路径改为 opsApi.getEntityPanorama，保留旧 Promise.allSettled 为 fallback
- `apps/console-web/src/views/audit/UnifiedAuditView.vue` — 主路径改为 auditApi.getUnifiedAudit，保留旧聚合为 fallback
- `apps/console-web/src/views/overview/HealthSummaryView.vue` — 新增 AUD 状态面板调用 auditApi.getAudStatus，移除前端硬编码 AUD 表
- `apps/console-web/src/views/ota/OtaCampaignView.vue` — **本轮修改** 接入 ops-detail / tasks API，新增 Campaign 运维聚合面板 + 安装任务列表面板，BACKEND_REQUIRED 显式提示，客户端 ANCHORED 二次降级

---

## 7. 后端缺口

| 缺口 | 影响 | 后续计划 |
|---|---|---|
| Trust events 在 Unified Audit 中尚未稳定接入 | UnifiedAudit sources 中 trust_event 标 PLANNED | 待 trust_events 表查询稳定后补齐 |
| AUD Status 为 STATIC_SNAPSHOT | 不能动态反映 docs/reports 更新 | 后续可改为读取 DB 或 report-derived |
| Entity Panorama 的 publisher_id / subject_id 识别较弱 | 部分实体类型识别为 unknown | 待 publisher / subject 表结构稳定后补齐 |
| Entity Panorama 不返回 event payload | `include_payload` 参数当前忽略 | 前向兼容，按需补齐 |
| OTA precheck 4 项 NOT_CHECKED | key_grant_ready / no_conflicting_campaign / simulator_reachable / storage_available 未真实检查 | 后续补真实查询，禁止假 PASS |
| OTA install task 的 batch/anchor 自动写回 | evidence worker 生成 batch 后未自动写回 task 的 batch_id/merkle_root/anchor_status/tx_hash/block_number | 需扩展 evidence/anchor worker 在 batch 完成时按 (campaign_id, vehicle_id, gateway_id) 关联写回 |
| OTA install task 缺少 task 级别 retry_count/next_retry_at | 当前 RETRY_FAILED 仅重置状态，未做指数退避 | 后续可补 worker 级 retry 字段 |
| OTA install task 缺少 worker 消费链路 | 当前 task 状态由 Gateway install result 回写驱动，无 cloud→gateway 下发链路 | 需补 cloud command worker (与 AUD-09/10/11 关联) |

---

## 8. 诚实性声明

- **不写 FULL PASS**：overall=PARTIAL_PASS，因为有 3 个 PLANNED + Git BROKEN。
- **不写生产级验收完成**：Command worker、容量压测、Contracts Hardhat、Gateway CTest 均未完成。
- **不伪造 PASS**：
  - AUD-09/10/11 = PLANNED
  - CapacityTest = READY_FOR_LOADTEST
  - ContractsTest = SKIPPED
  - GatewayCTest = NOT_EXECUTED
  - GitMetadata = BROKEN
  - ReleaseTag = BLOCKED
- **不伪造数据**：后端聚合服务在数据源缺失时返回 `NOT_CONFIGURED` / `PLANNED` / `UNKNOWN`，前端在 fallback 时显式展示 `fallback aggregation` badge。
- **不修改 3D 场景**：本次改动不涉及 DashboardView 3D 部分。
- **不修改 Merkle 主链路**：本次只读取 `merkle_root` 用于展示，未改动证据/锚定 worker 主链路。

---

## 9. 最终口径

- **运维控制台聚合 API**: P0 闭环完成（3 个核心 API + 5 个 OTA/health-matrix/precheck/campaign 聚合 API 全部上线 + 前端主路径切换 + fallback 保留）
- **OTA Campaign 运维闭环**: ota_install_tasks 表已新增 (migration up46)；/ota/campaigns/{id}/ops-detail 与 /tasks 从 501 stub 升级为真实聚合；/ota/campaigns/{id}/actions 新增；precheck 接入 install tasks；Gateway install result 回写 task
- **前端流程**: 已简化为后端聚合驱动；前端只做展示、筛选表单、状态 badge、EmptyState、ApiErrorBlock、BACKEND_REQUIRED 提示
- **AUD 状态**: 后端权威输出，前端不再硬编码
- **Campaign action**: 6 个 action 全部已实现 (START / PAUSE / RESUME / RETRY_FAILED / REVOKE / CLOSE)，含 REVOKE 强制 reason / RETRY_FAILED 仅 failed / CLOSE 全 terminal 三项约束
- **Precheck 真实性**: 4 项真实 (gateway_active / binding_active / version_compatible / profile_synced)，4 项 NOT_CHECKED (key_grant_ready / no_conflicting_campaign / simulator_reachable / storage_available)
- **仍未实现的能力**: 已列为 PLANNED 或 BACKEND_REQUIRED（见第 4 节与第 7 节）
- **总体**: PARTIAL_PASS — 不允许写成 FULL PASS
