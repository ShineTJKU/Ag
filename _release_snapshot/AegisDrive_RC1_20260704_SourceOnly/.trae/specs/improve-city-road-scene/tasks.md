# Tasks

- [x] Task 1: 修复路灯一侧反了
  - [x] 在 `buildRoadsideUnits()` 中，右侧(side=1)路灯放置后对 group 做 `rotation.y = Math.PI`，使灯臂朝 -X 指向路面

- [x] Task 2: 扩大道路与场景规模
  - [x] `ROAD_LENGTH` 从 60 → 120
  - [x] `BUILDING_COUNT` 从 16 → 24
  - [x] `generateBuildingLayout()` 建筑 Z 分布范围适配新的 ROAD_LENGTH
  - [x] 路灯间距 `STREET_LIGHT_SPACING` 保持 8 不变（自动适配更长道路）

- [x] Task 3: 放宽视角限制
  - [x] `camera.config.ts` 中 `maxDistance` 从 5.6 → 14
  - [x] `camera.config.ts` 中 `maxPolarAngle` 从 `Math.PI * 0.46` → `Math.PI * 0.48`

- [x] Task 4: 增强建筑细节
  - [x] 新增 `createDetailedBuilding(def, index)` 替代纯 BoxGeometry
  - [x] 每栋建筑结构：基座段(宽,2-3层高) + 塔楼段(收窄0.8-1.5m,4-8层) + 屋顶设备(小box/cylinder)
  - [x] 正立面(面向道路侧)生成内凹窗户：在建筑主体上用 PlaneGeometry 做 recessed 窗口阵列
  - [x] 控制 triangle 预算：保持每栋建筑 < 2000 triangles，24栋 < 48k
  - [x] 删除旧的纯 BoxGeometry 窗户线框代码

# Task Dependencies
- Task 1、2、3 无依赖，可并行
- Task 4 无依赖，可并行
