# RM2-01B G5 — Oracle Correction (C1-C6) — 真正 Recovery / Superseding 实证

**日期**：2026-08-13
**ORACLE**：keripy 1.3.6（Kever.rotate/logEvent 源码 + Habery/Kevery 容器实证）
**状态**：G5 ORACLE GATE = CORRECTED（R1/R4 修正；R6 真正 recovery 实证）
**b843595b 不回滚**（原 R1-R6 文档保留，本 correction 补充）

## C1 — R1 修正：真正 recovery eligibility

### 纠正前（错误）

```text
icp(0) → ixn(1) → rot(2) 被当作 recovery —— 实际是 NORMAL ROTATION
（rot.sn == current.sn + 1 走正常分支）
```

### 纠正后（与源码精确一致）

```text
NON-DELEGATED ROT RECOVERY:

current = 当前 Kever state

必须满足：
1. rot.sn <= current.sn
2. rot.sn > lastEst.sn
3. current.ilk == ixn

即：lastEst.sn < recovery.sn <= current.sn

rot.sn == current.sn + 1 → NORMAL ROTATION（非 recovery）
rot.sn <= lastEst.sn     → STALE / REJECT
current.ilk != ixn       → INVALID RECOVERY
```

### 实证（容器）

```text
C2-vector（TRUE recovery）：
  ICP0 → IXN-A1 → IXN-B2（current: sn=2 ilk=ixn lastEst=0）
  → RECOVERY-ROT sn=2（rot.sn=2 <= current.sn=2，> lastEst.sn=0）
  → ACCEPTED，state: sn=2 ilk=rot keys=[recovery keys]

CONTROL VECTOR（原 R1 误标）：
  ICP0 → IXN1 → ROT2（rot.sn=2 == current.sn+1）→ NORMAL ROTATION
  （保留，不作为 recovery positive vector）
```

## C2 — 真正 same-sn superseding recovery 实证

```text
ICP sn=0 → IXN-A sn=1 → IXN-B sn=2（current: sn=2 ilk=ixn lastEst.s=0）
→ RECOVERY-ROT sn=2，p=IXN-A.d，k=committed future key，new-key sig
→ ACCEPTED
→ state: sn=2 ilk=rot keys=[k1]
```

## C3 — R4 修正：recovery witness inheritance

### 纠正前（错误）

```text
witness set 从 current state wits + recovery rot cuts/adds 派生
（对普通 rot 正确，对真正 recovery 错误）
```

### 纠正后（deriveBacks 源码）

```text
if current.sn >= recovery.sn:
    return current.wits, current.cuts, current.adds

NORMAL ROT:
    witness state = prior witnesses + rot cuts/adds
RECOVERY ROT:
    because recovery.sn <= current.sn
    deriveBacks() PRESERVES current witness state
    recovery event does NOT mutate witness configuration
```

## C4 — 实证 same-sn multi-version + getKeLast authoritative

```text
recovery 后 slot 检查：
  getKeLast(sn=0) PRESENT（icp）
  getKeLast(sn=1) PRESENT（IXN-A）
  getKeLast(sn=2) = RECOVERY-ROT.d（True）≠ IXN-B.d（False）
  → slot 保留多个版本；getKeLast 返回最后版本（authoritative view）
```

## C5 — 实证 firstSeen preservation

```text
源码（logEvent 第 72-73 行）：
  fn = self.db.appendFe(serder.preb, serder.saidb)
  appendFe → fnKey(pre, fn) 递增 ordinal（self.fels 数据库）

数据模型确认：
  first-seen = (pre, fn) -> digest，独立于 sn
  superseded 事件（IXN-B/IXN3）raw 仍可通过 KEL 查询
```

## C6 — 实证 current state replacement / rewind

```text
superseding-backward vector：
  ICP0 → IXN1 → IXN2 → IXN3（current: sn=3 ilk=ixn lastEst=0）
  → RECOVERY-ROT sn=2，p=IXN1.d（backward 2 slots）→ ACCEPTED
  → state: sn=2 ilk=rot keys=[k1]（REWIND 到 sn=2！）

slot 检查：
  getKeLast(sn=2) = RECOVERY-ROT.d（slot2 最后版本被 supersede）
  getKeLast(sn=3) = IXN3.d（IXN3 仍保留为历史）✓ R5

结论：recovery 替换当前 state（rewind），superseded 事件保留为历史。
  Go Store 需分离：authoritative tip vs all historical accepted events。
```

## R-N1 / R-N2 — Hard Negatives 实证

```text
R-N1 current=rot，same/lower sn recovery rot → REJECTED LikelyDuplicitousError
     （non-delegated recovery 只能在 current ilk=ixn 时发生）
R-N2 lastEst.sn=1，candidate recovery rot sn=1（<= lastEst.sn）
     → REJECTED LikelyDuplicitousError（stale）
```

## 冻结结论

```text
G5 ORACLE GATE = CORRECTED / PASS（C1-C6 实证）

R1 = CORRECTED（lastEst.sn < recovery.sn <= current.sn 且 current.ilk==ixn）
R2 = CONFIRMED（recovery.p 指向 sn-1 slot 的 last accepted version）
R3 = CONFIRMED（current.ndigers/ntholder 作 pre-rotation authority）
R4 = CORRECTED（recovery 保持 current witness config，不应用自身 cuts/adds）
R5 = ARCHITECTURE CONFIRMED（多版本 slot + getKeLast authoritative + fn 独立）
R6 = PROVEN（真正 recovery：state rewind + superseded 保留）

G5 IMPLEMENTATION = READY FOR AUTHORIZATION
```

## Go KELStore 升级方向（R5/R6 冻结）

```text
Immutable Event Store      (aid,digest) -> EventRecord
Sequence Version Index     (aid,sn) -> [digest0, digest1, ...]
Authoritative Slot View    (aid,sn) -> last/current digest（getKeLast 语义）
First-Seen Index           digest -> fn
Current Key State          aid -> current authoritative KELState

不引入 "superseded=true" 显式标记（keripy 底层是保留所有 accepted
first-seen events + slot last version 定义当前视图；delegated/dispute 后续）
```
