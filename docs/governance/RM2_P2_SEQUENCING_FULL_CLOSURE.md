# RM2 P2 SEQUENCING & FULL CLOSURE DECISIONS（用户全部拍板，无开放项）

> 状态: **RATIFIED** | 2026-08-10 | 决策者: 甲方技术负责人（用户）| 记录: Hermes Agent team-lead
> 关联: RM2_P2_SCOPE_DECISIONS（A-P）、RM2_07_OTA_GOVERNANCE_SPLIT、RM2-ADR-001
> 性质: P2 逐张开卡 + gateway-v2 分层集成 + C++ 边界开放 + supervisor 收窄 + 四层全量闭环定义

## 1. P2 推进顺序（严格 Gate 顺序，逐张解锁，禁止同时解锁）

```text
RM2-08 Offline Digital Key
  ↓
RM2-09 V2X Pseudonym / AllocationEpoch
  ↓
RM2-10 Bounded Cross-Domain Propagation
  ↓
RM2-11 Projection + API v2 + Entity Panorama
  ↓
RM2-INT-GWV2 Gateway-v2 Integration Acceptance
  ↓
RM2-FINAL
```

每次只解锁当前一张及其明确子卡；下一张必须等上一张独立验收完成。禁止 shared worktree 并发污染。

## 2. gateway-v2 分层验收（新增 RM2-INT-GWV2 卡）

不二选一，分两层：

```text
Layer 1 — AegisTrust canonical closure（OTA/DK/V2X → Evidence → QBFT → Settlement → Transition → Next Authorization）
  必须独立成立
Layer 2 — Gateway-v2 integration（Gateway-v2 → AegisTrust TypedAuthorization → execution → evidence → settlement → transition → subsequent operation）
```

- 新增正式集成卡 **RM2-INT-GWV2**（不把 TASK-013..022 混进 RM2 开发历史）
- Gateway-v2 = execution / vehicle-side integration；AegisTrust 拥有 authority / governance / settlement / feedback semantics
- **禁止 Gateway-v2 复制 Eligibility、Capability、Trust、Settlement 逻辑**

## 3. RM2-08 C++ 边界：正式开放 C++ Gateway 修改

不采用"Go reference 做完先算完成"。RM2-08 拆 8 子卡：

```text
RM2-08A Offline Lease / authority checkpoint / UseSlot 数据模型
RM2-08B Go ReferenceOfflineGateway（协议向量 + 服务端开发）
RM2-08C C++ Gateway Offline DK Verifier
RM2-08D Local anti-replay / slot consumption / persistent state
RM2-08E DeviceReceipt + GatewayReceipt
RM2-08F Reconnect Reconciliation
RM2-08G Security / crash / rollback / replay testing
RM2-08H Full Offline DK E2E
```

C++ Gateway 至少真实实现：Verify lease signature / vehicle-device-gateway binding / authority checkpoint /
validity window / allowed action / remaining use budget / slot-counter / persist consumed state / reject replay /
Generate GatewayReceipt。断网时不依赖 Cloud API/Redis/MySQL/Besu RPC 才算离线。

若最终只有 Go reference：`OFFLINE_DK_REFERENCE_MODEL=PASS / OFFLINE_DK_GATEWAY_PRODUCTION=NOT_IMPLEMENTED / RM2-08=PARTIAL`，不能 DONE。

## 4. supervisor cron：保留但收窄职责

supervisor 只能：
```text
inspect runnable cards / detect stalled workers / report gate state
```
禁止：
```text
自动解除 needs_input / 自动派发 blocked placeholders / 自动修改依赖 / 自动裁决治理问题
```
Dispatcher 派卡门禁：
```text
status == ready AND task_spec_frozen == true AND dependencies == done AND gate_authorized == true
```
blocked P2 卡保持 needs_input 直到详细卡写完。

## 5. 全量闭环（RM2-FINAL）定义 = 四层

第一层 三域治理闭环：OTA/DK/V2X 各自 Operation N → Authorization → Execute → Evidence → Merkle → QBFT → Settlement → Transition → State N+1 → Operation N+1 reads N+1（三条全 PASS）。

第二层 Gateway-v2 集成：Gateway-v2 → AegisTrust → TypedAuthorization → execution → evidence → settlement → feedback（真实生产接口，禁 internal test orchestrator）。

第三层 Offline DK：online issue → disconnect cloud → C++ Gateway local verification → offline use → replay rejection → budget exhaustion → reconnect → dual receipt reconciliation → Evidence → Settlement。

第四层 控制与治理冲突（接回 KERI/Checkpoint）：
```text
KERI VALID + Governance REVOKED → DENY
Governance ACTIVE + KERI FORKED → FREEZE
Checkpoint DISPUTED → FREEZE
Recovered + finalized new checkpoint → re-evaluate
```

## 6. RM2-09 V2X 范围锁定

做：PseudonymAllocation / AllocationEpoch / counter range / quota / expiry / revocation /
pseudonym→vehicle protected mapping / TrustEpoch linkage / Settlement feedback。
保留 LEGACY_PROFILE（sender_id == vehicle_id）兼容；新 RM2 profile 默认 pseudonym。
不做：PC5 PHY / MAC / 5G modem / 无线信道仿真。

## 7. RM2-10 默认传播矩阵锁定

```text
Gateway Control Fork → OTA new permit/grant FREEZE / DK new lease FREEZE / V2X new allocation FREEZE
DK Device Compromise → DK affected / unrelated OTA+V2X unaffected
V2X malicious behavior → V2X Trust affected / Supplier OTA unaffected / unrelated DK owner unaffected
```
Propagation Engine 只能生成 TransitionRequirement，不能直接 UPDATE 权威状态。

## 8. RM2-11 范围锁定

必做：projection-worker production deployment / Governance read model / /api/v2/control/* / governance/* /
authorizations/* / operations/* / AuditBundle query / Entity Panorama。
Entity Panorama 一个页面，展示 Control/Checkpoint/Identity/Binding/Eligibility/Capability/Trust/Risk +
Latest Authorization/Execution/Evidence/Anchor/Settlement/Transition + CURRENT/PROJECTED/FINALIZED/DISPUTED/
BLOCKED/PENDING。不做大量 CRUD 页面。

## 9. RM2-FINAL 安全测试 = 所有 CURRENT 能力全测（按实现能力生成攻击矩阵）

至少：KERI fork / old key after rotation / stale key-sequence / checkpoint mismatch / checkpoint dispute /
binding clone / eligibility revoked / capability stale epoch / capability suspended / high trust cannot override /
high contextual risk / JWT forgery / nonce replay / high-S / operation replay / OTA stale permit / accept-time revoke /
first-step revoke / wrong ECU target / DK lease replay / slot replay / counter rollback / double consume /
offline expiry / device clone / dual-receipt mismatch / V2X pseudonym expiry / allocation replay / counter rollback /
quota exhaustion / malicious legitimate sender / wrong chain / wrong genesis / wrong runtime hash / wrong Merkle root /
failed receipt / duplicate settlement / duplicate transition / worker crash after commit / Redis redelivery /
concurrent epoch transition。未实现的 TARGET 不伪造 PASS。

## 10. 最终报告双轨制（+ 研究主张）

```text
CUSTOMER DELIVERY ACCEPTANCE = ACCEPTED / REJECTED / BLOCKED
AEGISTRUST DESIGN CONFORMANCE = PASS / PARTIAL / FAIL / BLOCKED
RESEARCH CLAIM SUPPORT = SUPPORTED / PARTIALLY_SUPPORTED / UNSUPPORTED
最终签字: WOULD YOU SIGN TODAY? YES / NO / BLOCKED
```

## 执行

- 下一步只解锁 **RM2-08A**；RM2-09/10/11/FINAL 继续 blocked
- RM2-08 完整通过后再开 RM2-09
- RM2-INT-GWV2 在 RM2-11 之后、RM2-FINAL 之前

— 甲方技术负责人（用户）拍板 | Hermes Agent 记录 | 2026-08-10
