# TASK: RM2-06C-B OTA Production Feedback Closure

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | RM2_06C_DEPENDENCY_REMEDIATION（A+） |
| 能力切片 | ota/feedback-loop-production |
| base_commit | <RM2-04P + RM2-06C-A COMMITTED 后 HEAD> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-04P + RM2-06C-A 合并后冻结>

## 任务目标（RM2-D2 §57 E2E-02、§55-56；A+ 裁决 06C-B；Gate G3 OTA 腿）

**结论上限: `OTA PRODUCTION FEEDBACK LOOP = CLOSED`（生产级闭环，无手工 SQL）**

保留原 RM2-06C 全部生产验收条件：
```text
Operation A（生产 HTTP/worker 入口）→ ALLOW → 执行完整性失败
→ Evidence（evidence-worker）→ Merkle → QBFT Anchor
→ Settlement（settlement-feedback-worker）
→ CapabilityEpoch N+1 SUSPENDED（transitionexec CAS）
→ Operation B（同一真实生产授权路径，RM2-04P host）
→ 读取 N+1 → DENY(CAPABILITY_SUSPENDED)
```
必须做到：NO manual SQL / NO internal test orchestrator / NO fake HTTP handler / NO direct state injection。

OTA Attack Case（RM2-D2 §56）：T0 permit→T1 revoked→T2 accept DENY；T0/T1 accept→T2 revoked→T3 first-step DENY。
Gate B（RecheckOnAccept）+ Gate C（VerifyPreFirstIrreversibleStep）生产调用点在本卡或 RM2-07 建立（不重复建）。

## 允许修改

```text
apps/cloud-api-go/internal/http/handlers/ota*.go（授权复核经 RM2-04P host）
apps/cloud-workers-go/internal/ota/**（Gate B/C 生产接线）
apps/cloud-workers-go/internal/authorityruntime/**（adapter）
tools/e2e_ota_feedback_test.py（新增/复用）
evidence/rm2/rm2-06c-b/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
tasks/completed/**、依赖版本、构建配置
不新增生产 AuthorizeTyped 入口（= RM2-04P 范围；本卡只消费）
```

## 验收命令

```text
cd apps/cloud-workers-go && go build ./... && go test ./internal/ota/... -count=1
cd apps/cloud-api-go && go build ./...
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_ota_feedback_test.py   # 全 PASS（Op A ALLOW → failure → settle → SUSPEND → Op B DENY + Attack Case ×2）
# 回归：python tools/e2e_ota_chain_test.py 16/0 + e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-06c-b/<ts>/：git/build/tests/e2e.txt（完整输出）/
  db-before-after.txt（epoch N→N+1）/ chain.txt（锚定+settlement 真链）/
  no-manual-sql.txt（grep 证据）/ production-callers.md（Op A/B 同一生产路径）/
  final-report.md / manifest.sha256

## 提交条件

- E2E 全 PASS + epoch N→N+1 + Op B DENY 实证 + 无手工 SQL → VALIDATED → COMMITTED
- G3 依赖本卡（非 06C-A）

## 审计要求

审计 Agent 重放：Op A/B 同一真实生产授权路径；无 fake handler/test orchestrator；
epoch 变化与 DENY 完整日志；grep 无手工 SQL。

## 停止条件

max_remediation_rounds = 2。
