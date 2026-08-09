# RM2-07A Supplier Identity & Eligibility — RUN #27 SUPPLEMENT (re-verification)

> run-id: 20260810-020110 | 2026-08-10 02:01 (+08:00) | backend-dev (kanban run #27)
> 延续 af0a24f (feat) + 8fc84ff (evidence 014650) 已提交实现；本 run 独立重放链无关验收项并留档。
> 起点: HEAD=8fc84ff；工作树 RM2-07A 实现已提交，无未提交 RM2-07A 相关改动（仅有 pre-existing go 测试文件/contracts artifacts 未跟踪变更，非本卡）。

## 0. 起点声明（开工先读）
- 读: RM2-07A 卡(RATIFIED)、RM2_07_OTA_GOVERNANCE_SPLIT.md(B1)、上一轮 final-report (evidence/rm2/rm2-07a/20260810-014650)。
- 授权: kanban RM2-07A assigned backend-dev + 卡允许修改清单。本 run 未改代码（实现已由 run #26 提交），仅重放验收并补档。
- 结论不变: **SUPPLIER IDENTITY & ELIGIBILITY = PRODUCTION**（独立 Supplier 主体 + REVOKED fail-closed + 禁止 admin 冒充）。

## 1. 本 run 重放结果（正式命令）
| 命令 | 结果 | 证据文件 |
|---|---|---|
| go build ./... (cloud-api-go) | PASS (exit 0) | build.txt |
| go test ./internal/application/otasvc/... ./internal/authorityruntime/... -count=1 | PASS (ok) | tests.txt |
| go test -tags=integration -run TestUp86RealDB (real-DB, live=iso test DB) | PASS (43.87s) | migration.txt |
| go test -tags=integration -run TestSupplierGateRealDB | PASS | negative-tests.txt |
| python tools/e2e_ota_supplier_test.py (AEGIS_SUPPLIER_BASE=8001, live DB 3307) | PASS=5 FAIL=0 | e2e.txt |
| live DB MAX(version)=86 + ota_suppliers/eligibility_profiles 存在 | PASS | db.txt |

## 2. e2e 负向矩阵（复现，5/5 PASS）
- case1 ACTIVE supplier ALLOWED (allowed=true, eligibility=ACTIVE)
- case2 REVOKED supplier + valid sig -> DENY 403 ELIGIBILITY_REVOKED（fail-closed）
- case3 admin JWT 冒充 supplier -> DENY 403 IDENTITY_TYPE_MISMATCH
- case4 非 SUPPLIER -> DENY 403 IDENTITY_TYPE_MISMATCH
见 e2e.txt / negative-tests.txt。

## 3. 仍未解决的 BLOCKED（不在本卡范围）
- **live cloud-api 8000 启动 fail-closed**: 部署 manifest 校验失败——链上 9/10 合约 eth_getCode EMPTY（合约地址无 code），
  仅 EntityIdentityRegistry 有 code 且 runtime_code_hash 与 manifest 不匹配。属 pre-existing 链合约部署丢失环境退化，
  非本卡代码导致（本卡不触碰 besu/contracts/deploy 路径）。本卡 HTTP e2e 在执行于 scoped 实例 cloud-api-rm2a-local(8001,
  AEGIS_REQUIRE_CHAIN_MANIFEST=false, 连 live DB 3307/up86)。
- **e2e_no_vehicle_test.py 回归**需完整链栈（锚定等链 API），因同一链合约丢失被 BLOCKED-BY-ENV。
- 链合约恢复 = deploy/contracts redeploy 或 restore_chain_state 备份，属 **chain-dev 范围 + authority asset(manifest) 治理决策**，
  非 RM2-07A backend-dev 卡授权范围，不作越权编码。恢复链栈后 auditor 统一重放 live 8000 验收 + no_vehicle 回归。

## 4. 结论（self-report 候选，独立验收仍由 auditor 重放）
链无关全部 PASS（build/tests/real-DB migration/gate/e2e 5-0），B1 边界实证: admin 冒充 DENY + REVOKED 签名有效 DENY +
迁移号 86 在 reserved 域内不撞已用号。唯一遗留 = 链合约丢失环境退化，属 chain-dev 恢复后 auditor 复验范围。
— backend-dev (run #27) | 2026-08-10
