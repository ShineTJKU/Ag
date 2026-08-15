# TASK: BACKEND-BUGFIX-WAVE-A 协议无关后端 Bug 修复波次

## 状态（五维分离，语义见 operating-policies.md）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（8/8 PASS，2026-08-15） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | READY_FOR_AUDIT |
| commit | 63d8ab1d（evidence）· 实现提交 d8ed7bee..33b3061c |
| cr | NONE（协议无关，不依赖 CR-010~015） |
| 能力切片 | capabilities.yaml 相关切片（仅降级/诚实化，不提升） |
| base_commit | 5e55621f |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 5e55621f（feature/rm2-01b-keri-go 当前 HEAD）

实现 Agent 从该提交创建干净 worktree（AegisDrive-BUGFIX-WAVE-A-WT，
branch feature/backend-bugfix-wave-a），禁止携带未提交改动进入任务。

## 任务目标

修复 2026-08-15 后端生产真实性审计（AEGISDRIVE-BACKEND-PRODUCTION-REALITY-AUDIT-20260815）
中 8 个**协议无关**纯工程缺陷，全部不等待协议冻结（LINE-P 的 CR-010~015 并行推进）：

- A01 DK-F1 + DK-F11：/digital-key/status leases 子查询列名与 schema 不一致（SQL 1054 被
  queryMaps 吞掉）+ 同一函数摘要计数错误（authorized 计入 REVOKED、revoked 双计）。
- A02 OTA-F02：/ota/ecus/bind-target、/ota/oem/release-proposals 无鉴权 mutation 补
  JWT+RBAC；/ota/ecus/execute-sim（纯模拟能力、无产品调用方）从生产 router 移除。
- A03 EV-02：/evidence/anchor 的 sendBesuRawTransaction 目标地址从未赋值（零地址裸转账）
  → 解析真实注册表地址；地址缺失/全零 → fail-closed BLOCKED/ERROR，不发交易。
- A04 GOV-AUTHZ-01/02：/auth/users|roles|permissions 与 17 个仅 Auth 敏感读端点补
  RequirePermission；新增 router 鉴权矩阵测试（mutation→Auth、敏感读→RequirePermission）。
- A05 DK-F8：digitalkeyopssvc 的 DecideRequest/RevokeGrant/RunRiskCheck 在
  RowsAffected==0 时静默 200 → 区分 NOT_FOUND(404)/STATE_CONFLICT(409)。
- A06 GOV-AUTHZ-03：JWT 撤销仅内存、重启失效 → DB 持久化（migration 109 revoked_tokens）。
- A07 V2X-F12/OPS-02：migration provenance 只读调查 + MIGRATION_PROVENANCE_MATRIX.md
  证据（103~108 归属 KERI 工作线，60~63 为历史跳号，109 空闲）；不移植/不重编号/不伪造。
- A08 FS-02/FS-06：EvidenceView「提交测试事件」（必 401）与 DigitalKeyView「Create
  Request」绿色假成功 toast → truthful disable + NOT_AVAILABLE，不重做页面。

## 允许修改

```text
- tasks/active/BACKEND-BUGFIX-WAVE-A.md（本任务包）
- apps/cloud-api-go/internal/http/router.go                          # A02/A04
- apps/cloud-api-go/internal/http/handlers/runtime.go                # A01（DigitalKeyStatus + queryMaps）
- apps/cloud-api-go/internal/http/handlers/ota_ecu.go                # A02（handler 保留，仅测试路由镜像调整）
- apps/cloud-api-go/internal/http/handlers/ota_oem.go                # A02
- apps/cloud-api-go/internal/http/handlers/system.go                 # A03（sendBesuRawTransaction 签名）
- apps/cloud-api-go/internal/http/handlers/evidence.go               # A03（AnchorEvidence fail-closed）
- apps/cloud-api-go/internal/http/middleware/token_revocation.go     # A06（DB store，保留包级 API）
- apps/cloud-api-go/internal/http/middleware/auth.go                 # A06（仅 store 注入，不改 API）
- apps/cloud-api-go/internal/application/digitalkeyopssvc/service.go # A05（RowsAffected 语义）
- apps/cloud-api-go/internal/http/handlers/digital_key_ops.go        # A05（错误→HTTP 映射）
- apps/cloud-api-go/internal/infrastructure/migrations/up109.go      # A06 新建
- apps/cloud-api-go/internal/infrastructure/migrations/migrations.go # A06 注册 109
- apps/cloud-api-go/internal/http/handlers/*_integration_test.go     # A01/A02/A04/A05/A06 测试
- apps/cloud-api-go/internal/application/digitalkeyopssvc/*_test.go  # A05 测试
- apps/cloud-api-go/internal/http/middleware/*_test.go               # A06 测试
- apps/console-web/src/views/evidence/EvidenceView.vue               # A08
- apps/console-web/src/views/digital-key/DigitalKeyView.vue          # A08
- evidence/current/BACKEND-BUGFIX-WAVE-A/**                          # A07 矩阵 + 验收证据
```

## 禁止修改

```text
- docs/baseline/**
- docs/governance/**（策略与 CR 只由治理流程修改）
- evidence/archive/**
- tasks/completed/**
- 103~108 号 migration（KERI 工作线保留/负责并入，禁止移植/重编号/伪造）
- EV-03 Evidence Single Writer 语义
- EV-01 ANCHORED finality 语义（eth_getCode 检查、ANCHORED 判定重定义）
- VEH-F02 车辆生命周期 token / 强制 ACTIVE
- OTA-F04 Campaign 双状态机 / key-grant 语义
- R7/T6 Side-Effect 语义重设计
- KERI / RootControlEpoch / EffectiveAuthority
- 公共接口 / 协议契约 / 依赖版本 / 构建配置
- *.env、*.pem、*.key
```

## 验收命令（在 worktree 内执行）

```powershell
# 1. 后端编译
cd apps/cloud-api-go; go build ./...          # 退出码 0

# 2. 单元测试（非 integration）
go test ./...                                   # 退出码 0

# 3. 集成测试（真实 MySQL aegisdrive-rm2-mysql :33308，串行）
# BACKEND-BUGFIX-WAVE-A-R1：测试名纠正为真实执行的名称（原稿中的
# TestOEMReleaseProposal / TestDigitalKeyOpsRowsAffected / TestTokenRevocationPersistence /
# TestUp109 / TestMigrations 均非实际测试名，属验收脚本描述错误）。
# 实际测试名：
#   A01 = TestA01DigitalKeyStatus*（handlers 包）
#   A02 = TestECUTargetHTTP / TestApplyOEMApprovalHTTP（handlers 包）
#   A04 = TestRouterAuthzMatrix*（http 包，非 integration）
#   A05 = TestA05*（digitalkeyopssvc 包）
#   A06 = TestA06TokenRevocationPersistsAcrossRestart_RealDB（middleware 包，
#         migration 109 的表存在性由该测试的 RunMigrations + revoked_tokens 断言覆盖）
$env:AEGIS_TEST_MYSQL_DSN="aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
go test -p 1 -tags=integration ./internal/http/handlers/ -run "TestA01DigitalKeyStatus|TestECUTargetHTTP|TestApplyOEMApprovalHTTP"   # 退出码 0
go test -p 1 -tags=integration ./internal/application/digitalkeyopssvc/ -run "TestA05"   # 退出码 0
go test -p 1 -tags=integration ./internal/http/middleware/ -run "TestA06"   # 退出码 0
go test -p 1 -tags=integration ./internal/infrastructure/migrations/ -run "TestUp70Registered|TestUp72NonDestructiveLiveDB"   # 退出码 0
go test ./internal/http/ -run "TestRouterAuthzMatrix"   # 退出码 0（矩阵测试为单元级，无需 DB）

# 4. 前端类型检查（A08）
cd ../../..; pnpm install; cd apps/console-web; pnpm typecheck   # 退出码 0

# 5. 残留检查：无新增进程/端口；worktree 内 git status 只含允许路径
```

## 必须产生的证据

- 测试输出（含退出码）
- MIGRATION_PROVENANCE_MATRIX.md（A07：migration id/filename/source branch/commit/checksum/
  DDL digest/live schema effect/canonical ownership + 分类）
- changed-paths 清单、git diff / commit metadata
- manifest.sha256

## 提交条件

- 全部验收 PASS → 允许提交，validation_status = VALIDATED，
  integration_status = COMMITTED，candidate_commit = <sha>
- 任一验收失败 → validation_status = REJECTED，保留工作区供审计，进入修复轮次
- 超过 max_remediation_rounds=2 → 暂停任务，输出根因报告

## 审计要求

由审计 Agent 独立重放全部验收命令，核对：
1. 变更路径全部在允许范围内（尤其未触碰 103~108/KERI/ANCHORED/VEH-F02/OTA-F04）
2. 测试结果与存档一致
3. 无 mock/fallback 掩盖
4. manifest.sha256 完整

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 → 新 CR/ADR（如需要）。
A06 前置检查：migration 109 若被任何可见工作线占用 → FAIL CLOSED（BLOCKED），
不自动换号，报事实。
