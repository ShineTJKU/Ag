# TASK: RM2-G3 FEEDBACK GATE（三业务反馈闭环门禁验收）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | RM2-ADR-001 |
| 能力切片 | feedback-loop（跨域） |
| base_commit | <RM2-06C/D/E 全部 COMMITTED 后 HEAD> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-06C + 06D + 06E 合并后冻结>

## 任务目标（RM2-D2 §113；Gate G3）

独立验收（非实现任务）：
- OTA Feedback E2E 全 PASS（RM2-06C）
- DK Feedback E2E 全 PASS（RM2-06D）
- V2X Feedback E2E 全 PASS（RM2-06E）
- 三条均为 **Settlement→Transition→Next Auth** 生产闭环，无手工 SQL
- **任一 NO → 不得宣称 MULTI-DOMAIN CLOSED LOOP**（RM2-D2 §120）

## 允许修改

```text
evidence/rm2/rm2-g3/**
docs/project-history/**（门禁报告）
```

## 禁止修改

```text
产品源码、docs/baseline/**、docs/governance/policies/**、evidence/archive/**
```

## 验收命令

```text
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_ota_feedback_test.py   # 全 PASS
python tools/e2e_dk_feedback_test.py    # 全 PASS
python tools/e2e_v2x_feedback_test.py   # 全 PASS
# 对三份 e2e 输出执行 no-manual-sql grep 断言（RM2-D2 §2 C/D）
# DB 实证: capability_heads/records、digital_key_lease FROZEN、trust_states epoch 变化
```

## 必须产生的证据

- evidence/rm2/rm2-g3/<ts>/：三份 e2e 完整输出 / db 快照 / chain 锚定 /
  gate-checklist.md（G3 逐项勾选）/ final-report.md / manifest.sha256

## 提交条件

- 三域全 PASS + 无手工 SQL + epoch/lease/trust 变化实证 → G3 PASS，允许宣称反馈闭环
- 任一域失败 → G3 FAIL → 对应 RM2-06x 修复轮次

## 审计要求

审计 Agent 独立重放三份 e2e + no-manual-sql grep；确认状态变化来自生产 worker 而非测试直写。

## 停止条件

max_remediation_rounds = 2。
