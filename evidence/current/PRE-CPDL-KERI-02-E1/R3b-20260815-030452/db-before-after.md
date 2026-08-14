# db-before-after（K3 tip replay 修复前后）

## R2（RM2 修复前）— 缺陷复现
BEFORE: KelEvents=2, slot1=[rotDigest], ControlEvents=2, ControlState, Proj
AFTER : KelEvents=2, slot1=[rotDigest, rotDigest]  ← 重复版本行（第二次物理 mutation）
→ K3-DUPLICATE FAIL（e1_acceptance_integration_test.go:447）
根因: durable.go applyAndPersist 无条件 durableCommit；kel_first_seen 唯一键
(aid,fn) fn 自增 → INSERT IGNORE 每次新行新 fn → slot_versions PK (aid,sn,fn)
不冲突 → 追加。详见 reproduction-k3-durable-replay.md

## R3b（RM2 修复后）— 断言全过
K3 (a) tip replay: HTTP 200，快照 DeepEqual（kel_events/slot_versions/
control_events/control_states/projection 零变化）
K3 (b) 历史 replay: HTTP 400 CONTROL_FORKED，快照零变化
