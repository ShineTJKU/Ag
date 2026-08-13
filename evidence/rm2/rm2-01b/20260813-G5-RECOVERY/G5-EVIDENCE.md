# RM2-01B G5 — Go KERI Non-Delegated Recovery + Superseding KEL Model 证据

**日期**：2026-08-13
**STAGE**：G5（授权：non-delegated recovery / multi-version KELStore / superseding / rewind）
**BRANCH**：feature/rm2-01b-keri-go

## 1. 实现内容

```text
internal/keri/kelstate.go       — KELStore multi-version 升级（G5 数据模型）
  EventRecord (aid,digest)       — 不可变事件记录
  SequenceHistory (aid,sn)->[]   — 多版本 slot（getKeLast = last accepted）
  FirstSeen digest->fn           — first-seen ordinal
  AuthoritativeState aid->state  — current tip（唯一权威）
internal/keri/apply.go           — ApplyIxn（新增）+ ApplyRecoveryRotation（新增）
internal/keri/serder.go          — ixn 无 k/kt 字段支持（schema 修正）
internal/keri/siger.go           — ed25519Verify helper
internal/keri/g5_recovery_test.go — P1-P4 + N1-N7 Hard Gates（11 项）
internal/keri/g5_differential_test.go — keripy recovery differential（6 向量）
internal/keri/testdata/g5_recovery_golden.json — 冻结 keripy recovery golden
```

## 2. G5 数据模型（owner 决策冻结）

```text
getKeLast(aid, sn) ≠ "event on current authoritative branch"
= "该 sequence slot 最后记录/接受的版本"

Four independent concepts:
  Event Records       (aid,digest) -> immutable EventRecord
  Sequence History    (aid,sn)     -> [digest...] ordered accepted versions
  First Seen          digest       -> fn
  Authoritative State aid          -> current KELState (tip)

不引入 (aid,sn)->authoritative bool 作为唯一真相
不引入显式 "superseded=true" 标记（keripy 保留所有 accepted first-seen + slot last）
```

## 3. ApplyRecoveryRotation（frozen flow）

```text
candidate = verified ROT
sn == cur.sn+1  → ApplyRotation（normal，非 recovery）
sn >  cur.sn+1  → out-of-order reject
sn <= cur.sn    → recovery candidate:
  current.ilk == ixn（R1/C1）
  candidate.sn > lastEst.sn（R1/C1）
  historical prior = slot(sn-1) last（R2/C2）；candidate.p == prior.d
  pre-rotation = current ndigers/ntholder（R3/C3）
  witness = PRESERVE current witness state（C3/R4，非 candidate cuts/adds）
  → append immutable event + slot version + fn + replace CurrentState（atomic）
```

## 4. Hard Gates 结果

```text
P1 ICP0→IXN1→IXN2→recovery ROT2                ACCEPT ✓
P2 ICP0→IXN1→IXN2→IXN3→recovery ROT2 (rewind)  ACCEPT ✓（IXN3 保留）
P3 slot2 contains IXN2 + ROT2                    ✓
P4 ROT2 new firstSeen ordinal                    ✓
N1 current=rot 同/lower sn rot                   REJECT ✓
N2 recovery.sn <= lastEst.sn                     REJECT ✓
N3 recovery.p != digest(sn-1)                    REJECT ✓
N4 recovery key violates next commitment         REJECT ✓
N5 invalid recovery leaves ALL unchanged         ✓（atomicity）
N6 exact replay of accepted recovery             idempotent ✓
N7 illegal rot after current became rot          REJECT ✓
Architecture gate：HistoryHas(sn3)==true 且 CurrentState.sn==2  ✓
```

## 5. Differential 结果（keripy 1.3.6 vs Go，含 state 对比）

```text
R-P1 same-sn recovery     ACCEPT sn=2 ilk=rot ✓
R-P2 backward recovery    ACCEPT sn=2 ilk=rot ✓（rewind）
R-N1 current=rot 同 sn    REJECT LikelyDuplicitousError/ErrIllegalRecovery ✓
R-N2 sn<=lastEst          REJECT LikelyDuplicitousError/ErrIllegalRecovery ✓
R-N3 wrong prior          REJECT ValidationError/ErrRecoveryPriorMismatch ✓
R-N4 uncommitted key      REJECT MissingSignatureError/ErrNextCommitment ✓
```

## 6. 验证链（正式命令）

```text
go build ./...              → EXIT 0
go vet ./internal/keri/...  → EXIT 0
gofmt -l internal/keri/     → 空
go test ./internal/keri/... -count=1 → ok（G1..G5 全 PASS，含 17 项 G5）
go test ./internal/controlstate/... -count=1 → ok
```

## 7. 提交

```text
G5 ORACLE FACTS      = b843595b
G5 ORACLE CORRECTION = 07227ed3
G5 IMPLEMENTATION    = 3fd19d9b（7 文件，+1439/-73）
DIRECT PARENT        = 07227ed3
并发任务卡 7 个保持 unstaged（零污染）
```

## 8. 边界声明

本阶段未实现：delegated recovery（drt）/ delegation recursive rules /
persistent DB / HTTP / complete escrow / Python removal / production cutover。
G5 只做 non-delegated recovery + superseding 内存模型 + keripy 对照。

## 9. 验证证据边界（后续 closeout 补）

```text
G5-EVIDENCE.md → sealed in <evidence commit>
verify 文件如后续生成 → supplemental（git ls-files 无输出）
```
