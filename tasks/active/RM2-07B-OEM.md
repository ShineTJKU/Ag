# TASK: RM2-07B OEM Approval（OTA 治理第二步）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IN_PROGRESS |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | RM2_07_OTA_GOVERNANCE_SPLIT（07B 卡 + B1 边界）+ RM2_P2_SCOPE_DECISIONS（F） |
| 能力切片 | ota/oem-approval |
| 授权 | kanban RM2-07B claimed by backend-dev；开发授权 = YES（本卡明确含开发授权字样） |
| migration | up87（RM2 RESERVED 80..82 ∪ 84..89 域内，登记 claim，不撞 80-86 已用号） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = a990a93（main HEAD，RM2-07A 已 accept 后）

## 任务目标（RM2_07_OTA_GOVERNANCE_SPLIT 07B；B1 边界；RM2_P2 F）

**结论上限: `OEM APPROVAL = PRODUCTION`**

### 边界 B1（锁死，禁止违反）
OEM Approver 必须是**真实独立治理主体**，不是 admin 的角色标签：
```text
Identity ├── SUPPLIER   （07A 已完成）
         └── OEM_APPROVER（本卡）
```
OEM_APPROVER 经独立 Binding / Eligibility。禁止 `admin(role="oem")` 冒充。

### 必须实现
1. **OEM Approver 主体模型**：
   - `ota_approvers`（oem_approver_id/identity_id/status/eligibility_profile_id/organization_digest/created_at/updated_at）
     ——独立 OEM_APPROVER 治理主体，identity 命名空间 `OEM_APPROVER_<...>`，与 user/admin/gateway/SUPPLIER 分离
   - OEM OTA-domain eligibility 走 RM2-03A EligibilityPort（eligibility_profiles subject_type='OEM_APPROVER', domain='ota'）
2. **Release Proposal 登记**：`ota_release_proposals`（proposal_id/release_id/supplier_id/identity_id/release_digest/status）
   ——供货方提案，是 OEM 审批的引用对象
3. **OEMApproval**：`ota_release_approvals`（approval_id/release_id/supplier_id/release_digest/policy_version/
   oem_approver_id/identity_id/decision/approval_replay_guard/approved_at）
   ——approval **绑定 release_digest+supplier+policy_version**；UNIQUE(release_digest, supplier_id, policy_version) 作为 replay 守卫
4. **OEM approval gate**（authorityruntime/oem_approval_gate.go）：
   - identity-type：admin JWT session → DENY IDENTITY_TYPE_MISMATCH；未注册 OEM → IDENTITY_TYPE_MISMATCH
   - release-proposal match：approval 引用的 release proposal 必须存在、supplier 匹配、digest 匹配，否则 RELEASE_MISMATCH
   - eligibility：OEM own status + OTA-domain eligibility 双 ACTIVE 才 ALLOW；REVOKED 即使签名有效 → DENY ELIGIBILITY_REVOKED（fail-closed）
   - signature：strict low-S ES256 绑定 base 包含 oem_approver_id+identity_id+release_id+release_digest+supplier_id+policy_version
   - **replay DENY**：同一 (release_digest+supplier+policy_version) 已 approval → DENY REPLAY_DETECTED（DB UNIQUE 兜底）
   - **wrong release DENY**：approval 的 release_digest 与 proposal 的 release_digest 不一致 / supplier 不匹配 → DENY RELEASE_MISMATCH
5. **禁止 admin 冒充**：approval actor 必须是 OEM_APPROVER 类型主体；非 OEM_APPROVER → DENY IDENTITY_TYPE_MISMATCH

## 允许修改

```text
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（注册 up87）
apps/cloud-api-go/internal/infrastructure/migrations/up87.go（新）
apps/cloud-api-go/internal/infrastructure/migrations/up87_integration_test.go（新）
apps/cloud-api-go/internal/authorityruntime/oem_approval_gate.go（新）
apps/cloud-api-go/internal/authorityruntime/oem_approval_gate_test.go（新）
apps/cloud-api-go/internal/authorityruntime/oem_approval_gate_integration_test.go（新）
apps/cloud-api-go/internal/authorityruntime/eligibility_adapter.go（扩展 subject_type='OEM_APPROVER'）
apps/cloud-api-go/internal/http/handlers/ota_oem.go（新，RegisterOEMApprover / ApplyOEMApproval）
apps/cloud-api-go/internal/http/router.go（注册 OEM 路由）
tools/e2e_ota_oem_test.py（新，验收脚本）
evidence/rm2/rm2-07b/**（证据）
tasks/active/RM2-07B-OEM.md（本卡）
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
tasks/completed/**、已有 e2e 脚本参数（新增文件除外）
OEM 外的 07C..07G 范围（ECU Target/Permit/Accept/First-Step/Full E2E）不越界
admin 角色冒充 oem 的捷径
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go test ./internal/authorityruntime/... -count=1
cd apps/cloud-api-go && go test -p 1 -tags=integration -run TestUp87RealDB ./internal/infrastructure/migrations/  # real-DB
cd apps/cloud-api-go && go test -p 1 -tags=integration -run TestOEMApprovalGateRealDB ./internal/authorityruntime/  # real-DB
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_ota_oem_test.py   # 全 PASS：
#   OEM ACTIVE + valid low-S sig + ACTIVE OTA eligibility + matching proposal -> APPROVED
#   replay（同 binding 二次 approval）-> DENY REPLAY_DETECTED
#   wrong release（digest 不匹配 proposal）-> DENY RELEASE_MISMATCH
#   admin(role=oem) 冒充 -> DENY IDENTITY_TYPE_MISMATCH
#   REVOKED OEM + valid sig -> DENY ELIGIBILITY_REVOKED
#   回归：python tools/e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-07b/<ts>/：git/build/tests/e2e.txt / db.txt（ota_approvers + ota_release_proposals +
  ota_release_approvals）/ negative-tests.txt（replay DENY / wrong-release DENY / admin 冒充 DENY /
  REVOKED fail-closed DENY）/ production-callers.md / migration.txt（up87 新号登记）/ final-report.md / manifest.sha256

## 提交条件

- 全 PASS + B1 边界实证（admin 冒充 DENY + REVOKED fail-closed + replay DENY + wrong-release DENY）→ VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：admin 冒充 oem 被拒；REVOKED OEM 签名有效也 DENY；同一 approval binding replay DENY；
wrong release（digest/supplier 不匹配）DENY；迁移号 87 在 reserved 内且不撞已用号；无"admin 捷径"代码。

## 停止条件

max_remediation_rounds = 2。
