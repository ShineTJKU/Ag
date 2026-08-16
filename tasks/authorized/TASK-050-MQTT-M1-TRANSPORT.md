# TASK: TASK-050 MQTT M1 Transport Foundation（车云消息传输层）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（CR-16 AUTHORIZED 2026-08-16） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-16，11/11 PASS，真实 broker+TLS） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | aec780df（实现）+ a3739ef7（证据） |
| cr | CR-16 |
| 能力切片 | vehicle-cloud-messaging（新建） |
| base_commit | 994e1a17（M0 治理提交） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 994e1a17

实现 Agent 必须从该提交创建干净 worktree，禁止携带未提交改动进入任务。

## 任务目标（可验收）

建立车云消息传输层（M1 Transport Foundation，对应 ADR-014 决策 6/7、ADR-016 决策 2/3/4）：

1. **Topic Namespace V1 常量包**：`internal/messaging/topics` 冻结 `aegisdrive/v1/vehicles/{id}/...` 全部 13 个 topic 常量（8 车→云 + 5 云→车，见 ADR-016/VEHICLE_CLOUD_PROTOCOL_BOUNDARY.md §2），并校验 topic 与 message_type 映射；
2. **MQTT 客户端封装**：`internal/messaging/mqtt` 提供 TLS 连接配置（ca/cert/key 文件、client_id 身份绑定）、connect + 自动 reconnect、QoS1 publish/subscribe、连接状态回调（供 presence/metrics 消费）；
3. **Broker 部署资产**：`deploy/runtime-v1/` 新增 `mqtt-broker`（Mosquitto）服务：compose service + `mosquitto.conf`（TLS 8883 + ACL 文件）+ TLS 证书生成脚本（测试 CA/车端证书，**私钥不提交**）+ 按 ADR-016 §3 模板的 ACL 配置；
4. **health / metrics**：mqtt 客户端暴露连接状态（connected/disconnected/reconnecting）、重连计数、publish/subscribe 计数（进程内指标，供后续 ingress/publisher 使用）；
5. **验收脚本**：`scripts/verification/mqtt/m1_transport.ps1` 执行真实 broker + TLS 验收（下述命令 3）。

## 允许修改

```text
- apps/cloud-workers-go/internal/messaging/**（新建：topics/、mqtt/、acl/，仅 M1 传输层内容）
- apps/cloud-workers-go/go.mod、go.sum（仅新增 MQTT 客户端库依赖，版本记录于任务卡；不得动其他依赖）
- apps/cloud-workers-go/internal/messaging/**/*_test.go（新增测试）
- deploy/runtime-v1/compose.yaml（仅新增 mqtt-broker 服务；不得改既有服务定义）
- deploy/runtime-v1/mosquitto/**（新建：mosquitto.conf、acl、cert 生成脚本）
- deploy/runtime-v1/scripts/generate-mqtt-certs.ps1（新建；输出到 deploy/runtime-v1/secrets/ 或临时目录，私钥 git-ignored）
- scripts/verification/mqtt/m1_transport.ps1（新建）
- evidence/current/TASK-050-MQTT-M1-TRANSPORT/**（证据目录）
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
- 既有 HTTP 业务实现（ota/digitalkey/v2x/command/telemetry/evidence/anchor/soc/projection/authorityruntime）
- apps/cloud-api-go/**、apps/vehicle-ingress-go/**（本任务不接业务）
- deploy/runtime-v1/compose.yaml 中除 mqtt-broker 外的任何既有服务
- 公共 HTTP API / 协议契约 / 数据模型（本任务只新建，不改既有）
- 其他测试的参数与超时
```

## 前置条件（环境事实，2026-08-16 复勘）

- 本机网络**经系统代理 `http://127.0.0.1:7890` 可达**（Windows 系统代理 ProxyEnable=1；
  实测 `proxy.golang.org` HTTP 200、`github.com` 200、`registry-1.docker.io` 401=可达）。
- Go 依赖拉取实测：`GOPROXY=https://proxy.golang.org,direct` + `HTTPS_PROXY/HTTP_PROXY=http://127.0.0.1:7890`
  下 `go mod download github.com/eclipse/paho.mqtt.golang@v1.4.3` → EXIT=0。
- Docker 镜像实测：`docker pull eclipse-mosquitto:2.0` → 成功（digest
  sha256:212f89e1eaeb2c322d6441b64396e3346026674db8fa9c27beac293405c32b3c）。
- **执行结果（2026-08-16）**：前置条件满足，M1 完整验收 11/11 PASS（证据 evidence/current/TASK-050-MQTT-M1-TRANSPORT/）。
- 因此 M1 的"real broker + real TLS"验收**无需降级**；执行时 Go 命令须带代理环境变量
  （`$env:HTTPS_PROXY='http://127.0.0.1:7890'; $env:HTTP_PROXY='http://127.0.0.1:7890';
  $env:GOPROXY='https://proxy.golang.org,direct'`），mosquitto 镜像可直接 docker pull。
- 若执行时网络再次不可达：real-broker 项记为 `BLOCKED_PRECONDITION`，**禁止**用本地 fake
  broker / 假 TLS 冒充 PASS（AGENTS.md 铁律）。

## 验收命令

```text
# 1) 静态与单元（无外部依赖）
cd apps/cloud-workers-go && go build ./internal/messaging/... && go vet ./internal/messaging/...
cd apps/cloud-workers-go && go test ./internal/messaging/... -count=1

# 2) 依赖与构建一致性（前置条件满足时）
cd apps/cloud-workers-go && go mod tidy && go build ./... 

# 3) 真实环境验收（前置条件满足时；否则逐项记录 BLOCKED_PRECONDITION）
powershell -File scripts/verification/mqtt/m1_transport.ps1
```

退出码 0 = PASS；任一非 0 = FAIL；前置条件缺失时验收脚本必须输出 BLOCKED_PRECONDITION 且不产生 PASS 声明。

### 验收脚本 m1_transport.ps1 必须覆盖

1. real broker 启动（mosquitto 容器，TLS 8883 + ACL 加载）；
2. 合法证书连接 → CONNECTED（连真实 broker，非模拟）；
3. wrong cert（未签发的车端证书）→ 连接被拒（DENY）；
4. wrong topic（跨车 `vehicles/VEH-002/#`）publish → 被 ACL 拒绝（DENY_TOPIC_SCOPE）；
5. broker 重启 → 客户端自动 reconnect 成功（reconnect PASS）；
6. health/metrics 输出包含 connected 状态与重连计数；
7. 证书指纹写入证据（不含私钥）。

## 必须产生的证据

- 命令 1/2/3 原文输出 + 退出码
- broker 配置（mosquitto.conf）、ACL 文件、证书指纹清单（无私钥）
- packet 观察（连接/拒绝/重连事件日志）
- changed-paths 清单、git diff / commit metadata、manifest.sha256
- 残留检查（无遗留 broker 进程/端口占用）
- 前置条件缺失时：BLOCKED_PRECONDITION 记录（环境快照、探测命令输出）

## 提交条件

- 全部验收 PASS → 允许提交（`feat(messaging): mqtt m1 transport foundation`），
  validation_status = VALIDATED，integration_status = COMMITTED；
- 前置条件缺失导致真实环境项 BLOCKED → 单元/静态项通过但整体
  validation_status = BLOCKED_PRECONDITION，**COMMIT = NONE**（不提交半成品），
  保留工作区与证据供审计；环境恢复后重跑命令 2/3；
- 任一 FAIL → validation_status = REJECTED，COMMIT = NONE，进入修复轮次（≤2）。

## 审计要求

审计 Agent 独立重放命令 1/2/3，核对：变更路径全部在允许范围内；无 fake broker 冒充；
ACL 拒绝与 reconnect 有真实 packet 证据；私钥未提交；既有 compose 服务未被改动。

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 → 需求/设计/测试/工具判定 →
新 CR/ADR（如需要）。
