# TASK: RM2-06C OTA Feedback E2E（Settlement→SUSPEND→Next Auth DENY）


> **2026-08-13 状态对齐（代码事实）**：main: cloud-api authorityruntime/feedback_ota.go + cloud-workers internal/ota/feedback_cas.go + statefeedback_nextgrant 集成测试；tools/e2e_ota_feedback_test.py。implementation/validation 按 main HEAD 证据更新；acceptance 保持 NOT_REVIEWED，待独立审计。
## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | COMPLETED |
| cr | RM2-ADR-001 |
| 能力切片 | ota/feedback-loop |
| base_commit | <RM2-06 COMMITTED 后 HEAD> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-06 合并后冻结>

## 任务目标（RM2-D2 §57 E2E-02、§55-56；Gate G3 OTA 腿）

**必须无手工 SQL**（RM2-D2 §2 情况 C/D 禁止）。全链路走生产入口：

```text
OTA Operation A（生产 API）→ ALLOW → 执行完整性失败（正式失败路径）
→ Evidence（evidence-worker）→ Merkle → QBFT Anchor
→ Settlement（settlement-feedback-worker）
→ SUSPEND_CAPABILITY（transitionexec 原子 CAS，epoch N→N+1）
→ OTA Operation B（生产 API）→ TypedAuthorization 读取新 epoch → DENY（CAPABILITY_SUSPENDED）
```

验收目标（必须全部实证）：
1. epoch 从 N → N+1（capability_heads.current_epoch 变化，records 保留两行）
2. Operation B 在 Settlement 后发起 → DENY（reason=CAPABILITY_SUSPENDED）
3. 无测试脚本直写 capability/heads 表（禁止 UPDATE domain_capability_epochs / capability_* 手工写）
4. OTA 三次 Gate B（Gateway Accept Recheck）接入生产调用（关闭 CA F-03 / O13）
5. OTA Attack Case（RM2-D2 §56）：permit 后 revoke → accept DENY；accept 后 revoke → first-step DENY

## 允许修改

```text
apps/cloud-workers-go/internal/ota/**（Gate B/C 生产接线）
apps/cloud-api-go/internal/http/handlers/ota*.go（permit/accept 授权复核）
apps/cloud-workers-go/internal/authorityruntime/**（adapter）
tools/e2e_ota_feedback_test.py（新增）
evidence/rm2/rm2-06c/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
tasks/completed/**、已有 e2e 脚本参数（新增文件除外）、依赖版本、构建配置
```

## 验收命令

```text
cd apps/cloud-workers-go && go build ./... && go test ./internal/ota/... -count=1
cd apps/cloud-api-go && go build ./... 
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_ota_feedback_test.py   # 全部 PASS（epoch N→N+1 / Op B DENY / Attack Case ×2 / 无手工 SQL 断言）
# 回归：python tools/e2e_ota_chain_test.py 16/0
```

## 必须产生的证据

- evidence/rm2/rm2-06c/<ts>/：git/build/tests/e2e.txt（完整输出）/
  db-before-after.txt（epoch records+heads 快照）/ chain.txt（锚定与 settlement 真链证据）/
  no-manual-sql.txt（grep 证据：验收脚本无 UPDATE capability*）/
  production-callers.md（Gate B/C 生产调用点）/ final-report.md / manifest.sha256

## 提交条件

- E2E 全 PASS + epoch 变化实证 + Gate B/C 生产 caller 证据 → VALIDATED → COMMITTED
- 任一失败 → REJECTED → 修复轮次（上限 2）

## 审计要求

审计 Agent 重放：验收脚本 grep 无手工 SQL；epoch N→N+1 与 Op B DENY 的完整日志；
Gate B/C 在 ota-worker/cloud-api 生产路径可达（非 e2e orchestrator）。

## 停止条件

max_remediation_rounds = 2。
