# E1 验收 harness 变更记录（E1-R2 → R3）

## 1. harness 修复（验收 Agent 允许范围）: itoa 字段 bug

- 文件: apps/cloud-workers-go/internal/keri/e1_acceptance_integration_test.go
- 问题: e1RotWithNext/e1RotNoNext 用共享测试助手 itoa()（g5_recovery_test.go:409，
  只支持 0-3，其余返回 "?"）→ K4 seq=5 事件 s:"?" → 解析层拒绝
  （AUTH_SIGNATURE_INVALID "malformed s: ?" 而非 CONTROL_STALE）
- 修复: "s": strconv.FormatInt(seq, 10)（2 处），新增 strconv import
- 效果: K4 复跑 400 CONTROL_STALE + 零变更 PASS

## 2. K3 语义（沿用 R1 后的正确断言，未放宽）

- (a) tip replay → 必须 200 幂等 no-op（kel_slot_versions/kel_first_seen/current_state 零变化）
- (b) 历史 replay → 拒绝 + 零 trusted-state mutation
- 该严格断言正是 R3 中暴露 durable replay 生产缺陷的机制（见 reproduction-k3-durable-replay.md）

## 3. RM2 生产修复（独立 RM 任务，非验收 Agent 所改）

- 文件: apps/cloud-workers-go/internal/keri/durable.go
- 修复: applyAndPersist 在 apply 前捕获 pre-apply state；精确 replay 跳过 durableCommit
- 详见 tasks/active/PRE-CPDL-KERI-02-RM2.md + evidence/current/PRE-CPDL-KERI-02-RM2/

## 4. 未改动

- KERI 引擎密码学（verify/apply/kelstate/serder）零改动
- Cloud API relay / sink / projection 零改动
- K3/K4 断言语义未放宽
