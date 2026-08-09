# Production Callers — RM2-04P Production TypedAuthorization wiring

## 结论
`PRODUCTION TYPED AUTHZ = WIRED`。生产接线链（RM2-D2 §34 / RM2-04P 卡）已端到端真实打通：

```text
RM2 canonical 签名信封（真实 ECDSA P-256, gateway_identities.public_key_pem）
→ NewProductionRuntime(db)  ← 单一生产装配（prod.go ProductionPorts）
→ AuthorizationHost.Authorize（唯一 AuthorizeTyped 入口，无第二套入口）
→ 11 步硬门禁（control/identity/binding/eligibility/capability/trust/risk/policy/nonce）
→ decision + AuthoritySnapshot 落库（authorization_decisions + authority_snapshots）
→ reason code（ALLOW / CAPABILITY_SUSPENDED / DEPENDENCY_UNAVAILABLE）→ 返回调用方
```

## 生产装配（adapter 装配，RM2-04P 卡）
| 端口 | 生产 adapter | 数据源 | 来源 |
|---|---|---|---|
| Control (step2) | SQLControlAdapter | gateway_identities.key_status（CURRENT profile, G3 不等 KERI） | RM2-04P 新增 |
| Identity (step3) | SQLIdentityAdapter | gateway_identities.key_status | RM2-04 |
| Binding (step4) | SQLBindingAdapter | vehicle_gateway_bindings | RM2-04 |
| Eligibility (step5) | SQLEligibilityAdapter | eligibility_profiles | RM2-03A |
| Capability (step6) | SQLCapabilityAdapter | capability_heads twin-table | RM2-06 |
| Trust (step7, INPUT) | SQLTrustAdapter | entity_reputation | RM2-04P 新增 |
| Risk (step8, INPUT) | SQLRiskAdapter | risk_policies + risk_snapshots(append) | RM2-05A |
| Policy (step9) | RM2BasePolicyAdapter | 解析后的 CapabilityState（最小 typed policy） | RM2-04P 新增 |
| Decisions (10-11) | MySQLDecisionStore | authorization_decisions + authority_snapshots | RM2-04（本卡修正 id 长度溢出） |
| Nonce (step1) | MySQLNonceStore | nonce_records（唯一 nonce_hash replay 守卫） | RM2-04P 新增 |
| Verifier | CanonicalVerifier | gateway_identities.public_key_pem ECDSA P-256 low-S | RM2-04 |

## 生产业务 host（handlers 接线）
- `AuthorizationHost`（host.go）作为唯一生产授权边界，封装同一 `AuthorizeTyped`，把 decision + snapshot + reason code 返回业务层（"不得复制第二套 AuthorizeTyped"）。
- `Handlers`（handlers.go）注入 `AuthorizationHost`（在 NewHandlers 内由 db 装配），使 OTA/DK/V2X 业务 handler 经 `h.AuthorizationHost` 发起 typed authorization。
- 具体 OTA/DK/V2X 生产 gating 硬化 / 复核（把 AuthorizeTyped 对 legacy 检查替代为权威门禁）归 RM2-06C-B / RM2-07（其卡显式"授权复核经 RM2-04P host"）。本卡交付 host 与现实可调用的生产边界，不越权改写 live 业务流程的允许/拒绝语义。

## 真实端到端验证（real MySQL, TestProductionWiringRealDB）
- GATE-0：有可签名 gateway 但缺 eligibility → `BLOCKED(DEPENDENCY_UNAVAILABLE)`（fail-closed，非默认 ACTIVE）。
- GATE-1：全端口就绪 → `ALLOW`；decision + authority_snapshot 均落库（见 db.txt）。
- GATE-2：capability SUSPENDED → `DENY(CAPABILITY_SUSPENDED)`。
- 每个新 adapter（control/trust/nonce/policy）独立 real-DB 负向矩阵（TestRM2PNewAdaptersRealDB）。

## 诚实披露（auditor 复核点）
- **Policy 最小实现**：RM2BasePolicyAdapter 仅按解析后的 CapabilityState（ACTIVE→ALLOW, RESTRICTED→ALLOW_RESTRICTED, 否则→DENY）产出决策，使 ALLOW 路径可到达并持久化。显式 trust/risk 阈值政策（TRUST_BELOW_POLICY / RISK_TOO_HIGH）需在 policy step 可看到解析后的 Trust/Risk（须改 AuthorizeTyped 契约/传入），归 RM2-05B，本卡不实现（避免 DEG-1 复刻 trust/risk）。
- **MySQLDecisionStore 修正**（store.go）：RM2-04 原生成 `operation_id+":snap:"+nanos` 超 VARCHAR(66) 主键，真实 operation id 落库必失败（此前测试用 fakeStore 未触发）。本卡改为 `DigestText("snap:"+op+":"+nanos)` 定宽 66 字符，修复真实持久化缺陷。属 RM2-04P 允许范围内（store 为 authorityruntime 持久化组件）。
- **go build / 回归**：go build ./... EXIT=0；e2e_no_vehicle_test.py PASS=19/0（store/handlers 改动无破坏）。

— backend-dev | RM2-04P | 2026-08-09
