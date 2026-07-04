> **HISTORICAL DOCUMENT — 此文档为历史审计记录，不代表当前系统状态**
>
> 本报告记录的是 2026-07-02 一次只读审计的即时快照结论。以下问题已在
> 后续迭代中修复，此文档仅作为审计历史保留。阅读本报告时，必须以
> `docs/reports/final_engineering_closure_report.md` 中的最新 AUD-01 ~ AUD-16
> 最终状态为准；本报告中任何与该 closure report 冲突的 OPEN / PARTIAL /
> FAIL 结论均已被后续修复取代，**不得继续作为当前缺陷引用**。
>
> 当前状态请参考 `docs/reports/final_engineering_closure_report.md`。
>
> 以下问题已在后续迭代中修复，此文档仅作为审计历史保留。

# AegisDrive 授权生命周期统一审计报告

> **历史文档说明（2026-07-03 更新）**：下文第 0 ~ 12 节为 2026-07-02 审计
> 当时的原始结论，未做内容删改。其中多项 CRITICAL / HIGH 缺陷已在后续
> 迭代中关闭（例如 OTA-GAP-01 StartCampaign 主路径已写 `ota_access_grants`、
> OTA-GAP-04 `_p0_promote_binding.py` 已迁移至 `test_only/`、BIND-GAP-01 同源
> 修复、CMD-GAP-03 `commandsPoll` 已改为返回 `PLANNED` 而非伪装 `NO_COMMAND`、
> DK-GAP-02/07 已新增独立 `digital_key_authorizations` 表等）。**判断某条目
> 当前是否仍然 OPEN，必须查阅 closure report，而非本节文字。**

- **审计日期**: 2026-07-02
- **审计性质**: 只读审计，本轮未修改任何生产代码
- **审计范围**: 7 个核心模块的授权生命周期（authorization lifecycle）正确性
- **审计触发**: OTA 车端闭环在 manifest/chunks/key-grant/install 阶段反复卡住，根因不是单点 SQL 缺失，而是跨模块的"授权生命周期"普遍未形成闭环。用户指示停止"在验证脚本里硬插 SQL"的打补丁方式，转为系统性审计。
- **审计方法**: 对每个模块逐一读取入口层、handler、worker、schema、测试代码，沿"创建→存储→校验→消费→撤销→审计"六阶段核对，记录 file:line 证据。
- **结论汇总（审计时快照，已被 closure report 取代）**: 见末尾"最终结论汇总表"。7 个模块中 0 个 PASS、5 个 PARTIAL、1 个 FAIL、1 个 PARTIAL（OTA 仍可在临时 SQL 补丁下跑通，但非系统修复）。**注意：这是 2026-07-02 审计当时的即时快照，不等于当前状态；当前状态以 `docs/reports/final_engineering_closure_report.md` 为准。**

---

## 0. 审计动机与统一缺陷模式

在 OTA 闭环验证中反复出现的失败（key-grant 404、PROFILE_STALE、PENDING_BINDING、容器密钥丢失、DB 公钥不匹配）表面上都是"缺一行 SQL / 缺一次 refresh"，但根因是 **AegisDrive 整体缺少"授权生命周期"作为一等概念**。本审计确认这一缺陷是**跨模块系统性问题**，不是 OTA 独有。

**重复出现的 6 类反模式**：

| 反模式 | 表现模块 | 危害 |
|---|---|---|
| **R1. 客户端自报告授权字段** | Digital Key、（V2X source_id 间接） | 恶意客户端可伪造 revoked/valid_until/status/scope/source_id |
| **R2. 请求体身份未绑定签名身份** | Evidence、V2X、Digital Key、Telemetry | 中间件校验了签名，handler 不比较 body 身份，跨实体冒充 |
| **R3. 授权数据寄生在功能表** | Digital Key（寄生 ota_key_grants）、OTA（CEK 材料与访问授权混表） | 语义混乱，撤销/续期难以原子表达 |
| **R4. 空壳入口/空壳 worker** | OTA StartCampaign、Command 全链、EnrollGatewayWrap | 路由存在但不创建授权/不下发命令，外部看起来"已实现" |
| **R5. 手工 SQL 提升状态** | Gateway binding（_p0_promote_binding.py）、OTA（验证脚本插 access grant） | 绕过 governance outbox 与合约，链上无锚定 |
| **R6. 评分/状态非原子更新** | V2X（evaluateTrust 三步非原子）、Telemetry、Command | 失败重试导致重复扣分/重复消费 |

**核心结论**：本项目的"授权生命周期"目前由**临时 SQL 脚本 + 客户端自报告 + 散落的 handler 副作用**支撑，**没有统一的授权服务层**。任何关键路径（OTA install、Digital Key 验钥、V2X 投票、Command 下发）的安全保证都建立在不稳固的基础上。

---

## 1. OTA 授权生命周期审计

**结论：PARTIAL**（可在临时 SQL 补丁下跑通端到端，但非系统修复；硬约束多项未满足）

### 1.1 授权生命周期流程（实际）

```
uploadRelease → INSERT ota_key_grants(scope_type='release_default', wrapped_data_key_b64)
                ↳ CEK 包装材料与访问授权混在同一张表
publishRelease → UPDATE status='PUBLISHED'
createCampaign → INSERT ota_campaigns（listCampaignTargetVehicles 在此调用，能解析目标车辆）
startCampaign  → UPDATE status='STARTED'（空壳：不创建 access grant，不写分发审计，不返回统计）
                                                         ↓
                                           [手动 SQL] create_access_grant()
                                           [手动 SQL] _p0_promote_binding.py 提升 binding
                                                         ↓
Gateway install → refresh_profile()（已修复 5min 窗口）→ binding_active() → manifest/chunks/key-grant/install
key-grant       → GetKeyGrant 查 scope_type IN ('vehicle','campaign','model') AND status='active' AND revoked=0
install落盘     → runtime/vehicles/{vid}/ota/{cid}/{rid}/install/ota_progress.json（已加 volume 持久化）
```

### 1.2 缺陷清单

#### CRITICAL

**[OTA-GAP-01] StartCampaign 是空壳，不系统性创建 vehicle-scoped access grant**
- 位置：[ota_extra.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/handlers/ota_extra.go) 第 345-367 行
- 证据：`StartCampaign` 仅 `UPDATE ota_campaigns SET status='STARTED', started_at=NOW()`（348-350）+ 写一条 audit log（356-360）+ 返回 `{campaign_id, status, started_at}`（362-366）。**未解析目标车辆、未为每辆车创建 access grant、未返回分发统计**。对比 `CreateCampaign`（267 行）调用了 `listCampaignTargetVehicles`，说明能力存在但未在 start 时调用。
- 危害：key-grant 必须有 vehicle/campaign/model scope 的 grant 才能返回 CEK，导致每次 OTA 都需手工 SQL 插入 grant。这正是用户反馈"停止打补丁"的根因。

**[OTA-GAP-02] ota_key_grants 表语义混用（CEK 包装材料 + 访问授权）**
- 位置：CEK 包装材料 INSERT 在 [otasvc/service.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/application/otasvc/service.go) 第 91-103 行（`scope_type='release_default'`，含 `wrapped_data_key_b64`/`key_wrap_algorithm`/`wrap_nonce_b64`/`wrap_auth_tag_b64`）；访问授权 INSERT 在 [ota_extra.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/handlers/ota_extra.go) 第 80-84 行（`scope_type IN ('campaign','model','vehicle')`，无 wrapped_data_key 字段）
- 危害：同一张表承载两种语义截然不同的数据。`keygrantsvc/service.go` 必须用 `scope_type` 分支区分处理逻辑，撤销一个不会撤销另一个，难以表达"撤销授权但保留 CEK 材料以便取证"或"轮换 CEK 但保留授权"等生命周期语义。

**[OTA-GAP-03] 手工 SQL 创建 access grant 绕过正式 service**
- 位置：[_p0_ota_docker_verify.py](file:///c:/Users/29170/Desktop/AegisDrive/scripts/_p0_ota_docker_verify.py) 中 `create_access_grant()` 调用 `POST /api/v1/ota/access-grants`，但该端点本身是临时拼接的 handler，未通过 campaign start 系统性触发
- 危害：违反用户明确的"禁止直接 SQL 创建 access grant"硬约束。验证脚本当成了系统修复。

#### HIGH

**[OTA-GAP-04] 手工 SQL 提升绑定绕过 governance outbox 与合约**
- 位置：[_p0_promote_binding.py](file:///c:/Users/29170/Desktop/AegisDrive/scripts/_p0_promote_binding.py) 第 122-148 行
- 证据：直接 `UPDATE vehicle_gateway_bindings SET status='ACTIVE', bind_tx_hash=?, bind_block_number=?`（135）、`UPDATE gateway_identities SET public_key_pem=?, public_key_fingerprint=?, key_status='ACTIVE'`（133）、`UPDATE gateways SET status='ACTIVE'`（137）。`bind_tx_hash` 用 Besu 零值自转账 tx 伪装锚定。
- 危害：绕过 governance_anchor_outbox 与治理合约，链上无真实绑定锚定，违反"未完成不能声称完成"硬约束。

**[OTA-GAP-05] EnrollGatewayWrap 是死代码**
- 位置：[vehicle.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/handlers/vehicle.go) 第 856 行定义；[router.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/router.go) 第 66 行实际注册的是 `EnrollGateway`（312 行）
- 危害：死代码混淆审计，且暗示曾存在包装层逻辑（可能含已被绕过的校验）。

#### MEDIUM

**[OTA-GAP-06] RevokeAuthorization 对数字 binding ID 硬 DELETE**
- 位置：[governance.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/handlers/governance.go) 第 277-285 行
- 证据：数字 ID 分支执行 `DELETE FROM vehicle_gateway_bindings WHERE id = ?`（279-281），与 `RevokeEntity`（189 行用 `UPDATE status='REVOKED'`）的软删除风格不一致
- 危害：binding 行被物理删除，审计链断裂，无法追溯历史；撤销后无法在 Evidence 中关联原 binding。

**[OTA-GAP-07] Gateway profile 5 分钟新鲜度窗口依赖调用方主动 refresh**
- 位置：[gateway_identity_manager.cpp](file:///c:/Users/29170/Desktop/AegisDrive/apps/gateway-cpp/src/gateway_identity_manager.cpp) `profile_ttl_seconds=300`；[gateway_api_routes.cpp](file:///c:/Users/29170/Desktop/AegisDrive/apps/gateway-cpp/src/gateway_api_routes.cpp) install 端点在 `binding_active()` 前调用 `refresh_profile()`（已修复）
- 现状：install 端点已修复，但其他安全关键端点（key-grant、manifest）未统一 refresh，存在同样的 stale 风险。

**[OTA-GAP-08] 验证脚本同时承担系统修复职责**
- 位置：[_p0_ota_docker_verify.py](file:///c:/Users/29170/Desktop/AegisDrive/scripts/_p0_ota_docker_verify.py) 全文
- 危害：脚本职责边界模糊。本应只是"正式 API 编排器"，实际承担了 access grant 创建、binding 提升、URL 拆分（CLOUD_API vs CLOUD_API_CONTAINER）等系统修复职责。

#### LOW

**[OTA-GAP-09] CLOUD_API_HOST vs CLOUD_API_CONTAINER 拆分靠脚本约定**
- 危害：容器内访问 `http://cloud-api:8000`、宿主机访问 `http://127.0.0.1:8000` 的区分靠脚本环境变量，未在 Gateway 配置中统一抽象。

**[OTA-GAP-10] key-grant 错误码未统一**
- 现状：key-grant 404 返回 "no scoped authorization"，未用标准化 `{code, message, reason, correlation_id, remediation}` 结构。

### 1.3 OTA 状态机与幂等性

- OTA campaign 状态机：`DRAFT → PUBLISHED → STARTED → COMPLETED/ABORTED` — 字段存在但 `STARTED → COMPLETED` 无 worker 驱动（无 campaign-worker）
- access grant 状态：`active → revoked` — 无 `expired` 自动迁移（依赖 worker 扫描，但 OTA 模块无对应 worker）
- 幂等性：`ota_key_grants.key_grant_id` UNIQUE，`ota_campaigns.campaign_id` UNIQUE — DDL 层幂等 OK

### 1.4 OTA 修复优先级（不在本次审计范围内，仅作收口提示）

- P0：`StartCampaign` 改为正式 service 方法，系统性解析目标车辆 + 幂等创建 vehicle-scoped access grant + 写分发审计 + 返回统计
- P0：拆表 — `ota_key_wraps`（CEK 包装材料）与 `ota_access_grants`（访问授权）分离
- P0：删除 `_p0_promote_binding.py` 的 SQL 提升路径，改为正式 governance outbox + 合约注册
- P1：`RevokeAuthorization` 数字 ID 分支改为软删除
- P1：所有安全关键 Gateway 端点统一在 `binding_active()` 前 `refresh_profile()`
- P1：删除 `EnrollGatewayWrap` 死代码
- P2：key-grant 错误响应改用标准化结构

---

## 2. Digital Key 授权生命周期审计

**结论：PARTIAL**（reactive worker 工程化良好，proactive 侧失管；最严重问题是客户端自报告授权字段）

### 2.1 授权生命周期流程（实际）

```
[创建] Cloud API handler 创建 ota_key_grants(scope_type='vehicle'/'campaign'/'model')
       ↳ 寄生在 OTA 的 ota_key_grants 表（R3 反模式）
[激活] 无显式激活步骤，INSERT 即 active
[使用] Gateway /api/v1/gateway/digital-key/request
       ↳ handler 从客户端 payload.authorization 提取 revoked/valid_until/status/scopes（R1 反模式）
       ↳ 不查 DB 核实
[撤销] digitalkey-worker 扫描 expires_at < NOW() → processRevocation
[审计] processAccessAudit 扫描过期密钥的异常访问
[扣分] processReputationPenalty 对过期密钥访问施加声誉扣分
[续期/预撤销/激活] 无（proactive 侧缺失）
```

### 2.2 缺陷清单

#### CRITICAL

**[DK-GAP-01] 网关 digital-key/request 信任客户端自报告授权字段**
- 位置：[gateway_api_routes.cpp](file:///c:/Users/29170/Desktop/AegisDrive/apps/gateway-cpp/src/gateway_api_routes.cpp) 第 352-372 行
- 证据：
  ```cpp
  const auto policy = payload->value("authorization", nlohmann::json::object());
  DigitalKeyRequest request{
      payload->value("authorization_id", ""),
      policy.value("status", ""),              // 359: 来自客户端
      ...
      scopes,                                   // 368: 来自客户端
      parse_timestamp_seconds(policy.value("valid_from", "")),
      parse_timestamp_seconds(policy.value("valid_until", "")), // 370: 来自客户端
      policy.value("revoked", false),           // 371: 来自客户端
  };
  ```
- 危害：恶意客户端可伪造 `revoked=false`、`valid_until=未来`、`status=ACTIVE`、`scopes=ADMIN` 等任意字段。仅在 373 行之后检查 `binding_active()` 和 vehicle/gateway 一致性，授权状态本身完全信任客户端。这是 R1 反模式的最严重实例。

**[DK-GAP-02] Digital Key 授权数据寄生在 ota_key_grants 表**
- 位置：与 OTA 共用 [ota_key_grants](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/infrastructure/migrations/migrations.go) 第 13 项 migration
- 危害：R3 反模式。Digital Key 的"车钥匙授权"与 OTA 的"CEK 包装材料"语义完全不同，却共用一张表。撤销 OTA 不应撤销 Digital Key，反之亦然，但当前 DDL 无法区分。worker 扫描 `expires_at` 时必须用 `scope_type` 过滤，逻辑脆弱。

#### HIGH

**[DK-GAP-03] digitalkey-worker 是 reactive-only，无 proactive 生命周期管理**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/digitalkey/worker.go) 第 3-5 行注释 + 第 48-52 行任务类型常量
- 证据：任务类型仅 `REVOCATION`、`ACCESS_AUDIT`、`REPUTATION` 三种，全部是"已过期/异常"响应式。`scanExpiredKeys`（234 行）仅扫 `expires_at < NOW()`。无 `ISSUE`、`RENEW`、`ACTIVATE`、`PRE_REVOKE` 等 proactive 任务类型。
- 危害：授权的创建、续期、预撤销完全由 API handler 即时处理，无后台 worker 保证时效性。例如：管理员撤销钥匙后，worker 不会主动同步到 Gateway 缓存，直到下一次过期扫描。

**[DK-GAP-04] 授权撤销状态不主动同步到 Gateway 缓存**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/digitalkey/worker.go) `processRevocation`（429 行）仅 UPDATE DB，无 Gateway 通知
- 危害：Gateway 端 `policy.value("revoked", false)` 仍读到旧值（因客户端自报告，见 DK-GAP-01）。撤销链路断裂。

#### MEDIUM

**[DK-GAP-05] 请求体身份未与签名身份交叉校验**
- 位置：[gateway_api_routes.cpp](file:///c:/Users/29170/Desktop/AegisDrive/apps/gateway-cpp/src/gateway_api_routes.cpp) digital-key/request handler
- 危害：R2 反模式。中间件校验签名，handler 不比较 body.vehicle_id 与签名身份。

**[DK-GAP-06] worker 不复验 vehicle/gateway 绑定状态**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/digitalkey/worker.go) `processRevocation`/`processAccessAudit`/`processReputationPenalty` 均不查 `vehicle_gateway_bindings.status`
- 危害：对已 REVOKED 绑定的 vehicle 仍执行声誉扣分，可能误伤。

**[DK-GAP-07] 无独立 digital_key_authorizations 表**
- 位置：migrations 仅 `digital_key_tasks` 表（第 34 项），无 `digital_key_authorizations` 表
- 危害：授权数据被迫寄生 ota_key_grants，无法表达 Digital Key 特有字段（如 key_serial、key_type=BLE/NFC/UWB、scope 详情）。

**[DK-GAP-08] 授权审计依赖 ota_key_grants.updated_at，无独立审计表**
- 危害：异常访问审计仅写 `digital_key_tasks.details` JSON，无结构化审计表，难以查询。

**[DK-GAP-09] worker 无 FOR UPDATE SKIP LOCKED（与 V2X 同问题）**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/digitalkey/worker.go) claimPending 用条件 UPDATE
- 危害：与 project_memory 第 38 行硬约束不一致（虽条件 UPDATE 可保证单行互斥，但偏离规范）。

#### LOW

**[DK-GAP-10]** TrustEvent 无独立表（同 V2X GAP-11）
**[DK-GAP-11]** expires_at 无自动迁移 active→expired 状态机（依赖 worker 扫描）
**[DK-GAP-12]** key 状态字段 `status` 与 `revoked` 冗余，易不一致
**[DK-GAP-13]** 无 key 轮换生命周期（key_rotation_events 表存在但 Digital Key 不接入）
**[DK-GAP-14]** scope 表达力弱（仅 JSON array of string，无 object-level 权限）
**[DK-GAP-15]** Web Console 无 Digital Key 授权视图端点

### 2.3 Digital Key 状态机

worker 状态机：`PENDING → CLAIMING → PROCESSING → PROCESSED / RETRYABLE_FAILED → FAILED` — 字段完整（worker_id/retry_count/next_retry_at/last_error 齐全），与 evidence-worker 模式一致 ✓

授权状态机：`active → revoked` — 二态过简，无 `expired`/`suspended`/`pending_revoke` 中间态

---

## 3. V2X 授权生命周期审计

**结论：PARTIAL**（4 CRITICAL + 2 HIGH + 5 MEDIUM + 2 LOW，共 13 个缺陷）

### 3.1 授权生命周期流程（设计 vs 实际）

**设计流程**：
```
车辆→Gateway 签名→ingress 校验→Redis Stream(vehicle.v2x.decision)
  →v2x-worker claim→TrustPolicy.Evaluate(身份门控→BANNED/ISOLATED→DENY+report v2x_rejected;
    LIMITED→CANDIDATE;ACTIVE/ACTIVE_WITH_MONITORING→CandidatePool.Vote BFT 投票)
  →reputation 更新(评分+服务权限原子联动)→TrustEvent 持久化→Evidence(UPLOADED)→evidence-worker 上链
```

**实际流程**：
```
ingress(server.go:176-246) 完成信封 HMAC/重放/去重/绑定校验 → Publish 到 Stream
  →worker.ProcessBatch(worker.go:207) → enqueueAndProcess(worker.go:232)
  →parseV2XEvent(worker.go:318) 信任 payload.source_id
  →insertV2XEvent(worker.go:374) INSERT...ON DUPLICATE KEY 幂等落库 CLAIMING
  →processEvent(worker.go:388) → claimEvent(worker.go:414) 条件 UPDATE→PROCESSING
  →handleEvent(worker.go:453):
      [事务A] evaluateTrust(worker.go:521-666)：
          - 读 identity_status 仅查 v2x_reputation，未联动 governance
          - 读 score/consecutive 无 FOR UPDATE
          - computeScoreDelta → UPSERT v2x_reputation → COMMIT
      [非事务] insertEvidence(worker.go:671-708) 写 evidence_events
      [非事务] UPDATE v2x_events SET PROCESSED(worker.go:462-491)
  →TrustPolicy.Evaluate / CandidatePool.Vote 从未被调用（死代码）
```

### 3.2 缺陷清单

#### CRITICAL

**[V2X-GAP-01] handleEvent 三步处理非原子，失败重试导致重复扣分**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/v2x/worker.go) 第 453-495（handleEvent）、521-666（evaluateTrust 在 662 COMMIT）、671-708（insertEvidence 独立写）、462-491（UPDATE PROCESSED 独立写）
- 危害：evaluateTrust 事务已提交（声誉分数+服务状态+TrustEvent 元数据已落库），随后 insertEvidence 与 UPDATE PROCESSED 失败时，行滞留 PROCESSING，5 分钟后 recoverStuck（288-301）重置为 CLAIMING，processEvent 重跑 evaluateTrust，**对同一事件再次施加 score delta**。R6 反模式。

**[V2X-GAP-02] v2x_reputation 读-改-写无行锁，同一 entity_id 并发事件丢失更新**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/v2x/worker.go) 第 570-572（SELECT 无 FOR UPDATE）、600-622（UPSERT 用 VALUES(score) 覆盖）
- 危害：两个 worker 并发处理同一 entity_id 的两个事件，都读到 score=50，各自计算 scoreAfter=35，第二个 UPSERT 覆盖第一个；event_count 累加正确但 score 只反映一次 delta。

**[V2X-GAP-03] TrustPolicy / CandidatePool 在生产路径中是死代码，BFT 法定人数与 LOW 节点排除未生效**
- 位置：[policy.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/v2x/policy.go) 第 139-430（定义）；[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/v2x/worker.go) 第 521-666（evaluateTrust 仅用 `decisionForStatus`，从不调用 TrustPolicy.Evaluate / CandidatePool.Vote）
- 证据：grep `TrustPolicy|CandidatePool|\.Evaluate\(|\.Vote\(` 在 `apps/cloud-workers-go` 下仅命中 `policy.go`（定义）与 `golden_test.go`（测试），worker.go 零调用
- 危害：BFT 加权法定人数未执行；`CanBeSupportNode`（policy.go:110-115）排除 LOW 信誉节点仅在 `CandidatePool.Vote`（policy.go:231）内生效，而 Vote 从未被调用，故 LOW 信誉车辆实际未被排除出 support 节点。违反 project_memory 第 31/37 行硬约束。

**[V2X-GAP-04] identity_status 永远是 ACTIVE，QUARANTINED/REVOKED 身份硬门控形同虚设**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/v2x/worker.go) 第 530-564（读取并门控）；[migrations.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/infrastructure/migrations/migrations.go) up37 第 394-400（仅添加列并 DEFAULT 'ACTIVE'）
- 证据：全仓库 grep `identity_status` 显示唯一写入点是 migration 默认值 'ACTIVE'；worker 只读不写；governance 的 `RevokeEntity`/`RevokeAuthorization` 写入 governance 表，不更新 `v2x_reputation.identity_status`
- 危害：project_memory 第 31 行"ban QUARANTINED/REVOKED vehicles from V2X services"在生产中完全未实现——身份门控分支（worker.go:538-564）永远不会被触发。

#### HIGH

**[V2X-GAP-05] BANNED/ISOLATED 实体仍接收正向分数更新，声誉-权限硬联动在 BANNED 路径断裂**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/v2x/worker.go) 第 566-622（evaluateTrust 仅在 538 检查 identityStatus，不检查 service_status）
- 危害：score=0（BANNED）的实体收到 "BSM"（正向事件）时，computeScoreDelta 返回 +0.5（785-786），UPSERT 后 score=0.5→状态翻转为 ISOLATED。worker 不拒绝、不 report v2x_rejected。被封禁实体可通过自投正向事件"洗白"声誉。违反 project_memory 第 12 行硬约束。

**[V2X-GAP-06] payload.source_id 未与已认证 envelope 身份绑定，跨实体声誉冒充**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/v2x/worker.go) 第 318-356（parseV2XEvent 信任 payload.source_id）；[server.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/vehicle-ingress-go/internal/ingress/server.go) 第 187-189（ingress 仅校验 envelope.vehicle_id==gateway 绑定，未校验 payload.source_id==envelope.vehicle_id）
- 危害：R2 反模式。持有效 HMAC 的恶意网关可投递 `source_id="VEH-OTHER"` 的事件，定向污染其他车辆的声誉。

#### MEDIUM

**[V2X-GAP-07] worker 不校验 event payload 签名，body 路径完全无身份来源**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/v2x/worker.go) 第 318-356；320-323（body 分支无 envelope、无签名、无身份绑定）

**[V2X-GAP-08] 未使用 FOR UPDATE SKIP LOCKED，偏离 project_memory 硬约束**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/v2x/worker.go) 第 414-449（claimEvent 用条件 UPDATE）；256-262（processRetryable 用普通 SELECT）

**[V2X-GAP-09] V2X API 缺失声誉/服务状态视图端点，违反 Web Console 显示约束**
- 位置：[router.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/router.go) 第 112-113（仅 `/v2x/candidates`）；[runtime.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/handlers/runtime.go) 第 620-625（GetV2XCandidates 从 evidence_events 查询而非 v2x_reputation）
- 危害：project_memory 第 13/22 行要求"Web Console 必须展示 vehicle/Gateway/V2X 实体声誉"，当前无 `/v2x/reputation`、`/v2x/events`、`/v2x/trust-events` 端点。

**[V2X-GAP-10] V2X API 写操作无细粒度权限控制**
- 位置：[router.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/router.go) 第 85-113（V2X 路由仅 JWT，无 RequirePermission）；对比 123-125（OTA 使用 RequirePermission）

**[V2X-GAP-11] TrustEvents 无独立审计表，仅通过 Evidence 间接持久化**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/v2x/worker.go) 第 685-704（TrustEvent payload 写入 evidence_events.data）

#### LOW

**[V2X-GAP-12] reasonCodeForEvent 对正向事件返回 V2X_CONSENSUS_REJECTED**
- 位置：[policy.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/v2x/policy.go) 第 89-92

**[V2X-GAP-13] 状态机 isValidTransition 仅在测试中定义，生产代码无集中校验**
- 位置：[worker_test.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/v2x/worker_test.go) 第 307-327（测试 helper）

### 3.3 V2X 状态机与测试

- 状态机字段完整（status/worker_id/retry_count/next_retry_at/last_error/processed_at）✓
- 幂等落库（event_id UNIQUE + ON DUPLICATE KEY）✓
- 指数退避 + 死信流 + recoverStuck ✓
- 评分算法与 Python 参考模型 golden 对齐 ✓
- **测试缺口**：无 DB 集成测试、无并发测试、无 BANNED 拒绝测试、无幂等重试测试、无 CandidatePool 接线测试。golden_test.go 测试的是死代码（GAP-03）。

---

## 4. Evidence / Anchor 授权生命周期审计

**结论：PARTIAL**（10 个缺陷，最严重是请求体身份未绑定签名身份）

### 4.1 授权生命周期流程（实际）

```
Gateway/vehicle → POST /api/v1/evidence/events
  ↳ middleware.GatewaySignature 校验 HMAC/ECDSA 签名（基于 gateway_identities 公钥）
  ↳ PostEvidenceEvent handler 从 body 读取 vehicle_id/gateway_id（R2 反模式）
  ↳ applyGatewayEvidenceSideEffects 用 body 身份写 gateways.last_seen_at 等
  ↳ INSERT evidence_events (anchor_status='UPLOADED')
  ↳ evidence-worker claim (FOR UPDATE SKIP LOCKED, BATCHING 中间态)
  ↳ anchor-worker claim → 调用 Besu 合约 → 写回 tx_hash/block_number
```

### 4.2 缺陷清单

#### CRITICAL

**[EV-GAP-01] 请求体身份未绑定签名身份**
- 位置：[evidence.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/handlers/evidence.go) 第 17-63（PostEvidenceEvent）、65-100（applyGatewayEvidenceSideEffects）
- 证据：
  ```go
  // 73-74: 身份从 raw（请求体）读取，非 ctx（中间件注入）
  vehicleID, _ := raw["vehicle_id"].(string)
  gatewayID, _ := raw["gateway_id"].(string)
  ```
- 危害：R2 反模式最严重实例。中间件校验签名，handler 不比较 body.vehicle_id/gateway_id 与 ctx 身份。持有效签名的 Gateway A 可投递 `vehicle_id=VEH_B` 的 Evidence，污染 B 的审计链。整个 Evidence 体系的"谁产生谁负责"假设破产。

**[EV-GAP-02] raw evidence ingress 部分仅结构化，未完成"runnable entry"**
- 位置：[evidence.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/handlers/evidence.go) 全文
- 危害：project_memory 明确"raw evidence ingress was previously only a structure and normalization (PARTIAL); must be completed to a runnable entry"。当前 PostEvidenceEvent 仅做 INSERT，无 Redis Streams 路由、无 dead-letter、无 normalize→evidence_events 转换的完整链路。

#### HIGH

**[EV-GAP-03] anchor-worker 无 FOR UPDATE SKIP LOCKED，与 evidence-worker 的 recoverStuckBatching 冲突**
- 位置：[anchor/worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/anchor/worker.go)
- 危害：project_memory 明确"anchor-worker 无 FOR UPDATE SKIP LOCKED，与 evidence worker 的 recoverStuckBatching 冲突"。两个 worker 可能争抢同一 batch。

**[EV-GAP-04] PENDING_RECEIPT 不依赖真实 receipt/block_number 写回**
- 位置：[anchor/worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/anchor/worker.go)
- 危害：project_memory 明确"PENDING_RECEIPT must rely on real receipt/block_number write-back"。当前允许 Besu 不可用时降级，可能导致"假锚定"。

#### MEDIUM

**[EV-GAP-05] evidence_events 无 source_id==签名身份 断言**
- 见 EV-GAP-01

**[EV-GAP-06] applyGatewayEvidenceSideEffects 副作用未在事务内**
- 位置：[evidence.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/handlers/evidence.go) 第 65-100
- 危害：副作用（UPDATE gateways.last_seen_at）与 INSERT evidence_events 不在同一事务，部分失败导致状态不一致。

**[EV-GAP-07] 无 evidence_events → vehicle/gateway binding 状态校验**
- 危害：已 REVOKED 绑定的 vehicle 仍可投递 Evidence，污染审计链。

**[EV-GAP-08] evidence_events 表无 retention/TTL**
- 危害：锚定完成后 evidence_events 行永久保留，无归档/清理策略。

**[EV-GAP-09] TrustEvent payload 仅存 evidence_events.data JSON，无独立 trust_events 表**
- 同 V2X GAP-11

**[EV-GAP-10] Evidence 与 OTA install 无显式关联字段**
- 危害：OTA install evidence 的 `event_type` 与 `ota_campaign_id`/`release_id` 无结构化关联，难以查询"某次 OTA 的 install evidence 链路状态"。

### 4.3 Evidence/Anchor 状态机

- evidence-worker：`UPLOADED → BATCHING → BATCHED → ANCHORING → ANCHORED` — BATCHING 中间态 + FOR UPDATE SKIP LOCKED ✓
- anchor-worker：`ANCHORING → ANCHORED / RETRYABLE_FAILED → FAILED` — 字段完整 ✓
- recoverStuckBatching 存在 ✓
- 主要问题在入口身份绑定（EV-GAP-01），不在 worker 本身

---

## 5. Command 授权生命周期审计

**结论：FAIL**（全链断裂：无 INSERT 路径、processAck 死代码、commandsPoll 硬编码空）

### 5.1 授权生命周期流程（实际）

```
[创建] 无 — 全代码库无 INSERT INTO cloud_commands
[下发] vehicle-ingress commandsPoll → 硬编码返回 commands=[]
[执行] 车辆永远拉取不到命令
[ACK]  vehicle-ingress → processAck（worker.go:436）— 死代码，无消费者
[超时] checkTimeouts 标记 TIMEOUT，但无可下发的命令来源
[审计] 无
```

### 5.2 缺陷清单

#### CRITICAL

**[CMD-GAP-01] 无 INSERT INTO cloud_commands 路径，整个下发链断裂**
- 位置：全 `apps/` 目录 grep `INSERT\s+INTO\s+cloud_commands` 返回 0 匹配
- 证据：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/command/worker.go) 仅执行 UPDATE（197-202、251-255、339-343、421-425、437-441、467-471、489-491、498-502 行）；`cloud_commands` 表仅在 [migrations.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/infrastructure/migrations/migrations.go) 第 318 行被 CREATE
- 危害：R4 反模式最严重实例。worker 工程化完整（状态机、retry、ack 字段全有），但永远没有行可消费。整个 Command 模块是空壳。

**[CMD-GAP-02] processAck 是死代码，ACK 流无消费者**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/command/worker.go) 第 436 行定义；`Run()` 主循环（150-191）仅调用 recoverStuck/checkTimeouts/claimPending/processPending，processPending（370）只调用 processCommand（398），从不调用 processAck
- 证据：全代码库 `processAck` 仅在 `worker_test.go:66`（测试）被引用
- 危害：即使有命令下发，车辆 ACK 也无人处理，命令状态永远停留在 DELIVERED，无法转 COMPLETED。

**[CMD-GAP-03] vehicle-ingress commandsPoll 硬编码返回空**
- 位置：[server.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/vehicle-ingress-go/internal/ingress/server.go) 第 149-174 行，硬编码在 169-173
- 证据：
  ```go
  protocol.WriteSuccess(w, nil, map[string]interface{}{
      "commands":        []interface{}{},        // 170: 硬编码空数组
      "poll_status":     "NO_COMMAND",           // 171
      "downlink_stream": "vehicle.command.downlink",
  })
  ```
- 危害：handler 完成身份/绑定校验后直接返回空，不查询 `cloud_commands` 表，不消费 Redis Stream。车辆侧永远拉取不到任何命令。

#### HIGH

**[CMD-GAP-04] 无命令创建 API 端点**
- 危害：Web Console / 运维工具无法下发命令。即使 worker 完美，也无命令可消费。

**[CMD-GAP-05] 无命令授权模型**
- 危害：project_memory 第 41 行"Command worker must handle cloud command delivery status, idempotent commands, timeouts, ack, retry, and failed states"——idempotent 要求 command_id UNIQUE（DDL 有），但无授权模型（谁能下发什么命令到哪辆车）。

#### MEDIUM

**[CMD-GAP-06] delivery 不真正下发**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/command/worker.go) processCommand 仅 UPDATE status=DELIVERED，不调用 vehicle-ingress 或 Redis Stream
- 危害：worker 标记 DELIVERED 但车辆永远收不到。

**[CMD-GAP-07] 无命令→Evidence 关联**
- 危害：command 的下发/ACK/超时不生成 Evidence，无审计链。

**[CMD-GAP-08] 无命令授权撤销链路**
- 危害：vehicle/gateway binding REVOKED 后，已 PENDING 的命令不自动取消。

#### LOW

**[CMD-GAP-09]** 无命令优先级字段
**[CMD-GAP-10]** 无命令批量下发

### 5.3 Command 状态机

worker 状态机定义完整：`PENDING → CLAIMING → PROCESSING → DELIVERED → COMPLETED / RETRYABLE_FAILED → FAILED / TIMEOUT` — 字段齐全（worker_id/retry_count/next_retry_at/last_error/ack_received/ack_data/timeout_at/delivered_at/acked_at/evidence_id）✓

**但状态机无任何行可驱动**（GAP-01），所有字段都是空转。

---

## 6. Telemetry 授权生命周期审计

**结论：PARTIAL**（7 个缺陷，worker 不复验授权、无保留策略）

### 6.1 授权生命周期流程（实际）

```
车辆→Gateway → Redis Stream(vehicle.telemetry.*)
  ↳ ingress 校验信封签名（不校验 telemetry payload 内容）
  → telemetry-worker ProcessBatch 消费
  → ProcessMessage → parseTelemetryMessage → ClassifyMessage → 分发
  → processHeartbeat / processSummary / processAnomaly / processRiskEvent
  → 直接 DB 写入（gateways.last_seen_at / telemetry_summaries）
  ↳ 不查 vehicle_gateway_bindings.status（R2 反模式）
  ↳ 不生成 Evidence（除 anomaly/risk 外）
  ↳ 无 TTL/retention/cleanup
```

### 6.2 缺陷清单

#### HIGH

**[TEL-GAP-01] worker 从 Stream 消费后不复验授权状态**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/telemetry/worker.go) 第 177（ProcessBatch）、222（ProcessMessage）、359（processHeartbeat）、385（processSummary）
- 证据：
  ```go
  // 222: ProcessMessage 直接解析→分类→分发，无任何授权检查
  func (w *Worker) ProcessMessage(ctx context.Context, msg bus.Message) error {
      tm, err := parseTelemetryMessage(msg)
      class := ClassifyMessage(tm)
      switch class {
      case ClassHeartbeat: w.processHeartbeat(ctx, tm)
  // 370: processHeartbeat 直接 UPDATE gateways，无绑定状态检查
  w.db.ExecContext(ctx, `UPDATE gateways SET last_seen_at = ?, online_status = 'ONLINE'...`)
  ```
- 危害：R2 反模式。已 REVOKED 绑定的 vehicle/gateway 仍可推送 telemetry，worker 仍 UPDATE gateways.last_seen_at，让 REVOKED 实体看起来"在线"。

**[TEL-GAP-02] 无 telemetry_summaries 保留策略**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/telemetry/worker.go) 全文件无 `DELETE FROM telemetry_summaries`、无 TTL、无 cleanup goroutine、无 cron
- 证据：所有操作是 `INSERT ... ON DUPLICATE KEY UPDATE`（390、419、467）+ `UPDATE ... SET evidence_id`（446、492）
- 危害：违反 project_memory 第 41 行"Telemetry must not implement full-vehicle real-time status reporting"与"Do not long-term store all vehicle real-time telemetry"硬约束。telemetry_summaries 表只增不减。

#### MEDIUM

**[TEL-GAP-03] payload 身份未与签名身份交叉校验**
- 同 EV-GAP-01、V2X-GAP-06

**[TEL-GAP-04] 无 anomaly/risk → Evidence 的统一关联字段**
- 位置：[worker.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/telemetry/worker.go) processAnomaly（419）、processRiskEvent（467）
- 危害：anomaly/risk 写 evidence_id 但无结构化关联（event_type/category），难以查询。

**[TEL-GAP-05] heartbeat 频率无去重**
- 危害：同一 vehicle 高频 heartbeat 重复 UPDATE gateways.last_seen_at，无幂等键。

**[TEL-GAP-06] Web Console 显示约束未明确**
- 危害：project_memory 第 28 行"Web Console must not display real-time telemetry panels for each vehicle"——当前 telemetry_summaries 表存在但 Web Console 是否展示未审计。

#### LOW

**[TEL-GAP-07]** 无 telemetry → reputation 联动（risk_event 不扣分）

### 6.3 Telemetry 状态机

telemetry-worker 是 stream-based，无 DB polling 状态机（不同于 command/digitalkey/v2x）。Stream ack 机制保证消费幂等 ✓。主要问题在授权复验（GAP-01）与保留策略（GAP-02）。

---

## 7. Gateway Binding / Enrollment 授权生命周期审计

**结论：PARTIAL**（10 个缺陷，最严重是手工 SQL 提升绑定 + EnrollGatewayWrap 死代码）

### 7.1 授权生命周期流程（实际）

```
[注册车辆] RegisterVehicle → INSERT vehicles(status=WAITING_GATEWAY) + INSERT gateway_enrollment_tokens
[生成密钥] Gateway 启动时如无 identity key 则生成 P-256（依赖 runtime 持久化）
[enrollment] Gateway POST /gateways/enroll
  ↳ EnrollGateway handler 校验 token + proof_of_possession
  ↳ INSERT gateway_identities + INSERT vehicle_gateway_bindings(status=ACTIVE)
  ↳ 写 governance_anchor_outbox（PENDING_SUBMIT）→ outbox-worker → Besu 合约
[提升] _p0_promote_binding.py 手工 SQL UPDATE bypass outbox（R5 反模式）
[profile] Gateway GET /gateways/{id}/profile → 返回 active_grants[]
[refresh] Gateway identity_manager_.refresh_profile()（已修复 install 端点）
[撤销] RevokeAuthorization 数字 ID 硬 DELETE binding（R6 反模式，OTA-GAP-06 同源）
```

### 7.2 缺陷清单

#### CRITICAL

**[BIND-GAP-01] 手工 SQL 提升绑定绕过 governance outbox 与合约**
- 位置：[_p0_promote_binding.py](file:///c:/Users/29170/Desktop/AegisDrive/scripts/_p0_promote_binding.py) 第 122-148 行
- 证据：
  ```python
  # 133: UPDATE gateway_identities
  f"UPDATE gateway_identities SET public_key_pem='{pk_escaped}', public_key_fingerprint='{fingerprint}', key_status='ACTIVE'..."
  # 135: UPDATE vehicle_gateway_bindings
  f"UPDATE vehicle_gateway_bindings SET status='ACTIVE', bind_tx_hash='{tx_hash_hex}', bind_block_number={block_number}..."
  # 137: UPDATE gateways
  f"UPDATE gateways SET status='ACTIVE' WHERE gateway_id='{GATEWAY_ID}'..."
  ```
- 执行方式：`docker exec aegisdrive-mysql mysql`（108-119）直接在 MySQL 容器内执行
- 危害：R5 反模式最严重实例。`bind_tx_hash` 用 Besu 零值自转账 tx 伪装锚定，绕过 governance_anchor_outbox 与治理合约。链上无真实绑定锚定，违反 project_memory"未完成不能声称完成"硬约束。与 OTA-GAP-04 同源。

**[BIND-GAP-02] 容器重建后密钥丢失（已部分修复但仍脆弱）**
- 位置：[docker-compose.aegisdrive-final.yml](file:///c:/Users/29170/Desktop/AegisDrive/infra/docker/docker-compose.aegisdrive-final.yml) gateway-cpp service volumes
- 现状：已添加 `../../runtime/gateway-cpp:/app/runtime` volume mapping（修复后），但 `_p0_promote_binding.py` 仍需手动同步 DB 公钥，说明持久化链路仍依赖人工干预

#### HIGH

**[BIND-GAP-03] EnrollGatewayWrap 是死代码**
- 位置：[vehicle.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/handlers/vehicle.go) 第 856 行定义；[router.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/router.go) 第 66 行实际注册 `EnrollGateway`（312 行）
- 证据：全 `cloud-api-go` 目录 grep `EnrollGatewayWrap` 仅 2 匹配（vehicle.go 854 注释 + 856 定义），无调用点
- 危害：R4 反模式。死代码暗示曾存在包装层逻辑（可能含已被绕过的校验），混淆审计。

**[BIND-GAP-04] RevokeAuthorization 对数字 binding ID 硬 DELETE**
- 位置：[governance.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/handlers/governance.go) 第 277-285 行
- 证据：
  ```go
  // 279-281: 硬 DELETE
  _, err := h.DB.ExecContext(r.Context(), `
      DELETE FROM vehicle_gateway_bindings WHERE id = ?
  `, bindingID)
  ```
- 危害：与 `RevokeEntity`（189 行用 `UPDATE status='REVOKED'`）软删除风格不一致。binding 行物理删除，审计链断裂，无法追溯历史。与 OTA-GAP-06 同源。

#### MEDIUM

**[BIND-GAP-05] enrollment 后 identity binding hash 写入 Evidence 或 on-chain registry 的链路不完整**
- 危害：project_memory 第 23 行"identity binding hash written to Evidence or on-chain identity registry"——governance_anchor_outbox 存在但被 _p0_promote_binding.py 绕过，实际链路未跑通。

**[BIND-GAP-06] profile 5 分钟新鲜度窗口依赖调用方主动 refresh**
- 位置：[gateway_identity_manager.cpp](file:///c:/Users/29170/Desktop/AegisDrive/apps/gateway-cpp/src/gateway_identity_manager.cpp) `profile_ttl_seconds=300`
- 现状：install 端点已修复，其他安全关键端点未统一 refresh

**[BIND-GAP-07] vehicle_gateway_bindings 状态机二态过简**
- 危害：仅 `ACTIVE`/`REVOKED`（+硬 DELETE），无 `PENDING_CHAIN`/`SUSPENDED`/`QUARANTINED` 中间态，无法表达"DB 已 ACTIVE 但链上未锚定"的过渡状态。

**[BIND-GAP-08] gateway_identities.key_status 与 bindings.status 冗余**
- 危害：两套状态字段易不一致，无统一状态机。

**[BIND-GAP-09] enrollment token 撤销链路不完整**
- 危害：token REVOKED 后 Gateway 仍可能用旧 token enroll（时间窗口内）。

#### LOW

**[BIND-GAP-10]** 无 binding 状态变更审计表（仅 operator_audit_logs）

### 7.3 Binding 状态机

- 当前：`WAITING_GATEWAY → ACTIVE → (DELETE)` — 缺中间态
- 应有：`WAITING_GATEWAY → PENDING_CHAIN → ACTIVE → SUSPENDED → REVOKED` — 与 governance outbox 联动

---

## 8. 跨模块缺陷模式汇总

将 7 个模块的缺陷按反模式归类，确认 R1-R6 是系统性问题：

| 反模式 | 涉及模块 | 缺陷编号 | 系统性修复方向 |
|---|---|---|---|
| **R1 客户端自报告授权字段** | Digital Key、V2X | DK-GAP-01, V2X-GAP-06 | 所有授权字段必须 DB 查询，禁止信任 payload |
| **R2 请求体身份未绑定签名身份** | Evidence、V2X、Digital Key、Telemetry | EV-GAP-01, V2X-GAP-06, DK-GAP-05, TEL-GAP-03 | 中间件注入 ctx 身份，handler 必须断言 body 身份==ctx 身份 |
| **R3 授权数据寄生功能表** | Digital Key、OTA | DK-GAP-02, OTA-GAP-02 | 拆表：每个授权域独立表 |
| **R4 空壳入口/空壳 worker** | OTA、Command、Gateway binding | OTA-GAP-01, CMD-GAP-01/02/03, BIND-GAP-03 | 删除死代码 + 实现完整链路或显式标记 PLANNED |
| **R5 手工 SQL 提升状态** | Gateway binding、OTA | BIND-GAP-01, OTA-GAP-03/04 | 禁止脚本直接 SQL，统一走 service + outbox |
| **R6 评分/状态非原子更新** | V2X、Evidence、Telemetry | V2X-GAP-01/02, EV-GAP-06 | 单一事务 + FOR UPDATE 行锁 |

---

## 9. 修复优先级建议（不在本次审计范围内，仅作收口提示）

### P0（阻断所有 PASS 声明）

1. **统一身份绑定**：所有安全关键 handler 在中间件后断言 `body.vehicle_id==ctx.vehicle_id`、`body.gateway_id==ctx.gateway_id`。覆盖 Evidence、V2X、Digital Key、Telemetry。修复 R2。
2. **Digital Key 禁止客户端自报告**：gateway_api_routes.cpp digital-key/request handler 必须从 DB 查询授权状态，禁止读取 payload.authorization。修复 R1。
3. **V2X worker 接入 TrustPolicy/CandidatePool**：worker.evaluateTrust 必须调用 TrustPolicy.Evaluate + CandidatePool.Vote，或在 handleEvent 前置调用。修复 V2X-GAP-03。
4. **V2X evaluateTrust + insertEvidence + UPDATE PROCESSED 单事务**：修复 V2X-GAP-01。
5. **V2X v2x_reputation SELECT...FOR UPDATE**：修复 V2X-GAP-02。
6. **V2X identity_status 写入链路**：governance RevokeEntity/RevokeAuthorization 同步更新 v2x_reputation.identity_status。修复 V2X-GAP-04。
7. **V2X BANNED/ISOLATED 拒绝正向事件**：worker.evaluateTrust 对 service_status∈{BANNED,ISOLATED} DENY + report v2x_rejected。修复 V2X-GAP-05。
8. **OTA StartCampaign 系统性创建 access grant**：修复 OTA-GAP-01。
9. **删除 _p0_promote_binding.py SQL 提升路径**：改正式 governance outbox + 合约。修复 BIND-GAP-01、OTA-GAP-04。
10. **Command 完整链路或显式标记 PLANNED**：实现 INSERT 路径 + commandsPoll 查询 + processAck 接线，或标记 PLANNED 不假装已实现。修复 CMD-GAP-01/02/03。

### P1

11. **拆表**：`ota_key_wraps`（CEK 材料）与 `ota_access_grants`（访问授权）分离；`digital_key_authorizations` 独立表。修复 R3。
12. **Telemetry worker 复验授权 + 保留策略**：修复 TEL-GAP-01/02。
13. **RevokeAuthorization 软删除**：修复 BIND-GAP-04、OTA-GAP-06。
14. **所有安全关键 Gateway 端点统一 refresh_profile**：修复 BIND-GAP-06、OTA-GAP-07。
15. **删除 EnrollGatewayWrap 死代码**：修复 BIND-GAP-03。
16. **anchor-worker FOR UPDATE SKIP LOCKED**：修复 EV-GAP-03。

### P2

17. **标准化错误响应**：所有 API 错误用 `{code, message, reason, correlation_id, remediation}`。
18. **TrustEvents 独立审计表**：修复 V2X-GAP-11、EV-GAP-09。
19. **状态机集中校验**：修复 V2X-GAP-13。
20. **retention/TTL 策略**：telemetry_summaries、evidence_events。
21. **Web Console 授权视图端点**：V2X reputation、Digital Key 授权。

---

## 10. 测试覆盖分析

| 模块 | 单元测试 | DB 集成测试 | 并发测试 | 端到端测试 | 死代码测试 |
|---|---|---|---|---|---|
| OTA | 部分 | ✗ | ✗ | ✓（验证脚本，但含 SQL 补丁） | ✗ |
| Digital Key | ✓（worker 逻辑） | ✗ | ✗ | ✗ | ✗ |
| V2X | ✓（worker 逻辑 + golden 对齐） | ✗ | ✗ | ✗ | ✓（golden_test 测死代码） |
| Evidence/Anchor | ✓（worker 逻辑） | ✗ | ✗ | 部分（_p0_ota_docker_verify 含 evidence 验证） | ✗ |
| Command | ✓（worker 逻辑） | ✗ | ✗ | ✗ | ✗ |
| Telemetry | ✓（worker 逻辑） | ✗ | ✗ | ✗ | ✗ |
| Gateway binding | ✓（enrollment 逻辑） | ✗ | ✗ | ✓（_p0_promote_binding 脚本） | ✗ |

**共性缺口**：
- 无 DB 集成测试（claimEvent/evaluateTrust 等真实 SQL 路径未测）
- 无并发测试（V2X-GAP-02 丢失更新无回归保护）
- 无身份绑定测试（R2 反模式无回归保护）
- V2X golden_test 测的是死代码（GAP-03），测试通过≠生产正确

---

## 11. 最终结论汇总表

| 模块 | 结论 | CRITICAL | HIGH | MEDIUM | LOW | 主要根因 |
|---|---|---|---|---|---|---|
| OTA | **PARTIAL** | 3 | 2 | 3 | 2 | StartCampaign 空壳 + 表语义混用 + 手工 SQL |
| Digital Key | **PARTIAL** | 2 | 2 | 5 | 6 | 客户端自报告 + 寄生表 + reactive-only |
| V2X | **PARTIAL** | 4 | 2 | 5 | 2 | TrustPolicy 死代码 + 非原子更新 + identity_status 永远 ACTIVE |
| Evidence/Anchor | **PARTIAL** | 2 | 2 | 6 | 0 | 请求体身份未绑定签名 + anchor-worker 无 SKIP LOCKED |
| Command | **FAIL** | 3 | 2 | 3 | 2 | 无 INSERT 路径 + processAck 死代码 + commandsPoll 硬编码空 |
| Telemetry | **PARTIAL** | 0 | 2 | 4 | 1 | worker 不复验授权 + 无保留策略 |
| Gateway binding | **PARTIAL** | 2 | 2 | 4 | 1 | 手工 SQL 提升绑定 + EnrollGatewayWrap 死代码 + 硬 DELETE |
| **合计** | **0 PASS / 6 PARTIAL / 1 FAIL** | **16** | **14** | **30** | **14** | — |

**总判定（审计时快照，已被 closure report 取代）**：AegisDrive 在 2026-07-02 审计当时**没有任何模块达到 PASS**。授权生命周期作为一等概念**系统性缺失**。Command 模块 FAIL（空壳），其余 6 个模块 PARTIAL（可在临时补丁下跑通，但非系统修复）。**注意：此判定是审计当时的即时快照；后续迭代已关闭多项 CRITICAL / HIGH 缺陷（详见 `docs/reports/final_engineering_closure_report.md`），本段不得作为当前系统状态引用。**

**与 project_memory 硬约束对照**（关键项）：

| 硬约束 | 满足情况 | 缺陷 |
|---|---|---|
| V2X reputation must be hard-linked with service permissions | 未满足 | V2X-GAP-05 |
| ban QUARANTINED/REVOKED vehicles from V2X services | 未满足 | V2X-GAP-04 |
| exclude LOW reputation vehicles from V2X support nodes | 未满足 | V2X-GAP-03 |
| v2x-worker must call CandidatePool, trust_policy, reputation | 未满足 | V2X-GAP-03 |
| FOR UPDATE SKIP LOCKED 或消息队列 ack 机制 | 部分满足 | V2X-GAP-08, EV-GAP-03 |
| Web Console 必须展示 V2X 实体声誉 | 未满足 | V2X-GAP-09 |
| TrustEvents must enter Evidence or audit | 形式满足 | V2X-GAP-11 |
| Digital Key worker 主动侧（续期/预撤销/激活） | 未满足 | DK-GAP-03 |
| Command worker 必须处理 delivery/ack/timeout/retry/failed | 未满足 | CMD-GAP-01/02/03 |
| Telemetry must not long-term store all real-time telemetry | 未满足 | TEL-GAP-02 |
| Gateway critical requests must be signed with full AEGIS-SIGN-V1 fields | 部分满足 | R2 跨模块 |
| Cloud API must verify signatures; verification failures must be rejected | 部分满足 | R2 跨模块 |
| Raw evidence ingress must validate vehicle_id/gateway_id/fingerprint/signature and deduplicate | 部分满足 | EV-GAP-01/02 |
| Do not falsely mark PASS | 本报告遵守 | — |

---

## 12. 审计边界声明

- 本审计为**只读审计**，未创建或修改任何生产代码。
- 本审计**仅创建一个文件**：本报告 `docs/audit/authorization_lifecycle_audit.md`。
- 本审计**不在 OTA 模块做修复实施**（用户明确指示"先做全链路审计，不要马上改代码"）。
- 本审计的修复优先级建议（第 9 节）**仅作收口提示**，实际修复需在后续阶段按 P0→P1→P2 顺序执行。
- 本审计**未运行任何测试**，测试覆盖分析基于代码阅读。
- 本审计**未验证 Docker/build**，相关声明需后续阶段验证。

---

**审计完成（2026-07-02，历史快照）。** 后续 P0→P1→P2 修复实施已在多次迭代中推进，AUD-01 ~ AUD-16 的当前最终状态见 `docs/reports/final_engineering_closure_report.md`。本报告自此仅作审计历史保留，不再作为当前系统状态的权威来源。
