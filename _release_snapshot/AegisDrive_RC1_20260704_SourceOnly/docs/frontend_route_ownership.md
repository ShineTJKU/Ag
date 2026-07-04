# AegisDrive Console Web 路由归属

> 版本: v2.0 | 日期: 2026-06-27

---

## 一、路由总表

| 路由 | 页面名称 | Vue 文件 | 归属 | 说明 |
|---|---|---|---|---|
| `/login` | 登录 | `auth/LoginView.vue` | 独立 | 无需鉴权 |
| `/dashboard` | 系统控制台 | `dashboard/DashboardView.vue` | Dashboard 首页 | 云端安全态势 |
| `/fleet` | 车辆管理 | `fleet/FleetOverviewView.vue` | 车辆资产 | 车队列表/状态 |
| `/fleet/:vin` | 单车详情 | `fleet/FleetDetailView.vue` | 车辆资产 | 单车 telemetry 可展示 |
| `/governance` | 链上治理 | `governance/GovernanceView.vue` | 网关/治理 | 身份/授权/撤销管理 |
| `/ota/releases` | 可信升级 | `ota/OtaReleaseView.vue` | 安全业务 | 固件发布管理 |
| `/ota/:campaignId` | OTA 活动 | `ota/OtaCampaignView.vue` | 安全业务 | 活动详情 |
| `/digital-key` | 数字钥匙 | `digital-key/DigitalKeyView.vue` | 安全业务 | DK 授权/吊销 |
| `/v2x` | 车路协同 | `v2x/V2xView.vue` | 安全业务 | 候选池管理 |
| `/evidence` | 证据审计 | `evidence/EvidenceView.vue` | 链上治理 | 事件/批次/锚定 |
| `/besu` | Besu 节点 | `besu/BesuNetworkConsole.vue` | 链上治理 | 四节点管理 |
| `/api-center` | 接口管理 | `api/ApiCenterView.vue` | 系统 | API 注册表 |
| `/reports` | 测试报告 | `reports/ReportsView.vue` | 系统 | 测试运行/报告 |
| `/deployment` | 部署状态 | `deployment/DeploymentView.vue` | 系统 | 部署检查 |
| `/admin/users` | 用户管理 | `admin/UserManagementView.vue` | 系统设置 | 用户 CRUD |
| `/:pathMatch(.*)*` | 404 | `error/NotFoundView.vue` | 系统 | 未匹配 |

---

## 二、重定向路由

| 原路由 | 目标 | 原因 |
|---|---|---|
| `/` | `/dashboard` | 默认首页 |
| `/blockchain` | `/governance` | 功能重叠，合并 |
| `/settings` | `/admin/users` | 系统设置入口 |

---

## 三、归属分类

### Dashboard 首页
- `/dashboard` — 系统控制台

### 车辆资产
- `/fleet` — 车辆管理
- `/fleet/:vin` — 单车详情（允许展示 telemetry）

### 安全业务
- `/ota/releases` — 可信升级
- `/ota/:campaignId` — OTA 活动
- `/digital-key` — 数字钥匙
- `/v2x` — 车路协同

### 链上治理
- `/governance` — 网关管理 + 链上治理
- `/evidence` — 证据审计
- `/besu` — Besu 节点

### 系统
- `/api-center` — 接口管理
- `/reports` — 测试报告
- `/deployment` — 部署状态

### 系统设置
- `/admin/users` — 用户管理

---

## 四、与 Qt Cockpit 的分工

| 功能 | Console Web | Qt Cockpit |
|---|---|---|
| 车队管理 | ✅ Dashboard 聚合 | — |
| Gateway 状态 | ✅ Dashboard 聚合 | — |
| 安全判定 | ✅ Dashboard 聚合 | — |
| Evidence 状态 | ✅ Dashboard 聚合 | — |
| 链状态 | ✅ Dashboard 聚合 | — |
| 实时车速 | ❌ Dashboard 禁止 | ✅ Cockpit |
| 实时电量 | ❌ Dashboard 禁止 | ✅ Cockpit |
| 实时档位 | ❌ Dashboard 禁止 | ✅ Cockpit |
| 刹车/方向盘 | ❌ Dashboard 禁止 | ✅ Cockpit |
| 车门状态 | ❌ Dashboard 禁止 | ✅ Cockpit |
| 测试操作 | — | ✅ Test Console |
