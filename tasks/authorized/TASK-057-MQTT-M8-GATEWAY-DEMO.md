# TASK: TASK-057 MQTT M8 Trusted Gateway v3 演示平台 MQTT 接线

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（CR-16 AUTHORIZED 2026-08-16） |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | READY_FOR_COMMIT（验收通过后） |
| commit | null |
| cr | CR-16 |
| 能力切片 | vehicle-cloud-messaging（新建） |
| base_commit | f077ebd4（M7 实现分支末；M7 主线状态 cc472f34 已并入） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = f077ebd4

实现 Agent 必须从该提交创建干净 worktree，禁止携带未提交改动进入任务。

## 背景（用户指示）

用户要求"先和 gateway 演示平台接起来"。仓库中的**有网页演示台的 gateway** 是
`apps/trusted-gateway-v3`（Go embed 静态 UI console + decide API + 场景控制台，
KERI+链双状态决策链，OVB/simulator 执行后端）。当前它只有 HTTP 入口（网页
decide API），没有 MQTT 车云通道。本任务把 M1..M7 建成的 MQTT 消息平台接到
v3 网关：网关作为 MQTT 车辆端连云，网页演示台保持可用，形成
"Web 演示台 ↔ gateway v3 ↔ MQTT ↔ cloud" 闭环。

## 任务目标（可验收）

1. **MQTT 车辆通道** `internal/mqttc`（新建，package mqttc，Go paho）：
   - 连接：TLS（CA + 车端证书，client_id=gateway-{gateway_id}），复用 M1 测试 PKI
     模式（证书路径经 env 注入）；
   - 订阅云→车：`aegisdrive/v1/vehicles/{id}/commands/request`、
     `ota/notify`、`credentials/revoke`、`digital-key/notify`；
   - 发布车→云：`presence`（connect→AUTHENTICATED，disconnect→OFFLINE）、
     `telemetry`（信号快照）、`commands/result`、`ota/progress`、`ota/result`；
2. **命令执行接线**：收到 `commands/request` 信封 → 解析 action →
   调用 v3 既有决策链（`gate.Decide`，KERI+链+绑定+trust+policy）→
   ALLOW → `vehicle.Executor.Execute` → 回传 `commands/result`
   （success/failure + 决策证据）；DENY/BLOCKED → result 带拒绝原因；
3. **OTA 通知接线**：收到 `ota/notify` → 调 v3 既有 `OtaRuntime` 语义
   （经 vehicle 执行器模拟安装）→ 上报 progress（DOWNLOADING/VERIFYING/INSTALLING）
   与 result（SUCCESS/FAIL_*）；
4. **撤销通知接线**：收到 `credentials/revoke` / `digital-key/notify` →
   更新本地授权缓存（deny 该 key），日志可观测；
5. **信封校验**：收到消息先验 SignedEnvelopeV1 签名（Ed25519 + payload digest）——
   v3 模块内实现轻量校验（依赖 packages/canonical + authorityprotocol 的
   Ed25519 能力，不引用 cloud-workers-go internal）；验签失败 → 丢弃并记日志；
6. **网页演示台不变**：console（decide API + 静态 UI）保持可用；MQTT 通道与
   HTTP decide API 是**并行入口**，共用同一决策链与执行器；
7. **验收全链**（真实 broker + 真实 MySQL + v3 演示模式）：
   - v3 网关启动 → presence=AUTHENTICATED（DB 断言）；
   - 云端发布命令信封（复用 M5 CommandService 语义的演示 CLI/测试）→ v3 收到
     → 决策链 → 执行器执行 → commands/result 回传（真实 MQTT）；
   - v3 上报 telemetry 信号快照（真实 MQTT）；
   - 伪造签名命令 → v3 拒绝（不执行）；
   - 网页 decide API 仍可独立触发（回归）。

## 允许修改

```text
- apps/trusted-gateway-v3/internal/mqttc/**（新建：client.go / handler.go / signer.go / *_test.go）
- apps/trusted-gateway-v3/cmd/gateway/main.go（装配 MQTT 通道；不改既有 console/gate/truth/vehicle 语义）
- apps/trusted-gateway-v3/internal/config/config.go（新增 MQTT env：AEGIS_MQTT_* ；不改既有字段）
- apps/trusted-gateway-v3/internal/mqttc/**/*_test.go（新增测试）
- apps/trusted-gateway-v3/go.mod、go.sum（仅新增 paho MQTT 依赖）
- scripts/verification/mqtt/m8_gateway_demo.ps1（新建）
- evidence/current/TASK-057-MQTT-M8-GATEWAY-DEMO/**（证据目录）
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
- apps/trusted-gateway-v3/internal/console/**（演示台 UI/API 语义不动）
- apps/trusted-gateway-v3/internal/gate/**（决策链语义不动）
- apps/trusted-gateway-v3/internal/truth/**（truth provider 不动）
- apps/trusted-gateway-v3/internal/vehicle/**（执行器不动，只新增调用方）
- apps/cloud-workers-go/**（云侧 M1..M7 已交付，本任务只做车侧接线；不改云侧代码）
- apps/cloud-api-go/**、apps/vehicle-ingress-go/**、deploy/runtime-v1/**
- 公共 HTTP API / 协议契约 / 数据模型
- 其他测试的参数与超时
```

## 前置条件

- M1..M7 已提交；本任务从 f077ebd4 建 worktree；
- 真实 Mosquitto + 真实 MySQL（M1/M3 模式）+ 车端/cloud 测试证书；
- paho MQTT Go 库（经代理 go get）；
- v3 以 DEMO TRUTH 模式运行（AEGIS_DEMO_TRUTH=1，决策链完整、无需真实 KERI/Besu
  服务——本任务聚焦 MQTT 接线，truth 来源标注 simulated 不冒充 cloud）；
- 云侧命令/OTA 触发器：M8 验收用临时 Go 演示 CLI（复用 cloud-workers-go 的
  envelope/outbox 语义）或直接 publish 签名信封；**不接 cloud-api 路由**。

## 验收命令

```text
# 1) 静态与单元（含 v3 既有测试回归）
cd apps/trusted-gateway-v3 && go build ./... && go vet ./...
cd apps/trusted-gateway-v3 && go test ./... -count=1

# 2) 真实环境集成（真实 MySQL + 真实 Mosquitto + v3 演示模式）
pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m8_gateway_demo.ps1
```

退出码 0 = PASS；任一非 0 = FAIL。

### m8_gateway_demo.ps1 必须覆盖

1. Mosquitto + MySQL 就绪；v3 网关启动（DEMO TRUTH，MQTT 通道启用）；
2. presence=AUTHENTICATED（DB 断言 vehicle_presence）；
3. 云端发布签名命令信封 → v3 收到 → 决策链 ALLOW → 执行器执行 →
   commands/result 回传（DB/日志断言 result 行或 v3 日志）；
4. v3 上报 telemetry 信号快照（DB/日志断言）；
5. 伪造签名命令 → v3 拒绝（不执行，日志可见 DENY）；
6. 网页 decide API 回归（HTTP 调用仍返回 verdict）；
7. OTA notify → v3 上报 progress/result（日志/DB 断言，如接入）。

## 必须产生的证据

- 命令 1/2 原文输出 + 退出码
- v3 网关日志（MQTT 连接、命令收到、决策链结果、result 回传、伪造拒绝）
- vehicle_presence / commands/result / telemetry 相关 DB 行快照（如接入 MySQL）
- 命令信封样例 + 决策链 verdict（ALLOW/DENY + gates 证据）
- broker packet 观察
- changed-paths、git diff / commit metadata、manifest.sha256、残留检查

## 提交条件

- 全部验收 PASS → 允许提交（`feat(gateway-v3): mqtt vehicle-cloud channel`），
  validation_status = VALIDATED，integration_status = COMMITTED；
- 任一 FAIL → validation_status = REJECTED，COMMIT = NONE，进入修复轮次（≤2）。

## 审计要求

审计 Agent 独立重放命令 1/2，核对：MQTT 通道是**并行新增**（console/gate/truth/
vehicle 语义未改，回归全绿）；信封验签真实（非跳过）；伪造命令被拒；结果回传
经真实 MQTT；演示台仍可独立触发；M1..M7 云侧代码未被修改。

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 → 新 CR/ADR（如需要）。
