# TASK: RM3-05 Vehicle 三态分离（CARD-03 冻结实现）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15 拍板 CARD-03 = A*：三状态维度分离） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：build/vet exit=0；up111 + fleet 源检查测试 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CR-013（T4 Vehicle Lifecycle） |
| 能力切片 | identity-authz / vehicle |
| base_commit | 3e503614（convergence 线） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

按 BINDING CARD-03 实施 Vehicle 三态分离（本轮 = 注册/可用性侧核心；binding 枚举对齐与吊销语义映射留后续）：

1. **up111**（中央 registry 分配）：`vehicles.status` DROP DEFAULT 'ACTIVE'（无成功默认值；
   初始状态由 canonical lifecycle service 显式写入，INSERT 缺 status 即失败 fail-closed；不重写历史行）。
2. **RegisterVehicle**：初始 status `WAITING_GATEWAY` → **`REGISTERED`**（VehicleRegistrationState）。
3. **EnrollGateway**：移除 `UPDATE vehicles SET status='ACTIVE'`（vehicle.go:596）——车辆库存注册状态
   不被绑定改变；绑定 finality 只表达在 vehicle_gateway_bindings.status（receipt 驱动）。
4. **FleetStatus**：可用性从 **vehicle_gateway_bindings.status='ACTIVE'**（receipt 门控）派生；
   **不再用 vehicles.status 当在线**；offline = total - available（派生，诚实）。
5. 铁律：REGISTERED != BOUND != AVAILABLE != AUTHORIZED。

注：RevokeEntity（governance.go:353 写 'REVOKED'）与 CARD-03 注册枚举
（REGISTERED/SUSPENDED/DECOMMISSIONED）的映射 = 治理决策，留后续任务（不在本轮改动）。

## 允许修改

```text
- apps/cloud-api-go/internal/infrastructure/migrations/up111.go（新增）
- apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（注册）
- apps/cloud-api-go/internal/infrastructure/migrations/up111_guard_test.go（新增）
- apps/cloud-api-go/internal/http/handlers/vehicle.go
- apps/cloud-api-go/internal/http/handlers/fleet.go
- apps/cloud-api-go/internal/http/handlers/fleet_availability_test.go（新增）
- docs/migration/MIGRATION_REGISTRY.md（111 分配）
- evidence/current/TASK-RM3-05/
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**（矩阵本体）；公共接口契约
- evidence/archive/**、tasks/completed/**；依赖/构建配置；其他测试
- KERI / kel_*；vehicle_gateway_bindings 枚举重命名（binding 对齐留后续）
- RevokeEntity 语义（吊销映射 = 治理决策）
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./internal/http/handlers/ ./internal/infrastructure/migrations/
cd apps/cloud-api-go && go test ./internal/infrastructure/migrations/ -run 'TestUp111' -count=1 -v
cd apps/cloud-api-go && go test ./internal/http/handlers/ -run 'TestFleetAvailability' -count=1 -v
残留扫描：fleet.go 不含 "vehicles WHERE status = 'ACTIVE'"；vehicle.go 不含 "status = 'ACTIVE' WHERE vehicle_id"
```
退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；残留扫描；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对：vehicles.status 不再被 fleet 当在线；EnrollGateway 不再强制 ACTIVE；
注册初始态 = REGISTERED；up111 只 DROP DEFAULT 不重写行；无既有签名变更。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
