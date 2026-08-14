# TASK: RM2-10 Bounded Cross-Domain Propagation（DOMAIN 主线）


> **2026-08-13 状态对齐（代码事实）**：main: internal/propagation/{engine,rule}.go + engine_integration/rule 测试；risk_propagation_rules 矩阵（up93）。implementation/validation 按 main HEAD 证据更新；acceptance 保持 NOT_REVIEWED，待独立审计。
## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | COMPLETED |
| cr | RM2_P2_SEQUENCING_FULL_CLOSURE（§7 矩阵锁定）+ RM2_P2_SCOPE_DECISIONS（L） |
| 能力切片 | governance/propagation |
| 授权 | **开发授权 = YES（本卡明确授权实现有界跨域传播引擎）** |
| migration | RM2 reserved 90..99 内 claim（next-free ≤93） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-09 后 HEAD>

## 任务目标（RM2_P2_SEQUENCING_FULL_CLOSURE §7；RM2-D2 §76-78）

**结论上限: `BOUNDED CROSS-DOMAIN PROPAGATION = PRODUCTION`（默认矩阵，显式 bounded）**

### 传播矩阵（用户锁定，禁止扩缩）
```text
Gateway Control Fork
→ OTA new permit/grant FREEZE
→ DK new lease FREEZE
→ V2X new allocation FREEZE

DK Device Compromise
→ DK affected
→ unrelated OTA/V2X unaffected

V2X malicious behavior
→ V2X Trust affected
→ Supplier OTA unaffected
→ unrelated DK owner unaffected
```
= **有界风险传播，不是万能信誉分**。

### 必须实现
1. **risk_propagation_rules 表**：rule_id/source_domain/source_event_type/target_domain/
   target_effect（FREEZE/LOWER_TRUST/NONE）/scope_selector/created_at
2. **Propagation Engine**：消费上游治理事件（control fork / device compromise / v2x malicious）
   → 查规则 → 生成 **TransitionRequirement**（只生成需求，**不直接 UPDATE 权威状态**）
3. **TransitionRequirement 消费**：复用 06B 的 transition executor 执行 FREEZE/LOWER_TRUST，
   幂等（重复事件 → ALREADY_APPLIED）
4. **爆炸半径验证**：Gateway fork → 三域 FREEZE；DK compromise → 仅 DK；V2X malicious → 仅 V2X
   （unrelated 域不受影响）
5. **无万能信誉分**：不得因为单域信誉低而影响无关域

## 允许修改

```text
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（新增 risk_propagation_rules）
apps/cloud-workers-go/internal/propagation/**（新增 engine）
apps/cloud-workers-go/internal/transitionexec/**（只读复用）
tools/e2e_propagation_test.py（新增验收脚本）
evidence/rm2/rm2-10/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
OTA/DK/V2X 业务实现（07/08/09 范围不越界）
直接 UPDATE 权威状态（只生成 TransitionRequirement）
万能信誉分
已有 e2e 脚本参数（新增文件除外）
```

## 验收命令

```text
cd apps/cloud-workers-go && go build ./... && go vet ./...
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_propagation_test.py  # 全 PASS：
#   Gateway fork → OTA permit FREEZE / DK lease FREEZE / V2X allocation FREEZE
#   DK device compromise → DK 受影响，OTA/V2X 无关不受影响
#   V2X malicious → V2X trust 受影响，Supplier OTA 无关不受影响
#   引擎只生成 TransitionRequirement（不直接 UPDATE 权威状态，grep 证明）
#   幂等：重复事件 ALREADY_APPLIED
#   回归：python tools/e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-10/<ts>/：git/build/tests/e2e.txt / db.txt（rules + requirements）/
  blast-radius.txt（三行矩阵逐域验证）/ no-direct-update.txt（引擎只生成 requirement）/
  idempotency.txt / production-callers.md / migration.txt / final-report.md / manifest.sha256

## 提交条件

- 全 PASS + 三行矩阵实证 + 不直接 UPDATE 实证 → VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：三行传播矩阵；爆炸半径（无关域不受影响）；引擎不直接 UPDATE；幂等；迁移号 reserved。

## 停止条件

max_remediation_rounds = 2。
