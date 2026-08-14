# CPDL E2/E3 实现（/console/* 产品数据层）

## 变更
- handlers/console.go（新增）:
  - GET /console/vehicles?limit&cursor —— 确定性游标分页（vehicle_id 排序，
    has_more + next_cursor；limit 默认 20 上限 100；禁止一次拉 10,000 行）
  - GET /console/vehicles/{id} —— Vehicle360（vehicle/binding/identity/
    governance_grants/operations_summary 块，各带 authority/freshness；
    无真实 subject→AID 映射时 identity=UNKNOWN/UNAVAILABLE，绝不编造）
  - GET /console/vehicles/{id}/activity —— operation_id 主轴时间线
    （Operation→Evidence 计数）
- router.go: /console 组（Auth + governance:read 权限）——F1 数据客户端唯一入口

## CPDL 边界遵守
- 只 Resolve/Normalize/Aggregate/Project；不制造真值
- 每块 authority/source/freshness 标注
- 映射无法证明 → UNKNOWN（E1 契约）

## 验收
- 分页确定性：2 页无重复无遗漏（测试）
- Vehicle360 块 + authority 标注 + UNKNOWN identity 诚实表达（测试）
- Activity operation_id 主线（测试）
