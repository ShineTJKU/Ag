# Improve City Road Scene V2 Spec

## Why
五个问题：车辆持续自转不符合道路测试场逻辑、建筑因缺少地面连接看起来悬浮、场景空旷缺少项目架构可视化、工具栏视角控制按钮（全景/正面/侧面/顶部/旋转/重置/全屏）冗余需删除。

## What Changes
- 停止车辆自转，车头锁定道路方向（+Z）
- 新增城市地面层连接人行道到建筑区域，消除建筑悬浮感
- 新增项目架构可视化元素：OTA 云服务塔、区块链节点环、网关中枢、边缘计算盒
- **BREAKING**: 删除 SceneToolbar 组件及其全部 7 个按钮
- 删除 store 中 presetView/autoRotate 状态、watcher、CameraManager 对应方法

## Impact
- Affected specs: improve-city-road-scene
- Affected code:
  - `apps/console-web/src/three/DigitalTwinEngine.ts` — 删除车辆自转注册
  - `apps/console-web/src/three/modules/EnvironmentBackdropManager.ts` — 新增地面层 + 架构建模
  - `apps/console-web/src/components/three/SceneToolbar.vue` — 删除
  - `apps/console-web/src/views/dashboard/ThreeScene.vue` — 删除工具栏引用、watcher、全屏
  - `apps/console-web/src/stores/scene.store.ts` — 删除 presetView/autoRotate 状态
  - `apps/console-web/src/three/modules/CameraManager.ts` — 删除 flyToPreset/setAutoRotate
  - `apps/console-web/src/three/config/camera.config.ts` — 删除 PRESET_VIEWS
  - `apps/console-web/src/types/three/index.ts` — 删除 PresetView 类型

## ADDED Requirements

### Requirement: 城市地面层
系统 SHALL 在道路两侧人行道外提供深色城市地面，连接至建筑区域，消除建筑悬浮感。

#### Scenario: 地面覆盖
- **WHEN** 场景渲染
- **THEN** 人行道外侧至建筑后方有深蓝黑地面 PlaneGeometry，位于 Y≈0，覆盖 ±60m 道路范围

### Requirement: 项目架构可视化元素
系统 SHALL 在建筑后方放置代表 AegisDrive 架构的 3D 元素。

#### Scenario: OTA 云服务塔
- **WHEN** 场景渲染
- **THEN** 道路两侧远处有 4~6 个服务器塔状结构（垂直堆叠 box + 微弱青蓝指示灯）

#### Scenario: 区块链节点环
- **WHEN** 场景渲染
- **THEN** 场景四角有 4 个环形互联节点（TorusGeometry + 小 sphere 节点）

#### Scenario: 网关中枢
- **WHEN** 场景渲染
- **THEN** 道路两端各有 1 个中央枢纽结构（多层 cylinder/box 组合）

#### Scenario: 边缘计算盒
- **WHEN** 场景渲染
- **THEN** 部分路灯杆或 RSU 旁附加小型计算盒（box + 微弱指示灯）

## MODIFIED Requirements

### Requirement: 车辆方向
系统 SHALL 不再旋转车辆，车头始终保持与道路同一方向（+Z）。

#### Scenario: 车辆静止不转
- **WHEN** 场景运行
- **THEN** 车辆不绕 Y 轴自转，车头始终朝 +Z

## REMOVED Requirements

### Requirement: 场景工具栏
**Reason**: 用户要求删除所有视角控制按钮
**Migration**: 删除 SceneToolbar.vue 组件、store 相关状态、CameraManager 相关方法、ThreeScene.vue 相关 watcher 和全屏逻辑
