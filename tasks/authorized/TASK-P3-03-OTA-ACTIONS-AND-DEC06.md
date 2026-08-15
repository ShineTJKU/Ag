# TASK: P3-03 OTA /actions → otacampaignsvc + DEC-06 RevokeEntity

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15：P3-03 + DEC-06） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：build/vet exit=0；otacampaignsvc/otainstalltaskssvc/handlers 测试 PASS；残留扫描干净） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CARD-04（/actions 单 transition）+ DEC-06 |
| 能力切片 | ota / governance |
| base_commit | 0169f15e（convergence 线） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

1. **P3-03**：`otainstalltaskssvc` 三个 campaign 直写路径全部接入 `otacampaignsvc.Transition`：
   - `applyCampaignStateTransition`（/actions START/PAUSE/RESUME）：START→ActionStart、PAUSE→ActionPause、
     RESUME→ActionResume，禁止直接 `UPDATE ota_campaigns SET status`
   - `applyRevoke`：REVOKE → ActionCancel（CARD-04 REVOKED→CANCELLED）+ 任务标记保留
   - `applyClose`：CLOSE → ActionComplete（CLOSED→COMPLETED）
2. **DEC-06**：`RevokeEntity`（governance.go）**不再写 `vehicles.status='REVOKED'`**（车辆注册态
   不被治理吊销改变）；改为：实体存在性检查（NOT_FOUND）→ 车辆：其 bindings → GatewayBindingState
   REVOKED；网关：gateways.status → REVOKED。仅显式 DecommissionVehicle 可 DECOMMISSIONED。

## 允许修改

```text
- apps/cloud-api-go/internal/application/otainstalltaskssvc/service.go
- apps/cloud-api-go/internal/http/handlers/governance.go
- evidence/current/TASK-P3-03/
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**（矩阵本体）；公共接口契约（/actions 与 /governance/revoke
  路由与请求/响应形状不变）
- evidence/archive/**、tasks/completed/**；KERI / kel_*；其他测试
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./internal/http/handlers/ ./internal/application/otainstalltaskssvc/
cd apps/cloud-api-go && go test ./internal/application/otacampaignsvc/ ./internal/application/otainstalltaskssvc/ -count=1
cd apps/cloud-api-go && go test ./internal/http/handlers/ -run 'TestAnchorEvidence|TestDec07|TestFleetAvailability' -count=1
残留扫描：otainstalltaskssvc 无 'UPDATE ota_campaigns SET status'；governance.go 无 "UPDATE vehicles SET status = 'REVOKED'"
```
退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；残留扫描；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对：/actions 与 /start 均经 otacampaignsvc（单一 transition owner）；RevokeEntity 不再触碰
vehicles.status；CLOSE/REVOKE 映射到 CARD-04 终态。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
