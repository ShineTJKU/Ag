# TASK: TASK-055 MQTT M6 OTA（OTA 控制面/数据面分离全链）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（CR-16 AUTHORIZED 2026-08-16） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-16，11/11 PASS：控制面/数据面分离，campaign 经 MQTT result 达 COMPLETED） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | 0c05e2bf（实现）+ d06dbdf0（证据） |
| cr | CR-16 |
| 能力切片 | vehicle-cloud-messaging（新建） |
| base_commit | 4212c98d（M5 实现提交；证据 94055de5 已并入同分支） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 4212c98d

实现 Agent 必须从该提交创建干净 worktree，禁止携带未提交改动进入任务。

## 任务目标（可验收）

落地 M6（用户方案 §十三）：**MQTT = OTA Control Plane，HTTPS = OTA Data Plane**。
复用 M1..M5 基建，新建 MQTT OTA 通道（与现有 HTTP/Redis 通道并行，不重写既有
OTA worker）：

1. **OTAService 创建入口** `internal/ota/mqtt_service.go`（新建，package ota）：
   - `CreateCampaign(ctx, releaseID, name, strategy)`：INSERT `ota_campaigns`
     （CREATED）→ 同流程 Enqueue Outbox（message_id = campaign_id，
     topic = `aegisdrive/v1/vehicles/{id}/ota/notify`，payload = SignedEnvelopeV1
     信封，message_type=ota.install.notify，CURRENT；含 campaign_id / version /
     manifest_url / manifest_digest / expires_at / policy）；
   - HTTP 适配：`POST /v1/ota/campaigns` → 202 + `{"campaign_id":..,"status":"CREATED"}`
     （独立可测单元，不入 cloud-api 路由）；
2. **OTA notify 下发**：`OTANotifier`：Enqueue 到 outbox → publisher 真实 MQTT
   下发到 `ota/notify`；车辆侧（测试订阅者）收到通知信封；
3. **OTA progress/result 回传** `internal/ota/mqtt_result.go`（新建）：
   - 订阅 `aegisdrive/v1/vehicles/{id}/ota/progress` 与 `ota/result`；
   - `RecordProgress(ctx, env)`：写入 `ota_install_progress`（新建表：
     vehicle_id / campaign_id / phase / percent / updated_at）；
   - `RecordResult(ctx, env)`：HISTORICAL 验证后更新 campaign 计数
     （completed_count / failed_count）与 `ota_install_tasks` 结果列；
   - Inbox 去重 + 信封验证 + FastPathAuthorize（复用 M4/M5）；
4. **Data plane 引用**：notify 信封携带 `manifest_url`（HTTPS）与
   `manifest_digest`；M6 用测试 HTTP server 提供 manifest 内容，车辆侧
   验证 digest 后"下载"（M6 只验证引用与 digest 链路，不实现真实固件分块）；
5. **验收全链**（真实 broker + 真实 MySQL + 本地 HTTP manifest server）：
   - HTTP 创建 campaign → ota_campaigns CREATED + outbox 行；
   - notify 信封经真实 MQTT 下发 → 车辆订阅者收到（含 manifest_url/digest）；
   - 车辆回传 progress（DOWNLOADING/VERIFYING/INSTALLING）→ 进度表有行；
   - 车辆回传 result（SUCCESS）→ campaign completed_count+1；
   - 重复 progress/result message_id → 不重复处理；
   - 伪造签名 result → DENY_KERI_INVALID，不更新计数。

## 允许修改

```text
- apps/cloud-workers-go/internal/ota/mqtt_service.go（新建）
- apps/cloud-workers-go/internal/ota/mqtt_result.go（新建）
- apps/cloud-workers-go/internal/ota/mqtt_*_test.go（新增测试）
- apps/cloud-workers-go/internal/messaging/mqtt/m6_integration_test.go（新建）
- scripts/verification/mqtt/m6_ota.ps1（新建）
- evidence/current/TASK-055-MQTT-M6-OTA/**（证据目录）
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
- 既有 OTA worker（internal/ota/worker.go、store.go、acceptgate.go、e2e.go）——
  M6 是**新增 MQTT 并行通道**，不重写；既有 ota_* 测试必须全绿
- apps/cloud-api-go/**（M6 的 HTTP 适配是独立可测单元，不接 cloud-api 路由）
- apps/vehicle-ingress-go/**、deploy/runtime-v1/**（复用既有测试基建）
- internal/messaging/topics、acl、envelope、authority、mqtt/client.go、outbox、inbox、presence、telemetry、command（M1..M5 冻结内容）
- 既有 ota_campaigns / ota_install_tasks 表结构（只读/更新计数，不改 schema；新增 ota_install_progress 表）
- 公共 HTTP API / 协议契约 / 数据模型
- 其他测试的参数与超时
```

## 前置条件

- M1..M5 已提交；本任务从 4212c98d 建 worktree；
- 真实 MySQL + 真实 Mosquitto + 本地 HTTP manifest server（M6 脚本内起）；
- cloud-operator 测试身份（M5 的 _m5_test_acl 模式：测试增强 ACL，不改 deploy）；
- **禁止**假 broker；车辆侧 OTA 执行为测试订阅者 stub（真实 MQTT 收到真实通知）。

## 验收命令

```text
# 1) 静态与单元（含既有 ota 测试回归）
cd apps/cloud-workers-go && go build ./internal/messaging/... ./internal/authority/... ./internal/ota/...
cd apps/cloud-workers-go && go vet ./internal/messaging/... ./internal/authority/... ./internal/ota/...
cd apps/cloud-workers-go && go test ./internal/messaging/... ./internal/authority/... ./internal/ota/... -count=1

# 2) 真实环境集成（真实 MySQL + 真实 Mosquitto + 本地 HTTP manifest）
pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m6_ota.ps1
```

退出码 0 = PASS；任一非 0 = FAIL。

### m6_ota.ps1 必须覆盖

1. MySQL + Mosquitto + 本地 HTTP manifest server 就绪；
2. HTTP 创建 campaign → ota_campaigns CREATED + outbox 行（DB 断言）；
3. notify 信封经真实 MQTT 下发 → 车辆订阅者收到（含 manifest_url/digest）；
4. 车辆回传 progress（真实信封）→ ota_install_progress 有行；
5. 车辆回传 result（SUCCESS）→ campaign completed_count=1；
6. 重复 progress/result → 只处理一次；
7. 伪造签名 result → DENY_KERI_INVALID，计数不变；
8. manifest digest 校验链路（HTTP 下载 → digest 匹配）。

## 必须产生的证据

- 命令 1/2 原文输出 + 退出码
- ota_campaigns 状态/计数流转 + ota_install_progress 行快照
- notify 信封样例（真实 MQTT payload，含 manifest_url/digest）
- outbox/inbox 行快照
- manifest HTTP 响应样例 + digest 校验结果
- broker packet 观察
- changed-paths、git diff / commit metadata、manifest.sha256、残留检查

## 提交条件

- 全部验收 PASS → 允许提交（`feat(messaging): mqtt m6 ota`），
  validation_status = VALIDATED，integration_status = COMMITTED；
- 任一 FAIL → validation_status = REJECTED，COMMIT = NONE，进入修复轮次（≤2）。

## 审计要求

审计 Agent 独立重放命令 1/2，核对：MQTT 为控制面（notify/progress/result），
HTTPS 为数据面（manifest 下载）；既有 OTA worker 未改写（回归全绿）；HTTP
适配未接 cloud-api 路由；计数更新有 DB 证据；M1..M5 冻结文件未修改。

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 → 新 CR/ADR（如需要）。
