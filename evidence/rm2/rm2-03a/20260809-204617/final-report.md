# RM2-03A Eligibility Production Port (最小接线) — FINAL REPORT

> run-id: 20260809-204617 | 2026-08-09 (+08:00) | backend-dev
> 权威卡: RM2-03A (docs/governance/RM2_06C_DEPENDENCY_REMEDIATION.md) [P1, RATIFIED]
> 卡结论上限: **ELIGIBILITY PORT = WIRED**（不得称完整模型/transition）

## 1. 范围与授权声明
- 授权来源: RM2_06C_DEPENDENCY_REMEDIATION.md DECISION 8/9（拆分 RM2-03A P1，最小
  Eligibility production adapter，禁止 mock/default-ACTIVE fallback）；kanban
  RM2-03A assigned backend-dev（本会话）。
- 范围: 生产 EligibilityPort adapter 组件 + up82 迁移（eligibility_profiles）。
  与 RM2-05A（RISK_PORT_WIRED，commit f4fe760）同构的最小接线模式。
- 不在范围（留待后续，未越权）: 生产 Runtime 装配（RM2-04P）、profile 写入/
  版本推进 transition（RM2-03B）、UI/Projection。

## 2. 交付物（变更文件）
| 文件 | 说明 |
|---|---|
| apps/cloud-api-go/internal/infrastructure/migrations/up82.go | 新建迁移 up82: eligibility_profiles 表（RM2-00B MIG v1 M3=82） |
| apps/cloud-api-go/internal/infrastructure/migrations/migrations.go | 注册 {Version:82, create_eligibility_profiles} |
| apps/cloud-api-go/internal/authorityruntime/eligibility_adapter.go | 新建生产 adapter: SQLEligibilityAdapter(EligibilityPort) + eligibilityDomainFor/eligibilityStatus |
| apps/cloud-api-go/internal/authorityruntime/eligibility_adapter_test.go | 纯 helper 单元测试 |
| apps/cloud-api-go/internal/authorityruntime/eligibility_adapter_integration_test.go | real-DB adapter 集成测试（real MySQL） |
| apps/cloud-api-go/internal/infrastructure/migrations/up82_integration_test.go | real-DB up82 DDL 集成测试 |

## 3. 迁移治理（编号）
- RM2-00B_migration_plan M3 = **82**（eligibility_profiles）。registry 实测
  RM2-04=83(M4)、RM2-05A=84(M5)、RM2-06=85(M6) 为连续占用，确认 M 编号按序落实；
  82 为 M3 空槽，未被占用。预留 60-63 未触碰。
- 迁移经 real-DB 验证（见 migration-integration.txt）：全链 up1..up85 顺序执行
  （…79→82→83→84→85），eligibility_profiles 建表成功，status CHECK + UNIQUE
  约束生效，二次 RunMigrations 幂等 no-op。

## 4. 适配器语义（fail-closed 契约，RM2-06C DECISION 9）
- 无 profile 行(subject,domain) → ErrAuthorityUnavailable → runtime BLOCKED(DEPENDENCY_UNAVAILABLE)；**绝无 default-ACTIVE**。
- nil-DB / 未知 action（无 domain 映射） → ErrAuthorityUnavailable → BLOCKED。
- status 映射 RM2-00B §3.3: ACTIVE/RESTRICTED/PROBATION/SUSPENDED/REVOKED/EXPIRED；
  未知 status → UNAVAILABLE（BLOCKED）。
- 时间窗: valid_until 到期/valid_from 未开始 → EXPIRED（无论存储 status 是 ACTIVE）。
- domain 来自 action 映射（ota/digital_key/v2x），与 risk_policies 同语汇。

## 5. 验收命令与结果（正式命令，无临时脚本）
| 命令 | 结果 | 证据文件 |
|---|---|---|
| go build ./... | PASS | build.txt |
| go vet ./internal/authorityruntime/ ./internal/infrastructure/migrations/ | PASS | tests.txt |
| go test ./internal/authorityruntime/ -count=1 -short（含 TestEligibility*） | PASS | tests.txt |
| go test -tags=integration -run TestUp82RealDB ./internal/infrastructure/migrations/ | PASS (real DB) | migration-integration.txt |
| go test -tags=integration -run TestSQLEligibilityAdapterRealDB ./internal/authorityruntime/ | PASS (real DB) | adapter-integration.txt |
全部 PASS，exit 0。

## 6. 负向矩阵（fail-closed 实证）
[migration+adapter 集成测试断言]
- 无 profile 行 → ErrAuthorityUnavailable（BLOCKED） ✓
- nil-DB → ErrAuthorityUnavailable ✓
- 未知 action → ErrAuthorityUnavailable ✓
- 过期窗口 + 存储 ACTIVE → StatusExpired（deny） ✓
- status CHECK 拒绝 INVALID_STATUS ✓
- UNIQUE(subject,domain,version) 拒绝重复版本 ✓
更多见 adapter-integration.txt / migration-integration.txt。

## 7. 结论
**ELIGIBILITY PORT = WIRED**。production adapter 组件 + up82 迁移 + real-DB
证据就绪。生产 Runtime 装配（把 SQLEligibilityAdapter 注入 Ports.Eligibility）
归 RM2-04P，非本卡范围。

— backend-dev | 2026-08-09
