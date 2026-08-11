# RM2-INT-GWV2 DECISION：测试密钥 + KERI seeding（CUTOVER 前置）

> 状态: **RATIFIED** | 2026-08-11 | 决策者: 甲方技术负责人（用户）| 记录: Hermes Agent team-lead
> 关联: RM2_INT_GWV2_APLUS_BOUNDARY.md、RM2-INT-GWV2 卡

## 决策

**DECISION = A（APPROVED）**：授权在**测试环境**生成一次性测试密钥/权威种子，用于三域 live compose CUTOVER：

```text
1. KERI ACTIVE state seeding（测试环境，test-only）
2. cloud OTA_PERMIT_SIGNER private key（测试环境，test-only）
```

## 约束（诚实标注，禁止混淆）

```text
EXECUTION_PROVIDER = SIMULATED（证据里显式标注，不得写 REAL ECU）
KEYS = TEST-ONLY（测试环境一次性生成；禁止用于生产）
SEEDED KERI STATE = TEST-ONLY（测试环境权威状态；生产需真实 KERI 流程）
```

不得把 TEST-ONLY 密钥/种子标记为生产级。证据必须包含 key provenance（测试环境生成时间、
用途、TEST-ONLY 标注）。

## 继续范围（WP2）

```text
(a) wire 8081 operations handler → execution.Run + cloud POST /execution-result evidence ingress
(b) 三域 live compose CUTOVER（用 TEST-ONLY KERI ACTIVE + OTA_PERMIT_SIGNER key）
→ Gateway-v2 → TypedAuthorization → execution → evidence → settlement → transition → subsequent op
```

## 不越界（A+ 边界保持）

- Settlement / Transition 仍由 AegisTrust 独占（Gateway-v2 不复制）
- 8081 接线属 Gateway-v2 线职责，但本卡授权 worker 完成测试环境接线（非生产密钥）

— 甲方技术负责人（用户）拍板 | Hermes Agent 记录 | 2026-08-11
