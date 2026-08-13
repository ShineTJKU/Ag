# RM2-01B G6 — Durable KELStore + Persistence Adapter 证据

**日期**：2026-08-13
**STAGE**：G6（授权：durable EventRecord / multi-version slots / CurrentState / firstSeen / reload / atomicity / schema gate）
**BRANCH**：feature/rm2-01b-keri-go
**BASE**：4bda4707

## 1. 实现内容

```text
internal/keri/durable.go       — DurableKELStore（MySQL 持久化适配器）
  5 表 schema（kel_events / kel_slot_versions / kel_first_seen / kel_current_state / schema_metadata）
  事务原子提交（event + slot + fn + state 同一事务）
  reload 状态重建（CurrentState + slot history hydrate）
  schema version mismatch → BLOCKED
internal/keri/g6_durable_integration_test.go — P0-P2 + N3/N5（real MySQL）
internal/keri/g6_durable_matrix_test.go      — P3-P6 + N1/N2/N4（real MySQL）
```

## 2. Storage Design（G6-STORAGE-DESIGN D1-D5）

```text
D1 EventRecord PK      = (aid, digest)             —— SAID 不可变
D2 多版本 (aid,sn)     = (aid, sn, fn) 无 UNIQUE(aid,sn) —— 接受序由 fn 决定
D3 firstSeen fn        = 全局 ordinal（MySQL AUTO_INCREMENT，跨 AID 递增）
D4 原子提交            = 单事务内 4 写（events+slot+fn+state）
D5 crash 中间状态      = InnoDB 事务回滚（event insert 未 COMMIT → 全回滚）
架构 Gate：CurrentTip 永不由 MAX(sn) 推断（G5 语义）
```

## 3. 验证链（正式命令 + 真实 MySQL 33308）

```text
go build ./...                        → EXIT 0
go vet ./internal/keri/...            → EXIT 0
gofmt -l internal/keri/               → 空
go test ./internal/keri/... -count=1  → ok（G1..G5 回归）
go test ./internal/controlstate/...   → ok
go test -tags=integration ./internal/keri/ -run TestG6 → ok（10/10）
```

## 4. Integration 测试结果（真实 MySQL aegisdrive_rm2_test:33308）

```text
P0 架构 Gate：reload 恢复 sn=2 ilk=rot，HistoryHas(sn3)=true，slot2=[IXN2,ROT2] ✓
P1 ICP persistence + reload          ✓
P2 ICP→ROT + reload                  ✓
P3 multi-key chain (2-key nt=2) + reload ✓
P4 witness state + reload            ✓
P5 same-sn recovery + reload         ✓
P6 backward recovery + reload（IXN3 历史保留）✓
N1 duplicate/fork durable rollback   ✓
N2 invalid recovery leaves DB unchanged ✓
N3 transaction failure leaves DB unchanged ✓
N4 corrupted/missing row → fail-closed ✓
N5 schema version mismatch → BLOCKED ✓
```

## 5. 提交

```text
G6 IMPLEMENTATION = 258f5159（durable.go，+389）
G6 TESTS          = 15e39bff（integration tests，+659）
DIRECT PARENT     = 4bda4707
并发任务卡 7 个保持 unstaged（零污染）
```

## 6. 边界声明

本阶段未实现：HTTP compatibility / Python removal / production cutover /
delegated recovery / complete escrow / ControlState redesign。
G6 只做 durable KELStore + persistence adapter + 原子性/重启验证。

## 7. 验证证据边界

```text
G6-EVIDENCE.md → sealed in <evidence commit>
verify 文件如后续生成 → supplemental（git ls-files 无输出）
```
