# AegisTrust V2.9.2 — 模块间通信协议详细说明

> 日期：2026-08-08 | 依据：真实代码（apps/cloud-api-go、apps/cloud-workers-go、packages/*）+ V2.9.2 文档 §96-101
> 状态标注：IMPLEMENTED / PRODUCTION-WIRED / PROJECTION-GAP / NOT_USED(PRODUCTION)

---

## 1. 架构拓扑

```text
┌──────────────┐   REST/JSON+JWT   ┌───────────────────┐
│  客户端/前端   │ ───────────────▶ │   Cloud API        │  chi router
└──────────────┘                   │  (apps/cloud-api-go)│
                                   └───────┬───────────┘
                                           │ 进程内调用
                                   ┌───────▼───────────┐
┌──────────────┐  签名请求 REST     │   Cloud Workers    │
│ C++ Gateway  │ ───────────────▶  │ (apps/cloud-workers│
│ (车端,暂不审) │                    │  -go)              │
└──────────────┘                   │  AuthorityRuntime   │
                                   │  (Port/Adapter)     │
                                   └──┬──────┬──────┬────┘
                                      │      │      │
                     ┌────────────────▼──┐  ┌─▼───────────────┐  ┌──────────────┐
                     │ 规范库 packages/* │  │ projection daemon│  │ QueryServer   │
                     │ (identityfoundation│ │ (ingest→project) │  │ (HTTP 查询投影)│
                     │  …evidencev29)    │  └───────┬──────────┘  └──────┬───────┘
                     └────────┬──────────┘          │ JSON-RPC          │
                              │                     ▼                   ▼
                              │             ┌──────────────┐    ┌──────────────┐
                              │             │ Besu 链       │    │ MySQL 投影表   │
                              │             └──────────────┘    └──────────────┘
                              └────────────▶ (deposition RealChainReader)
```

## 2. HTTP REST API（Cloud API，chi router）

### 2.1 认证分层（4 类）

| 层 | 端点组 | 机制 |
|---|---|---|
| 无认证 | /health、/api/v1/system/*、/api/v1/chain/*、/api/v1/besu/* | 公开（监控/运维） |
| Gateway 签名 | /gateways/*、/evidence/events、/ota/releases/{id}/key-grant、/chunks/{i} | `GatewaySignature` 中间件：每个请求带签名（handler 内验证 PoP/签名） |
| 公开认证 | /auth/login | 用户名密码 → JWT（HS256，`access_token`+`token_type=bearer`） |
| JWT 保护 | 其余全部 | `Auth(JWTSecret)` 中间件 + 细粒度 `RequirePermission("user:manage")` 等 |

### 2.2 完整路由表（chi）

**系统/健康**：`GET /health`、`/health/governance`、`/api/v1/system/health|database/status|storage/status|topology`
**链监控**：`GET /api/v1/chain/status|contracts|block/latest|tx/{txHash}|peers|metrics/summary`
**Besu 管理**：`GET /api/v1/besu/client-version|network|block/latest|peers|validators|pending-votes|permissioning/*|metrics/summary`；`POST /besu/permissioning/nodes/propose-add|propose-remove`
**Gateway（签名）**：`POST /gateways/enroll`（PoP 注册）、`GET /gateways/{id}/profile`、`POST /gateways/heartbeat`
**OTA**：`POST /ota/releases/upload|publish|revoke|anchor`、`GET /ota/releases`、`GET /ota/releases/{id}/manifest|chunks`（manifest 公开）、`POST /ota/releases/{id}/key-grant`（签名）、`POST /ota/campaigns|{id}/start|pause|revoke`、`POST /ota/access-grants`
**数字钥匙**：`POST|GET /digital-key/authorizations`、`POST /digital-key/authorizations/{key_id}/revoke`、`GET /digital-key/status`
**V2X**：`GET /v2x/candidates`、`POST /v2x/candidates/clear`、`GET /v2x/reputation`
**证据**：`POST /evidence/events`（Gateway 签名）、`GET /evidence/status|events|batches|pending`、`POST /evidence/verify-chain|anchor|batch-anchor|recover-pending|tamper-check`、`POST /evidence/batches/{id}/verify-integrity`、`GET /evidence/batches/{id}/events/{eid}/merkle-proof`、`POST .../verify-proof`
**治理/审计**：`GET|POST /governance/audit`、`/governance/entities|identities|trusted-nodes|authorizations|revocations|trust-view|trust-events`、`POST /publishers/authorize`、`POST /vehicles/authorize`
**车辆/车队**：`POST /vehicles/register`、`GET /fleet/vehicles|gateways|topology|live-status|gateway-bindings|status|ota-distribution|security-stream`
**审计聚合**：`GET /audit/user-operations`、`/audit/unified`（统一时间线）、`/audit/aud-status`（AUD-01..16 权威状态）
**操作台聚合（P0）**：`GET /ops/entities/{id}/panorama`（单实体跨 OTA/钥匙/V2X/证据/治理全景）、`GET /system/ops/health-matrix`（基础设施+fleet+evidence+chain 健康矩阵）
**OTA 操作**：`POST /ota/campaigns/precheck`（目标就绪预检，缺表返回 NOT_CHECKED 不伪造 PASS）、`GET /ota/campaigns/{id}/ops-detail|tasks`、`POST /ota/campaigns/{id}/actions`（START/PAUSE/RESUME/RETRY_FAILED/REVOKE/CLOSE，ANCHORED 诚实：空 tx_hash 降级 PENDING_RECEIPT）
**数字钥匙 Ops（独立生命周期）**：`GET|POST /digital-key/ops/requests`、`POST /digital-key/ops/requests/{id}/decision`、`GET|POST /digital-key/ops/grants`、`POST /grants/{id}/revoke`、`GET /audit-timeline`（服务端权威，不信任客户端 payload）
**V2X Ops（状态机）**：`GET|POST /v2x/ops/candidates`、`POST /candidates/{id}/action|support`、`GET /v2x/ops/events`、`GET /v2x/ops/reputation/{subject_id}`（不暴露链节点评分）
**治理信誉 Ops**：`GET /governance/ops/reputation/{subject_id}`、`POST /reputation/{subject_id}/checkpoint|event`、`GET /reputation-checkpoints/{id}`、`GET /governance/ops/trust-events`（chain_checkpoint_status=NOT_CONFIGURED 时 API 不伪造 ANCHORED）
**报告**：`GET /reports/runs|latest`、`GET /reports/files/{filename}`

**请求/响应约定**：JSON body；错误返回 `{error: string}` + 标准 HTTP 状态码（400/401/403/404/409/500/501）；操作型端点返回 `{status, id, ...}`。

## 3. 进程内权威边界（AuthorityRuntime Ports，G3-WIRING）

生产 worker **禁止内联复刻决策语义**，必须走 Port/Adapter（V2.9.2 规范 #11）：

| Port | 方法 | 语义（调规范库） | 生产调用点 |
|---|---|---|---|
| IdentityPort | `Snapshot(subjectID)` | KEL/治理投影真值 | cloud workers |
| TrustPort | `Evaluate(score)` | legitimacy 带语义 | v2x/digitalkey worker |
| LeasePort | `ValidateLease(subjectID)` | digitalkeyv29（预留） | 数字钥匙 wiring（SOFTWARE_BOUNDED） |
| UpgradePort | `VerifyAcceptPreconditions(O13)` / `VerifyPreFirstIrreversibleStep(O24)` | otaupgrade §20.2/§20.3 | OTA worker |
| V2XPort | `ScoreDelta` / `ServiceStatusForScore` / `DecisionForStatus` / `LevelForScore` | v2xclosure 信誉语义 | v2x worker |
| EvidencePort | `AnchorEvidence(evidenceID, payload)` | evidencev29 锚定 | deposition |

Adapter 层 fail-closed：nil/不可用权威输入 → Deny/no-allow。

## 4. Besu JSON-RPC（chain.Client）

| 方法 | 用途 | 消息 |
|---|---|---|
| `RecordAudit(auditID, subjectID, domain, action, result)` | 审计事件上链 | eth_sendRawTransaction |
| `RecordBatch(batchID, merkleRoot, prevRoot, …)` | Merkle 批锚定 | 合约调用 |
| `GetTransactionReceipt(txHash)` | 回执+终局 | eth_getTransactionReceipt |
| `GetBlockNumber()` | 终局高度 | eth_blockNumber |
| `GetBatchOnChain(batchID)` | 链上根交叉核验 | 合约 view |
| `VerifyBatchExistsOnChain` | 存在性 | 合约 view |

## 5. 投影链路（G4，FIX-PROJECTION-01 收尾中）

```text
Besu Finalized Event
→ Ingestor（poll，WithPollInterval/WithOnce）
→ Projector（projection.EventSource 实现）
→ MySQL Read Model
QueryServer（HTTP，handleState?domain=xxx）→ 业务查询
幂等键：chain_id + contract_address + transaction_hash + log_index + event_signature
```

## 6. MySQL（投影/业务表，非权威源）

- **权威源**（V2.9.2 规范 #12）：KERI 控制事实 / 联盟治理终局 / 设备本地 UseSlot / Evidence Payload —— 均 ≠ MySQL
- MySQL 角色：查询投影 + 工作流状态 + 业务对象存储
- 投影表组：foundation_*（up68）、legitimacy（up69）、dkv29_*（up70/73）、ota_*（up71）、v2x_*（up72）、evidence/settlement（up74）、horizontal（up75）

## 7. canonical 编码（packages/canonical）

- **CBOR 确定性序列化**（`appendHead` 类型前缀：cborType + 长度）
- 规则：字段序无关（VCANON002）、missing≠empty（VCANON003）、非法枚举拒绝（VCANON004）、无 encode-packed 碰撞（VCANON005）、schema 版本不匹配拒绝（VCANON006）
- 用途：TrustEvent 摘要、Evidence 哈希、链上根

## 8. operation_id 贯穿（V2.9.2 §97，审计重建锚）

- `EvidenceRecord.OperationID`（bytes32）+ `AuditBundle.OperationID`（已实现）
- **跨服务传递（HTTP）未接线**：GovernedOperationEnvelope 的 operation_id 目前只进 Evidence/Bundle 字段，API→worker→证据 的 HTTP 头/body 传递待 OTA-E2E 补
- 目标：授权 A → 执行 B → 证据挂 C 的情况被 Envelope 规则禁止

## 9. OTA 端到端调用链（§100.1 目标，部分接线）

```text
POST /api/v1/ota/campaigns/{id}/start（JWT+权限）
→ StartCampaign handler
→ (worker) AuthorityRuntime.UpgradePort.VerifyAcceptPreconditions（O13）
→ otaupgrade 决策 → 既有 Manifest/Chunk/KeyGrant/AES-GCM 数据面
→ Gateway/ECU 回执（POST /evidence/events，GatewaySignature）
→ evidencev29 → deposition.ProduceSettledTrusted（真实链核验）
→ UpgradeSettlement → TransitionCoordinator（G6，未实现）
→ Trust/Capability/Binding 下一版本
```

## 10. 现状 vs V2.9.2 目标差距

| 协议面 | 现状 | V2.9.2 目标 | 差距 |
|---|---|---|---|
| REST/JWT/签名 | IMPLEMENTED | 同 | — |
| AuthorityRuntime Ports | PRODUCTION-WIRED（WIRING done） | 6 Port 全接线 | LeasePort 预留 |
| Besu JSON-RPC | IMPLEMENTED | 同 | — |
| Projection Ingestor/Query | PROJECTION-GAP（FIX 收尾） | PRODUCTION-WIRED | 待 FIX 完成 |
| operation_id 跨服务 | 仅 Evidence/Bundle | Envelope 贯穿 | OTA-E2E 补 |
| TransitionCoordinator | NOT_IMPLEMENTED | G6 | FEEDBACK 卡 |
| 三业务 E2E | NOT VERIFIED | G7 | OTA-E2E 卡 |
