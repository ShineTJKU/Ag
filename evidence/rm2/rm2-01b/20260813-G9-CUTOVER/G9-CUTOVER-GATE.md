# RM2-01B G9 — Cutover Gate C1-C6 报告

**日期**：2026-08-13
**BASE**：d3e21053（G8-R1）
**状态**：G9-A COMPLETE（侦察结论冻结，未实现）

## C1 — 当前环境是否存在活跃 AID/KEL state？

```text
Python 侧（权威）：
  容器内 KELEngine 内存 KELStore → store.aids() = []（无活跃 AID）
  → Python 权威 state 当前为空（重启即空，服务生命周期内存）

MySQL 侧（control_states/control_events）：
  AIDX（seq=7, ROTATING）+ AID-RM2-11（seq=5, 0xdeadbeef）——均为
  RM2-11 早期测试占位数据（event_digest='0xdeadbeef', key='0xAAA'，
  非真实 KERI digest），created_at 2026-08-13 04:17

结论：生产无真实活跃 KEL state；MySQL 占位数据不得作为迁移输入
```

## C2 — Python state 权威来源？

```text
权威 = 容器内 KELEngine 的内存 KELStore（service lifetime）
非权威 = MySQL control_states（下游 projection，非 KERI 权威）

Python 服务重启 → 内存 state 清空（无持久化）
→ 当前无真实 state 可导出
```

## C3 — existing state 如何进入 Go？

```text
当前无真实活跃 state → 无需 replay 迁移（live state migration = N/A）
但 MySQL 有测试占位 → 必须明确不迁移假数据

若未来出现真实 state：必须历史事件 replay（events → Go DurableKELStore
→ parity），禁止直接拼 SQL current-state 行（G5/G6: multi-version
slots / firstSeen / historical preservation 是 recovery 依赖）

设计保留：g9_bootstrap 工具（历史事件 replay + parity 校验），
当前输入为空即空启动
```

## C4 — 切换期间谁拥有唯一 mutation authority？

```text
HG-2 SINGLE WRITER 冻结：
  任何时刻只有一个 mutation authority（PRIMARY）
  PRIMARY = Python（MODE 0）或 Go（MODE 1/2）
  SHADOW = 只读验证，绝不提交 authoritative mutation
  禁止 client 同时 POST 两侧

MODE 0 — PYTHON_PRIMARY（现状）
MODE 1 — GO_CANARY（Go selected traffic authority，Python standby）
MODE 2 — GO_PRIMARY（Go 全量 authority，Python standby）
MODE 3 — ROLLBACK（路由回 Python，前提 Python 已同步 ≥ Go）
```

## C5 — rollback 时如何保证 Python state 不落后于 Go？

```text
MODE 0/3 下 Python 是 PRIMARY（自身写 authority）→ 无落后问题
MODE 1/2 下 Python 是 STANDBY：
  rollback 前必须 state sync 校验（Go authoritative state → Python replay）
  或声明 ROLLBACK 仅支持到"Python 仍 primary 的时间点"

G9 实现范围：MODE 0 → 2 单向推进 + MODE 3 回退演练（drill）
回退前 diff：Go current digest vs Python 期望值
```

## C6 — routing switch 唯一控制点？

```text
AEGIS_KERI_VERIFIER_URL 环境变量（aegistrust-gateway-go config.go:44）
  → 唯一 routing 控制点（非代码硬编码）
  Python: http://127.0.0.1:8600（或容器别名 keri-verifier:8600）
  Go:     待部署的 Go KERI 服务 URL

不引入动态负载均衡；KERI_AUTHORITY ∈ {python, go} 单值
```

## Hard Gates（G9 冻结）

```text
HG-1 STATE BOOTSTRAP：迁移后 Python current == Go current
HG-2 SINGLE WRITER：任何时刻唯一 mutation authority
HG-3 READ PARITY：切换前后 GET /state 语义一致
HG-4 MUTATION CANARY：ICP/ROT/witness/recovery 在 Go primary 全成功
HG-5 BACKWARD RECOVERY：Go primary 下 ICP0→IXN1..3→ROT2，/state sn2，历史 sn3 保留
HG-6 RESTART：Go primary restart，authoritative state 不变
HG-7 FAILURE INJECTION：Go/DB 不可用 → fail closed，禁止自动双写/盲转 Python
HG-8 ROLLBACK：切回 Python 无 state regression
HG-9 OBSERVABILITY：每次切换记录 mode/timestamp/old/new/reason/state digest
HG-10 ZERO GO DEFECT：canary 期间 KERI semantic mismatch → 立即 rollback/BLOCKED
```

## G9 禁止

```text
删除 Python / 删 keripy / 改协议语义 / delegated recovery / 新业务 API /
一次性硬编码 Go endpoint / Go POST 失败自动转发 Python（HG-7）
```

## G9 允许

```text
routing/config（AEGIS_KERI_VERIFIER_URL 切换）
service startup / cutover feature flag
shadow comparison tooling / state migration replay tooling
health/readiness / cutover evidence / rollback tooling
```
