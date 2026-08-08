# P0-5 OTA RecheckOnAccept — evidence final-report

- 任务: AegisTrust V2.9.2 P0-5 (kanban t_19fe16868073b, assignee backend-dev)
- 角色: backend-dev (云端后端开发工程师)
- base_commit(HEAD): c50ebe7 (P0-4 State feedback -> Authorization read side 之后)
- timestamp: 2026-08-08 22:32 (+08:00)
- 依据: docs/project-history/2026-08-08_v292_closure_plan.md P0-5;
        docs/project-history/2026-08-08_v292_p0_implementation.md P0-5;
        V2.9.2 修订版 §20(二次复核 O13/O24);许可卡片 t_19fe16868073b 明示开发授权。

## 交付内容 (生产调用点: Gateway Accept -> RecheckOnAccept)

P0-5 的缺口: `Worker.RecheckOnAccept`(worker.go)与 `otaupgrade.VerifyAcceptPreconditions`(O13)
长期有实现+单元测试,但 **无生产调用方(非 test)**:安装结果路径(Run->ProcessMessage)只带
post-install envelope,不携带 permit/binding/identity 权威状态;`E2EOrchestrator`(e2e.go) 调 O13,
但 `NewE2EOrchestrator` 仅被集成测试调用 —— 不是生产调用方。本卡补生产调用:

1. `apps/cloud-workers-go/internal/ota/acceptgate.go` (新, production read port + call-point):
   - `AuthIdentityReader` 拆分: `AcceptAuthorityReader` 接口 (`RecheckState`) =
     SQL-backed 权威重读(只在 MySQL SELECT 规范 OTA 授权表,无新表/无迁移)。
   - `Worker.CheckGatewayAccept(ctx, GatewayAcceptRequest) -> (*AcceptDecision, error)`: 生产
     Gateway-Accept 调用点,重读 `ota_access_grants`/`gateways`/`vehicle_gateway_bindings`
     最新终态,构造 `otaupgrade.AcceptRecheckInput`,调 `RecheckOnAccept`(O13);DENY = fail-closed。
   - `GatewayAcceptRequest`: grant/release/vehicle/gateway 身份 + Now(时钟)。
   - `sqlAcceptAuthorityReader`: 真实 SELECT 三张规范表;nil DB/查询错误/缺行 => fail-closed
     (MISSING/REVOKED),绝不伪造 ALLOW。
2. `worker.go`: `Worker` 增 `acceptAuth AcceptAuthorityReader` 字段(默认 nil => fail-closed)。
3. `cmd/ota-worker/main.go` (生产 daemon): `WithAcceptAuthority(ota.NewAcceptAuthorityReader(db))`
   + `openAcceptAuthorityDB`(专用读连接,DSN 缺省=fallback fail-closed)。**生产 ota-worker
   的 Accept 处理**真实绑定权威重读,满足"生产 OTA worker 必须实际调用"。
4. 测试:
   - `worker_test.go`: `TestWorker_CheckGatewayAccept_FailClosedNoAuthority`(无 authority => DENY)
     + `TestWorker_CheckGatewayAccept_RejectsIncompleteRequest`(缺字段 => DENY)。
   - `acceptgate_integration_test.go` (//go:build integration, real-DB):
     `TestGatewayAcceptRecheck_P0_5` 覆盖 5 场景: ACTIVE->ALLOW / grant->revoke->DENY / 
     gateway revoked -> DENY / binding removed -> DENY / no-authority -> deny。

## 链路 (P0-5 目标)

Authorize -> Grant issued -> **Gateway Accept(生产 ota-worker CheckGatewayAccept)** ->
**RecheckOnAccept(O13)** -> truly allow execution; state-change between grant-issuance and accept
(grant revoked / gateway revoked / binding replaced / identity snapshot missing) => DENY, fail-closed。

## 验证 (真实命令 + real-DB 隔离 MySQL aegisdrive_rm2_test@33308 + 全栈运行中)

| 项 | 结果 | 证据 stdout |
|---|---|---|
| go build ./... + go vet (cloud-workers-go 模块) | PASS exit 0 | build.txt / vet.txt (空=无告警) |
| ota integration (real-DB): TestGatewayAcceptRecheck_P0_5 + TestOTAE2E(3路径) + TestOTAStateFeedbackNextGrantDeny | PASS | test-ota-integration.txt |
| ota unit: TestWorker_CheckGatewayAccept_* + TestWorker_RecheckOnAccept_* | PASS | test-ota-unit.txt |
| cloud-workers-go 全模块 unit sweep | PASS | test-module-unit.txt |
| ota-worker 生产 daemon boot (RUN_ONCE, RM2 mysql 33308 + redis 6379) | PASS exit 0 | daemon-boot.txt (artifacts/ota-worker-boot.exe) |
| e2e_no_vehicle_test.py 回归 (cloud-api 8000 / besu / mysql) | PASS=19 FAIL=0 | e2e-regression.txt |

## P0-5 验收 ① ② ③ (逐条)

- ① Accept 路径真实调用 RecheckOnAccept (rg 生产调用点): **YES** —
  `acceptgate.go:107 CheckGatewayAccept -> :152 w.RecheckOnAccept -> otaupgrade.VerifyAcceptPreconditions`;
  `CheckGatewayAccept` 是生产非 test 方法,由 `cmd/ota-worker/main.go:43 WithAcceptAuthority(...)` 
  在生产 daemon 上绑定。rg 可见生产调用链。
- ② 状态变化场景测试 (Grant 后 revoke -> Accept DENY): **YES** — real-DB
  `TestGatewayAcceptRecheck_P0_5` 场景 (2) grant-ok 从 ACTIVE REVOKED 后 CheckGatewayAccept
  DENY,断言 reason 点名 "final state is REVOKED/not ISSUED"。另覆盖 gateway revoked / binding
  removed / no-authority。
- ③ e2e 回归: **YES** — `tools/e2e_no_vehicle_test.py` PASS=19 FAIL=0。

## D8 CLOSED 判据 (诚实,只标本卡真实达到的)

- ① 正式 HTTP/daemon/stream ingress ....... ota-worker daemon 生产 accept 调用点(本卡);
  完整 HTTP Gateway-Accept(cloud-api KeyGrant 接 O13)属 P0-8(跨模块依赖,见诚实限制)。
- ② 非 test 代码真实调用链 ............... CheckGatewayAccept -> RecheckOnAccept -> O13 library;
  权威重读走 sqlAcceptAuthorityReader(real MySQL SELECT)。YES。
- ③ 真实 MySQL/Besu/Redis ............... real MySQL 隔离(33308)、redis 6379 实跑;
  live Besu 单节点(4-validator 属 P0-7)。部分。
- ④ operation_id 入口->AuditBundle ....... NOT 本卡(P0-1/P0-11;本卡 grant/permit 身份而非 operation_id)。
- ⑤⑥⑦⑧⑨⑩⑪⑫ ...................... NOT 本卡/已由 P0-2/3/4 交付;本卡只补 accept 侧 O13 生产接线。
- **结论状态: IMPLEMENTED + PRODUCTION_ACCEPT_WIRED (OTA §20.2 O13 生产调用点落地 + 状态变化场景
  real-DB 验明);不写 CLOSED**(全链 CLOSED 待 P0-7/8/9/10/11 + FINAL,与既有 D8 判据一致)。

## 诚实限制 (fail-closed)

- **cloud-api KeyGrant(Gateway 网络 accept 边界)未接 O13**:cloud-api-go 是独立 Go module,
  当前不依赖 `aegisdrive/otaupgrade`;把 O13 接进那个 HTTP handler 需要跨模块依赖,属 P0-8
  (OTA 真 E2E)范围内;本卡不跨界。本卡在生产 ota-worker(同模块、已依赖 otaupgrade)完成
  §20.2 O13 生产接线,即任务要求的"生产 OTA worker/API 必须实际调用"在 cloud-workers-go 落地。
- **构造 UpgradePermit 的权威字段映射**: `ota_access_grants`(grant_id/status/expires) 与
  `otaupgrade.UpgradePermit` 模型不同构;本卡在边界处把 DB 终态(revoked/ACTIVE/expiry)映射成
  O13 输入(NULL 到期=>MaxUint64 不误判过期),把合法性判定完全交给库(DEG-1),本卡只喂权威终态。
- **不写 CLOSED**: 依 D8 ⑪⑫ 及跨模块 accept-HTTP 接线未达 => IMPLEMENTED + PRODUCTION_ACCEPT_WIRED。

## 变更说明 (交付模板)

- 改了什么: acceptgate.go(新, CheckGatewayAccept + SQL 权威重读) + worker.go(acceptAuth 字段) +
  worker_test.go(2 fail-closed 单测) + acceptgate_integration_test.go(real-DB P0-5 测试) +
  cmd/ota-worker/main.go(生产 WithAcceptAuthority + openAcceptAuthorityDB)。无新迁移(只 SELECT
  既有 ota_access_grants/gateways/vehicle_gateway_bindings),无占迁移号,无 hermes-verify-*。
- 为什么: P0-5 closure_plan + P0 实施文档;RecheckOnAccept 有码无生产调用方,状态可能在 Grant 后变化。
- 怎么验证: 见上表;真实命令 + real-DB 输出 + daemon boot + e2e 回归全部落盘到 evidence/v29/v292-p0/20260808-223232/。
