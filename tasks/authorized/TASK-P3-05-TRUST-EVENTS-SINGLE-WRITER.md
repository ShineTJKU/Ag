# TASK: P3-05 trust_events 单写者收敛 + up57 弃用（CARD-13）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15：P3 固定顺序 P3-05） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：build/vet exit=0；守卫测试 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计；P4 real-env 验收待办） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CARD-13（trust_events 单写者）+ CARD-15（BEST_EFFORT MUST log）+ V2X-F04 |
| 能力切片 | trust / v2x |
| base_commit | b7c6a68b（convergence 线） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

收敛 trust_events（up42 活表）为唯一语义写者，并落实 up57 旧表弃用：

1. **单写者**：新建 `trusteventsvc` 包，`TrustEventWriter.Post`（`Post`）为
   trust_events 唯一语义写者；STRICT 校验 subject_id/domain/event_type 必填；
   STRICT reject 调用方注入；幂等由调用方确定性键负责（此处不替代证据链）。
2. **消费接线（V2X-F04）**：`v2xopssvc.EvaluateCandidate` 最终决策（TRUSTED/REJECTED）
   通过 `trusteventsvc.Post` 写入信任域事件日志；BEST_EFFORT（CARD-15）——
   写失败仅 slog.Warn，不得决定权威决策结果。
3. **弃用固化（up57）**：`trust_event`（单数，up57）无任何生产写者；
   守卫测试强制：cloud-api production 不得出现 `INSERT INTO trust_events` 直写
   （trusteventsvc 之外），也不得出现 `INSERT INTO trust_event `（单数）写者。
4. **不双轨**：trust_events 不得冒充 evidence_events/operations（各自单写者）。

## 允许修改

```text
- apps/cloud-api-go/internal/application/trusteventsvc/service.go（新增）
- apps/cloud-api-go/internal/application/v2xopssvc/service.go（EvaluateCandidate 接线）
- apps/cloud-api-go/internal/http/handlers/p305_guard_test.go（新增守卫）
- docs/governance/AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1.md（§3.5 IMPLEMENTATION_STATE 回写）
- docs/migration/MIGRATION_REGISTRY.md（up57 弃用登记备注）
- evidence/current/TASK-P3-05/
```

## 禁止修改

```text
- evidence_events/EvidenceWriter（证据链单写者，CARD-02）；operations 状态机
- worker 侧 e2e_store.go 的 trust_events 写（跨模块收敛 = CARD-19 模式，P3 后待办）
- 公共接口契约；依赖/构建配置；其他测试；KERI/kel_*（UPSTREAM_OWNED）
- evidence/archive/**；tasks/completed/**
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./...
cd apps/cloud-api-go && go vet ./internal/application/trusteventsvc/ ./internal/application/v2xopssvc/ ./internal/http/handlers/
cd apps/cloud-api-go && go test ./internal/http/handlers/ -run 'TestTrustEvent|TestEffectiveAuthorityProductionWired' -count=1 -v
cd apps/cloud-api-go && go test ./internal/application/... -count=1
```
全部退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；changed-paths；manifest.sha256（evidence/current/TASK-P3-05/）。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对：trusteventsvc.Post 为唯一 trust_events 写者；v2xopssvc 决策确实经
Post（非直写）；守卫测试覆盖单写者与 up57 无写者；矩阵 §3.5 与 registry 备注一致。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
