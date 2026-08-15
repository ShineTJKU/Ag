# TASK: RM3-07 DK 真值（CARD-12 冻结实现）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15 拍板 CARD-12 = A*：无第二份 evidence truth） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：build/vet exit=0；digitalkeyopssvc + handlers 测试 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | CARD-12（DK truth） |
| 能力切片 | digital-key |
| base_commit | e12499a7（convergence 线） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

按 BINDING CARD-12 核验并补齐 DK 真值（大部分已由 RM3-03 + Wave-A A01/A05 落地，本轮核验 + 残留守卫）：

1. **核验已落地**：gateway profile `chain_confirmed` = "UNKNOWN"+reason（无 proof 不得 true/false）；`valid_until` 无 now()+30d 伪造；Wave-A A05 RowsAffected NOT_FOUND/STATE_CONFLICT 已合入；DK 无 `digital_key_grants.anchor_status/evidence_id` 第二份真值读写。
2. **本轮修复**：
   - `digitalkeyopssvc.expireGrants`（:447）：吞 RowsAffected 错误 → 改为捕获并返回错误（CARD-12：RowsAffected 不得静默成功）。
   - `digital_key_authorizations` revoke（:324）：RowsAffected 错误不再吞；**rows==0 区分 NOT_FOUND（key 不存在）/ STATE_CONFLICT（已撤销/不可撤销）**。
3. **源级守卫测试**：DK service 无吞 RowsAffected 模式；gateway profile 无 `chain_confirmed:true` 硬编码；无 +30d；revoke 区分 NOT_FOUND/STATE_CONFLICT。

## 允许修改

```text
- apps/cloud-api-go/internal/application/digitalkeyopssvc/service.go
- apps/cloud-api-go/internal/application/digitalkeyopssvc/card12_guard_test.go（新增）
- apps/cloud-api-go/internal/http/handlers/digital_key_authorizations.go
- apps/cloud-api-go/internal/http/handlers/dk_truth_guard_test.go（新增）
- evidence/current/TASK-RM3-07/
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/**（矩阵本体）；公共接口契约（错误语义按 CARD-12 强制）
- evidence/archive/**、tasks/completed/**；依赖/构建配置；其他测试；KERI / kel_*
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./internal/application/digitalkeyopssvc/ ./internal/http/handlers/
cd apps/cloud-api-go && go test ./internal/application/digitalkeyopssvc/ -count=1
cd apps/cloud-api-go && go test ./internal/http/handlers/ -run 'TestNoDuplicateEvidenceTruthInDK|TestDKAuthzRevokeClassifies' -count=1 -v
```
退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；changed-paths；manifest.sha256。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放；核对：无吞 RowsAffected；NOT_FOUND/STATE_CONFLICT 区分真实（查询 exists）；无第二份 anchor truth 写入；chain_confirmed 三态。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
