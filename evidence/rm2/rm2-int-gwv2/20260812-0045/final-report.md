# RM2-INT-GWV2 — Gateway-v2 Integration — WP2(b) live CUTOVER attempt + blocker analysis
> run-id: evidence/rm2/rm2-int-gwv2/20260812-0045 @2026-08-12 00:45 (+08)
> 角色: backend-dev | 任务: kanban RM2-INT-GWV2 (run 75)
> 分支/HEAD: main @ eed3124（本 run 累计 3 提交: 81e3750 代码 / ba121f2 证据 / eed3124 Dockerfile fix）
> 授权: tasks/active/RM2-INT-GWV2-LAYER2.md + RM2_INT_GWV2_APLUS_BOUNDARY + DECISION_TESTKEYS + team-lead RESOLUTION 23:12 + OPS PROVISIONING 00:06

## 0. 起点声明
- 本 WP 目标: (b) 三域 live compose CUTOVER。前置 (a2-gateway) 已交付（commit 81e3750, evidence 20260812-0015）。
- 环境: team-lead 已 provision TEST-ONLY keys(configs/keys/*.pem) + env(platform.local.env) + enrolled gateway
  GATEWAY_V2_TEST_001 + Besu p07 QBFT v4 链已 up（4 validators + rpc healthy）

## 1. 本 WP 完成（确定性、已有产出）
| 项 | 结果 |
|---|---|
| gateway-v2 compose 服务接线 (AEGIS_CLOUD_BASE_URL + signer key path + keys mount) | 完成（工作树 infra/docker/compose, compose config EXIT 0）|
| cloud-api compose keys mount | 完成（工作树 compose）|
| Dockerfile.gateway-v2 go mod download 代理透传修复 | 完成+COMMIT eed3124 |
| aegisdrive-gateway-v2:latest 重建（含新增 cloud reporter 代码）| EXIT 0（gateway-image-build.txt）|
| compose 语法校验 | EXIT 0（compose-config.txt）|
| 注: compose 文件同时含 cloud-projection-worker(RM2-11) 未提交工作树变更，为避免混合治理意图，本 run 未整体提交 compose（交由对应 task/team-lead 处理）| 记录 |

## 2. 三域 live CUTOVER BLOCKED（诚实，fail-closed，不伪造 PASS）
三域 live CUTOVER 无法在本环境完成。阻塞根因（按依赖链）:
  (B1) cloud-api 生产镜像无法构建 —— apps/cloud-api-go/Dockerfile 有 PRE-EXISTING 缺陷:
       go.mod 声明 `replace aegisdrive/authorityprotocol => ../../packages/authorityprotocol` 与
       `replace aegisdrive/canonical => ../../packages/canonical`，但 Dockerfile 只有 `COPY . .`（构建上下文
       = apps/cloud-api-go 本目录），未用 `--build-context authorityprotocol/canonical`（gateway-v2 的
       Dockerfile.gateway-v2 用了 `--build-context`，因此能成功；cloud-api 的没有）。
       实测 docker build apps/cloud-api-go → `RUN go mod download: reading /packages/authorityprotocol/go.mod:
       no such file or directory` 即失败。故 cloud-api 生产镜像无法在任何环境重建。
       这使 gateway 上报至 POST /api/v1/gateway/execution-result (commit 101ba7b) 的云端依赖不可用。
  (B2) 修复 (B1) 需修改 apps/cloud-api-go/Dockerfile —— 超出本任务允许路径（允许只有
       cloud-api-go/internal/http/handlers/** + router.go 作 gateway-v2 对接；Dockerfile 不在内）。
       需 governance 授权扩容范围或 team-lead 处理。
  (B3) 即便 cloud-api 可重建，仍有: g2 需 enrolled gateway_identities.public_key_pem == gwv2_exec_result_signer_test.pem
       公钥（中间件按 enrolled 公钥验签）；KERI ACTIVE 控制态未 seed；e2e 脚本未建。这些是 CUTOVER 的后续依赖，
       在 (B1/B2) 解除前无法真实推进。

## 3. 已交付且 commit 的（本 run）
   commit 81e3750  feat(aegistrust-gateway-go): Gateway-v2 cloud execution-result reporter (a2)
            —— 网关侧上报客户端（AEGIS-SIGN-V1 签名，low-S 强制、algorithm allowlist、operation_id 64-hex
              fail-closed）; 测试 3/3 PASS + 全量 11 包 PASS（count=2）+ build/vet/gofmt EXIT 0
   commit ba121f2  docs(evidence): 20260812-0015 证据七件套
   commit eed3124  chore(Dockerfile.gateway-v2): go mod download 代理透传
   （另 gateway-v2 镜像已重建确认含新代码）

## 4. 遵守边界
   - 未改 apps/cloud-api-go/Dockerfile（超范围，已 revert）
   - 未改迁移号、未占 up60-62/90-99、未碰 docs/baseline / governance/policies / evidence/archive / tasks/completed
   - 未伪造 CUTOVER PASS；未新建 hermes-verify-* 临时脚本
   - gateway-v2 no-copy 保持: 本 WP 增量 records-only；pre-existing internal/v2x ApplySettlement(fb42230) 待 auditor (c3)

## 5. 建议（给治理/团队）
   - 授权扩容: 允许修改 apps/cloud-api-go/Dockerfile（加 --build-context authorityprotocol/canonical +
     proxy 透传，参照 Dockerfile.gateway-v2），或由 team-lead 生成带 POST /execution-result 的 cloud-api 镜像，
     才能解除 (B1/B2) 的 CUTOVER 阻塞。
   - 之后继续: 三域 live CUTOVER（gateway 身份 enrolled 公钥匹配签名 key + KERI ACTIVE seed + e2e 脚本 +
     Operation->AuthorizeTyped->gwv2->execution->POST result->EVIDENCED）