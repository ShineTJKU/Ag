# TASK-06 实现记录

## 变更
| 文件 | 变更 |
|---|---|
| migrations/up101.go（新增） | digital_key_requests.operation_id + v2x_candidates.operation_id + 索引 |
| digitalkeyopssvc/service.go | CreateRequestInput.OperationID + INSERT/GetRequestDetail 线程化 + RequestDetail.OperationID |
| handlers/digital_key_ops.go | Create: uuid op + OperationSvc.Create + 传递；Decide: AUTHORIZING→AUTHORIZED/DENIED；Grant: EXECUTING→EXECUTED；Revoke: 新 op |
| handlers/v2x_ops.go | MARK_TRUSTED/MARK_REJECTED: v2xFinalDecisionOperation（复用/创建+持久化）→ outcome→EXECUTED；support vote 不建 op |
| handlers/governance.go / governance_extra.go | AuthorizePublisher/Vehicle + RevokeEntity/RevokeAuthorization 创建 op + 响应带 operation_id |

## 语义
- Operation → Decision → Mutation → Audit → Evidence（用户目标链）
- DK: RECEIVED→AUTHORIZING→AUTHORIZED(或 DENIED)→EXECUTING→EXECUTED
- V2X: RECEIVED→AUTHORIZING→AUTHORIZED/DENIED→EXECUTED（仅 final decision）
- Governance: RECEIVED（TASK-09 接 grant 持久化后继续推进）

## 债务（诚实）
- KERI administrative Recovery 无 Cloud API 门面 → 无法线程化（需新 facade，后续）
- DK evidence 路径的 operation_id 关联待 TASK-07 归一（EvidenceWriter 接口）
