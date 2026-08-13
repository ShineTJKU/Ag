# RM2-01B G5 — Recovery / Superseding Rotation Oracle Facts (R1-R6)

**日期**：2026-08-13
**ORACLE**：keripy 1.3.6（Kever.rotate 源码 + Habery/Kevery 容器实证）
**状态**：G5 前置事实已冻结（ORACLE-GATE ONLY，未编码）

## Oracle 事实（容器实测 + 源码确认）

### R1 — 普通非 delegated rot 成为 recovery 的精确 eligibility

```text
源码（Kever.rotate 第 20-44 行）：
  sner.num > self.sner.num + 1        → ValidationError（out of order）
  sner.num <= self.sner.num 时：
    rot 且 sner.num <= self.lastEst.s → ValidationError（stale）
    rot 且 self.ilk != ixn            → ValidationError（recovery 只能覆盖 ixn 状态）★
    drt 且 sner.num < self.lastEst.s  → ValidationError

实证：
  icp(0) → ixn(1) → rot(2)  → ACCEPTED（recovery，rot 覆盖 ixn）
  rot→rot 正常推进（sn=2 是 next）→ ACCEPTED（非 recovery）
  同 sn 不同 digest 的 rot → LikelyDuplicitousError（fork 拒绝）

结论：recovery = rot 且 sn > lastEst.s 且 当前 ilk == ixn。
  rot 不能 supersede 另一 non-delegated rot（同 sn）——那会 duplicitous。
```

### R2 — recovery rot.p 精确指向哪一个历史事件？

```text
源码（第 45-63 行）：
  psn = sner.num - 1                    # recovery 的 sn-1
  pdig = db.getKeLast(key=snKey(pre, psn))  # sn-1 历史事件
  pserder.compare(said=prior)           # 验证 p == sn-1 事件 digest

实证：rot.p == ixn.d（recovery rot 的 p 指向 sn-1 的 ixn 事件）

结论：recovery 验证 p 指向 sn-1 历史事件，不是当前 tip。
```

### R3 — recovery 时用哪一组 prior next digests / ntholder？

```text
源码（第 73 行）：
  if not self.ndigers → rotations not allowed（非 transferable 拒绝）
  后续 exposeds/ntholder 用 self.ndigers（当前 state 的 prior next digests）

实证：
  icp ndigers=[d(k1)]；ixn 后 ndigers 不变（继承）
  recovery rot 到 k1（承诺 key）→ ACCEPTED
  recovery rot 到未承诺 kX → REJECTED MissingSignatureError（prior nsith 检查生效）

结论：recovery 的 pre-rotation 验证用当前 state 的 ndigers/ntholder
  （即最近 establishment 事件的 n/nt，ixn 不改变它们）。
```

### R4 — recovery rotation 的 witness set / toad 从哪个 establishment state 派生？

```text
源码（第 88 行）：
  wits, cuts, adds = self.deriveBacks(serder)
  # 从现有 .wits + rot 的 cuts/adds 做 ordered-set 运算

实证：无 witness 场景 wits=[] toader=0

结论：witness set 从当前 state 的 wits + recovery rot 的 cuts/adds 派生
  （与普通 rot 相同逻辑）。
```

### R5 — superseded event、authoritative event、first-seen order 如何同时保留？

```text
源码：snKey(pre, sn) + fnKey(pre, fn) 双索引
  fn = first-seen ordinal（接受顺序）
  sn = sequence number（可多个事件共享同一 sn）

实证（recovery 后 DB 检查）：
  sn=0 PRESENT（icp）
  sn=1 PRESENT（ixn — superseded by recovery 但仍保留）
  sn=2 PRESENT（rot — authoritative）

结论：superseded branch 不被物理删除；
  Go KELStore 需从 (aid,sn)->one digest 升级为：
    (aid,sn) -> all accepted event versions
    (aid,sn) -> authoritative digest
    digest    -> immutable event record
    firstSeen -> acceptance ordering
```

### R6 — recovery 后当前 state 如何重建？

```text
实证：
  recovery rot 后：sn=2、ilk=rot、keys=[k1]（新 key 生效）
  superseded ixn 仍在 DB（sn=1 PRESENT）

结论：recovery 替换当前 state（sn/keys/next 更新），
  不丢弃 superseded branch（保留在 KEL 中，标记争议/被 superseded）。
```

## G5 实现约束（oracle gate 冻结）

```text
1. recovery eligibility：rot 且 sn > lastEst.s 且 当前 ilk == ixn（R1）
2. recovery rot.p 指向 sn-1 历史事件（R2）
3. pre-rotation 用当前 state 的 ndigers/ntholder（R3）
4. witness set 从当前 state wits + cuts/adds 派生（R4）
5. 数据模型升级：多事件共享 sn + fn first-seen + authoritative 选择（R5）★
6. recovery 替换 state，不删除 superseded branch（R6）
7. illegal recovery（rot supersede rot / stale / out-of-order）→ 拒绝（R1）
8. delegated recovery（drt）/ 递归 delegation 规则 → NOT AUTHORIZED
9. 2-key KEL 回归链 + witness/toad 回归链保留
```

## 未决（G5 实现中再确认）

```text
- fn（first-seen）索引的精确生成规则（每次接受递增？）
- "authoritative digest" 的标记方式（superseded vs disputed 状态区别）
- recovery 后 witness receipts 是否重置（新 establishment 事件）
- exact replay 与 supersede 的交互（同 digest 重放 vs 异 digest supersede）
```
