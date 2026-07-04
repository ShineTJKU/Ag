# Tasks

- [x] Task 1: 停止车辆自转，锁定车头方向
  - [x] `DigitalTwinEngine.ts`: 删除 `registerRotatingObject('vehicle', ...)` 调用
  - [x] 验证 `normalizeVehicleModel` 中 `model.rotation.y = Math.PI` 保持不变（车头朝 +Z）

- [x] Task 2: 新增城市地面层
  - [x] `EnvironmentBackdropManager.ts`: 新增 `groundRoot` 子 Group
  - [x] 在 `buildGround()` 中创建两侧大 PlaneGeometry（深蓝黑，Y≈-0.02），覆盖从人行道外缘到建筑后方

- [x] Task 3: 新增项目架构可视化元素
  - [x] `EnvironmentBackdropManager.ts`: 新增 `infraRoot` 子 Group
  - [x] `buildInfraNodes()`: OTA 云服务塔（5 个，垂直堆叠 box + 青蓝指示灯点）
  - [x] `buildInfraNodes()`: 区块链节点环（4 个 Torus + 小 sphere 节点）
  - [x] `buildInfraNodes()`: 网关中枢（道路两端各 1 个 cylinder/box 组合）
  - [x] `buildInfraNodes()`: 边缘计算盒（随机附加到 ~60% 路灯/RSU）
  - [x] 所有 infra 元素 triangle 预算 < 15k

- [x] Task 4: 删除场景工具栏及所有关联代码
  - [x] 删除 `SceneToolbar.vue` 文件
  - [x] `ThreeScene.vue`: 删除 SceneToolbar 引用（import + template + fullscreen handler）
  - [x] `ThreeScene.vue`: 删除 `currentPresetView` watcher
  - [x] `ThreeScene.vue`: 删除 `isAutoRotating` watcher
  - [x] `ThreeScene.vue`: 删除 `setPresetView('component')` 调用
  - [x] `scene.store.ts`: 删除 `currentPresetView`、`isAutoRotating` 状态及 `setPresetView`、`toggleAutoRotate` 方法
  - [x] `CameraManager.ts`: 删除 `flyToPreset()`、`setAutoRotate()` 方法及 `PRESET_VIEWS`、`PresetView` 导入
  - [x] `camera.config.ts`: 删除 `PRESET_VIEWS` 导出及 `PresetView` 导入
  - [x] `types/three/index.ts`: 删除 `PresetView` 类型定义
  - [x] `components.d.ts`: 删除 `SceneToolbar` 全局声明

# Task Dependencies
- Task 1、2、3、4 无依赖，可并行