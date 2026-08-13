# RM2-01B G6 — Durable KELStore Storage Design (D1-D5)

**日期**：2026-08-13
**BASE**：4bda4707
**状态**：storage-design gate（建表前回答 D1-D5）

## 存储选型

```text
MySQL（github.com/go-sql-driver/mysql v1.9.2 已在 go.mod，无新依赖）
与现有 ControlState（internal/controlstate/sql_store.go）同基础设施
GOSUMDB=off / GOPROXY=off 环境下无需下载新依赖
本地测试库：127.0.0.1:33308 / aegisdrive_rm2_test（与 RM2-12C 相同）
```

## D1 — EventRecord 的 immutable primary key？

```text
答案：(aid, digest)

kel_events:
  PRIMARY KEY (aid, digest)
  - digest 是事件的 self-addressing identifier（SAID），不可变
  - 同 digest 重复插入 = 幂等（INSERT IGNORE 或 ON DUPLICATE KEY no-op）
  - 同一 (aid, digest) 永远对应同一事件内容（G5 immutable record 语义）
  - 不把 sn 放 PK（recovery 后同 sn 可有多个 digest）
```

## D2 — 同一个 (aid,sn) 多版本如何保持 acceptance order？

```text
答案：kel_slot_versions 用 (aid, sn, fn) 作为接受顺序，不做 UNIQUE(aid,sn)

kel_slot_versions:
  PRIMARY KEY (aid, sn, fn)
  fn = first-seen ordinal（单调递增，全局）

- UNIQUE(aid,sn) 会阻止 recovery superseding（同 sn 多版本）→ 禁止
- 接受顺序 = fn 升序（G5: slot versions ordered by acceptance）
- getKeLast(aid,sn) = 该 sn 下 fn 最大的 digest
- slot 版本不删除（G5: superseded 保留）
```

## D3 — firstSeen fn 是全局 ordinal 还是 per-AID？

```text
答案：按 keripy 1.3.6 冻结行为 —— 全局递增 ordinal
（Baser.appendFe：appendOnVal 在 fels 库追加，fn = last fn + 1，跨 AID 全局）

kel_first_seen:
  PRIMARY KEY (aid, fn)
  digest -> fn 通过 (aid, digest) 反查

G5 内存实现：fnCounter 全局单调（NewKELStore 后每次 Commit +1）
持久化必须与内存一致：新事件 fn = MAX(fn) + 1（全局，跨 AID）
```

## D4 — CurrentState 更新和 Event/Slot/FN append 如何原子提交？

```text
答案：单数据库事务内完成全部 4 个写（kel_events + kel_slot_versions +
kel_first_seen + kel_current_state）

BEGIN
  INSERT INTO kel_events (aid, digest, ...)         -- 幂等
  INSERT INTO kel_slot_versions (aid, sn, fn, digest)
  INSERT INTO kel_first_seen (aid, fn, digest)
  REPLACE INTO kel_current_state (aid, current_digest, current_sn, ...)
COMMIT

任何一步失败 → ROLLBACK（defer tx.Rollback()，同 ControlState 模式）
```

## D5 — crash 发生在 event insert 完成但 current-tip 未完成？

```text
答案：事务原子性保证——中间状态永不落盘。

MySQL InnoDB 事务：BEGIN 后所有写要么全提交要么全回滚。
crash 时：
- 事务未 COMMIT → InnoDB 回滚全部 4 个写 → 数据库 == 事务前状态
- 事务已 COMMIT → 4 个写全部可见 → 一致

重启恢复逻辑：
- CurrentState 从 kel_current_state 读（永远完整，因为事务原子）
- 绝不从 MAX(sn) 推断 CurrentTip（G5 architecture gate）
- HistoryHas(sn3) 存在但 CurrentState.sn == 2 → 正常恢复（IXN3 历史保留）
```

## 架构 Gate（G6-P0 第一优先级测试）

```text
ICP0 → IXN1 → IXN2 → IXN3 → RECOVERY ROT2
持久化 → 进程退出 → reload

必须恢复：
  CurrentState.sn == 2
  CurrentState.ilk == rot
  HistoryHas(sn3) == true
  slot2: [IXN2, ROT2]（authoritative slot2 = ROT2）
  IXN3 存在但 CurrentTip 绝不恢复到 sn3

禁止：任何 SELECT MAX(sn) 推断 CurrentTip 的实现
```

## 表结构（design gate 输出，待实现确认）

```text
kel_events
  aid         VARCHAR(64)  NOT NULL
  digest      VARCHAR(44)  NOT NULL
  sn          BIGINT       NOT NULL
  ilk         VARCHAR(8)   NOT NULL
  raw         LONGBLOB     NOT NULL
  PRIMARY KEY (aid, digest)

kel_slot_versions
  aid         VARCHAR(64)  NOT NULL
  sn          BIGINT       NOT NULL
  fn          BIGINT       NOT NULL
  digest      VARCHAR(44)  NOT NULL
  PRIMARY KEY (aid, sn, fn)

kel_first_seen
  aid         VARCHAR(64)  NOT NULL
  fn          BIGINT       NOT NULL
  digest      VARCHAR(44)  NOT NULL
  PRIMARY KEY (aid, fn)
  KEY idx_digest (aid, digest)

kel_current_state
  aid              VARCHAR(64) NOT NULL
  current_digest   VARCHAR(44) NOT NULL
  current_sn       BIGINT      NOT NULL
  state_json       LONGBLOB    NOT NULL  -- 完整 KELState 序列化
  revision         BIGINT      NOT NULL
  PRIMARY KEY (aid)

schema_metadata
  schema_version   INT NOT NULL
  applied_at       TIMESTAMP
```

## 待确认（实现前）

```text
- state_json 用 JSON 还是规范化列？（倾向 JSON + 关键列冗余便于查询）
- fn 全局序的实现：SELECT MAX(fn) + 1 有并发风险 → 用 AUTO_INCREMENT 单独表
  或 MySQL 8 的 AUTO_INCREMENT 列（kel_first_seen.fn 自增即可保证全局唯一递增）
- schema migration 入口：现有 migration 机制（cloud-api-go up80 模式）复用 or 内嵌？
```
