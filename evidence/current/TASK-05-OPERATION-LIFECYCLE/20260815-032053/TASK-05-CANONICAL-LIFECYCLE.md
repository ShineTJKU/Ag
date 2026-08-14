# TASK-05 Canonical Operation Lifecycle（唯一状态机）

## 冻结决策（2026-08-15，基于生产 caller 审计，非照抄）

- 词汇: up83 chk_operations_status_16 的 16 态（RM2-D2 §41）— DB 已具约束，词汇零迁移
- 语义: **单调前移**（Order 内任一更后状态可达），与 legacy P0-1 forward-only 语义一致，
  与 offline_reconcile 现有 "precedes EVIDENCED" 检查一致；扩展词汇 9→16
- 终态: COMPLETED / BLOCKED / FAILED（无出边）
- 幂等: 同态投递 = service 层 no-op（duplicate feedback 不报错）
- 边界: 词汇由 DB CHECK 把关；边由 operationstate 包在 service 层把关
  （MySQL CHECK 无法比较新旧行值）

## 包
packages/canonical/operationstate/operationstate.go
- AllStates() / IsValidState / IsEntry / IsTerminal / CanTransition / ValidateTransition
- 消费方: cloud-api-go operationssvc + cloud-workers-go settlement store（同源）

## 生产路径验证点
1. operationssvc.Create → RECEIVED（修复 REQUESTED 违反 DB CHECK）
2. evidence.go:118 RECEIVED→EVIDENCED（修复旧 canAdvance 拒绝 RECEIVED）
3. settlement worker EVIDENCED→SETTLED→TRANSITIONED→COMPLETED（修复独立 9 态）
4. offline/gateway 直插 RECEIVED 行（不变，词汇一致）
