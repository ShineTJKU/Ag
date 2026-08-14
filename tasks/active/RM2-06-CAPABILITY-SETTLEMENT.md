# TASK: RM2-06 CapabilityEpoch 生产化 + Settlement→Transition 引擎（读写闭环）


> **2026-08-13 状态对齐（代码事实）**：main: internal/settlement/{store,verifier,worker}.go + worker_integration/transition_integration/rm2_06cb_settlement_cas 集成测试；settlement-feedback-worker 生产入口。implementation/validation 按 main HEAD 证据更新；acceptance 保持 NOT_REVIEWED，待独立审计。
## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | COMPLETED |
| cr | RM2-ADR-001（DECISION-01 冻结） |
| 能力切片 | capability/epoch、settlement/transition |
| base_commit | <RM2-04 COMMITTED 后 HEAD> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-04 合并后冻结>

## 任务目标（RM2-D2 §19-20、§42-48、§91-93；ADR-001 DECISION-01 必须完全落地）

1. **migration（M1/M6 域）——ADR-001 冻结模型**：
   - `capability_epoch_records`：UNIQUE(subject_id, domain, capability_type, epoch)
   - `capability_heads`：UNIQUE(subject_id, domain, capability_type)
   - `capability_epoch_records` 追加 `UNIQUE(source_settlement_id, subject_id, domain, capability_type)`
   - 现有 domain_capability_epochs 数据迁移/对齐策略（ADR-001 落地，历史行保留）
2. **transitionexec 重构为原子 CAS**：
   ```
   BEGIN
   SELECT capability_heads FOR UPDATE
   expected_previous_epoch == current → 否则 CONFLICT
   INSERT capability_epoch_records (epoch=N+1, status=..., source_settlement_id=...)
   UPDATE capability_heads (current_epoch=N+1, current_status=..., current_record_id=...)
   INSERT transition_record
   COMMIT
   ```
   - 重复 settlement → ALREADY_APPLIED（不得 epoch 18→19）
   - crash 后重放不二次推进（§93）
3. **CapabilityPort.Resolve() 生产接线（DA-01-F13 读侧关闭）**：
   - 读 capability_heads.current_epoch → records(epoch).status
   - OTA KeyGrant / DK lease / V2X 授权入口必须调用（替代各自查表）
   - 原 statefeedback.CapabilityAllowed（仅测试调用）→ 迁移到 CapabilityPort 生产路径
4. **Settlement 表对齐 + TransitionRequirement 幂等**（§46-48）

## 允许修改

```text
apps/cloud-workers-go/internal/transitionexec/**
apps/cloud-workers-go/internal/statefeedback/**
apps/cloud-workers-go/internal/settlement/**
apps/cloud-workers-go/internal/authorityruntime/**
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（新增 migration）
apps/cloud-api-go/internal/application/authorizationsvc/**（CapabilityPort 接线）
tools/e2e_capability_feedback_test.py（新增验收脚本）
evidence/rm2/rm2-06/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
tasks/completed/**、依赖版本、构建配置
```

## 验收命令

```text
cd apps/cloud-workers-go && go build ./... && go test ./internal/transitionexec/... ./internal/settlement/... -count=1
cd apps/cloud-api-go && go build ./... && go test ./internal/application/authorizationsvc/... -count=1
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_capability_feedback_test.py   # 全部 PASS（含: 正常闭环 / 重复 settlement ALREADY_APPLIED /
                                               # crash 重放不二次推进 / 无手工 SQL）
# 回归：python tools/e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-06/<ts>/：git/build/tests/db.txt（epoch records+heads 快照与 transition 记录）/
  idempotency.txt（重复 settlement 证据）/ crash.txt / production-callers.md（CapabilityPort 生产调用）/
  e2e.txt / final-report.md / manifest.sha256

## 提交条件

- 全部 PASS + ADR-001 模型完全落地（双表 + 不可变约束 + CAS）→ VALIDATED → COMMITTED
- 任一失败 → REJECTED → 修复轮次（上限 2）

## 审计要求

审计 Agent 重放：capability_heads/records 结构 == ADR-001；重复 settlement 不推进 epoch；
crash 重放 ALREADY_APPLIED；CapabilityPort 有生产调用点（非测试）；无手工 SQL 证据。

## 停止条件

max_remediation_rounds = 2。
