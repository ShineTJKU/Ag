# FE-V2-M2 Vehicles + Vehicle360 验收报告

- 任务：FE-V2-M2-VEHICLES-AND-VEHICLE360
- 基线：`ec592fe078cc4da54f4b6679163480e7ee1acdb9`
- 候选提交：`7b0f3095eb7d091d226739186c70210002d98406`
- 结果：PASS
- 验收时间：2026-08-16T07:35:05.602Z

## 施工结果

Vehicles 已替换 M0 占位页，提供 CPDL 有界分页、Fleet KPI、当前页搜索/筛选、车辆表、选中车辆上下文和复用 M1 的 177 国界平面分布图。没有后端坐标时不渲染车辆 marker，也不把状态合并成单一健康分数。

Vehicle360 已接入 `/vehicles/:vehicleId`，提供 Overview、Identity & Key、Authorization / Digital Key、OTA、V2X、Reputation、Evidence、Activity 八个分区。REGISTERED、BOUND、AVAILABLE、AUTHORIZED 分层保留；KERI/control validity 与 Effective Authority 分离；OTA、V2X location 明确 SIMULATED；Evidence 不会因出现 tx_hash 就标记 ANCHORED。

## 验收门禁

- `npm run typecheck`：PASS
- `npm run lint`：PASS
- `npm run test -- --run`：PASS，12 files / 38 tests
- `npm run build`：PASS；仅有 chunk 体积提示
- Browser QA：PASS；Vehicles → filter → select → Vehicle360 → tabs 交互链通过
- M1 Overview 回归：PASS；3,284 land particles / 177 country boundaries
- 残留检查：PASS；5174/5175/5176 端口均无监听，临时 QA sidecar 已清理

## 生产边界

生产调用链保持 API Client → typed CPDL DTO → semantic truth/view model → UI，接口只使用 `/console/vehicles`、`/console/vehicles/:id`、`/console/vehicles/:id/activity`。显式 `?fixture=1` 仅用于本地开发浏览器 QA，未接入生产自动路径。

## 证据

截图与机器可读元数据位于本目录。用户提供的 Vehicles 概念图原始路径在本次验收环境中不存在，因此未能对该文件做本地像素级 `view_image` 对照；本次视觉验收以已批准的 V2 设计系统、现有 M1 应用壳以及实际浏览器截图为准。
