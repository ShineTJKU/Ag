# TASK: RM3-06 OTA Campaign 单状态机（CARD-04 冻结实现）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15 拍板 CARD-04 = A+：单状态机 + Authorization 正交） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：build/vet exit=0；otacampaignsvc 12 用例 + up112 + keygrantsvc 测试 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CR-014（T5 OTA Campaign Lifecycle） |
| 能力切片 | ota |
| base_commit | 3f440d19（convergence 线） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

按 BINDING CARD-04 收敛 OTA Campaign 为单一状态机：

1. **`otacampaignsvc`**（新包）：canonical 枚举 `OtaCampaignState`（DRAFT/READY/RUNNING/PAUSED/COMPLETED/FAILED/CANCELLED，
   **无 STARTED**）+ 正交 `OtaAuthorizationState`（UNKNOWN/PENDING/GRANTED/DENIED/BLOCKED）+ 冻结转移表
   （START: READY+GRANTED→RUNNING）+ `Transition` 单一写入口（幂等：terminal 与重复 PUBLISH/START 为 no-op；
   RUNNING 置 started_at、终态置 completed_at）。
2. **CreateCampaign**：初始 status `CREATED` → **`DRAFT`**。
3. **StartCampaign**（/start）：改走 `otacampaignsvc.Transition`——PUBLISH（DRAFT→READY，授权准备阶段，grant
   在此产生）→ 全失败 → FAIL；否则 START（READY+GRANTED→RUNNING）。**不再写 STARTED/STARTED_WITH_ERRORS**。
4. **keygrantsvc**：campaign 状态白名单 `IN ('CREATED','STARTED','PAUSED')` → **`IN ('READY','PAUSED')`**
   （key-grant 在 READY/PAUSED 授权准备阶段，消除 key-grant 403 循环依赖）。
5. **up112**（registry 分配 112）：历史状态**基于上下文**迁移（CREATED→DRAFT、STARTED→READY、
   STARTED_WITH_ERRORS→FAILED、REVOKED→CANCELLED、CLOSED→COMPLETED；RUNNING/PAUSED 不动）+ 冻结枚举
   CHECK `chk_ota_campaigns_status`（幂等 guard）。

注：/actions START 路径（otainstalltaskssvc:605）接入同一 service = RM3-06 后续子项（本轮 /start 已统一）；
worker 端转移同样走该 service。

## 允许修改

```text
- apps/cloud-api-go/internal/application/otacampaignsvc/service.go（新增）
- apps/cloud-api-go/internal/application/otacampaignsvc/service_test.go（新增）
- apps/cloud-api-go/internal/http/handlers/ota_extra.go（CreateCampaign/StartCampaign）
- apps/cloud-api-go/internal/application/keygrantsvc/service.go（白名单）
- apps/cloud-api-go/internal/application/keygrantsvc/service_p1_test.go
- apps/cloud-api-go/internal/application/keygrantsvc/service_aud_legacy_exit_test.go
- apps/cloud-api-go/internal/infrastructure/migrations/up112.go（新增）+ migrations.go + up112_guard_test.go（新增）
- docs/migration/MIGRATION_REGISTRY.md（112 分配）
- evidence/current/TASK-RM3-06/
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**（矩阵本体）；公共接口契约（Transition 为新增服务，既有路由签名不变）
- evidence/archive/**、tasks/completed/**；依赖/构建配置；其他测试；KERI / kel_*
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./internal/application/otacampaignsvc/ ./internal/application/keygrantsvc/ ./internal/http/handlers/ ./internal/infrastructure/migrations/
cd apps/cloud-api-go && go test ./internal/application/otacampaignsvc/ -count=1 -v
cd apps/cloud-api-go && go test ./internal/infrastructure/migrations/ -run 'TestUp112' -count=1
cd apps/cloud-api-go && go test ./internal/application/keygrantsvc/ -count=1
```
退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对：无 STARTED/STARTED_WITH_ERRORS 残留写入；keygrantsvc 白名单已改；
up112 为上下文映射（RUNNING/PAUSED 不动）+ CHECK；Transition 为唯一 /start 状态写入。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
