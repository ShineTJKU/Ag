# RM2-INT-GWV2 A+ DECISION：Layer 2 责任边界修正 + GWV2-GATE-EXEC

> 状态: **RATIFIED** | 2026-08-11 | 决策者: 甲方技术负责人（用户）| 记录: Hermes Agent team-lead
> 关联: RM2_P2_SEQUENCING_FULL_CLOSURE（§2）、RM2_P2_SCOPE_DECISIONS、RM2-INT-GWV2 卡
> 性质: 修正 Layer 2 责任边界；明确 Gateway-v2 线完成定义；FINAL NOT READY 语义

## 1. 核心边界（权威锁死）

```text
Gateway-v2 = vehicle-side execution / integration plane
AegisTrust  = authorization / governance / evidence / settlement / feedback authority
```

**Gateway-v2 不应该自己实现 Settlement / Transition**。正确 Layer 2：

```text
AegisTrust → TypedAuthorization / Permit
        ↓
Gateway-v2 → verify permit → execute vehicle-side action → produce execution result / evidence
        ↓
AegisTrust → ingest evidence → Merkle → QBFT → Settlement → Transition → next authorization
```

**Gateway-v2 停在 execution + execution evidence/result；AegisTrust 从 evidence ingestion 重新开始。**

## 2. 缺口责任重分类

| 当前发现 | 真正责任 |
|---|---|
| permit verify | Gateway-v2 ✅ |
| journal RECEIVED | Gateway-v2 ✅ |
| OTA/DK/V2X execution engine 无 production caller | **Gateway-v2 缺口** |
| execution result / evidence 回传无 production caller | **Gateway-v2 缺口** |
| Settlement 无 gateway-v2 caller | **不是 Gateway-v2 缺陷** |
| Transition 无 gateway-v2 caller | **不是 Gateway-v2 缺陷** |

## 3. RM2 不越界

保持 `RM2-INT-GWV2 STATUS = BLOCKED_BY_GATEWAY_V2_PRODUCTION_EXECUTION`
（不是 BLOCKED_BY_GATEWAY_V2_SETTLEMENT）。

RM2 侧禁止新增：gateway-v2 OTA/DK/V2X engine；禁止把 TASK-013..022 代码混进 RM2 commit history。

## 4. Gateway-v2 线需补（4 项）

1. RECEIVED → AUTHORIZED/ACCEPTED → EXECUTING → EXECUTED 生产状态机
2. 三域生产 executor wiring（OTAExecutionAdapter / DigitalKeyExecutionAdapter / V2XExecutionAdapter；
   无硬件可用 SimulatedVehicleExecutionProvider，但必须生产 host 调用非 test-only）
3. GatewayExecutionResult 标准 envelope（operation_id 必须原样贯穿，不允许重生成）
4. AegisTrust evidence/result ingress（POST /execution-result 或正式消息入口）

## 5. GWV2-GATE-EXEC（Gateway-v2 线明确 Gate）

必须证明：AegisTrust permit → 8081 real production ingress → permit verify → journal ACCEPTED →
real production executor caller → EXECUTED/FAILED → GatewayExecutionResult → real callback/message to AegisTrust。
三域 case：OTA/DK/V2X 各 PASS。模拟执行必须 `EXECUTION_PROVIDER=SIMULATED` 进 Evidence，不得写 REAL ECU。

## 6. RM2-INT-GWV2 验收条件（Gate 完成后）

```text
Operation A → AegisTrust AuthorizeTyped → Permit → Gateway-v2:8081 → production permit verify
→ production execution → GatewayExecutionResult → AegisTrust Evidence → Merkle → real QBFT
→ Settlement → Transition → Operation B → AegisTrust reads new authority state → DENY/RESTRICTED/changed
```

## 7. RM2-FINAL 语义

- **不能**选 C 后当正常结束：Layer 2 BLOCKED ⇒ `RM2-FINAL = NOT READY`（不签 ACCEPTED）
- **可以**继续准备其余验收材料：Layer 1 三域 / Layer 3 Offline DK / Layer 4 KERI-Checkpoint conflict /
  fresh clone / security matrix / projection-UI
- 等两线在 RM2-INT-GWV2 汇合后 FINAL 才正式 PASS

## 8. 依赖图（两线并行）

```text
RM2 line:  08→09→10→11 DONE → FINAL prep
Gateway-v2 line: TASK-013..022 → GWV2-GATE-EXEC → RM2-INT-GWV2
汇合: RM2-11 + RM2-08/09/10 + GWV2-GATE-EXEC + RM2-INT-GWV2 → RM2-FINAL
```

## 9. worker 报告正式裁决

```text
RM2-INT-GWV2 = BLOCKED
BLOCKER = GATEWAY_V2_PRODUCTION_EXECUTION_AND_RESULT_RETURN_NOT_WIRED
NOT A BLOCKER = GATEWAY_V2_LOCAL_SETTLEMENT_OR_TRANSITION
OBSERVED: permit verification production-wired; journal RECEIVED production-wired;
          domain executor production callers absent; execution-result/evidence return caller absent
REQUIRED EXTERNAL DEPENDENCY: GWV2-GATE-EXEC PASS
```

Gateway-v2 线 DO：permit → executor → result → evidence return。
Gateway-v2 线 DO NOT：duplicate AegisTrust Settlement / TransitionCoordinator / Capability/Eligibility/Trust authority。

— 甲方技术负责人（用户）拍板 | Hermes Agent 记录 | 2026-08-11
