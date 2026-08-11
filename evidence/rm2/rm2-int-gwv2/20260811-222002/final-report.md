# RM2-INT-GWV2 — Gateway-v2 Integration Acceptance (Layer 2) — WP1 execution plane
> run-id: evidence/rm2/rm2-int-gwv2/20260811-222002 @2026-08-11 22:20 (+08)
> 角色: backend-dev（云端后端开发）| 任务: kanban RM2-INT-GWV2
> 分支/HEAD: main @ 3c01950（本 WP 新增 1 提交）
> 授权: tasks/active/RM2-INT-GWV2-LAYER2.md 声明 开发授权 = YES

## 0. 起点声明（开工先读，范围来源唯一）
- 权威范围来源:
  - tasks/active/RM2-INT-GWV2-LAYER2.md（授权 YES；允许修改 apps/aegistrust-gateway-go/**）
  - docs/governance/RM2_INT_GWV2_APLUS_BOUNDARY.md（RATIFIED 2026-08-11，commit 515f94b）
    -> Gateway-v2 = execution/result plane；BLOCKER = GATEWAY_V2_PRODUCTION_EXECUTION_AND_RESULT_RETURN_NOT_WIRED
    -> GWV2-GATE-EXEC 四件套：状态机 / 三域 executor / GatewayExecutionResult envelope / evidence ingress
  - docs/governance/RM2_P2_SEQUENCING_FULL_CLOSURE.md §2
  - 前置: evidence/rm2/rm2-int-gwv2/20260811-114807/final-report.md（Gap #1 CLOSED；Gap#2/#3 因边界重分类为 GWV2-GATE-EXEC）
- 授权判定: 本卡授权实现 Gateway-v2 集成验收。本 WP 在允许路径 apps/aegistrust-gateway-go/**
  落地 GWV2-GATE-EXEC 的核心：execution/result plane（首 3 件套），独立可测、无外部密钥依赖。

## 1. 结论摘要（本 WP = Gateway-v2 执行平面专用包）
| 项 | 结果 |
|---|---|
| GatewayExecutionResult envelope（operation_id 原样贯穿，禁止重生成） | IMPLEMENTED（internal/execution/result.go）|
| 生产状态机 ACCEPTED->EXECUTING->EXECUTED/FAILED（canonical ValidateTransition） | IMPLEMENTED（internal/execution/runner.go）|
| 三域 simulated executor（OTA/DK/V2X，EXECUTION_PROVIDER=SIMULATED） | IMPLEMENTED（internal/execution/executors.go）|
| no-copy：不复制 Eligibility/Capability/Trust/Settlement 逻辑 | PASS（执行平面仅做 permit 后 execution/result，AegisTrust 从 evidence 重新开始）|
| go build ./... / go vet ./... / go test ./... | EXIT 0（全 11 包 ok，含新增 execution）|

## 2. 为什么（设计依据）
RM2_INT_GWV2_APLUS_BOUNDARY §4 列 Gateway-v2 线需补 4 项；本 WP 落地其中 3 项（状态机 /
三域 executor / GatewayExecutionResult envelope）。§5 GWV2-GATE-EXEC 要求证明：permit ->
8081 -> verify -> ACCEPTED -> production executor caller -> EXECUTED/FAILED -> result。
本 WP 建立执行平面契约与三域生产 caller 集合（StandardExecutors），evidence 一律
EXECUTION_PROVIDER=SIMULATED（§5：不得写 REAL ECU）。operation_id 贯穿用 EnforceOperationIDPassthrough
强制，禁止重生成（§4.3）。状态机用 canonical authorityprotocol.OperationState + ValidateTransition，
不新建平行状态机。

## 3. 怎么验证（正式命令 + 原始输出）
| 命令 | 结果 |
|---|---|
| go build ./... | EXIT 0（gateway-go-build.txt）|
| go vet ./... | EXIT 0（gateway-go-vet.txt）|
| go test -count=1 -v ./internal/execution/ | 8/8 PASS（gateway-go-test-execution.txt）|
| go test -count=1 ./...（全模块） | 11 包全部 ok（gateway-go-test-all.txt）|
| gofmt -l internal/execution/ | clean（gateway-gofmt.txt）|
环境: GOMODCACHE=C:\Users\29170\go-modcache-writable（离线完备缓存），GOPROXY=off。

### 8 项执行平面单测
- TestStandardExecutorsAllDomains — 三域均 EXECUTED + SIMULATED + operation passthrough + EVIDENCED 转换
- TestExecutorRejectsEmptyOperation — 空 operation_id fail-closed
- TestRunExecuted — EXECUTED 结果 + operation_id 贯穿 + provider=SIMULATED + Validate
- TestRunFailedOnExecutorError — executor 失败 -> FAILED，envelope 仍有效
- TestRunMissingExecutorFailsClosed — 缺 executor fail-closed（不伪造 EXECUTED）
- TestRunEmptyOperationIDFailsClosed — fail-closed
- TestEnforceOperationIDPassthrough — 同 id 放行 / 异 id 拒绝
- TestGatewayExecutionResultValidateTerminalRequired — 非终端状态 Validate 拒绝

## 4. 变更说明
- 改了什么（文件级）: 新增 apps/aegistrust-gateway-go/internal/execution/{result.go,runner.go,executors.go,runner_test.go,executors_test.go}
- 为什么: 落地 GWV2-GATE-EXEC 执行平面 3/4 件套，关闭 BLOCKER=...PRODUCTION_EXECUTION_AND_RESULT_RETURN_NOT_WIRED 首要缺口
- 怎么验证: 上述正式命令全 EXIT 0 + 8/8 单测 PASS（evidence 目录原始输出）

## 5. 未完成（下 WP，诚实）
- 8081 生产 operations handler 接入 execution.Run（服务层接线）— 下 WP
- AegisTrust evidence/result ingress（POST /execution-result）— 下 WP（WR 4）
- 三域 live compose CUTOVER（需真实 KERI ACTIVE + 云 OTA signer key，外部依赖，先前 BLOCKED 记录仍适用）
- RM2-INT-GWV2 全链验收仍 NOT_ACCEPTED（本 WP 为增量，非终结验收）

## 6. 硬边界合规
- 仅改允许路径 apps/aegistrust-gateway-go/**（新增 internal/execution）
- 未改迁移号、未占用 up60-62、未触碰 docs/baseline、governance/policies、evidence/archive、tasks/completed
- 未新建 hermes-verify-* 临时脚本；验证用正式 go 命令
- 本 run 唯一写入证据: evidence/rm2/rm2-int-gwv2/20260811-222002/**
