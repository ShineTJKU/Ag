# TASK-06 验收（ACCEPTANCE）

## VERDICT: PASS

## 用户验收对照

| 要求 | 结果 | 证据 |
|---|---|---|
| operation_id → decision | PASS | DK: RECEIVED→AUTHORIZING→AUTHORIZED/DENIED（TestOpThread_DKOnline） |
| operation_id → evidence | PARTIAL（TASK-07 归一后完整） | operationssvc evidence.go:118 已支持 operation_id→EVIDENCED；DK 直插证据路径 TASK-07 归一 |
| operation_id → settlement (where applicable) | 未适用（DK 在线无 settlement；worker 路径已由 TASK-05 覆盖） | — |
| evidence_id → operation_id | TASK-07 范围内 | — |
| restart 后仍一致 | PASS | fresh pool 读回 EXECUTED + request.operation_id |
| DK CreateRequest→create op→持久化 | PASS | digital_key_requests.operation_id 落库 + operations 行 RECEIVED |
| Decide 复用同 operation | PASS | 同 opID → AUTHORIZED/DENIED |
| Grant 同 operation | PASS | 同 opID → EXECUTING→EXECUTED |
| V2X final decision 建 op（support vote 不建） | PASS | MARK_TRUSTED → candidate.operation_id + op EXECUTED；仅 final decision |
| Governance Authorize/Revoke 进 operation 主线 | PASS（实现） | 响应带 operation_id；operations 行创建 |
| KERI administrative Recovery | **NOT IMPLEMENTED（债务）** | 无 Cloud API 治理 recovery 门面（verifier 直连）；需新 facade，已记录 |

## 测试
- TestOpThread_DKOnline_OneOperationPerRequest PASS（create/decide/grant/restart/reject）
- TestOpThread_V2XFinalDecisionBindsOperation PASS
- 回归: TestDKControlWiringHTTP / TestV2XConfirmWiringHTTP / TestDKIssueWiringHTTP /
  TestReconcileOfflineDKHTTP / TestAPIV2Projection / TestRBACPermission /
  TestV2KeriAuthority / TestV2SecurityBoundary 全 PASS
- 双模块 build/vet 0

## 债务（诚实）
1. KERI administrative Recovery 未线程化（需 Cloud API facade）
2. DK evidence 的 operation_id 关联待 TASK-07（EvidenceWriter）
3. Governance grant 持久化待 TASK-09（operation 线程化已先行）
