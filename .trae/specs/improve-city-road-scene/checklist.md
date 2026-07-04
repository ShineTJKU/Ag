# Checklist

- [x] 右侧(X>0)路灯灯臂指向 -X（朝向路面），左侧(X<0)路灯灯臂指向 +X（朝向路面）
- [x] ROAD_LENGTH = 120，路面覆盖 ±60m
- [x] BUILDING_COUNT = 24，建筑 Z 坐标分布在 ±58m 范围内
- [x] 路灯、RSU、信号灯、科技线随 120m 道路正确延伸
- [x] maxDistance = 14，可以拉远看到完整道路和两侧建筑
- [x] maxPolarAngle = 0.48π，俯角略有放宽
- [x] 建筑由基座+塔楼+屋顶设备多段结构组成，不是单一 BoxGeometry
- [x] 建筑正立面(朝路面)有内凹窗户阵列，有立体感
- [x] 建筑 triangle 总数 < 48k（24栋 × <2000）
- [x] npm run typecheck 通过
- [x] npm run build 通过
