# TASK: P3-02 Migration Registry 机器可读化 + DEC-07 GatewayBindingState BOUND

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15：P3-02 + DEC-07） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：build/vet exit=0；up113 guard + handlers 守卫测试 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | DEC-07（CARD-03 关联）；CARD-07（registry） |
| 能力切片 | vehicle / governance |
| base_commit | 7681c34a（convergence 线） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

1. **`MIGRATION_REGISTRY.json`**：机器可读中央登记册（version/owner/checksum/commit/dependencies/status），
   含 1..109 Legacy Provenance + 110/111/112（checksum 已回填）+ 113（checksum 已回填）+ 规则 + next=114。
2. **DEC-07 up113**：`vehicle_gateway_bindings.status` 上下文映射（WAITING_GATEWAY→UNBOUND、
   PENDING_CHAIN/PENDING_RECEIPT→PENDING、ACTIVE→BOUND、SUSPENDED/CHAIN_UNAVAILABLE/PROFILE_STALE/
   CLOUD_PROFILE_UNAVAILABLE→UNKNOWN）+ 冻结枚举 CHECK（UNBOUND/PENDING/BOUND/FAILED/REVOKED/UNKNOWN）。
   **仅限 binding namespace**（禁止全局 ACTIVE→BOUND；gateways/gateway_identities 其它维度保持）。
3. **停写 ACTIVE**：outbox 绑定写回 → `BOUND`；gateway_identities.binding_status → `BOUND`
   （key_status/status/trust_status/chain_registration_status 保持 ACTIVE/VERIFIED）。
4. **CARD-03/DEC-06 补漏**：移除 outbox 的 `vehicles.status='ACTIVE'` 镜像写回（binding 不得改车辆注册态）。
5. **读适配（compat window）**：11+ 处 binding 读者 `= 'ACTIVE'` → `IN ('BOUND','ACTIVE')`。
6. **守卫测试**：up113（映射/CHECK/namespace 限定）+ DEC-07（写者用 BOUND、无 vehicles 强制 ACTIVE、
   无全局重写）+ fleet 断言同步。

## 允许修改

```text
- docs/migration/MIGRATION_REGISTRY.json（新增）
- apps/cloud-api-go/internal/infrastructure/migrations/up113.go（新增）+ migrations.go + up113_guard_test.go（新增）
- apps/cloud-api-go/internal/infrastructure/outbox/outbox.go
- apps/cloud-api-go/internal/http/handlers/{fleet,console,governance_extra,ota_extra}.go
- apps/cloud-api-go/internal/application/otaprechecksvc/service.go
- apps/cloud-api-go/internal/http/handlers/{fleet_availability_test,dec07_guard_test}.go
- evidence/current/TASK-P3-02/
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**（矩阵本体）；公共接口契约
- gateways.status / gateway_identities.key_status/status/trust_status/chain_registration_status（非 binding namespace）
- evidence/archive/**、tasks/completed/**；KERI / kel_*
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./internal/http/handlers/ ./internal/infrastructure/migrations/ ./internal/infrastructure/outbox/
cd apps/cloud-api-go && go test ./internal/infrastructure/migrations/ -run 'TestUp113' -count=1 -v
cd apps/cloud-api-go && go test ./internal/http/handlers/ -run 'TestDec07|TestFleetAvailability' -count=1 -v
cd apps/cloud-workers-go && go build ./...
JSON 校验：Get-Content docs/migration/MIGRATION_REGISTRY.json -Raw | ConvertFrom-Json
```
退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；JSON 校验；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对：up113 仅触碰 vehicle_gateway_bindings.status；outbox 不再写 vehicles.status；
读者 compat IN ('BOUND','ACTIVE')；JSON 合法。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
