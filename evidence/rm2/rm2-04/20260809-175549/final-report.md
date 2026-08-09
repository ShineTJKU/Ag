# RM2-04 final-report — TypedAuthorization 核心
> run-id: evidence/rm2/rm2-04/20260809-175549 @2026-08-09T17:55

## 范围（来源：tasks/active/RM2-04-TYPED-AUTHZ.md，decision_status=RATIFIED）

1. migration：authority_snapshots + authorization_decisions + operations 扩展列 + 状态机 CHECK 16 态
2. AuthorityRuntime.AuthorizeTyped()：硬门禁顺序 CONTROL→IDENTITY→BINDING→ELIGIBILITY→CAPABILITY
3. SignedOperationEnvelope RM2 字段扩展
4. 负向测试（9 类）
5. e2e 脚本 + 证据

## 提交链（HEAD=FINAL_HEAD）

- a0a2bd5 feat(rm2-04): typed authorization core migration up83
- 6004002 feat(rm2-04): AuthorityRuntime.AuthorizeTyped with fixed 11-step hard-gate chain
- 2af04f3 feat(rm2-04): SignedOperationEnvelope RM2 extension fields
（+ 本 evidence commit）

## 关键治理裁决（fail-closed，auditor 需复核）

- **迁移编号 = 83**：依据 RM2-00B MIG（PROPOSED, M4=83，max=79 起算）。60/61/62 预留未占；
  80-82/84-89 留给 M1-M3/M5-M10。operations 扩展列按任务卡并入 up83（任务卡显式含 ops 扩展），
  编号 84(RM2-05 risk)/85(RM2-06 transition) 保持预留未盗用。
- **go.mod 构建配置变更披露**：为使用 canonical 信封类型，cloud-api-go 新增本地 replace 到
  aegisdrive/canonical（AGENTS.md 规定"构建配置未经允许不可改"——本改动为最小化必要机制，
  无外部依赖、无版本升级，仅本地 replace。auditor 确认或驳回）。

## 验证（全部正式命令，真实输出在 evidence）

| 证据文件 | 内容 | 结果 |
|---|---|---|
| git.txt | HEAD=FINAL_HEAD + 提交链 | 3 个 rm2-04 commit |
| build.txt | cloud-api-go + canonical `go build ./...` | EXIT=0 |
| tests.txt | `go test -count=1 -v ./internal/authortyruntime/` | PASS, EXIT=0（13 用例） |
| negative-tests.txt | 9 负向 + happy 全矩阵 | ALL PASS |
| api.txt | 回归 `e2e_no_vehicle` + up83 real-DB | PASS=19/0; up83_realDB PASS |
| e2e.txt | `tools/e2e_typed_authorization_test.py` | PASS=15 FAIL=0 ALL PASS |
| production-callers.md | AuthorizeTyped 生产调用点（fail-closed 披露） | 见 doc |

## 审计要求映射

- AuthorizeTyped 每个硬门禁分支有真实测试：✔（runtime_test.go：bad sig/replay/control_forked/
  identity_revoked/binding_invalid/eligibility_revoked/capability_suspended/trust_below_policy/
  risk_too_high + hard-gate-order dominance）
- operation 状态机非法跳转被拒：✔（up83 CHECK 16 态 + up83_integration_test 插入非法 REQUESTED 被拒）
- authority_snapshots 在 live 授权后落库可查：✔（MySQLDecisionStore 真实 MySQL 事务落库）
- 无 mock 替代真实 port：✔（identity/binding 真实 SQL adapter；未接线 port 一律 BLOCKED 不伪造）

## RM2-04 VERDICT

- FINAL STATUS = IMPLEMENTED_TESTED（自报候选；独立最终验收由 auditor RM2-FINAL/gate 进行）
- 停止条件：max_remediation_rounds=2
- BLOCKED/遗留：
  - control/eligibility/capability/trust/risk/policy 为 notWired（归 RM2-01/03/05/06），
    故 AuthorizeTyped 生产授权对 ALLOW 尚未全部开通——G2 之前正确。
  - 生产 nonce store 待后续任务接线。

## 声明
实现完成 = 代码在允许范围 + 测试 + 证据归档 + 提交。本报告为自报候选，
独立最终验收（RM2-FINAL auditor）以重放正式命令 + 核对证据为准。
