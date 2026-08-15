# TASK: RM3-08 T6 Failure Semantics（CARD-15 冻结实现）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15 拍板 CARD-15 = A+：三类副作用 + 统一业务结果） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：build/vet exit=0；bizresult + 守卫测试 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CR-015（T6） |
| 能力切片 | 全域 mutation |
| base_commit | 70387411（convergence 线） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

按 BINDING CARD-15 落地统一失败语义（核心 = RowsAffected==0 不得成功 + 不吞错误 + 结果模型）：

1. **结果模型包 `bizresult`**：统一业务结果 `APPLIED/PENDING/BLOCKED/FAILED` + 三类副作用
   `ATOMIC_MANDATORY / DURABLE_EXTERNAL / BEST_EFFORT_OBSERVABILITY`（常量 + MutationKind）。
2. **吞错修复**（RowsAffected 错误不再吞；rows==0 区分 NOT_FOUND/STATE_CONFLICT）：
   - `v2xopssvc`：support INSERT（:216）、expireCandidates（:322）
   - `otasvc`：PublishRelease（:325）、RevokeRelease（:351）
   - `governance.go`：RevokeEntity 双路径（:359/:370）、RevokeAuthorization key grant（:577）、
     binding revoke（:482，上一轮）
3. **源级守卫测试**：关键 mutation 服务（v2xopssvc/otasvc/digitalkeyopssvc/governance/
   digital_key_authorizations）不得含吞 RowsAffected 模式——防回归。

注：HTTP 202+PENDING 的 DURABLE_EXTERNAL 响应约定与 ATOMIC_MANDATORY 事务化全面铺开 = 后续波次
（真实环境 + 逐 API 验收）；本轮落地语义模型 + 核心吞错收尾。

## 允许修改

```text
- apps/cloud-api-go/internal/application/bizresult/bizresult.go（新增）+ bizresult_test.go（新增）
- apps/cloud-api-go/internal/application/v2xopssvc/service.go
- apps/cloud-api-go/internal/application/otasvc/service.go
- apps/cloud-api-go/internal/http/handlers/governance.go
- apps/cloud-api-go/internal/http/handlers/card15_guard_test.go（新增）
- evidence/current/TASK-RM3-08/
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**（矩阵本体）；公共接口契约（错误语义按 CARD-12/15 强制）
- evidence/archive/**、tasks/completed/**；依赖/构建配置；其他测试；KERI / kel_*
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./internal/application/bizresult/ ./internal/application/v2xopssvc/ ./internal/application/otasvc/ ./internal/http/handlers/
cd apps/cloud-api-go && go test ./internal/application/bizresult/ -count=1
cd apps/cloud-api-go && go test ./internal/application/v2xopssvc/ -count=1
cd apps/cloud-api-go && go test ./internal/http/handlers/ -run 'TestCard15NoSwallowed' -count=1 -v
```
退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对：目标服务无吞 RowsAffected；NOT_FOUND/STATE_CONFLICT 区分真实（exists 查询）；
bizresult 常量与 CARD-15 词表一致。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
