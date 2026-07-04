# AegisDrive 最终验收与冻结报告

- **报告日期**: 2026-07-03
- **报告性质**: P0/P1 修复后的最终验收与冻结建议（PARTIAL PASS）
- **总体判定**: ⚠️ **PARTIAL PASS**（非 FULL PASS）
- **权威状态来源**: `docs/reports/final_engineering_closure_report.md`（AUD-01 ~ AUD-16 唯一权威状态记录）

---

## 1. 验收范围

本报告覆盖 AegisDrive 在 P0/P1 修复阶段后的整体验收状态，包括：
- Docker final 栈健康状态
- Besu dev 网络出块与合约部署
- AUD-13 集成测试（真实 receipt 锚定）
- Enrollment / Evidence Anchor E2E
- OTA Gateway E2E
- Console Web npm integrity
- Git 元数据状态
- scripts scanner（直接 SQL 修补脚本门控）
- 高并发代码改造与真实容量压测边界

---

## 2. P0 修复结果

### 2.1 Besu final volume / genesis mismatch

- **问题**: final 栈 Besu RPC 容器因 `genesis.json` 中 Clique `extraData` signer 与 `nodekey` 派生地址不一致，无法出块。
- **修复**:
  1. 备份 Besu 数据卷。
  2. 重建卷，使用修正后的 `genesis.json` 重新初始化 Besu。
  3. 验证 `blockNumber` 持续增长。
  4. 重新部署全部 10 个合约（`cmd/deploy_all`）。
  5. 更新 `contract_addresses.besu.json` 与编译时常量（`contracts.go` / `abi.go`）。
- **结论**: ✅ P0 修复通过，Besu 出块正常。

### 2.2 合约重新部署

- 部署工具: `apps/cloud-workers-go/cmd/deploy_all/main.go`（Go 原生 RLP + EIP-155 签，无 Hardhat/npm 依赖）。
- 部署合约: EntityIdentityRegistry / FirmwareReleaseRegistry / OtaAccessGrantRegistry / DigitalKeyRegistry / DigitalKeyAccessEvidenceRegistry / V2XTrustRegistry / V2XEventEvidenceRegistry / GatewayEvidenceAnchorRegistry / AuthorizationAuditRegistry / EventAuditLog。
- 角色授予: ANCHOR_WRITER_ROLE × 5、OTA_PUBLISHER_ROLE × 1、GOVERNANCE_ROLE × 4。
- 结论: ✅ 全部 10 个合约 + 10 个角色授予交易上链成功。

---

## 3. AUD-13 集成测试结果

AUD-13（Anchor receipt latency）在合约重新部署后全部通过：

| 测试 | 结果 | 关键数据 |
|------|------|----------|
| `TestAUD13_ConcurrentWorkersNoDuplicateClaim` | PASS | 原子 claim 无重复 |
| `TestAUD13_PendingReceiptNotDirectlyAnchored` | PASS | fake tx_hash 保持 PENDING_RECEIPT |
| `TestAUD13_RealReceiptAnchorsSuccessfully` | PASS | tx_hash 非空, block_number > 0 |
| `TestAUD13_BesuUnavailableNoMockSuccess` | PASS | Besu 不可达 → RETRYABLE_FAILED |
| `TestAUD13_ReceiptLatencyReported` | PASS | receipt latency ~2-3s |

**结论**: ✅ AUD-13 CLOSED（5/5 PASS）。

---

## 4. E2E 验证情况

### 4.1 Enrollment E2E

- **结果**: ✅ PASS
- 验证: vehicle/gateway enrollment → outbox 提交 → 链上锚定 → binding PENDING_CHAIN → ACTIVE。

### 4.2 Evidence Anchor E2E

- **结果**: ✅ PASS
- 验证: evidence_events → evidence_batches → anchor-worker → ANCHORED，tx_hash + block_number 非空。

### 4.3 OTA Gateway E2E

- **结果**: ❌ NOT PASSED
- `verify_ota_e2e.py` 仍未真实 exit 0。
- 阻塞原因: Gateway profile 指纹不匹配（本地 profile.json 与云端 enrollment 时计算的 fingerprint 不一致），导致 `binding_active=false`，Gateway 无法进入 OTA 主链。
- 后续: 见第 7 节专项 1。

---

## 5. Docker 清理与 final 栈状态

### 5.1 ORPHAN 清理

- 删除 10 个 ORPHAN 容器、1 个 ORPHAN 网络、2 个 audit 临时容器。
- 清理后核查: 已无 ORPHAN 容器与网络。
- 保留: 全部 final 栈容器、网络、卷。

### 5.2 final 栈健康状态

| 容器 | 状态 |
|------|------|
| aegisdrive-cloud-api | Up (healthy) |
| aegisdrive-besu-rpc | Up (healthy) |
| aegisdrive-mysql | Up (healthy) |
| aegisdrive-redis | Up (healthy) |
| aegisdrive-minio | Up (healthy) |
| aegisdrive-vehicle-ingress | Up (healthy) |
| aegisdrive-gateway-cpp | Up |
| aegisdrive-console-web | Up |
| 全部 cloud workers | Up |

---

## 6. 高并发状态

| 项 | 状态 | 说明 |
|----|------|------|
| P4-1 Outbox 多实例安全 | PASS | `FOR UPDATE SKIP LOCKED` + `worker_id` |
| P4-2 Redis Streams 连接复用 | PASS | `connPool` 进程级连接池 |
| P4-3 Vehicle Ingress 分布式状态 | PASS | `StateStore` / `RateLimiter` Redis 后端 |
| P4-4 基础压测工具 | PASS | Go `loadtest` 工具 |
| 真实容量压测 | **READY_FOR_LOADTEST** | 未跑 100 / 500 / 1000 gateways |

**判定**: 高并发**代码改造** PASS；真实容量压测处于 READY_FOR_LOADTEST，在 100 / 500 / 1000 gateway load gate 执行前不得声称整体容量 PASS。

---

## 7. 未通过项与专项计划

### 未通过项

| 项 | 原因 |
|----|------|
| OTA Gateway E2E | `verify_ota_e2e.py` 未真实 exit 0（profile 指纹不匹配） |
| Git release tag | Git 元数据损坏，无法打 release tag |
| 真实容量压测 | 100 / 500 / 1000 gateways 未跑 |

### 专项 1: OTA Gateway E2E 完整跑通

- **目标**: `verify_ota_e2e.py` 必须真实 exit 0。
- **要求**: 使用全新 vehicle_id / gateway_id / public_key，避免历史 public_key conflict。
- **验证点**:
  1. Gateway 独立实例启动成功，端口可达。
  2. Gateway profile 获取成功。
  3. OTA grant 可见。
  4. manifest / chunk / key grant 下载成功。
  5. Gateway install 成功。
  6. runtime/evidence/install 文件生成。
  7. INSTALL_SUCCESS 落库。
  8. evidence_events 入库。
  9. evidence_batches ANCHORED。
  10. tx_hash + block_number 非空。

### 专项 2: Release clean snapshot

- **目标**: 在 Git 损坏无法打 tag 的情况下，先做 clean snapshot。
- **要求**:
  1. 不伪造 Git 历史。
  2. 生成 `AegisDrive_RC1_YYYYMMDD_SourceOnly`。
  3. 排除 .git、node_modules、dist、build、runtime data、volume dump、logs、secrets。
  4. 生成 `MANIFEST.txt` 和 `SHA256SUMS.txt`。
  5. 写明当前 Git metadata BROKEN，不能 release tag。

---

## 8. 冻结建议

1. **总体判定保持 PARTIAL PASS**，不得在专项 1 / 专项 2 完成前升级为 FULL PASS。
2. **Git 元数据损坏需在报告中如实记录**，禁止伪造 Git 历史或强行打 release tag。
3. **真实容量压测边界**必须明确区分"高并发代码改造 PASS"与"真实容量 READY_FOR_LOADTEST"。
4. **AUD-09 / 10 / 11 保持 PLANNED**，不伪装 PASS。
5. 专项 1 完成后，OTA Gateway E2E 可解锁；专项 2 完成后，可输出 RC1 source snapshot。

---

## 9. AUD 状态汇总（AUD-01 ~ AUD-16）

> 本节为 AUD-01 ~ AUD-16 完整状态汇总，权威来源为 `docs/reports/final_engineering_closure_report.md`。
> 不得只统计本轮涉及的 AUD 项；必须统计完整 AUD-01 ~ AUD-16。

| AUD | 状态 | 说明 |
|-----|------|------|
| AUD-01 脚本越权 | **CLOSED** | 直接 SQL 脚本迁移 test_only，CI 扫描 exit 0 |
| AUD-02 CreateAccessGrant legacy-only | **CLOSED** | 主路径写 ota_access_grants |
| AUD-03 StartCampaign legacy 主路径 | **CLOSED** | 主路径 + 幂等 INSERT IGNORE |
| AUD-04 GetKeyGrant legacy fallback | **CLOSED** | ota_key_wraps 主路径，legacy fallback 显式开启 |
| AUD-05 Digital Key scanExpiredKeys | **CLOSED** | 扫 digital_key_authorizations |
| AUD-06 Digital Key processRevocation | **CLOSED** | UPDATE digital_key_authorizations |
| AUD-07 Digital Key reputation penalty 并发 | **CLOSED** | 单事务 + SELECT FOR UPDATE |
| AUD-08 V2X 真实并发验证 | **CLOSED** | 真实 MySQL 3/3 PASS |
| AUD-09 Command worker producer | **PLANNED** | producer 侧未实现（不伪装 PASS） |
| AUD-10 processAck 无生产调用 | **PLANNED** | 无生产调用（不伪装 PASS） |
| AUD-11 commandsPoll PLANNED stub | **PLANNED** | 返回 PLANNED，不伪装 NO_COMMAND |
| AUD-12 Telemetry 真实 Redis/MySQL 验证 | **CLOSED** | 真实 Redis+MySQL 4/4 PASS |
| AUD-13 Anchor receipt latency | **CLOSED** | 真实 Besu+MySQL 5/5 PASS |
| AUD-14 Docker final compose | **CLOSED** | 12 自建镜像 tag 策略，compose config 通过 |
| AUD-15 high concurrency 文档滞后 | **CLOSED** | 文档已对齐代码事实 |
| AUD-16 旧授权生命周期审计过期 | **CLOSED** | authorization_lifecycle_audit.md 标为 HISTORICAL |

**AUD 状态汇总: AUD-01 ~ AUD-16 = CLOSED 13 / PARTIAL 0 / PLANNED 3**

- **CLOSED（13 项）**: AUD-01 / 02 / 03 / 04 / 05 / 06 / 07 / 08 / 12 / 13 / 14 / 15 / 16
- **PLANNED（3 项）**: AUD-09 / 10 / 11
- **PARTIAL（0 项）**: 无

> 注: Command AUD-09/10/11 继续 PLANNED，不写 PASS。这些是显式未实现的功能边界（非缺陷），已按"不伪装已实现"原则在代码与文档中如实标注。

---

## 10. 总体判定

### 10.1 判定结论

⚠️ **PARTIAL PASS**（非 FULL PASS）

### 10.2 PARTIAL PASS 原因

1. **OTA Gateway E2E 未完整通过**: `verify_ota_e2e.py` 仍未 exit 0（见第 4.3 节、专项 1）。
2. **Git 元数据损坏**: 工作区非有效 Git 仓库，不能打 release tag（见专项 2）。
3. **真实 100 / 500 / 1000 gateways 容量压测未跑**: 高并发状态保持 READY_FOR_LOADTEST（见第 6 节）。

### 10.3 升级为 FULL PASS 的前置条件

- 专项 1 完成: `verify_ota_e2e.py` 真实 exit 0，10 个验证点全部通过。
- 专项 2 完成: 输出 `AegisDrive_RC1_YYYYMMDD_SourceOnly` clean snapshot（含 MANIFEST.txt / SHA256SUMS.txt）。
- 真实容量压测完成: 100 / 500 / 1000 gateways load gate 通过。

> 在上述三项全部完成前，总体判定保持 PARTIAL PASS，不得升级为 FULL PASS。

---

*报告生成时间: 2026-07-03 | 权威状态来源: docs/reports/final_engineering_closure_report.md*
