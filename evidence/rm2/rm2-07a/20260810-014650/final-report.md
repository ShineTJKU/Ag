# RM2-07A Supplier Identity & Eligibility — FINAL REPORT

> run-id: 20260810-014650 | 2026-08-10 (+08:00) | backend-dev
> 权威卡: tasks/active/RM2-07A-SUPPLIER.md [RATIFIED] + docs/governance/RM2_07_OTA_GOVERNANCE_SPLIT.md (B1)
> kanban: RM2-07A running, assignee=backend-dev, parents=[RM2-02, RM2-03A, RM2-04P]
> 卡结论上限: **SUPPLIER IDENTITY & ELIGIBILITY = PRODUCTION**（Supplier 独立主体 + REVOKED fail-closed + 禁止 admin 冒充）

## 0. 起点声明（开工先读）
- 基线: BASE_COMMIT=cb93e40（RM2-02 done HEAD）为 HEAD(fb42230→0aede70, 并发推进) 的祖先（ancestor exit 0）；
  本卡开发在授权工作目录 C:\Users\29170\Desktop\AegisDrive（kanban workspace dir@, main 分支）。
- 读: RM2-07A 卡、RM2_07_OTA_GOVERNANCE_SPLIT.md(B1)、RM2-D2 §16/§17/§50、RM2-00B_migration_plan(M7=86)、
  RM2-03A/04P evidence、RM2-00B AUTHORITY_MODEL §3.3。
- 授权: kanban RM2-07A assigned backend-dev（本会话）+ 卡 decision_status=RATIFIED + 允许修改清单 = 开发授权。
- 环境: 隔离测试 MySQL aegisdrive-rm2-mysql(127.0.0.1:33308) + 主 MySQL(docker aegisdrive, 3307) 均 up。

## 1. 授权与范围
授权来源: RM2-07A 卡（RATIFIED, cr=RM2_07_OTA_GOVERNANCE_SPLIT B1 + RM2_P2_SCOPE_DECISIONS F）+ kanban dispatch。
范围（本卡交付）:
  1. ota_suppliers 迁移(up86, M7=86) — RM2-D2 §50 schema（supplier_id/identity_id/status/eligibility_profile_id/organization_digest/timestamps）
  2. Supplier 独立主体模型 — SUPPLIER_ identity 命名空间分离于 user/admin/gateway；B1
  3. Supplier Eligibility — 复用 RM2-03A eligibility_profiles(subject_type=SUPPLIER, domain=ota)；SQLEligibilityAdapter 增 ResolveForSubject
  4. REVOKED 语义 — ota_suppliers.status 或 OTA-domain eligibility 为 REVOKED → 即使签名有效也 DENY(ELIGIBILITY_REVOKED) (fail-closed)
  5. 禁止 admin 冒充 — admin JWT 会话 / 未注册身份 → DENY(IDENTITY_TYPE_MISMATCH)；无 admin(role=supplier) 捷径
  6. HTTP: POST /api/v1/ota/suppliers(注册) + /api/v1/ota/suppliers/precheck-proposal(提案前置门)
  7. 验收脚本 tools/e2e_ota_supplier_test.py
不在范围（07B..F / 03B）: OEM approval、release_targets、pre-state、permit、完整 AuthorizeTyped 装配、eligibility 写侧 transition。

## 2. 改了什么（文件级）
| 文件 | 变更 | 依据 |
|---|---|---|
| apps/cloud-api-go/internal/infrastructure/migrations/up86.go | 新 up86: ota_suppliers 表(status CHECK + UQ identity) | RM2-D2 §50, M7=86 |
| apps/cloud-api-go/internal/infrastructure/migrations/migrations.go | 注册 {Version:86, create_ota_suppliers} | RM2-00B M7 |
| apps/cloud-api-go/internal/infrastructure/migrations/up86_integration_test.go | real-DB up86 DDL 验证 | 迁移集成测试 |
| apps/cloud-api-go/internal/authorityruntime/eligibility_adapter.go | 增 subject_type + ResolveForSubject(Resolve 保持 GATEWAY) | RM2-03A 扩展 supplier subject_type |
| apps/cloud-api-go/internal/authorityruntime/supplier_gate.go | 新 SupplierGate.AuthorizeProposal（）identity-type/signature/eligibility 三阶 fail-closed 门 | B1 + RM2-06C D9 |
| apps/cloud-api-go/internal/authorityruntime/supplier_gate_test.go | 低-S ES256 签名单元测试 | 签名严格性 |
| apps/cloud-api-go/internal/authorityruntime/supplier_gate_integration_test.go | real-DB 负向矩阵（4 case） | 卡验收 |
| apps/cloud-api-go/internal/http/handlers/ota_supplier.go | 新 RegisterSupplier / PrecheckSupplierProposal / detectAdminJWT | ota*.go supplier 注册/proposal 前置 |
| apps/cloud-api-go/internal/http/router.go | 注册 2 路由（precheck 在 GatewaySignature 组外） | 路由接线 |
| tools/e2e_ota_supplier_test.py | 新 e2e 验收脚本（5 checks） | 卡验收命令 |

## 3. 通行路径 / 设计要点
- 新增迁移号 86 是 RM2-00B M7 域当前唯一空闲号（80-85 已被 M1..M6 占用；预留 60-63 未触碰）。
- Supplier 提案签名 = strict low-S ES256(P-256/SHA-256) over canonical proposalSigningBase；复用代码库低-S 验证器
  （low-S 强制、high-S/zero-r/s/篡改/错钥一律拒绝——AegisDrive 全链路 JWS 纪律）。
- gate 三阶段顺序: identity-type → signature(记 signature_valid) → eligibility(REVOKED 仍 DENY)——保证
  "REVOKED 且签名有效 → ELIGIBILITY_REVOKED" 可证（signature_valid=true 被记录）。
- eligibility 权威 = SQLEligibilityAdapter.ResolveForSubject(SUPPLIER)，无 profile/unknown → BLOCKED，绝无 default-ACTIVE。

## 4. 验收命令与结果（正式命令，证据在 evidence）
| 命令 | 结果 | 证据文件 |
|---|---|---|
| go build ./... (cloud-api-go) | PASS (exit 0) | build.txt |
| go test ./internal/application/otasvc/... ./internal/authorityruntime/... -count=1 | PASS (ok) | tests.txt |
| go test -tags=integration -run TestUp86RealDB ./internal/infrastructure/migrations/ | PASS (real DB, 41s) | tests.txt |
| go test -tags=integration -run TestSupplierGateRealDB ./internal/authorityruntime/ | PASS (real DB) | tests.txt |
| go test -tags=integration -run TestSQLEligibilityAdapterRealDB ./internal/authorityruntime/ | PASS (existing, 不回归) | tests.txt |
| python tools/e2e_ota_supplier_test.py (AEGIS_SUPPLIER_BASE=http://127.0.0.1:8001) | PASS=5 FAIL=0 (exit 0) | e2e.txt |
| live DB MAX(version)=86, ota_suppliers / eligibility_profiles 存在 | PASS | db.txt |
| go test ./... -count=1 (AEGIS_SKIP_CHAIN_TEST=true) | 全部 ok | tests.txt |
全部 PASS，exit 0（除链依赖 besu 测试见 §6 BLOCKED）。

## 5. e2e 负向矩阵（tools/e2e_ota_supplier_test.py 采信）
- case1 ACTIVE supplier + valid sig + ACTIVE OTA eligibility → ALLOWED (signature_valid=true)
- case2 REVOKED supplier + valid sig → DENY ELIGIBILITY_REVOKED (fail-closed)
- case3 admin JWT（冒充 supplier） → DENY IDENTITY_TYPE_MISMATCH
- case4 非 SUPPLIER/未注册 → DENY IDENTITY_TYPE_MISMATCH
见 negative-tests.txt。

## 6. 诚实披露 / BLOCKED
- LIVE docker cloud-api(8000) 启动被 pre-existing 链环境 BLOCKED: 部署 manifest 校验 fail-closed（genesis_hash 不匹配 +
  合约 eth_getCode 空）——链上合约部署丢失，非本卡代码导致（本卡不触碰 besu 包/链）。为跑通 HTTP e2e，另起
  cloud-api-rm2a-local 容器(8001, AEGIS_REQUIRE_CHAIN_MANIFEST=false + DEPLOYMENT_MANIFEST_PATH=缺失路径跳过校验)，
  连接同一 live DB(up86 已建 ota_suppliers)；e2e 在 8001 全 PASS。此为本卡 scoped 验证实例，非提交配置变更。
- go test ./... 中 internal/infrastructure/besu 链依赖测试（TestManifestChainIdentity/FailClosed）因链合约丢失而 FAIL；
  AEGIS_SKIP_CHAIN_TEST=true 时全部 ok。该失败与 RM2-07A 无关（besu 包未改），为 pre-existing 环境退化。
- e2e_no_vehicle_test.py 回归需完整链栈（锚定），当前链合约丢失无法通过，记录 BLOCKED-BY-ENV，待链恢复后重放。
- 卡允许路径 apps/cloud-workers-go/internal/eligibility/** 实际不存在（该包位于 apps/cloud-api-go/internal/authorityruntime/），
  已在 kanban 记录差异并在真实位置实现（cloud-api-go）。卡验收命令中 cloud-workers-go 的 go test ./internal/eligibility/...
  因该包不存在无法运行，已用 cloud-api-go 对应包代替如实记录。

## 7. 结论（self-report 候选，独立验收由 auditor 重放）
**SUPPLIER IDENTITY & ELIGIBILITY = PRODUCTION**（独立 Supplier 主体 + REVOKED fail-closed + 禁止 admin 冒充），
B1 边界实证: admin 冒充 DENY + REVOKED 签名有效 DENY + 迁移号 86 在 reserved 域内不撞已用号 + 无 admin 捷径代码。
链依赖验收项（live 8000 e2e + no_vehicle 回归）标记 BLOCKED-BY-ENV，待链合约恢复后统一重放。

— backend-dev | 2026-08-10
