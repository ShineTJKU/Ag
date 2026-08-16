# TASK: TASK-052 MQTT M3 Inbox + Outbox（可靠消息机制）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（CR-16 AUTHORIZED 2026-08-16） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-16，7/7 PASS：broker-down 重试不丢消息 + QoS1 去重不重复执行） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | 833d74f2（实现）+ d3d33075（证据） |
| cr | CR-16 |
| 能力切片 | vehicle-cloud-messaging（新建） |
| base_commit | 7308b8ea（M2 实现提交；证据 a13e4b02 已并入同分支） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 7308b8ea

实现 Agent 必须从该提交创建干净 worktree，禁止携带未提交改动进入任务。

## 任务目标（可验收）

落地 ADR-014 R9/R10（Inbox/Outbox 可靠消息）与用户方案 §十/§十一：

1. **Outbox** `internal/messaging/outbox`：
   - `message_outbox` 表（EnsureSchema 幂等建表）：id、message_id(UNIQUE)、
     topic、message_type、vehicle_id、payload、qos、created_at、published_at、
     attempt_count、status(PENDING/PUBLISHED/FAILED)、last_error、worker_id；
   - `Enqueue(ctx, msg)`：业务事务内调用（INSERT，message_id UNIQUE 幂等）；
   - `ClaimBatch(ctx, workerID, limit)`：`FOR UPDATE SKIP LOCKED`（对齐
     `internal/soc/outbox.go` 先例）+ attempt_count+1 + worker 锁定；
   - `MarkPublished(ctx, messageID)`：PUBACK 后置 PUBLISHED；
   - `Fail(ctx, messageID, cause)`、`RecoverStuck(ctx, threshold)`（崩溃恢复）；
   - `Publisher`：独立 worker 循环——ClaimBatch → MQTT PublishQoS1 → PUBACK
     成功才 MarkPublished；broker 不可用时保留 PENDING 重试（R9：DB 提交成功
     但 broker 失败 → 不丢消息）；
2. **Inbox** `internal/messaging/inbox`：
   - `message_inbox` 表（EnsureSchema）：message_id(UNIQUE PK)、topic、
     vehicle_id、message_type、received_at、verified_at、processed_at、
     status(RECEIVED/VERIFIED/PROCESSED/REJECTED)、decision_code、
     payload_digest；
   - `Insert(ctx, msg)`：RECEIVED；`message_id` UNIQUE → **QoS1 重复投递
     重复 INSERT 被拒绝**（R10 去重根）；
   - `MarkVerified/MarkProcessed/MarkRejected`（记录 decision_code）；
   - `Consumer`：MQTT 订阅 → Inbox INSERT（去重）→ 信封验证 + Authority
     Engine（复用 M2）→ 业务执行 → PROCESSED；duplicate → ACK 但不重复执行；
3. **故障注入验收**（真实 MySQL + 真实 Mosquitto）：
   - broker down 时 Enqueue 后 Publisher 重试 → broker 恢复后消息成功投递
     （不丢消息）；
   - 同一 message_id 二次投递 → Inbox 去重，业务只执行一次；
   - publisher 崩溃前已 MarkPublished → 不重复投递（PUBLISHED 不再 claim）；
   - consumer 在 Insert 后崩溃 → 重启后重复消息被去重拒绝，不重复执行。

## 允许修改

```text
- apps/cloud-workers-go/internal/messaging/outbox/**（新建）
- apps/cloud-workers-go/internal/messaging/inbox/**（新建）
- apps/cloud-workers-go/internal/messaging/outbox/**/*_test.go
- apps/cloud-workers-go/internal/messaging/inbox/**/*_test.go
- apps/cloud-workers-go/internal/messaging/mqtt/m3_integration_test.go（新建）
- scripts/verification/mqtt/m3_inbox_outbox.ps1（新建）
- evidence/current/TASK-052-MQTT-M3-INBOX-OUTBOX/**（证据目录）
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
- 既有 HTTP 业务实现（ota/digitalkey/v2x/command/telemetry/evidence/anchor/soc/projection/authorityruntime/keri/controlstate）
- apps/cloud-api-go/**、apps/vehicle-ingress-go/**
- deploy/runtime-v1/**（M3 复用 M1 broker；MySQL 用现有 runtime-v1 mysql-v1 实例）
- internal/messaging/topics、acl、envelope、authority、mqtt/client.go（M1/M2 冻结内容）
- 公共 HTTP API / 协议契约 / 数据模型（既有表不动，只新建 message_outbox/message_inbox）
- 其他测试的参数与超时
```

## 前置条件

- M1/M2 已提交（aec780df/7308b8ea）；本任务从 7308b8ea 建 worktree；
- 需要真实 MySQL：使用 deploy/runtime-v1 的 mysql-v1（已有镜像 mysql:8.4），
  验收脚本负责启动并建 schema；网络经代理 127.0.0.1:7890；
- M3 的"业务执行"用最小 stub（递增计数器写入内存/表）验证 exactly-once，
  不接真实业务域（M4+ 接线）；**禁止**用假 MQTT broker 冒充。

## 验收命令

```text
# 1) 静态与单元
cd apps/cloud-workers-go && go build ./internal/messaging/... 
cd apps/cloud-workers-go && go vet ./internal/messaging/...
cd apps/cloud-workers-go && go test ./internal/messaging/outbox/... ./internal/messaging/inbox/... -count=1

# 2) 真实环境集成（真实 MySQL + 真实 Mosquitto + 真实 MQTT）
pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m3_inbox_outbox.ps1
```

退出码 0 = PASS；任一非 0 = FAIL。

### m3_inbox_outbox.ps1 必须覆盖（真实 broker + 真实 MySQL）

1. 启动 Mosquitto（复用 M1 mosquitto.conf/acl）+ MySQL（runtime-v1 mysql-v1）；
2. **不丢消息**：先停 broker → Enqueue 3 条 → Publisher 重试中 → 重启 broker →
   3 条全部 PUBLISHED（DB 断言）；
3. **QoS1 重复不重复执行**：同一 message_id 经 broker 投递 2 次（或手动
   INSERT 重复）→ Inbox 只处理一次，业务计数器 == 1；
4. **publisher 崩溃语义**：PENDING→CLAIMED 后进程被杀（模拟）→ RecoverStuck
   恢复 → 重新投递成功，PUBLISHED 后不再 claim；
5. **consumer 崩溃语义**：RECEIVED 后进程被杀 → 重复消息被去重拒绝（不重复执行）；
6. 决策码记录：Inbox 行含 decision_code（AUTHORIZED 或 DENY_*）。

## 必须产生的证据

- 命令 1/2 原文输出 + 退出码
- 故障注入观察（broker down/恢复、重复投递、崩溃恢复的 DB 状态流转）
- message_outbox/message_inbox 行快照（SELECT 输出）
- broker packet 观察
- changed-paths 清单、git diff / commit metadata、manifest.sha256
- 残留检查（无遗留 broker/mysql 进程、端口）

## 提交条件

- 全部验收 PASS → 允许提交（`feat(messaging): mqtt m3 inbox/outbox`），
  validation_status = VALIDATED，integration_status = COMMITTED；
- 任一 FAIL → validation_status = REJECTED，COMMIT = NONE，进入修复轮次（≤2）。

## 审计要求

审计 Agent 独立重放命令 1/2，核对：Outbox 事务边界正确（DB 提交 ≠ publish
成功）；Inbox 去重靠 message_id UNIQUE（非业务逻辑绕过）；故障注入用真实
broker/DB（无 mock 冒充）；M1/M2 冻结文件未修改。

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 → 新 CR/ADR（如需要）。
