# RM2-01B G4 — Witness Receipt + Witness Threshold Oracle Facts (W1-W5)

**日期**：2026-08-13
**ORACLE**：keripy 1.3.6（Kever.valSigsWigsDel 源码 + Habery/Kevery 容器实测）
**状态**：G4 前置事实已冻结（先 oracle gate，后编码）

## Oracle 事实（容器实测 + 源码确认）

### W1 — Witness 到底签什么 bytes？

```text
源码（Kever.valSigsWigsDel 第 103 行）：
  wigers, windices = verifySigs(raw=serder.raw, sigers=wigers, verfers=werfers)

实证：witness 签名 message = event 本身的 raw bytes（serder.raw），
  不是独立 receipt 消息。wiger.index = wits 列表的偏移（witness 身份）。
```

### W2 — receipt 中如何关联被证明的 event / SAID？

```text
实证（eventing.receipt(pre, sn, said)）：
  rct raw = {"v":"KERI10JSON000091_","t":"rct","d":"<event digest>","i":"<aid>","s":"<seq>"}
  → rct.d == event digest（精确关联）
  → rct.i == AID、rct.s == event seq

Go 实现：receipt 结构 {d, i, s}，验证时 rct.d 必须 == 目标事件 digest。
```

### W3 — witness threshold/toad 精确什么时候满足？

```text
源码（第 154 行）：
  if len(windices) < toader.num:  # not fully witnessed yet
      → escrowPWEvent + MissingWitnessSignatureError

满足条件：len(unique verified windices) >= toader.num
  windices = verifySigs(raw=serder.raw, sigers=wigers, verfers=werfers) 的
  去重后的唯一 witness index 集合。

边界（第 148 行）：toader.num < 1 或 > len(wits) → ValidationError（无效 toad）
```

### W4 — duplicate witness receipt 是否重复计数？

```text
源码：verifySigs 返回 unique wigers/windices（去重）
→ 同一 witness index 重复提交只计一次（unique 集合语义）
→ toad=2 时 2 个不同 witness 才满足；同 witness 重复不满足
```

### W5 — receipt 到达顺序 + event 已知/未知时？

```text
源码（第 155-159 行）：
  未满足 toad → escrowPWEvent(serder, wigers, sigers) + cues.push(query)
  → 事件进 partial-witness escrow，等待后续 receipt（late arrival 支持）

实证：toad=2 只给 1 witness → cues len=1（escrow cue）

G4 受限 profile（不产品化 escrow）：
  event already accepted + receipt references known event
    → verify / accumulate
  unknown event receipt（事件未接受/未处理）
    → fail-closed / unsupported（不实现半套 escrow）
```

## G4 实现约束

```text
1. witness 签名验证 message = event raw bytes（W1）
2. receipt 关联 = rct.d == event digest（W2）
3. toad 满足 = unique windices >= toad（W3）
4. duplicate witness 去重（W4）
5. 受限 profile：known-event receipt → verify/accumulate；unknown → fail-closed（W5）
6. 事件 accepted 后才允许 receipt 累积（不产品化 escrow）
7. 2-key KEL 回归链（RG-1..3 保留）
```

## 未决（G4 实现中再确认）

```text
- 累积 receipts 后 toad 从不满足 → 状态是否保持 pending/escrow（受限 profile 下直接 fail？）
- witness index 与 wits 列表顺序的严格绑定
- receipt 对已满足 toad 的事件再次到达的行为
```
