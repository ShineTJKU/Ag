# Fix Frontend Functionality & Connect Real Data Spec

## Why
上一步 `replace-frontend-3d` spec 完成了前端替换与 API 路由补齐（后端 47 条路由全部返回 200），但前端存在三个核心问题：
1. **3D 渲染失败**：Three.js 数字孪生引擎初始化失败，页面显示"初始化失败"而非车辆模型
2. **Dashboard 数据断开**：所有面板组件都不调用 API 加载数据，图表全部显示"暂无数据"，车辆卡片 6 个字段硬编码 `'--'`
3. **前端字段与后端数据不匹配**：前端显示电池/SOC/里程等遥测字段，但后端数据库没有这些列

## What Changes
- 修复 3D 渲染引擎初始化（WebGPU 降级 WebGL 容错 + EffectComposer 兼容）
- 在 DashboardView 挂载时 `onMounted` 初始化所有 store 数据加载
- VehicleInfoCard：删除不存在的遥测字段（电池/SOC/里程/车速/温度/信号），替换为真实可用数据（风险等级、关联网关、OTA 状态、网关在线状态）
- 告警中心 AlarmCenter：后端 `fleet/security-stream` 返回数据 → 写入 alarmStore
- 在线率趋势图 OnlineTrendChart：已从 fleetStatus 取数 OK，但需要数据加载触发
- 故障统计图 FaultStatChart：已从 alarmStore 取数 OK，但无数据填充
- 设备状态图 DeviceStatusChart：已从 fleetStatus 取数 OK
- UpgradeSuccessChart/UpgradeTrendChart/OtaCoverageChart：已从对应 store 取数，需要数据加载触发
- 为 Blockchain/Evidence/Governance 页面添加操作按钮（锚定/注册/授权）
- 确保前端类型与后端实际响应字段对齐

## Impact
- Affected specs: replace-frontend-3d（继承）
- Affected code:
  - `apps/console-web/src/views/dashboard/DashboardView.vue` — 添加数据加载
  - `apps/console-web/src/views/dashboard/ThreeScene.vue` — 3D 引擎错误处理
  - `apps/console-web/src/components/panel/VehicleInfoCard.vue` — 字段替换
  - `apps/console-web/src/three/modules/EffectManager.ts` — 容错降级
  - `apps/console-web/src/stores/fleet.store.ts` — 数据加载优化
  - `apps/cloud-api-go/internal/http/handlers/fleet.go` — FleetStatus 数据字段补齐
  - 各种 page views — 添加操作按钮

## MODIFIED Requirements

### Requirement: 3D 数字孪生渲染正常
系统 SHALL 在 WebGL 环境下成功初始化 Three.js 引擎并渲染车辆模型。

#### Scenario: WebGL 降级渲染
- **WHEN** 浏览器不支持 WebGPU 或 EffectComposer 后处理初始化失败
- **THEN** 引擎降级为 WebGL + 基础渲染（跳过 EffectComposer），车辆模型正常显示

#### Scenario: 引擎错误可见
- **WHEN** 引擎初始化失败
- **THEN** 前端显示具体错误信息而非仅显示"初始化失败"

### Requirement: Dashboard 数据自动加载
Dashboard 页面挂载时 SHALL 自动调用后端 API 加载所有面板数据。

#### Scenario: 首屏数据加载
- **WHEN** 用户登录后进入 Dashboard
- **THEN** 车队状态、车辆列表、网关列表、OTA 发布、告警数据并行加载
- **AND** 所有图表和面板显示真实数据

### Requirement: 车辆信息卡显示真实字段
VehicleInfoCard SHALL 仅显示后端实际提供的数据字段。

#### Scenario: 显示真实可用字段
- **WHEN** Dashboard 加载车辆数据后
- **THEN** 显示 VIN、车型、运营商、当前版本、关联网关、OTA 状态、风险等级、网关在线状态
- **AND** 不再显示电池/SOC/里程/车速/温度/信号/最后在线/网络类型/区域（后端无此数据）

### Requirement: 告警中心接入真实数据
告警中心 SHALL 从 `GET /fleet/security-stream` 获取安全事件并展示。

#### Scenario: 安全事件加载
- **WHEN** Dashboard 加载完成
- **THEN** alarmStore 自动从 security-stream 拉取数据
- **AND** 告警中心显示事件列表、按类型分组统计

### Requirement: 页面交互操作
Blockchain/Evidence/Governance 页面 SHALL 包含操作按钮（锚定、注册、授权）。

#### Scenario: Evidence 页面操作
- **WHEN** 用户进入 Evidence 页面
- **THEN** 页面显示"提交证据事件"、"批量锚定"、"篡改检测"操作按钮
- **AND** 点击触发对应 API 调用

### Requirement: 后端 FleetStatus 字段齐全
`GET /fleet/status` SHALL 返回前端 FleetStatus 类型中的所有字段。

#### Scenario: 状态查询
- **WHEN** 前端调用 `GET /fleet/status`
- **THEN** 返回 total_vehicles, online_vehicles, offline_vehicles, total_gateways, online_gateways, high_risk_vehicles, ota_pending, ota_received, ota_success_rate, status（OPERATIONAL/DEGRADED/CRITICAL）
