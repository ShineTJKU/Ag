# 前端接口全面修复报告

**日期**：2026-06-23
**场景**：前端 API 接口修复 + 数据库 Schema 对齐
**参与成员**：主理人（直接执行，单 Agent 模式）

---

## TL;DR

- 整体结论：🟢 通过
- 修复 3 个 500 错误端点 + 6 类前后端字段映射不匹配
- 全部 30 个 API 端点返回 200
- 前端容器编译无 TypeScript 错误，Vite dev server 正常运行

---

## 核心结论卡片

| 项目 | 内容 |
|------|------|
| Go / No-Go | 🟢 Go |
| 严重度分布 | 🔴 3 (已修复) / 🟡 6 (已修复) / 🟢 0 |
| 关键行动项 | 0 (全部完成) |
| 验证结果 | 30/30 端点 200 ✅ |

---

## 1. 修复详情

### 1.1 后端数据库迁移 v26

**文件**：`apps/cloud-api-go/internal/infrastructure/migrations/migrations.go`

**问题**：`up6`/`up7` 创建的 vehicles/gateways 表列与 handler SQL 查询不匹配，导致 3 个端点返回 500。

**修复**：新增 `up26` 迁移，使用 `addColumnIfMissing` 幂等添加缺失列：

| 表 | 新增列 | 数量 |
|----|--------|------|
| vehicles | owner, gateway_id, current_version, risk_level, ota_status, updated_at | 6 |
| gateways | vehicle_id, ip_address, online_status, trust_status, software_version, risk_level, last_seen_at, enrollment_token, runtime_status, updated_at | 10 |

同时包含数据回填逻辑（`last_heartbeat_at` → `last_seen_at` 同步，默认值填充）。

### 1.2 前端 API 层字段映射修复

**策略**：在 API 层（`api/*.ts`）添加 `mapXxx()` 函数，将后端原始响应转换为前端类型定义期望的格式。Service/Store/View 层完全不需要改动。

| 文件 | 修复内容 |
|------|---------|
| `api/chain.ts` | ChainStatus: `status→connected, block_number→latest_block, chain_mode→mode/consensus` |
| | Block: 补 `parent_hash, miner, transactions[]` 默认值 |
| | Peer: `ip→host`，补 `name, port, client_version` |
| | Validator: `status→active`，补 `proposer_priority` |
| | ChainMetrics: `avg_block_time→block_time, total_tx→tx_count, avg_gas_price→gas_price_avg` |
| `api/evidence.ts` | EvidenceStatus: `anchored→anchored_count, pending_anchor→pending_count, total_batches→batch_count` |
| | EvidenceEvent: `entity_type→module, current_hash→event_hash, data(JSON string)→payload(object)` |
| | EvidenceBatch: `status "confirmed"→"ANCHORED"` 状态映射 |
| `api/fleet.ts` | Vehicle/Gateway: nullable 字段 `String()/Number()` 默认值映射 |
| `api/besu.ts` | 复用 chain.ts + evidence.ts 导出的映射函数 |

---

## 2. 修复前后对比

### 2.1 API 端点状态

| 端点 | 修复前 | 修复后 |
|------|--------|--------|
| GET /fleet/vehicles | ❌ 500 (缺列) | ✅ 200 (3 records) |
| GET /fleet/gateways | ❌ 500 (缺列) | ✅ 200 (2 records) |
| GET /fleet/live-status | ❌ 500 (缺列) | ✅ 200 (3 vehicles + 2 gateways) |
| GET /fleet/status | ⚠️ 200 (数据不正确) | ✅ 200 (数据正确) |
| GET /chain/status | ⚠️ 200 (字段不匹配) | ✅ 200 (字段已映射) |
| GET /chain/block/latest | ⚠️ 200 (字段不匹配) | ✅ 200 (字段已映射) |
| GET /evidence/status | ⚠️ 200 (字段不匹配) | ✅ 200 (字段已映射) |
| GET /evidence/events | ⚠️ 200 (字段不匹配) | ✅ 200 (字段已映射) |
| GET /evidence/batches | ⚠️ 200 (字段不匹配) | ✅ 200 (字段已映射) |
| GET /besu/validators | ⚠️ 200 (字段不匹配) | ✅ 200 (字段已映射) |
| GET /besu/peers | ⚠️ 200 (字段不匹配) | ✅ 200 (字段已映射) |
| GET /besu/metrics/summary | ⚠️ 200 (字段不匹配) | ✅ 200 (字段已映射) |
| 其余 18 个端点 | ✅ 200 | ✅ 200 |

### 2.2 全量验证结果

全部 30 个 API 端点返回 200 ✅

---

## 3. 变更文件清单

| 文件 | 变更类型 | 说明 |
|------|---------|------|
| `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` | 新增函数 + 注册 | `up26()` 迁移函数 + migrations 列表注册 |
| `apps/console-web/src/api/chain.ts` | 重构 | 添加 5 个 Raw 类型 + 5 个映射函数，导出供 besu.ts 复用 |
| `apps/console-web/src/api/evidence.ts` | 重构 | 添加 3 个 Raw 类型 + 3 个映射函数，导出供 besu.ts 复用 |
| `apps/console-web/src/api/fleet.ts` | 重构 | 添加 mapVehicle/mapGateway 函数 |
| `apps/console-web/src/api/besu.ts` | 重构 | 导入并使用 chain.ts/evidence.ts 的映射函数 |

---

## 4. 架构决策

### 为什么在 API 层做映射而不是改后端？

1. **后端是已验证的 RC 状态**：TestBench PASS 27/FAIL 0，不宜改动后端响应格式
2. **前端类型定义是接口文档的体现**：改类型定义意味着偏离文档规范
3. **API 层映射是单一改动点**：Service/Store/View 层零改动，影响面最小
4. **映射函数可导出复用**：chain.ts 的映射函数被 besu.ts 直接导入使用

### 为什么用 `addColumnIfMissing` 而不是 `ALTER TABLE`？

1. **幂等性**：`addColumnIfMissing` 先查 `INFORMATION_SCHEMA.COLUMNS`，已存在则跳过
2. **安全**：不会因为重复执行而报错
3. **一致性**：项目中 up23/up24/up25 都使用相同模式

---

> 本报告由软件工坊 AI 协作生成，关键决策请由工程负责人复核。
