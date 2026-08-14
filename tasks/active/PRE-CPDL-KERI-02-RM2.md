# TASK: PRE-CPDL-KERI-02-RM2 — Durable KEL replay 幂等修复

## 状态

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（E1-R2 验收 FAIL → 依用户长任务流规则开 RM） |
| implementation_status | COMPLETE（2026-08-15, applyAndPersist replay 检测） |
| validation_status | COMPLETE（build/vet 0；KERI 全套件 ok） |
| integration_status | COMPLETE（cloud-api 回归 PASS） |
| acceptance_status | **PASS（E1-R3b 独立验收 11/11 + FI 3/3）** |

## BASE / PARENT / MODE

- BASE = 95b853f9（E1-R2 验收基线）
- PARENT = 95b853f9
- MODE = RM 实现（只修 E1-R2 复现的缺陷；不得顺带改其它）

## 1. Problem

同事件重复提交（tip replay）时，DurableKELStore 在持久化层产生第二次物理
mutation：kel_first_seen 每次 INSERT IGNORE 都插新行（fn 自增，唯一键是
(aid,fn) 而非 (aid,digest)），kel_slot_versions 追加同 digest 重复版本行，
kel_current_state.revision 递增。违反 K3 幂等不变量，KEL 日志无限增长。

## 2. Reproduction（FILE:LINE）

- durable.go:297 applyAndPersist 无条件 durableCommit（内存 Apply* 已幂等早退）
- durable.go:51 UNIQUE KEY uk_kfs_aid_fn (aid, fn) —— 去重逻辑失效根因
- durable.go:140 first_seen INSERT IGNORE（affected==0 查回 fn 分支永不触发）
- durable.go:162 slot_versions INSERT IGNORE（新 fn → 不冲突 → 追加）
- durable.go:178 revision+1
- 复现输出：evidence/current/PRE-CPDL-KERI-02-E1/R2-20260815-030006/matrix-output.txt
- 失败断言：e1_acceptance_integration_test.go:447

## 3. Target Invariants

- tip replay（同 aid,seq,digest）→ 200 幂等 no-op：kel_* 零行变化、零 revision 递增、
  control_events/control_states/projection 零变化。
- 新事件（seq 推进）行为完全不变；recovery supersede（K9）语义不变。
- sink 失败后的重试（FI-SINK self-heal）仍收敛：KEL 已提交 → 重试跳过重复持久化
  但 projectVerified 幂等补齐派生状态。

## 4. Scope

- apps/cloud-workers-go/internal/keri/durable.go（applyAndPersist replay 检测；
  如需则 first_seen 唯一键 + EnsureSchema 幂等迁移）
- 相应单测/集成测试（durable replay 零副作用断言）

## 5. Non-Scope

- 不碰 Cloud API relay、sink、projection、KERI 密码学、CPDL、Operation Lifecycle
- 不改 E1 harness 的断言语义（harness 已修 itoa，K3 断言保持严格）

## 18-20. 测试

- E1 K3(a) tip replay 零 mutation 必须 PASS（回归）
- E1 K1/K2/K4-K11 + FI 全矩阵回归（E1-R3 完整重跑）
- RebuildDerivedControlState 幂等回归
- 真实 relay E2E（TestRM1RealE2E）+ TestV2KeriAuthority 回归

## 21-30. 证据与判定

- 证据：evidence/current/PRE-CPDL-KERI-02-RM2/<ts>/
- PASS = 修复仅限本缺陷范围 + E1-R3 11/11 + 失败注入 + 回归全 PASS
- FAIL = 修复引入回归 / 未达不变量
- RM 上限 2 轮；E1-R3 由独立验收执行，禁止 RM 自我宣布 E1 PASS
