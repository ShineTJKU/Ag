# TASK: RM2-06E V2X Feedback E2E（V2X Settlement→LOWER_TRUST→Next Eval 变权重）


> **2026-08-13 状态对齐（代码事实）**：main: internal/settlement/worker_v2x_feedback 集成测试；tools/e2e_v2x_feedback_test.py。implementation/validation 按 main HEAD 证据更新；acceptance 保持 NOT_REVIEWED，待独立审计。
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
| 能力切片 | v2x/feedback-loop |
| base_commit | <RM2-06 COMMITTED 后 HEAD> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-06 合并后冻结>

## 任务目标（RM2-D2 §73 E2E-04；Gate G3 V2X 腿）

**必须产生 domain=V2X 的真实 Settlement**（当前 52 个 settlement 全为 UPGRADE——DA-01-F13）：

```text
恶意合法发送者消息（生产 ingress → v2x worker）
→ Evidence → Merkle → QBFT Anchor
→ V2X Settlement（domain=V2X，生产 settlement 类型）
→ LOWER_TRUST（transitionexec，trust epoch N→N+1）
→ 新 candidate（生产 v2x worker 评估）
→ 权重降低 / 受限（OBSERVED/MONITORING 而非 CONFIRMED）
```

验收目标（必须全部实证）：
1. **V2X settlement 生产产生**（settlement_record 出现 domain=V2X 行，真锚）
2. **trust_states 或等价权威状态 epoch N→N+1**（LOWER_TRUST 由 settlement 驱动）
3. **下一次评估读取新 trust**（权重/置信度变化，单源仍 MONITORING 不伪造 CONFIRMED）
4. 无手工 SQL 直写 v2x_reputation / trust_states

## 允许修改

```text
apps/cloud-workers-go/internal/v2x/**（settlement 触发路径）
apps/cloud-workers-go/internal/settlement/**（V2X domain adapter）
apps/cloud-workers-go/internal/transitionexec/**（LOWER_TRUST 接线）
apps/cloud-workers-go/internal/authorityruntime/**（v2x trust adapter）
tools/e2e_v2x_feedback_test.py（新增）
evidence/rm2/rm2-06e/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
tasks/completed/**、已有 e2e 脚本参数（新增文件除外）、依赖版本、构建配置
```

## 验收命令

```text
cd apps/cloud-workers-go && go build ./... && go test ./internal/v2x/... ./internal/settlement/... -count=1
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_v2x_feedback_test.py   # 全部 PASS（V2X settlement 行 / trust N→N+1 / next eval 权重变化 /
                                       # 无手工 SQL 断言）
# 回归：python tools/e2e_v2x_chain_test.py 15/0
```

## 必须产生的证据

- evidence/rm2/rm2-06e/<ts>/：git/build/tests/e2e.txt / db-before-after.txt（trust/settlement 快照）/
  chain.txt / no-manual-sql.txt / production-callers.md / final-report.md / manifest.sha256

## 提交条件

- E2E 全 PASS + V2X settlement 真锚 + trust epoch 变化 + next eval 权重变化 → VALIDATED → COMMITTED
- 任一失败 → REJECTED → 修复轮次（上限 2）

## 审计要求

审计 Agent 重放：验收脚本无手工 UPDATE v2x_reputation/trust_states；V2X settlement 生产生成；
LOWER_TRUST 从 settlement 驱动（非直接写分）。

## 停止条件

max_remediation_rounds = 2。
