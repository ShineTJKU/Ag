# AegisDrive × OVB 可信车辆安全闭环演示平台设计书

> 状态：DRAFT v2（重写稿）
> 日期：2026-08-15（v2 重写）
> 用途：比赛演示 / 论文支撑 / 评审答辩的共同基线；同时作为 Gateway 增强的落地设计依据。
> 关联权威文档：`docs/architecture/aegistrust_gateway_v2_design.md`（CR-004）、
> `docs/keri-besu/01_AEGISDRIVE_KERI_BESU_ARCHITECTURE.md` §21-22（授权双状态门）、
> `docs/governance/change-requests/CR-008-aegisdrive-keri-besu-dual-finality.md`（KB-06 双状态门目标）、
> `docs/governance/decisions/ADR-012-keri-besu-dual-finality-control-plane.md`（PROPOSED）、
> `docs/audit/GATEWAY-V2-AUDIT-20260810.md`（既有审计结论）。

---

## 1. 项目目标

本阶段的目标不是重新开发一套车辆安全系统，而是在现有 **Aegis Drive（云端）+ Gateway V2（车辆侧执行核心）+ OVB（车辆运行环境/ECU 仿真）** 的基础上，把已经接近闭环的能力真正"串起来、跑起来、展示出来"，并补充**目前缺失的链上治理状态消费**，形成完整可信闭环。

最终向评委证明的核心命题不是：

> "我们也能做 OTA、V2X、数字钥匙和证书认证。"

而是：

> **传统系统通常解决"这个主体是谁"，Aegis Drive 进一步解决"这个主体在当前时刻、当前治理状态、当前车辆状态下，是否仍然有资格执行这项操作"。**

因此系统的执行链从传统的：

```text
认证成功 → 执行业务
```

升级为：

```text
身份连续性验证 → 治理状态验证 → 运行时策略判断 → Gateway 执行 → OVB 车辆反馈
→ 事件审计/证据留痕 → 信任状态更新 → 影响下一次决策
```

这就是整个演示最重要的"可信闭环"。

---

## 2. 整体系统架构

```text
                    ┌──────────────────────────┐
                    │       Aegis Drive        │
                    │                          │
                    │ KERI 身份/密钥治理       │
                    │ Besu 治理状态            │
                    │ Trust / Reputation       │
                    │ OTA / V2X / Key Control  │
                    │ 审计 / 证据 / 链上记录   │
                    └────────────┬─────────────┘
                                 │
                           MQTT / API
                                 │
                                 ▼
             ┌──────────────────────────────────┐
             │     Trusted Vehicle Gateway      │
             │       可信车辆安全网关            │
             │                                  │
             │  ① 请求接收                     │
             │  ② KERI 轻量验证                 │
             │  ③ 链上治理状态验证              │
             │  ④ Gateway / Vehicle Binding    │
             │  ⑤ Trust / Reputation 检查      │
             │  ⑥ Policy Decision              │
             │  ⑦ Allow / Deny                 │
             └──────────────┬───────────────────┘
                            │
                            ▼
                    ┌──────────────┐
                    │     OVB      │
                    │ Vehicle/ECU  │
                    │ HSM          │
                    │ Runtime      │
                    └──────┬───────┘
                           │
                     执行结果/证据
                           │
                           ▼
                    Aegis Drive
```

**设计原则：不要重新做一套车端。**

OVB 原有的车辆、ECU、HSM、运行环境继续使用。本阶段只做两件事：

1. 把现有 Gateway V2（`apps/aegistrust-gateway-go`）增强为 **Trusted Vehicle Gateway / 可信车辆安全网关**——补齐链上治理状态验证与 Trust/Policy 适配层；
2. 增加一个**可视化控制与观测界面**，把 Gateway 内部的验证过程实时展示出来。

关键定性：演示平台不是"假的中间人脚本"，而是 Gateway 的可视化界面。真正执行安全决策的是 Trusted Vehicle Gateway。

---

## 3. Gateway 的定位

固定数据流：

```text
Aegis Drive
     ↓
MQTT / API
     ↓
Trusted Vehicle Gateway   ← 决策执行点
     ↓
OVB
     ↓
ECU / Vehicle Runtime
```

- Gateway V2 是**车辆侧安全执行核心**（AegisTrust Gateway，CR-004 交付），不是第二个 Cloud Authority。
- 云端的 AuthorizeTyped 签发短时 AuthorityPermit；Gateway 验证 Permit 签名与绑定字段，并通过本地 Gate（KERI 状态、链上治理状态、Binding、Trust、Policy）做最终 Allow/Deny。
- 证据由 Gateway 本地先落盘（evidence hash chain）→ Outbox 上传云 → 真实 anchor/settlement/transition。

---

## 4. KERI 在车端做多少：轻量消费端，不是完整实现

### 4.1 不做完整 KERI

云端（keri-verifier-go）已经承担完整的 KERI 身份与密钥治理：KEL 存储、事件验证、rotation、recovery、fork、witness receipt 等。车端不需要复制完整基础设施（KEL 全量同步、Event Log、Witness、Resolver、状态机……），工作量与比赛收益不成比例。

### 4.2 Lightweight KERI Verifier（Gateway 内嵌消费端）

Trusted Vehicle Gateway 内嵌 **Lightweight KERI Verifier**，只回答一个问题：

> "当前这个控制请求对应的 KERI 主体，在当前可信状态下是否有效？"

它消费云端 keri-verifier 的权威状态（`GET /v1/aids/{aid}/state`，KEL 唯一权威），在本地完成：

```text
Controller AID / DID
Current Key State（status / sequence）
State Digest（event_digest）
Signature（envelope + permit）
Timestamp（freshness）
Capability / Operation（绑定字段）
```

Gateway 最终产生：

```text
KERI VERIFY

Identity       PASS
Key State      PASS
Signature      PASS
Freshness      PASS

Result         TRUSTED
```

或：

```text
Identity       PASS
Key State      FAIL

Reason:
STALE / REVOKED CONTROL STATE

Result:
DENY
```

> **实现约束（诚实原则）**：当前 Gateway V2 的 `HTTPControlState` 仅解析
> `status`/`seq` 字段，且与 keri-verifier 响应的 `sequence` 字段名不一致（见 §6 差距 G-2）。
> Lightweight KERI Verifier 必须修正该映射，并对 fork/rotation 语义做显式判断
> （设计验收场景：rotation 后旧 key DENY；fork 即使 Trust=100 也 FREEZE）。

---

## 5. KERI 与 Besu 的"双决策"模型

这是整个项目最值得重点讲的部分。**KERI 和 Besu 不是做同一件事情。**

| 层 | 回答的问题 | 权威 |
|----|-----------|------|
| KERI 身份连续性 | 你是谁？你当前的密钥控制权/控制状态是否仍然有效？ | KEL（keri-verifier） |
| 链上治理状态 | 即使你身份有效，你当前是否仍然被允许做这件事？ | Besu（链上治理状态，CR-008 KB-06 目标） |

一次控制请求的最终判定：

```text
Decision =
    KERI Identity State
    AND Governance State（链上）
    AND Vehicle Binding
    AND Runtime Policy
    AND Trust State
```

即：

> **Identity Valid ≠ Operation Authorized**

这与 `docs/keri-besu/01_..._ARCHITECTURE.md` §21-22 的「授权双状态门」一致：

```text
ALLOW iff
  localKeri.valid == true
  AND localKeri.fork == false
  AND localKeri.eventSaidRef == chainHead.eventSaidRef
  AND localKeri.sequence == chainHead.sequence
  AND chainHead.status == ACTIVE
  AND capability.rootControlEpoch == chainHead.controlEpoch
  AND capability.notExpired
  AND binding.valid
  AND scope.matches
  AND context.policyPass
```

禁止未来继续 `SELECT control_states → ALLOW`（control_states 必须降级为带 provenance 的 derived cache）。

---

## 6. 当前代码事实 vs 目标（差距基线）

> 依据 2026-08-15 审计（GATEWAY-V2 授权门复核 + CR-008 KB-00 审计 + 治理矩阵），
> 以下差距是演示前必须关闭或诚实标注的。

| # | 目标（本设计） | 当前代码事实 | 差距 |
|---|----------------|--------------|------|
| G-1 | 授权门消费链上治理状态（chainHead.status / controlEpoch / SAID / sequence 比对） | Gateway V2 授权门仅消费 KERI verifier 单状态（`authority.go:159-165` → `GET /v1/aids/{aid}/state`）；云端 AuthorizeTyped 控制门读 `gateway_identities.key_status`（`control_adapter.go:28-42`）；全仓无 `KeriControlRegistry`/双状态解析实现 | **缺失**（KB-06 目标，ADR-012 PROPOSED） |
| G-2 | KERI 状态字段正确映射 | `HTTPControlState` 用 `json:"seq"` 解析，keri-verifier 返回 `"sequence"` → 生产正路径 seq 恒为 0，与 permit.KeyStateSequence 恒不匹配（测试 mock 掩盖） | **接线缺陷，必修** |
| G-3 | KERI fork → FREEZE；rotation 旧 key → DENY | Gateway 侧无 fork/rotation 语义判断；verifier `/state` 恒返回 `"status":"ACTIVE"` | **缺失，必修** |
| G-4 | Trust/Reputation 参与决策并随事件更新 | Trust 数据在云端存在；Gateway 决策链尚未接 Trust 阈值检查 | **部分**（V2X 域有 settlement 反馈，OTA/DK 未接） |
| G-5 | Policy Engine 可配置 | Gateway 有固定 hard-gate 顺序（CONTROL→IDENTITY→BINDING→ELIGIBILITY→CAPABILITY）；可配置策略面不足 | **部分** |
| G-6 | 证据 → 信任更新 → 下一次决策（闭环） | Evidence 链 + Outbox 已实现；Settlement/Transition 反馈在云端；Gateway 侧"下一次决策读取新信任 epoch"部分实现（V2X） | **部分** |
| G-7 | OVB 执行真值（非 SIMULATED） | Gateway 生产 executor 为 SIMULATED providers（`internal/execution/executors.go`）；OVB 集成存在 P0 差距（Runtime API 无远程传输、无 V2X 数据面、无故障注入/网络损伤、确定性 tick 无墙钟语义） | **演示保真度风险**（见 §12） |

---

## 7. 分阶段实现路径

> 顺序原则：先修接线缺陷（G-2/G-3）→ 再补链上治理状态（G-1）→ 再接 Trust/Policy（G-4/G-5）→
> 最后做可视化与 E2E 演示（G-6/G-7）。每阶段独立验收并留证据。

### 阶段 A：Gateway 授权门修正（前置，必做）
- 修复 `HTTPControlState` 与 keri-verifier `/state` 的字段映射（`sequence` → KeyStateSeq，补 `event_digest`/`current_key_digest`）。
- 在 Gateway 侧增加 fork/rotation 判断：verifier 状态非 ACTIVE、或 sequence 与 permit 不一致 → DENY。
- 用真实 keri-verifier 响应做 contract 测试（Golden 响应向量），补 TASK-022 缺口。
- **验收**：`go test ./internal/authority/...` 全绿 + 真实响应 contract 测试 PASS + 证据归档。

### 阶段 B：链上治理状态消费（对齐 CR-008 KB-06 方向）
- 定义 Gateway 侧的 Governance Verifier：读取链上治理状态（KeriControlRegistry 或过渡期 KeyStateCheckpointRegistry 的 chainHead：status / controlEpoch / eventSaidRef / sequence）。
- Gateway 授权链插入 Governance 门：`localKeri.sequence == chainHead.sequence && chainHead.status == ACTIVE && capability.rootControlEpoch == chainHead.controlEpoch`。
- 链不可达 → BLOCKED / PENDING_GOVERNANCE，禁止 optimistic ALLOW。
- **验收**：V-AUTH-02（KERI valid 但无链 finality → 不 ACTIVE）等 VVP 用例落地。

### 阶段 C：Trust / Policy 适配层
- Gateway 决策链接入 Trust 阈值（云端 Trust/Reputation 查询或缓存），加入 Policy Engine 可配置规则。
- 安全事件 → Evidence → Settlement → 信任更新 → 下一次决策读取新 epoch（对齐 §10 动态信誉实验）。
- **验收**：动态信誉实验（90→60 → 二次请求 DENY）可重放。

### 阶段 D：可视化 + OVB 执行真值
- Vehicle Security Console（界面 A）实时展示 Gateway 决策链（§8）。
- Aegis Drive 后台展示证据/链上记录（界面 B）。
- OVB 侧按 §12 边界接入，尽量以真实执行结果回填证据。
- **验收**：三幕演示流程（§11）全部走通，证据完整归档。

---

## 8. 演示平台职责与界面

演示平台**不承担**区块链浏览器、KERI 管理后台、车辆管理后台等所有功能，明确分为两个界面。

### 界面 A：Vehicle Security Console（现场主界面）

只负责展示 Gateway 决策链：

```text
REQUEST → IDENTITY → GOVERNANCE → BINDING → TRUST → POLICY → DECISION → VEHICLE
```

正常场景：

```text
OTA_UPDATE_REQUEST

Controller    ✓ Identity Valid
KERI          ✓ Key State Valid
Governance    ✓ OTA Capability Active
Gateway       ✓ Vehicle Binding Valid
Trust         ✓ Score 92
Policy        ✓ Policy Satisfied

FINAL DECISION   ALLOW

Vehicle: OTA INSTALLING...
```

攻击场景：

```text
V2X_CONTROL_REQUEST

Identity    ✓ VALID
KERI        ✓ VALID
Governance  ✕

Reason:
CAPABILITY REVOKED

FINAL DECISION   DENY
```

### 界面 B：Aegis Drive 云端后台（链上与证据）

```text
Security Event #1028

Vehicle:     OVB-VEHICLE-01
Controller:  AID: xxxx
Operation:   V2X_CONTROL
KERI:        VALID
Governance:  DENIED
Reason:      TRUST_THRESHOLD_VIOLATION
Evidence:    RECORDED
Besu:        CONFIRMED
Trust Score: 82 → 61
```

评委看到三层：① 车辆为什么拒绝；② 云端为什么认为应该拒绝；③ 有没有不可抵赖的审计证据。

---

## 9. 四个核心实验场景

### 场景 1：正常 OTA —— 全部通过
`KERI PASS + Governance PASS + Binding PASS + Trust PASS + Policy PASS → ALLOW`
证明系统是真的跑通，不是只有攻击脚本。

### 场景 2：身份有效，但治理权限已撤销（最重要）
身份有效、签名正确，但管理员已撤销高危操作能力。

```text
传统模型:  Certificate Valid + Signature Valid → ACCEPT
AegisDrive: KERI Identity PASS | Governance FAIL（Capability: OTA_ADMIN, Status: REVOKED）→ DENY
```

证明：**身份可信 ≠ 行为被授权。**

### 场景 3：治理权限存在，但 KERI 控制状态异常
```text
Governance PASS | KERI FAIL（CONTROL STATE INVALID / STALE）→ DENY
```
证明：**有权限也不代表当前这个密钥控制者仍然能够代表该身份执行操作。**
场景 2 + 3 合在一起，双决策模型讲清楚。

### 场景 4：非法 Gateway / Vehicle Binding（适合 OVB）
合法请求 + 看似合法身份，但 `GW-02 → VEHICLE-01` 试图替代 `GW-01 → VEHICLE-01`：

```text
Identity PASS | Governance PASS | Gateway Binding FAIL
Expected: GW-01 → VEHICLE-01  |  Received: GW-02 → VEHICLE-01  →  DENY
```

把 Aegis Drive 的身份治理与 OVB 的真实车辆运行环境真正连接起来。

---

## 10. 动态信誉闭环实验（时间允许则加）

第一次：`Trust = 90`，主体执行高风险/异常操作 → Security Event → Evidence → Governance → **Trust 90 → 60**。
第二次请求高风险操作：

```text
Identity PASS | Governance PASS | Binding PASS | Trust 60（Required ≥ 80）| Policy FAIL → DENY
```

价值：证明**安全事件不是写完日志就结束**，而是
`事件 → 证据 → 治理 → 信任状态改变 → 下一次访问决策改变`。

---

## 11. 演示流程（三幕）

### 第一幕：正常世界
Aegis Drive 点击 **Publish OTA** →
`Cloud Request → KERI ✓ → Governance ✓ → Binding ✓ → Trust ✓ → Policy ✓ → ALLOW → OVB ECU UPDATE → SUCCESS`。

### 第二幕：身份合法 ≠ 操作合法
点击 **Scenario: Revoked Governance** →
`KERI ✓ → Governance ✕ → DENY`，进入 Aegis Drive 看 Security Event / Governance Decision / Evidence / Besu Record。

### 第三幕：动态信任闭环
点击 **Scenario: Compromised / High-Risk Subject**：
第一次异常 `Trust 92 → 58`；第二次控制 `KERI ✓ → Governance ✓ → Trust ✕ → DENY`。

收尾台词：

> "这个主体的身份并没有消失，它依然是那个合法主体。但由于之前发生的安全事件，它当前已经不再满足执行高风险操作所需要的信任条件。"

---

## 12. OVB 集成边界

原则：**尽量不改 OVB 核心。**

- OVB 继续负责：Vehicle Runtime、ECU、HSM、OTA 执行、V2X、车辆状态、Gateway 接入。
- 新增工作集中在 Gateway：Lightweight KERI Verifier + Governance Adapter + Trust/Policy Adapter + Visualization API。

已知 OVB 集成风险（2026-08-14 缺陷审计，`outputs/OVB缺陷审计清单_*.md`）：

| 风险 | 影响 | 对策 |
|------|------|------|
| Runtime API 无远程传输（仅进程内 C ABI） | Gateway 无法直接成为 OVB 受管 Provider | 经 vehicle-simulator HTTP 桥接；执行链标注"桥接执行" |
| 无 V2X/无线/GNSS 数据面 | V2X 无法获得执行真值 | V2X 保持在 AegisDrive 侧受控合成，标注 SIMULATED |
| 无故障注入/攻击编排钩子 | 攻击场景需外部注入 | 在 Gateway 侧构造合法签名请求，走真实决策链（不伪造决策结果） |
| OTA 无 A/B 槽位（单软件态原子提交） | 与 Gateway A/B 槽位 API 语义不匹配 | 适配层：当前态→编程→提交→读回 |
| QEMU guest 无宿主网络出口 | 网关无法整体进 QEMU guest | Gateway 独立进程 + 桥接，形态如实标注 |
| 确定性 tick 无墙钟语义 | 时延数值只能在系统边界测量 | 时延数据标注测量边界，不作 AVB 内归因 |

**诚实原则**：演示中任何 SIMULATED/桥接环节必须在界面标注来源（source=gateway-v2 / vehicle-simulator），
禁止把模拟执行伪装成 OVB 真实执行。UI 只在有真实 receipt/block 时显示 FINALIZED。

---

## 13. HSM 可信根

已就绪的 ECU/HSM 模块作为演示中的"车端可信根"：

```text
Cloud Identity（KERI）
  ↓
Governance（Besu）
  ↓
Trusted Gateway
  ↓
Vehicle Binding
  ↓
ECU Identity
  ↓
HSM Key
```

体系从云端延伸到 ECU，显著提高架构完整度。

---

## 14. 创新点总结（论文/答辩口径）

### 创新一：从静态身份认证升级为动态可信状态
传统模型回答 "Who are you?"；Aegis Drive 回答 "Are you still trusted to do this, right now?"。
信任成为持续变化的运行时状态。

### 创新二：KERI 身份连续性与链上治理状态的双决策
不是 `Authentication → Execution`，而是
`Identity Continuity + Governance Authorization + Runtime Trust + Vehicle Binding → Execution`。
任何一个条件失败都可以阻止高风险车辆操作。

### 创新三：从"安全检测"变成"可信执行闭环"
```text
IDENTITY → GOVERNANCE → DECISION → GATEWAY → VEHICLE → EVIDENCE → TRUST UPDATE → NEXT DECISION
```
安全事件能够真正改变系统未来允许谁做什么，而不是"检测到攻击 → 写日志"。

---

## 15. 验收标准与证据要求

- 每个阶段按 `docs/governance/policies/acceptance-evidence.md` 归档证据：
  `evidence/current/<TASK-ID>/<时间戳>/`（命令原文、输出、退出码、环境、时间戳、manifest.sha256）。
- 结果六取值：PASS / FAIL / ERROR / BLOCKED / SKIPPED / DISABLED，禁止自由文本。
- 关键验收项（编号对齐 `docs/keri-besu/04_AEGISDRIVE_KERI_BESU_VVP.md` §15 V-AUTH 系列）：
  1. KERI valid + chain ACTIVE + 同 SAID/sequence/epoch + capability valid → ALLOW（V-AUTH-01）。
  2. KERI valid 但无链 finality → 新 authority NOT ACTIVE（V-AUTH-02）。
  3. chain 有状态、local KEL unknown → REJECT（V-AUTH-03）。
  4. SAID mismatch / sequence mismatch / epoch mismatch → REJECT（V-AUTH-04/05/06）。
  5. 治理状态 suspended → DENY（V-AUTH-07）；forked → DENY/FREEZE（V-AUTH-08）。
  6. 离线：过期 → DENY（V-AUTH-09）；finalized cache TTL 内且 KEL/epoch 匹配 → 按 policy ALLOW（V-AUTH-10）。
  7. 链不可达 → BLOCKED / PENDING_GOVERNANCE，无 optimistic ALLOW（CR-008 D-7；SEC §32）。
  8. KERI rotation 后旧 key DENY、新 key ALLOW（`aegistrust_gateway_v2_design.md` §12 场景 1；RTM GW-REQ-003）。
  9. 非法 Gateway Binding → DENY（设计书 §9 场景 4；RTM GW-REQ-005 绑定字段）。
  10. 动态信誉：事件后信任更新 → 二次高风险请求 DENY（设计书 §10）。
- 演示本身的验收：三幕流程全走通 + 界面标注来源诚实 + 证据可追溯到真实字段。

---

## 16. 一句话定义整个项目

> **我们把车辆安全从"身份认证"推进到了"持续可信决策"。一个主体即使身份合法，也不意味着它永远有权控制车辆。Aegis Drive 通过 KERI 身份连续性、链上治理状态、车辆绑定和运行时信任共同决定每一次高风险操作是否执行；而安全事件又会反过来改变后续信任状态，从而形成从身份、治理、执行、证据到再决策的完整可信闭环。**

这句话是整个演示、论文和答辩应该围绕的核心。
