# TASK: TASK-057 MQTT M8 Deployable Vehicle–Cloud Connectivity Runtime（可部署车云闭环）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（CR-16 AUTHORIZED 2026-08-16；用户拍板 M8 = 完整闭环 + 网关嵌入 OVB） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-16：OVB package validate VALID；v3 网关 OVB_ECU_READY + 演示平台 200；AegisDrive 侧 build/vet/回归绿；2026-08-16 补充：AegisDrive 全闭环 24/24 PASS + OVB 骨架 E2E PASS + 云/车端独立密钥交叉配对验证 PASS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | AegisDrive: 9c8fa87a+36c3c44f+5a86ede5+6f1a2818+429a99fb+0fddb4cd；OVB: 433cc5f+c8e33f9+76f156a+f0346e2+05fe9bd+3cf294f |
| cr | CR-16 |
| 能力切片 | vehicle-cloud-messaging（新建） |
| base_commit | f077ebd4（M7 分支末） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = f077ebd4

实现 Agent 必须从该提交创建干净 worktree，禁止携带未提交改动进入任务。

## 定位（用户 2026-08-16 裁决）

M8 **不是"新增 MQTT 功能"**，而是把 M1..M7 已验证的 MQTT 能力从"库 + 测试"
提升为 **Deployable Vehicle–Cloud Connectivity Runtime**（可部署车云连接层）。
要能现场演示：云端点一下 → 消息经 MQTT 到车 → 车端验证执行 → OVB 车辆状态
变化 → 回执回云 → 云端页面显示结果/证据。**各模块都有但产品没闭环 = 失败。**

完整生产链（本任务必须接成可运行系统）：

```text
Web Console → HTTPS POST /ota/campaigns（或 /commands）→ Cloud 业务对象
  → Outbox → mqtt-publisher → Broker → vehicle/{id}/ota/command（或 commands/request）
  → Gateway-v3（SignedEnvelope + Authority 校验）→ vehicle.Executor
  → OVB / Simulator 执行 → HTTPS 拉 manifest/package
  → 执行结果 → MQTT vehicle/{id}/ota/status（或 commands/result）
  → mqtt-ingress → Inbox → 业务/Authority → Cloud 状态 → Web Console 查询
```

## 任务目标（可验收，最小生产连接层，不扩展成大型消息平台）

### A. 云侧连接层（cloud-workers-go 内新增可运行进程）
1. **mqtt-broker 入主线 compose**：把 M1 分支已验证的 mosquitto 配置（TLS 8883 +
   ACL）合入 `deploy/runtime-v1/compose.yaml`（mqtt-broker 服务 + mosquitto/ 资产 +
   cert 脚本）；不改动既有 22 个服务；
2. **mqtt-publisher** `apps/cloud-workers-go/cmd/mqtt-publisher/main.go`（新建）：
   循环 ClaimBatch(message_outbox PENDING) → MQTT QoS1 Publish → PUBACK 后
   MarkPublished（复用 `internal/messaging/outbox` Publisher）；真实 broker；
3. **mqtt-ingress** `apps/cloud-workers-go/cmd/mqtt-ingress/main.go`（新建）：
   订阅车→云 topics（commands/result、ota/progress、ota/result、telemetry、
   presence、events/risk、events/security、v2x/evidence）→ Inbox insert（去重）→
   信封验证 + Authority（复用 `internal/messaging/inbox` + envelope + authority）
   → 调用业务（command/ota/telemetry/presence/events 的既有 Ingestor 语义）；
4. **/commands 路由接 Outbox**：cloud-api-go 新增 `POST /api/v1/vehicles/{id}/commands`
   → CommandService.Create（复用 M5 的 `internal/command/service.go` 语义，签信封
   + INSERT cloud_commands + Enqueue outbox）→ 202；`GET /api/v1/commands/{id}`
   状态查询；OTA 创建路径（POST /api/v1/ota/campaigns 已有）在 handler 内接
   OTAService 的 outbox Enqueue（M6 语义）；
5. **配置注入**：publisher/ingress 通过 env（broker URL、证书路径、MySQL DSN）
   装配，不硬编码。

### B. 车侧网关（2026-08-16 用户裁决：**网关正式归属 OVB**——正式实现在
`apps/aegis-gateway-v3`（OVB 仓库，作为 `native_process` ECU 节点承载，
含决策链/控制台/wire 协议，E2E PASS）；AegisDrive `apps/trusted-gateway-v3`
为同源历史原型（M8 演示与云侧闭环仍引用其语义，不再作为网关正式代码库））
6. **MQTT 车辆通道** `apps/trusted-gateway-v3/internal/mqttc`（新建，Go paho）：
   TLS（CA+车端证书，client_id=gateway-{id}）连接 broker；订阅云→车
   （commands/request、ota/notify、credentials/revoke、digital-key/notify）；
   发布车→云（presence、telemetry、commands/result、ota/progress、ota/result）；
7. **命令执行接线**：收到 commands/request 信封 → 验签（Ed25519+digest）→ 解析
   action → 调 v3 既有 `gate.Decide`（KERI+链+绑定+trust+policy，DEMO 或 cloud
   truth）→ ALLOW → `vehicle.Executor.Execute`（OVB 或 simulator）→ 回传
   commands/result（success/failure + 决策证据）；DENY/BLOCKED → result 带原因；
8. **OTA 通知接线**：收到 ota/notify → 经 Executor 执行模拟安装 → 上报
   ota/progress + ota/result；
9. **撤销通知接线**：credentials/revoke / digital-key/notify → 更新本地授权缓存，
   日志可观测；
10. **OVB 执行**：vehicle.Executor 已支持 OVB（internal/vehicle/ovb.go，经 HTTP
    bridge 驱动 OVB Runtime）；M8 验收用 simulator 后端跑通闭环（OVB 真机接线
    需 Linux bridge，列为后续部署项）；
11. **网页演示台不变**：console（decide API + 静态 UI）保持可用；MQTT 与 HTTP
    decide API 并行，共用决策链与执行器。

### C. 验收（真实 broker + 真实 MySQL + v3，两个 E2E 场景）
- **OTA 场景**：HTTPS 创建 campaign → outbox → mqtt-publisher → broker →
  gateway-v3 收到 ota/notify → 决策链 ALLOW → Executor 执行 → ota/progress →
  ota/result 回传 → mqtt-ingress → Inbox → campaign 状态更新；
- **Remote Command 场景**：HTTPS 创建 command → 同链 → gateway 执行 → 
  commands/result 回传 → cloud_commands ACKED；
- presence=ONLINE（gateway 连接）/ OFFLINE（断开）；伪造签名命令被拒；
- 网页 decide API 回归。

## 允许修改

```text
- deploy/runtime-v1/compose.yaml（仅新增 mqtt-broker 服务 + mosquitto/ 资产）
- deploy/runtime-v1/mosquitto/**（mosquitto.conf、acl、cert 脚本）
- apps/cloud-workers-go/cmd/mqtt-publisher/**（新建）
- apps/cloud-workers-go/cmd/mqtt-ingress/**（新建）
- apps/cloud-workers-go/internal/command/service.go（M5 已有；如需微调允许）
- apps/cloud-api-go/internal/http/handlers/commands.go（新建 /commands 路由）
- apps/cloud-api-go/internal/http/router.go（注册 /commands 路由；不改既有路由）
- apps/trusted-gateway-v3/internal/mqttc/**（新建）
- apps/trusted-gateway-v3/cmd/gateway/main.go（装配 MQTT 通道）
- apps/trusted-gateway-v3/internal/config/config.go（新增 AEGIS_MQTT_*）
- apps/trusted-gateway-v3/go.mod、go.sum（仅新增 paho）
- scripts/verification/mqtt/m8_gateway_demo.ps1（新建）
- evidence/current/TASK-057-MQTT-M8-GATEWAY-DEMO/**（证据目录）
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
- 既有 22 个 runtime-v1 服务定义（除新增 mqtt-broker）
- apps/trusted-gateway-v3/internal/console/**、gate/**、truth/**、vehicle/**（语义不动，只新增调用方）
- apps/cloud-workers-go/internal/messaging/**（M1..M7 冻结；只新增 cmd/ 入口）
- apps/cloud-api-go 既有路由/契约/数据模型（只新增 /commands）
- 公共协议契约（信封/Topic/ACL 语义不动，不重新设计密码学）
- 其他测试的参数与超时
```

## 前置条件

- M1..M7 已提交；本任务从 f077ebd4 建 worktree；
- 真实 Mosquitto + 真实 MySQL + 车端/cloud 测试证书（M1 模式）；
- paho MQTT Go 库（经代理 go get）；v3 可 DEMO TRUTH 模式运行；
- **TLS / SignedEnvelopeV1 / vehicle identity / topic ACL 保持现有冻结语义**。

## 验收命令

```text
# 1) 静态与单元（含 v3 / cloud-workers / cloud-api 回归）
cd apps/trusted-gateway-v3 && go build ./... && go vet ./... && go test ./... -count=1
cd apps/cloud-workers-go && go build ./... && go vet ./... && go test ./... -count=1
cd apps/cloud-api-go && go build ./... && go vet ./... && go test ./... -count=1

# 2) 真实环境 E2E（真实 MySQL + 真实 Mosquitto + v3 + publisher + ingress）
pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m8_gateway_demo.ps1
```

退出码 0 = PASS；任一非 0 = FAIL。

### m8_gateway_demo.ps1 必须覆盖
1. broker + MySQL 就绪；publisher + ingress 进程启动；v3 网关启动（MQTT 通道）；
2. presence=ONLINE（DB/日志）；gateway 断开 → OFFLINE；
3. **OTA E2E**：HTTPS 创建 campaign → publisher 投递 → v3 收到 notify →
   决策 ALLOW → 执行 → progress/result 回传 → ingress → campaign 状态更新；
4. **Remote Command E2E**：HTTPS 创建 command → 同链 → commands/result 回传 →
   cloud_commands ACKED；
5. 伪造签名命令 → v3 拒绝（不执行）；
6. 网页 decide API 回归（HTTP 仍返回 verdict）。

## 必须产生的证据
- 命令 1/2 原文输出 + 退出码
- publisher/ingress 进程日志、v3 网关日志（连接/命令/决策/回传/拒绝）
- outbox/inbox/campaign/commands DB 行快照
- broker packet 观察、证书指纹
- changed-paths、git diff / commit metadata、manifest.sha256、残留检查

## 提交条件
- 全部验收 PASS → 允许提交（`feat(messaging): m8 deployable vehicle-cloud connectivity runtime`），
  validation_status = VALIDATED，integration_status = COMMITTED；
- 任一 FAIL → validation_status = REJECTED，COMMIT = NONE，进入修复轮次（≤2）。

## 审计要求
审计 Agent 独立重放命令 1/2，核对：完整链（HTTP→outbox→publisher→broker→
gateway→executor→result→ingress→inbox→cloud 状态）真实跑通，非分段 mock；
冻结语义（TLS/信封/Topic/ACL）未改动；既有服务/路由/语义回归全绿。

## 停止条件
max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 → 新 CR/ADR（如需要）。
