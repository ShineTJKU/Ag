# Tasks / Operation 数据绑定矩阵

## 目的

M3 只呈现后端已经暴露的操作事实。页面中的 `Task` 是跨域 UI 投影；
`operation_id` 仍是唯一的跨服务关联主轴。没有对应后端事实时显示
`NOT_AVAILABLE`、`UNKNOWN` 或 `UNAVAILABLE`，不从效果图字段推断值。

## 允许的真实入口

| UI 能力 | 真实入口 | 契约事实 | 页面口径 |
| --- | --- | --- | --- |
| 当前可见操作列表 | `GET /api/console/vehicles?limit=20` + `GET /api/console/vehicles/{id}/activity` | CPDL vehicle page、`activity[].operation_id/domain/status/timestamp/evidence_count` | 仅覆盖当前 CPDL page；不是全局 operation 列表 |
| 操作详情 | `GET /api/v2/operations/{operation_id}/audit-bundle` | operation、stages、chain、governance（若后端返回） | canonical operation detail；缺失 stage 仍显示缺失 |
| 车辆落点 | `activity[].operation_id` 的关联车辆 | CPDL activity 的 `vehicle_id` | 可回到 `/vehicles/:vehicleId` |
| 证据入口 | operation stages / chain 中真实的 `evidence_ids`、`evidence_id` | 只显示存在的 ID | 可安全进入 `/evidence`，详情页标明 M6 是否完整 |
| OTA 业务事实 | `GET /api/v1/ota/campaigns/{id}/ops-detail`（仅在已有 campaign ID 时） | campaign task/evidence/anchor summary | `SIMULATED` 或 `NOT_AVAILABLE` 不升级成 operation state |

## 不可绑定 / 不得自造

| 需要的能力 | 当前状态 | 处理方式 |
| --- | --- | --- |
| 全局 `GET /operations` 列表 | 未登记为 accepted read API | 不创建前端猜测列表；显示 `CPDL PAGE BOUNDED` |
| Digital Key operation 列表 | 仅有领域 ops API，未形成 Tasks unified list contract | 不拼接成 canonical task board；详情以 operation bundle 为准 |
| V2X operation 列表 | 仅有领域 ops API，未形成 Tasks unified list contract | 不拼接成 canonical task board |
| 统一任务状态 `PLANNED/AUTHORIZED/RUNNING/...` | 后端 canonical 是 16-state operation lifecycle | 原始状态保留；UI lifecycle 只能标记 `DERIVED` |
| Target vehicle GPS / geographic marker | CPDL activity 没有坐标 | 显示 `NOT_AVAILABLE` |
| 未返回的 authorization / execution / evidence / settlement | 事实缺失 | 显示 `UNKNOWN`，不显示绿色成功 |
| OTA / V2X 操作按钮 | 本轮未授权写操作 | 禁用并标记 `READ_ONLY` |

## Truth mapping

```text
CPDL activity
  -> typed DTO parser
  -> operation domain adapter
  -> semantic lifecycle projection (DERIVED only)
  -> Tasks view model
  -> board / table / detail UI
```

`status` 只接受后端返回的原始值；跨域列的 `lifecycle` 是展示投影，且必须
带 `authority=DERIVED`。`tx_hash` 与 `block_number` 同时满足后，才可标记
`ANCHORED`；只有一个字段存在时仍然是 `PENDING_RECEIPT`。

## Fixture policy

`?fixture=1` 仅允许在 `import.meta.env.DEV` 下启用，用于浏览器验收覆盖
列表、详情和降级状态。生产构建不导入 fixture 分支，也不在真实 API 失败
时自动切换 fixture。
