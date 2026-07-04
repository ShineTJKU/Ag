# Console Subpage Workflow Audit

审计时间：2026-06-29  
审计范围：Console Web 子页面、业务工作流、接口调用、日志/事件分类现状  
审计方式：只读审计，本轮不修改前端/后端/脚本/Qt/样式

## 1. 审计范围

已读取范围：

- `apps/console-web/src/router/**`
- `apps/console-web/src/layouts/**`
- `apps/console-web/src/views/**`
- `apps/console-web/src/components/**`
- `apps/console-web/src/api/**`
- `apps/console-web/src/stores/**`
- `apps/console-web/src/config/**`
- `apps/console-web/src/utils/**`
- `apps/cloud-api-go/internal/http/**`
- `apps/gateway-cpp/src/**`
- `apps/gateway-cpp/include/**`
- `apps/vehicle-simulator/src/**`
- `scripts/**`
- `docs/console_frontend_backend_closure_audit.md`
- `docs/api_interface_registry.md`
- `docs/frontend_route_ownership.md`
- `docs/frontend_polling_strategy.md`

审计结论口径：

- “真实数据”指页面直接调用 Cloud API / Gateway / Simulator 当前实现返回的数据。
- “假数据 / mock / fallback”指页面或服务层自己推导、兜底、模拟进度、静态注册表、DEV fallback、固定时间戳，不等同于“完全不可用”。
- “工作流闭环”指页面能够完成从列表/状态查看，到关键动作，到结果/事件/回执确认的完整链路。

## 2. 当前路由与子页面清单

| 页面名称 | 路由路径 | Vue 文件 | 所属模块 | 当前展示内容 | 当前主要操作 | 调用接口 | 数据来源 | 是否真实数据 | 是否存在假数据 / mock / fallback | 是否有日志或事件展示 | 是否有详情抽屉 | 是否有筛选 / 搜索 / 分页 | 是否有操作按钮 | 是否有危险操作 | 是否应该保留 | 应该归属到哪个模块 | 当前问题 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 登录 | `/login` | `views/auth/LoginView.vue` | 废弃 / 待合并 | 登录表单 | 登录 | `/api/v1/auth/login` | Cloud API | 是 | 否 | 否 | 否 | 否 | 是 | 否 | 保留 | 用户权限 | 非本轮重点业务页 |
| Dashboard | `/dashboard` | `views/dashboard/DashboardView.vue` | Dashboard 总览 | 左右双侧态势面板 + 3D Demo + 命令面板 | 跳转业务页、切换 Demo 模式 | `/api/v1/runtime/matrix`, `/api/v1/fleet/status`, `/api/v1/fleet/security-stream`, `/api/v1/evidence/status`, `/api/v1/evidence/batches`, `/api/v1/evidence/pending`, `/api/v1/chain/status`, `/api/v1/besu/validators`, `/api/v1/governance/identities`, `/api/v1/governance/authorizations`, `/api/v1/governance/revocations`, `/api/v1/fleet/gateway-bindings`, `/api/v1/digital-key/status`, `/api/v1/v2x/candidates`, `/gateway/health`, `/gateway/profile`, `/simulator/health` | Cloud API + Gateway + Simulator | 大部分是 | 有。告警处置率、队列闭环率、风险来源、Demo phase 文案均为前端推导；3D 场景是演示层 | 有，最近高风险事件 | 否 | 否 / 否 / 否 | 是 | 否 | 保留 | Dashboard 总览 | 页面已偏“聚合态势 + Demo”，但不提供 drill-down 详情与处置闭环 |
| 车队总览 | `/fleet` | `views/fleet/FleetOverviewView.vue` | 车队资产管理 | 车队摘要、车辆列表、网关列表、OTA 分发、安全事件流 | 刷新、按状态过滤、进入单车详情 | `/api/v1/fleet/vehicles`, `/api/v1/fleet/gateways`, `/api/v1/fleet/status`, `/api/v1/fleet/ota-distribution`, `/api/v1/fleet/security-stream` | Cloud API | 是 | 有。`fleet.service.getFleetOverview()` 在部分失败时回退零值状态 | 有，安全事件流 | 否 | 有 / 否 / 否 | 是 | 否 | 保留 | 车队资产管理 | 没有真实绑定详情、没有网关运行时详情、没有分页搜索 |
| 车辆详情 | `/fleet/:vin` | `views/fleet/FleetDetailView.vue` | 车队资产管理 | 车辆基础信息、OTA 分发、车辆安全时间线、网关摘要 | 返回总览 | 复用 `/api/v1/fleet/vehicles`, `/api/v1/fleet/gateways`, `/api/v1/fleet/ota-distribution`, `/api/v1/fleet/security-stream`, 另加载 `/api/v1/ota/releases`, `/api/v1/ota/campaigns` 但页面未直接使用 | Cloud API | 是 | 有。详情并未调用单车专用接口，只是从列表本地筛选 | 有，安全事件时间线 | 否 | 否 / 否 / 否 | 否 | 否 | 保留 | 车队资产管理 | 不是“真实单车详情”，没有 cockpit/simulator/gateway runtime/绑定链上回执 |
| OTA 固件管理 | `/ota/releases` | `views/ota/OtaReleaseView.vue` | OTA 可信升级管理 | 固件列表、上传区、活动列表、授权表单、活动创建表单 | 上传、发布、锚定、撤销、删除、创建 grant、创建 campaign、启动/暂停/撤销活动 | `/api/v1/ota/releases`, `/api/v1/ota/releases/upload`, `/api/v1/ota/releases/{id}/publish`, `/api/v1/ota/releases/{id}/anchor`, `/api/v1/ota/releases/{id}/revoke`, `/api/v1/ota/releases/{id}`, `/api/v1/ota/campaigns`, `/api/v1/ota/campaigns/{id}/start|pause|revoke`, `/api/v1/ota/access-grants` | Cloud API | 是 | 有。上传进度条是前端随机模拟到 90%；工作流说明是静态文案 | 否 | 否 | 有 / 否 / 否 | 是 | 是，删除/撤销/锚定/启动活动 | 保留 | OTA 可信升级管理 | 具备写操作，但看不到任务级执行记录、grant 生命周期、Evidence 回执追踪 |
| OTA 活动详情 | `/ota/:campaignId` | `views/ota/OtaCampaignView.vue` | OTA 可信升级管理 | 活动信息、发布详情、升级总体进度、目标车辆列表 | 启动、暂停 | `/api/v1/ota/campaigns/{id}`, `/api/v1/ota/releases`, `/api/v1/fleet/vehicles`, `/api/v1/fleet/ota-distribution` | Cloud API | 是 | 有。进度完全依赖 campaign detail 返回；未见 task 明细接口 | 否 | 否 | 否 / 否 / 否 | 是 | 否 | 保留 | OTA 可信升级管理 | 无任务页，无失败明细，无回滚、重试、单车执行轨迹 |
| 数字钥匙 | `/digital-key` | `views/digital-key/DigitalKeyView.vue` | Digital Key 管理 | 状态摘要、Key Grant 表、即将过期授权、治理授权、吊销记录、绑定关系 | 刷新、切 tab、吊销选中 grant、加载 revocations/expiring | `/api/v1/digital-key/status`, `/api/v1/governance/authorizations`, `/api/v1/governance/authorizations/expiring`, `/api/v1/governance/revocations`, `/api/v1/governance/authorizations/{id}/revoke` | Cloud API | 是 | 有。Grant 状态会被前端按过期时间推导 `expired/unknown` | 有，吊销记录 | 否 | 有 tab / 否 / 否 | 是 | 是，吊销授权 | 保留 | Digital Key 管理 | 没有 request 列表、没有用户请求结果流、没有 evidence/decision 关联 |
| V2X | `/v2x` | `views/v2x/V2xView.vue` | V2X 车路协同 | 候选池摘要、候选列表、来源列表 | 清空候选池 | `/api/v1/v2x/candidates`, `/api/v1/v2x/candidates/clear` | Cloud API | 是 | 否 | 候选列表可算事件候选，但不是完整日志页 | 否 | 否 / 否 / 否 | 是 | 是，清空候选池 | 保留 | V2X 车路协同 | 只有候选池，没有消息事件、拒绝原因审计、evidence 对应链路 |
| Evidence | `/evidence` | `views/evidence/EvidenceView.vue` | Evidence 证据审计 | 状态环、事件时间线、待锚定、批次列表、测试事件与运维操作 | 批量锚定、恢复 pending、verify-chain、tamper-check、提交测试事件、加载详情 | `/api/v1/evidence/status`, `/api/v1/evidence/events`, `/api/v1/evidence/events/{id}`, `/api/v1/evidence/batches`, `/api/v1/evidence/pending`, `/api/v1/evidence/batch-anchor`, `/api/v1/evidence/recover-pending`, `/api/v1/evidence/verify-chain`, `/api/v1/evidence/tamper-check`, `/api/v1/evidence/events`(POST) | Cloud API | 是 | 有。前端会把“ANCHORED 但 block_number<=0”降级成 `PENDING_RECEIPT/BATCHED`，是安全纠偏；测试事件是人工写入 | 有，事件/批次/待锚定/错误提示 | 展开式详情，不是抽屉 | 有过滤 / 否 / 有“加载更多” | 是 | 是，批量锚定/篡改检测/恢复 | 保留 | Evidence 证据审计 | 已有最完整闭环雏形，但缺少分类视图与批次回执生命周期页 |
| 链上治理 | `/governance` | `views/governance/GovernanceView.vue` | 链上治理 | 治理实体、授权、信任视图、可信节点、撤销记录、审计日志 | 注册实体、授权发布者/车辆、撤销实体、吊销授权 | `/api/v1/governance/entities`, `/api/v1/governance/identities`, `/api/v1/governance/authorizations`, `/api/v1/governance/authorizations/expiring`, `/api/v1/governance/trust-view`, `/api/v1/governance/trusted-nodes`, `/api/v1/governance/audit`, `/api/v1/governance/revocations`, `/api/v1/governance/entities/register`, `/api/v1/governance/entities/{id}/revoke`, `/api/v1/governance/publishers/authorize`, `/api/v1/governance/vehicles/authorize`, `/api/v1/governance/authorizations/{id}/revoke` | Cloud API | 是 | 少量。审计与节点列表是当前接口原样展示，无分页过滤 | 有，审计日志/撤销记录 | 否 | 有类型过滤 / 否 / 否 | 是 | 是，注册/授权/撤销 | 保留 | 链上治理 | 页面承载过多，Gateway 管理与治理审计混在一起，未拆身份/授权/撤销子页面 |
| Besu | `/besu` | `views/besu/BesuNetworkConsole.vue` | 链上治理 | 验证者、区块、交易、Anchor History、链路摘要 | 刷新 | `/api/v1/besu/client-version`, `/api/v1/besu/network`, `/api/v1/besu/block/latest`, `/api/v1/besu/peers`, `/api/v1/besu/validators`, `/api/v1/besu/metrics/summary`, `/api/v1/evidence/batches`, `/api/v1/evidence/events` | Cloud API | 是 | 有。`anchorHistory` 是前端用 evidence batch/event 拼出的派生历史 | 有，Anchor History/Latest Blocks | 否 | 否 / 否 / 否 | 是 | 否 | 保留 | 链上治理 | 15s 轮询偏高；只读且无治理动作；与 Governance 边界需重新划分 |
| 接口管理 | `/api-center` | `views/api/ApiCenterView.vue` | 接口管理 | 本地接口注册表、生命周期筛选、GET 测试器 | 测试 GET 接口 | 本地 `apiRegistry.ts` + `fetch(api.path)` | 静态注册表 + 运行时 HTTP | 部分真实 | 是。页面主体不是后端注册表，而是前端静态维护表 | 否 | 测试结果弹窗 | 有筛选 / 搜索 / 否 | 是 | 低风险测试按钮 | 保留 | 接口管理 | 与“真实接口现状”存在维护偏差风险 |
| 测试报告 | `/reports` | `views/reports/ReportsView.vue` | 测试报告 | 测试运行列表、来源目录、证据文件路径 | 仅查看 | `/api/v1/reports/runs` | Cloud API | 是 | 否 | 不是日志分类页，只是报告索引 | 否 | 否 / 否 / 否 | 否 | 否 | 保留 | 测试报告 | 属于开发/验收视图，不是 Console 核心业务页 |
| 部署检查 | `/deployment` | `views/deployment/DeploymentView.vue` | 部署检查 | Docker/K8s 检查项、报告目录 | 仅查看 | `/api/v1/deployment/status` | Cloud API | 是 | 否 | 不是系统运行日志，只是检查结果 | 否 | 否 / 否 / 否 | 否 | 否 | 保留但应弱化 | 部署检查 | 属于开发/运维侧，不应与核心业务并列高频入口 |
| 用户管理 | `/admin/users` | `views/admin/UserManagementView.vue` | 用户权限 | 用户表、角色表、权限表、创建表单、删除确认 | 创建、启用/禁用、删除 | `/api/v1/auth/users`, `/api/v1/auth/roles`, `/api/v1/auth/permissions`, `/api/v1/auth/users`(POST), `/api/v1/auth/users/{id}/status`, `DELETE /api/v1/auth/users/{id}` | Cloud API | 代码意图是真实，但后端路由缺删除接口 | 有。页面调用 `deleteUser`，但 `router.go` 中无 `DELETE /api/v1/auth/users/{id}` | 否 | 删除确认弹窗 | 有状态过滤 / 否 / 否 | 是 | 是，删除用户 | 保留 | 用户权限 | 前端存在删除工作流，后端当前路由未见支持，闭环断裂 |
| 区块链旧入口 | `/blockchain` | 路由重定向 | 废弃 / 待合并 | 重定向到治理页 | 无 | 无 | 无 | 否 | 否 | 否 | 否 | 否 | 否 | 否 | 不保留独立页 | 废弃 / 待合并 | 只有 redirect，不是独立页面 |
| Settings 旧入口 | `/settings` | 路由重定向 | 废弃 / 待合并 | 重定向到用户管理 | 无 | 无 | 无 | 否 | 否 | 否 | 否 | 否 | 否 | 否 | 不保留独立页 | 废弃 / 待合并 | 没有独立 Settings 页 |
| 404 | `/:pathMatch(.*)*` | `views/error/NotFoundView.vue` | 废弃 / 待合并 | 未命中路由 | 返回 | 无 | 无 | 否 | 否 | 否 | 否 | 否 | 否 | 否 | 保留 | 废弃 / 待合并 | 非业务页 |

额外不存在但需求中点名的页面：

- `Dashboard Summary` 独立聚合接口页不存在，只有 `dashboard.store.ts` 聚合。
- `Gateway 管理` 独立子页面不存在，现混在 `GovernanceView`、`FleetOverviewView`、`Dashboard`。
- `OTA Tasks` 页面不存在，当前只有 `releases` 与 `campaign` 两层。
- `Digital Key Grants / Requests` 未拆分页；没有 Requests 页。
- `Evidence / Anchor` 未拆子页面；Anchor 只作为 `EvidenceView` 中的批次与操作。
- `Governance / Identity / Authorization / Revocation` 未拆分页。
- `Blockchain / QBFT` 旧入口不存在实体页面，只有 `/besu` 与 `/governance`。

## 3. 每个子页面当前工作流

### 页面：Dashboard

- 入口：侧边栏“安全态势总览”。
- 用户能看到什么：车队接入健康、Gateway 云端闭环、可信业务闭环、证据与链上闭环、攻击告警、最近高风险事件、风险来源分布、待处理队列，以及 3D Demo 场景。
- 用户能筛选什么：无业务筛选；只能展开/收起侧栏、切换 Demo 模式。
- 用户能点击什么：部分指标卡跳转到 `/fleet`、`/governance`、`/ota/releases` 等；命令面板导航；Demo 控件。
- 点击后发生什么：路由跳转或切换场景，不在 Dashboard 内展开详情。
- 调用哪些接口：`refresh()` 一次加载 16 组接口，`poll()` 每 30 秒轮询 `runtime/matrix`、`chain/status`、`evidence/status`、`gateway/health`、`evidence/batches`、`evidence/pending`、`besu/validators`。
- 接口返回哪些关键字段：车队数量、绑定数量、事件流 `event_type/result/risk_level`、证据 `pending_count/anchored_count/tx_hash/block_number`、治理数量、Gateway `profile_source/binding_status/active_grants`。
- 成功态怎么显示：各卡片显示比率、计数、告警文本。
- 失败态怎么显示：`loadState=partial/error`，卡片退化为“未加载/暂无数据”，但无统一错误面板。
- 空状态怎么显示：多用“暂无数据”“今日暂无告警”“锚定验收未完成”。
- 是否形成业务闭环：否。
- 闭环缺口是什么：只展示聚合态，不提供 drill-down、处置、确认回执；队列闭环率与处置率为前端推导，不是实际任务流。

### 页面：车队总览 / Fleet

- 入口：侧边栏“车辆资产”或 Dashboard 指标卡。
- 用户能看到什么：车队摘要、网关列表、车辆列表、OTA 分发、安全事件流、运营状态。
- 用户能筛选什么：车辆状态 tab。
- 用户能点击什么：刷新、状态 tab、车辆行。
- 点击后发生什么：车辆行进入 `/fleet/:vin`。
- 调用哪些接口：`fleet/vehicles`、`fleet/gateways`、`fleet/status`、`fleet/ota-distribution`、`fleet/security-stream`。
- 接口返回哪些关键字段：车辆 `vin/model/current_version/risk_level/ota_status/status`，网关 `gateway_id/trust_status/online_status`，状态摘要 `high_risk_vehicles/ota_pending`。
- 成功态怎么显示：表格和卡片。
- 失败态怎么显示：顶部 error banner。
- 空状态怎么显示：`暂无车辆 / 暂无网关 / 暂无 OTA 分发数据 / 暂无安全事件`。
- 是否形成业务闭环：部分形成。
- 闭环缺口是什么：只能看，不支持绑定修复、网关 runtime 详情、分页搜索、单车 cockpit 真实钻取。

### 页面：车辆详情

- 入口：Fleet 列表点击 VIN。
- 用户能看到什么：车辆基础信息、网关摘要、OTA 分发、车辆安全时间线。
- 用户能筛选什么：无。
- 用户能点击什么：返回。
- 点击后发生什么：无详情动作。
- 调用哪些接口：本页不调单车专用详情接口；只是复用已加载列表并补拉 `ota/releases`、`ota/campaigns`。
- 接口返回哪些关键字段：主要来自车队列表本身。
- 成功态怎么显示：卡片与时间线。
- 失败态怎么显示：找不到车辆时显示“未找到车辆”。
- 空状态怎么显示：暂无网关信息 / 暂无 OTA 分发记录 / 暂无安全事件。
- 是否形成业务闭环：否。
- 闭环缺口是什么：没有 `/simulator/cockpit/state`、`/gateways/{id}/runtime`、绑定链上回执、操作日志。

### 页面：Gateway 管理

- 页面不存在 / 路由不存在 / 只有占位 / 需要合并到某模块。
- 当前事实：Gateway 信息分散在 `Dashboard`、`FleetOverview`、`GovernanceView`，没有独立管理页。

### 页面：OTA / Releases / Campaigns / Tasks

- Releases 入口：侧边栏“可信升级”。
- 用户能看到什么：固件清单、活动列表、上传区、授予访问授权、创建活动。
- 用户能筛选什么：固件状态 tab。
- 用户能点击什么：上传、发布、锚定、撤销、删除、创建 grant、创建 campaign、启动/暂停/撤销活动。
- 点击后发生什么：直接调用对应 POST/DELETE 接口，局部刷新列表。
- 调用哪些接口：`ota/releases*`、`ota/campaigns*`、`ota/access-grants`。
- 接口返回哪些关键字段：release `status/version/package_hash/merkle_root`，campaign `status/strategy/target_vehicles/progress`。
- 成功态怎么显示：列表状态变更、上传成功消息。
- 失败态怎么显示：大多仅 `console.error` 或结果 banner，缺少统一错误面板。
- 空状态怎么显示：暂无固件发布 / 暂无 OTA 活动。
- 是否形成业务闭环：部分形成。
- 闭环缺口是什么：没有 `tasks` 层；无单车执行、失败原因、回滚、重试、evidence 关联、receipt 跟踪。

### 页面：Digital Key / Grants / Requests

- 入口：侧边栏“数字钥匙”。
- 用户能看到什么：状态摘要、绑定关系、Grant 列表、即将过期授权、全部授权、吊销记录。
- 用户能筛选什么：tab 级切换。
- 用户能点击什么：选中 grant、吊销、刷新 revocations。
- 点击后发生什么：POST 到 `governance/authorizations/{id}/revoke` 并刷新状态。
- 调用哪些接口：`digital-key/status`、`governance/authorizations`、`governance/authorizations/expiring`、`governance/revocations`。
- 接口返回哪些关键字段：grant id、vehicle_id、gateway_id、release_id、expires_at、revoked。
- 成功态怎么显示：顶部操作结果提示、状态刷新。
- 失败态怎么显示：操作结果提示或空表回退。
- 空状态怎么显示：暂无记录。
- 是否形成业务闭环：部分形成。
- 闭环缺口是什么：没有 Requests 页，没有 request -> decision -> evidence -> revoke 的完整链路。

### 页面：V2X / Candidates / Events

- 入口：侧边栏“车路协同”。
- 用户能看到什么：候选池摘要、候选列表、来源列表。
- 用户能筛选什么：无。
- 用户能点击什么：清空候选池。
- 点击后发生什么：POST 清空候选池并重载。
- 调用哪些接口：`v2x/candidates`、`v2x/candidates/clear`。
- 接口返回哪些关键字段：`candidate_id/event_type/support_count/node_count/threshold/status/last_seen_at/sources`。
- 成功态怎么显示：候选池刷新。
- 失败态怎么显示：错误提示文案写入 `actionText`。
- 空状态怎么显示：明确提示“不能显示为 PASS；等待 V2X 事件或 Evidence 中出现记录”。
- 是否形成业务闭环：否。
- 闭环缺口是什么：没有事件历史、拒绝/确认日志、evidence/anchor 关联。

### 页面：Evidence / Events / Batches / Anchor

- 入口：侧边栏“证据审计”。
- 用户能看到什么：状态总览、证据事件时间线、待锚定列表、批次列表、详情展开。
- 用户能筛选什么：锚定状态、多关键词模块过滤。
- 用户能点击什么：展开详情、加载完整详情、批量锚定、恢复、校验、防篡改、提交测试事件。
- 点击后发生什么：调用对应 evidence POST 接口，并刷新 status/batches/pending/events。
- 调用哪些接口：`evidence/status`、`events`、`event detail`、`batches`、`pending`、`batch-anchor`、`recover-pending`、`verify-chain`、`tamper-check`、`events` POST。
- 接口返回哪些关键字段：`evidence_id/event_hash/prev_hash/anchor_status/tx_hash/block_number/batch_id/merkle_root`。
- 成功态怎么显示：操作结果条、事件/批次状态刷新。
- 失败态怎么显示：操作结果条或详情错误。
- 空状态怎么显示：暂无证据事件 / 暂无待锚定事件 / 暂无证据批次。
- 是否形成业务闭环：是，当前最接近闭环。
- 闭环缺口是什么：日志分类仍混在统一事件表；没有专门的 receipt pending 队列页、anchor 历史页、异常批次处置页。

### 页面：Governance / Identity / Authorization / Revocation

- 入口：侧边栏“链上治理”。
- 用户能看到什么：治理实体、授权列表、信任视图、可信节点、撤销记录、审计日志、即将过期授权。
- 用户能筛选什么：实体类型 tab。
- 用户能点击什么：注册实体、授权发布者/车辆、撤销实体、吊销授权。
- 点击后发生什么：直接 POST 调用接口，局部刷新 store。
- 调用哪些接口：`governance/entities`、`identities`、`authorizations`、`authorizations/expiring`、`trust-view`、`trusted-nodes`、`audit`、`revocations` 以及写接口。
- 接口返回哪些关键字段：`entity_id/entity_type/status/latest_tx_hash`，授权 `grant_id/domain/status/expires_at`，审计 `action/status/target_id`。
- 成功态怎么显示：列表刷新，少量 success result。
- 失败态怎么显示：不少写操作只有 `console.error`。
- 空状态怎么显示：暂无数据。
- 是否形成业务闭环：部分形成。
- 闭环缺口是什么：治理子域未拆分；审计日志没有筛选/搜索/分页；Gateway 绑定治理与链治理混在一起。

### 页面：Blockchain / Besu / QBFT

- `/blockchain` 页面不存在，只有重定向到 `/governance`。
- `/besu` 为真实页面。
- 用户能看到什么：validator、latest blocks、latest tx、anchor history、metrics。
- 用户能点击什么：刷新、跳转 evidence/governance。
- 调用哪些接口：`besu/*` + `evidence/events|batches`。
- 是否形成业务闭环：否。
- 闭环缺口是什么：只有只读查看，没有投票、提案、异常处置、审计联动。

### 页面：API Center

- 入口：侧边栏“接口管理”。
- 用户能看到什么：静态接口注册表、生命周期、Owner、Dashboard 使用标记。
- 用户能筛选什么：生命周期、domain、owner、method、Dashboard only、safe only、关键字。
- 用户能点击什么：对 GET 且 safe 的接口执行测试。
- 点击后发生什么：直接 `fetch(api.path)` 并显示结果。
- 调用哪些接口：不固定，取决于测试按钮。
- 是否形成业务闭环：否。
- 闭环缺口是什么：并非后端真实注册中心；没有当前页面调用关系、频率、调用失败统计。

### 页面：Settings

- 页面不存在 / 路由不存在 / 只有占位 / 需要合并到某模块。
- 当前事实：`/settings` 只是重定向到 `/admin/users`。

### 页面：Reports

- 入口：侧边栏“测试报告”。
- 用户能看到什么：测试运行列表、source_dirs、evidence/report 路径。
- 用户能点击什么：无。
- 是否形成业务闭环：否。
- 闭环缺口是什么：只是结果索引，不是测试流执行台。

### 页面：Deployment

- 入口：侧边栏“部署检查”。
- 用户能看到什么：部署检查项、路径、修改时间、报告目录。
- 用户能点击什么：无。
- 是否形成业务闭环：否。
- 闭环缺口是什么：只是检查列表，不是部署日志流或运维控制台。

### 页面：Admin / Users

- 入口：侧边栏“用户管理”。
- 用户能看到什么：用户表、角色表、权限表、删除确认。
- 用户能筛选什么：用户状态。
- 用户能点击什么：创建、启用/禁用、删除。
- 点击后发生什么：调用 auth API；删除会先出确认弹窗。
- 调用哪些接口：`auth/users`、`auth/roles`、`auth/permissions`、`auth/users` POST、`auth/users/{id}/status`、`deleteUser`。
- 接口返回哪些关键字段：用户名、状态、最近登录、角色、权限。
- 成功态怎么显示：列表刷新。
- 失败态怎么显示：多为 `console.error`。
- 空状态怎么显示：暂无用户数据。
- 是否形成业务闭环：部分形成。
- 闭环缺口是什么：删除接口在前端存在，但当前后端路由未看到对应 DELETE 实现。

## 4. 当前日志/事件展示清单

| 日志/事件名称 | 出现在哪个页面 | 组件文件 | 数据来源接口 | 字段 | 当前展示形式 | 是否真实数据 | 是否可筛选 | 是否可搜索 | 是否可分页 | 是否有级别 | 是否有业务域 | 是否有 evidence_id / tx_hash / block_number | 当前分类是否清楚 | 应该归入哪一类 | 问题 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 最近高风险事件 | Dashboard | `views/dashboard/DashboardView.vue` | `/api/v1/fleet/security-stream` | `timestamp/risk_level/event_type/result/vehicle_id/gateway_id` | 卡片列表 | 是 | 否 | 否 | 否 | 有 | 前端按 event_type 推断 | 否 | 不清楚 | 安全事件日志 / Gateway 判定日志 | 只有 3 条摘要，没有 evidence 或 tx 关联 |
| 攻击告警态势 | Dashboard | `DashboardView.vue` | `/api/v1/fleet/security-stream` | 风险等级计数 | 聚合条形图 | 是 + 前端汇总 | 否 | 否 | 否 | 有 | 有 | 否 | 一般 | 安全事件日志 | 处置率固定为 0，未处理数固定等于总数 |
| 车队安全事件流 | FleetOverview | `views/fleet/FleetOverviewView.vue` | `/api/v1/fleet/security-stream` | `event_type/risk_level/result/timestamp` | 列表 | 是 | 否 | 否 | 否 | 有 | 部分 | 否 | 不清楚 | 安全事件日志 | 缺少 reason_code/evidence_id |
| 车辆安全事件时间线 | FleetDetail | `views/fleet/FleetDetailView.vue` | `/api/v1/fleet/security-stream` | `event_type/result/risk_level/timestamp` | 时间线 | 是 | 否 | 否 | 否 | 有 | 部分 | 否 | 不清楚 | 安全事件日志 | 只是按 vehicle_id 过滤，无更多上下文 |
| 证据事件时间线 | Evidence | `views/evidence/EvidenceView.vue` | `/api/v1/evidence/events` | `evidence_id/event_type/entity_type/event_hash/prev_hash/anchor_status/created_at/payload` | 展开式时间线 | 是 | 是 | 关键词近似过滤 | 伪分页（加载更多） | 无独立 severity | 有 module/entity_type | 有 `evidence_id`，无批次 tx/block 直接列展示 | 一般 | Evidence / Anchor 日志 | 类型繁杂但未分类到“事件/锚定/失败/用户操作” |
| 待锚定事件 | Evidence | `EvidenceView.vue` | `/api/v1/evidence/pending` | `evidence_id/event_type/created_at` | 列表 | 是 | 否 | 否 | 否 | 否 | 弱 | 有 evidence_id | 清楚 | Evidence / Anchor 日志 | 只有 pending，没有 pending receipt 单独入口 |
| 证据批次 | Evidence | `EvidenceView.vue` | `/api/v1/evidence/batches` | `batch_id/event_count/merkle_root/tx_hash/block_number/status` | 列表卡片 | 是 | 否 | 否 | 否 | 状态级别 | 证据域 | 有 tx/block | 清楚 | Evidence / Anchor 日志 | 缺少批次历史搜索与失败分组 |
| 治理审计日志 | Governance | `views/governance/GovernanceView.vue` | `/api/v1/governance/audit` | `action/status/target_type/target_id/created_at` | 列表 | 是 | 否 | 否 | 否 | 仅 success/fail | 治理域 | 无 evidence/tx/block 直出 | 部分清楚 | 链上治理审计日志 / 用户操作审计日志 | 分类粒度不够，和 revocation 混排 |
| 撤销记录 | Governance / DigitalKey | `GovernanceView.vue`, `DigitalKeyView.vue` | `/api/v1/governance/revocations` | `action/target_id/reason/created_at` | 列表 | 是 | 否 | 否 | 否 | 无 | 治理/Key 混合 | 无 | 不清楚 | 链上治理审计日志 / 用户操作审计日志 | 页面间复用同一数据但未标域 |
| V2X 候选列表 | V2X | `views/v2x/V2xView.vue` | `/api/v1/v2x/candidates` | `candidate_id/event_type/support_count/threshold/status/sources` | 表格 | 是 | 否 | 否 | 否 | 状态 | V2X 域 | 否 | 一般 | 安全事件日志 / Gateway 判定日志 | 是候选态，不是事件历史 |
| Besu Anchor History | Besu | `components/besu/BesuAnchorHistory.vue` | 由 `/api/v1/evidence/batches` + `/api/v1/evidence/events` 组装 | `batch/status/txHash/blockNumber` | 卡片 | 是 + 前端派生 | 否 | 否 | 否 | 状态 | Chain/Evidence | 有 tx/block | 一般 | Evidence / Anchor 日志 | 不是后端原生日志接口 |
| Reports 运行记录 | Reports | `views/reports/ReportsView.vue` | `/api/v1/reports/runs` | `run/status/checks/pass/fail/...` | 表格 | 是 | 否 | 否 | 否 | 状态 | 测试域 | 可能含 evidence_path | 清楚 | 测试与部署日志 | 不是操作日志，也不是运行日志 |
| Deployment 检查项 | Deployment | `views/deployment/DeploymentView.vue` | `/api/v1/deployment/status` | `name/status/path/modified_at/error` | 表格 | 是 | 否 | 否 | 否 | 状态 | 部署域 | 否 | 清楚 | 测试与部署日志 / 系统运行日志 | 更像检查清单而非日志流 |

## 5. 日志分类现状

| 分类 | 当前承载情况 | 现有页面 / 接口 | 结论 |
|---|---|---|---|
| 1. 安全事件日志 | 已有零散展示 | Dashboard、Fleet、FleetDetail 的 `/fleet/security-stream`；V2X candidates | 有入口，但未按 `OTA_DENY / DIGITAL_KEY_DENY / V2X_REJECTED / SIGNAL_ANOMALY / POLICY_DENIED` 分类 |
| 2. Gateway 判定日志 | 已有零散展示 | Dashboard 从 security stream 推断；Gateway `/api/v1/gateway/risks` 未接入任何页面 | 前端没有独立 Gateway decision 页 |
| 3. Evidence / Anchor 日志 | 已有完整页面 | Evidence 页 + Besu Anchor History | 是当前最完整的一类 |
| 4. 链上治理审计日志 | 已有零散展示 | Governance 页 audit + revocations | 有基础，但未拆 identity/authorization/revocation 子域 |
| 5. 用户操作审计日志 | 已有零散展示 | Governance audit 可能含部分动作；用户管理无独立操作审计页 | 缺少统一审计入口 |
| 6. 系统运行日志 | 已有零散展示 | Dashboard runtime/deployment/check 页 | 只有健康/检查，没有日志流 |
| 7. 接口错误日志 | 没有前端页面 | `api/http.ts` 有 `ApiError` 与 logger，但无 UI 页面 | 完全缺接口错误中心 |
| 8. 测试与部署日志 | 已有零散展示 | Reports + Deployment | 更像报表和检查，不是日志流 |

判断每类当前是否有页面承载：

- 安全事件日志：已有零散展示
- Gateway 判定日志：已有零散展示
- Evidence / Anchor 日志：已有完整页面
- 链上治理审计日志：已有零散展示
- 用户操作审计日志：已有零散展示
- 系统运行日志：已有零散展示
- 接口错误日志：没有前端页面
- 测试与部署日志：已有零散展示

## 6. 页面与接口对应关系

重点接口现状：

| 接口路径 | HTTP 方法 | 所属服务 | 当前被哪个页面调用 | 当前用途 | 返回关键字段 | 是否用于 Dashboard | 是否用于业务页 | 是否用于详情页 | 是否用于日志页 | 是否高频 | 是否应该轮询 | 是否应该进入接口管理 | 生命周期 | 问题 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| `/api/v1/dashboard/summary` | GET | Cloud API | 无 | 不存在 | 无 | 否 | 否 | 否 | 否 | 否 | 否 | 应纳入 | PLANNED | 当前未实现，Dashboard 由前端拼装 |
| `/api/v1/runtime/matrix` | GET | Cloud API | Dashboard | 核心运行态矩阵 | `services[*].kind/status/details` | 是 | 否 | 否 | 否 | 中 | 是，30s | 是 | ACTIVE | 已承担过多总览职责 |
| `/api/v1/fleet/status` | GET | Cloud API | Dashboard、Fleet | 车队摘要 | `total_vehicles/online_gateways/high_risk_vehicles/ota_pending/status` | 是 | 是 | 间接 | 否 | 中 | Dashboard 30s，业务页按需 | 是 | ACTIVE | 被 Dashboard 和业务页同时消费，职责合理 |
| `/api/v1/fleet/overview` | GET | Cloud API | 无 | 不存在 | 无 | 否 | 否 | 否 | 否 | 否 | 否 | 应纳入 | PLANNED | 当前由 `fleet.service.getFleetOverview()` 前端聚合 |
| `/api/v1/fleet/vehicles` | GET | Cloud API | Fleet、FleetDetail(间接) | 车辆列表 | `vin/model/gateway_id/status/risk_level/ota_status` | 否 | 是 | 是 | 否 | 低 | 否 | 是 | ACTIVE | 不应进 Dashboard 轮询 |
| `/api/v1/fleet/gateways` | GET | Cloud API | Fleet、FleetDetail(间接) | 网关列表 | `gateway_id/vehicle_id/online_status/trust_status` | 否 | 是 | 是 | 否 | 低 | 否 | 是 | ACTIVE | 无独立 Gateway 管理页承接深度操作 |
| `/api/v1/ota/releases` | GET | Cloud API | OTA、OtaCampaign(补充) | 固件列表 | `release_id/version/status/package_hash/merkle_root` | 否 | 是 | 是 | 否 | 低 | 否 | 是 | ACTIVE | 无任务层 |
| `/api/v1/ota/campaigns` | GET | Cloud API | OTA | 活动列表 | `campaign_id/status/strategy/release_id` | 否 | 是 | 否 | 否 | 低 | 否 | 是 | ACTIVE | 缺少任务列表 |
| `/api/v1/ota/tasks` | GET | Cloud API | 无 | 不存在 | 无 | 否 | 否 | 否 | 否 | 否 | 否 | 应纳入 | PLANNED | OTA 业务闭环缺失的关键接口 |
| `/api/v1/digital-key/summary` | GET | Cloud API | 无 | 不存在，当前只有 status | 无 | 否 | 否 | 否 | 否 | 否 | 否 | 应纳入 | PLANNED | 现在用 `/digital-key/status` 承担所有摘要 |
| `/api/v1/digital-key/grants` | GET | Cloud API | 无 | 不存在 | 无 | 否 | 否 | 否 | 否 | 否 | 否 | 应纳入 | PLANNED | 当前 grants 混在 `digital-key/status` |
| `/api/v1/digital-key/requests` | GET | Cloud API | 无 | 不存在 | 无 | 否 | 否 | 否 | 否 | 否 | 否 | 应纳入 | PLANNED | 当前无 Requests 页 |
| `/api/v1/v2x/candidates` | GET | Cloud API | Dashboard、V2X | 候选池摘要/列表 | `candidates/support_count/threshold/status/sources` | 是 | 是 | 否 | 部分 | 中 | Dashboard 可低频，V2X 按需 | 是 | ACTIVE | 不等于 V2X 事件日志 |
| `/api/v1/evidence/events` | GET | Cloud API | Evidence、Besu(派生) | 证据事件列表 | `evidence_id/event_type/current_hash/anchor_status` | 否 | 是 | 是 | 是 | 中 | 按需 | 是 | ACTIVE | 是当前证据日志主入口 |
| `/api/v1/evidence/batches` | GET | Cloud API | Dashboard、Evidence、Besu | 批次/回执状态 | `batch_id/status/tx_hash/block_number` | 是 | 是 | 否 | 是 | 中 | Dashboard 30s | 是 | ACTIVE | 适合日志/审计页，不适合更多 Dashboard 卡片膨胀 |
| `/api/v1/evidence/status` | GET | Cloud API | Dashboard、Evidence | 证据摘要 | `pending_count/anchored_count/batch_count` | 是 | 是 | 否 | 否 | 中 | 是 | 是 | ACTIVE | 合理 |
| `/api/v1/evidence/pending` | GET | Cloud API | Dashboard、Evidence | 待处理证据 | `evidence_id/event_type/anchor_status` | 是 | 是 | 否 | 是 | 中 | Dashboard 30s | 是 | ACTIVE | 更适合单独待办/日志页 |
| `/api/v1/chain/status` | GET | Cloud API | Dashboard、Besu | 链摘要 | `connected/block_number/chain_id` | 是 | 是 | 否 | 否 | 中 | 是 | 是 | ACTIVE | Dashboard 必要 |
| `/api/v1/besu/validators` | GET | Cloud API | Dashboard、Besu | Validator 列表/数量 | `validators` | 是 | 是 | 否 | 否 | 中 | Dashboard 30s, Besu 15s | 是 | ACTIVE | Besu 页 15s 轮询偏高 |
| `/api/v1/governance/identities` | GET | Cloud API | Dashboard、Governance | 身份数量/列表 | `entity_id/status` | 是 | 是 | 否 | 否 | 中 | Dashboard 30s | 是 | ACTIVE | Dashboard 只需摘要，不该长期拉全量列表 |
| `/api/v1/governance/authorizations` | GET | Cloud API | Dashboard、Governance、DigitalKey | 授权列表 | `grant_id/entity_id/domain/status/expires_at` | 是 | 是 | 否 | 部分 | 中 | Dashboard 30s | 是 | ACTIVE | Dashboard 拉全量授权用于计数，过重 |
| `/api/v1/governance/revocations` | GET | Cloud API | Dashboard、Governance、DigitalKey | 吊销记录 | `action/target_id/reason` | 是 | 是 | 否 | 是 | 中 | Dashboard 30s | 是 | ACTIVE | 更适合日志页，不应长期全量挂 Dashboard |
| `/gateway/health` | GET | Gateway | Dashboard | Gateway 可达与健康 | `status/source/binding_status` | 是 | 否 | 否 | 否 | 中 | 是 | 是 | ACTIVE | 经 Vite proxy 直连，不经过统一 `request()` |
| `/gateway/profile` | GET | Gateway | Dashboard | Gateway profile source / grants / binding | `profile_source/binding_status/identity_status/active_grants` | 是 | 否 | 否 | 否 | 中 | 是 | 是 | ACTIVE | 若为 `LOCAL_RUNTIME_PROFILE` 则属 DEV fallback |
| `/simulator/health` | GET | Simulator | Dashboard | 演示模拟器状态 | `status` | 是 | 否 | 否 | 否 | 低 | 可低频 | 是 | ACTIVE | 非生产核心，但在 Dashboard 被当依赖显示 |
| `/simulator/cockpit/state` | GET | Simulator | 无 Console Web 页面直接调用 | 单车 telemetry / timeline | `vehicle/gateway/ota/digital_key/v2x/timeline` | 否 | 否 | 应用于单车/Qt | 是 | 高 | 不应进入 Dashboard | 是 | ACTIVE | 当前只被 Gateway C++ 与 Qt 场景使用；前端单车详情尚未接入 |
| `/simulator/signals` | POST | Simulator | 无 Console Web 页面直接调用 | 写入信号 | `signals` | 否 | 否 | 否 | 否 | 高 | 否 | 是 | ACTIVE | 应只放测试台，不应进业务 Console |

特别标注：

- Dashboard 不应该常驻调用的接口：
  - `/api/v1/fleet/vehicles`
  - `/api/v1/fleet/gateways`
  - `/api/v1/governance/authorizations` 全量
  - `/api/v1/governance/identities` 全量
  - `/simulator/cockpit/state`
  - `/simulator/state`
- 只应该在 Qt Cockpit 使用的接口：
  - `/simulator/cockpit/state`
  - `/simulator/state`
  - `/simulator/signals`
  - `/simulator/scenarios/apply`
- 只应该在单车详情使用的接口：
  - `/api/v1/gateways/{id}/runtime`
  - `/simulator/cockpit/state`
  - `/simulator/events`
- 只应该在测试台使用的接口：
  - `/simulator/digital-key/request`
  - `/simulator/ota/install`
  - `/simulator/ota/rollback`
  - `/simulator/v2x/message`
  - `/simulator/events/clear`
  - `/simulator/state/reset`
- 应该进入日志/审计页面的接口：
  - `/api/v1/fleet/security-stream`
  - `/api/v1/evidence/events`
  - `/api/v1/evidence/batches`
  - `/api/v1/evidence/pending`
  - `/api/v1/governance/audit`
  - `/api/v1/governance/revocations`
  - `/api/v1/gateway/risks`（当前未接页面）
- 应该进入接口管理页面的接口：
  - 所有 `deployment/reports/internal` 接口
  - `gateway/context/latest`
  - `gateway/risks`
  - 轮询/测试专用 Simulator 接口

## 7. 当前假数据 / mock / fallback 清单

| 位置 | 现状 | 影响 |
|---|---|---|
| `views/ota/OtaReleaseView.vue` | 上传进度条用 `setInterval + Math.random()` 模拟到 90% | 进度不是后端真实上传进度 |
| `views/dashboard/DashboardView.vue` | 告警处置率、队列闭环率、风险来源分布、Gateway offline 数量等多项为前端派生 | 适合总览，不适合做审计事实 |
| `views/dashboard/DashboardView.vue` + 3D config | Demo phase 文案、命令面板、3D 演示是场景驱动，不是业务返回 | 容易让总览混入演示态 |
| `config/apiRegistry.ts` + `ApiCenterView.vue` | 接口管理页主体数据来自本地静态注册表，不是后端动态发现 | 文档与真实路由可能漂移 |
| `services/fleet.service.ts` | `getFleetOverview()` 任一子调用失败时仍返回零值 `status` | 页面可能误判为全量 0，而不是部分失败 |
| `stores/dashboard.store.ts` | `highRiskEvents.disposition` 固定为“未处理”；`attackAlertSummary.disposalRate` 固定 0 | Dashboard 告警处置字段非真实 |
| `gateway-cpp/src/gateway_api_routes.cpp` | `now_iso()` 返回固定时间 `"2026-06-14T00:00:00Z"` | Gateway 产生的 evidence/context/risk 时间戳不真实，属 P0 级别审计问题 |
| `gateway-cpp/src/cloud_profile_client.cpp` | 无 Cloud URL 时回退 `LOCAL_RUNTIME_PROFILE (DEV fallback)` | Dashboard 看到的 `profile_source` 可能不是 Cloud API 闭环 |
| `api/evidence.ts` | 前端对 `ANCHORED + block_number<=0` 主动降级为 `PENDING_RECEIPT/BATCHED` | 这是纠偏逻辑，不是假数据，但说明后端/链回执存在不一致风险 |

## 8. Dashboard 不应调用的接口

- `/api/v1/fleet/vehicles`
  - 全量列表，数据量大，属于业务页。
- `/api/v1/fleet/gateways`
  - 全量列表，属于资产页。
- `/api/v1/governance/identities`
  - Dashboard 只需要数量，不应轮询全量明细。
- `/api/v1/governance/authorizations`
  - Dashboard 只需要授权数量/活跃数，不应长期拉全量授权。
- `/api/v1/governance/revocations`
  - Dashboard 可以拿最近若干条摘要，不应把全量撤销列表作为常驻数据源。
- `/simulator/cockpit/state`
  - 单车 telemetry，只能在 Qt Cockpit 或单车详情使用。
- `/simulator/state`
  - 完整模拟状态，不适合总览页。
- `/simulator/signals`
  - 写入接口，测试台专用。

## 9. 业务页应承担的职责

- Dashboard 总览
  - 只做聚合态势、健康告警、最近事件入口，不承载明细列表和写操作。
- 车队资产管理
  - 负责车辆/网关列表、绑定异常、单车 drill-down、Gateway runtime、搜索分页。
- OTA 可信升级管理
  - 负责 release -> grant -> campaign -> task -> result -> evidence 链路。
- Digital Key 管理
  - 负责 grant/request/decision/revoke 生命周期，而不是只展示状态汇总。
- V2X 车路协同
  - 负责 candidate/event/reject/confirm/evidence 关系。
- Evidence 证据审计
  - 负责事件、批次、pending receipt、anchor failure、verify/tamper 分流。
- 链上治理
  - 负责 identity/authorization/revocation/audit 拆分，不再混入 Gateway 资产管理。
- 接口管理
  - 负责接口生命周期、来源服务、当前页面归属、测试能力、调用边界。
- 用户权限
  - 负责用户/角色/权限，不应承担 Settings 全部概念。

## 10. P0/P1/P2/P3/P4 问题清单

| 问题编号 | 严重程度 | 页面 | 问题描述 | 证据文件 | 涉及接口 | 影响 | 建议后续修改方向 |
|---|---|---|---|---|---|---|---|
| AUD-001 | P0 | Gateway / Dashboard / Evidence | Gateway `now_iso()` 固定为 `2026-06-14T00:00:00Z`，导致 evidence/context/risk 时间戳失真 | `apps/gateway-cpp/src/gateway_api_routes.cpp` | Gateway evidence/context/risk 相关接口 | 审计时间线不可信 | 改为真实运行时 UTC 时间 |
| AUD-002 | P0 | 用户管理 | 前端存在删除用户流程，但当前后端主路由未见 `DELETE /api/v1/auth/users/{id}` | `views/admin/UserManagementView.vue`, `apps/cloud-api-go/internal/http/router.go` | `auth/users/{id}` | 前端危险操作可能直接失败，形成假闭环 | 对齐前后端能力，明确删除是否支持 |
| AUD-003 | P1 | OTA | 缺少 tasks 层，无法追踪 campaign 下每辆车执行、失败原因、重试与回滚 | `views/ota/OtaReleaseView.vue`, `views/ota/OtaCampaignView.vue` | `ota/campaigns*` | OTA 业务闭环不完整 | 新增 task 级接口与页面 |
| AUD-004 | P1 | Digital Key | 没有 requests 页面，无法展示 request -> gateway decision -> evidence -> revoke 全链路 | `views/digital-key/DigitalKeyView.vue` | `digital-key/status`, `governance/authorizations*` | Key 业务闭环不完整 | 新增 requests / decisions 视图 |
| AUD-005 | P1 | V2X | 只有 candidates，没有 events / reject / confirm / evidence 链路 | `views/v2x/V2xView.vue` | `v2x/candidates` | V2X 闭环缺失 | 新增 V2X events / decisions 页 |
| AUD-006 | P1 | 车辆详情 | 单车详情未接 `simulator/cockpit/state`、`gateway runtime`，只是在列表中本地筛选 | `views/fleet/FleetDetailView.vue` | `fleet/vehicles`, `fleet/gateways` | 详情页信息不足 | 接入真实单车/网关详情接口 |
| AUD-007 | P1 | Dashboard | Dashboard 通过前端拼装 16 组数据，缺少真正的 `dashboard/summary` 聚合接口 | `stores/dashboard.store.ts` | 多接口 | 总览逻辑分散、难以稳定审计 | 评估新增摘要接口或后端聚合层 |
| AUD-008 | P2 | Dashboard | Dashboard 拉全量 `governance/identities`、`authorizations`、`revocations` 仅为计数 | `stores/dashboard.store.ts` | 治理全量接口 | 总览与明细职责混乱 | 改为摘要接口或 Dashboard 专属聚合字段 |
| AUD-009 | P2 | Governance | Gateway 管理、治理实体、授权、审计、撤销全压在一页 | `views/governance/GovernanceView.vue` | 多治理接口 | 信息架构混乱 | 按 identity / authorization / revocation / audit 拆分页 |
| AUD-010 | P2 | API Center | 接口管理页不是实时注册中心，而是静态 `apiRegistry.ts` | `views/api/ApiCenterView.vue`, `config/apiRegistry.ts` | 全部 | 文档与真实路由漂移风险 | 接入真实后端接口注册/扫描产物 |
| AUD-011 | P2 | Fleet | `getFleetOverview()` 部分失败时回退零值摘要 | `services/fleet.service.ts` | `fleet/vehicles`, `fleet/gateways`, `fleet/status` | 可能把错误显示成 0 | 区分 partial failure 与 empty state |
| AUD-012 | P2 | Logs | 安全事件、Gateway decision、用户操作、接口错误没有独立分类承载 | 多页面 | 多日志接口 | 日志检索困难 | 按日志域拆分页面或 tab |
| AUD-013 | P3 | Besu | Besu 页面 15s 轮询，频率高于其他页面且未统一配置 | `views/besu/BesuNetworkConsole.vue` | `besu/*` | 不一致的轮询策略 | 纳入统一 polling config |
| AUD-014 | P3 | OTA | 上传进度条为模拟进度，用户感知可能偏差 | `views/ota/OtaReleaseView.vue` | `ota/releases/upload` | UI 反馈失真 | 使用真实上传进度或明确“估算中” |
| AUD-015 | P3 | Dashboard | 告警处置率、队列闭环率等为前端派生，没有真实处置流 | `stores/dashboard.store.ts` | `fleet/security-stream`, `evidence/*` | 态势卡容易被误读成真实 SLA | 改名为“估算态势”或接入真实处置字段 |
| AUD-016 | P4 | Route 信息架构 | `/settings`、`/blockchain` 只是重定向，命名仍留在导航语义里 | `router/index.ts` | 无 | 名称与实际页不一致 | 清理旧入口命名 |

## 11. 后续改造建议

1. Dashboard 应该保留什么
   - `runtime/matrix`、`fleet/status`、`evidence/status`、`chain/status`、`gateway/profile`、`gateway/health` 的聚合态。
   - 最近安全事件入口、待处理事项入口、模块跳转入口。

2. Dashboard 应该移走什么
   - 全量治理列表计数逻辑。
   - 任何需要写操作、明细追踪、任务级状态的内容。
   - 过多 Demo 叙事与业务事实混杂的表达。

3. OTA 页面应该补哪些工作流
   - `release -> grant -> campaign -> task -> vehicle result -> evidence -> receipt`。
   - 回滚、重试、失败原因、单车执行轨迹。

4. 车队页面应该补哪些工作流
   - 绑定异常排查。
   - Gateway runtime 与 profile source 查看。
   - 单车 cockpit / simulator / gateway 联动详情。

5. Digital Key 页面应该补哪些工作流
   - requests、decision、evidence、revocation 生命周期。
   - request reason code、gateway decision、expiry、replay/denied 分类。

6. V2X 页面应该补哪些工作流
   - candidate -> confirmed/rejected -> evidence -> anchor 的完整链路。
   - sender、nonce、threshold、replay、freshness reason code。

7. Evidence 页面应该补哪些工作流
   - pending receipt 独立队列。
   - batch failure / receipt timeout / hash chain break 分类。
   - anchor history 和异常修复记录。

8. Governance 页面应该补哪些工作流
   - 拆成 identity、authorization、revocation、audit 四个子域。
   - 把 Gateway 管理从治理页中抽离。

9. 日志/审计应该如何分类
   - 安全事件日志
   - Gateway 判定日志
   - Evidence / Anchor 日志
   - 链上治理审计日志
   - 用户操作审计日志
   - 系统运行日志
   - 接口错误日志
   - 测试与部署日志

10. 哪些接口应该新增
   - `/api/v1/dashboard/summary`
   - `/api/v1/ota/tasks`
   - `/api/v1/digital-key/grants`
   - `/api/v1/digital-key/requests`
   - `/api/v1/gateway/decisions` 或复用 `/api/v1/gateway/risks` 的前端页
   - `/api/v1/logs/api-errors`

11. 哪些接口应该废弃或降级为内部
   - `deployment/status`
   - `reports/*`
   - `gateway/context/latest`
   - `gateway/risks` 若只用于调试则标 INTERNAL

12. 哪些页面应该合并
   - `/blockchain` 与 `/governance` 现已重定向，可彻底移除旧命名。
   - Settings 概念并入用户权限或未来系统设置聚合页。

13. 哪些页面应该拆分
   - Governance
   - Digital Key
   - Evidence
   - OTA（至少拆 Release / Campaign / Task）

## 摘要（不超过 120 行）

- Console Web 当前真实存在 14 个业务相关页面，外加登录、404 和两个重定向入口。
- Dashboard 已经不是“乱拉单车 telemetry”的旧状态，真实轮询的是聚合接口；但它仍通过前端拼装 16 组数据，且把不少推导指标当成事实态势展示。
- Fleet 页能看车辆、网关、OTA 分发和安全事件，但没有绑定修复、Gateway runtime、搜索分页，也没有真实单车 cockpit 详情。
- FleetDetail 不是单车真详情，只是从车队列表本地筛选；没有接 `/simulator/cockpit/state` 或 `/gateways/{id}/runtime`。
- OTA 页具备上传、发布、锚定、撤销、授权、创建活动等写能力，是当前“操作最全”的页面之一。
- OTA 最大缺口是没有 tasks 层，无法追踪每辆车执行、失败原因、回滚和重试，业务闭环不完整。
- Digital Key 页能看 grants、expiring、revocations，并支持吊销，但没有 requests / decisions / evidence 全链路。
- V2X 页只有 candidates 和 clear 动作，没有 event history、reject reason、evidence/anchor 关系页。
- Evidence 页是当前最接近完整闭环的页面：有 events、pending、batches、verify-chain、tamper-check、batch-anchor、recover-pending。
- Governance 页承载过重，把实体、授权、信任、撤销、审计和部分 Gateway 管理混在一页。
- Besu 页是只读链状态台，能看 validator、区块、交易、anchor history，但不提供治理处置。
- ApiCenter 页不是后端真实注册中心，而是读取本地 `apiRegistry.ts`，再用 `fetch` 测 GET；静态表与真实实现可能漂移。
- Reports 与 Deployment 都属于开发/验收/运维辅助页，不是 Console 核心业务闭环页。
- 日志/事件当前分散在 Dashboard、Fleet、Evidence、Governance、Besu、Reports、Deployment；只有 Evidence 相对成体系。
- 安全事件日志、Gateway 判定日志、用户操作审计、接口错误日志都没有清晰独立承载。
- `/api/v1/dashboard/summary`、`/api/v1/ota/tasks`、`/api/v1/digital-key/grants`、`/api/v1/digital-key/requests` 当前都未实现。
- Dashboard 目前不应继续扩张全量明细接口，尤其不应引入 `/fleet/vehicles`、`/fleet/gateways`、`/simulator/cockpit/state`。
- `Gateway` 独立管理页不存在，相关信息散落在 Dashboard、Fleet、Governance。
- 用户管理页前端已实现删除流程，但当前后端主路由未看到 `DELETE /api/v1/auth/users/{id}`，闭环存在断点。
- 最严重问题是 Gateway C++ 里的 `now_iso()` 固定返回 `2026-06-14T00:00:00Z`，会让 evidence/context/risk 时间戳失真。
- 另一个关键问题是 OTA、Digital Key、V2X 都缺少任务/请求/决策级页面，导致“能操作，但追不完整结果”。
- 后续改造建议是：Dashboard 只保留聚合态势；把 Fleet、OTA、Digital Key、V2X、Evidence、Governance 各自补齐完整工作流；同时把日志/审计按 8 类重新分流。

## 最终结论

CONSOLE SUBPAGE WORKFLOW AUDIT ONLY / NO_CODE_CHANGED
