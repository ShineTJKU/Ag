# RM2-07B OEM Approval — 实施 + 验收报告（DELIVER 附 evidence）

> run-id: 20260810-092829 | 2026-08-10 09:28 (+08:00) | backend-dev（kanban RM2-07B）
> 范围源：RM2_07_OTA_GOVERNANCE_SPLIT.md（07B 卡 + B1 边界）+ RM2_P2_SCOPE_DECISIONS（F）
> 权威卡：RM2-00B AUTHORITY_MODEL（OEM_APPROVER 独立主体）
> 授权：kanban RM2-07B claimed by backend-dev；任务卡 tasks/active/RM2-07B-OEM.md（含开发授权字样）

## 0. 开工先读
- 阅读：RM2_07_OTA_GOVERNANCE_SPLIT.md（07B 拆卡 + B1）、RM2_P2 SCOPE_DECISIONS（F）、RM2_MIGRATION_LINE_DECISION、
  tasks/active/RM2-07A-SUPPLIER.md（模板）、evidence/rm2/rm2-07a（latest final-report）、supplier_gate.go（07A 模式）。
- 声明起点：HEAD=3637585（main，并发有其他 aaos 提交，base 约束以 RM2-07B 卡记录为准 a990a93；本卡改动独立提交）。

## 1. 结论
**OEM APPROVAL = PRODUCTION**（B1：OEM_APPROVER 真实独立主体；approval 绑定 release_digest+supplier+policy_version；
replay/wrong-release DENY；admin 冒充 DENY；REVOKED 签名有效也 DENY 的 fail-closed）。

## 2. 实现交付（本卡范围）
- migration **up87**（RM2 RESERVED 80..82∪84..89 域内，registry max 86 → 87 为下一自由号）：
  `ota_approvers` / `ota_release_proposals` / `ota_release_approvals`（approval 绑定 + UNIQUE 三重 replay 守卫）
- authorityruntime.OEMApprovalGate.AuthorizeApproval（五阶 fail-closed）+ 扩展 SubjectTypeOEMApprover
- handlers.ota_oem：RegisterOEMApprover / RegisterReleaseProposal / ApplyOEMApproval
- router.go：注册 /ota/oem/* 三条路由
- oem_approval_gate_test.go（unit）+ up87_integration_test.go + oem_approval_gate_integration_test.go +
  ota_oem_http_integration_test.go（real-DB HTTP 矩阵）
- tools/e2e_ota_oem_test.py（live-stack e2e，8 用例）

## 3. 修复的真实缺陷（rule: 修复真实缺陷优先于通过测试）
1. **oem_approval_gate.go 签名未决检**：初版计算 signatureValid 但未对 !signatureValid DENY —— 未签名/伪造 approval 会通过。
   已修复：签名无效一律 AUTH_SIGNATURE_INVALID DENY（fail-closed）。
2. **e2e_ota_oem_test.py low_s_hex_sign 曲线序错误**：原用 secp256k1 群阶做 P-256 low-S 归一，导致签名无效/非确定性。
   （该 bug 继承自 07A 的 e2e_ota_supplier_test.py；07A gate 不验签所以从未暴露。）已修复为 P-256 群阶 + real-newline base。

## 4. 验收门禁（全部 PASS）
| 门禁 | 命令（真实路径） | 结果 | evidence 文件 |
|---|---|---|---|
| build | go build ./...（apps/cloud-api-go） | PASS exit 0 | build.txt |
| unit | go test authorityruntime+handlers -count=1 | PASS | tests.txt |
| migration real-DB | go test -tags=integration -count=1 TestUp87RealDB | PASS (45s) | migration.txt |
| gate real-DB | go test -tags=integration -count=1 TestOEMApprovalGateRealDB | PASS | negative-tests.txt |
| HTTP real-DB | go test -tags=integration -count=1 TestApplyOEMApprovalHTTP | PASS | negative-tests.txt |
| live e2e | python tools/e2e_ota_oem_test.py (BASE=127.0.0.1:8002) | PASS 8/8 | e2e.txt |
| 07A 回归 | python tools/e2e_ota_supplier_test.py (live 8002) | PASS 5/5 | e2e_supplier_regression.txt |
| DB 状态 | live aegisdrive MAX(version)=87；3 表 + replay UNIQUE | PASS | db.txt |

## 5. 关键负向实证（B1 / fail-closed / replay / wrong-release）
- case1：OEM ACTIVE + valid low-S sig + ACTIVE eligibility + matching proposal → **200 APPROVED**（signature_valid=True）
- case2：replay（同 binding）→ **403 REPLAY_DETECTED**
- case3：wrong release（digest 不匹配 proposal）→ **403 RELEASE_MISMATCH**
- case4：admin JWT 冒充 OEM → **403 IDENTITY_TYPE_MISMATCH**
- case5：REVOKED OEM + VALID sig → **403 ELIGIBILITY_REVOKED**（fail-closed，签名有效也拒绝）

## 6. 环境说明（错误路径校正，如实记录）
- 官方 `docker compose build cloud-api`（context=apps/cloud-api-go）因 go.mod `replace ../../packages/*` 指向
  context 外目录而恒失败（**预存构建怪癖，与本卡无关**）。live e2e 用临时 harness（docker-rm2-07b.Dockerfile，
  build context=repo 根，/app=apps/cloud-api-go、/packages=packages，resolve replace）构建 `aegisdrive-cloud-api-go:rm2-07b`
  + 一次性 replica 容器（8002，同 live env/卷/网络，真实 Besu QBFT + live DB）。temp Dockerfile 未提交（非交付物）。

## 7. 已知/转交（不遮蔽）
- **预存缺陷（RM2-07A 范围，非本卡）**：e2e_ota_supplier_test.py 的 low_s_hex_sign 用 secp256k1 群阶归一，
  且 supplier_gate.go 亦未对 !signatureValid DENY —— 07A supplier 门验签是"记录但不决检"。已在 07A 回归中复现
  （signature_valid 偶发 False 但 gate 仍 ALLOW）。建议转交 audit 评估 07A，勿并入本卡。
- besu manifest_failclosed_test.go 在 host chain（127.0.0.1:8555）返回 BLOCKED_INDETERMINATE 为预存环境态，
  与本卡无涉（未触碰 besu 包）。

## 8. NEXT DEVELOPMENT AUTHORIZATION
本卡实现完成，待 auditor 独立重放（正式门禁 + B1/replay/wrong-release 边界审计 + up87 号治理核验）。
提交 pending（见 git.txt：本卡文件未提交，worktree 非清洁，需独立干净提交）。
— backend-dev | 2026-08-10
