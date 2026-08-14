# TASK: PRE-CPDL-KERI-02-E1 真实 KERI 密码学验收

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（用户任务书 KERI-02-E1，2026-08-15） |
| implementation_status | COMPLETE（验收执行，2026-08-15） |
| validation_status | **FAIL（R1 生产接线缺陷实证）** |
| integration_status | STOP + FAIL（发现真实缺陷，已停止假装验收） |
| acceptance_status | **FAIL → KERI-02-RM 已开（修复后重跑 E1）** |

## 任务身份（关键）

**验收者，不是修复者。**
- 发现问题 → `FAIL` → 输出 reproduction（FILE:LINE + 期望 vs 实际 + 受影响 authority state + 修复范围）
- **禁止当场修掉问题** → 单独开 `KERI-02-RM` 任务
- 允许的唯一例外：若发现真实缺陷，STOP acceptance 并报告，不继续假装验收有意义

## BASE

- HEAD = `96d48063`（已验证）
- 工作树干净（已验证）
- go 1.24.13 / MySQL :33308 / keri-verifier :8600

## 目的

证明合并后生产路径（authenticated ingress → cloud-api relay → keri-verifier-go → KERI verification/apply → durable KEL → VerifiedControlStateSink → control_events/control_states → governance projection）**用真实 KERI 事件保持密码学语义**。

**不**：加功能 / 重新设计 KERI / 改 CPDL / 改 Operation Lifecycle。

## 已证明（不重复）

- Cloud API 不再直写 verified=1
- 无效 verifier 响应 fail-closed
- handler 零 trusted-state mutation
- VerifiedControlStateSink 存在且生产接线
- build + integration tests PASS

## 未证明（E1 目标）

真实 KERI 事件语义端到端独立执行。

## 实施要求

### I. 前置
1. HEAD 精确 = 96d48063；worktree clean
2. 记录 go version / module versions / MySQL / verifier 端点 / env
3. 无其它进程占用/复位共享 test DB
4. **禁止 hermes-verify-\* 脚本**——只用仓库原生二进制/测试/正式命令

### II. 生产接线证明（FILE:LINE）
A. Cloud API ingress 不再 INSERT control_events verified=1 / 不再直写投影
B. Cloud API 转发真实 KERI verifier
C. keri-verifier-go main 用 sink 构造函数
D. 有效 KEL commit 先于 RecordVerified/projectVerified
E. control_states/control_events 是已验 KEL 状态的下游
F. governance projection 是派生/下游，不能成为独立 KERI authority
G. restart/rebuild 读持久权威状态，不接受 HTTP 请求状态为 truth

任一项为 false → **FAIL**，不继续。

### III. 真实事件 fixture
- 用仓库真实 Go KERI 实现或锁定 fixture 工具生成真实 KERI-compliant 事件
- **禁止手造** SAID/signature/prior digest/next commitment/recovery material
- **禁止 mock verifier**
- 保留 canonical event serialization/order
- 每个 fixture 记录：AID/seq/ilk/SAID/prev digest/current key digest/next commitment/sig indexes/threshold/期望结果

### IV. 11 矩阵
K1 VALID INCEPTION / K2 VALID ROTATION / K3 DUPLICATE / K4 STALE / K5 INVALID SIGNATURE / K6 PRIOR MISMATCH / K7 NEXT-COMMITMENT VIOLATION / K8 FORK / K9 VALID RECOVERY / K10 INVALID RECOVERY / K11 RESTART+REBUILD

### V. 跨层断言
- 每个 rejected case：kel_events/kel_current_state/control_events/control_states/governance_subject_projection 的 BEFORE/AFTER 行数+状态
- rejected 事件不得引起 trusted-state transition
- 成功 case 证明 KEL→current state→control state→projection 关联（不只 HTTP 200）

### VI. 权威一致性（显式回答 8 问）
1. KERI 权威表是哪个？ 2. 哪些是派生读模型？ 3. control_states 能否与 kel_current_state 不一致？ 4. 若可以，reconcile 行为？ 5. projection 能否覆盖 KERI truth？ 6. rebuild 是否保留 fork/recovery？ 7. projection 失败于 KEL commit 后？ 8. retry 是否幂等？——任何歧义都是 finding

### VII. 失败注入
- verifier unavailable / DB unavailable during KEL persistence / state sink failure after valid KEL / projection failure after control-state persistence
- 判定：retry？ERROR/BLOCKED？可恢复部分态？静默成功？——**无乐观 fallback**

### VIII. 验证命令（正式命令）
```
go build ./...
go vet ./...
真实 KERI unit/integration 套件
真实事件 E2E 验收测试（-count=1）
real-DB 串行
```

### IX. 证据
```
evidence/current/PRE-CPDL-KERI-02-E1/<ts>/
  environment.txt / wiring-proof.md / fixtures-manifest.json /
  matrix-results.md / command-output.txt / db-before-after.md /
  restart-rebuild.md / failure-injection.md / final-report.md
```
落盘后不改。

### X. VERDICT
- PASS = 11/11 + wiring proof + restart/rebuild + rejected 零未授权 trusted mutation + build/vet/tests + 无未解决 authority 歧义
- 任何 crypto/security 语义未实际 exercise → NOT PASS
- 发现缺陷 → STOP + FAIL + 单独开 KERI-02-RM

## 禁止

- 禁止修代码（验收者身份）
- 禁止 mock verifier / 手造 fixture
- 禁止 hermes-verify-* 脚本
- 禁止并行跑 resetSchema 套件
- 禁止改 CPDL / Operation Lifecycle / 加功能

## 验收命令（任务自审）

按 X 节 VERDICT 判定输出；证据在 evidence/current/PRE-CPDL-KERI-02-E1/<ts>/
