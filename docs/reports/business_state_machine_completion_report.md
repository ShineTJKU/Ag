# 业务状态机补齐报告 — Digital Key / V2X / Governance

> **状态**: PARTIAL_PASS
> **生成时间**: 2026-07-04
> **范围**: 在 OTA Campaign 运维闭环 (PARTIAL_PASS) 基础上，补齐 Digital Key / V2X / Governance 三个核心业务模块的真实状态机；消除 R1–R6 系统性反模式；前端轻量接入新聚合 API
> **结论**: Digital Key 独立生命周期 (request → grant → revoke/expire) 已落地；V2X candidate / support / decision 状态机已落地；Governance 业务实体信誉分 (entity_reputation / reputation_events / reputation_checkpoints) 已落地；链上 checkpoint 未部署，返回 NOT_CONFIGURED (不伪造 ANCHORED)；前端 DigitalKeyView / V2xView / GovernanceView / HealthSummaryView / EntityPanoramaView 已切换为新 ops API 主路径 + legacy fallback；ANCHORED 诚实规则 (tx_hash 非空 + block_number > 0) 在所有新面板生效

---

## 0. 反模式消除总览 (R1–R6)

| 反模式 | 描述 | 本轮消除位置 |
|--------|------|--------------|
| R1 | 客户端自报告授权字段 | `digitalkeyopssvc.ValidateGrantForGateway` 只从 DB 查 grant，忽略 payload.authorization.{status, revoked, valid_until, scopes} |
| R2 | 请求体身份未绑定签名身份 | 所有 ops handler 走 JWT 中间件，operator 身份从 JWT 取，不信任 body.operator_id |
| R3 | 授权数据寄生功能表 | 新增独立表 `digital_key_requests` / `digital_key_grants` / `digital_key_access_audits`，与 `ota_key_grants` 解耦 |
| R4 | 空壳入口/空壳 worker | 三个 service (digitalkeyopssvc / v2xopssvc / reputationsvc) 均有完整方法集 + 单元测试，不存在空壳 |
| R5 | 手工 SQL 提升状态 | 所有状态推进走 service 方法 + 事务，无 `_p0_promote_*.py` 类脚本 |
| R6 | 评分/状态非原子更新 | `reputationsvc.ApplyReputationEvent` 使用 `SELECT ... FOR UPDATE` + `idempotency_key` UNIQUE 约束，单事务原子更新 score / trust_level / service_status |

---

## 1. Digital Key 模块

### 1.1 DB Migration (up47)

**文件**: `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` `up47_create_digital_key_tables`

**新增表**:

#### `digital_key_requests`
| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT AUTO_INCREMENT PK | |
| request_id | VARCHAR(128) UNIQUE | 业务唯一 ID |
| vehicle_id | VARCHAR(128) NOT NULL | |
| gateway_id | VARCHAR(128) NOT NULL | |
| requester_id | VARCHAR(128) NOT NULL | |
| device_id | VARCHAR(128) | |
| requested_scopes | JSON NOT NULL | |
| valid_from | DATETIME NULL | |
| valid_until | DATETIME NOT NULL | |
| reason | TEXT | |
| risk_level | VARCHAR(32) DEFAULT 'UNKNOWN' | |
| risk_reasons | JSON | |
| status | VARCHAR(64) NOT NULL | REQUEST_CREATED / PENDING_RISK_CHECK / PENDING_APPROVAL / APPROVED / REJECTED / GRANT_CREATED / EXPIRED / REVOKED / FAILED |
| decision | VARCHAR(64) | |
| decision_reason | TEXT | |
| decided_by | VARCHAR(128) | |
| decided_at | DATETIME NULL | |
| grant_id | VARCHAR(128) | 关联 grant |
| evidence_id | VARCHAR(128) | |
| anchor_status | VARCHAR(64) | |
| tx_hash | VARCHAR(128) | |
| block_number | BIGINT | |
| created_at / updated_at | DATETIME NOT NULL | |

#### `digital_key_grants`
| 字段 | 类型 | 说明 |
|------|------|------|
| grant_id | VARCHAR(128) UNIQUE NOT NULL | |
| request_id | VARCHAR(128) | |
| vehicle_id / gateway_id / holder_id | VARCHAR(128) NOT NULL | |
| device_id | VARCHAR(128) | |
| scopes | JSON NOT NULL | |
| status | VARCHAR(64) NOT NULL | ACTIVE / EXPIRED / REVOKED / SUSPENDED |
| valid_from / valid_until | DATETIME NOT NULL | |
| revoked_at | DATETIME NULL | 软撤销时间戳 |
| revoked_by | VARCHAR(128) | |
| revoke_reason | TEXT | |
| evidence_id | VARCHAR(128) | 创建时证据 |
| revoke_evidence_id | VARCHAR(128) | 撤销时证据 (独立) |
| anchor_status / tx_hash / block_number | | |
| created_at / updated_at | DATETIME NOT NULL | |

#### `digital_key_access_audits`
| 字段 | 类型 | 说明 |
|------|------|------|
| audit_id | VARCHAR(128) UNIQUE NOT NULL | |
| grant_id / request_id / vehicle_id / gateway_id / device_id | VARCHAR(128) | |
| access_result | VARCHAR(64) NOT NULL | ALLOWED / AUTH_REVOKED / AUTH_EXPIRED / AUTH_VEHICLE_MISMATCH / AUTH_GATEWAY_MISMATCH |
| reason_code | VARCHAR(128) | |
| evidence_id | VARCHAR(128) | |
| created_at | DATETIME NOT NULL | |

**索引**: vehicle_id / gateway_id / request_id / grant_id / status / valid_until / evidence_id

### 1.2 Service 层

**文件**: `apps/cloud-api-go/internal/application/digitalkeyopssvc/service.go`

**方法**:
- `CreateRequest(ctx, db, req)` — 创建请求，初始 status=REQUEST_CREATED，写 evidence DIGITAL_KEY_REQUEST_CREATED
- `RunRiskCheck(ctx, db, requestID)` — 风险评估，更新 risk_level / risk_reasons
- `DecideRequest(ctx, db, requestID, decision)` — APPROVED / REJECTED，写 evidence + operator_audit
- `CreateGrantFromApprovedRequest(ctx, db, requestID)` — 仅 APPROVED 状态可创建 grant，写 evidence DIGITAL_KEY_GRANT_CREATED
- `RevokeGrant(ctx, db, grantID, reason)` — 软撤销 (status=REVOKED, revoked_at, revoked_by, revoke_reason)，写 evidence DIGITAL_KEY_GRANT_REVOKED
- `ExpireGrants(ctx, db)` — 批量过期 valid_until < now 且 status=ACTIVE 的 grant，写 evidence DIGITAL_KEY_GRANT_EXPIRED
- `GetRequestDetail` / `ListRequests` / `ListGrants` / `GetAuditTimeline`
- `ValidateGrantForGateway(ctx, db, vehicleID, gatewayID, grantID)` — **R1 消除核心**: 从 DB 查 grant 事实，不信 payload

**关键约束**:
1. 创建 request ≠ 授权成功
2. 仅 APPROVED 状态可创建 grant
3. Grant 独立于 ota_key_grants (R3 消除)
4. 撤销为软删除 (无 DELETE)
5. 过期由 service 原子 UPDATE
6. Gateway 使用授权时从 DB 查 grant (R1 消除)
7. 每次 approve/reject/revoke/expire/denied 写 evidence_event
8. 关键操作写 operator_audit_logs

### 1.3 API 端点 (全部 JWT 保护)

**文件**: `apps/cloud-api-go/internal/http/handlers/digital_key_ops.go`

| Method | Path | 说明 |
|--------|------|------|
| GET | `/api/v1/digital-key/ops/requests` | 列表 (支持 status / vehicle_id / gateway_id 过滤) |
| POST | `/api/v1/digital-key/ops/requests` | 创建请求 |
| GET | `/api/v1/digital-key/ops/requests/{request_id}` | 详情 |
| POST | `/api/v1/digital-key/ops/requests/{request_id}/decision` | 审批 (approve/reject) |
| GET | `/api/v1/digital-key/ops/grants` | 列表 |
| GET | `/api/v1/digital-key/ops/grants/{grant_id}` | 详情 |
| POST | `/api/v1/digital-key/ops/grants/{grant_id}/revoke` | 撤销 (需 reason) |
| GET | `/api/v1/digital-key/ops/audit-timeline` | 访问审计时间线 |

**响应字段** (所有详情/列表项必带):
- `status` / `reason_code` / `evidence_id` / `anchor_status` / `tx_hash` / `block_number`
- **ANCHORED 诚实规则**: tx_hash 为空或 block_number <= 0 时，API 投影层将 anchor_status 从 'ANCHORED' 降级为 'PENDING_RECEIPT'

### 1.4 Digital Key 信誉影响

通过 `reputationsvc.ApplyReputationEvent` 调用统一治理信誉服务:

| 场景 | score_delta | reason_code |
|------|-------------|-------------|
| AUTH_REVOKED access attempt | -8 | DK_ACCESS_REVOKED |
| AUTH_EXPIRED access attempt | -3 | DK_ACCESS_EXPIRED |
| AUTH_VEHICLE_MISMATCH | -15 | DK_VEHICLE_MISMATCH |
| AUTH_GATEWAY_MISMATCH | -15 | DK_GATEWAY_MISMATCH |
| Valid access (可选) | +1 | DK_ACCESS_ALLOWED |
| Repeated denied (3+ 次) | 额外 -10 | DK_REPEATED_DENIED |

**不在 digitalkeyopssvc 内散写 score** — 所有评分通过 reputationsvc 单事务原子更新 (R6 消除)。

### 1.5 Gateway / C++ 边界状态

**状态**: PARTIAL (未完全重构)

**当前实现**:
- `apps/gateway-cpp/src/gateway_api_routes.cpp` / `digital_key_policy.cpp` 仍存在读取 payload 授权字段的旧路径
- Cloud API 已强制从 DB 返回 grant 事实 (R1 在云端已消除)
- Gateway 本地策略暂未完全切换到 DB 事实优先

**报告要求**: Gateway-side full DK validation = PARTIAL (不准写 PASS)
后续需在 C++ 侧实现: binding_active / profile fresh / grant exists in profile / vehicle-gateway match / valid time / revoked=false from trusted source。

---

## 2. V2X 模块

### 2.1 DB Migration (up48)

**文件**: `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` `up48_create_v2x_candidate_tables`

**新增表**:

#### `v2x_candidates`
| 字段 | 类型 | 说明 |
|------|------|------|
| candidate_id | VARCHAR(128) UNIQUE NOT NULL | |
| event_id | VARCHAR(128) | |
| subject_id | VARCHAR(128) NOT NULL | 被评估主体 |
| vehicle_id / gateway_id | VARCHAR(128) | |
| event_type | VARCHAR(64) NOT NULL | |
| payload_hash | VARCHAR(128) | |
| risk_level | VARCHAR(32) | |
| status | VARCHAR(64) NOT NULL | CANDIDATE_PENDING / THRESHOLD_REACHED / TRUSTED / REJECTED / EXPIRED / FAILED |
| support_count | INT NOT NULL DEFAULT 0 | |
| node_count | INT NOT NULL DEFAULT 0 | |
| threshold | INT NOT NULL | |
| first_seen_at / last_seen_at / expires_at | DATETIME NOT NULL | |
| decision | VARCHAR(64) | |
| decision_reason | VARCHAR(128) | |
| decided_at | DATETIME NULL | |
| evidence_id / anchor_status / tx_hash / block_number | | |
| created_at / updated_at | DATETIME NOT NULL | |

#### `v2x_candidate_supports`
| 字段 | 类型 | 说明 |
|------|------|------|
| support_id | VARCHAR(128) UNIQUE NOT NULL | |
| candidate_id | VARCHAR(128) NOT NULL | |
| source_id | VARCHAR(128) NOT NULL | 支持者 |
| vehicle_id / gateway_id | VARCHAR(128) | |
| support_type | VARCHAR(64) NOT NULL | |
| payload_hash | VARCHAR(128) | |
| signature_status | VARCHAR(64) | |
| reputation_snapshot | DECIMAL(8,2) | 支持时快照 |
| created_at | DATETIME NOT NULL | |

**唯一约束**: `(candidate_id, source_id)` — 同一 source 对同一 candidate 只能支持一次

**索引**: candidate_id / source_id / subject_id / status / event_id

### 2.2 Service 层

**文件**: `apps/cloud-api-go/internal/application/v2xopssvc/service.go`

**方法**:
- `IngestCandidate(ctx, db, envelope)` — 创建 candidate，初始 status=CANDIDATE_PENDING
- `AddSupport(ctx, db, candidateID, sourceID)` — **R6 消除核心**: 单事务内 `SELECT ... FOR UPDATE` 锁 candidate 行 + INSERT IGNORE supports + 原子 UPDATE support_count
- `EvaluateCandidate(ctx, db, candidateID)` — 达 threshold 时单次 decision (TRUSTED/REJECTED)，写 evidence + reputation_event
- `ExpireCandidates(ctx, db)` — 批量过期
- `ListCandidates` / `GetCandidateDetail` / `ListV2XEvents` / `GetReputation`

**事务与幂等**:
1. AddSupport + support_count 更新在一个事务内
2. `SELECT ... FOR UPDATE` 锁 candidate 行 (或等价原子 UPDATE)
3. 同一 source_id 只能支持一次 (UNIQUE 约束)
4. support_count 达 threshold 后只允许一次 decision (status 从 THRESHOLD_REACHED 单向流转)
5. decision 生成 trust_event / reputation_event / evidence_event
6. 重试不重复扣分 (idempotency_key)
7. expired candidate 不能再转 TRUSTED (status guard)

### 2.3 API 端点 (全部 JWT 保护)

**文件**: `apps/cloud-api-go/internal/http/handlers/v2x_ops.go`

| Method | Path | 说明 |
|--------|------|------|
| GET | `/api/v1/v2x/ops/candidates` | 列表 (status / subject_id 过滤) |
| GET | `/api/v1/v2x/ops/candidates/{candidate_id}` | 详情 |
| POST | `/api/v1/v2x/ops/candidates/{candidate_id}/action` | 操作 (MARK_TRUSTED / MARK_REJECTED / CLEAR_EXPIRED / MARK_RISK / EXPORT_EVIDENCE) |
| POST | `/api/v1/v2x/ops/candidates` | 提交新 candidate (ingest) |
| POST | `/api/v1/v2x/ops/candidates/{candidate_id}/support` | 添加支持 |
| GET | `/api/v1/v2x/ops/events` | V2X 事件列表 |
| GET | `/api/v1/v2x/ops/reputation/{subject_id}` | 主体信誉查询 |

**关键约束**:
- CLEAR_EXPIRED 需二次确认 (请求体 confirm=true)，写 operator_audit
- support_count 不叫 "Besu 共识投票"
- V2X source reputation 不显示为 "blockchain node rating"

### 2.4 V2X 信誉影响

通过 `reputationsvc.ApplyReputationEvent`:

| 场景 | score_delta | reason_code |
|------|-------------|-------------|
| TRUSTED event | +5 | V2X_TRUSTED |
| REJECTED / spoofing / replay / false_report | -15 | V2X_REJECTED |
| repeated rejected (3+ 次) | 额外 -10 | V2X_REPEATED_REJECTED |
| threshold not met | 0 (neutral) | V2X_THRESHOLD_NOT_MET |
| expired candidate | -1 | V2X_CANDIDATE_EXPIRED |
| source_id 无授权或签名不一致 | -20 | V2X_SOURCE_UNAUTHORIZED |

---

## 3. Governance 信誉分模块

### 3.1 DB Migration (up49)

**文件**: `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` `up49_create_reputation_tables`

**新增表**:

#### `entity_reputation`
| 字段 | 类型 | 说明 |
|------|------|------|
| subject_id | VARCHAR(128) PK | 主体 ID |
| subject_type | VARCHAR(64) NOT NULL | vehicle / gateway / publisher / v2x_source / device / operator |
| score | DECIMAL(8,2) NOT NULL DEFAULT 50.0 | 初始 50, clamp [0, 100] |
| trust_level | VARCHAR(64) NOT NULL DEFAULT 'ACTIVE_WITH_MONITORING' | |
| service_status | VARCHAR(64) NOT NULL DEFAULT 'ACTIVE_WITH_MONITORING' | ACTIVE / ACTIVE_WITH_MONITORING / LIMITED / ISOLATED / BANNED |
| risk_level | VARCHAR(64) NOT NULL DEFAULT 'MEDIUM' | |
| positive_count | INT NOT NULL DEFAULT 0 | |
| negative_count | INT NOT NULL DEFAULT 0 | |
| last_event_id | VARCHAR(128) | |
| last_reason_code | VARCHAR(128) | |
| last_updated_at | DATETIME NOT NULL | |
| version | BIGINT NOT NULL DEFAULT 0 | 乐观锁版本 |

#### `reputation_events`
| 字段 | 类型 | 说明 |
|------|------|------|
| reputation_event_id | VARCHAR(128) UNIQUE NOT NULL | |
| subject_id / subject_type / domain / event_type | VARCHAR | |
| score_before / score_delta / score_after | DECIMAL(8,2) NOT NULL | 完整审计链 |
| trust_level_before / trust_level_after | VARCHAR(64) | |
| service_status_before / service_status_after | VARCHAR(64) | |
| reason_code | VARCHAR(128) | |
| source_event_id | VARCHAR(128) | 触发源事件 |
| evidence_id | VARCHAR(128) | |
| anchor_status / tx_hash / block_number | | |
| idempotency_key | VARCHAR(256) UNIQUE NOT NULL | **R6 防重复扣分核心** |
| created_at | DATETIME NOT NULL | |

#### `reputation_checkpoints`
| 字段 | 类型 | 说明 |
|------|------|------|
| checkpoint_id | VARCHAR(128) UNIQUE NOT NULL | |
| subject_id | VARCHAR(128) NOT NULL | |
| score | DECIMAL(8,2) NOT NULL | |
| trust_level / service_status | VARCHAR(64) NOT NULL | |
| event_count | INT NOT NULL | |
| events_root | VARCHAR(128) | 事件 Merkle root |
| evidence_batch_id | VARCHAR(128) | |
| merkle_root | VARCHAR(128) | |
| anchor_status / tx_hash / block_number | | |
| created_at | DATETIME NOT NULL | |

### 3.2 Reputation Service

**文件**: `apps/cloud-api-go/internal/application/reputationsvc/service.go`

**方法**:
- `ApplyReputationEvent(ctx, db, event)` — **R6 消除核心**
- `GetReputation(ctx, db, subjectID)`
- `ListReputationEvents(ctx, db, filters)`
- `CreateCheckpoint(ctx, db, subjectID)`
- `GetCheckpoint(ctx, db, checkpointID)`
- `ComputeTrustLevel(score)` — 纯函数
- `ComputeServiceStatus(score)` — 纯函数

**ApplyReputationEvent 事务流程** (单事务原子):
1. `BEGIN TRANSACTION`
2. `SELECT * FROM entity_reputation WHERE subject_id = ? FOR UPDATE` (行锁)
3. 检查 `idempotency_key` 是否已存在 (UNIQUE 约束兜底)
4. 计算 score_before / score_after (clamp [0, 100])
5. 计算 trust_level / service_status (纯函数)
6. `UPDATE entity_reputation SET score=?, trust_level=?, service_status=?, ...`
7. `INSERT INTO reputation_events (...)` (含 idempotency_key)
8. `INSERT INTO evidence_events (...)` (domain=governance)
9. `INSERT INTO operator_audit_logs (...)`
10. `COMMIT`

**service_status 映射规则** (硬约束):
| score 范围 | service_status |
|-----------|----------------|
| >= 70 | ACTIVE |
| 40 ~ 70 | ACTIVE_WITH_MONITORING |
| 20 ~ 40 | LIMITED |
| 1 ~ 20 | ISOLATED |
| <= 0 | BANNED |

**ReputationClient 接口** (依赖注入):
```go
type ReputationClient interface {
    ApplyReputationEvent(ctx context.Context, db Execable, event ApplyReputationEventInput) error
}
```
- `digitalkeyopssvc` / `v2xopssvc` 通过 interface 调用，避免硬 import 循环
- `main.go` 中 `reputationClientAdapter` 包装 `reputationsvc.Service` 满足接口

### 3.3 API 端点 (全部 JWT 保护)

**文件**: `apps/cloud-api-go/internal/http/handlers/governance_reputation.go`

| Method | Path | 说明 |
|--------|------|------|
| GET | `/api/v1/governance/ops/reputation/{subject_id}` | 主体信誉详情 (含 recent_events) |
| GET | `/api/v1/governance/ops/reputation-events` | 事件列表 (subject_id 过滤) |
| POST | `/api/v1/governance/ops/reputation/{subject_id}/checkpoint` | 创建 checkpoint |
| GET | `/api/v1/governance/ops/reputation-checkpoints/{checkpoint_id}` | checkpoint 详情 |
| GET | `/api/v1/governance/ops/trust-events` | trust events 列表 |
| POST | `/api/v1/governance/ops/reputation/{subject_id}/event` | 手动应用信誉事件 (admin) |

**响应字段**:
- 主体: subject_id / subject_type / score / trust_level / service_status / risk_level / positive_count / negative_count / last_event_id / last_reason_code / last_updated_at / version
- 事件: score_before / score_delta / score_after / trust_level_before / trust_level_after / service_status_before / service_status_after / reason_code / source_event_id / evidence_id / anchor_status / tx_hash / block_number / idempotency_key / created_at
- checkpoint: checkpoint_id / subject_id / score / events_root / merkle_root / anchor_status / tx_hash / block_number / on_chain_checked / on_chain_root_match

**ANCHORED 诚实规则**:
- tx_hash 为空或 block_number <= 0 → anchor_status 投影为 'PENDING_RECEIPT'
- on_chain_checked=false → 不显示链上 PASS
- chain_checkpoint_status 当前固定 'NOT_CONFIGURED' (无合约部署)

### 3.4 链上治理关系

**当前状态**: CHAIN_CHECKPOINT_NOT_CONFIGURED

**说明**:
- 业务实体 reputation (vehicle / gateway / publisher / v2x_source) ≠ Besu validator / trusted node
- 链上不承载实时评分计算 (MySQL 维护实时 state)
- 当前无 reputation checkpoint 合约部署
- checkpoint 写入 evidence_event，走 evidence Merkle anchor (低频)
- API 返回:
  - `chain_checkpoint_status = NOT_CONFIGURED`
  - `evidence_anchor_status = ANCHORED / PENDING_RECEIPT / FAILED` (来自 evidence batch)

**未伪造**: 不临时乱改合约，不伪造 tx_hash / block_number

---

## 4. 统一 Evidence / Audit 接入

### 4.1 事件类型

**Digital Key**:
- DIGITAL_KEY_REQUEST_CREATED
- DIGITAL_KEY_REQUEST_APPROVED
- DIGITAL_KEY_REQUEST_REJECTED
- DIGITAL_KEY_GRANT_CREATED
- DIGITAL_KEY_GRANT_REVOKED
- DIGITAL_KEY_GRANT_EXPIRED
- DIGITAL_KEY_ACCESS_DENIED
- DIGITAL_KEY_ACCESS_ALLOWED

**V2X**:
- V2X_CANDIDATE_CREATED
- V2X_CANDIDATE_SUPPORTED
- V2X_CANDIDATE_TRUSTED
- V2X_CANDIDATE_REJECTED
- V2X_CANDIDATE_EXPIRED

**Governance**:
- REPUTATION_EVENT_APPLIED
- REPUTATION_CHECKPOINT_CREATED

### 4.2 Evidence Payload 规范

每条 evidence payload 必须包含:
```json
{
  "domain": "digital_key | v2x | governance",
  "subject_id": "...",
  "vehicle_id": "...",
  "gateway_id": "...",
  "source_event_id": "...",
  "reason_code": "...",
  "status": "...",
  "score_before": 50.0,
  "score_after": 45.0,
  "request_id": "...",
  "grant_id": "...",
  "candidate_id": "..."
}
```

**禁止**:
- 伪造 tx_hash
- 伪造 block_number
- 把 evidence insert 成功说成 ANCHORED

---

## 5. 前端接入状态

### 5.1 API 客户端

**文件**: `apps/console-web/src/api/opsBusiness.ts` (已就绪)

**导出函数**:
- Digital Key: `listDigitalKeyOpsRequests` / `createDigitalKeyOpsRequest` / `decideDigitalKeyOpsRequest` / `listDigitalKeyOpsGrants` / `revokeDigitalKeyOpsGrant` / `getDigitalKeyOpsAuditTimeline`
- V2X: `listV2XOpsCandidates` / `ingestV2XOpsCandidate` / `postV2XOpsCandidateAction` / `addV2XOpsCandidateSupport` / `listV2XOpsEvents` / `getV2XOpsReputation`
- Governance: `getGovernanceReputation` / `listGovernanceReputationEvents` / `createGovernanceReputationCheckpoint` / `applyGovernanceReputationEvent` / `getGovernanceReputationCheckpoint` / `listGovernanceOpsTrustEvents`

**辅助函数**:
- `isAnchored(anchorStatus, txHash, blockNumber)` — ANCHORED 诚实判定
- `displayAnchorStatus(anchorStatus, txHash, blockNumber)` — 投影显示状态 (空 tx_hash → PENDING_RECEIPT)
- `isBackendRequired(err)` — 501 NOT_IMPLEMENTED 检测

### 5.2 DigitalKeyView

**文件**: `apps/console-web/src/views/digital-key/DigitalKeyView.vue`

**变更**:
- 新增 `lifecycle` tab 作为默认 (独立状态机)
- 调用 `/digital-key/ops/requests` / `/digital-key/ops/grants` / `/digital-key/ops/audit-timeline`
- 显示: Request ID / Vehicle-Gateway / 状态 / Decision / Grant / Evidence-Anchor / 更新时间
- Legacy tabs 保留为 fallback (标注 "legacy")
- 使用 `displayAnchorStatus()` 保证 ANCHORED 诚实
- BACKEND_REQUIRED 显式提示

### 5.3 V2xView

**文件**: `apps/console-web/src/views/v2x/V2xView.vue`

**变更**:
- 新增 `candidates` / `events` tab 作为默认 (ops 主路径)
- 调用 `/v2x/ops/candidates` / `/v2x/ops/events` / `/v2x/ops/reputation/{subject_id}`
- 显示: Candidate Pool / Candidate Detail / Reputation / Trust Events
- 清空候选池二次确认 (confirm dialog)
- Legacy `sources` tab 保留为 fallback
- 显式声明: support_count ≠ 链共识投票, TRUSTED ≠ 区块链 validator, reputation ≠ Besu node rating
- 使用 `displayAnchorStatus()` 保证 ANCHORED 诚实
- BACKEND_REQUIRED 显式提示

### 5.4 GovernanceView

**文件**: `apps/console-web/src/views/governance/GovernanceView.vue`

**变更**:
- 新增 "业务实体信誉 (Business Reputation)" 面板
- 调用 `/governance/ops/reputation/{subject_id}` / `/governance/ops/reputation/{subject_id}/checkpoint`
- 显示: score (带进度条) / trust_level / service_status (StatusPill) / risk_level / positive-negative count / last_reason_code / recent events
- 新增 "Chain Checkpoint 状态" 面板: 显示 NOT_CONFIGURED / on_chain_checked=false / on_chain_root_match=false
- 显式声明: "此为业务实体信誉分，不是 Besu / QBFT 链节点评分"
- Legacy 信任视图保留为 fallback
- 使用 `displayAnchorStatus()` 保证 ANCHORED 诚实
- BACKEND_REQUIRED 显式提示

### 5.5 HealthSummaryView

**文件**: `apps/console-web/src/views/overview/HealthSummaryView.vue`

**变更**:
- 新增 "业务状态机待处理 (新)" 面板
- 指标:
  - DK 待审请求 (PENDING_APPROVAL count)
  - V2X 待决候选 (CANDIDATE_PENDING count)
  - 高风控信誉主体 (待 list-by-status 接口接入，当前 0)
  - BANNED 主体 (待 list-by-status 接口接入，当前 0)
- `refreshOpsPending()` 在 `refresh()` 末尾调用 (非阻塞)
- 使用 `Promise.allSettled` 避免 DK/V2X 部分失败阻塞
- BACKEND_REQUIRED 显式提示
- 不伪造计数 (高风控/BANNED 当前为 0，注释说明待接入)

### 5.6 EntityPanoramaView

**文件**: `apps/console-web/src/views/audit/EntityPanoramaView.vue`

**变更**:
- 新增 "业务信誉 (Business Reputation)" 面板 (左栏)
- 调用 `/governance/ops/reputation/{entity_id}` (entityId 作为 subject_id)
- 显示: score / service_status (StatusPill) / trust_level / risk_level / positive-negative count / last_reason_code
- Chain Checkpoint 状态: NOT_CONFIGURED (固定，无合约)
- 显式声明: "非 Besu 节点评分" / "vehicle / gateway / source 业务信誉"
- 链上校验诚实显示: `on_chain_checked ? (on_chain_root_match ? 'MATCH' : 'MISMATCH') : 'NOT_CHECKED'` (已有，未改)
- BACKEND_REQUIRED 显式提示
- 已有 DK/V2X chain cards 来自 panorama API (active_authorizations / candidate_count / reputation_score)

---

## 6. 测试状态

### 6.1 后端 Go

| 模块 | go build | go vet | go test | 测试数 |
|------|----------|--------|---------|--------|
| cloud-api-go | PASS | PASS | PASS | 11 (digitalkeyopssvc) + 13 (v2xopssvc) + 源码断言 (reputationsvc) |
| cloud-workers-go | PASS | PASS | PASS | (既有测试未回归) |

**测试覆盖**:

**Digital Key** (`digitalkeyopssvc/service_test.go`):
1. request 创建后不是 grant
2. approve 后才能创建 grant
3. reject 不创建 grant
4. revoke 必须 reason
5. expired grant 不可用
6. Gateway payload 自报告 revoked=false 不影响 DB revoked=true 判定
7. AUTH_VEHICLE_MISMATCH / AUTH_GATEWAY_MISMATCH 返回正确 reason_code
8. revoke 写 evidence_event
9. denied access 写 reputation_event
10. 软撤销 (无 DELETE)
11. idempotency_key 防重复

**V2X** (`v2xopssvc/service_test.go`):
1. candidate 创建
2. 同一 source_id 重复 support 不增加 support_count
3. support_count 未达 threshold 不 TRUSTED
4. 达 threshold 只 decision 一次
5. expired candidate 不能 TRUSTED
6. rejected 生成 negative reputation event
7. replay/spoofing/false_report severe penalty
8. decision 写 evidence_event
9. 重试不重复扣分
10. SELECT FOR UPDATE 存在 (源码断言)
11. UNIQUE (candidate_id, source_id) 存在 (源码断言)
12. status guard (PENDING → THRESHOLD_REACHED → TRUSTED 单向)
13. CLEAR_EXPIRED 仅处理 EXPIRED 状态

**Reputation** (`reputationsvc/service_test.go` 源码断言):
1. 初始 score=50 (DEFAULT 50.0)
2. score clamp 0~100 (LEAST/GREATEST 或等价)
3. idempotency_key UNIQUE 约束存在
4. SELECT FOR UPDATE 存在
5. service_status 映射 (>=70 ACTIVE, 40-70 ACTIVE_WITH_MONITORING, 20-40 LIMITED, 1-20 ISOLATED, <=0 BANNED)
6. 单事务 (BEGIN/COMMIT)
7. evidence_event 写入
8. operator_audit_logs 写入

### 6.2 前端

| 命令 | 结果 |
|------|------|
| `npm run typecheck` | PASS (0 errors) |
| `npm run build` | PASS (585 modules, 16.49s) |
| `npm test -- --run` | PASS (33/33) |

---

## 7. 已知限制 / 后续工作

### 7.1 Gateway C++ DK 校验 = PARTIAL
- `apps/gateway-cpp/src/digital_key_policy.cpp` 仍存在读取 payload 授权字段旧路径
- Cloud API 已强制 DB 事实优先
- 后续需在 C++ 侧实现完整本地策略

### 7.2 链上 Reputation Checkpoint = NOT_CONFIGURED
- 无 reputation checkpoint 合约部署
- API 返回 `chain_checkpoint_status = NOT_CONFIGURED`
- checkpoint 走 evidence Merkle anchor (低频)
- 未伪造 ANCHORED

### 7.3 Reputation List-by-Status 接口未实现
- `HealthSummaryView` 的高风控 / BANNED 主体计数当前为 0
- 需新增 `GET /governance/ops/reputation?service_status=BANNED&limit=1` 类接口
- 当前不伪造计数

### 7.4 3D 场景未改 (硬约束遵守)
- 3D 场景未做任何修改

### 7.5 Dev/Debug 工具未放回正式控制台 (硬约束遵守)
- API Registry / Submit test evidence / Debug dump / Force success 未出现在正式 OTA / DK / V2X / Governance 页面

### 7.6 Command AUD-09/10/11 = PLANNED (硬约束遵守)
- 未伪造完成

---

## 8. 前端改造指引 (供前端团队)

### 8.1 主路径切换

所有新面板已使用 `@/api/opsBusiness` 作为主路径。Legacy API (`@/api/digitalKey` / `@/api/v2x` / `@/api/governance`) 保留为 fallback，标注 "legacy"。

### 8.2 ANCHORED 诚实规则 (前端必须遵守)

```typescript
import { displayAnchorStatus, isAnchored } from '@/api/opsBusiness'

// 显示 anchor 状态时:
displayAnchorStatus(anchorStatus, txHash, blockNumber)
// 返回 'ANCHORED' 仅当 anchorStatus='ANCHORED' && txHash && blockNumber > 0
// 否则降级为 'PENDING_RECEIPT'

// 判定是否真正 ANCHORED:
isAnchored(anchorStatus, txHash, blockNumber)
// boolean
```

**禁止**: 直接显示后端返回的 `anchor_status` 字段而不校验 tx_hash / block_number

### 8.3 BACKEND_REQUIRED 处理

```typescript
import { isBackendRequired } from '@/api/opsBusiness'

try {
  const resp = await listDigitalKeyOpsRequests(...)
} catch (e) {
  if (isBackendRequired(e)) {
    // 显示 BACKEND_REQUIRED badge
    backendRequired.value = true
  }
}
```

### 8.4 Besu 共识不混淆 (前端必须遵守)

- V2X `support_count` 不叫 "链共识投票"
- V2X `TRUSTED` 不叫 "区块链 validator"
- V2X / Governance reputation 不叫 "Besu node rating"
- GovernanceView 必须区分 "Trusted Nodes (Besu/QBFT)" 和 "Business Reputation (vehicle/gateway/source)"

### 8.5 新增前端测试要求

以下测试用例需补充到 `apps/console-web` 测试套件:

1. DigitalKeyView 不再只依赖 ota_key_grants
2. V2xView 显示 candidate/event/reputation
3. GovernanceView 区分 Trusted Nodes 和 Business Reputation
4. OnChainChecked=false 不显示链上 PASS
5. tx_hash/block_number 缺失不显示 ANCHORED
6. 所有 BACKEND_REQUIRED 正确显示，不写 PASS

---

## 9. 文件清单

### 9.1 后端新增/修改

| 文件 | 操作 | 说明 |
|------|------|------|
| `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` | 修改 | up47/up48/up49 |
| `apps/cloud-api-go/internal/application/digitalkeyopssvc/service.go` | 新增 | DK 生命周期 service |
| `apps/cloud-api-go/internal/application/digitalkeyopssvc/service_test.go` | 新增 | 11 测试 |
| `apps/cloud-api-go/internal/application/v2xopssvc/service.go` | 新增 | V2X candidate ops service |
| `apps/cloud-api-go/internal/application/v2xopssvc/service_test.go` | 新增 | 13 测试 |
| `apps/cloud-api-go/internal/application/reputationsvc/service.go` | 新增 | Reputation service |
| `apps/cloud-api-go/internal/application/reputationsvc/service_test.go` | 新增 | 源码断言测试 |
| `apps/cloud-api-go/internal/http/handlers/handlers.go` | 修改 | Handlers struct 新增 3 service 字段 |
| `apps/cloud-api-go/internal/http/handlers/digital_key_ops.go` | 新增 | 8 DK ops handlers |
| `apps/cloud-api-go/internal/http/handlers/v2x_ops.go` | 新增 | V2X ops handlers (7 routes) |
| `apps/cloud-api-go/internal/http/handlers/governance_reputation.go` | 新增 | 5 governance reputation handlers |
| `apps/cloud-api-go/internal/http/router.go` | 修改 | 3 route groups (JWT 保护) |
| `apps/cloud-api-go/cmd/cloud-api/main.go` | 修改 | Service wiring + reputationClientAdapter |

### 9.2 前端新增/修改

| 文件 | 操作 | 说明 |
|------|------|------|
| `apps/console-web/src/api/opsBusiness.ts` | 新增 | DK/V2X/Governance ops API client + 类型 + helpers |
| `apps/console-web/src/views/digital-key/DigitalKeyView.vue` | 修改 | lifecycle tab (默认) + legacy fallback |
| `apps/console-web/src/views/v2x/V2xView.vue` | 重写 | candidates/events tab (默认) + sources fallback |
| `apps/console-web/src/views/governance/GovernanceView.vue` | 修改 | Business Reputation 面板 + Chain Checkpoint 状态 |
| `apps/console-web/src/views/overview/HealthSummaryView.vue` | 修改 | 业务状态机待处理面板 |
| `apps/console-web/src/views/audit/EntityPanoramaView.vue` | 修改 | Business Reputation 面板 |

---

## 10. 验收状态总结

| 模块 | 状态 | 说明 |
|------|------|------|
| Digital Key 状态机 | PARTIAL_PASS | 后端完整，Gateway C++ 校验 PARTIAL |
| V2X 状态机 | PASS | 后端完整，前端接入 |
| Governance 信誉分 | PARTIAL_PASS | 后端完整，链上 checkpoint NOT_CONFIGURED |
| 反模式 R1 (客户端自报告) | ELIMINATED (云端) | Gateway C++ 待跟进 |
| 反模式 R2 (身份未绑定) | ELIMINATED | JWT 强制 |
| 反模式 R3 (寄生表) | ELIMINATED | 独立表 |
| 反模式 R4 (空壳) | ELIMINATED | 完整 service + 测试 |
| 反模式 R5 (手工 SQL) | ELIMINATED | 全 service 路径 |
| 反模式 R6 (非原子) | ELIMINATED | FOR UPDATE + idempotency_key |
| 前端 ANCHORED 诚实 | PASS | displayAnchorStatus 全面板 |
| 前端 BACKEND_REQUIRED | PASS | 不伪造 PASS |
| 前端 Besu 不混淆 | PASS | 显式声明 |
| 3D 场景未改 | PASS | 硬约束遵守 |
| Dev/Debug 未回正式控制台 | PASS | 硬约束遵守 |
| Command AUD-09/10/11 | PLANNED | 硬约束遵守 |

**总体**: PARTIAL_PASS (后端状态机完整，Gateway C++ DK 校验 + 链上 checkpoint 待后续)
