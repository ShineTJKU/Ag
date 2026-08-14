# TASK: RM2-06D Digital Key Feedback E2E（Settlement→Lease FROZEN→Next Unlock DENY）


> **2026-08-13 状态对齐（代码事实）**：main: internal/statefeedback/{reader,capabilityport}.go + worker_dk_feedback 集成测试 + evidence/v29/v292-p0 worker-dk-statefeedback-deny；tools/e2e_dk_feedback_test.py。implementation/validation 按 main HEAD 证据更新；acceptance 保持 NOT_REVIEWED，待独立审计。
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
| 能力切片 | digitalkey/feedback-loop |
| base_commit | <RM2-06 COMMITTED 后 HEAD> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-06 合并后冻结>

## 任务目标（RM2-D2 §66 E2E-03、§58-59；Gate G3 DK 腿）

**必须无手工 SQL**（RM2-D2 §2 情况 C 直接点名禁止测试脚本 UPDATE digital_key_lease）：

```text
DK unlock（生产 API / gateway profile）→ 反复 replay / 安全违规（正式触发）
→ Evidence → Merkle → QBFT Anchor
→ Settlement（domain=DIGITAL_KEY，生产 settlement 类型）
→ FREEZE_DK_LEASE（transitionexec ReplaceBinding 生产调用，lease ACTIVE→FROZEN）
→ next unlock（生产 API）→ TypedAuthorization 读取 lease FROZEN → DENY
```

验收目标（必须全部实证）：
1. **写侧生产**：transitionexec.ReplaceBinding 有生产 caller（当前无——DA-01-F13）；
   Settlement（DIGITAL_KEY 类型）在生产 settlement_record 产生真实行（当前 0 行 DIGITAL_KEY）
2. **读侧生产**：vehicle.go GetGatewayProfile → dkLeaseSuppressesGrant 读 FROZEN → DENY（已有，保留）
3. 无测试脚本直写 digital_key_lease（禁止 UPDATE 手工写）
4. 双回执/replay 冲突走正式路径生成 Settlement（不自动 SETTLED_SUCCESS）

## 允许修改

```text
apps/cloud-workers-go/internal/digitalkey/**（replay/安全违规触发路径）
apps/cloud-workers-go/internal/transitionexec/**（ReplaceBinding 生产接线）
apps/cloud-workers-go/internal/settlement/**（DIGITAL_KEY domain adapter）
apps/cloud-api-go/internal/http/handlers/digital_key*.go（unlock 授权复核）
tools/e2e_dk_feedback_test.py（新增）
evidence/rm2/rm2-06d/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
tasks/completed/**、已有 e2e 脚本参数（新增文件除外）、依赖版本、构建配置
```

## 验收命令

```text
cd apps/cloud-workers-go && go build ./... && go test ./internal/digitalkey/... ./internal/transitionexec/... -count=1
cd apps/cloud-api-go && go build ./...
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_dk_feedback_test.py   # 全部 PASS（settlement DIGITAL_KEY 行 / lease FROZEN / next unlock DENY /
                                       # 无手工 SQL 断言）
# 回归：python tools/e2e_dk_chain_test.py 14/0
```

## 必须产生的证据

- evidence/rm2/rm2-06d/<ts>/：git/build/tests/e2e.txt / db-before-after.txt（lease 状态与 settlement 行）/
  chain.txt / no-manual-sql.txt / production-callers.md（ReplaceBinding 生产调用点）/
  final-report.md / manifest.sha256

## 提交条件

- E2E 全 PASS + 写侧生产 caller 证据 + lease FROZEN→DENY 实证 → VALIDATED → COMMITTED
- 任一失败 → REJECTED → 修复轮次（上限 2）

## 审计要求

审计 Agent 重放：验收脚本无手工 UPDATE digital_key_lease；DIGITAL_KEY settlement 为生产生成；
ReplaceBinding 调用链从 settlement→transition 生产可达。

## 停止条件

max_remediation_rounds = 2。
