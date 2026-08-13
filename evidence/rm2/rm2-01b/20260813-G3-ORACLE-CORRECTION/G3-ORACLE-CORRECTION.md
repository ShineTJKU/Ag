# RM2-01B G3 — Oracle Correction (O1/O2/O3) + Wire Scope Freeze

**日期**：2026-08-13
**ORACLE**：keripy 1.3.6（Kever/Kevery 官方源码 + Kever(db=None) 实测）+ AegisDrive Python kel_engine（生产 oracle 实测）
**状态**：Q1/Q3 已纠正；Q2 已确认；Q4/Q5 保留 AegisDrive scope；O3 wire scope 冻结
**BLOCKER 解除条件**：本 correction 落地后，ApplyRotation() 授权

---

## O1 — Q1 纠正：rotation 授权语义（用户指出 + 实证确认）

### 纠正前（错误）

```text
旧 key 签名 = 当前持有者授权；新 key 签名 = 预授权；KEL 引擎再决定接受谁
```

### 纠正后（keripy Kever.update() 语义 + 实证）

```text
ROT controller signatures
    ↓
使用 rotation 自身的新 current key set（rot.k）
按照 rotation 自身 kt 验签
    ↓
通过 Siger.ondex 把这些新 current keys 映射回
prior state's next-key commitments（prior ndigers）
    ↓
prior ntholder.satisfy(ondices) 满足
    ↓
rotation continuity established
```

### 实证（kel_engine + keripy）

```text
O1a rot signed by NEW k1          → ACCEPTED seq=1（新 key 签名有效）
O1b rot signed by OLD k0          → REJECTED AUTH_SIGNATURE_INVALID（旧 key 不再 current）
      ← kel_engine 用 rot.k（新 key set）+ rot.kt 验签；旧 key 签名无效
O1c rot to uncommitted kY（prior n 空）→ ACCEPTED seq=1（无承诺约束）

结论：validateSigs() 本身不知道旧/新 key 角色 —— 调用方（Kever.update）
决定 rotation 时传 serder.verfers（新 current keys）。pre-rotation 不是
"旧 key 再授权新 key"的链式授权，而是 future-key 签名 + prior n/nt 承诺验证。
```

## O2 — Q2 确认（用户指出 + keripy exposeds() 源码确认）

```text
prior n[j]
=
Digest(
    new_current_key.qb64 bytes,      # siger.verfer.qb64b（非裸 Ed25519 raw）
    algorithm = prior_n[j].digest_code  # crypto agility：用 prior diger 自己的 code
)
```

```text
实证：
  d_qb64 = Diger(ser=k1.encode(), code='E') → icp.n[0]（MATCH）
  d_raw  = Diger(ser=Verfer.raw, code='E')  → 不匹配
  逐 slot：Diger(ser=kC.qb64b) == icp.n[0]（True）、kD == icp.n[1]（True）

结论：Go 实现取 prior ndigers 的 code（当前 E=Blake3-256），
对 siger.verfer.qb64 bytes 重新 digest 再比较。不硬编码算法。
```

## O3 — Q3 纠正：prior nt 的 enforcement

### 纠正前（错误）

```text
nt 结构约束：nsith <= len(ndigs)；nt=1 → 新 key set 阈值 >= 1
```

### 纠正后（keripy Kever.update() + ntholder.satisfy）

```text
prior_state.ntholder
        ↓
siger.ondex
        ↓
哪些 prior next commitments 被当前 rotation 的有效签名成功 expose
        ↓
prior_state.ntholder.satisfy(ondices)
```

```text
rot.kt（当前 rotation 新 key set 需要多少 current signatures）
≠
prior nt（上一 establishment event 要求多少 prior next commitments 被 expose）
两套不同阈值。1-key/index=ondex=0 时两者数值恰好相同 → 特别容易误写。
```

### 实证

```text
O2a rot signed by kC,kD（逐 slot 匹配 icp.n[0]/n[1]）
  keripy 语义（逐 ondex → ndigers 匹配 + ntholder.satisfy([0,1])）→ 应 ACCEPT
  kel_engine 语义（_keys_digest 拼接）→ REJECT（bug）
O2b only kC → prior ntholder.satisfy([0]) 不满足 nt=2 → REJECT
O2c slot1 用未承诺 kE → 逐 slot 不匹配 → REJECT
```

## O4 — Oracle 分歧记录（必须上报治理）

```text
kel_engine._keys_digest(keys) = Blake3 over "".join(keys).encode()（拼接全部新 key）

1-key：拼接 digest == 单 key digest → 与 keripy 一致（O1 全部正确）
2-key：拼接 digest ≠ 逐 key 承诺（icp.n[0]/n[1]）→ 合法 rotation 也 REJECT
      → 生产 Python kel_engine 的 2-key next-commitment 是 BUG（O2a 实证）

处置：按 ADR-011 D-2（oracle = keripy 1.3.6），Go 实现必须采用 keripy
逐 ondex 语义（正确），不复制 kel_engine 拼接 bug。
kel_engine bug 需作为独立缺陷上报（Python 侧修复或 G3 文档标注），
但 Go 侧 correctness 以 keripy 为准。
```

## O5 — Wire Scope 冻结（O3 决策）

### 决策

```text
G3 第一阶段 wire scope = 受限：
  code A（Ed25519 单索引） + ondex == index（默认）
  即现有 {"raw": hex, "index": int} 形式可表达 1-key / index=ondex 场景
```

### 处理规则（fail-closed）

```text
- 显式 code B（current-only，ondex=None）→ 若 wire 无法表达 → UNSUPPORTED_*
- index != ondex 场景（大索引 code）→ UNSUPPORTED_*（G3 暂不支持）
- 1-key / index=ondex=0（当前 fixture 场景）→ 完整支持
- 通用多 key KERI（index != ondex、current-only、显式 code）
  → 需要 wire 扩展 {raw, code, index, ondex} → 留待后续（G3 后波次或 RM2-01C）
```

### 理由

```text
现有 VerifierClient wire（{raw, index}）与 keri-verifier HTTP API 兼容；
Python Siger(raw=raw, index=index) 默认 code='A'、ondex=index —— 与受限 scope 一致。
扩展 wire 会破坏现有契约 → 需独立决策，不在 G3 内做。
```

## 冻结结论

```text
G2 = CLOSED / ACCEPTED

G3 PRE-ORACLE =
  Q1 = CORRECTED（rot 新 key 验签 + prior n/nt 承诺）
  Q2 = CONFIRMED（qb64 bytes + prior digest code）
  Q3 = CORRECTED（ondex → ndigers → ntholder.satisfy）
  Q4 = CONFIRMED FOR AEGISDRIVE G3 SCOPE（exact replay 幂等）
  Q5 = CONFIRMED FOR AEGISDRIVE G3 SCOPE（同 (aid,seq) 异 SAID → CONTROL_FORKED）

G3 WIRE SCOPE = 受限（code A + ondex=index；fail-closed 拒绝不可表达）

G3 IMPLEMENTATION AUTHORIZATION = READY（ApplyRotation 可按此语义实现）

ORACLE DIVERGENCE = kel_engine 2-key next-commitment bug（Go 按 keripy，上报）
```

## G3 ApplyRotation 硬约束（最终版）

```text
1. rot 签名用 rot.k/rot.kt 验签（新 current keys）
2. 逐 ondex：siger.verfer.qb64 bytes digest（用 prior ndigers 的 code）匹配 prior n
3. prior ntholder.satisfy(ondices) 满足才建立连续性
4. exact replay 幂等（Q4）
5. 同 (aid,seq) 异 digest → CONTROL_FORKED（Q5）
6. wire 受限：code A + ondex=index；index != ondex 或显式 code → UNSUPPORTED_*
7. 不复制 kel_engine _keys_digest 拼接语义（bug）
```
