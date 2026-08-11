# RM2-INT-GWV2 — Gateway-v2 Integration Acceptance — WP2(a2-gateway) gateway cloud reporter
> run-id: evidence/rm2/rm2-int-gwv2/20260812-0015 @2026-08-12 00:15 (+08)
> 角色: backend-dev（云端后端开发）| 任务: kanban RM2-INT-GWV2 (run 75)
> 分支/HEAD: main @ 81e3750（本 WP 新增 1 提交）
> 授权: tasks/active/RM2-INT-GWV2-LAYER2.md 开发授权 = YES;
>       docs/governance/RM2_INT_GWV2_APLUS_BOUNDARY.md (RATIFIED);
>       docs/governance/RM2_INT_GWV2_DECISION_TESTKEYS.md (DECISION A);
>       team-lead RESOLUTION 2026-08-11 23:12 (remaining blockers RESOLVABLE BY WORKER);
>       team-lead OPS PROVISIONING 2026-08-12 00:06 (TEST-ONLY keys + env + enrolled gateway + Besu up)

## 0. 起点声明（开工先读）
- 权威范围: tasks/active/RM2-INT-GWV2-LAYER2.md（允许 apps/aegistrust-gateway-go/** 集成接线）
- 上一 WP 证据: evidence/rm2/rm2-int-gwv2/20260811-232456（云侧 POST /gateway/execution-result ingress, 101ba7b）
- 前置: WP2(a) 前半 8081 operations ingress -> execution.Run（00d4c4b）+ WP1 execution/result plane（9788923）
- 本 WP 目标: 关闭 (a2-gateway) —— gateway-v2 侧 POST client，把 GatewayExecutionResult 上报到云侧证据入口

## 1. 结论摘要（本 WP = gateway 侧 cloud reporter）
| 项 | 结果 |
|---|---|
| Gateway-v2 上报 GatewayExecutionResult 到云 /api/v1/gateway/execution-result | IMPLEMENTED（cloud_reporter.go）|
| AEGIS-SIGN-V1 请求签名（ECDSA P-256 + low-S 强制 + algorithm allowlist ECDSA-P256-SHA256）| PASS（签名回环验证）|
| operation_id 原样贯穿（64-hex 不变量 fail-closed 拒绝）| PASS（TestCloudReporterRejectsMalformedOpID）|
| 信封 fail-closed 校验（SIMULATED/EXECUTED/FAILED 才允许上报）| PASS（result.Validate 前置）|
| 可选项/local-only 模式（无 cloud 配置→nil reporter，网关照常运行）| PASS（TestCloudReporterLocalOnlyMode）|
| 上报接进 8081 执行路径（execute() best-effort，journal 先写）| PASS（全量 suite）|
| no-copy：不复制 Eligibility/Capability/Settlement/Transition/Trust | PASS（records-only；v2x.ApplySettlement 为 pre-existing 待 auditor）|
| gateway-go build / vet / gofmt | EXIT 0（evidence 原始输出）|
| gateway-go 全量测试（count=2）11 包 | PASS |
| cloud-api-go build（未改动，回归 sanity）| EXIT 0 |

## 2. 为什么（设计依据）
RM2_INT_GWV2_APLUS_BOUNDARY §4 第 4 项要求 Gateway-v2 在 execute 后把 GatewayExecutionResult 提交到
AegisTrust evidence/result ingress。云侧端点（101ba7b）已就绪；本 WP 补上网关侧 POST client：
以 ECDSA P-256 请求签名（X-Aegis-* 头 + canonical signing base）上报信封，云侧 GatewaySignature
中间件按其 enrolled 公钥校验（algorithm allowlist + low-S 强制 + 时间戳 freshness + nonce 反重放）。
identity（gateway/vehicle）取自已验证 permit，绝不信 body 自报。上报为 best-effort：journal 先落盘，
云侧瞬时不可用不使车辆操作失败（与云侧 advanceOfflineDKOperationEVIDENCED best-effort 对齐）。

## 3. 怎么验证（正式命令 + 原始输出）
| 命令 | 结果 |
|---|---|
| go build ./... (gateway-go) | EXIT 0（gateway-go-build.txt）|
| go vet ./... | EXIT 0（gateway-go-vet.txt）|
| gofmt -l（4 文件）| clean（gateway-gofmt.txt）|
| go test ./internal/service/ -run TestCloudReporter -v | 3/3 PASS（gateway-cloud-reporter-test.txt）|
| go test ./... -count=2 (gateway-go) | 11 包 ALL PASS（gateway-go-test-all.txt）|
| go build ./... (cloud-api-go) | EXIT 0（回归 sanity）|
环境: GOMODCACHE=C:\Users\29170\go\pkg\mod-clean-gwv2, GOPROXY=off（离线完备）
签名: 新增 TestCloudReporterSignsAndPosts 用严格 low-S 验证器镜像云侧中间件，证明上报签名可被云接受

## 4. 变更说明
- 改了什么（文件级）:
  - apps/aegistrust-gateway-go/internal/config/config.go（+2 可选字段 CloudBaseURL/ExecutionSignerKeyPath,
    读 AEGIS_CLOUD_BASE_URL / AEGIS_GATEWAY_EXECUTION_SIGNER_PRIVATE_KEY_PATH）
  - apps/aegistrust-gateway-go/internal/service/cloud_reporter.go（新增）: GatewayCloudReporter,
    NewCloudReporter/Report/loadECPrivateKeyFile/requestSigningBase/signLowS
  - apps/aegistrust-gateway-go/internal/service/service.go（wire）: Gateway.reporter 字段;
    New/NewWithAuthorityDependencies 初始化 reporter; execute() 上报 best-effort
  - apps/aegistrust-gateway-go/internal/service/cloud_reporter_test.go（新增）: 3 测试
- 为什么: 关闭 (a2-gateway)，使完整 Layer 2 链 Operation->AuthorizeTyped->Gateway-v2:8081->execution->
  GatewayExecutionResult->POST /execution-result->evidence event->EVIDENCED 的车辆侧上报闭环可达
- 怎么验证: 上表正式命令全 EXIT 0 + 测试 PASS（evidence 原始输出）

## 5. 硬边界合规
- 仅改允许路径 apps/aegistrust-gateway-go/**（build 修复 + 集成接线）
- 未改迁移号、未占 up60-62/90-99、未碰 docs/baseline、governance/policies、evidence/archive、tasks/completed
- 未新建 hermes-verify-* 临时脚本；验证用正式 go test/build/vet/gofmt
- no-copy: 本 WP 只加 records-only 上报客户端；pre-existing internal/v2x/v2x.go ApplySettlement (fb42230)
  待 auditor 依 A+ no-copy 裁决（c3）——不属本 WP 增量
- 未把 Eligibility/Capability/Trust/Settlement 复制到 gateway-v2（no-copy.txt）

## 6. 未完成（诚实，下 WP / 已交团队）
- (b) 三域 live compose CUTOVER（OTA/DK/V2X 经 gateway-v2 8081 到云 EVIDENCED）: 需 bring-up 全栈 +
  校验 enrolled 公钥匹配 gwv2_exec_result_signer_test.pem 公钥 + 驱动 permit 下发（下 WP 执行）
- (a2-gateway) 配置接线: 网关需被授予 AEGIS_CLOUD_BASE_URL + signer key 挂载（compose 层，见工作栈）
- (c3) whole-gateway no-copy PASS: pre-existing internal/v2x ApplySettlement 待 auditor 裁决