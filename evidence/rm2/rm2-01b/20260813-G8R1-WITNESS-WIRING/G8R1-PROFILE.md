# RM2-01B G8-R1 — Witness Receipt HTTP Wiring Remediation

**日期**：2026-08-13
**BASE**：9e323e32（G8 audit）
**状态**：REMEDIATION（G8 GO_INTEGRATION_GAP = S18/S20）

## 背景

```text
G4 已实现 witness receipt/toad 核心语义（VerifyWitnessReceipt /
AddWitnessReceipt / WitnessThresholdSatisfied）
G7 HTTP handler 的 /verify 有 receipts 字段但未接线（占位忽略）

缺陷：Python 验证 receipts（invalid → REJECT），Go 忽略（可能 ACCEPT）
→ fail-open 差异，KERI 身份/控制权验证服务不能带此差异切 G9

分类修正：
  S13-S17 = LEGACY PYTHON DEFECT（保持）
  S18/S20 = GO_INTEGRATION_GAP（Go core 有能力，HTTP 层未接线）
```

## G8-R1 HTTP Witness Profile（frozen）

```text
receipts omitted:
    保持现有 API oracle 行为（Python _validate_receipts 无 receipts → 空 digest，不强制）

receipts supplied:
    必须全部验证
    invalid receipt 不得 silently ignore（fail-closed）

known accepted event:
    accumulate receipt state（AddWitnessReceipt）

unknown referenced event:
    reject（receipt 引用的 digest != 当前 event digest → WITNESS_RECEIPT_INVALID）

duplicate witness:
    idempotent / unique count（W4：AddWitnessReceipt 已处理）

toad:
    按 Python HTTP contract —— 本次请求不强制满足 toad
    （Python _validate_receipts 只验证提供的 receipts，不检查 toad 是否满足；
    witness threshold 由业务层/控制状态消费方决定）
```

**禁止实现**：

```go
for _, receipt := range receipts {
    _ = verify(receipt)
}
return success   // invalid receipt 被静默吞掉
```

## 实现路径（api.go verify）

```text
POST /v1/events/verify
    ↓
parse event + controller signatures
    ↓
G2 VerifyEvent
    ↓
G3/G5 state transition（ApplyInception/ApplyRotation/ApplyIxn）
    ↓
if receipts present:
    for each receipt:
        G4 AddWitnessReceipt（验证 witness membership +
        event digest binding + witness signature + unique index）
        fail-closed（任何 invalid → 400 WITNESS_RECEIPT_INVALID）
```

## 错误映射（H6 扩展）

```text
internal                          → API reason             → status
ErrWitnessReceipt（任何 reason）   → "WITNESS_RECEIPT_INVALID" → 400
```

## 验收

```text
S18 valid witness receipt    → PARITY（Python 200 / Go 200）
S19 insufficient witness     → PARITY（Python 200 / Go 200，无 toad 强制）
S20 duplicate witness        → PARITY（Python / Go 行为一致）
S21 non-witness receipt      → PARITY（Python 400 / Go 400）
S22 wrong-event receipt      → PARITY（Python 400 / Go 400）
W-NEG tampered witness sig   → PARITY（Python REJECT / Go REJECT）

G4 regression（witness_test）+ G7 regression（http_integration）全绿
```

## 最终 G8 统计目标

```text
TOTAL = 21
PARITY = 14 + witness 修复后相关
EXPECTED_DIVERGENCE = 仅 legacy Python defects（S13-S17）
PYTHON_DEFECT = 5
GO_DEFECT = 0
ORACLE_AMBIGUITY = 0
```
