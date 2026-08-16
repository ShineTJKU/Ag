# TASK: TASK-051 MQTT M2 Envelope + Authority（消息信封与统一授权）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（CR-16 AUTHORIZED 2026-08-16） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-16，8 场景决策矩阵 PASS + 真实 broker 信封传输） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | 7308b8ea（实现）+ a13e4b02（证据） |
| cr | CR-16 |
| 能力切片 | vehicle-cloud-messaging（新建） |
| base_commit | aec780df（M1 实现提交；证据提交 a3739ef7 已并入同一分支） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = aec780df

实现 Agent 必须从该提交创建干净 worktree，禁止携带未提交改动进入任务。

## 任务目标（可验收）

落地 ADR-015（SignedEnvelopeV1 + canonical hash）与 ADR-017（统一 Authority Engine）：

1. **信封包** `internal/messaging/envelope`：
   - `SignedEnvelopeV1` 结构（JSON 字段冻结，见 ADR-015 §1）+ 序列化/反序列化 + 字段校验；
   - `CanonicalHashV1`：按 ADR-015 §2 冻结公式（14 字段按序拼接，SHA-256），
     **禁止对含 signature 的完整 JSON 直接签名**；
   - `Sign`/`Verify`（Ed25519，KERI control key）；payload_digest 校验；
   - `MessageTypePolicy` 注册表：authority_mode（CURRENT/HISTORICAL）、ttl、
     replay_policy、required_capability、allowed_direction（初始条目见任务目标 4）；
2. **统一 Authority Engine** `internal/authority`：
   - `AuthorizationContext` / `AuthorizationDecision`（ADR-017 §1 结构）；
   - `Engine.Authorize(ctx, req)` 按 ADR-017 §2 十一部验证序列执行；
   - 决策码全表（AUTHORIZED / DENY_KERI_INVALID / DENY_KERI_FORKED /
     DENY_KERI_STALE_KEY / DENY_GOVERNANCE_REVOKED / DENY_STALE_CONTROL_EPOCH /
     DENY_BINDING_MISMATCH / DENY_CAPABILITY_INVALID / DENY_CAPABILITY_SCOPE /
     DENY_MESSAGE_EXPIRED / DENY_REPLAY / DENY_TOPIC_SCOPE /
     ERROR_AUTHORITY_UNAVAILABLE）；
   - fail-closed：任何依赖不可用 → ERROR_AUTHORITY_UNAVAILABLE，绝不乐观放行；
3. **Provider 接口**（可注入，M2 内实现内存 test double，真实 provider 后续任务接线）：
   - `KERIProvider`：按 aid+kel_seq 解析 control key + 校验 Ed25519 签名 +
     fork/stale-key 判定（基于 `internal/keri` 的 verify/kelstate 语义）；
   - `GovernanceProvider`：control_state（ACTIVE/FORKED/REVOKED）与
     control_epoch 校验（对齐 `internal/controlstate` Status 语义）；
   - `BindingProvider`：vehicle↔AID↔subject 绑定校验（对齐
     `vehicle_gateway_bindings` 语义）；
   - `CapabilityProvider`：capability 存在/未吊销/scope 校验；
   - `ProjectionProvider`：Besu projection 权威状态（对齐 projectioningest）；
4. **MessageTypePolicy 初始注册表**（冻结，与 ADR-016 topic 表对应）：
   - CURRENT：command.request（door.unlock 等远程控制）、ota.install.notify、
     policy.update、credentials.revoke、digital-key.notify；
   - HISTORICAL：v2x.evidence、vehicle.event.security、vehicle.event.risk、
     ota.install.result、command.result、vehicle.telemetry、vehicle.presence；
   - ttl 默认 300s（CURRENT）/ 86400s（HISTORICAL 证据类）；
5. **真实 broker 集成验收**：用 M1 broker，验证信封+权威全链：
   - 合法签名信封 → AUTHORIZED；
   - 伪造签名 → DENY_KERI_INVALID；
   - 旧 KERI key（kel_seq 落后于权威）→ DENY_KERI_STALE_KEY；
   - 过期信封 → DENY_MESSAGE_EXPIRED；
   - 重复 message_id → DENY_REPLAY；
   - 绑定不匹配（topic vehicle ≠ envelope vehicle）→ DENY_BINDING_MISMATCH；
   - 权限范围外 action → DENY_CAPABILITY_SCOPE。

## 允许修改

```text
- apps/cloud-workers-go/internal/messaging/envelope/**（新建）
- apps/cloud-workers-go/internal/authority/**（新建）
- apps/cloud-workers-go/internal/messaging/envelope/**/*_test.go
- apps/cloud-workers-go/internal/authority/**/*_test.go
- apps/cloud-workers-go/internal/messaging/mqtt/m1_integration_test.go（仅新增 M2 集成用例；不得改既有用例）
- scripts/verification/mqtt/m2_envelope_authority.ps1（新建）
- evidence/current/TASK-051-MQTT-M2-ENVELOPE-AUTHORITY/**（证据目录）
```

## 禁止修改

```text
- docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
- 既有 HTTP 业务实现（ota/digitalkey/v2x/command/telemetry/evidence/anchor/soc/projection/authorityruntime/keri/controlstate）
- apps/cloud-api-go/**、apps/vehicle-ingress-go/**
- deploy/runtime-v1/**（M2 复用 M1 broker，不改部署资产）
- internal/messaging/topics、internal/messaging/acl、internal/messaging/mqtt/client.go（M1 冻结内容）
- 公共 HTTP API / 协议契约 / 数据模型（本任务只新建，不改既有）
- 其他测试的参数与超时
```

## 前置条件

- M1 已提交（aec780df/a3739ef7）；本任务从 aec780df 建 worktree；
- broker 镜像与 paho 依赖已就绪（M1 已验证）；网络经代理 127.0.0.1:7890；
- KERI/Besu/Binding/Capability **真实生产代码不重写**——M2 通过 provider 接口
  消费其语义（test double 实现接口；真实接线在 M4/M5 任务包按权威源接线）；
- M2 验收的"旧 key/伪造签名/过期/重放"由 provider 注入确定输入，经真实
  Mosquitto broker + 真实信封编解码验证决策码——**不是 fake broker**。

## 验收命令

```text
# 1) 静态与单元
cd apps/cloud-workers-go && go build ./internal/messaging/... ./internal/authority/...
cd apps/cloud-workers-go && go vet ./internal/messaging/... ./internal/authority/...
cd apps/cloud-workers-go && go test ./internal/messaging/... ./internal/authority/... -count=1

# 2) 真实环境集成（真实 Mosquitto + 真实信封）
pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/verification/mqtt/m2_envelope_authority.ps1
```

退出码 0 = PASS；任一非 0 = FAIL。

### m2_envelope_authority.ps1 必须覆盖（真实 broker）

1. 启动 M1 broker（复用 mosquitto.conf/acl）；
2. 生成合法信封（Ed25519 测试密钥，绑定 VEH-001）→ AUTHORIZED；
3. 篡改 payload → DENY_KERI_INVALID（签名不通过）；
4. kel_seq 落后 → DENY_KERI_STALE_KEY；
5. expires_at 已过 → DENY_MESSAGE_EXPIRED；
6. 重复 message_id（同窗口二次）→ DENY_REPLAY；
7. envelope.vehicle_id ≠ topic vehicle_id → DENY_BINDING_MISMATCH；
8. action 超出 capability scope → DENY_CAPABILITY_SCOPE；
9. 信封经 MQTT publish → 客户端收到 → 决策码可观测（决策写入 stdout 或日志）。

## 必须产生的证据

- 命令 1/2 原文输出 + 退出码
- 信封 JSON 样例（合法/伪造/过期/重放各一）
- 决策码矩阵（8 场景 → 期望决策码 → 实际决策码）
- broker packet 观察（publish/ack）
- changed-paths 清单、git diff / commit metadata、manifest.sha256
- 残留检查（无遗留 broker 进程/端口）

## 提交条件

- 全部验收 PASS → 允许提交（`feat(messaging): mqtt m2 envelope+authority`），
  validation_status = VALIDATED，integration_status = COMMITTED；
- 任一 FAIL → validation_status = REJECTED，COMMIT = NONE，进入修复轮次（≤2）。

## 审计要求

审计 Agent 独立重放命令 1/2，核对：信封 canonical hash 与 ADR-015 公式一致；
决策码与 ADR-017 表一致；provider 仅 test double（无假权威冒充真实）；真实
broker 证据存在；M1 冻结文件未被修改。

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 → 新 CR/ADR（如需要）。
