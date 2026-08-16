# TASK: TASK-053 MQTT M4 Telemetry + Presence（遥测与在线状态全链）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（CR-16 AUTHORIZED 2026-08-16） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-16，7/7 PASS：真实 KERI store + 快速路径摄入 + 六态 presence） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | 8368e490（实现）+ b0ff7c66（证据） |
| cr | CR-16 |
| 能力切片 | vehicle-cloud-messaging（新建） |
| base_commit | 833d74f2（M3 实现提交；证据 d3d33075 已并入同分支） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 833d74f2

实现 Agent 必须从该提交创建干净 worktree，禁止携带未提交改动进入任务。

## 任务目标（可验收）

落地 M4 全链（用户方案 §十六/§十九）：**首个真实业务流量的只读/低风险通道**。

1. **Telemetry 快速路径** `internal/messaging/telemetry`：
   - MQTT 订阅 `aegisdrive/v1/vehicles/{id}/telemetry`（QoS0/可配置）；
   - 链路：MQTT → Inbox（message_id 去重）→ 信封验证 + Authority Engine
     （**快速路径**：identity binding + signature + cached/projected authority，
     **不逐条完整 11 步**，ADR-017 §决策 5）→ telemetry 摄入；
   - 摄入目标复用现有表语义：`gateways.last_seen_at`（心跳维度）与
     `telemetry_summaries`（低频聚合）——只新增 MQTT 通道写入，不重写现有 worker；
2. **Presence 六态** `internal/messaging/presence`：
   - `vehicle_presence` 表（新建）：vehicle_id(UNIQUE)、state、mqtt_client_id、
     tls_fingerprint、keri_aid、binding_epoch、last_seen_at、updated_at；
   - 状态机：`CONNECTED → AUTHENTICATED → AUTHORIZED / DEGRADED / REVOKED → OFFLINE`
     （ADR-014 §决策 5；ONLINE ≠ TRUSTED）；
   - MQTT connect（认证后）→ AUTHENTICATED；Authority 通过 → AUTHORIZED；
     验证失败/吊销 → DEGRADED/REVOKED；Last Will / disconnect → OFFLINE；
   - 发布 `aegisdrive/v1/vehicles/{id}/presence`（QoS1，retained 最新指针）；
3. **Provider 真实接线（部分）**：`internal/authority` 的 KERI provider 增加
   基于 `internal/keri.DurableKELStore.LoadCurrentState` 的真实实现
   （`KERIStoreProvider`）：`ControlKeyFor`（当前期 Keys[0] 解析）、
   `IsForked`、`IsStaleKey`（seq 比较）。Governance/Binding/Capability 保持
   可注入（M5/M6 接真实表），但 M4 验收用**真实 KERI store**（MySQL 内存表
   或测试库）验证 provider 真实路径；
4. **验收全链**（真实 broker + 真实 MySQL）：
   - 车辆客户端（M1 证书）连接 → presence=AUTHENTICATED；
   - 合法 telemetry 信封（真实签名，快速路径）→ 摄入 → `telemetry_summaries`
     有行 / `gateways.last_seen_at` 更新；
   - 重复 message_id → Inbox 去重，不重复摄入；
   - 伪造签名 telemetry → DENY_KERI_INVALID，不摄入；
   - KERI 旋转模拟（真实 store 中插入新 rot）→ 旧 key telemetry →
     DENY_KERI_STALE_KEY（**CURRENT 模式**；证据类走 HISTORICAL 不受影响）；
   - disconnect/Last Will → presence=OFFLINE；
   - presence retained：车辆重连后能读到最新状态（QoS1）。

## 允许修改

```text
- apps/cloud-workers-go/internal/messaging/telemetry/**（新建）
- apps/cloud-workers-go/internal/messaging/presence/**（新建）
- apps/cloud-workers-go/internal/authority/keri_store_provider.go（新建，真实 KERI provider）
- apps/cloud-workers-go/internal/authority/**/*_test.go（新增 provider 测试）
- apps/cloud-workers-go/internal/messaging/mqtt/m4_integration_test.go（新建）
- scripts/verification/mqtt/m4_telemetry_presence.ps1（新建）
- evidence/current/TASK-053-MQTT-M4-TELEMETRY-PRESENCE/**（证据目录）
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
- 既有 HTTP 业务实现（ota/digitalkey/v2x/command/telemetry/evidence/anchor/soc/projection/authorityruntime/keri/controlstate）
- apps/cloud-api-go/**、apps/vehicle-ingress-go/**
- deploy/runtime-v1/**（M4 复用 M1 broker + M3 MySQL 模式）
- internal/messaging/topics、acl、envelope、authority/engine.go、mqtt/client.go、outbox、inbox（M1/M2/M3 冻结内容）
- 既有 telemetry worker（internal/telemetry/worker.go）——M4 是**新增 MQTT 并行通道**，不重写
- 公共 HTTP API / 协议契约 / 数据模型（既有表不动；只新建 vehicle_presence 与 MQTT 通道写入）
- 其他测试的参数与超时
```

## 前置条件

- M1..M3 已提交；本任务从 833d74f2 建 worktree；
- 真实 MySQL（M3 的 mysql:8.4 测试实例模式）+ 真实 Mosquitto + 真实 paho 客户端；
- KERI 真实 store：验收脚本用 MySQL 建 KEL 表并插入 icp/rot 事件（复用
  `internal/keri` 的 Apply* 语义），provider 走 `LoadCurrentState` 真实路径；
- **禁止**假 broker / 假 KERI（provider 是真实 store 适配，不是内存 double）。

## 验收命令

```text
# 1) 静态与单元
cd apps/cloud-workers-go && go build ./internal/messaging/... ./internal/authority/...
cd apps/cloud-workers-go && go vet ./internal/messaging/... ./internal/authority/...
cd apps/cloud-workers-go && go test ./internal/messaging/... ./internal/authority/... -count=1

# 2) 真实环境集成（真实 MySQL + 真实 Mosquitto + 真实 KERI store + 真实信封）
pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m4_telemetry_presence.ps1
```

退出码 0 = PASS；任一非 0 = FAIL。

### m4_telemetry_presence.ps1 必须覆盖

1. MySQL（33308 测试实例）+ Mosquitto（TLS 8883）+ KERI 表（icp 事件）就绪；
2. 车辆连接 → presence=AUTHENTICATED（DB 断言）；
3. 合法 telemetry（真实签名 + 快速路径）→ 摄入（telemetry_summaries 行 +
   gateways.last_seen_at）；
4. 重复 message_id → 只摄入一次；
5. 伪造签名 → DENY_KERI_INVALID，不摄入；
6. 插入新 rot（KERI 旋转）→ 旧 key telemetry → DENY_KERI_STALE_KEY；
7. disconnect → presence=OFFLINE；
8. presence retained：重连后读到最新状态。

## 必须产生的证据

- 命令 1/2 原文输出 + 退出码
- presence 状态流转观察（CONNECTED→AUTHENTICATED→AUTHORIZED→OFFLINE）
- telemetry 摄入观察（telemetry_summaries / gateways 行）
- KERI store 快照（kel 表 icp/rot 事件 + 当前 state）
- broker packet 观察
- changed-paths、git diff / commit metadata、manifest.sha256、残留检查

## 提交条件

- 全部验收 PASS → 允许提交（`feat(messaging): mqtt m4 telemetry+presence`），
  validation_status = VALIDATED，integration_status = COMMITTED；
- 任一 FAIL → validation_status = REJECTED，COMMIT = NONE，进入修复轮次（≤2）。

## 审计要求

审计 Agent 独立重放命令 1/2，核对：telemetry 走快速路径（非完整 11 步）；
presence 状态机与 ADR-014 六态一致；KERI provider 是真实 store 适配（非
内存 double）；M1/M2/M3 冻结文件未修改；既有 telemetry worker 未被改写。

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 → 新 CR/ADR（如需要）。
