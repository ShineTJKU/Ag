# PRE-CPDL-KERI-02-E1-R3 最终验收报告

## VERDICT: **PASS**（11/11 + 失败注入 3/3 + relay + 回归）

- 验收日期: 2026-08-15
- 验收基线: 95b853f9 + KERI-02-RM2（工作树修复）
- 验收者: team-lead（E1 独立验收轮；仅修改 harness；生产缺陷 → RM2 → E1-R3 重跑）
- 证据目录: evidence/current/PRE-CPDL-KERI-02-E1/R3b-20260815-030452/

## 验收矩阵（11/11）

| 用例 | 结果 |
|------|------|
| K1 VALID INCEPTION | PASS |
| K2 VALID ROTATION | PASS |
| K3 DUPLICATE（tip replay 幂等 no-op + 历史 replay 拒绝零变更） | PASS |
| K4 STALE（seq gap → CONTROL_STALE 零变更） | PASS |
| K5 INVALID SIGNATURE | PASS |
| K6 PRIOR DIGEST MISMATCH | PASS |
| K7 NEXT-COMMITMENT VIOLATION | PASS |
| K8 FORK | PASS |
| K9 VALID RECOVERY（supersede ixn + slot 双版本） | PASS |
| K10 INVALID RECOVERY | PASS |
| K11 RESTART + REBUILD（幂等） | PASS |
| RELAY-WIRE-CONTRACT（扁平 payload fail-closed） | PASS |

## 失败注入（3/3）

| 注入 | 结果 |
|------|------|
| FI-SINK（有效 KEL 后 sink 失败 → 500 诚实失败 + rebuild 收敛） | PASS |
| FI-DB（不可达 → 启动 fail-closed） | PASS |
| FI-PROJECTION（投影表不可用 → 报错 + control_states 完好 + 恢复重建） | PASS |

## 生产接线证明（FILE:LINE，详见 wiring-proof.md）

- Cloud API 无 trusted 直写（api_v2_projection.go grep 零命中；注释:57）
- relay 用 canonical.KeriWireEnvelope 完整转发（packages/canonical/keriwire.go）
- main.go NewVerifierAPIWithSink + sinkFor()（生产接线）
- 有效 KEL commit 先于 projectVerified（api.go verify() 顺序）
- control_events/control_states 仅经 sink 派生；projection 是下游（materializer）
- restart/rebuild 读持久权威状态（K11: GET state sequence=2 + rebuild 幂等）

## E1-R2 → R3 变更记录（详见 harness-changes.md）

1. harness 修复（验收允许）: itoa() 只支持 0-3 → strconv.FormatInt(seq,10)
   （K4 seq=5 事件修复，K4 从 FAIL → PASS）
2. 生产缺陷（E1-R2 发现）: durable replay 二次物理 mutation
   → KERI-02-RM2 修复（applyAndPersist pre-apply replay 检测，跳过 durableCommit）
   → K3 从 FAIL → PASS；全 KERI 引擎回归 ok
3. TEST-INFRA（G10-C 遗留）: g10bPythonAvailable 误判 Go 容器为 Python
   → 守卫探测容器内 python；G9C 正确 skip（非产品缺陷）

## 判定对照（任务卡 §23 PASS 条件）

- 11/11 exercised: ✅
- production wiring = PASS: ✅（wiring-proof.md）
- restart/rebuild = PASS: ✅（K11）
- negative mutation assertions = PASS: ✅（K3-K8/K10 零变更断言全过）
- failure injection = PASS: ✅（3/3）
- build/vet: ✅（cloud-workers + cloud-api）
- 无未解决 authority 歧义: ✅（KEL 权威 / control 派生 / projection 下游已实证）

## 遗留说明（诚实）

- TestRM1RealE2E RM-K1 使用占位 fixture（非真实密码学事件）：真实 verifier
  会在密码学层拒绝 → 走"诚实非200+零变更"分支。真实密码学端到端由 E1 套件
  （verifier 生产 handler + 真实事件 + 真实 MySQL）证明；relay 侧契约由
  TestV2KeriAuthority + RELAY-WIRE-CONTRACT 证明。全 relay 真实事件 E2E
  属于已知 harness 增强点，不阻塞 E1 PASS。
