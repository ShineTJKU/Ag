# Phase-2 最终跨域关系图（D2，代码生成）

## 边状态（FILE:LINE 依据）

| 边 | 状态 | 证据 |
|---|---|---|
| Vehicle ↔ Gateway (Binding) | REAL | vehicle_gateway_bindings；binding 锚定 outbox→chain |
| Subject ↔ AID (KERI) | REAL | kel_*（DurableKELStore, durable.go）；E1 验收 |
| KERI → Derived control state | REAL | VerifiedControlStateSink（sql_store.go:112） |
| control → projection | REAL | GovernanceMaterializer（E1 e1Materialize） |
| Operation ↔ Decision | REAL | TASK-06: operations transitions（operationstate）+ authorization_decisions（up83） |
| Operation ↔ Evidence | REAL（DK/V2X） | TASK-07/08: evidence.operation_id + DK/V2X 证据入链 |
| Evidence ↔ Batch | REAL | evidence_batches（up28/up44），PostEvent → batch 资格 |
| Batch ↔ Anchor | REAL | evidence_anchors / chain_anchors；up79 触发器 |
| Operation ↔ Settlement | REAL（worker 路径） | settlement worker AdvanceOperation（TASK-05 canonical） |
| V2X Candidate → Evidence | **REAL（TASK-08）** | v2x_candidates.evidence_id 回写 |
| DK Online → Operations | **REAL（TASK-06）** | digital_key_requests.operation_id |
| Governance Authorize → grant 持久化 | **NOT_IMPLEMENTED（TASK-09）** | governance_extra.go GRANT-PUB-/GRANT-VEH- 伪造 |
| DK Online → Settlement | PARTIAL | 在线路径无 settlement（后续） |

## 关联键冻结（CPDL 候选）
vehicle_id / gateway_id / subject_id / aid / operation_id / evidence_id / batch_id / tx_hash / settlement_id

## 关键映射（真实来源）
- Vehicle → Subject → AID：binding/identity/governance 真实映射（不靠 ID 猜测）
- operation_id 是 Activity 主线（TASK-05/06 冻结）
