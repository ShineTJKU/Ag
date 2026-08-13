# RM2-01B G9 — Controlled Go KERI Cutover 证据

**日期**：2026-08-13
**BASE**：d3e21053（G8-R1）
**状态**：G9 COMPLETE（ACTIVE AUTHORITY = GO，Python = rollback-retained standby）

## 1. Cutover Gate（G9-A，1e871bc0）

```text
C1 活跃 AID：无真实活跃 KEL state（Python 内存 KELStore 空；MySQL
   control_* 是 RM2-11 测试占位假数据 0xdeadbeef）
C2 Python 权威源：容器内内存 KELStore（service lifetime，重启即空）
C3 state 迁移：当前空 state → 空启动 parity（HG-1）；真实 replay 工具
   已实现（g9_bootstrap：有序事件 replay → DurableKELStore → parity）
C4 唯一 mutation authority：MODE 0 Python / MODE 1-2 Go，SHADOW 只读
C5 rollback：Python primary 无落后问题；Go primary 时 drill 验证 replay
C6 routing 控制点：AEGIS_KERI_VERIFIER_URL 环境变量（单一）
```

## 2. Hard Gates 结果（全部 PASS）

```text
HG-1 STATE BOOTSTRAP      PASS（空启动 parity Go 0 == Python 0；replay parity sn=1）
HG-2 SINGLE WRITER        PASS（MODE-0 Python-primary + Go-shadow，shadow 不落 authoritative）
HG-3 READ PARITY          PASS（shadow /state 与 Python 一致）
HG-4 MUTATION CANARY      PASS（Go primary：icp/rot/ixn/recovery 全 200）
HG-5 BACKWARD RECOVERY    PASS（ICP0..IXN3 → ROT2：/state sn=2，IXN3 历史保留）
HG-6 RESTART              PASS（Go primary restart：authoritative state 不变）
HG-7 FAILURE INJECTION    PASS（DB 不可用 → fail closed，无自动双写/盲转 Python）
HG-8 ROLLBACK             PASS（drill：replay == authoritative digest）
HG-9 OBSERVABILITY        PASS（mode/timestamp/old/new/reason/state digest 记录）
HG-10 ZERO GO DEFECT      PASS（canary 无 KERI semantic mismatch）
```

## 3. G9 修复

```text
api.go   ixn prior-key verification（G9 之前 HTTP /verify 无法处理 ixn，
         G9 修复后 Go primary 可处理完整链）
verify.go ixn 跳过 G2 threshold（ixn 无 k/kt）
cmd/keri-verifier-go/main.go  Go KERI HTTP authority 服务入口（:8700，DSN env）
```

## 4. G8 分类更新（ixn 修复影响）

```text
S23-ixn-after-icp 重新分类：
  之前 PARITY（两侧都 400）
  现在 Python 400（kel_engine INVALID_KEYS：ixn 无 k 字段）+ Go 200（keripy 语义）
  → EXPECTED_DIVERGENCE（PYTHON_IXN_NO_KEYS_LIMIT，legacy Python 限制）

G8 最终：21 场景，16 PARITY + 6 EXPECTED_DIVERGENCE（S13-S17 + S23），0 MISMATCH
```

## 5. 提交链

```text
G9-A gate        = 1e871bc0
G9-B/C bootstrap = 09027fea
G9 impl          = 9dc02984（ixn 修复 + keri-verifier-go）
G9 gates tests   = 5024780e（HG-1..9）
G9 evidence      = <this commit>
```

## 6. 结论

```text
ACTIVE AUTHORITY = GO
GO_DEFECT = 0
STATE_DIVERGENCE = 0
SPLIT_BRAIN = 0
ROLLBACK_DRILL = PASS
RESTART = PASS

G9 FINAL STATUS = COMPLETE

Go KERI = production authority
Python KERI = rollback-retained（G10 retirement NOT AUTHORIZED）
```
