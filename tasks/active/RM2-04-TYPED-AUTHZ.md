# TASK: RM2-04 TypedAuthorization 核心（schema + AuthorizeTyped + AuthoritySnapshot）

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
| 能力切片 | authorization/typed、authorityruntime |
| base_commit | <RM2-00A 合并后 HEAD> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-00A COMMITTED 后冻结>

## 任务目标（RM2-D2 §29-36、§40-41、RM2-00B §2/§4/§5）

1. **migration**（编号遵循 RM2-00B 规划，M4 域）：
   - `authority_snapshots`（snapshot_id/operation_id/control_digest/identity_digest/binding_root/
     eligibility_digest/capability_digest/trust_digest/risk_digest/policy_version/decision/
     reason_root/snapshot_digest/created_at）
   - `authorization_decisions`（decision_id/operation_id/action_type/decision/reason_codes_json/
     restrictions_json/refs/authority_snapshot_digest/policy_version/created_at）
   - operations 表扩展列（domain/action_type/actor_id/resource_id/authorization_decision_id/
     authority_snapshot_id）+ 状态机 CHECK 升级（RM2-D2 §41 十六态）
2. **AuthorityRuntime.AuthorizeTyped()**（RM2-00B §4 顺序 1-11）：
   - 硬门禁顺序 CONTROL → IDENTITY → BINDING → ELIGIBILITY → CAPABILITY
   - Trust/Risk 作为输入记录，不反向覆盖
   - 返回 TypedAuthorizationDecision + 持久化 authority_snapshots + decision
   - 当前实现缺口的 Port 以接口定义 + adapter（identity/binding 先接现有表，eligibility/capability/risk 接后续任务）
3. **SignedOperationEnvelope RM2 字段扩展**（protocol 兼容，canonical CBOR/JSON 按现有 canonical 包扩展）
4. **负向测试**（每动作至少）：bad signature / replay nonce / CONTROL_FORKED / IDENTITY_REVOKED /
   BINDING_INVALID / ELIGIBILITY_REVOKED / CAPABILITY_SUSPENDED / TRUST_BELOW_POLICY / RISK_TOO_HIGH

## 允许修改

```text
apps/cloud-api-go/internal/**（migrations、authorityruntime、authorization、operation）
apps/cloud-workers-go/internal/authorityruntime/**
packages/canonical/**（协议扩展需同步 ADR）
tools/e2e_typed_authorization_test.py（新增，本任务验收脚本）
evidence/rm2/rm2-04/**
docs/project-history/RM2-00B_authority_model_protocol_state_machines.md（修订，若实现暴露设计缺口）
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
tasks/completed/**、已有 e2e 脚本参数（除新增文件外）
依赖版本、构建配置（未经允许）
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go test ./internal/authorization/... ./internal/authorityruntime/... -count=1
cd apps/cloud-workers-go && go build ./... && go test ./internal/authorityruntime/... -count=1
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_typed_authorization_test.py   # 全部 PASS（含负向 9 类）
# 回归：python tools/e2e_no_vehicle_test.py 19/0（确认 operations 状态机升级无破坏）
```

## 必须产生的证据

- evidence/rm2/rm2-04/<ts>/：git/build/tests/api.txt（live 负向状态码）/
  negative-tests.txt / production-callers.md（AuthorizeTyped 生产调用点证据）/
  e2e.txt / final-report.md / manifest.sha256

## 提交条件

- go build + 全测试 PASS + e2e_typed_authorization 全 PASS → VALIDATED → COMMITTED
- 任一失败 → REJECTED → 修复轮次（上限 2）

## 审计要求

审计 Agent 重放：AuthorizeTyped 每个硬门禁分支有真实测试；operation 状态机非法跳转被拒；
authority_snapshots 在 live 授权后落库可查；无 mock 替代真实 port。

## 停止条件

max_remediation_rounds = 2。
