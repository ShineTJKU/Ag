# RM2-04P-WIRE DECISION：TypedAuthorization Production Business-Ingress Wiring（P0）

> 状态: **RATIFIED** | 2026-08-11 | 决策者: 甲方技术负责人（用户）| 记录: Hermes Agent team-lead
> 关联: RM2-04P（组件闭环）、RM2-G3、RM2_P2_SEQUENCING_FULL_CLOSURE、RM2-INT-GWV2、RM2-FINAL
> 性质: 生产授权接线缺口修复；G3 重新定性；P0 优先级

## 1. 缺口事实（新审计发现）

```text
AuthorizationHost 已构造（handlers.go:97）+ 依赖注入 + 集成测试直连 host.Authorize PASS（8/0）
≠ 真实 OTA/DK/V2X HTTP 业务入口调用 AuthorizationHost

状态 = IMPLEMENTED + ASSEMBLED + TESTED ≠ PRODUCTION-WIRED
```

**真实 HTTP 请求路径（客户端 → router → 业务 handler）不经过授权检查。**
这是会推翻"真实生产授权闭环"主张的 P0 缺口，不得等到 FINAL 才补。

## 2. G3 重新定性

历史事实保留（不删除原证据）：
```text
G3 ORIGINAL AUDIT = PASS（基于 component/host-level production assembly tests）
```
新增审计事实说明原验收条件中"真实业务 HTTP ingress"理解过宽，因此：
```text
G3 CURRENT STATUS = BLOCKED
BLOCKER = RM2-04P-WIRE
PREVIOUS RESULT = HISTORICAL PASS, SUPERSEDED BY NEW FINDING
```
**在 RM2-04P-WIRE PASS 前，G3 与 FINAL Layer 1 不得宣称"真实 HTTP 生产授权闭环 PASS"。**

## 3. 新卡

```text
RM2-04P-WIRE — TypedAuthorization Production Business-Ingress Wiring
优先级 = P0（先于 RM2-09/10/11 后续验收推进）
范围 = 只修"业务 HTTP ingress 调用 AuthorizationHost"这一件事
```

## 4. 必须完成

- OTA：真实业务 HTTP handler 在产生不可逆业务副作用前调用 AuthorizationHost.Authorize；
  DENY/FREEZE/BLOCKED 立即 fail-closed，禁止继续生成 permit/grant/task/执行命令
- Digital Key：真实 issue/unlock/control/offline-use 入口调用同一 TypedAuthorization 权威
  （不能只在 worker/test 内验证）
- V2X：真实 allocation/publish/confirm 等 RM2 profile 入口经过 TypedAuthorization；
  candidate/reputation policy 作为 V2X domain policy 保留，不得删除
- operation_id 由现有生产操作链贯穿进入 AuthorizationHost，禁止 handler 另造
- Authorization decision / authority snapshot / reason code 按 RM2-04 语义真实落库
- 业务 handler 不得复制 Control/Eligibility/Capability/Trust/Risk 判断；
  只调用 AuthorityRuntime/AuthorizationHost
- 缺任何 mandatory authority dependency → BLOCKED/DENY，禁止默认 ACTIVE/LOW_RISK/ALLOW
- 真实 HTTP 测试从 httptest/实际 server route 发请求（router→handler→AuthorizationHost），
  禁止测试直接调用 host.Authorize()
- 至少验证：ALLOW / CAPABILITY_SUSPENDED→DENY / ELIGIBILITY_REVOKED→DENY /
  CONTROL_FORKED→FREEZE / AuthorizationHost 不可用→BLOCKED
- anti-bypass：对所有宣称受 TypedAuthorization 管理的 mutation handler 做生产 caller 扫描，
  不能只修一个 OTA endpoint

## 5. Action Mapping（审计绕过入口用）

```text
HTTP endpoint → TypedAction → Resource/Target → Required Authority → Domain Policy

POST OTA permit/accept/key-grant → OTA_* → vehicle/grant → TypedAuthorization → OTA domain
POST DK issue/unlock/control/offline-use → DK_* → device/lease → TypedAuthorization → DK domain
POST V2X allocation/publish/confirm → V2X_* → pseudonym/vehicle → TypedAuthorization → V2X domain
```

纯查询端点（GET /operations/{id}、/audit-bundle、/projection/state）**不得**被业务授权门禁污染。

## 6. 破坏性证明（必需）

```text
capability 当前状态 ACTIVE
→ 真 HTTP 请求 → 200/ALLOW
→ 真实 Settlement → Transition → CapabilityEpoch N+1 = SUSPENDED
→ 再次发送完全相同类型的真 HTTP 请求
→ Router → Handler → AuthorizationHost → CapabilityPort.Resolve(N+1) → DENY
→ 业务表/命令表无新的不可逆副作用
```

## 7. 依赖影响

- RM2-G3：BLOCKED（BLOCKER = RM2-04P-WIRE）
- RM2-FINAL Layer 1：不宣称真实 HTTP 授权闭环 PASS，直到 RM2-04P-WIRE PASS
- RM2-09/10/11：已完成状态保留（历史证据有效），但其"最终验收推进"暂停，
  先收生产入口缺口
- RM2-INT-GWV2：Layer 2 依赖 TypedAuthorization 生产入口，同样受影响

— 甲方技术负责人（用户）拍板 | Hermes Agent 记录 | 2026-08-11
