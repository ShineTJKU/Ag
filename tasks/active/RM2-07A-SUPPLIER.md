# TASK: RM2-07A Supplier Identity & Eligibility（OTA 治理第一步）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | RM2_07_OTA_GOVERNANCE_SPLIT（B1 边界）+ RM2_P2_SCOPE_DECISIONS（F） |
| 能力切片 | ota/supplier-identity-eligibility |
| base_commit | <RM2-02 HEAD: cb93e40> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = cb93e40（RM2-02 Checkpoint done 后 HEAD）

## 任务目标（RM2-D2 §50 OTA SupplierProfile；B1 边界）

**结论上限: `SUPPLIER IDENTITY & ELIGIBILITY = PRODUCTION`**

### 边界 B1（锁死，禁止违反）
Supplier 必须是**真实独立治理主体**，不是 admin 的角色标签：
```text
Identity ├── SUPPLIER
         └── OEM_APPROVER（07B 用）
```
分别经过 Binding / Eligibility / Capability。禁止 `admin(role="supplier")` 冒充。

### 必须实现
1. **Supplier 主体模型**：
   - `ota_suppliers`（supplier_id/identity_id/status/eligibility_profile_id/organization_digest/created_at）——RM2-D2 §50
   - Supplier Identity 与用户/管理员 Identity 分离（新主体类型或独立表）
   - Supplier Eligibility 接入 RM2-03A 的 EligibilityPort（eligibility_profiles 表，status ACTIVE/RESTRICTED/SUSPENDED/REVOKED/EXPIRED）
2. **REVOKED 语义**：Supplier 被 REVOKED 时即使签名有效也不能发起 Release Proposal（fail-closed）
3. **禁止 admin 冒充**：Release Proposal 的 actor 必须是 SUPPLIER 类型主体，非 SUPPLIER 主体 → DENY（reason=ELIGIBILITY_REVOKED 或 IDENTITY_TYPE_MISMATCH）
4. **迁移号**：按 RM2 reserved 80..82∪84..89 claim（本卡用 M7 域号，07G 前登记，不撞 80/81/83/84/85 已用号）

## 允许修改

```text
apps/cloud-api-go/internal/http/handlers/ota*.go（supplier 注册/proposal 前置）
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（新增 ota_suppliers 等 migration）
apps/cloud-workers-go/internal/authorityruntime/**（supplier adapter）
apps/cloud-workers-go/internal/eligibility/**（复用 RM2-03A，扩展 supplier subject_type）
tools/e2e_ota_supplier_test.py（新增验收脚本）
evidence/rm2/rm2-07a/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
tasks/completed/**、已有 e2e 脚本参数（新增文件除外）
OEM/ECU/Permit/Gate（07B..07G 范围，不越界）
admin 角色冒充 supplier 的捷径
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go test ./internal/application/otasvc/... ./internal/authorityruntime/... -count=1
cd apps/cloud-workers-go && go build ./... && go test ./internal/eligibility/... -count=1
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_ota_supplier_test.py   # 全 PASS：
#   Supplier ACTIVE → proposal 允许
#   Supplier REVOKED + 签名有效 → proposal DENY（fail-closed）
#   admin(role=supplier) 冒充 → DENY
#   非 SUPPLIER 主体 → DENY
#   回归：python tools/e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-07a/<ts>/：git/build/tests/e2e.txt / db.txt（ota_suppliers + eligibility_profiles）/
  negative-tests.txt（REVOKED 签名有效 DENY / admin 冒充 DENY）/ production-callers.md /
  migration.txt（新号登记）/ final-report.md / manifest.sha256

## 提交条件

- 全 PASS + B1 边界实证（admin 冒充 DENY + REVOKED fail-closed）→ VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：admin 冒充 supplier 被拒；REVOKED supplier 签名有效也 DENY；迁移号在 reserved 内且不撞已用号；
无"admin 捷径"代码。

## 停止条件

max_remediation_rounds = 2。
