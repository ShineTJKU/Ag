# RM2-04P-WIRE DECISION-A/B：Signed Envelope Wire Contract + DK/V2X Authority Pipeline

> 状态: **RATIFIED** | 2026-08-11 | 决策者: 甲方技术负责人（用户）| 记录: Hermes Agent team-lead
> 关联: RM2_04P_WIRE_PRODUCTION_INGRESS.md（P0 卡）
> 性质: 授权签名 envelope 公共契约变更（显式治理）+ DK/V2X 接入同一权威管线（独立 domain policy）

## DECISION-A：签名 RM2 Envelope Wire Surface（APPROVED，显式契约变更）

```text
DECISION-A = APPROVED
PUBLIC CONTRACT CHANGE = YES
GOVERNANCE = REQUIRED
```

**SignedOperationEnvelope 冻结字段**（必须先治理冻结再实现，worker 不得顺手改）：
```text
protocol_version / operation_id / actor_identity_id / operation_key_id /
vehicle_id / gateway_id / action_type / resource_id / issued_at / expires_at /
nonce / key_state_sequence / capability_epoch / payload_digest /
signature_algorithm / signature
```
签名对象 canonical encoding（方向：canonical CBOR）。

**服务端处理顺序**（任何业务副作用前 fail-closed）：
```text
HTTP mutation → parse envelope → canonicalize signed fields → verify signature
→ replay/nonce/expiry → resolve control key → AuthorizationHost.Authorize
→ business side effect
```
缺 envelope / 签名错误 / 过期 / nonce replay / key stale → fail-closed。

**范围限制**：只加给**受治理业务动作的生产入口**。管理后台 CRUD、内部运维接口维持原 JWT/RBAC 契约，
不得为 RM2 一次性改整个 API 协议。

## DECISION-B：DK/V2X 接入同一权威管线（YES，但非复制 OTA）

```text
DECISION-B = YES
COMMON AUTHORITY PIPELINE = SAME
DOMAIN ACTION / POLICY = DIFFERENT
```

公共硬门禁一致：
```text
Signed Envelope → Control → Identity → Binding → Eligibility → CapabilityEpoch
→ Trust → ContextualRisk → Domain Policy → TypedAuthorization Decision
```

三域独立 action mapping：
```text
OTA:  OTA_PERMIT_ISSUE / OTA_GATEWAY_ACCEPT / OTA_KEY_GRANT / OTA_FIRST_IRREVERSIBLE_STEP
DK:   DK_ISSUE / DK_UNLOCK / DK_CONTROL / DK_OFFLINE_USE / DK_RECONCILE
V2X:  V2X_ALLOCATE / V2X_PUBLISH / V2X_CONFIRM
```
V2X candidate/reputation、DK lease、OTA pre-state 仍属 domain policy，不得塞进 AuthorizationHost 公共代码。

## 收口顺序（RM2-04P-WIRE 后续）

```text
1. 冻结 SignedOperationEnvelope wire contract
2. OTA 已完成部分回归
3. DK mutation ingress 接 AuthorizationHost
4. V2X mutation ingress 接 AuthorizationHost
5. anti-bypass 全仓扫描
6. 三域真实 HTTP E2E
7. G3 重新复验
```

## 最终验收矩阵（三域各自证明，不只是"有没有调用 Authorize"）

OTA：Capability N ACTIVE → HTTP ALLOW；Settlement → N+1 SUSPENDED；same HTTP → DENY；no side effect
DK：Lease/Capability ACTIVE → HTTP ALLOW；feedback transition → FROZEN/SUSPENDED；same HTTP → DENY；no new grant/task/use
V2X：allocation/capability/trust valid → HTTP ALLOW；feedback 改权威状态；next HTTP → DENY/RESTRICTED

统一负向测试：
```text
missing envelope → BLOCKED
bad signature → DENY
expired envelope → DENY
nonce replay → DENY
stale key sequence → DENY/FREEZE
stale capability epoch → DENY
Control FORKED → FREEZE
AuthorizationHost nil → BLOCKED
```

**anti-bypass 验收**：列出全部受治理 mutation endpoint，逐个证明真实 production caller 到
AuthorizationHost；禁止"Host 构造了、测试直调过、业务 handler 不调用"。

## 状态语义

```text
RM2-04P-WIRE = IN_PROGRESS（DECISION-A/B 已授权，worker 继续）
G3 = REOPENED / BLOCKED_BY_RM2-04P-WIRE（三域真实 HTTP ingress 全过后恢复 PASS）
```

## worker 一句话裁决

> 授权 Signed RM2 Envelope 公共 wire contract 变更，先显式治理冻结；DK/V2X 必须与 OTA 一样
> 经过同一 TypedAuthorization 权威管线，但各自保留独立 action mapping 和 domain policy。
> 继续实现，不得使用默认 ALLOW、测试直调或 handler bypass。

— 甲方技术负责人（用户）拍板 | Hermes Agent 记录 | 2026-08-11
