# TASK: PRE-CPDL-KERI-02-E1-R2 真实 KERI 密码学验收（第二轮）

## 状态

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（用户 2026-08-15 长任务流 A1） |
| implementation_status | N/A（纯验收轮；harness 允许修） |
| validation_status | COMPLETE（R3b 11/11 + FI 3/3 PASS） |
| integration_status | COMPLETE（KERI 套件 + cloud-api 回归 PASS） |
| acceptance_status | **PASS（E1-R3b, 2026-08-15）→ Wave-1 acceptance PENDING（A2）** |

## BASE / PARENT / MODE

- BASE = 95b853f9（用户冻结起点，已验证）
- PARENT = 4d31966b（KERI-R1 修复）+ 95b853f9（RM1 E2E 容错）
- MODE = 独立验收（只读生产代码；仅允许修 E1 test harness）

## 1. Problem / Motivation

RM1 已修复 R1 生产接线缺陷（扁平 relay → 完整 envelope）。E1 首次运行 K3/K4 因
harness 字段/语义问题未完成。R2 需以完整 K1-K11 矩阵独立重跑，不允许拼接证据。

## 2. Repository Truth（FILE:LINE）

- verifier: apps/cloud-workers-go/internal/keri/api.go（NewVerifierAPIWithSink）
- 生产接线: cmd/keri-verifier-go/main.go（sinkFor）
- relay: apps/cloud-api-go/internal/http/handlers/api_v2_projection.go
- 共享契约: packages/canonical/keriwire.go

## 3. Target Invariants

- 同事件重复：tip replay 幂等 no-op（sequence/keys/trusted state 不二次变化，fork 不误触发）；
  历史 replay 拒绝 + 零 mutation
- stale（旧 sequence 事件）：reject → KEL tip/control state/projection 零变化
- rejected case 一律零 trusted-state mutation

## 4. Scope

跑 11/11 + RELAY-WIRE-CONTRACT + 失败注入（verifier unavailable / DB failure /
sink failure / projection failure）+ restart/rebuild + wiring proof（FILE:LINE）。

## 5. Non-Scope

不修生产代码；不改 CPDL/Operation Lifecycle；不加功能；不合并证据。

## 6. Authority Model

kel_* = KERI 权威；control_events/control_states = 派生；governance_subject_projection = 投影。

## 18. Negative Cases

K3/K4/K5/K6/K7/K8/K10 + RELAY-WIRE-CONTRACT + FI。

## 19. Failure Injection

FI-SINK / FI-DB / FI-PROJ（TestE1_FailureInjection）+ RM-K5（verifier unavailable）。

## 20. Restart / Persistence

K11：fresh pool + fresh API over same DB + GET state + RebuildDerivedControlState 幂等。

## 21-22. Evidence / Acceptance Matrix

evidence/current/PRE-CPDL-KERI-02-E1/R2-<ts>/：
environment.txt / wiring-proof.md / harness-changes.md / fixtures-manifest.json /
matrix-results.md / db-before-after.md / restart-rebuild.md / failure-injection.md /
commands.txt / final-report.md

## 23. PASS Conditions

11/11 exercised + production wiring PASS + restart/rebuild PASS + 负向 mutation 断言 PASS
+ failure injection PASS + build/vet PASS。

## 24. FAIL Conditions

任何生产缺陷 → FAIL → 开 KERI-02-RM2，不拼接。

## 25. BLOCKED Conditions

真实依赖不可用（DB/verifier 起不来）且无法自恢复。

## 26-29. Changed Paths / Commands / Evidence / Gaps

见 evidence/current/PRE-CPDL-KERI-02-E1/R2-<ts>/。

## 30. Final Verdict

PASS — E1-R3b（11/11 + 失败注入 3/3 + 回归）。证据:
evidence/current/PRE-CPDL-KERI-02-E1/R3b-20260815-030452/
