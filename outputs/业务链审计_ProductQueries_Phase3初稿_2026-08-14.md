# AegisDrive Product Query Requirements Extraction（Phase 3 初稿，待业务链验证）

- 日期: 2026-08-14
- 原则: 从真实业务链反推产品查询需求，**不设计表结构**；只列"Cloud Console 需要回答的产品问题"+"现有可回答程度"
- 说明: 每项标注依赖哪条业务链；子代理业务链数据回来后验证"可回答程度"

---

## 1. Vehicle 中心查询（依赖链 A/C/D/E/F/G/H/I/J）

| # | 产品问题 | 现有 API | 可回答 | 依赖链 |
|---|---|---|---|---|
| V1 | 这辆车的基本信息/VIN/状态 | GET /fleet/vehicles | ✅ | A |
| V2 | 这辆车的网关/绑定状态 | GET /fleet/gateway-bindings、/fleet/gateways | ✅ | A |
| V3 | 这辆车的 KERI AID/checkpoint | GET /api/v2/subjects/{id}/governance | ⚠️ 需 subject 映射 | B |
| V4 | 这辆车的 DK 授权/grants/offline | GET /digital-key/ops/* | ✅ | C/D/E |
| V5 | 这辆车的 OTA 历史/当前任务 | GET /ota/campaigns/{id}/tasks | ✅ | G |
| V6 | 这辆车的 V2X 声誉/事件 | GET /v2x/ops/reputation/{id} | ⚠️ subject 映射 | H/I |
| V7 | 这辆车的声誉变化链 | GET /governance/ops/reputation-events | ✅ | J |
| V8 | 这辆车的证据/锚定 | GET /evidence/events?vehicle_id | ⚠️ 无分页 | K/L |
| V9 | 这辆车的操作历史 | GET /operations/{id} | ⚠️ 需 operation_id | N |
| V10 | 这辆车的风险事件 | ❌ 无统一风险 API（trust_events 仅 2 域） | ❌ | H/I/K/L |
| **V360** | **Vehicle360 一次聚合** | GET /ops/entities/{id}/panorama（5 链）| ⚠️ PARTIAL（缺 v2 投影并入 + subject 映射） | A-J |

## 2. 风险/Monitor 查询（依赖链 H/I/J/K/L）

| # | 产品问题 | 现有 API | 可回答 |
|---|---|---|---|
| R1 | 当前 CRITICAL/HIGH 风险事件 | ❌ 无（需 CR-B4 risk/summary） | ❌ |
| R2 | 某事件的详情（reason/nature/evidence） | 分散：trust-events/evidence-events/reputation-events | ⚠️ 三处拼 |
| R3 | 事件→Vehicle 定位 | trust_events.vehicle_id / panorama.identifyEntity | ✅ |
| R4 | 事件置信度 | ❌ 全仓无 confidence | ❌ |
| R5 | 事件状态（NEW/ACK/INVESTIGATING…） | ❌ append-only 无 lifecycle | ❌ |

## 3. Evidence/审计查询（依赖链 K/L/N/O）

| # | 产品问题 | 现有 API | 可回答 |
|---|---|---|---|
| E1 | 一条 Operation 全链（decision→evidence→anchor→settlement） | GET /operations/{id} + /api/v2/operations/{id}/audit-bundle | ✅ |
| E2 | 从 evidence 反查 operation | evidence_events.operation_id（up77 后）| ⚠️ 旧数据 NULL |
| E3 | Merkle 验证 | POST /evidence/batches/{id}/verify-integrity | ✅ |
| E4 | 统一审计时间线 | GET /audit/unified | ✅ |
| E5 | 用户操作审计 | GET /audit/user-operations | ✅ |

## 4. 运营/网络查询（依赖链 P/Blockchain）

| # | 产品问题 | 现有 API | 可回答 |
|---|---|---|---|
| N1 | 4 validator 状态 | GET /besu/validators | ✅（无 location） |
| N2 | 系统健康矩阵 | GET /system/ops/health-matrix | ⚠️ 缺 KERI/Gateway/Workers |
| N3 | 15 合约清单 | GET /chain/contracts | ✅ |

## 5. 结论：哪些查询可以直接做（Phase 3 输出）

**可直接构建（后端真值就绪）**：
- Vehicle360 增强（panorama + v2 投影合并，需 opssvc 增强 + subject 映射）
- Evidence 全链页（operations/{id} + audit-bundle + merkle 三件套）
- 统一审计页（audit/unified）
- OTA 运营页（tasks + ops-detail + actions）
- DK 运营页（ops requests/grants + offline lease）
- Reputation 详情（reputation-events 分页）

**必须等后端 CR**：
- Risk/Monitor 页（CR-B4 risk_events 投影）
- Confidence（CR-B4）
- Case 页（CR-B2）
- KERI 明细（CR-B1 key_state/fork 端点）

---

*初稿完成。子代理业务链数据回来后，逐项验证"可回答"判定并更新。*
