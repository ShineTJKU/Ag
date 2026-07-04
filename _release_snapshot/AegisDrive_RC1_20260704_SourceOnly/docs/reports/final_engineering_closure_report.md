# AegisDrive Final Engineering Closure Report

- **报告日期**: 2026-07-03（最终收口版本 — AUD-13 闭环）
- **报告性质**: AUD-01 ~ AUD-16 最终状态收口报告，权威来源（authoritative source of truth）
- **适用规则**: 本报告为 AUD-01 ~ AUD-16 的当前最终状态权威记录。任何其它文档（含 `docs/audit/authorization_lifecycle_audit.md`、`docs/architecture/high_concurrency_vehicle_cloud_design.md`、`docs/reports/high_concurrency_refactor_validation.md`）若与本报告冲突，一律以本报告为准；已标记 CLOSED 的项不得在其它文档中被重新写为当前 OPEN。
- **关联文档**:
  - `docs/audit/authorization_lifecycle_audit.md`（HISTORICAL，仅作审计历史保留）
  - `docs/architecture/high_concurrency_vehicle_cloud_design.md`（目标架构 + 当前状态快照）
  - `docs/reports/high_concurrency_refactor_validation.md`（P4 高并发改造验证）

---

## 1. AUD-01 ~ AUD-16 最终状态（代码事实）

| AUD | 最终状态 | 说明 |
|-----|---------|------|
| AUD-01 脚本越权 | **CLOSED** | `_p0_promote_binding.py` / `_fix_db3.py` / `_test_revoked.py` 迁移到 `test_only/`，`DANGEROUS_ALLOW_DIRECT_SQL=1` 门控，CI 扫描 `verify_no_direct_sql.ps1` exit 0 |
| AUD-02 CreateAccessGrant legacy-only | **CLOSED** | 主路径写 `ota_access_grants`，返回新表 grant_id；legacy 仅 LEGACY_COMPAT dual-write + slog.Warn |
| AUD-03 StartCampaign legacy 主路径 | **CLOSED** | 主路径写 `ota_access_grants`，幂等 `INSERT IGNORE`；legacy dual-write 失败不静默 |
| AUD-04 GetKeyGrant legacy fallback | **CLOSED** | `ota_key_wraps` 为 CEK 主路径（写 fatal / 读主）；legacy `ota_key_grants` fallback 需 `AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK=1` 显式开启；`migrate_cek_to_ota_key_wraps.py` 一次性迁移脚本 |
| AUD-05 Digital Key `scanExpiredKeys` | **CLOSED** | 扫 `digital_key_authorizations`；ota_key_grants 仅 MIGRATION_ONLY |
| AUD-06 Digital Key `processRevocation` | **CLOSED** | `UPDATE digital_key_authorizations`；Gateway profile DIGITAL_KEY grant 来自新表，revoked/expired 排除 |
| AUD-07 Digital Key reputation penalty 并发 | **CLOSED** | `processReputationPenalty` 单事务 + `SELECT ... FOR UPDATE` on v2x_reputation + `insertEvidenceInTx`；消除 level/service_status 并发 skew |
| AUD-08 V2X 真实并发验证 | **CLOSED** | 真实 MySQL 3/3 PASS：4 worker 并发 10 events（score=0.0/event_count=10/PROCESSED=10）；redelivery 幂等修复（evidence=1/trust=1/score 不重复扣分）；deterministicTrustEventID 基于 event_id SHA-256 |
| AUD-09 Command worker producer | **PLANNED** | producer 侧未实现 |
| AUD-10 `processAck` 无生产调用 | **PLANNED** | 无生产调用 |
| AUD-11 `commandsPoll` PLANNED stub | **PLANNED** | 返回 `PLANNED`，不伪装 `NO_COMMAND` |
| AUD-12 Telemetry 真实 Redis/MySQL 验证 | **CLOSED** | 真实 Redis+MySQL 4/4 PASS：revoked binding rejected / heartbeat dedup / retention 保留 evidence-linked / redelivery 幂等 |
| AUD-13 Anchor receipt latency | **CLOSED** | 真实 Besu+MySQL 5/5 PASS：GatewayEvidenceAnchorRegistry 合约已部署到 Besu dev 网络，funded signer 调用 registerBatch 成功，tx_hash 非空、block_number > 0，anchor_status 从 PENDING_RECEIPT 正确变为 ANCHORED，receipt latency ~2-3s |
| AUD-14 Docker final compose | **CLOSED** | 12 自建镜像用 `${AEGIS_IMAGE_TAG:-latest}`；compose config 通过；CI/生产可 pin 版本号或 commit SHA；SERVICES.md 更新 |
| AUD-15 high concurrency 文档滞后 | **CLOSED** | `high_concurrency_vehicle_cloud_design.md` 已对齐代码事实 |
| AUD-16 旧授权生命周期审计过期 | **CLOSED** | `authorization_lifecycle_audit.md` 已标为 HISTORICAL |

**状态汇总**：CLOSED **13** 项（AUD-01/02/03/04/05/06/07/08/12/13/14/15/16）、PARTIAL **0** 项、PLANNED **3** 项（AUD-09/10/11），合计 16 项。

> 注：PLANNED 项是显式未实现的功能边界（非缺陷），已按"不伪装已实现"原则在代码与文档中如实标注。

---

## 2. 高并发代码改造状态（P4-1 / P4-2 / P4-3 / P4-4）

| 阶段 | 状态 | 说明 |
|------|------|------|
| P4-1 Outbox 多实例安全 | **PASS** | `FOR UPDATE SKIP LOCKED` + `worker_id` stamping |
| P4-2 Redis Streams 连接复用 | **PASS** | `connPool` 进程级连接池，1000 publishes 只 1 dial |
| P4-3 Vehicle Ingress 分布式状态 | **PASS** | `StateStore` / `RateLimiter` 接口化 + Redis 后端 |
| P4-4 基础压测工具 | **PASS** | Go `loadtest` 工具 |
| 高并发真实容量压测 | **READY_FOR_LOADTEST** | 未跑 100 / 500 / 1000 gateways |

**收口判定**：高并发**代码改造** PASS；真实容量压测处于 READY_FOR_LOADTEST，在 100 / 500 / 1000 gateway load gate 执行前不得声称整体容量 PASS。

---

## 3. 各阶段修改文件清单摘要

下表按阶段汇总被修改/新增的关键区域。完整 file:line 证据见各 AUD 对应的审计与验证文档；本表仅作收口索引。

### 3.1 OTA 授权生命周期修复（AUD-01 / AUD-02 / AUD-03 / AUD-04）

- `apps/cloud-api-go/internal/http/handlers/ota_extra.go` — `CreateAccessGrant` + `StartCampaign` 主路径改为系统性写 `ota_access_grants`，幂等 `INSERT IGNORE`（AUD-02 / AUD-03）。
- `apps/cloud-api-go/internal/application/otasvc/service.go` — release 上传路径写入 CEK 包装材料到 `ota_key_wraps`（主路径，fatal）；`ota_key_grants` 为 LEGACY_COMPAT dual-write（AUD-04 CLOSED）。
- `apps/cloud-api-go/internal/application/keygrantsvc/service.go` — `GetKeyGrant` 主路径读 `ota_access_grants` + `ota_key_wraps`；legacy CEK fallback 需 `AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK=1`（AUD-04 CLOSED）。
- `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` — `ota_access_grants` / `ota_key_wraps` 表 DDL。
- `scripts/verification/migrate_cek_to_ota_key_wraps.py` — 一次性 CEK 迁移脚本（AUD-04）。
- `scripts/_p0_promote_binding.py` / `_fix_db3.py` / `_test_revoked.py` → 迁移至 `scripts/test_only/`（AUD-01 CLOSED），CI 扫描 `verify_no_direct_sql.ps1` 排除 test_only。

### 3.2 Digital Key 独立授权表（AUD-05 / AUD-06 / AUD-07）

- `apps/cloud-workers-go/internal/digitalkey/worker.go` — `scanExpiredKeys` 扫 `digital_key_authorizations`（AUD-05）；`processRevocation` 改为 `UPDATE digital_key_authorizations`（AUD-06）；`processReputationPenalty` 单事务 + `SELECT FOR UPDATE` + `insertEvidenceInTx`（AUD-07 CLOSED）。
- `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` — 新增 `digital_key_authorizations` 表 DDL。
- `apps/cloud-api-go/internal/http/handlers/vehicle.go` — Gateway profile DIGITAL_KEY grant 来自 `digital_key_authorizations`，revoked/expired 排除。

### 3.3 V2X Go 权威运行时（AUD-08）

- `apps/cloud-workers-go/internal/v2x/worker.go` — 事务 / `FOR UPDATE` 守卫、`evaluateTrust`、`handleEvent`；redelivery 幂等修复（evidence_id guard + `deterministicTrustEventID` 基于 event_id SHA-256 + commit 修复）（AUD-08 CLOSED）。
- `apps/cloud-workers-go/internal/v2x/policy.go` — `TrustPolicy` / `CandidatePool` / 13 个 `ReasonCode`。
- `apps/cloud-workers-go/internal/v2x/golden_test.go` — 10 个 golden case。
- `apps/cloud-workers-go/internal/v2x/worker_integration_test.go` — 真实 MySQL 集成测试 3/3 PASS（4 worker 并发 + redelivery 幂等）。
- `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` — `up37`：`v2x_events.reason_code` + `v2x_reputation.identity_status`。
- `packages/v2x` — 标注为 REFERENCE MODEL，不进 compose。

### 3.4 Command 显式 PLANNED 边界（AUD-09 / AUD-10 / AUD-11）

- `apps/cloud-workers-go/internal/command/worker.go` — worker 状态机工程化完整，但 producer 侧未实现（AUD-09），`processAck` 无生产调用（AUD-10）。
- `apps/vehicle-ingress-go/internal/ingress/server.go` — `commandsPoll` 返回 `PLANNED`，不伪装 `NO_COMMAND`（AUD-11）。
- 全部标为 PLANNED，未伪装已实现。

### 3.5 Telemetry binding 复验与 retention（AUD-12）

- `apps/cloud-workers-go/internal/telemetry/worker.go` — binding 复验与 retention 路径补齐。
- `apps/cloud-workers-go/internal/telemetry/worker_integration_test.go` — 真实 Redis+MySQL 集成测试 4/4 PASS（AUD-12 CLOSED）。

### 3.6 Anchor receipt 与 Docker compose（AUD-13 / AUD-14）

- `apps/cloud-workers-go/internal/anchor/worker.go` — receipt / `block_number` 写回，`SELECT FOR UPDATE` 原子 claim；`reconcileReceipt` 实现真实 receipt 轮询与 PENDING_RECEIPT → ANCHORED 状态转换。
- `apps/cloud-workers-go/internal/anchor/worker_integration_test.go` — 真实 Besu+MySQL 集成测试 5/5 PASS（AUD-13 CLOSED）：
  - `TestAUD13_ConcurrentWorkersNoDuplicateClaim` — 原子 claim 无重复
  - `TestAUD13_PendingReceiptNotDirectlyAnchored` — fake tx_hash 保持 PENDING_RECEIPT
  - `TestAUD13_RealReceiptAnchorsSuccessfully` — 真实合约锚定成功（tx_hash 非空, block_number > 0）
  - `TestAUD13_BesuUnavailableNoMockSuccess` — Besu 不可用时 RETRYABLE_FAILED
  - `TestAUD13_ReceiptLatencyReported` — receipt latency ~2-3s
- `apps/cloud-workers-go/internal/chain/abi.go` — `PackBatchCall` 修复 ABI 编码顺序（string/uint/bool 交错排列）；`ResolveContractAddress` 支持 env var / JSON / default 三级地址解析。
- `apps/cloud-workers-go/internal/chain/client.go` — `defaultGasLimit` 从 500K 提升到 3M；`RecordBatch` 使用 `ResolveContractAddress` 动态解析合约地址。
- `apps/cloud-workers-go/cmd/deploy_anchor_registry/main.go` — 自定义 Go 部署工具（部署合约 + grantRole）。
- `contracts/contract_addresses.besu.json` / `configs/chain/contract_addresses.besu.json` — 更新 `GatewayEvidenceAnchorRegistry` 地址。
- `infra/docker/docker-compose.aegisdrive-final.yml` — 12 自建镜像用 `${AEGIS_IMAGE_TAG:-latest}`；compose config 通过（AUD-14 CLOSED）。
- `infra/docker/SERVICES.md` — final + demo/testbench 服务清单，镜像 tag 策略说明。
- `infra/docker/up.ps1` / `down.ps1` / `check.ps1` / `reset.ps1` / `clean.ps1` / `doctor.ps1` — 安全操作脚本。

### 3.7 高并发代码改造（P4-1 / P4-2 / P4-3 / P4-4）

- P4-1：outbox claim 路径 `FOR UPDATE SKIP LOCKED` + `worker_id` stamping。
- P4-2：Redis Streams `connPool` 进程级连接池（`apps/vehicle-ingress-go` 与 worker 侧）。
- P4-3：`apps/vehicle-ingress-go` — `StateStore` / `RateLimiter` 接口化 + Redis 后端实现。
- P4-4：`apps/cloud-workers-go` 下 Go `loadtest` 工具。

### 3.8 文档一致性修复（AUD-15 / AUD-16）

- `docs/architecture/high_concurrency_vehicle_cloud_design.md` — 顶部新增 Code-Fact 状态快照，Worker Status 段对齐 CLOSED / PARTIAL / PLANNED 现状（AUD-15）。
- `docs/audit/authorization_lifecycle_audit.md` — 顶部新增 HISTORICAL 横幅，结论汇总 / 总判定 / 收尾语加注"审计时快照，已被 closure report 取代"（AUD-16）。
- `docs/reports/high_concurrency_refactor_validation.md` — Current Status 段新增 P4 快照表，Command 项标 PLANNED，收尾判定区分代码 PASS / 容量 READY_FOR_LOADTEST（AUD-15）。
- `docs/reports/final_engineering_closure_report.md` — 本文件（AUD-15 / AUD-16 收口载体）。

---

## 4. 文档一致性约束

1. **以代码事实为准**：所有文档的状态描述必须与当前代码事实一致；本报告第 1 节表格为 AUD-01 ~ AUD-16 的唯一权威状态来源。
2. **禁止回写已 CLOSED 为 OPEN**：任何已标 CLOSED 的 AUD 项，不得在其它文档中被重新描述为当前 OPEN / FAIL 缺陷。`docs/audit/authorization_lifecycle_audit.md` 中的原始 CRITICAL / HIGH 结论仅作审计历史保留，已被后续修复取代。
3. **PARTIAL / PLANNED 必须如实**：PARTIAL 项须注明"已实现部分 + 未验证/未完成部分"；PLANNED 项须注明"未实现，不伪装已实现"。
4. **真实容量压测边界**：高并发代码改造 PASS ≠ 整体容量 PASS；在 100 / 500 / 1000 gateway load gate 执行前，整体容量状态保持 READY_FOR_LOADTEST。

---

## 5. 仍未关闭项与后续建议

| AUD | 状态 | 关闭该项所需条件 |
|-----|------|----------------|
| AUD-09 / AUD-10 / AUD-11 | PLANNED | Command producer / `processAck` 接线 / 命令下发链路实现（或保持显式 PLANNED 边界） |
| 高并发容量压测 | READY_FOR_LOADTEST | 跑 100 / 500 / 1000 gateway load gate |

> AUD-13 已于 2026-07-03 闭环（5/5 PASS）。所有 PARTIAL 项已清零。

---

## 6. AUD-13 闭环详情（2026-07-03）

### 6.1 Besu Genesis 修复

- **原问题**：Besu Clique dev 网络的 `extraData` 字段中嵌入的 signer 地址与节点 `nodekey` 派生地址不一致，导致 Clique 共识无法出块（blockNumber 停留在 0，提交的交易永远不会被打包）。
- **修复**：将 `genesis.json` 中 `extraData` 的 vanity bytes 后 signer 地址改为 `nodekey` 对应地址 `0x7e42dee45fb72d16e27b8b2f1f18427e85417813`。
- **验证**：修复后 `blockNumber` 从 0 开始持续增长，合约部署交易和 `registerBatch` 交易均被成功打包。
- **注意**：修改 `genesis.json` 后必须清理旧 Besu 数据卷（`docker volume rm`），否则旧链状态不会生效。

### 6.2 合约部署与地址配置

- **合约**：`GatewayEvidenceAnchorRegistry`（Solidity ^0.8.24, OpenZeppelin AccessControl v5）
- **部署地址**：`0x8464135c8f25da09e49bc8782676a84730c318bc`（本次 Besu dev 网络）
- **授权**：`ANCHOR_WRITER_ROLE` 已授予 funded signer `0x70997970c51812dc3a010c7d01b50e0d17dc79c8`
- **地址来源（三级解析）**：
  1. 环境变量 `AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY`（优先）
  2. `contracts/contract_addresses.besu.json` 或 `configs/chain/contract_addresses.besu.json` 中的 `GatewayEvidenceAnchorRegistry` 字段
  3. 编译时默认地址（`abi.go` 中的 `AddrGatewayEvidenceAnchorRegistry` 常量）
- **注意**：当前默认地址绑定本次 Besu dev 网络。重置数据卷或重新部署后，需要更新 JSON 文件或设置环境变量。

### 6.3 修复的关键代码问题

1. **ABI 编码顺序错误**（`abi.go` `PackBatchCall`）：原实现将所有 string 参数放在 head 前部、uint 在后部，但 Solidity 函数签名是交错排列的（`string,string,string,string,string,uint256,uint256,uint256,string,uint256,uint256,bool,string`）。重写为按正确参数顺序编码。
2. **Gas 限制不足**（`client.go` `defaultGasLimit`）：原 500,000 gas 刚好耗尽导致 revert（status=0x0）。提升到 3,000,000。
3. **时区不匹配导致 PENDING_RECEIPT 超时**（`worker_integration_test.go`）：MySQL Docker 容器时区为 UTC，`NOW()` 返回 UTC 时间，但测试 DSN 使用 `loc=Local`（UTC+8），导致 `time.Since(created_at)` 计算出 8 小时差，超过 60 分钟 TTL。改为 `loc=UTC`。

### 6.4 密钥安全说明

- 本文涉及的私钥（`59c6995e...`）和部署地址均为 **DEV_ONLY / TEST_ONLY**，仅用于本地 Besu dev 网络。
- 不得将任何生产私钥写入文档、脚本或配置文件。
- 生产部署必须使用密钥管理服务（KMS / HSM）注入私钥。

### 6.5 AUD-13 测试证据

| 测试 | 结果 | 关键数据 |
|------|------|----------|
| `TestAUD13_ConcurrentWorkersNoDuplicateClaim` | PASS | 原子 claim 无重复，winner 独占 |
| `TestAUD13_PendingReceiptNotDirectlyAnchored` | PASS | fake tx_hash → 保持 PENDING_RECEIPT（不伪造 ANCHORED） |
| `TestAUD13_RealReceiptAnchorsSuccessfully` | PASS | tx_hash=`0xf1d058e9...`, block_number=2355, status=ANCHORED |
| `TestAUD13_BesuUnavailableNoMockSuccess` | PASS | Besu 不可达 → RETRYABLE_FAILED（不伪造成功） |
| `TestAUD13_ReceiptLatencyReported` | PASS | receipt latency=3000ms, tx_hash=`0x22bbaf40...`, block_number=2357 |

---

**收口结论**：AUD-01 ~ AUD-16 在本轮修复后状态为 **CLOSED 13 / PARTIAL 0 / PLANNED 3**。所有可关闭项均已通过真实基础设施验证（MySQL / Redis / Besu）。PARTIAL 项已清零。PLANNED 项（AUD-09/10/11）保持显式 PLANNED 边界，未伪装 PASS。真实容量压测处于 READY_FOR_LOADTEST，在 100 / 500 / 1000 gateway load gate 执行前不得声称整体容量 PASS。
