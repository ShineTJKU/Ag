# RM2-01B G4 — Go KERI Witness Receipt + Witness Threshold 证据

**日期**：2026-08-13
**STAGE**：G4（授权：witness config / receipt parsing / sig verification / identity/index validation / unique counting / toad satisfaction / duplicate defense / wrong-event rejection / non-witness rejection / state unchanged on invalid / keripy differential）
**BRANCH**：feature/rm2-01b-keri-go

## 1. 实现内容

```text
internal/keri/witness.go       — VerifyWitnessReceipt / AddWitnessReceipt / WitnessThresholdSatisfied / ParseWitnessConfig
internal/keri/kelstate.go      — KELState + Witnesses/Toad/Receipts 字段 + CloneState 拷贝
internal/keri/apply.go         — ApplyInception/ApplyRotation 填充 witness config；rot 无 b 时继承 prior wits
internal/keri/g4_witness_test.go — 9 项单测
internal/keri/g4_differential_test.go — keripy witness differential（5 场景 6 向量）
internal/keri/testdata/g4_witness_golden.json — 冻结 keripy witness golden
```

## 2. Oracle 语义（G4-ORACLE-FACTS W1-W5 实现）

```text
W1  witness 签名 message = event raw bytes（valSigsWigsDel: verifySigs(raw=serder.raw)）
W2  receipt 关联 = rct.d == event digest
W3  toad 满足 = len(unique verified windices) >= toad
W4  duplicate witness index 去重计数
W5  受限 profile：仅已知（已接受）事件可累积 receipt；unknown → fail-closed（不实现 escrow）
```

## 3. G4 关键发现（differential 驱动）

### 3.1 witness 签名对象

```text
初探误用 rct_msg.raw 签名 → keri 一直报 MissingWitnessSignatureError
源码确认：valSigsWigsDel 用 verifySigs(raw=serder.raw, sigers=wigers)
→ witness 直接对 EVENT raw bytes 签名，index = wits 列表偏移
```

### 3.2 rot 的 witness 继承

```text
keri rot 事件不含 b 字段（cuts/adds 空）→ witness set 继承 prior establishment
W5-2key-rot golden：b=None、bt=2 → keripy 仍用 prior wits
Go ApplyRotation：wc.Witnesses 空 → 继承 prior.Witnesses/Toad
```

## 4. Differential 结果（keripy 1.3.6 vs Go）

```text
W1-icp-toad2-2sigs → ACCEPT（toad=2 两 witness）✓
W2-icp-toad2-1sig → REJECT MissingWitnessSignatureError ✓
W3-icp-toad2-dup  → REJECT（duplicate 不重复计数）✓
W4-icp-toad0      → ACCEPT（无 witness）✓
W5-2key-icp       → ACCEPT（2-key + witness，RG 链）✓
W5-2key-rot       → ACCEPT（witness 继承 + 2-key rot）✓
```

## 5. 验证链（正式命令）

```text
go build ./...              → EXIT 0
go vet ./internal/keri/...  → EXIT 0
gofmt -l internal/keri/     → 空
go test ./internal/keri/... -count=1 → ok（G1 4 + G2 19 + G2-diff 8 + G3 11 + G3-diff 9 + G4 9 + G4-diff 6 全 PASS）
go test ./internal/controlstate/... -count=1 → ok
```

## 6. 提交

```text
G4 ORACLE FACTS = 6f0e188a
G4 IMPLEMENTATION = d19a0831（6 文件，+704）
DIRECT PARENT = 6f0e188a
并发任务卡 7 个 + 任务卡保持 unstaged（零污染）
```

## 7. 边界声明

本阶段未实现：recovery / delegated identifiers / escrow 产品化 / persistence /
HTTP / Python removal。G4 只做 witness receipt + toad 验证（内存）+ keripy 对照。

## 8. Regression gates（延续 G3）

```text
RG-1..3 保留（multi-key icp dummy / CESR digest / nt=0）
G4 新增：W5-2key-rot（2-key + witness 继承回归链）
```

## 9. 验证证据边界（G4 closeout 2026-08-13）

```text
G4-EVIDENCE.md                   → sealed in 7cd4ea3d（canonical evidence）
G4-VERIFY-170956.txt             → SUPPLEMENTAL POST-COMMIT VERIFICATION
                                   （untracked，7cd4ea3d 之后生成，未 seal）
                                   git ls-files 无输出 = 未进任何 commit
```

## 10. G4 收口表述（用户裁定 2026-08-13）

```text
G4 状态 = KERI Go 到 witness/toad 层的协议语义闭环（非"纵向完整"）
recovery 会改变 G3 的"(aid,sn) 只能有一个事件"基本假设 → G5 前不可声称协议语义完整
受限 profile（known-event receipt accumulate / unknown fail-closed）
≠ keripy 完整 receipt escrow 子系统（明确非产品化 escrow）
```
