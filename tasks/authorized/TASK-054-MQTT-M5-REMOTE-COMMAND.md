# TASK: TASK-054 MQTT M5 Remote Command（真正下行命令）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（CR-16 AUTHORIZED 2026-08-16） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-16，8/8 PASS：真实云→车命令下行，车辆收到信封） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | 4212c98d（实现）+ 94055de5（证据） |
| cr | CR-16 |
| 能力切片 | vehicle-cloud-messaging（新建） |
| base_commit | 8368e490（M4 实现提交；证据 b0ff7c66 已并入同分支） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 8368e490

实现 Agent 必须从该提交创建干净 worktree，禁止携带未提交改动进入任务。

## 任务目标（可验收）

落地 M5（用户方案 §十二）：**首次真正下行**——Web → HTTP → CommandService →
Outbox → MQTT → 车辆执行 → Result → MQTT → Cloud。把 `internal/command` 的
PLANNED 状态做真：

1. **CommandService 创建入口** `internal/command/service.go`（新建）：
   - `CreateCommand(ctx, vehicleID, commandType, payload)`：INSERT `cloud_commands`
     （PENDING）+ 同事务 Enqueue Outbox（message_id = command_id，
     topic = `aegisdrive/v1/vehicles/{id}/commands/request`，payload =
     SignedEnvelopeV1 信封，message_type=command.request，CURRENT 模式）；
   - 返回 `command_id` + `status=QUEUED`；`command_id` UNIQUE 幂等；
   - **HTTP 适配**（`CommandHTTPService`）：`POST /v1/vehicles/{id}/commands`
     请求体 `{"type":"door.unlock","payload":{...}}` → 202 + `{"command_id":..,
     "status":"QUEUED"}`；`GET /v1/commands/{id}` → 状态查询（该 handler 在
     M5 以独立可测试单元存在，不入 cloud-api 路由——路由接线 M6+）；
2. **Command worker 真实投递**（修改 `internal/command/worker.go`）：
   - `processCommand` 的"模拟投递"替换为：从 Outbox 已投递队列确认 + MQTT
     已 PUBACK 才置 DELIVERED（真实下行）；保持 PENDING→DELIVERING→DELIVERED→ACKED
     状态机与超时/重试语义不变；
   - 注入 `CommandDispatcher` 接口（`Dispatch(ctx, commandID, vehicleID,
     envelopeBytes) error`）：M5 实现 = Outbox publisher 真实 MQTT 投递；
   - **禁止**改 claimPending/checkTimeouts/recordFailure 语义（既有测试必须全绿）；
3. **Result 回传** `internal/command/result.go`（新建）：
   - MQTT `aegisdrive/v1/vehicles/{id}/commands/result` 订阅 → Inbox 去重 →
     信封验证 + Authority（HISTORICAL）→ `RecordResult(ctx, commandID,
     resultJSON)`：ACKED（成功）或 FAILED（带 reason）；重复 result
     message_id 不重复处理；
4. **验收全链**（真实 broker + 真实 MySQL）：
   - HTTP 创建命令 → cloud_commands PENDING + outbox 行；
   - command worker 真实投递 → 车辆侧（测试订阅者）收到信封 → 执行（stub）
     → 回传 result → cloud_commands ACKED；
   - 车辆离线（无订阅者）→ PUBACK 成功但无 result → timeout → FAILED；
   - 重复 result → 只处理一次；
   - 信封含 command_id 关联；决策码可观测。

## 允许修改

```text
- apps/cloud-workers-go/internal/command/service.go（新建）
- apps/cloud-workers-go/internal/command/result.go（新建）
- apps/cloud-workers-go/internal/command/worker.go（仅 processCommand 投递动作 +
  Dispatcher 注入；不改 claimPending/checkTimeouts/recordFailure 语义）
- apps/cloud-workers-go/internal/command/*_test.go（新增测试）
- apps/cloud-workers-go/internal/messaging/mqtt/m5_integration_test.go（新建）
- scripts/verification/mqtt/m5_remote_command.ps1（新建）
- evidence/current/TASK-054-MQTT-M5-REMOTE-COMMAND/**（证据目录）
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
- 既有 HTTP 业务实现（ota/digitalkey/v2x/telemetry/evidence/anchor/soc/projection/authorityruntime/keri/controlstate）
- apps/cloud-api-go/**（M5 的 HTTP 适配是独立可测单元，不接 cloud-api 路由）
- apps/vehicle-ingress-go/**
- deploy/runtime-v1/**（复用 M1 broker + M3 MySQL 模式）
- internal/messaging/topics、acl、envelope、authority、mqtt/client.go、outbox、inbox、presence、telemetry（M1..M4 冻结内容）
- cloud_commands 表结构、既有 command 状态机常量
- 公共 HTTP API / 协议契约 / 数据模型（既有表不动）
- 其他测试的参数与超时
```

## 前置条件

- M1..M4 已提交；本任务从 8368e490 建 worktree；
- 真实 MySQL（M3/M4 测试实例模式）+ 真实 Mosquitto + 真实 paho；
- command worker 既有测试（worker_test.go / worker_planned_test.go）必须保持全绿；
- **禁止**假 broker；车辆侧执行用测试订阅者 stub（真实 MQTT 收到真实信封）。

## 验收命令

```text
# 1) 静态与单元（含既有 command 测试回归）
cd apps/cloud-workers-go && go build ./internal/messaging/... ./internal/authority/... ./internal/command/...
cd apps/cloud-workers-go && go vet ./internal/messaging/... ./internal/authority/... ./internal/command/...
cd apps/cloud-workers-go && go test ./internal/messaging/... ./internal/authority/... ./internal/command/... -count=1

# 2) 真实环境集成（真实 MySQL + 真实 Mosquitto + 真实信封）
pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m5_remote_command.ps1
```

退出码 0 = PASS；任一非 0 = FAIL。

### m5_remote_command.ps1 必须覆盖

1. MySQL + Mosquitto 就绪（复用 M3/M4 模式）；KERI store 引导（icp）；
2. HTTP 创建命令 → cloud_commands PENDING + outbox 行（DB 断言）；
3. command worker 真实投递 → 车辆订阅者收到信封（真实 MQTT 断言）；
4. 车辆回传 result（真实信封）→ Inbox 去重 → cloud_commands ACKED；
5. 无订阅者（离线）→ PUBACK 成功但无 result → 超时 → FAILED；
6. 重复 result → 只处理一次（ACKED 不重复）；
7. 信封 command_id 关联正确；决策码可观测。

## 必须产生的证据

- 命令 1/2 原文输出 + 退出码
- cloud_commands 状态流转观察（PENDING→DELIVERING→DELIVERED→ACKED/FAILED）
- outbox/inbox 行快照
- 车辆订阅者收到的信封样例（真实 MQTT payload）
- broker packet 观察
- changed-paths、git diff / commit metadata、manifest.sha256、残留检查

## 提交条件

- 全部验收 PASS → 允许提交（`feat(messaging): mqtt m5 remote command`），
  validation_status = VALIDATED，integration_status = COMMITTED；
- 任一 FAIL → validation_status = REJECTED，COMMIT = NONE，进入修复轮次（≤2）。

## 审计要求

审计 Agent 独立重放命令 1/2，核对：processCommand 真实投递（非模拟）；HTTP
适配未接 cloud-api 路由（M5 独立单元）；command 状态机语义未改（既有测试全绿）；
车辆执行是测试 stub 但 MQTT 传输/信封/Outbox/Inbox 全真实；M1..M4 冻结文件未修改。

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 → 新 CR/ADR（如需要）。
