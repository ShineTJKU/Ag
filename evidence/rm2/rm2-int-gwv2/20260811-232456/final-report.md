# RM2-INT-GWV2 — Gateway-v2 Integration Acceptance (Layer 2) — WP2(a) cloud execution-result ingress
> run-id: evidence/rm2/rm2-int-gwv2/20260811-232456 @2026-08-11 23:24 (+08)
> 角色: backend-dev（云端后端开发）| 任务: kanban RM2-INT-GWV2 (run 74)
> 分支/HEAD: main @ 00d4c4b（本 WP 新增 1 提交，见 git.txt）
> 授权: tasks/active/RM2-INT-GWV2-LAYER2.md 声明 开发授权 = YES; docs/governance/RM2_INT_GWV2_DECISION_TESTKEYS.md (DECISION A, RATIFIED 2026-08-11);
>       team-lead RESOLUTION 2026-08-11 23:12 (both remaining blockers RESOLVABLE BY WORKER, do not block on user)
> 前置: WP2(a) 前半 evidence/rm2/rm2-int-gwv2/20260811-225344（8081 operations ingress -> execution.Run 已落地）

## 0. 起点声明（开工先读，范围来源唯一）
- 权威范围来源:
  - tasks/active/RM2-INT-GWV2-LAYER2.md（允许修改 apps/cloud-api-go/internal/http/handlers/**）
  - docs/governance/RM2_INT_GWV2_APLUS_BOUNDARY.md（RATIFIED 2026-08-11）: Gateway-v2 停在 execution + execution result/evidence;
    AegisTrust 独占 evidence ingestion / settlement / transition
  - docs/governance/RM2_INT_GWV2_DECISION_TESTKEYS.md（RATIFIED 2026-08-11）WP2(a) 第二半: cloud POST /execution-result
    evidence ingress（cloud 侧端点）
  - team-lead RESOLUTION (2026-08-11 23:12): 阻塞项 RESOLVABLE BY WORKER，继续并完成，不阻塞用户
- 授权判定: 本 WP 在允许路径 apps/cloud-api-go/internal/http/handlers/** + router.go 落地 WP2(a) 第二半云侧证据入口。

## 1. 结论摘要（本 WP = 云侧 POST /gateway/execution-result 证据/结果入口）
| 项 | 结果 |
|---|---|
| cloud POST /api/v1/gateway/execution-result（GatewaySignature 保护） | IMPLEMENTED（gateway_execution_result.go + router 接线）|
| 信封 fail-closed 校验（op_id canonical / domain allowlist / EXECUTED\|FAILED / provider=SIMULATED） | PASS（integration test leg 2/3）|
| 身份绑定（body 身份必须匹配签名身份，严禁 body 自报） | PASS（integration test leg 4: 403）|
| 未签名请求 → 401（fail-closed 认证） | PASS（integration test leg 1）|
| 证据落库 evidence_events + operation 推进 EVIDENCED | PASS（integration test leg 5, 真实 MySQL）|
| no-copy：不复制 Eligibility/Capability/Settlement/Transition/Trust | PASS（no-copy.txt）|
| cloud-api-go build / vet / gofmt | EXIT 0（evidence 原始输出）|
| cloud-api handlers package 非集成回归 | ok（exit 0）|

## 2. 为什么（设计依据）
RM2_INT_GWV2_APLUS_BOUNDARY §4 第 4 项要求 "AegisTrust evidence/result ingress（POST /execution-result 或正式消息入口）"
作为 Gateway-v2 → AegisTrust 交接的云侧。WP2(a) 前半已让 8081 生产入口执行到 GatewayExecutionResult 信封
（evidence 20260811-225344）；本 WP 补上 AegisTrust 接收该信封的云侧端点：Gateway-v2 以
GatewaySignature（ECDSA P-256 请求签名）POST 结果，云侧校验信封不变量（op_id 原样贯穿、domain 白名单、
EXECUTED/FAILED 终态、provider=SIMULATED 不得写 REAL ECU），持久化证据事件并推进 operation → EVIDENCED。
Settlement/Transition 仍由 AegisTrust 独占（不复制，见 no-copy）。

发现并修复真实缺陷（fail-closed 优于过测）: operationssvc.Create 用 status='REQUESTED'，但真实 operations 表
up83 chk_operations_status_16 只收 16 态（起点 RECEIVED）——insert 会被 CHECK 拒绝，operation 行创建静默失败。
本 handler 不再依赖 operationssvc.Create，改用与 offline-DK reconcile 相同的 DB 有效起点 'RECEIVED' 幂等插入，
并复用既有 canonical 助手 advanceOfflineDKOperationEVIDENCED（CAS + 数组 16 态前向守卫）推进到 EVIDENCED。

## 3. 怎么验证（正式命令 + 原始输出）
| 命令 | 结果 |
|---|---|
| go build ./... (cloud-api-go) | EXIT 0（cloud-api-build.txt）|
| go vet ./internal/http/ ./internal/http/handlers/ ./internal/http/middleware/ | EXIT 0（cloud-api-vet.txt）|
| gofmt -l（handler + test + router）| clean（cloud-gofmt.txt）|
| go test -p 1 -tags=integration -count=1 -v -run TestExecutionResultIngress ./internal/http/handlers/ | 5/5 PASS（e2e-execution-result-ingress.txt）|
| go test -count=1 ./internal/http/handlers/（非集成回归）| ok（cloud-api-handlers-test.txt）|
环境: GOMODCACHE=C:\Users\29170\go\pkg\mod, GOPROXY=off（离线完备）; 真实 MySQL aegisdrive-rm2-mysql:33308/aegisdrive_rm2_test（migration head 94）
边界: BESU_CHAIN_UP = NOT_RUN（besu 容器 exited; internal/infrastructure/besu 测试链不可达 → 环境前置，非本 WP 回归，见 besu-boundary.txt）

集成测试 TestExecutionResultIngress 走真实 GatewaySignature 中间件 + 真实 EvidenceService/OperationSvc + 真实 MySQL，断言:
1) 未签名 → 401; 2) provider=REAL_ECU → 422 且无证据落库; 3) state=AUTHORIZED → 422; 4) body gateway_id 不匹配 → 403;
5) 合法 SIMULATED EXECUTED → 200 + 1 evidence 行 + operations.status=EVIDENCED。

## 4. 变更说明
- 改了什么（文件级）:
  - apps/cloud-api-go/internal/http/handlers/gateway_execution_result.go（新增）: PostExecutionResult handler
    + ExecutionResultWire wire shape + fail-closed 信封校验 + identity 绑定 + 证据落库 + RECEIVED 幂等插入 + 复用
    advanceOfflineDKOperationEVIDENCED 推进 EVIDENCED
  - apps/cloud-api-go/internal/http/router.go（+1）: 注册 POST /gateway/execution-result 于 GatewaySignature 保护组
  - apps/cloud-api-go/internal/http/handlers/execution_result_ingress_integration_test.go（新增, //go:build integration）:
    TestExecutionResultIngress（5 腿真实 MySQL + GatewaySignature）
- 为什么: 关闭 team-lead RESOLUTION (a2) 云侧端点；落地 A+ boundary §4.4 的 AegisTrust evidence/result ingress，
  使完整 Layer 2 链（Operation→AuthorizeTyped→Gateway-v2→execution→result→EVIDENCED）云侧闭环可达
- 怎么验证: 上述正式命令全 EXIT 0 + 集成测试 5/5 PASS（evidence 原始输出）

## 5. 未完成（诚实，下 WP）
- WP2(a) 第二半网关侧: 配置 gateway-v2 在 execute 后把 GatewayExecutionResult POST 到本端点 + 网关到云的
  请求签名凭据（enrolled gateway_identities 行 + 签名私钥）—— 属 3-domain live CUTOVER 接线前需 provision
- (b) 三域 live compose CUTOVER: 需 TEST-ONLY KERI ACTIVE 种子 + TEST-ONLY OTA_PERMIT_SIGNER 私钥
  （DECISION TESTKEYS 已授权，尚未 provision）+ compose 内 AEGIS_KERI_VERIFIER_URL 8080→8600 修复、
  AEGIS_AUTHORITY_TRUST_ANCHOR 填充、Besu 容器起链 —— BESU_CHAIN_UP=NOT_RUN（链当前 down）
- (c3) whole-gateway no-copy PASS: pre-existing internal/v2x ApplySettlement（commit fb42230）需 auditor/甲方裁决
  是否违反 A+ no-copy
- Operation A→Evidence→Settlement→Transition→Operation B 全链 live 验收: 仍 NOT_ACCEPTED（本 WP 为 (a2) 云侧增量）

## 6. 硬边界合规
- 仅改允许路径 apps/cloud-api-go/internal/http/handlers/** + router.go（WP2(a) 范围）
- 未改迁移号、未占用 up60-62/90-99、未触碰 docs/baseline、governance/policies、evidence/archive、tasks/completed
- 未新建 hermes-verify-* 临时脚本；验证用正式 go test/vet/build 命令
- fail-closed：发现 operationssvc.Create REQUESTED 与 DB 16 态 CHECK 不一致的真实缺陷，已如实记录并由本端点
  改用 DB 有效起点规避（复用 canonical 助手，不重写状态机）
- 本 run 唯一写入证据: evidence/rm2/rm2-int-gwv2/20260811-232456/**
