# RM2-01B G3 — Go KERI KEL State Machine 证据

**日期**：2026-08-13
**STAGE**：G3（授权：KELStore / ApplyInception / ApplyRotation / sequence / prior-digest / next-commitment / ntholder / replay / fork / atomicity）
**BRANCH**：feature/rm2-01b-keri-go

## 1. 实现内容

```text
internal/keri/kelstate.go        — KELState + in-memory KELStore（Get/MustGet/Commit/EventDigestAt/Chain/CloneState）
internal/keri/nextcommit.go      — next-commitment primitive（ParseNextCommitments / CommitmentMatches / NextHolder.Satisfy）
internal/keri/apply.go           — ApplyInception + ApplyRotation（corrected 流程，原子提交）
internal/keri/g3_kel_test.go     — 11 项单测（icp/rot/replay/fork/nt=2 四测试/atomicity）
internal/keri/g3_differential_test.go — keripy 1.3.6 state differential（5 场景 9 向量）
internal/keri/testdata/g3_keripy_states.json — 冻结 keripy Kever.update() 状态向量
```

## 2. ApplyRotation 修正语义（按 G3-ORACLE-CORRECTION）

```text
Parse + G2 Verify（rot.k/rot.kt 验签）
load prior state
same (aid,seq,d)? → idempotent replay
same (aid,seq) occupied? → CONTROL_FORKED
seq == prior.seq + 1
rot.p == prior.lastDigest
valid signatures use rot.k / rot.kt（G2 已验）
for each accepted Siger (ondex == index):
    prior.ndigers[ondex]
    Digest(newVerifier.qb64b, code=prior.ndigers[ondex].code) matches
    collect exposed ondices
prior.ntholder.satisfy(ondices)
construct candidate state
atomic commit

明确不实现：recovery / witness / HTTP / Python removal
不复制：rot.kt >= prior.nt（错误）；Digest(concat(rot.k))（kel_engine bug）
```

## 3. G3 关键修正（differential 驱动发现）

### 3.1 SAID 动态 dummy（icp 的 i 字段）

```text
keripy 1.3.6 FieldDex：icp saidive = {d, i}；rot/ixn = {d}
Serder._verify 只在字段 code 在 DigDex（E/F/G/H/I/0D/0E/0F/0G）时 dummy
D 不在 DigDex → 不 dummy
S1-icp（i=code-D verifier）不 dummy i → OK
S2-icp（i=code-E digest）dummy i → 必须参与 SAID
```

### 3.2 DigestFromBytes CESR mid-padding

```text
keri Diger.qb64 = E + b64url(0x00||raw)[1:]（mid-padding）
裸 b64url 与 keri 不一致 → CommitmentMatches 失败
修正后与 keripy exposeds 一致
```

### 3.3 nt=0 合法（无下一轮承诺）

```text
rot 无 ndigs → keri 生成 nt=0 → Kever ACCEPT
Go ParseNextThreshold 允许 "0"
```

## 4. Differential 结果（keripy 1.3.6 Kever.update() vs Go）

```text
S1-icp     ACCEPT  sn=0 keys=[k0]      ✓
S1-rot1    ACCEPT  sn=1 keys=[k1]      ✓（新 key 签名 + prior n 满足）
S1-rot2    ACCEPT  sn=2 keys=[k2]      ✓（nt=0）
S2-icp     ACCEPT  sn=0 keys=[kA,kB]   ✓（2-key，i=dummy 修正）
S2-rot-full ACCEPT sn=1 keys=[kC,kD]   ✓（nt=2 全 expose — keripy 接受，kel_engine bug 拒绝）
S3-rot-wrongprior REJECT ValidationError ✓
S4-rot-uncommitted REJECT MissingSignatureError ✓
S5-rot-only-kC REJECT MissingSignatureError ✓
```

**关键证明**：S2-rot-full（2-key nt=2 全 expose）Go 与 keripy 一致 ACCEPT——确认 G3 采用 keripy 逐 ondex 语义，未复制 kel_engine 拼接 bug。

## 5. 验证链（正式命令）

```text
go build ./...              → EXIT 0
go vet ./internal/keri/...  → EXIT 0
gofmt -l internal/keri/     → 空
go test ./internal/keri/... -count=1 → ok（G1 4 + G2 19 + G2-diff 8 + G3 11 + G3-diff 9 全 PASS）
go test ./internal/controlstate/... -count=1 → ok
```

## 6. 提交

```text
G3 IMPLEMENTATION = b7aa0e08（7 文件，+1266/-14）
DIRECT PARENT = 9a83acf0（oracle correction）
并发任务卡 7 个保持 unstaged（零污染）
```

## 7. 边界声明

本阶段未实现：recovery / witness receipts / HTTP cutover / Python removal /
production switch / KEL 持久化（D-9 后续）。G3 只做内存状态机 + keripy 对照。

## 8. 验证证据边界（G3 closeout 2026-08-13）

```text
G3-EVIDENCE.md                   → sealed in 48656f22（canonical evidence）
G3-VERIFY-POSTCOMMIT-165254.txt  → SUPPLEMENTAL POST-COMMIT VERIFICATION
                                   （untracked，48656f22 之后生成，未 seal）
                                   git ls-files 无输出 = 未进任何 commit
```

## 9. Regression gates（G3 暴露的永久防线）

```text
RG-1  multi-key icp（i=E... digest）→ d+i saidive dummy（G3-HG 2-key 链）
RG-2  next-commitment digest → CESR qb64 encoding semantics（CommitmentMatches）
RG-3  nt=0 → valid when no future commitment（rot 无 ndigs）
G4+ 每阶段至少保留一条 2-key KEL 回归链（防 1-key fixture 隐藏 bug）
```
