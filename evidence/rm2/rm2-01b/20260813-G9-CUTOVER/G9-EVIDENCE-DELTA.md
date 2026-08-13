# RM2-01B G9 — Evidence Delta：ixn 修复对 G8 differential 统计的影响

**日期**：2026-08-13
**上游**：5923344e（G9 evidence）
**性质**：G9 closeout evidence delta（不修改历史证据 d3e21053 / 9e323e32）

## 1. Delta 来源

G9 修复了 Go 的 `ixn` HTTP 路径（api.go prior-key verification + verify.go
ixn 跳过 G2 threshold），使 Go 按 keripy 1.3.6 语义接受**无 k/kt 字段的 ixn**
（keys 继承自 prior establishment）。

此前 G8 的 S23-ixn-after-icp 是**表面 PARITY**：Python kel_engine 400
（INVALID_KEYS）+ Go 400（G2 ParseThreshold 空 KT 失败）——两侧都拒绝，
但**原因不同**，不是真实等价。

G9 修复后：

```text
S23 =
  EXPECTED_DIVERGENCE
  reason = LEGACY_PYTHON_IXN_NO_KEYS_LIMIT
  normative:
    keripy 1.3.6 = ACCEPT
    Go           = ACCEPT
    legacy Python kel_engine = REJECT（要求 ixn.k → INVALID_KEYS）
```

## 2. 修正后的 G8 统计（G9 修复后）

```text
TOTAL = 21
PARITY = 15
EXPECTED_DIVERGENCE = 6
MISMATCH = 0
HARNESS_ISSUE = 0

PYTHON_DEFECT / LEGACY_LIMITATION = 6
GO_DEFECT = 0
ORACLE_AMBIGUITY = 0
```

六个 divergence（全部 legacy Python kel_engine 缺陷/限制，Go 不复制）：

```text
S13 2-key icp        LEGACY_PYTHON_KEY_DIGEST_CONCAT
S14 2-key rot kt=2   LEGACY_PYTHON_MULTIKEY_NEXT_COMMITMENT_BUG
S15 only 1-of-2 sigs LEGACY_PYTHON_MULTIKEY_NEXT_COMMITMENT_BUG
S16 duplicate signer LEGACY_PYTHON_KEY_DIGEST_CONCAT
S17 uncommitted key  LEGACY_PYTHON_MULTIKEY_NEXT_COMMITMENT_BUG
S23 ixn after icp    LEGACY_PYTHON_IXN_NO_KEYS_LIMIT（G9 delta 新增）
```

S18/S20 已在 G8-R1 修复后恢复 PARITY（GO_DEFECT=0 保持）。

## 3. 与历史证据的关系（不修改）

```text
G8-FINAL-AUDIT（9e323e32 / d3e21053）：16 PARITY / 5 EXPECTED
  —— 这是 G8-R1 收口时刻的历史快照。当时 S23 两侧都 400（表面 PARITY），
  该数字在那一刻是正确的。G9 的 ixn 修复发生在该快照之后。

本 delta 记录修复后的最新事实，供 G10 及后续审计引用。
```

## 4. 对 G10 的影响

S23 的 legacy Python 限制属于"我们要淘汰的旧实现缺陷"——**不阻塞 retirement**
（G10-A Gate: PYTHON-ONLY SEMANTIC CAPABILITY = 0 按权威 oracle 判断，
不按旧 Python bug 判断）。Go 已按 keripy 正确语义实现 ixn 继承。
