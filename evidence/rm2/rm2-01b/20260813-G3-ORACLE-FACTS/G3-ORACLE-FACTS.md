# RM2-01B G3 — KEL State Machine Oracle Facts (Q1-Q5)

**日期**：2026-08-13
**ORACLE**：keripy 1.3.6 + services/keri-verifier Python kel_engine（容器实测）
**状态**：G3 前置事实已冻结——**在拿到 Q1/Q2 前禁止写 ApplyRotation()**

## Oracle 事实（容器实测，非记忆）

### Q1 — rotation 由旧 current key 还是新 key 授权？

```text
实证：rot = rotate(pre, keys=[k1], dig, sn=1)
  Q1a validateSigs(rot, verfers=[k0]（旧 key）) → True
  Q1b validateSigs(rot, verfers=[k1]（新 key）) → True

结论：validateSigs 只用 rot 自身声明的 k（新 key set）+ kt 验签。
  旧 key 签名能过 = 当前持有者授权提交 rotation；
  新 key 签名能过 = 预授权（pre-rotation 交接）。
  validateSigs 本身不区分 —— 授权语义在 KEL 引擎层：
  - 谁提交了这个 rot（旧 key 签名 = 链上当前 key 授权）
  - 新 key set 必须满足 prior 事件的 n/nt 承诺
  ApplyRotation() 必须编码：当前 key 签名有效（旧 key）才推进，
  且新 key set 匹配 prior n 承诺。
```

### Q2 — prior n 的 next digest 精确 hash 什么 bytes？

```text
实证：
  d_qb64 = Diger(ser=k1.encode(), code='E')   → EOd_zDbvuA0PMsMzlXs6j_niy-S8mNe7xhNW3pS7a266
  d_raw  = Diger(ser=Verfer(k1).raw, code='E') → EC5EoqZbITzzOGM4noPqs2LyZdxhXV6OAuHrZu9kolxM
  incept(ndigs=[d_qb64]) 生成 icp.n = ['EOd_zDb...']  ← 与 d_qb64 一致

结论：next-commitment digest = Blake3-256 over <key qb64 字符串 bytes>（k1.encode()），
  不是 CESR 解码后的 Verfer.raw。Go 实现必须用 qb64 字符串 bytes 做 Blake3-256。
```

### Q3 — prior nt 如何约束 rotation 的新 key set？

```text
实证：
  incept(keys=[k0], isith="1", ndigs=[d_k1], nsith="2") → ValueError
    "Invalid nsith = 2 for keys = [<1 digest>]"
  incept(ndigs=[d_k1]) 默认 nt=1

结论：nt 是结构性约束 —— nsith（下一阈值）不能超过 ndigs 数量。
  nt=1 意味着下一轮 key set 阈值 = 1；rotation 到单个新 key（kt=1）满足。
  nt 的实际执行在引擎层：新 key set 的 kt 必须 ≥ nt 且满足 prior n 承诺。
```

### Q4 — exact replay 在现有 Python kel_engine 怎么处理？

```text
实证：同一 icp 事件二次 process_event → 无错误，返回同 seq record（幂等接受）

结论：exact replay = 幂等接受（KELStore.put 同 (aid,seq,digest) 不冲突）。
  Go KELStore 必须同样幂等：同 (aid,seq,digest) 重放返回既有 record，不报错。
```

### Q5 — 同 AID + 同 sequence + 不同 SAID？

```text
实证：
  rot_a accepted seq=1
  rot_b（同 aid, seq=1, 不同 d）→ KERIError reason=CONTROL_FORKED
    detail="CONTROL_FORK: (aid=DDrZxUZl..., seq=1) already claimed by digest EN-lcrE9..."
  resolve(aid) 状态仍 ACTIVE（引擎自身不把 state 转 FORKED；由 caller 处理）

结论：fork = 同 (aid,seq) 不同 digest → CONTROL_FORKED 异常（reason 含
  "already claimed by digest"）。resolve 保持原状态 —— Go 引擎抛
  CONTROL_FORKED 错误，状态转移（FORKED）由上层/adapter 负责。
```

## 对 G3 ApplyRotation 的硬约束

```text
1. 只有旧 current key 签名（满足当前 kt）可推进 rotation（Q1）
2. 新 key set 的 digest 必须匹配 prior 事件 n 承诺（Q2 bytes 域：qb64 字符串）
3. 新 key set 的 kt 必须 ≥ prior nt（Q3）
4. exact replay 幂等（Q4）
5. 同 (aid,seq) 不同 digest → CONTROL_FORKED（Q5）
```

## 未决（G3 实现中需再确认）

```text
- rot 的 n 承诺如何与再下一轮衔接（链式 pre-rotation）
- multiple-key 阈值下 old-key 签名的 index 语义（kt=2 两把旧 key 各签？）
- rot 自身 n 空时是否允许（无下一轮承诺）
- ixn（交互事件）是否推进 key set（ixn 不改变 key）
```
