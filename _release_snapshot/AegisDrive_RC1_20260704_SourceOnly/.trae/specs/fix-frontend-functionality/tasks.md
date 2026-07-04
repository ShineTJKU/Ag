# Tasks: Fix Frontend Functionality & Connect Real Data

- [x] **Task 1: 修复 3D 引擎渲染失败**
  - [x] 1.1 在 `EffectManager.ts` 构造函数中捕获 EffectComposer 或 pass 初始化异常，失败时 `this.enabled = false` 而不崩溃引擎
  - [x] 1.2 在 `DigitalTwinEngine.init()` 中 EffectManager 构造失败时不抛异常，仅禁用后处理继续渲染
  - [x] 1.3 ThreeScene.vue 的 error 信息显示具体错误原因（而非仅"初始化失败"）
  - [x] 1.4 验证：启动前端 `npm run dev`，3D 场景显示地面 + 网格 + 程序化车辆模型

- [x] **Task 2: Dashboard 数据加载触发**
  - [x] 2.1 在 `DashboardView.vue` 添加 `onMounted` 调用 `fleetStore.initialize()` + `otaStore.loadReleases()` + `otaStore.loadCampaigns()`
  - [x] 2.2 将 alarmStore 中的安全事件接入后端：在 DashboardView 调用 `fleetStore.loadSecurityStream()` 后，将结果通过 `alarmStore.addAlarm()` 写入
  - [x] 2.3 确保 fleetStore.initialize 先于各面板组件渲染完成
  - [x] 2.4 验证：Dashboard 显示后端返回的真实车辆数、在线率等数据

- [x] **Task 3: VehicleInfoCard 字段替换**
  - [x] 3.1 删除模板中电池/SOC/里程/车速/温度/信号 6 个遥测字段 metric 行
  - [x] 3.2 替换 `lastOnlineText`：从关联网关（fleetStore.gateways 匹配 gateway_id）取 `last_seen_at` 格式化
  - [x] 3.3 替换 `networkTypeText`：显示网关 ip_address
  - [x] 3.4 替换 `regionText`：显示车辆 risk_level（LOW/MEDIUM/HIGH）
  - [x] 3.5 在 grid 中增加 关联网关、风险等级 字段行
  - [x] 3.6 在 metrics 区显示 网关上/下线状态（ONLINE→在线/绿色、OFFLINE→离线/灰色）
  - [x] 3.7 验证：车辆卡片所有字段均来自真实数据，无 '--'

- [x] **Task 4: 告警中心数据填充**
  - [x] 4.1 在 DashboardView 中 `fleetStore.loadSecurityStream()` 加载后，遍历 securityStream 将每条事件映射为 AlarmItem 写入 alarmStore
  - [x] 4.2 事件映射规则：`event_type` → AlarmType，`risk_level` → AlarmLevel，`result==='FAIL' → level:critical`
  - [x] 4.3 验证：告警中心面板不再显示"当前无活跃告警"，显示从后端加载的事件列表

- [x] **Task 5: 图表数据联动修复**
  - [x] 5.1 确认 OnlineTrendChart 从 fleetStore.fleetStatus 计算在线率（已有逻辑，只需确认 Task 2 加载后数据可达）
  - [x] 5.2 确认 DeviceStatusChart 从 fleetStore.fleetStatus 取数（已有逻辑）
  - [x] 5.3 确认 UpgradeSuccessChart 从 fleetStore.fleetStatus.ota_success_rate 取数（已有逻辑）
  - [x] 5.4 确认 OtaCoverageChart 从 fleetStore.fleetStatus 取数（已有逻辑）
  - [x] 5.5 确认 UpgradeTrendChart 从 otaStore.campaigns 取数（已有逻辑）
  - [x] 5.6 确认 FaultStatChart 从 alarmStore 取数（已有逻辑）
  - [x] 5.7 验证：所有 6 个图表显示数据（不再"暂无数据"）

- [x] **Task 6: FleetStatus 后端字段补齐**
  - [x] 6.1 后端 `fleet.go` 中 FleetStatus handler：确保返回 `online_vehicles`（status='ACTIVE' 的 COUNT）
  - [x] 6.2 确保返回 `offline_vehicles`（status='INACTIVE' 的 COUNT）
  - [x] 6.3 确保返回 `online_gateways`（online_status='ONLINE' 的 COUNT）
  - [x] 6.4 确保返回 `status` 字段（回退到 'OPERATIONAL' 默认值）
  - [x] 6.5 验证：curl `GET /fleet/status` 返回 10 个完整字段

- [x] **Task 7: 页面交互操作按钮**
  - [x] 7.1 EvidenceView：添加"提交证据事件"按钮 + 简单表单（entity_type, event_type, data）
  - [x] 7.2 EvidenceView：添加"批量锚定"按钮触发 `POST /evidence/batch-anchor`
  - [x] 7.3 EvidenceView：添加"篡改检测"按钮触发 `POST /evidence/tamper-check`
  - [x] 7.4 GovernanceView：添加"注册实体"按钮触发 `POST /governance/entities/register`
  - [x] 7.5 GovernanceView：添加"授权发布者"按钮触发 `POST /governance/publishers/authorize`
  - [x] 7.6 BlockchainView：添加"刷新"按钮触发链数据重新加载
  - [x] 7.7 各操作按钮调用 API 后刷新对应 store 数据
  - [x] 7.8 验证：每个页面至少一个操作按钮能成功调用后端 API

- [x] **Task 8: 前端类型与后端响应对齐**
  - [x] 8.1 检查 `fleetStatus` 类型是否与后端 `GET /fleet/status` 实际返回一致
  - [x] 8.2 检查 `Vehicle` / `Gateway` 接口字段与后端 `GET /vehicles` / `GET /gateways` 一致
  - [x] 8.3 检查 `LoginResponse` 与后端 `POST /auth/login` 一致
  - [x] 8.4 SecurityStream 后端字段 (type/severity) 修复为前端期望 (event_type/risk_level/result)
  - [x] 8.5 验证：TypeScript 编译无类型错误（仅 pre-existing tsconfig deprecation warning）

- [x] **Task 9: 构建验证与全流程测试**
  - [x] 9.1 前端 `npm run build` 编译通过（vue-tsc 仅 pre-existing warning）
  - [x] 9.2 Go 后端 `go build ./...` 编译通过
  - [x] 9.3 Docker cloud-api 重新构建并启动（MySQL+MinIO 连接正常，health check 通过）
  - [x] 9.4 登录流程验证：`admin / AegisDrive@123456` → 返回 JWT token
  - [x] 9.5 FleetStatus API 返回全部 10 个字段（total/online/offline vehicles/gateways, high_risk, ota_pending/received, ota_success_rate, status）
  - [x] 9.6 SecurityStream API 返回 6 条事件，字段名匹配前端类型（event_type, risk_level, result, vehicle_id, gateway_id, timestamp）
  - [x] 9.7 Evidence/Governance API 已添加（submitEvent, batchAnchor, tamperCheck, registerEntity, authorizePublisher）

# Task Dependencies
- Task 1（3D 渲染修复）无依赖，可首先执行
- Task 2（Dashboard 数据加载）无依赖，可与 Task 1 并行
- Task 3（VehicleInfoCard）依赖 Task 2（需要数据加载完成）
- Task 4（告警中心）依赖 Task 2
- Task 5（图表联动）依赖 Task 2 + Task 4
- Task 6（后端 FleetStatus）无依赖，可并行
- Task 7（页面操作按钮）无依赖，可并行
- Task 8（类型对齐）依赖 Task 6（需要先确认后端响应格式）
- Task 9（构建验证）依赖 Task 1-8 全部完成
