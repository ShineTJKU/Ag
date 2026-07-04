# Checklist

- [x] 车辆不自转，车头始终朝 +Z（道路方向）
- [x] 道路两侧人行道外有深色地面层，建筑不再悬浮
- [x] 场景中有 OTA 云服务塔（垂直堆叠 box + 指示灯）
- [x] 场景四角有区块链节点环（Torus + sphere）
- [x] 道路两端有网关中枢结构
- [x] 部分路灯/RSU 旁有边缘计算盒
- [x] SceneToolbar.vue 文件已删除
- [x] ThreeScene.vue 无 SceneToolbar 引用、无 presetView/autoRotate watcher
- [x] scene.store.ts 无 currentPresetView/isAutoRotating 状态
- [x] CameraManager.ts 无 flyToPreset/setAutoRotate 方法
- [x] camera.config.ts 无 PRESET_VIEWS
- [x] types/three/index.ts 无 PresetView 类型
- [x] npm run typecheck 通过
- [x] npm run build 通过