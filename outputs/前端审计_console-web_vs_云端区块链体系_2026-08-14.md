# AegisDrive Console-Web 前端 vs 云端区块链体系 差距审计报告

**审计日期**: 2026-08-14
**审计类型**: 只读代码审计（未修改任何代码/文档/状态）
**审计范围**: `apps/console-web`（前端）↔ `apps/cloud-api-go` / `apps/cloud-workers-go` / `apps/gateway-cpp` / `infra/nginx`（云端区块链体系）
**入口边界**: 分支 `feature/rm2-01b-keri-go`，HEAD `a277159a`；工作树仅 3 个未跟踪治理文档（outputs/OVB*、两系统闭环），无代码漂移

---

## 1. 结论摘要（TL;DR）

前端**不是"没做"**——API 层已封装了大部分 P0 新聚合端点（`/digital-key/ops/*`、`/v2x/ops/*`、`/governance/ops/*`、`/ops/entities/{id}/panorama`），且 DigitalKey/V2X/Governance 三个主视图已接线新 API。真正的问题有四类：

| # | 类别 | 严重度 | 一句话 |
|---|------|--------|--------|
| D1 | **部署断链**：生产 nginx 无反代 `/gateway`、`/simulator`；`/api/v1/gateway/*` 会打到 cloud-api 而非 gateway-cpp | 🔴 严重 | 生产环境 Gateway/Simulator 相关页面全部 404 |
| D2 | **后端有、前端无**：约 25 个后端真实路由前端完全没有封装/视图 | 🔴 严重 | RM2 供应商/OEM/ECU 准入、offline DK、operations ledger、health-matrix 聚合 |
| D3 | **封装了、没接线**：`getGovernanceV2`、Merkle 验证三件套、trust-events 等 6+ 个 API 封装后零视图调用 | 🟠 高 | API 层超前于视图层，形成死代码 |
| D4 | **注册表过期**：apiRegistry.ts 大量 PLANNED 路径在后端不存在，后端真实路径未登记 | 🟡 中 | 前端接口地图失真，误导后续开发 |
| D5 | **KERI/15 合约体系零覆盖**：前端没有任何 KERI AID/状态/checkpoint 展示 | 🟡 中 | 云端身份权威已切 KERI Go，前端仍是黑盒 |
| D6 | **HealthSummaryView 仍用 Promise.allSettled 拼 6+ API**，后端已提供 `/system/ops/health-matrix` 聚合端点 | 🟠 高 | 后端注释明确"Replaces the frontend's Promise.allSettled"，前端未跟进 |

前端工程自身健康：**139 个单测全部 PASS、vue-tsc typecheck PASS**（本审计现场运行验证）。问题不在工程质量，在**接线与覆盖**。

---

## 2. 事实基线

### 2.1 前端（apps/console-web）
- 技术栈: Vue 3.5 + Vite 5 + TypeScript + Pinia + Three.js (0.166) + ECharts + axios
- 文件规模: ~130 个 .ts/.vue 源文件（src/ 下），19 个 API 模块
- API 基底: `/api/v1`（`VITE_API_BASE_URL=/api/v1`），v2 用 per-call `baseURL: '/api/v2'`
- 最后提交: `66cdfbc3` (2026-08-12, RM2-11 projection + API v2 + Entity Panorama)
- **8-12 之后云端侧发生的、前端未跟进的重构**: KERI Go 替换 Python（ADR-011 G0-G10, 8-14 完成）、15 合约统一部署（RM2-DEPLOY15, 8-14）、GC-01..05 治理闭包（8-14）、settlement-feedback/projection worker 生产接线

### 2.2 云端区块链体系
- cloud-api-go: chi router（`internal/http/router.go`），约 140 条路由，/api/v1 + /api/v2 双版本
- cloud-workers-go: 16 个 cmd（anchor/evidence/ota/dk/v2x/command/telemetry/projection/settlement-feedback/keri-verifier-go 等）
- gateway-cpp: 提供 `/gateway/*` 与 `/api/v1/gateway/*` 路由（gateway_api_routes.cpp）
- 生产反代: `infra/nginx/conf.d/aegisdrive.conf`（reverse-proxy nginx）

---

## 3. 发现明细

### D1 🔴 部署断链：生产 nginx 反代缺 `/gateway`、`/simulator`，`/api/v1/gateway/*` 打错上游

**证据**:
- `infra/nginx/conf.d/aegisdrive.conf` 只有两条规则：
  ```
  location /api/  → cloud-api:8000
  location /      → console-web:5173
  ```
- 前端 `src/api/gateway.ts` 直接 fetch：
  - `fetch('/gateway/health')`（getGatewayDirectHealth）
  - `fetch('/gateway/profile')`（getGatewayDirectProfile）
  - `fetch('/api/v1/gateway/risks?limit=…')`（getGatewayRisks）
  - `fetch('/simulator/cockpit/state')`（getSimulatorCockpitState）
  - `fetch('/api/v1/gateways/{id}/runtime')`（getGatewayRuntime）
- gateway-cpp 实际注册（`apps/gateway-cpp/**/gateway_api_routes.cpp`）: `/gateway/health`、`/gateway/profile`、`/api/v1/gateway/risks`、`/api/v1/gateway/ota/verify-install` 等
- cloud-api router.go **没有** `/api/v1/gateway/risks` 等路由

**影响**:
- 生产环境 `/gateway/health`、`/gateway/profile`、`/simulator/cockpit/state` → 走 `location /` 反代到 console-web → 返回 SPA index.html → JSON 解析失败（前端虽然 try/catch 了，但功能失效）
- `/api/v1/gateway/risks` → 走 `location /api/` 反代到 cloud-api:8000 → **404**（该路由属于 gateway-cpp）
- 开发环境 vite proxy 配了 `/gateway → 8200`、`/simulator → 8400`（vite.config.ts），所以**开发可跑、生产必挂**——典型的"本地能用"陷阱

**修复方向**: 生产 nginx 增加 `/gateway → gateway-cpp:8200`、`/simulator → vehicle-simulator:8400`；或前端将 gateway/simulator 调用统一改为经 cloud-api 的反代路径（需后端加透明代理端点）。

---

### D2 🔴 后端有、前端无：约 25 个真实路由前端完全没有封装/视图

按业务域分类（后端证据 = `apps/cloud-api-go/internal/http/router.go`）：

| 业务域 | 后端路由（router.go 行号） | 前端状态 |
|--------|---------------------------|----------|
| **Operation Ledger** | `GET /operations/{operation_id}` (L254) | ❌ 无封装（grep `getOperation` 零命中） |
| **Health Matrix 聚合** | `GET /system/ops/health-matrix` (L259) | ❌ 无封装；HealthSummaryView 仍用 `Promise.allSettled` 拼 6+ API（L488） |
| **OTA 供应商/OEM/ECU 准入** | `POST /ota/suppliers/precheck-proposal` (L77)、`POST /ota/oem/approve` (L78)、`POST /ota/oem/release-proposals` (L79)、`POST /ota/ecus/bind-target` (L80)、`POST /ota/ecus/execute-sim` (L81)、`POST /ota/suppliers` (L157)、`POST /ota/oem/approvers` (L158)、`POST /ota/ecus` (L159)、`POST /ota/permits/pre-state` (L160)、`POST /ota/permits/issue` (L161) | ❌ 全部无封装（RM2 新体系入口，前端完全没有） |
| **DK Authorizations（P0-3）** | `POST /digital-key/authorizations` (L138)、`GET /digital-key/authorizations` (L139)、`POST /digital-key/authorizations/{key_id}/revoke` (L140) | ❌ digitalKey.ts 只有 status/旧 governance 授权；无 authorizations 创建/撤销 |
| **Offline DK（RM2-08H）** | `POST /digital-key/offline-lease/issue` (L141)、`POST /digital-key/offline-lease/reconcile` (L142) | ❌ 无封装、无视图（离线钥匙签发/对账——RM2 核心能力） |
| **Governance audit 写** | `POST /governance/audit` (L194) | ❌ 只有 GET（getAuditLogs），无 CreateAuditLog |
| **Campaign precheck** | `POST /ota/campaigns/precheck` (L267) | ❌ 无封装 |
| **API v2 全套** | `/api/v2/control/events` (L350)、`/control/subjects/{id}` (L352)、`/subjects/{id}/capabilities` (L357)、`/subjects/{id}/eligibility` (L358)、`/authorizations/{id}` (L361)、`/operations/{operation_id}` (L364)、`/operations/{id}/audit-bundle` (L365) | ⚠️ 仅 `getGovernanceV2`（governance.ts L357），且无视图调用（见 D3） |
| **链信息补充** | `GET /chain/tx/{txHash}` (L40)、`GET /chain/contracts` (L38) | ⚠️ chain.ts 有封装；但 BesuNetworkConsole 用 besu.store，未接 `getChainContracts` |

---

### D3 🟠 封装了、没接线：API 层超前，视图零调用

**证据**（封装文件 + 全仓库 grep 视图调用 = 零命中）:

| 已封装 API | 位置 | 视图调用 |
|-----------|------|---------|
| `getGovernanceV2`（/api/v2/subjects/{id}/governance，RM2-11 治理读模型） | governance.ts L357 | ❌ 无任何 .vue 调用 |
| `verifyBatchIntegrity`（/evidence/batches/{id}/verify-integrity） | evidence.ts L370 | ❌ 无视图调用 |
| `getMerkleProof`（/evidence/batches/{id}/events/{eid}/merkle-proof） | evidence.ts L388 | ❌ 无视图调用 |
| `verifyEventProof`（/evidence/batches/{id}/events/{eid}/verify-proof） | evidence.ts L403 | ❌ 无视图调用 |
| `getTrustEvents` / `getTrustEventsBySubject`（/governance/trust-events*） | governance.ts L284/L300 | ❌ GovernanceView 的 trust-events-list 模板存在但未 import 此函数 |
| `getCampaignOpsDetail` / `listCampaignTasks` / `postCampaignAction` | ota.ts L331/L315/L349 | ⚠️ OtaCampaignView 引用 ops-detail 模板（L149-234），但需确认 script 侧完整接线（有 501 提示文案说明已尝试） |
| `listDigitalKeyOpsGrants`/`listV2XOpsEvents` 等 | opsBusiness.ts | ✅ DigitalKeyView/V2xView 已接线（D2 反向：这部分是好的） |

**说明**: 这些是 P0/RM2-11 明确要求"前端必须使用"的端点（后端注释原文：`Replaces the frontend's Promise.allSettled拼接`、`Frontend MUST NOT hardcode AUD status`、`The Web Console must use this endpoint for reputation-transition views`），前端 API 层写了但页面没接，等于后端做了聚合、前端还在用旧的散装拼装。

---

### D4 🟡 注册表过期：apiRegistry.ts 失真

**证据**（`src/config/apiRegistry.ts`）:

| 注册表条目 | 标注 | 后端事实 |
|-----------|------|---------|
| `ota-tasks` `/api/v1/ota/tasks` | PLANNED "接口未实现" | ❌ 后端无此路由；真实路径 `/ota/campaigns/{id}/tasks`（router.go L274） |
| `digital-key-grants` `/api/v1/digital-key/grants` | PLANNED "接口未实现" | ❌ 后端无；真实 `/digital-key/ops/grants`（L293） |
| `digital-key-requests` `/api/v1/digital-key/requests` | PLANNED | ❌ 真实 `/digital-key/ops/requests`（L288） |
| `digital-key-decisions` `/api/v1/digital-key/decisions` | PLANNED | ❌ 真实 `/digital-key/ops/requests/{id}/decision`（L291） |
| `v2x-events` `/api/v1/v2x/events` | PLANNED | ❌ 真实 `/v2x/ops/events`（L312） |
| `v2x-decisions` `/api/v1/v2x/decisions` | PLANNED | ❌ 无此路由 |
| `logs-api-errors` `/api/v1/logs/api-errors` | PLANNED | ❌ 后端无此路由 |
| `gateway-risks` `/api/v1/gateway/risks` | ACTIVE | ⚠️ 属于 gateway-cpp 而非 cloud-api；生产反代会 404（见 D1） |
| `gateway-ota-verify-install` 等 `/api/v1/gateway/*` | ACTIVE | ⚠️ 同上，归属错误 |
| `/digital-key/ops/*`、`/v2x/ops/*`、`/governance/ops/*`、`/ops/entities/{id}/panorama`、`/audit/unified`、`/audit/aud-status` | **未登记** | ✅ 后端已实现且前端已用——但注册表一个条目都没有 |

**影响**: 注册表是"所有接口统一登记"的唯一权威（文件头声明），现在一半过期一半缺失，新增开发会被误导（以为 PLANNED 就没实现，实际已实现且路径不同）。

---

### D5 🟡 KERI / 15 合约体系零覆盖

**证据**: 前端全仓库 grep `keri` 仅命中 `opsBusiness.ts` 的 `chain_checkpoint_status` 注释（"Always 'NOT_CONFIGURED' until a chain checkpoint contract is deployed"）与 `governance.ts` 的 `checkpoint_status` 字段定义；**没有任何 KERI AID/状态/事件/KEL 视图**。

**云端事实**（本仓库已生效）:
- KERI Go verifier 是**唯一身份权威**（ADR-011 G10 COMPLETE，Python 已删）
- 15 合约已全部部署（RM2-DEPLOY15，block 51-65）
- checkpoint / reputation-checkpoint 接口已存在（`/governance/ops/reputation/{id}/checkpoint`）

**影响**: 身份权威是 KERI，但运维控制台里看不到 AID、事件序号、SAID、验证状态——"链上身份"页展示的是旧 governance identities 表，与 KERI 真相脱节。答辩/演示时无法证明 KERI 闭环。

---

### D6 🟠 HealthSummaryView 未使用后端聚合

**证据**:
- 后端 `GET /system/ops/health-matrix`（router.go L259）注释: `Aggregates infrastructure (MySQL/MinIO/Besu), fleet, evidence, chain, OTA, digital key, V2X, governance health. Replaces the frontend's Promise.allSettled of 6+ APIs.`
- 前端 `HealthSummaryView.vue` L488: `const results = await Promise.allSettled([...])`（仍逐项拼 6+ API）

**影响**: 与后端设计意图直接相悖；每次刷新 6+ 并发请求，后端聚合能力闲置。这是"后端已做、前端没跟上"的最典型代表。

---

## 4. 前端已做对的部分（不重复劳动）

- ✅ `opsBusiness.ts`（20.8KB）封装了 DK/V2X/Governance 三大 ops 全套端点，类型完整
- ✅ DigitalKeyView 已用 `listDigitalKeyOpsRequests/Grants` + `decide/revoke`（L1199-1262）
- ✅ V2xView 已用 `listV2XOpsCandidates/Events` + `postV2XOpsCandidateAction`（L845-937）
- ✅ GovernanceView 已用 `getGovernanceReputation` + `createGovernanceReputationCheckpoint`（L1507/L1557）
- ✅ EntityPanoramaView 已用 `getEntityPanorama` + `getGovernanceReputation`（L784/L936）
- ✅ audit.ts 封装了 `/audit/unified` + `/audit/aud-status`（UnifiedAuditView 已接线）
- ✅ 单测覆盖 9 个 spec 139 例全 PASS；typecheck 零错误

---

## 5. 改造建议（按波次，供拍板）

### 波次 1：修部署断链（D1）—— 半天
- `infra/nginx/conf.d/aegisdrive.conf` 增加:
  ```
  location /gateway/    { proxy_pass http://gateway-cpp:8200; ... }
  location /simulator/  { proxy_pass http://vehicle-simulator:8400; ... }
  ```
- 或改前端 gateway.ts 统一走 cloud-api 代理（需后端加透明转发端点，侵入更大，不推荐）
- 验证: 生产 compose 起栈后 curl `/gateway/health`、`/api/v1/gateway/risks` 返回 JSON 而非 index.html

### 波次 2：视图接线 + 注册表修正（D3/D4/D6）—— 1~2 天
- HealthSummaryView 改用 `/system/ops/health-matrix`
- UnifiedAuditView/EntityPanoramaView 已接；补: GovernanceView 接 `getTrustEvents`、EvidenceView 接 Merkle 验证三件套、EntityPanorama 详情页接 `getGovernanceV2`
- apiRegistry.ts 全量重写：删 7 个假 PLANNED、加 ops 系列 + health-matrix + operations ledger + offline-lease

### 波次 3：补齐后端有前端无的业务入口（D2）—— 2~3 天
- DK 页: `/digital-key/authorizations` 创建/撤销 + `/digital-key/offline-lease/issue`
- OTA 页: campaign precheck + 供应商/OEM/ECU 准入（或至少放管理入口）
- 新增/复用 Operation Ledger 视图: `/operations/{operation_id}`（P0-1 状态机是"操作贯穿"的展示核心）

### 波次 4：KERI 身份视图（D5）—— 规划后再定
- 新增 KERI 页（或扩 GovernanceView）: AID 查询 `/v1/aids/{aid}/state`（keri-verifier-go 8600）、checkpoint 状态、15 合约部署清单 `/chain/contracts`
- 依赖: 前端是否直连 keri-verifier（需加反代 `/keri → keri-verifier:8600`）或走 cloud-api 代理

---

## 6. 审计纪律声明

- 本审计为**只读**：未修改任何代码、文档、任务卡、数据库或链上状态
- 验证手段：读代码（router.go / api/*.ts / views / nginx conf / compose）+ 现场运行 `npx vitest run`（9 文件 139 例 PASS）+ `npx vue-tsc --noEmit`（EXIT=0）
- 仓库未变更：`git status --porcelain` 基线 3 行（均为 outputs/ 治理文档），审计后一致
- 证据文件: 本文档 + 上述 file:line 引用均可复核

---

*报告完毕。所有结论均有 file:line 证据，可独立重放。*
