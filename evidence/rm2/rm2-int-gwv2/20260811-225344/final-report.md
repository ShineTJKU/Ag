# RM2-INT-GWV2 — Gateway-v2 Integration Acceptance (Layer 2) — WP2a execution-plane ingress wiring
> run-id: evidence/rm2/rm2-int-gwv2/20260811-225344 @2026-08-11 22:53 (+08)
> 角色: backend-dev（云端后端开发）| 任务: kanban RM2-INT-GWV2
> 分支/HEAD: main（本 WP 新增 1 提交，见 git.txt）
> 授权: tasks/active/RM2-INT-GWV2-LAYER2.md 声明 开发授权 = YES
> 前置: WP1 evidence/rm2/rm2-int-gwv2/20260811-222002（execution/result plane 3/4 件套）

## 0. 起点声明（开工先读，范围来源唯一）
- 权威范围来源:
  - tasks/active/RM2-INT-GWV2-LAYER2.md（授权 YES；允许修改 apps/aegistrust-gateway-go/**）
  - docs/governance/RM2_INT_GWV2_APLUS_BOUNDARY.md（RATIFIED 2026-08-11）：Gateway-v2 停在
    execution + execution result/evidence；Settlement/Transition 由 AegisTrust 独占
  - docs/governance/RM2_INT_GWV2_DECISION_TESTKEYS.md（RATIFIED 2026-08-11）WP2(a)：wire 8081
    operations handler → execution.Run + cloud POST /execution-result evidence ingress
  - 前置 WP1 报告 §5 未完成清单第一项: "8081 生产 operations handler 接入 execution.Run（服务层接线）— 下 WP"
- 授权判定: 本 WP 在允许路径 apps/aegistrust-gateway-go/internal/service/** 落地 WP2(a) 第一半：
  把 8081 生产 operations ingress 接到 execution.Run / StandardExecutors，返回 GatewayExecutionResult。

## 1. 结论摘要（本 WP = 8081 生产入口执行平面接线）
| 项 | 结果 |
|---|---|
| 8081 operations handler → execution.Run（生产接线，非 internal orchestrator） | IMPLEMENTED（service.go）|
| 三域（OTA/DK/V2X）经 8081 生产入口 → 执行平面 → EXECUTED | 3 子测试 PASS（service_execution_test.go）|
| GatewayExecutionResult envelope（operation_id 原样贯穿，SIMULATED provider） | PASS（envelope 断言）|
| journal 走 RECEIVED→…→ACCEPTED→EXECUTING→EXECUTED/FAILED（canonical 状态机） | PASS（journal state 断言 = EXECUTED）|
| no-copy：WP2 delta 无新增 Settlement/Transition/Capability/Eligibility/Trust | PASS（no-copy.txt）|
| go build / go vet / gofmt / go test(全 11 包) | EXIT 0（evidence 原始输出）|

## 2. 为什么（设计依据）
RM2_INT_GWV2_APLUS_BOUNDARY §5 (GWV2-GATE-EXEC) 要求证明：permit → 8081 real production
ingress → permit verify → journal ACCEPTED → real production executor caller → EXECUTED/FAILED →
GatewayExecutionResult。WP1 建好了执行平面包（execution.Run + StandardExecutors），但 service 层
operations handler 只记录 RECEIVED 便返回，从未调用 ExecutionRunner——这正是记录在案的
BLOCKER=GATEWAY_V2_PRODUCTION_EXECUTION... 的核心。本 WP 把 operations handler 尾部从
"记录 RECEIVED 即返回"改为"走 canonical 状态机到 ACCEPTED → execution.Run → 落 EXECUTING/EXECUTED
→ 返回 GatewayExecutionResult"。证据强调 SimulatedProvider（不得写 REAL ECU）；operation_id 贯穿用
execution.EnforceOperationIDPassthrough 强制。Settlement/Transition 未触及（AegisTrust 独占）。

## 3. 怎么验证（正式命令 + 原始输出）
| 命令 | 结果 |
|---|---|
| go build ./... | EXIT 0（gateway-go-build.txt）|
| go vet ./... | EXIT 0（gateway-go-vet.txt）|
| gofmt -l internal/service/ | clean（gateway-gofmt-service.txt）|
| go test -count=1 -v ./internal/service/ | 3/3 现存 + 1 新（三域×1）= 4 PASS（gateway-go-test-service-wp2.txt）|
| go test -count=1 ./... | 11 包全部 ok（gateway-go-test-all.txt）|
环境: GOMODCACHE=C:\Users\29170\go-modcache-writable，GOPROXY=off（离线完备）。

新测试 TestOperationsIngressRunsExecutionPlane 经真实 8081 operations POST 打完整签名+permit，
断言: 202 + execution_result.state=EXECUTED + execution_provider=SIMULATED + operation_id 64-hex
贯穿 + execution_evidence.provider=SIMULATED + journal.state=EXECUTED。三域各一子测试全 PASS。

## 4. 变更说明
- 改了什么（文件级）:
  - apps/aegistrust-gateway-go/internal/service/service.go（+61/-3）
    - Gateway 新增 executors map[string]execution.DomainExecutor（= execution.StandardExecutors()）
    - operations handler 尾部: 新增 g.execute(...) 调用 + 响应携带 execution_result envelope
    - 新增 (g *Gateway) execute(ctx,env): canonical 状态机 RECEIVED→AUTHORIZING→AUTHORIZED→
      ACCEPT_RECHECK→ACCEPTED → execution.Run → 落 EXECUTING→EXECUTED/FAILED → EnforceOperationIDPassthrough
  - apps/aegistrust-gateway-go/internal/service/service_execution_test.go（新增）
    - TestOperationsIngressRunsExecutionPlane（OTA/DK/V2X 三域 8081 生产接线）+ postSignedOperation 助手
- 为什么: 关闭 WP1 报告 §5 未完成第一项；落地 GWV2-GATE-EXEC 生产接线，指向 RM2-INT-GWV2 ACCEPTED
- 怎么验证: 上述正式命令全 EXIT 0 + 新增三域子测试全 PASS（evidence 原始输出）

## 5. 未完成（诚实，下 WP）
- cloud POST /execution-result evidence ingress（WP2(a) 第二半）：需 cloud 侧端点 + gateway 签名/凭据
  → 属 CUTOVER 外部依赖
- 三域 live compose CUTOVER（需 test-only KERI ACTIVE + OTA_PERMIT_SIGNER key，DECISION TESTKEYS 已授权）
- Operation A→Evidence→Settlement→Transition→Operation B 全链 live 验收：仍 NOT_ACCEPTED（本 WP 为增量）
- 见 no-copy.txt 第 3 节边界观察：pre-existing v2x.ApplySettlement 需 auditor/甲方裁决是否违反 A+ no-copy

## 6. 硬边界合规
- 仅改允许路径 apps/aegistrust-gateway-go/internal/service/**（WP2(a) 范围）
- 未改迁移号、未占用 up60-62/90-99、未触碰 docs/baseline、governance/policies、evidence/archive、tasks/completed
- 未新建 hermes-verify-* 临时脚本；验证用正式 go 命令
- fail-closed：发现 pre-existing v2x.ApplySettlement 边界疑点已如实记录（no-copy.txt），不掩盖
- 本 run 唯一写入证据: evidence/rm2/rm2-int-gwv2/20260811-225344/**
