# Tasks

## Phase 1: Simulator API 补齐
- [ ] Task 1: 新增 Simulator cockpit API 端点
  - [ ] 1.1 新增 `POST /simulator/scenarios/apply` — 9 个场景预设
  - [ ] 1.2 新增 `GET /simulator/cockpit/state` — 聚合状态（vehicle/gateway/ota/digital_key/v2x/timeline）
  - [ ] 1.3 新增 `POST /simulator/events/clear` — 清空事件日志
  - [ ] 1.4 新增 `POST /simulator/state/reset` — 重置 Simulator 状态
  - [ ] 1.5 验证所有新端点可用

## Phase 2: Console Web API 层
- [ ] Task 2: 创建 runtimeCockpit.ts API 封装
  - [ ] 2.1 封装所有 Simulator API 调用（cockpit/state, signals, scenarios/apply, events/clear, state/reset）  
  - [ ] 2.2 封装 Digital Key / OTA / V2X 调用

## Phase 3: Console Web 可视化驾驶舱页面
- [ ] Task 3: 创建 RuntimeCockpit.vue 主页面 + 路由 + 菜单入口
  - [ ] 3.1 创建页面路由 `/runtime-cockpit`
  - [ ] 3.2 添加侧边栏菜单入口
  - [ ] 3.3 实现顶部状态条（Cloud/Gateway/Simulator/Profile Source/Runtime Mode）
  - [ ] 3.4 实现每 2 秒轮询 `/simulator/cockpit/state`

## Phase 4: 子面板组件
- [ ] Task 4: VehicleControlPanel.vue — 可点击车辆控制台
  - [ ] 4.1 Speed 控制（Speed 0/20/40/80 + 自定义输入）
  - [ ] 4.2 Gear 控制（P/R/N/D）
  - [ ] 4.3 Battery SOC 控制（20/50/80 + 自定义输入）
  - [ ] 4.4 Brake 控制（0/50/100）
  - [ ] 4.5 Steering 控制（-30/0/30）
  - [ ] 4.6 Door 开闭控制（FrontLeft/FrontRight Open/Close）— 注意：是 IsOpen 不是 IsLocked
  - [ ] 4.7 Scenario 预设按钮（9 个）
  - [ ] 4.8 所有按钮调用 POST /simulator/signals 或 /simulator/scenarios/apply

- [ ] Task 5: VehicleOverviewPanel.vue — 车辆总览
  - [ ] 5.1 显示核心信号值（speed/gear/battery/brake/steering/door_locked/door_open）
  - [ ] 5.2 信号变化时实时刷新

- [ ] Task 6: OtaProcessPanel.vue — OTA 可视化过程
  - [ ] 6.1 Load Valid OTA Request 按钮（填充默认 OTA 参数）
  - [ ] 6.2 Start OTA Install 按钮（POST /simulator/ota/install）
  - [ ] 6.3 Rollback 按钮
  - [ ] 6.4 Test 按钮（Missing Package Hash / Moving Vehicle / Low Battery）
  - [ ] 6.5 显示当前版本/目标版本/partition/install_status/progress
  - [ ] 6.6 显示 Gateway decision / reason_code / preconditions

- [ ] Task 7: DigitalKeyProcessPanel.vue — Digital Key 可视化过程
  - [ ] 7.1 UNLOCK/LOCK/START 按钮（ACTIVE/REVOKED/EXPIRED/MISSING）
  - [ ] 7.2 显示 action/key_id/grant_status/gateway_decision/reason_code
  - [ ] 7.3 显示 door_locked_before/door_locked_after

- [ ] Task 8: V2XProcessPanel.vue — V2X 可视化过程
  - [ ] 8.1 Inject 按钮（Normal/HighSupport/Replay/Expired/Unknown）
  - [ ] 8.2 显示 sender_id/nonce/decision/reason_code/freshness/replay

- [ ] Task 9: GatewayDecisionPanel.vue — Gateway 判定面板
  - [ ] 9.1 显示 health/profile_source/binding_status/identity_status
  - [ ] 9.2 显示 active_grants_count/last_decision/last_reason_code
  - [ ] 9.3 每次操作后刷新

- [ ] Task 10: RuntimeTimelinePanel.vue — 事件时间线
  - [ ] 10.1 显示最近事件列表（timestamp/module/event_type/action/decision/reason_code）
  - [ ] 10.2 Refresh Events / Clear Events 按钮

## Phase 5: 验收
- [ ] Task 11: 验收测试
  - [ ] 11.1 `npm --prefix apps/console-web run typecheck` 通过
  - [ ] 11.2 `npm --prefix apps/console-web run build` 通过
  - [ ] 11.3 浏览器打开 Runtime Cockpit 页面可点击
  - [ ] 11.4 Grep 验证无界面直接写安全结果
  - [ ] 11.5 最终报告

# Task Dependencies
- Task 2 依赖 Task 1（API 就绪）
- Task 3 依赖 Task 2（API 层就绪）
- Tasks 4-10 依赖 Task 3（主页面 + 路由就绪），彼此可并行
- Task 11 依赖全部
