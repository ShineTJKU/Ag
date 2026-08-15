# FRONTEND_API_INVENTORY（FRONTEND-F1）

## 产品页面数据源（已迁移到 /console）
| CALLER | CURRENT_ENDPOINT | PURPOSE | REAL_BACKEND | DIRECT_DOMAIN_API | MOCK | PLANNED | MIGRATE_TO_CONSOLE | ACTION |
|---|---|---|---|---|---|---|---|---|
| fleet.service.getVehicles -> fleet.store.initialize -> FleetOverview/FleetDetail/3D | **GET /console/vehicles (page1, cursor)** | 车辆列表 | ✅ | ❌（已切换） | ❌ | ❌ | DONE | 迁移完成 |
| console.service.loadVehicle360 | GET /console/vehicles/{id} | Vehicle360 | ✅ | ❌ | ❌ | ❌ | DONE | F2 挂载点 |
| console.service.loadVehicleActivity | GET /console/vehicles/{id}/activity | Activity | ✅ | ❌ | ❌ | ❌ | DONE | F3 挂载点 |

## 仍走 domain API（CPDL 未覆盖，如实保留并标注）
| CALLER | CURRENT_ENDPOINT | PURPOSE | 状态 |
|---|---|---|---|
| fleet.api.getGateways | /fleet/gateways | 网关列表 | domain-only until CPDL |
| fleet.api.getFleetStatus / getLiveStatus | /fleet/status, /fleet/live-status | 车队状态 | domain-only |
| fleet.api.getFleetTopology | /fleet/topology | 拓扑 | domain-only |
| dashboard.api.* | /runtime/matrix, /evidence/*, /chain/*, /besu/*, /governance/* | 大屏态势 | domain-only |
| ota / digitalKey / v2x / evidence / audit / governance api | 各自 domain | 各域 | domain-only until CPDL F2-F5 |

## PLANNED fake routes（生产页面禁止使用）
- ota-tasks (/api/v1/ota/tasks)
- digital-key-grants/requests/decisions (/api/v1/digital-key/*)
- v2x-events/decisions (/api/v1/v2x/*)
- logs-api-errors (/api/v1/logs/api-errors)
→ 全部在 apiRegistry 标注 lifecycle=PLANNED（"接口未实现，页面需显示 PLANNED"）；无生产页面以 PLANNED 为产品真值。
