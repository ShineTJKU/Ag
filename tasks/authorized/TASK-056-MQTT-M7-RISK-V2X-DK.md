# TASK: TASK-056 MQTT M7 Risk / V2X / DigitalKey（事件与撤销消息接入）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（CR-16 AUTHORIZED 2026-08-16） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-16，11/11 PASS：撤销通知 + risk/security/v2x 事件接入 + blob 数据面） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | aa8649cc（实现）+ f077ebd4（证据） |
| cr | CR-16 |
| 能力切片 | vehicle-cloud-messaging（新建） |
| base_commit | 0c05e2bf（M6 实现提交；证据 d06dbdf0 已并入同分支） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 0c05e2bf

实现 Agent 必须从该提交创建干净 worktree，禁止携带未提交改动进入任务。

## 任务目标（可验收）

落地 M7（用户方案 §十四/§十五）：**Risk / V2X / DigitalKey 全部接入统一消息平台**。
复用 M1..M6 基建，新建 MQTT 事件/撤销通道（与既有 worker 并行，不重写）：

1. **云→车撤销通知** `internal/digitalkey/mqtt_revoke.go`（新建，package digitalkey）：
   - `RevokeService`：HTTP 触发数字钥匙撤销 → 更新既有 `digital_key_authorizations`
     表（REVOKED）→ Enqueue Outbox（topic `aegisdrive/v1/vehicles/{id}/digital-key/notify`
     与 `credentials/revoke`，message_type=digital-key.notify / credentials.revoke，
     CURRENT；信封含 key_id / reason / revoke_epoch）；
   - 车辆侧（测试订阅者）收到撤销通知信封（真实 MQTT）；
2. **车→云事件上报** `internal/messaging/events`（新建）：
   - `RiskEventIngestor`：订阅 `aegisdrive/v1/vehicles/{id}/events/risk` 与
     `events/security` → Inbox 去重 → 信封验证 + FastPathAuthorize（HISTORICAL）
     → 写入 `risk_events`（新建表：vehicle_id / event_type / severity /
     payload_digest / received_at）与 `security_events`（新建表）；
   - `V2XEvidenceIngestor`：订阅 `aegisdrive/v1/vehicles/{id}/v2x/evidence`
     → 验证 → 写入 `v2x_evidence_metadata`（新建表：vehicle_id / evidence_id /
     payload_digest / payload_ref / received_at；**大 blob 走 HTTPS 引用**，
     MQTT 只传 metadata）；
3. **V2X blob 数据面**：evidence 信封携带 `payload_ref`（HTTPS URL）与
   `payload_digest`；M7 用本地 HTTP server 验证引用可下载 + digest 匹配；
4. **验收全链**（真实 broker + 真实 MySQL）：
   - HTTP 撤销钥匙 → digital_key_authorizations REVOKED + outbox 行；
   - 撤销通知信封经真实 MQTT 下发 → 车辆订阅者收到；
   - 车辆上报 risk/security 事件（真实信封）→ risk_events/security_events 有行；
   - 车辆上报 v2x evidence metadata → v2x_evidence_metadata 有行；
   - 大 evidence blob 经 HTTPS 下载 + digest 校验（数据面）；
   - 重复事件 message_id → 只处理一次；
   - 伪造事件签名 → DENY_KERI_INVALID，不写入。

## 允许修改

```text
- apps/cloud-workers-go/internal/digitalkey/mqtt_revoke.go（新建）
- apps/cloud-workers-go/internal/messaging/events/**（新建：risk/security/v2x ingestor）
- apps/cloud-workers-go/internal/messaging/mqtt/m7_integration_test.go（新建）
- scripts/verification/mqtt/m7_risk_v2x_dk.ps1（新建）
- evidence/current/TASK-056-MQTT-M7-RISK-V2X-DK/**（证据目录）
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
- 既有 digitalkey/v2x/soc worker（internal/digitalkey/worker.go、internal/v2x/worker.go、
  internal/soc/*）——M7 是**新增 MQTT 并行通道**，不重写；既有测试必须全绿
- apps/cloud-api-go/**（M7 的 HTTP 适配是独立可测单元，不接 cloud-api 路由）
- apps/vehicle-ingress-go/**、deploy/runtime-v1/**（复用既有测试基建）
- internal/messaging/topics、acl、envelope、authority、mqtt/client.go、outbox、inbox、presence、telemetry、command、ota（M1..M6 冻结内容）
- 既有 digital_key_authorizations / v2x_* / soc 表结构（只读/更新状态，不改 schema；新建 events 表）
- 公共 HTTP API / 协议契约 / 数据模型
- 其他测试的参数与超时
```

## 前置条件

- M1..M6 已提交；本任务从 0c05e2bf 建 worktree；
- 真实 MySQL + 真实 Mosquitto + 本地 HTTP blob server（M7 脚本内起）；
- cloud-operator 测试身份（M5/M6 模式）；**禁止**假 broker。

## 验收命令

```text
# 1) 静态与单元（含既有 digitalkey/v2x 测试回归）
cd apps/cloud-workers-go && go build ./internal/messaging/... ./internal/authority/... ./internal/digitalkey/... ./internal/v2x/...
cd apps/cloud-workers-go && go vet ./internal/messaging/... ./internal/authority/... ./internal/digitalkey/... ./internal/v2x/...
cd apps/cloud-workers-go && go test ./internal/messaging/... ./internal/authority/... ./internal/digitalkey/... ./internal/v2x/... -count=1

# 2) 真实环境集成（真实 MySQL + 真实 Mosquitto + 本地 HTTP blob）
pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m7_risk_v2x_dk.ps1
```

退出码 0 = PASS；任一非 0 = FAIL。

### m7_risk_v2x_dk.ps1 必须覆盖

1. MySQL + Mosquitto + 本地 HTTP blob server 就绪；
2. HTTP 撤销钥匙 → digital_key_authorizations REVOKED + outbox 行；
3. 撤销通知经真实 MQTT 下发 → 车辆订阅者收到（digital-key/notify 与 credentials/revoke）；
4. 车辆上报 risk 事件 → risk_events 有行；
5. 车辆上报 security 事件 → security_events 有行；
6. 车辆上报 v2x evidence metadata → v2x_evidence_metadata 有行；
7. 大 blob 经 HTTPS 下载 + digest 校验；
8. 重复事件 → 只处理一次；伪造事件 → DENY_KERI_INVALID 不写入。

## 必须产生的证据

- 命令 1/2 原文输出 + 退出码
- digital_key_authorizations / risk_events / security_events / v2x_evidence_metadata 行快照
- 撤销通知信封样例（真实 MQTT payload）
- outbox/inbox 行快照、blob HTTP 响应 + digest 校验
- broker packet 观察
- changed-paths、git diff / commit metadata、manifest.sha256、残留检查

## 提交条件

- 全部验收 PASS → 允许提交（`feat(messaging): mqtt m7 risk/v2x/digitalkey`），
  validation_status = VALIDATED，integration_status = COMMITTED；
- 任一 FAIL → validation_status = REJECTED，COMMIT = NONE，进入修复轮次（≤2）。

## 审计要求

审计 Agent 独立重放命令 1/2，核对：撤销/事件走统一消息平台（复用 M1..M6）；
既有 digitalkey/v2x/soc worker 未改写（回归全绿）；大 blob 只走 HTTPS 引用
（MQTT 只传 metadata）；HTTP 适配未接 cloud-api 路由；M1..M6 冻结文件未修改。

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 → 新 CR/ADR（如需要）。
