# TASK: P4-CARD19 trust_events 单写者跨模块收敛（CARD-19 single source）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-16：延续 P4 遗留待办） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-16：packages/trustevents build/vet/test PASS；两 app build/vet/tests PASS；OTA E2E 集成测试 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CARD-13（trust_events 单写者）+ CARD-19（单 Go 实现源） |
| 能力切片 | trust / ota |
| base_commit | c14616dd（P4 ACCEPTED） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

收敛 worker 侧 trust_events 直写（cloud-workers-go/internal/ota/e2e_store.go 原 :145
INSERT INTO trust_events ON DUPLICATE KEY UPDATE）到规范单写者：

1. **共享单写者**：新建 `packages/trustevents`（module `aegisdrive/trustevents`）——
   `Post` 为 trust_events（up42）唯一语义写者；STRICT 校验 subject_id/domain/event_type；
   `ON DUPLICATE KEY UPDATE` 幂等（确定性 ID 重放安全，uuid 路径保持新鲜事件）。
2. **cloud-api 委托**：`trusteventsvc.Post` 改为薄委托（type alias + 转发），
   调用方（v2xopssvc）import 路径不变。
3. **worker 收敛**：`e2e_store.go persistTrustEvent` 调用共享 `trustevents.Post`
   （确定性 hexID("trust", operationID) → 幂等重放），删除其自有 INSERT（no dual-track）。
4. **双 app 接线**：go.mod require + replace → ../../packages/trustevents；worker 侧 vendor 重同步。
5. **守卫测试**：p305_guard_test 强化——INSERT INTO trust_events 只允许存在于
   packages/trustevents；cloud-api production 与 cloud-workers e2e_store 均不得直写。

## 允许修改

```text
- packages/trustevents/**（新增：go.mod + trustevents.go + trustevents_test.go）
- apps/cloud-api-go/go.mod；internal/application/trusteventsvc/service.go（委托）
- apps/cloud-api-go/internal/http/handlers/p305_guard_test.go（守卫强化）
- apps/cloud-workers-go/go.mod / go.sum / vendor/**（重同步）
- apps/cloud-workers-go/internal/ota/e2e_store.go（收敛到共享写者）
- docs/governance/AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1.md（§3.5 回写）
- evidence/current/TASK-P4-CARD19/
```

## 禁止修改

```text
- up42/up57 等历史迁移；evidence_events/operations 写者（各自单写者不变）
- KERI/kel_*（UPSTREAM_OWNED）；公共接口契约（trusteventsvc 导出签名不变）
- docs/baseline/**、docs/governance/policies/**；evidence/archive/**、tasks/completed/**
```

## 验收命令

```text
cd packages/trustevents && go build ./... && go vet ./... && go test ./... -count=1
cd apps/cloud-api-go && go build ./... && go vet ./internal/application/trusteventsvc/ ./internal/http/handlers/
cd apps/cloud-api-go && go test ./internal/http/handlers/ -run 'TestTrustEvent|TestDec07' -count=1
cd apps/cloud-workers-go && go build ./... && go vet ./internal/ota/ && go test ./internal/ota/ -count=1
# 真实 DB 端到端（共享写者落 trust_events）：
#   aegisdrive_p4_card19 fresh DB → migrate → AEGIS_TEST_MYSQL_DSN=… go test -tags=integration -run TestOTAE2E ./internal/ota/ -v
```
全部退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；OTA E2E 集成输出（trust_events 行：OTA_SETTLEMENT_TRUSTED/UNTRUSTED，
确定性 hexID，3 行全 distinct）；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对：INSERT INTO trust_events 仅存在于 packages/trustevents；两 app 无直写；
v2xopssvc 与 OTA orchestrator 均经共享 Post；幂等 upsert 语义保留；vendor 重同步忠实。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
