# K3-DUPLICATE — 生产缺陷 Reproduction（KERI-02-RM2 依据）

## 结论

E1-R2 中 K3(a)（tip replay 幂等 no-op）失败：**同事件重复提交在持久化层
产生第二次物理 mutation**。这是生产代码缺陷（DurableKELStore replay 路径），
不是 harness 误报。KERI-02-RM2 修复后需 E1-R3 独立重跑。

## 期望 vs 实际

- 期望（K3 安全不变量）：same event repeated → sequence 不二次推进 → keys
  不二次变化 → trusted state 不出现第二次逻辑/物理 mutation → fork 不误触发。
- 实际（E1-R2 运行输出，R2-20260815-030006/matrix-output.txt）：

```
BEFORE={KelEvents:2 KelSlots:map[0:[EKjuMDP...] 1:[EBT3ED5m...]] ControlEvents:2 rows ...}
AFTER ={KelEvents:2 KelSlots:map[0:[EKjuMDP...] 1:[EBT3ED5m... EBT3ED5m...]] ControlEvents:2 rows ...}
```

kel_slot_versions 槽 1 出现**同 digest 的重复版本行**；kel_current_state.revision
递增；kel_first_seen 也重复插入（未在断言面，但为同一缺陷的存储后果）。

## 根因（FILE:LINE）

1. apply.go:144 / apply.go:352 — 内存 KELStore 的 ApplyRotation /
   ApplyRecoveryRotation 均有精确 replay 早退（`ev.Seq == cur.Seq &&
   ev.Digest == cur.LastDigest → return cur, nil`），逻辑上幂等。
2. durable.go:297 `applyAndPersist` — 在 apply 成功后**无条件调用
   durableCommit**，不区分"新事件"与"幂等 replay"。
3. durable.go:140 — `INSERT IGNORE INTO kel_first_seen (aid, digest)` 的
   "去重后查回 fn" 逻辑依赖 (aid,digest) 唯一性，但 schema 唯一键是
   durable.go:51 `UNIQUE KEY uk_kfs_aid_fn (aid, fn)`，fn 为自增 ——
   **每次 INSERT IGNORE 都会插入新行并产生新 fn**，affected==0 分支永不触发。
4. durable.go:162 — 新 fn 使 `INSERT IGNORE INTO kel_slot_versions
   (aid, sn, fn, digest)` 的 PK (aid,sn,fn) 不冲突 → **追加重复版本行**。
5. durable.go:178 — kel_current_state revision 每次 replay +1。

## 影响

- KEL 持久日志（kel_first_seen / kel_slot_versions）在合法重试（sink 失败后
  重放、重复投递）下无限增长。
- 槽版本日志语义被污染：K9 中第二个版本行表示"supersede"（recovery 取代），
  而这里同 digest 重复行是假 supersede。
- RebuildDerivedControlState / HistoryHas / SlotLast 会看到重复条目。
- 违反用户冻结的 K3 安全不变量（trusted state 第二次物理 mutation）。

## 修复方向（RM2 范围，禁止验收 Agent 顺手改）

方案 B（推荐，无 schema 变更）：durable.go:297 `applyAndPersist` 在 apply
返回后检测精确 replay（`cur != nil && ev.Seq == cur.Seq && ev.Digest ==
cur.LastDigest`）→ 直接返回 st，跳过 durableCommit（replay 零持久化副作用）。
方案 A（备选）：kel_first_seen 增加 `UNIQUE KEY (aid, digest)`（需 schema
版本迁移路径，KelSchemaVersion 提升 + EnsureSchema 幂等 ALTER）。

## 证据

- 复现输出：evidence/current/PRE-CPDL-KERI-02-E1/R2-20260815-030006/matrix-output.txt
- 失败断言：e1_acceptance_integration_test.go:447（K3-DUPLICATE no-op 断言）
- 生产代码：apps/cloud-workers-go/internal/keri/durable.go:51,124,140,162,178,297
