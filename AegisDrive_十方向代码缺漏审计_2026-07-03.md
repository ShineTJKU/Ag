# AegisDrive 十方向代码缺漏审计

- 审计日期：2026-07-03
- 审计方式：只读代码审计，未修改生产代码、测试代码、配置或脚本
- 输出目标：按 10 个工程方向复核当前代码是否仍有缺漏；每个问题精确到文件、函数/方法、关键行号与生产路径判断
- 状态口径：`CLOSED` 表示当前代码层面已闭合；`PARTIAL` 表示有实现但缺生产闭环或真实验证；`OPEN` 表示仍有明确缺口；`PLANNED` 表示代码主动声明未实现

---

## 0. 总结

当前代码比旧审计时已有明显改动，不能再沿用“全部未实现”的旧结论。已闭合或明显缓解的点包括：

- OTA `StartCampaign` 已不再是空壳，当前会解析目标车辆、查 active gateway binding、写 legacy grant 并 dual-write `ota_access_grants`。
- V2X worker 已将 trust evaluation、reputation update、Evidence insert、`PROCESSED` 状态更新放入单事务，并使用 `FOR UPDATE`。
- Telemetry worker 已在处理前复验 binding，并增加 retention cleanup 与 heartbeat dedup。
- Digital Key 已有 `digital_key_authorizations` 独立授权表、Cloud API handler、Gateway profile 授权读取。
- Command 模块已诚实标注 `PLANNED`，不会再伪装成正常 `NO_COMMAND`。

仍需重点关注的缺漏：

| 方向 | 结论 | 最关键缺漏 |
|---|---:|---|
| 1. 测试体系 | OPEN | 多数是源码结构/单元/golden 测试，缺真实 MySQL/Redis/Besu/Docker 多实例并发与失败恢复 |
| 2. 死代码/假完成 | OPEN | Command 仍无生产闭环；`processAck` 无生产调用；旧文档仍有过期结论 |
| 3. 脚本越权 | OPEN | `_p0_promote_binding.py` 仍直接 SQL 提升 Gateway Binding 状态 |
| 4. 数据模型 | PARTIAL | 新表已建，但 OTA/Digital Key 仍保留 `ota_key_grants` legacy 读写路径 |
| 5. 状态机 | PARTIAL | Worker 状态机较完整，但 Gateway Binding / OTA campaign / Command 生产状态迁移仍不完整 |
| 6. 事务并发 | PARTIAL | V2X/Command/DigitalKey/Telmetry 部分代码已补，但缺真实 DB 并发验证 |
| 7. 容器交付 | PARTIAL | final compose 较完整，但 compose 矩阵过多、镜像 `latest`、runtime/key 边界仍需收口 |
| 8. 文档一致性 | OPEN | `high_concurrency_vehicle_cloud_design.md` 仍称多个 worker 未实现/partial，和当前 compose/代码不一致 |
| 9. 可观测性 | PARTIAL | 有 correlation_id/DLQ/部分 metrics，但缺统一 backlog、latency、retry、receipt 指标 |
| 10. 配置密钥 | PARTIAL | runtime volume 已挂载，但脚本仍可手工同步 key/profile/DB 状态；缺冲突检测 |

---

## 1. 测试体系不完整

### 1.1 结论

`OPEN`。当前仓库测试数量不少，但仍缺证明真实业务系统正确性的测试层：真实 MySQL/Redis/Besu/Docker 网络、多 worker 并发、失败恢复、端到端验收和容量报告。

### 1.2 代码/测试证据

| 证据 | 位置 | 判断 |
|---|---|---|
| V2X 事务测试主要是源码结构断言 | `apps/cloud-workers-go/internal/v2x/worker_p0_test.go`，围绕 `handleEvent` / `evaluateTrustInTx` / `insertEvidenceInTx` 的源码结构 | 能防止代码回退，但不能证明真实 MySQL 并发行为 |
| Command PLANNED 测试是源码/文本防伪 | `apps/cloud-workers-go/internal/command/worker_planned_test.go` | 有价值，但不是生产下发 E2E |
| Telemetry retention/binding 测试检查 query/call | `apps/cloud-workers-go/internal/telemetry/worker_test.go:494`、`:516`、`:585`、`:597` | 证明结构存在，不证明真实 retention 行为 |
| Digital Key sweep 测试检查 query/call | `apps/cloud-workers-go/internal/digitalkey/worker_test.go:332`、`:385` | 证明新表 sweep 存在，不证明 Gateway profile 撤销同步 |
| `commandsPoll` 测试要求 PLANNED | `apps/vehicle-ingress-go/internal/ingress/server_test.go:188`、`:206`、`:209`、`:212` | 证明不假装完成，未证明命令链路完成 |
| 高并发报告仍为 PARTIAL | `docs/reports/high_concurrency_refactor_validation.md:5`、`:33`、`:157-163` | 文档明确高并发尚未完成 |

### 1.3 仍缺测试

- OTA：
  - `Handlers.StartCampaign` 重复调用真实 MySQL 测试：`ota_key_grants` 与 `ota_access_grants` 幂等一致。
  - `KeyGrantService.GetKeyGrant` 在新表存在/缺失/dual-write 失败时的真实 DB 行为。
- V2X：
  - 多 worker 并发处理同一 `entity_id`，验证 score、event_count、Evidence 不重复。
  - Redis Stream redelivery / DB retry / worker crash 后不重复扣分。
- Digital Key：
  - `sweepExpiredAuthorizations` 后 Gateway profile 不再发出 active grant。
  - legacy `scanExpiredKeys` 不误处理 OTA grant。
- Command：
  - 目前无可测生产闭环，因为生产链未实现。
- Telemetry：
  - retention 真实删除、Evidence-linked row 保留、多 worker heartbeat dedup。
- Capacity：
  - 100/500/1000 并发车辆，P95/P99、Redis backlog、worker drain time、DLQ 数量。

---

## 2. 死代码、空壳入口和假完成

### 2.1 Command 仍是 PLANNED，不是完成能力

- 状态：`PLANNED / OPEN`
- 文件：`apps/cloud-workers-go/internal/command/worker.go`
- 函数：
  - `Worker.Run`，`apps/cloud-workers-go/internal/command/worker.go:163`
  - `Worker.processCommand`，`apps/cloud-workers-go/internal/command/worker.go:425`
  - `Worker.processAck`，`apps/cloud-workers-go/internal/command/worker.go:448`
- 证据：
  - `worker.go:9-18` 明确写明 producer/dispatcher side 未实现。
  - `worker.go:12` 写明没有 Cloud API handler enqueue command，即没有生产 `INSERT INTO cloud_commands`。
  - `worker.go:14-15` 写明 `vehicle-ingress commandsPoll` 是 stub，ACK 未接入 `processAck`。
  - `processCommand` 注释 `worker.go:420-424` 表明当前只是“simulates delivery”，实际只把 DB row 标为 `DELIVERED`。
- 风险：
  - 只要没有 command create API、dispatcher、poll 查询、ack 回写，就不能称 Command 已完成。
- 当前好的一面：
  - 该模块已经显式标 `PLANNED`，不再伪装成 PASS。

### 2.2 Vehicle Ingress command poll 是诚实 stub

- 状态：`PLANNED`
- 文件：`apps/vehicle-ingress-go/internal/ingress/server.go`
- 函数：`Server.commandsPoll`，`server.go:199`
- 证据：
  - `server.go:184-198` 注释明确 STUB / PLANNED。
  - `server.go:230-233` 返回 `poll_status=PLANNED`，`planned_reason=command dispatcher not implemented...`。
- 风险：
  - UI/API 文档必须继续展示为 PLANNED，不能因为有 endpoint 就显示为“命令下发完成”。

### 2.3 旧审计报告已过期但仍在 docs 中

- 状态：`OPEN`
- 文件：`docs/audit/authorization_lifecycle_audit.md`
- 证据：
  - 仍写 `StartCampaign` 空壳、V2X 无 `FOR UPDATE`、anchor-worker 无 SKIP LOCKED 等旧结论。
  - 当前代码中这些点已有不同程度修复。
- 风险：
  - 答辩/交付时文档和代码互相打架。

---

## 3. 脚本越权承担生产逻辑

### 3.1 `_p0_promote_binding.py` 仍可直接提升绑定状态

- 状态：`OPEN / CRITICAL`
- 文件：`scripts/_p0_promote_binding.py`
- 入口/脚本说明：`scripts/_p0_promote_binding.py:32`
- 直接 SQL：
  - `scripts/_p0_promote_binding.py:143`：直接 `UPDATE gateway_identities`
  - `scripts/_p0_promote_binding.py:145`：直接 `UPDATE vehicle_gateway_bindings SET status='ACTIVE', bind_tx_hash=..., bind_block_number=...`
  - `scripts/_p0_promote_binding.py:147`：直接 `UPDATE gateways SET status='ACTIVE'`
- 风险：
  - 绕过 `Handlers.EnrollGateway`、governance outbox、contract receipt、audit evidence。
  - `bind_tx_hash` / `bind_block_number` 可以被脚本填入，无法证明来自正式链上锚定路径。
- 结论：
  - 这是当前最明确的“脚本越权承担生产逻辑”遗留缺口。
- 建议：
  - 删除该脚本，或移入 `deprecated/manual_recovery/` 并默认不可执行。
  - CI 加扫描规则：禁止脚本直接 `UPDATE vehicle_gateway_bindings SET status='ACTIVE'`。

### 3.2 验证/检查脚本仍依赖直连 MySQL

- 状态：`PARTIAL`
- 文件：
  - `scripts/acceptance/acceptance.ps1:51`
  - `scripts/acceptance/acceptance.ps1:56`
  - `scripts/_verify_go_final.py`
  - `scripts/_test_secret_scan.py`
- 判断：
  - 只读 SQL 查询用于验证可接受。
  - 直接改状态的脚本不可接受，尤其是 `_p0_promote_binding.py` 与 `scripts/_test_revoked.py` 这类会 UPDATE 状态的测试脚本必须隔离到 test-only。

---

## 4. 数据模型混乱与兼容期遗留

### 4.1 OTA 新表已建，但 legacy `ota_key_grants` 仍在生产读写

- 状态：`PARTIAL`
- 新表证据：
  - `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go:556`：`CREATE TABLE IF NOT EXISTS ota_access_grants`
  - `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go:579`：`CREATE TABLE IF NOT EXISTS ota_key_wraps`
- legacy 仍在：
  - `apps/cloud-api-go/internal/http/handlers/ota_extra.go:81`，函数 `Handlers.CreateAccessGrant`：写 `ota_key_grants`
  - `apps/cloud-api-go/internal/http/handlers/ota_extra.go:414`，函数 `Handlers.StartCampaign`：仍先写 legacy `ota_key_grants`
  - `apps/cloud-api-go/internal/http/handlers/ota_extra.go:434`，函数 `Handlers.StartCampaign`：再 dual-write `ota_access_grants`
  - `apps/cloud-api-go/internal/application/keygrantsvc/service.go:146`，函数 `KeyGrantService.GetKeyGrant`：fallback 查 legacy `ota_key_grants`
  - `apps/cloud-api-go/internal/application/keygrantsvc/service.go:190`，函数 `KeyGrantService.GetKeyGrant`：CEK wrap material 仍从 legacy `ota_key_grants` 查 release_default
  - `apps/cloud-api-go/internal/application/keygrantsvc/service.go:230`，函数 `KeyGrantService.GetKeyGrant`：`UPDATE ota_key_grants SET used_at`
- 风险：
  - `ota_key_grants` 仍同时承担授权、CEK 包装材料、legacy 兼容，撤销/续期/归档语义仍混。
- 结论：
  - 拆表只是进入兼容期，不能判定数据模型已完全收口。

### 4.2 `CreateAccessGrant` 未同步迁移到新授权表

- 状态：`OPEN`
- 文件：`apps/cloud-api-go/internal/http/handlers/ota_extra.go`
- 函数：`Handlers.CreateAccessGrant`，`ota_extra.go:20`
- 证据：`ota_extra.go:81` 只 `INSERT INTO ota_key_grants`，未见 `ota_access_grants` dual-write。
- 风险：
  - 从 `/api/v1/ota/access-grants` 创建的授权仍是 legacy-only。
  - `GetKeyGrant` 会 fallback 成功，掩盖新表未写的问题。
- 建议：
  - 让 `CreateAccessGrant` 直接写 `ota_access_grants`，或至少 dual-write 并返回新表 `grant_id`。

### 4.3 Digital Key 独立表已建，但 worker 仍扫旧 OTA 表

- 状态：`PARTIAL / OPEN`
- 新表证据：
  - `apps/cloud-api-go/internal/http/handlers/digital_key_authorizations.go:31`：`Handlers.CreateDigitalKeyAuthorization`
  - `apps/cloud-api-go/internal/http/handlers/digital_key_authorizations.go:193`：`Handlers.RevokeDigitalKeyAuthorization`
  - `apps/cloud-workers-go/internal/digitalkey/worker.go:898`：`Worker.sweepExpiredAuthorizations`
  - `apps/cloud-workers-go/internal/digitalkey/worker.go:936`：更新 `digital_key_authorizations`
- 旧表遗留：
  - `apps/cloud-workers-go/internal/digitalkey/worker.go:242`：`Worker.scanExpiredKeys`
  - `apps/cloud-workers-go/internal/digitalkey/worker.go:229`：`FROM ota_key_grants`
  - `apps/cloud-workers-go/internal/digitalkey/worker.go:437`：`Worker.processRevocation`
  - `apps/cloud-workers-go/internal/digitalkey/worker.go:442`：`UPDATE ota_key_grants`
  - `apps/cloud-workers-go/internal/digitalkey/worker.go:507`：`SELECT expires_at FROM ota_key_grants`
- 风险：
  - Digital Key 生命周期仍可能误触 OTA grant。
  - 新旧授权来源不一致时，Gateway profile 与 worker 处理可能不一致。
- 建议：
  - 将 `scanExpiredKeys` 与 `processRevocation` 从 `ota_key_grants` 迁出；旧逻辑只保留为 migration/backfill 工具，不在长期 worker 中运行。

---

## 5. 状态机设计不统一

### 5.1 OTA campaign 状态机仍未完整闭环

- 状态：`PARTIAL`
- 文件：`apps/cloud-api-go/internal/http/handlers/ota_extra.go`
- 函数：
  - `Handlers.StartCampaign`，`ota_extra.go:361`
  - `Handlers.PauseCampaign`
  - `Handlers.RevokeCampaign`
- 已有：
  - `StartCampaign` 会设 `STARTED` / `STARTED_WITH_ERRORS`，并统计授权创建。
- 缺口：
  - 未看到 campaign worker 驱动 `STARTED -> COMPLETED/FAILED`。
  - OTA install result 与 campaign `completed_count/failed_count` 的正式汇总链路需继续核对。
- 风险：
  - 活动启动和授权创建已完成，但活动完成态可能仍靠外部脚本/人工统计。

### 5.2 Gateway Binding 状态机仍可被脚本绕过

- 状态：`PARTIAL / OPEN`
- 正式路径：
  - `apps/cloud-api-go/internal/http/handlers/vehicle.go:311`：`Handlers.EnrollGateway`
  - `apps/cloud-api-go/internal/http/handlers/vehicle.go:652`：`Handlers.GetGatewayProfile`
  - `apps/cloud-api-go/internal/http/handlers/governance.go:266`：`Handlers.RevokeAuthorization`
  - `governance.go:287`：软撤销 binding
- 绕过路径：
  - `scripts/_p0_promote_binding.py:145` 直接写 `ACTIVE`
- 缺口：
  - 状态机应明确 `WAITING_GATEWAY -> PENDING_CHAIN -> ACTIVE -> SUSPENDED -> REVOKED`。
  - 代码里仍有脚本可把状态跳到 ACTIVE。

### 5.3 Command 状态机是 consumer-only

- 状态：`PLANNED`
- 文件：`apps/cloud-workers-go/internal/command/worker.go`
- 函数：
  - `Worker.claimPending`，`worker.go:311`
  - `Worker.processCommand`，`worker.go:425`
  - `Worker.processAck`，`worker.go:448`
- 缺口：
  - 无生产 producer，因此状态机没有真实业务流驱动。
  - `processAck` 无生产调用。

---

## 6. 事务边界与并发一致性

### 6.1 V2X 代码层面已修复，但缺真实并发验证

- 状态：`PARTIAL`
- 文件：`apps/cloud-workers-go/internal/v2x/worker.go`
- 函数：
  - `Worker.handleEvent`，`worker.go:494`
  - `Worker.evaluateTrustInTx`，`worker.go:588`
  - `Worker.insertEvidenceInTx`，`worker.go:730`
- 证据：
  - `worker.go:507`：`SELECT status FROM v2x_events ... FOR UPDATE`
  - `worker.go:612-613`：`FROM v2x_reputation WHERE entity_id = ? FOR UPDATE`
  - `worker.go:518-522`：同一 tx 内执行 evaluate 和 evidence insert
  - `worker.go:720` 注释明确由 caller 统一 commit
- 判断：
  - 旧问题“evaluateTrust、insertEvidence、UPDATE PROCESSED 分离”在代码层面已缓解。
- 仍缺：
  - 真实 MySQL 多连接、多 worker 并发测试。
  - worker crash / transaction rollback 后重试不重复扣分的运行时验证。

### 6.2 Digital Key reputation penalty 仍需并发验证

- 状态：`PARTIAL`
- 文件：`apps/cloud-workers-go/internal/digitalkey/worker.go`
- 函数：`Worker.processReputationPenalty`，`worker.go:578`
- 风险：
  - 该函数使用 upsert 扣分后再读 score、再更新 level/status。虽然 SQL 更新分数是原子的，但“读 score -> 算 level -> update level/status”与并发扣分之间仍需真实 DB 测试证明不会写回过期 level。
- 建议：
  - 将 score、level、service_status 更新尽量合并到单 SQL 或事务内 `SELECT ... FOR UPDATE`。

### 6.3 Command / Digital Key claim 已有 `FOR UPDATE SKIP LOCKED`

- 状态：`CLOSED at code level / PARTIAL at validation level`
- 证据：
  - `apps/cloud-workers-go/internal/command/worker.go:311`：`Worker.claimPending`
  - `apps/cloud-workers-go/internal/command/worker.go:308`：`FOR UPDATE SKIP LOCKED`
  - `apps/cloud-workers-go/internal/digitalkey/worker.go:303`：`Worker.claimPending`
  - `apps/cloud-workers-go/internal/digitalkey/worker.go:321`：`FOR UPDATE SKIP LOCKED`
- 仍缺：
  - 真实 MySQL 多 worker claim 测试。

---

## 7. 运行环境和容器交付

### 7.1 final compose 已较完整，但镜像和 profile 仍需交付收口

- 状态：`PARTIAL`
- 文件：`infra/docker/docker-compose.aegisdrive-final.yml`
- 证据：
  - `docker-compose.aegisdrive-final.yml:152`：`aegisdrive-cloud-v2x-worker:latest`
  - `:172`：`aegisdrive-cloud-digital-key-worker:latest`
  - `:189`：`aegisdrive-cloud-telemetry-worker:latest`
  - `:209`：`aegisdrive-cloud-command-worker:latest`
  - `:247`：vehicle-simulator profiles `["demo", "testbench"]`
  - `:291`：Gateway runtime volume
  - `:357`：Besu nodekey volume
- 缺口：
  - 镜像使用 `latest`，不利于可复现交付。
  - `infra/docker` 下多套 compose 文件并存，最终交付入口不唯一。
  - 没看到“旧容器/orphan container/旧 QBFT volume 清理”的受控验收报告。
- 建议：
  - 固化 final/demo/testbench 三个 profile。
  - 镜像 tag 带版本/commit。
  - clean 脚本默认 dry-run，列出将删除的 container/network/volume。

---

## 8. 文档滞后于代码

### 8.1 高并发设计文档与当前代码不一致

- 状态：`OPEN`
- 文件：`docs/architecture/high_concurrency_vehicle_cloud_design.md`
- 证据：
  - `high_concurrency_vehicle_cloud_design.md:60` 写 remaining workers still PARTIAL / not implemented。
  - `:62-65` 列出 `telemetry-worker`、`command-worker`、`digital-key-worker`、`v2x-worker`。
- 当前代码事实：
  - final compose 已包含这四个 worker。
  - V2X、Telemetry、Digital Key 都已有实质 worker 逻辑。
  - Command worker 存在但 producer side PLANNED。
- 风险：
  - 文档会误导评审：有些 worker 已实现，另一些只是 PLANNED。
- 建议：
  - 更新为分层状态：
    - V2X：代码级 PARTIAL/PASS，集成/容量 PARTIAL。
    - Telemetry：代码级 PARTIAL，容量 PARTIAL。
    - Digital Key：代码级 PARTIAL，legacy 迁移 PARTIAL。
    - Command：worker skeleton exists，capability PLANNED。

### 8.2 旧审计报告仍保留过期缺陷

- 状态：`OPEN`
- 文件：`docs/audit/authorization_lifecycle_audit.md`
- 例子：
  - `StartCampaign` 空壳旧结论已过期。
  - V2X 无 `FOR UPDATE` 旧结论已过期。
  - anchor-worker 无 SKIP LOCKED 旧结论需重新核对，当前 anchor worker 已有 PENDING_RECEIPT 保护和 tests。
- 建议：
  - 将旧审计标记为 historical，或生成新版审计覆盖。

---

## 9. 可观测性不足

### 9.1 已有基础字段和 DLQ，但缺统一指标

- 状态：`PARTIAL`
- 已有：
  - `apps/vehicle-ingress-go/internal/protocol/protocol.go:53`：`Envelope` 包含 `correlation_id`
  - `apps/vehicle-ingress-go/internal/protocol/protocol.go:86`：`StreamForEvent`
  - final compose 设置多个 dead-letter stream：
    - `WORKER_DEAD_LETTER_STREAM`
    - `EVIDENCE_DEAD_LETTER_STREAM`
    - `V2X_DEAD_LETTER_STREAM`
    - `TELEMETRY_DEAD_LETTER_STREAM`
- 缺口：
  - 未看到统一 metrics：Redis stream lag、worker backlog、retry_count 分布、DLQ count、anchor latency、Besu receipt latency、OTA install progress、V2X decision trace。
  - `docs/frontend_polling_strategy.md` 还指出 Besu 页面轮询间隔硬编码。
- 建议：
  - 每个 worker 输出相同指标维度：processed_total、failed_total、retry_total、dlq_total、lag、process_latency_ms。
  - Evidence/Anchor 输出 receipt latency、pending_receipt_age、batch_size、anchor_failure_reason。

---

## 10. 配置和密钥管理

### 10.1 runtime 挂载已存在，但缺冲突检测

- 状态：`PARTIAL`
- 文件：`infra/docker/docker-compose.aegisdrive-final.yml`
- 证据：
  - `:291` Gateway runtime 挂载 `../../runtime/gateway-cpp:/app/runtime`
  - `:357` Besu nodekey 挂载 `../../runtime/besu/nodekey.hex:/config/nodekey.hex:ro`
- 缺口：
  - 仍存在 `_p0_promote_binding.py` 手工同步 DB 公钥/绑定状态，说明 runtime identity 与 DB profile 的一致性没有完全由正式流程保证。
  - 未看到启动时强校验：Gateway runtime public key fingerprint 必须等于 Cloud DB fingerprint，否则 fail-fast。
  - 多套 compose / runtime 目录容易导致 nodekey/profile stale。
- 建议：
  - Gateway 启动时输出并校验 fingerprint，与 Cloud profile 不一致则拒绝服务。
  - Besu nodekey、Gateway identity、profile cache 都纳入 `doctor` 检查。
  - 禁止脚本修复 key mismatch，必须通过 enrollment/re-enrollment 正式流程。

---

## 11. 本轮函数级缺漏清单

| ID | 状态 | 文件 | 函数/入口 | 精确问题 |
|---|---:|---|---|---|
| AUD-01 | OPEN | `scripts/_p0_promote_binding.py:143-147` | 脚本入口 | 直接 SQL 提升 identity/binding/gateway 为 ACTIVE，绕过正式链路 |
| AUD-02 | OPEN | `apps/cloud-api-go/internal/http/handlers/ota_extra.go:20` | `Handlers.CreateAccessGrant` | 仍只写 legacy `ota_key_grants`，未写 `ota_access_grants` |
| AUD-03 | PARTIAL | `apps/cloud-api-go/internal/http/handlers/ota_extra.go:361` | `Handlers.StartCampaign` | 已创建授权并 dual-write，但 legacy insert 仍是主路径，dual-write 失败 non-fatal |
| AUD-04 | PARTIAL | `apps/cloud-api-go/internal/application/keygrantsvc/service.go:74` | `KeyGrantService.GetKeyGrant` | 新表优先但 fallback legacy；CEK material 仍从 `ota_key_grants` 读取 |
| AUD-05 | OPEN | `apps/cloud-workers-go/internal/digitalkey/worker.go:242` | `Worker.scanExpiredKeys` | Digital Key worker 仍扫描 `ota_key_grants` |
| AUD-06 | OPEN | `apps/cloud-workers-go/internal/digitalkey/worker.go:437` | `Worker.processRevocation` | 仍更新 `ota_key_grants` 状态 |
| AUD-07 | PARTIAL | `apps/cloud-workers-go/internal/digitalkey/worker.go:578` | `Worker.processReputationPenalty` | 扣分后再读 score 更新 level/status，需并发验证 |
| AUD-08 | PARTIAL | `apps/cloud-workers-go/internal/v2x/worker.go:494` | `Worker.handleEvent` | 代码级单事务已补，缺真实 MySQL 并发/失败恢复测试 |
| AUD-09 | PLANNED | `apps/cloud-workers-go/internal/command/worker.go:163` | `Worker.Run` | worker 存在但 producer/dispatcher 未实现 |
| AUD-10 | PLANNED | `apps/cloud-workers-go/internal/command/worker.go:448` | `Worker.processAck` | ACK 函数无生产路径接入 |
| AUD-11 | PLANNED | `apps/vehicle-ingress-go/internal/ingress/server.go:199` | `Server.commandsPoll` | poll endpoint 是 PLANNED stub，不查询 command 表 |
| AUD-12 | PARTIAL | `apps/cloud-workers-go/internal/telemetry/worker.go:255` | `Worker.ProcessMessage` | 已复验 binding，但缺真实 Redis/MySQL retention/backlog 验证 |
| AUD-13 | PARTIAL | `apps/cloud-workers-go/internal/anchor/worker.go:126` | `Worker.processReadyForAnchor` | anchor worker 有状态保护，但缺 receipt latency/容量报告 |
| AUD-14 | PARTIAL | `infra/docker/docker-compose.aegisdrive-final.yml` | final compose | 服务齐，但镜像 latest、compose 多入口、runtime/key doctor 不足 |
| AUD-15 | OPEN | `docs/architecture/high_concurrency_vehicle_cloud_design.md:60-65` | 文档状态 | worker 状态滞后于代码 |
| AUD-16 | OPEN | `docs/audit/authorization_lifecycle_audit.md` | 旧审计文档 | 保留过期缺陷，需标 historical 或更新 |

---

## 12. 最终判断

如果只问“这十个方向是否还有缺漏”，答案是：**还有，而且主要集中在生产闭环、legacy 退出、真实集成验证和交付状态一致性上**。

当前最应该优先处理：

1. 删除或隔离 `_p0_promote_binding.py`。
2. `CreateAccessGrant` 改写 `ota_access_grants`，`GetKeyGrant` 逐步退出 legacy `ota_key_grants`。
3. Digital Key worker 退出 `ota_key_grants` 扫描/更新。
4. Command 明确保持 PLANNED，直到 producer/poll/ack 全链实现。
5. 补真实 MySQL/Redis/Besu/Docker 多 worker 并发与失败恢复测试。
6. 更新滞后文档，尤其是 high concurrency 和旧授权生命周期审计。

本轮未运行测试，因为任务目标是代码审计；上述结论基于当前源码、脚本和文档的只读检查。
