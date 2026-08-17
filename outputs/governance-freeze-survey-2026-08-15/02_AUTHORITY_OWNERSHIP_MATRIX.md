# 02 — AUTHORITY OWNERSHIP MATRIX（权威所有权矩阵）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

证据来源：DIRECT（主 Agent 核验）/ ARCHIVED-20260815（HEAD 5e55621f 时点，行号冻结前须重核）/ UNKNOWN。

## 关键事实矩阵

| FACT | AUTHORITATIVE SOURCE | MAY WRITE | MAY DERIVE | MAY DISPLAY | MUST NOT INFER | FAIL-CLOSED BEHAVIOR | EVIDENCE |
|---|---|---|---|---|---|---|---|
| KEL valid | KERI workline（KEL/KERI 上游） | 仅 KERI | 后端可投影 | console 可展示（标注来源） | 后端禁止本地推导有效/无效 | 上游不可达 → 输出 UNKNOWN/UNAVAILABLE，不得降级为 VERIFIED | DIRECT：CR-009 §1.2；ARCHIVED：verifier live + relay fail-closed PASS |
| Besu finalized | Besu 链（finalized 区块） | 仅链 | 后端可读 | 可展示 | 禁止用 tx_hash 或 receipt 0x1 冒充 finality | 无合约代码/无 finality 证据 → 禁止 ANCHORED | ARCHIVED EV-01：无 code-existence guard；EV-02：零地址 |
| Effective Authority | KERI 上游（EffectiveAuthority） | 仅上游 | 控制面投影 | console | 禁止本地合成 | 上游未就绪 → UNKNOWN/BLOCKED_BY_EXTERNAL | DIRECT：CR-009 §1.2；ARCHIVED VEH-F10 误标风险 |
| Vehicle registered | 注册流程（当前无 BINDING 协议；CR-013 拟 T4） | 注册 handler | 派生展示 | fleet/console | 禁止把 REGISTERED 说成 BOUND 或 ACTIVE | 无协议 → 现状为 CONFLICTING（强制 ACTIVE） | ARCHIVED VEH-F02 |
| Gateway bound | 绑定流程（T4 拟分离） | 绑定 handler | 派生展示 | console | 禁止把 BOUND 与 REGISTERED/ACTIVE 混义 | PENDING_RECEIPT/CHAIN_UNAVAILABLE 不得显示为已绑定 | ARCHIVED VEH-F03 |
| Capability valid | KERI 上游（CapabilityEpoch） | 仅上游 | 后端消费 | — | 禁止本地推导 | 上游未就绪 → UNKNOWN | DIRECT：CR-009 §1.2 |
| Evidence created | evidence_integrity_contract（CR-011 拟 T2 单写口） | 当前三写者（冲突）；拟单写口 | 读取派生 | 审计/console | 禁止把 created 当 batched/anchored | 写失败不得静默吞掉 | ARCHIVED EV-03；V2X-F07 |
| Evidence anchored | evidence_integrity_contract（CR-010 拟 T1） | anchor worker（当前无守卫） | 读取派生 | 审计 | 禁止把 receipt 0x1/block>0 当 ANCHORED（无合约代码） | 无合约代码 → 禁止 ANCHORED（fail-closed） | ARCHIVED EV-01/EV-02 |
| Settlement completed | settlement 协议（无 BINDING；WG-01 未部署） | settlement worker（不存在） | 禁止 | 禁止 | 禁止把非结算状态显示为 SETTLED | worker 缺失 → 终态不可达（诚实 fail-closed，但能力 inert） | ARCHIVED WG-01 |
| OTA running | OTA 协议（CR-014 拟 T5 单状态机） | 双状态机（冲突） | 派生展示 | console | 禁止把 STARTED/RUNNING 混义 | 双词汇冲突 → 403/不可授权 | ARCHIVED OTA-F04 |
| DK authorized | DK 授权（无协议） | ops 服务 | gateway profile 派生 | 网关展示 | 禁止把 chain_confirmed 硬编码 true | 无链上证据 → 不得声明 chain-verified | ARCHIVED DK-F2 |
| V2X trusted | V2X 信任（无协议） | v2x-worker | 声誉派生 | console | 禁止把模拟位置/空哈希当真 | 位置 SIMULATED → 不得声明真实性 | ARCHIVED WG-04/V2X-F06 |
| Chain connected | 链连通（T1/T3 拟定义） | Besu RPC 探测 | 派生展示 | ops | 禁止硬编码 true | 探测失败 → 必须 false/UNKNOWN | ARCHIVED EV-04 evidence_extra.go:63 |
| Runtime healthy | 运行时健康（无协议） | 各进程自检 | 派生展示 | ops | 禁止自检硬编码 PASS | 自检必须真实反映进程状态 | ARCHIVED VEH-F11 runtime.go:397-411 |

## 必须识别的语义区分（≠）

| 区分 | 现状（是否被强制执行） | 证据 |
|---|---|---|
| Vehicle REGISTERED ≠ Gateway BOUND ≠ Effective Authority ACTIVE | 未强制：绑定非 ACTIVE 时车辆仍被置 ACTIVE | ARCHIVED VEH-F02/VEH-F03 |
| Evidence CREATED ≠ BATCHED ≠ ANCHORED ≠ SETTLED | 未强制：receipt 0x1+block>0 即提升 ANCHORED；settlement 缺失 | ARCHIVED EV-01/WG-01 |
| KERI_VALID ≠ business authorization | 未强制：无授权层证据（DK-F5）；合成控制行可被标 AUTHORITATIVE | ARCHIVED DK-F5/VEH-F10 |
| tx_hash ≠ ANCHORED | 未强制：零地址 tx 也被视为锚定成功 | ARCHIVED EV-02 |
| HTTP 200 ≠ APPLIED | 未强制：多处 200 但副作用未发生（DK-F8 无 RowsAffected；V2X-F01 MARK_RISK；OTA-F02 匿名成功） | ARCHIVED DK-F8/V2X-F01/OTA-F02 |

## COUNT SUMMARY

```text
FACT_COUNT = 14
FACT_WITH_UNIQUE_AUTHORITY = 3（KEL valid、Besu finalized、Capability valid — 均为上游）
FACT_WITHOUT_AUTHORITY = 8（Vehicle/Gateway/OTA/DK/V2X/Runtime/Chain/Settlement）
DISTINCTION_ENFORCED_COUNT = 0
DISTINCTION_VIOLATED_COUNT = 5
UNKNOWN_COUNT = 0
```
