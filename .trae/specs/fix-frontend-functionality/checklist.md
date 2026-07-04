# Checklist: Fix Frontend Functionality & Connect Real Data

## 3D 渲染
- [x] Three.js 引擎在 WebGL 模式下成功初始化（不依赖 WebGPU）
- [x] 3D 场景显示地面 + 网格 + 程序化车辆模型（长方体车身 + 车轮 + 车灯）
- [x] EffectComposer 失败时引擎不崩溃，降级为基础渲染
- [x] 引擎初始化失败时前端显示具体错误原因

## Dashboard 数据加载
- [x] DashboardView 挂载时自动调用 fleetStore.initialize()
- [x] DashboardView 挂载时自动调用 otaStore.loadReleases() + loadCampaigns()
- [x] fleetStatus 数据已填充（total_vehicles > 0）
- [x] vehicles 列表已加载
- [x] gateways 列表已加载

## VehicleInfoCard
- [x] 不再显示电池/SOC/里程/车速/温度/信号 6 个 '--' 字段
- [x] VIN 行显示真实 VIN
- [x] 车型/运营商/当前版本 显示真实数据
- [x] 关联网关 ID 显示
- [x] 风险等级显示（LOW/MEDIUM/HIGH）
- [x] OTA 状态显示（PENDING/RECEIVED/INSTALLED/UP_TO_DATE）
- [x] 最后在线时间显示（从网关 last_seen_at）
- [x] 网关在线状态指示器（绿=ONLINE/灰=OFFLINE）
- [x] 所有字段均来自后端 API，无硬编码 '--'

## 告警中心
- [x] 告警列表显示从 security-stream 加载的事件
- [x] 类型统计（升级失败/网络异常/安装异常/校验失败/设备离线）正确
- [x] 告警级别颜色正确（critical=红/warning=黄/info=蓝）
- [x] 不再显示"当前无活跃告警"（有数据时）

## 图表
- [x] OnlineTrendChart：显示在线率趋势折线
- [x] DeviceStatusChart：显示设备状态分布（正常/升级/异常/离线）
- [x] UpgradeSuccessChart：显示 OTA 成功率仪表盘
- [x] OtaCoverageChart：显示 OTA 覆盖率
- [x] UpgradeTrendChart：显示升级趋势
- [x] FaultStatChart：显示故障类型统计（依赖告警数据）

## 后端 FleetStatus
- [x] `GET /fleet/status` 返回 total_vehicles, online_vehicles, offline_vehicles
- [x] 返回 total_gateways, online_gateways
- [x] 返回 high_risk_vehicles, ota_pending, ota_received
- [x] 返回 ota_success_rate, status

## 后端 SecurityStream
- [x] 字段 event_type 匹配前端类型（原 type 已修复）
- [x] 字段 risk_level 匹配前端类型（原 severity 已修复）
- [x] 字段 result 匹配前端类型（新增）

## 页面交互
- [x] Evidence 页面有"提交证据事件"按钮且可调用 API
- [x] Evidence 页面有"批量锚定"按钮且可调用 API
- [x] Evidence 页面有"篡改检测"按钮且可调用 API
- [x] Governance 页面有"注册实体"按钮且可调用 API
- [x] Governance 页面有"授权发布者"按钮且可调用 API
- [x] Blockchain 页面有"刷新"按钮

## 构建验证
- [x] 前端 vue-tsc --noEmit 编译通过（仅 pre-existing tsconfig deprecation）
- [x] Go 后端 `go build ./...` 编译通过
- [x] Docker cloud-api 启动后健康检查通过
- [x] 登录流程：admin / AegisDrive@123456 成功返回 JWT token
- [x] Dashboard FleetStatus API 返回 10 个完整字段数据
- [x] SecurityStream API 返回 6 条事件（event_type/risk_level/result 字段正确）
- [x] Evidence/Blockchain/Governance 各子页面 API 接口可调用
