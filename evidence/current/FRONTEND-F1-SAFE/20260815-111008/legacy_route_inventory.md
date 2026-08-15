# LEGACY_ROUTE_INVENTORY

## 已标记 DEPRECATED
- fleet-vehicles (/api/v1/fleet/vehicles)：产品车辆列表已迁移到 /console/vehicles → lifecycle=DEPRECATED + notes=MIGRATE_TO_CONSOLE

## 前端危险默认值修复（SEMANTIC-CONTROL-R1）
- api/fleet.ts mapVehicle：status/risk_level/ota_status 缺失时此前回退 ACTIVE/LOW/IDLE（伪造正常）→ 现在 UNKNOWN
- fleet.store：API 失败时此前派生 CRITICAL 运营状态 → 现在 UNKNOWN（不编造）

## 未发现
- Cloud Console 生产页面引用 OVB / attack runner / fault injection / test scenario（§19 检查无混入）
