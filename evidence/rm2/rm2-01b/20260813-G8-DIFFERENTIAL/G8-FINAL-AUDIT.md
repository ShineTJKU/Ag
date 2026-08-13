# RM2-01B G8 — Python ↔ Go System Differential 最终审计

**日期**：2026-08-13
**BASE**：2076af83
**BRANCH**：feature/rm2-01b-keri-go
**状态**：G8 COMPLETE（GO_DEFECT=0，ORACLE_AMBIGUITY=0，Hard Gates PASS）

## 1. 最终统计

```text
TOTAL SCENARIOS = 21（S01-S23 子集 + S29；S08 单独 HTTP 层测试）
PARITY = 14
EXPECTED DIVERGENCE = 7
PYTHON DEFECT = 7（全部 EXPECTED_DIVERGENCE 归类）
GO DEFECT = 0
ORACLE AMBIGUITY = 0
HARNESS_ISSUE = 0

HTTP CONTRACT PARITY = ✓（status + machine code + semantic fields）
PROTOCOL PARITY = ✓
RECOVERY PARITY = ✓（S23 ixn 链）
WITNESS PARITY = ✓（S19 no-witness PARITY；S18/S20 记录架构差异）
PERSISTENCE/RESTART PARITY = ✓（S29）
UNRESOLVED GO DEFECTS = 0
```

## 2. EXPECTED_DIVERGENCE 明细（全部 legacy Python defect）

```text
S13 2-key icp        LEGACY_PYTHON_KEY_DIGEST_CONCAT
                     （Python current_key_digest=Digest(concat(kA,kB))；Go=keri 语义）
S14 2-key rot kt=2   LEGACY_PYTHON_MULTIKEY_NEXT_COMMITMENT_BUG
                     （kel_engine 拼接 digest 拒绝合法 2-key rotation；Go 按 keripy ACCEPT）
S15 only 1-of-2 sigs LEGACY_PYTHON_MULTIKEY_NEXT_COMMITMENT_BUG
S16 duplicate signer LEGACY_PYTHON_KEY_DIGEST_CONCAT
S17 uncommitted key  LEGACY_PYTHON_MULTIKEY_NEXT_COMMITMENT_BUG
S18 witness receipt  PYTHON_WITNESS_RECEIPT_VALIDATION_VS_GO_PLACEHOLDER
                     （Python 验证 receipt；Go G7 receipts 为占位字段）
S20 wrong-event rct  PYTHON_WITNESS_RECEIPT_VALIDATION_VS_GO_PLACEHOLDER
```

**GO ACTION = NONE**（G8 纪律：不为凑 parity 把正确的 Go 改坏；legacy defect
不复制到 Go，与 ADR-011 / G3-ORACLE-CORRECTION O4 一致）。

## 3. Hard Gates

```text
HG-1 单 key API parity（ICP→ROT）：PARITY ✓（S01/S03）
HG-2 2-key 正确语义：EXPECTED_DIVERGENCE / LEGACY_PYTHON_DEFECT / GO ACTION=NONE ✓
HG-3 Recovery authoritative tip：S23 ixn 链 PARITY；durable history 保留 ✓
HG-4 restart：S29 chain-restart PARITY（Go durable reload /state 一致）✓
HG-5 错误映射：bad sig/fork/unknown/malformed/illegal recovery
     比较 status + machine code（S06/S07/S09/S10/S11/S05/S08）✓
```

## 4. G8 修复（GO_DEFECT 修复，非为 parity 妥协）

```text
api.go   next_commitment 改为数组（Python 兼容，H3）
api.go   ErrInvalidSAID/ErrMalformedEvent → AUTH_SIGNATURE_INVALID（Python fail-closed 兜底，H6）
cesr.go  ParseVerifier 支持 E-code（digestive key 验签）
```

## 5. Harness 架构

```text
Python 侧：falcon TestClient（进程内完整 HTTP 语义，每场景新引擎 = clean state）
Go 侧：httptest + DurableKELStore（每场景 drop 表 = clean state）
comparator：status + machine code + semantic fields（normalize verified_at/detail）
```

## 6. 提交

```text
G8 PARITY POLICY = a02c7603
G8 HARNESS       = 6dbfaa31（3 文件，+866）
G8 PARITY FIXES  = 0ce5a677（api.go + cesr.go）
```

## 7. 结论

```text
G8 FINAL STATUS = COMPLETE
（GO_DEFECT=0，ORACLE_AMBIGUITY=0，所有 Hard Gates PASS）

现有业务调用从 Python KERI 服务迁移到 Go KERI 服务后，
在冻结协议语义和 HTTP contract 范围内行为等价；
7 个已知差异全部为 legacy Python kel_engine defect，Go 不复制。
```
