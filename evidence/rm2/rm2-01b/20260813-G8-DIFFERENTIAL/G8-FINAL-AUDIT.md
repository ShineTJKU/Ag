# RM2-01B G8 — Python ↔ Go System Differential 最终审计（G8-R1 修正版）

**日期**：2026-08-13
**BASE**：2076af83
**BRANCH**：feature/rm2-01b-keri-go
**状态**：G8 COMPLETE（GO_DEFECT=0，ORACLE_AMBIGUITY=0，Hard Gates PASS，G8-R1 完成）

## 1. 最终统计（G8-R1 修正后）

```text
TOTAL SCENARIOS = 21
PARITY = 16（含 S18/S20 witness 修复后）
EXPECTED DIVERGENCE = 5（仅 legacy Python multi-key defects）
PYTHON DEFECT = 5
GO DEFECT = 0
ORACLE AMBIGUITY = 0
HARNESS_ISSUE = 0

HTTP CONTRACT PARITY = ✓
PROTOCOL PARITY = ✓
RECOVERY PARITY = ✓
WITNESS PARITY = ✓（S18/S20 修复后）
PERSISTENCE/RESTART PARITY = ✓
UNRESOLVED GO DEFECTS = 0
```

## 2. EXPECTED_DIVERGENCE（仅 legacy Python defect，S13-S17）

```text
S13 2-key icp        LEGACY_PYTHON_KEY_DIGEST_CONCAT
S14 2-key rot kt=2   LEGACY_PYTHON_MULTIKEY_NEXT_COMMITMENT_BUG
S15 only 1-of-2 sigs LEGACY_PYTHON_MULTIKEY_NEXT_COMMITMENT_BUG
S16 duplicate signer LEGACY_PYTHON_KEY_DIGEST_CONCAT
S17 uncommitted key  LEGACY_PYTHON_MULTIKEY_NEXT_COMMITMENT_BUG
```

## 3. G8-R1 修正（Witness Receipt HTTP Wiring）

```text
原分类错误：S18/S20 曾标 PYTHON_DEFECT（实际为 GO_INTEGRATION_GAP：
Go core 已有 G4 witness verifier，G7 HTTP 层未接线 → fail-open 差异）

G8-R1 修复：
  durable.go AddWitnessReceipt / WitnessThresholdSatisfied 代理
  api.go /verify receipts → G4 AddWitnessReceipt（全量验证，fail-closed）
  apiReasonOf + ErrWitnessReceipt → WITNESS_RECEIPT_INVALID（Python 兼容）
  HTTP Witness Profile 冻结（G8R1-PROFILE.md）

修复后：
  S18/S20 → PARITY
  5 项 witness HTTP 测试（valid accept + tampered/wrong-event/non-witness
  reject + duplicate idempotent）全 PASS
```

## 4. Hard Gates

```text
HG-1 单 key API parity（ICP→ROT）：PARITY ✓
HG-2 2-key 正确语义：EXPECTED_DIVERGENCE / LEGACY_PYTHON_DEFECT / GO ACTION=NONE ✓
HG-3 Recovery authoritative tip：PARITY + durable history ✓
HG-4 restart：PARITY ✓
HG-5 错误映射：status + machine code ✓
```

## 5. G8 修复汇总

```text
api.go   next_commitment 数组（H3）+ AUTH_SIGNATURE_INVALID 兜底（H6）
api.go   receipts → G4 witness verifier 接线（G8-R1）
cesr.go  ParseVerifier E-code
durable.go AddWitnessReceipt / WitnessThresholdSatisfied 代理（G8-R1）
```

## 6. 提交

```text
G8 PARITY POLICY = a02c7603
G8 HARNESS       = 6dbfaa31
G8 PARITY FIXES  = 0ce5a677
G8 AUDIT         = 9e323e32
G8-R1 WIRING     = <G8-R1 commit>
```

## 7. 结论

```text
G8 FINAL STATUS = COMPLETE（GO_DEFECT=0，ORACLE_AMBIGUITY=0，HG-1..5 PASS）

现有业务调用从 Python KERI 服务迁移到 Go KERI 服务后，
在冻结协议语义和 HTTP contract 范围内行为等价；
5 个已知差异全部为 legacy Python kel_engine multi-key defect，Go 不复制；
witness receipt HTTP 接线已闭环（G8-R1），无 fail-open 差异。
```
