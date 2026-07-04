# AegisDrive 项目记忆

## 项目概述
- 车联网安全演示平台，前端 Vue 3 + Three.js + TypeScript + Vite
- 3D 可视化数字孪生引擎，展示 OTA 安全升级、V2X 攻防、数字钥匙攻防三大场景

## 核心架构
- `DigitalTwinEngine.ts` — 引擎主入口，管理 11 个 Manager
- `DemoModeManager.ts` — 三模式演示管理器（OTA / V2X 攻防 / 数字钥匙攻防），自动轮播
- `TrustFlowAnimationManager.ts` — OTA 19 阶段状态机（含 jumpToPhaseIndex）
- `CityRoadDemoSceneManager.ts` — 3D 场景管理器（节点、流光、特效）
- `DemoNodeFactory.ts` — 全息节点工厂

## 节点语义（用户明确定义）
- TBOX = 物理信号生产者（Producer）→ 车内
- Gateway = 可信执行边界（Trusted Boundary）→ 车内上方 Y=6.0 悬停
- Broker = 异步中枢（Asynchronous Hub）→ 车内，扁平六边形+旋转数据环（非蘑菇）
- Signal Fabric = 逻辑神经网（Logical Neural Network）→ 车内

## 节点 ID 映射
- `vehicle_tbox` (kind: 'tbox') — 原 vehicle_ecu
- `vehicle_gateway` (kind: 'gateway') — 悬停 Y=6.0
- `signal_broker` (kind: 'signal') — 车内 Y=2.2，扁平六边形+旋转环设计
- `signal_fabric` (kind: 'fabric') — 车内 Y=2.2
- `digital_key_applicant` (kind: 'digital_key') — 人物模型
- `firmware_release_registry` (kind: 'evidence') — [11,7,-6]，区块链前置注册节点
- `ota_access_grant_registry` (kind: 'evidence') — [13,8,-10]，区块链前置授权节点
- `v2x_trust_pool` (kind: 'trust_pool') — V2X peer 投票汇聚点

## 三模式演示
- OTA：19 阶段，TRUST_FLOW_PHASES（轮播时 singleCycle，只播一轮），4 域 (idle/cloud/vehicle/blockchain)
  - 顺序: IDLE→RELEASE_PACKAGE_PREP→FIRMWARE_RELEASE_ONCHAIN→OTA_ACCESS_GRANT_ONCHAIN→RELEASE_PUBLISH_CONFIRMED→MANIFEST_CHUNKS_DOWNLOAD→GATEWAY_CHAIN_RELEASE_QUERY→GATEWAY_RELEASE_HASH_VERIFY→GATEWAY_GRANT_QUERY→GATEWAY_GRANT_VERIFY→KEY_GRANT_DECRYPT_VERIFY→AB_SLOT_STAGE→BOOT_ACTIVATE_VERIFY→INSTALL_REPORT_ATTESTATION→EVIDENCE_HASH_CHAIN→MERKLE_ROOT_BUILD→BESU_ANCHOR→AUDIT_TRACE→COMPLETE
  - 区块链前置参与: FIRMWARE_RELEASE_ONCHAIN (FirmwareReleaseRegistry.releaseFirmware()) + OTA_ACCESS_GRANT_ONCHAIN (OtaAccessGrantRegistry.grantAccess())
  - Gateway 查链校验 4 阶段: GATEWAY_CHAIN_RELEASE_QUERY → GATEWAY_RELEASE_HASH_VERIFY → GATEWAY_GRANT_QUERY → GATEWAY_GRANT_VERIFY
  - KEY_GRANT_DECRYPT_VERIFY 在查链校验通过后才执行（阶段 10，非之前的位置 7）
  - 查链通路视觉: Query=Gateway→Registry(紫色), Verify=Registry→Gateway(绿色), 同一条双向通路粒子方向区分
  - V2X_DELIVERY 已从 OTA 主线移除（V2X 传输在 V2X 攻防模式独立演示）
- V2X 攻防：9 阶段，V2X_ATTACK_DEFENSE_PHASES + V2X_AD_FLOW_ROUTES 流光
  - 车辆配置: 1 主车 + 2 peer (peer_vehicle_1 左前, peer_vehicle_2 右前) + 1 RSU (rsu_node_1)
  - V2X Trust Pool (v2x_trust_pool) 作为 peer 投票汇聚点，peer 不直连 Gateway
  - Quorum 阈值 = 2（只有 2 辆 peer）
  - Sybil 文案: "可疑多源投票/伪造多源未达可信法定人数"（不夸大）
- 数字钥匙攻防：13 阶段，DK_ATTACK_DEFENSE_PHASES + DK_AD_FLOW_ROUTES 流光
  - 顺序匹配 access_policy.py: NONCE_CHECK → SIGNATURE_VERIFY → GRANT_CHECK（nonce_seen → verify_signature → grant）
- **轮播**: OTA→V2X→DK→OTA，每个模式播完自动切换（暂停 2 秒）

## 攻击防御视觉
- 攻击车辆：Tesla 克隆变红色半透明 (setPeerVehicleHostile)，FORGE 只有 pv1 变红，SYBIL 两辆都变红
- 主车辆护盾：createVehicleShieldEffect — 球形护盾+外侧红色环+攻击粒子+防御成功绿色闪烁
- 攻击警告：createAttackWarningEffect — 红色脉冲环+光柱+粒子散射
- V2X 投票状态：createV2xVoteIndicator — 顶部标记球+投票环+状态文字 (voting_green/voting_red/hostile_red/legitimate/idle)
- 模式切换时自动清除所有特效+护盾+恢复车辆状态+重置投票指示器

## 关键 bug 修复
- `state.phase` 不存在于 DemoPhaseState → 已添加 phase: string 字段
- `state.message` (显示文字) vs `state.phase` (阶段标识符) → 流光/节点/特效全改用 state.phase
- isPhaseComplete 跨模式误激活 → 仅在同一模式内判断
- 浮动 mesh `+=` 累积 → 改为 `baseY + sin()` 周期浮动
- trustFlowAnimationManager 从未赋值 → 补 `this.trustFlowAnimationManager = tfManager`，相机域聚焦恢复
- HUD 本地 ref 与 store 割裂 → 全部改用 sceneStore computed + setter
- 域跳转空实现 → DemoModeManager.jumpToDomain() + nonce 桥接机制
- sceneStore 新增 nonce 桥接: flowStepNonce / domainJumpNonce + triggerStepForward/triggerDomainJump

## 攻防逻辑来源
- V2X: `packages/v2x/aegisdrive_v2x/trust_policy.py` + `candidate_pool.py`
- 数字钥匙: `packages/digital-key/aegisdrive_digital_key/access_policy.py` + `nonce_store.py` + `signature_verifier.py`

## 登录页粒子星系
- 文件：`apps/console-web/src/three/galaxy/ParticleGalaxy.ts`
- 6000 星系粒子 + 2500 背景星，GLSL 3D Simplex Noise 驱动
- 蓝紫核心→金色外缘渐变、鼠标拖拽旋转、自动旋转、滚轮缩放
- 自包含独立 Three.js 场景（非 DigitalTwinEngine 依赖）
- 登录页集成在 `LoginView.vue`，canvas 位于 z-index:0

## 控制台定位（用户明确）
- 前后端+区块链是完整项目，要上服务器部署
- 控制台是正规企业级后台，不是测试玩具
- 测试工具另外做，控制台只保留运维/监控/管理功能
- 演示时本地开 gateway 模拟车辆，用测试脚本发数据验证功能

## RC 验收状态（2026-06-23 最新）
- **最终 run**：rc-runtime-20260623-besu-fix，PASS 27 / FAIL 0 / PARTIAL 0 / SKIPPED 0
- Besu QBFT 已出块（1383+），free-gas 保持（0x0）
- Evidence anchor 已完全合规：receipt.blockNumber 存在才 ANCHORED
- Cloud API 密码：admin / AegisDrive@123456
- MySQL 密码：aegisdrive_local_dev_password（用户 aegisdrive_app）
- TestBench venv：~/.workbuddy/binaries/python/envs/testbench

## 前端接口修复（2026-06-23 Session 2）
- **Migration v26** (`migrations.go` up26)：vehicles 补 6 列, gateways 补 10 列，修复 3 个 500 错误
- **前端 API 层字段映射**：chain.ts/evidence.ts/fleet.ts/besu.ts 添加 Raw→前端类型映射函数
  - ChainStatus: status→connected, block_number→latest_block, chain_mode→mode/consensus
  - Block: tx_count→transactions[], 补 parent_hash/miner 默认值
  - EvidenceStatus: anchored→anchored_count, pending_anchor→pending_count
  - EvidenceEvent: entity_type→module, current_hash→event_hash, data(JSON string)→payload(object)
  - EvidenceBatch: status "confirmed"→"ANCHORED" 状态映射
  - Peer/Validator/ChainMetrics: 字段名映射 + 默认值
- 全部 30 个 API 端点 200 ✅，前端 Vite dev server 正常 (5173)

## 用户偏好
- 车辆配置: 共 3 辆（1 主车 + 2 peer），不要 3 peer + 2 RSU
- 对等车辆用 Tesla 模型克隆，不用程序化节点（createPeerVehicleNode 已删除）
- 数字钥匙申请方用全息人物模型（躯干+头+四肢+线框叠加+BLE弧形波+六边形钥匙标识）
- 车内节点放入车体内，保持车内工作流可见
- 放不下的节点可以加大车辆模型
- 美观是重要考量因素
- 车内节点不要蘑菇形（sphere-on-stick 丑），用更现代的设计
- V2X 投票/合法/不合法状态需要可视化标记在每辆对等车辆上方
- 模式切换要安全清理所有特效和状态

## Qt Cockpit HMI 数字驾驶舱 (2026-06-27)
- **定位**: 车机/HMI 数字驾驶舱，非测试面板
- **技术栈**: Qt 6.11.1 + QML (QtQuick 2.15) + CMake/Ninja + MinGW 13.1
- **样式**: Basic style (QQuickStyle::setStyle("Basic")), 深色主题
- **布局**: 三栏 — 左 VehicleControl(300px) | 中 OTA/DK/V2X Tab | 右 GatewayDecision(320px)
- **Dashboard**: Canvas速度仪表盘(半圆弧+渐变) + 电池环形进度 + 档位大字 + 刹车/转向条 + 车门俯视图 + 系统状态芯片
- **QML 特性**: component inline components, SequentialAnimation脉冲, Canvas PathArc, Repeater, Flow layout, glow边框(嵌套Rectangle+opacity)
- **主题颜色**: bg0#050b14 / panel#101c2a / textPrimary#f8fafc / accent#2dd4bf / success#22c55e / danger#ef4444
- **License 合规**: docs/qt_cockpit_ui_reference.md 记录10个参考项目状态
- **验收**: deliverables/QT_COCKPIT_HMI_ACCEPTANCE_REPORT.md (HMI_DISPLAY_READY)
- **注意**: ColumnLayout 在 Layouts 1.15 不支持 rightPadding → 用 x/y 定位替代；Button 需 Basic 样式才能自定义 background/contentItem

## Qt Cockpit 功能分离 (2026-06-27 Session 3)
- **状态**: QT FUNCTION SPLIT CLOSED / COCKPIT_AND_TEST_CONSOLE_SEPARATED
- **Vehicle Cockpit** (`Main.qml`): 纯驾驶舱 — 车辆信号输入(Speed/Gear/Battery/Brake/Steering/Door/Network) + 仪表盘 + OTA/DK/V2X 只读状态展示 + Gateway 安全面板 + Runtime Timeline
- **Test Console** (`TestConsoleWindow.qml`): 独立窗口，含 OTA Tests(9) / V2X Tests(7) / DK Tests(7) / Signal Anomaly(6) / Runtime Tools(6)，Expected vs Actual 结果对比
- **打开方式**: Cockpit 右上角 "Open Test Console" 按钮 → `Qt.createComponent` 动态创建独立 ApplicationWindow
- **API 补全**: api_client 新增 setVehicleSpeed/Gear/Battery/Brake/Steering/Door/Network/resetVehicle/checkV2xMessage/checkDigitalKey 共 8 方法
- **文档**: `docs/qt_cockpit_function_split.md` (完整职责/迁移/数据流/禁止事项)
- **禁止**: 测试按钮不进 Cockpit、不伪造 Gateway 决策、不改后端业务逻辑

## 开源 Vendor 接入审计 (2026-06-27 Session 4-5)
- **结论**: VENDOR RUNTIME INTEGRATION CLOSED / G5_COMPLIANT_AND_TESTED
- **脚本**: `scripts/test_vendor_runtime_integration.ps1` — PASS=72, FAIL=0 (2026-06-27 19:34)
- **Automotive-OTA (G5)**: 已进入主业务流，4 个 vendor wrapper 在 OTA 流程中实际调用，正反向测试通过
- **COVESA VSS (G5)**: 已进入主业务流，VSS schema 校验被 Gateway 读取做 OTA 前置条件判断
- **Digital Key (G5)**: DK ACTIVE→ALLOW 通过 CLOUD_API 授权闭环验证；REVOKED/EXPIRED/MISSING→DENY 全部通过
- **Cloud API 闭环**: Gateway `AEGIS_CLOUD_BASE_URL=http://127.0.0.1:8000`，profile_source=CLOUD_API，grants 来自 MySQL ota_key_grants 表
- **Qt Dashboard (G2)**: vendor QML 视觉参考，未进入主业务流
- **合规**: 全部 vendor 有 LICENSE + SOURCE + MODIFICATIONS + NOTICE + PATCHES
- **PowerShell 关键陷阱**: PSCustomObject.Count 返回 null (非 1)，必须用 @() 包裹 Where-Object 结果；Gateway OTA 返回 `simulator_install_called` 非 `simulator_called`；cockpit/state 结构为 `{vehicle: {speed, gear, battery_soc}}` 非 state.signals
- **OTA 前置条件**: Vehicle.Speed 必须为 0 才能执行 OTA install，否则返回 VEHICLE_MOVING
- **审计报告**: `docs/vendor_runtime_integration_audit.md`

## Console Web 工程化重构 (2026-06-27 Session 6-7)
- **结论**: CONSOLE UI CLOSED / SYMMETRIC_DUAL_DRAWERS_AND_ENGINEERING_DASHBOARD_ALIGNED
- **Dashboard 定位**: 云端安全态势控制台（不是单车仪表盘、不是运维大屏、不是接口调试页）
- **禁止展示**: 实时车速/电量/档位/车门等单车 telemetry（仅 Qt Cockpit 和车辆详情页展示）
- **布局**: 对称双抽屉五区 — 左320px(安全业务态势9模块+小环形图) | 中3D自适应 | 右320px(运行诊断4区块+中环形图) | 顶Header | 底事件
- **新增文件**: status.ts, dashboard.api.ts, dashboard.store.ts, apiRegistry.ts, ApiCenterView.vue, RingChart.vue(SVG环形图sm40px/md80px)
- **修改文件**: DashboardView.vue(完全重写对称双抽屉), router, ConsoleSidebar, ConsoleLayout
- **状态一致性**: Besu区块号统一来源 besuDiagnostic.latestBlock(null时显示"Besu --"不显示#0)；Gateway可达但degraded显示WARN不显示OFFLINE；Evidence无数据显示原因不显示裸--
- **TS 修复**: ChainStatus 用 cs.connected 非 cs.status；FleetStatus/EvidenceStatus 字段名对齐
- **轮询**: Dashboard 30s 轻量(4 API)，visibilitychange 暂停
- **验收**: vue-tsc 0 errors ✅, vite build 546 modules 35.55s ✅, check_runtime_ports Cloud/Besu HEALTHY ✅
- **运行**: Vite dev server http://localhost:5174 (Docker console-web 已停)

## Console Web Dashboard 最终 UI 收口 (2026-06-28 Session 2)
- **最终结论**: `CONSOLE UI CLOSED / SIDEBAR_KEPT_LEFT_DRAWER_NAV_REMOVED_AND_DASHBOARD_REBALANCED`
- **关键修正**: 最左侧竖向 Icon Rail 侧边栏**保留不改**（上一轮也未删），删的是左侧抽屉内的导航式模块按钮
- **左侧抽屉**: 9 个导航按钮（车辆资产/网关管理/可信升级等）→ 6 个纯业务态势可视化卡片（每个带环形图）
- **新增 computed**: fleetBindRate, cloudApiCoverRate, allowRate, otaCompleteRate, dkActiveRate, v2xConfirmRate, evidenceClosureRate, pendingReceiptCount, governanceRate
- **顶部搜索栏**: ConsoleLayout 搜索按钮 + commandOpen 已删除
- **宽度调整**: 左右抽屉 320→360px，视觉对称
- **验收**: typecheck 0 errors ✅, build 546 modules 12.98s ✅, runtime ports HEALTHY ✅
