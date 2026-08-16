# ADR-017 — 统一 Authority Engine（HTTP/MQTT 共享授权入口）

状态: **RATIFIED**（CR-16 AUTHORIZED 2026-08-16；实现未开始）
日期: 2026-08-16
关联 CR: **CR-16**（AUTHORIZED） · ADR-012（KERI-Besu 双最终性）· ADR-014 · ADR-015
关联现状: `apps/cloud-workers-go/internal/authorityruntime/ports.go`（IdentityPort/TrustPort/LeasePort/UpgradePort）、`internal/keri/durable.go`（DurableKELStore）、`internal/projection*`（Besu projection）

## 背景

若 HTTP 与 MQTT 各建一套授权，必然出现行为漂移（HTTPAuthorization / MQTTAuthorization 双体系）。现有 `internal/authorityruntime` 已有 Port 边界思想（fail-closed adapter、role-scoped ports），但没有统一 `Authorize(ctx, context)` 入口，也没有面向消息信封的验证序列。本 ADR 冻结统一授权引擎。

## 决策

1. **唯一入口**（`internal/authority`，M2 落地）：

```go
type AuthorizationContext struct {
    SubjectID      string   // Besu/业务主体
    VehicleID      string
    AID            string   // KERI AID

    Action         string   // e.g. door.unlock, ota.install
    Resource       string   // e.g. vehicle:VEH-001, capability:CAP-...

    CapabilityID   string
    ControlEpoch   uint64

    KELSequence    uint64   // 信封 authority 快照
    KELEventDigest string
    MessageID      string

    Transport      string   // "mqtt" | "http"
    AuthorityMode  string   // CURRENT | HISTORICAL（ADR-015 MessageTypePolicy）
}

type AuthorizationDecision struct {
    Allowed bool
    Code    DecisionCode
    Reason  string
}

func (e *Engine) Authorize(ctx context.Context, req AuthorizationContext) AuthorizationDecision
```

HTTP Adapter 与 MQTT Inbox 都调用同一个 `Authorize`；禁止各自实现授权逻辑。

2. **验证序列（顺序冻结）**：
   1. Transport identity binding（MQTT：TLS cert ↔ client_id ↔ vehicle_id ↔ keri_aid ↔ besu_subject_id；HTTP：现有认证上下文）
   2. KERI current/historical state（CURRENT 模式读当前 KEL；HISTORICAL 模式按信封 authority 快照）
   3. signature（Ed25519，ADR-015 canonical hash）
   4. fork/recovery state（KEL fork 检测）
   5. Besu projected authority state（Governance/Control Registry projection，非实时 eth_call）
   6. binding（vehicle ↔ AID ↔ subject）
   7. capability（存在 + 未吊销）
   8. scope（action ∈ capability scope）
   9. control epoch（信封 control_epoch ≥ 权威当前 epoch，且未被吊销）
   10. freshness（TTL 窗口，ADR-015）
   11. replay（inbox message_id 去重 / nonce 窗口）

3. **决策码（禁止返回裸 true/false）**：

```text
AUTHORIZED
DENY_KERI_INVALID
DENY_KERI_FORKED
DENY_KERI_STALE_KEY
DENY_GOVERNANCE_REVOKED
DENY_STALE_CONTROL_EPOCH
DENY_BINDING_MISMATCH
DENY_CAPABILITY_INVALID
DENY_CAPABILITY_SCOPE
DENY_MESSAGE_EXPIRED
DENY_REPLAY
DENY_TOPIC_SCOPE
ERROR_AUTHORITY_UNAVAILABLE
```

决策码必须落库（inbox.decision_code / audit），供审计与前端展示。

4. **CURRENT vs HISTORICAL 语义**（与 ADR-015 MessageTypePolicy 对应）：
   - CURRENT：远程控制类必须满足当前 KERI 状态 + 当前 control epoch；KERI rotation / Besu revoke 后旧 control key 或旧 epoch 消息一律 `DENY_KERI_STALE_KEY / DENY_STALE_CONTROL_EPOCH`；
   - HISTORICAL：证据类按信封内 authority 快照校验，禁止用新 key 否决断网补传的旧事件；
   - rotation/revoke 事件到达时：invalidate authorization cache（必要时 disconnect MQTT client），防止旧会话继续获权。

5. **Telemetry 快速路径**：telemetry/高频事件不得逐条做完整 11 步 + eth_call；快速路径 = identity binding + signature + cached/projected authority（TTL 内）→ 业务摄入；完整验证只对控制类消息执行（ADR-014 R3/§17）。

6. **fail-closed**：KERI/Besu/projection 不可用时新控制状态只能 PENDING_GOVERNANCE（对齐 ADR-012 决策 6）；授权引擎任何依赖不可用 → `ERROR_AUTHORITY_UNAVAILABLE` 而非乐观放行。

7. **与现有代码关系**：`internal/authority` 复用 `internal/authorityruntime` 的 Port 概念与 `internal/keri`、`internal/projectioningest` 的 provider，不重写 KERI 密码学与 Besu 链交互；新增 provider 接口（keri_provider / governance_provider / capability_provider / binding_provider）在 M2 任务包定义。

## 理由

- 单一入口消除双体系漂移，HTTP/MQTT 行为一致、可统一审计；
- 结构化决策码让"为什么拒绝"可观测、可测试、可展示（前端可直接渲染 DENY 原因）；
- CURRENT/HISTORICAL 双模式同时满足"远程控制必须用最新权威"与"历史证据不能被新 key 否决"两个硬要求；
- fail-closed 与 ADR-012 双最终性一致：链离线不产生新权威。

## 后果

**正面**：授权逻辑单点维护；攻击场景（KERI rotate 后重放、stale epoch、跨车 topic、过期能力）全部落到同一组决策码；审计证据完整。

**负面**：统一引擎需为所有业务域登记 Action/Resource/Scope（初始成本）；cached authority 引入 TTL 一致性窗口（需定义最大 staleness）；HISTORICAL 校验需要信封 authority 快照可信（依赖 M1 TLS + M2 KERI 验证链完整）。
