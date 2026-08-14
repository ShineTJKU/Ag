# Wave-1 权威源地图（Wave1_Authority_Map）

每个产品真值域的权威源（authority）与派生读模型。BROKEN 已清零；PARTIAL 链的
authority 明确标注待修复项。

| 域 | AUTHORITY（唯一） | DERIVED READ MODEL | 状态 |
|---|---|---|---|
| KERI 身份/控制状态 | kel_*（DurableKELStore, durable.go） | control_events/control_states（sink 派生）→ governance_subject_projection（materializer 折叠） | ✅ CLOSED（E1 实证） |
| DK 在线授权 | digital_key_authorizations + keygrantsvc | ops requests/grants 读回 API | PARTIAL（evidence 直插债 TASK-07） |
| DK 离线租赁 | offline_dk_leases（reconcile 闭环） | 读回 API 缺失 | PARTIAL |
| DK 状态聚合 | digital_key_grants/authorizations/offline leases | /digital-key/status（错误寄生 ota_key_grants） | 🔴 错误真值 → TASK-10 |
| OTA Release | ota_releases | list/get API | CLOSED（upload 无 evidence 债） |
| OTA Campaign/Install | ota_campaigns/tasks + evidence | ops-detail/tasks API | CLOSED |
| V2X Candidate | v2x_candidates | ops candidates API；evidence/anchor 回写缺失 | PARTIAL（TASK-08） |
| V2X Reputation | reputation_events（不可变链） | reputation API | CLOSED |
| Reputation/Governance 变更 | reputation_events + checkpoints | reputation-events API | CLOSED |
| Evidence | evidence_events（PostEvent 入链） | batches/anchors/merkle-proof | CLOSED（DK 直插路径除外 → TASK-07） |
| Evidence Anchor | evidence_anchors/chain_anchors | anchor 读回 | CLOSED（双账本债） |
| Settlement | settlement_record（up79 触发器强约束） | 读回 API 缺失 | CLOSED（canAdvance 双轨 → TASK-05） |
| Operations Ledger | operations（up77） | GET /operations + v2 audit-bundle | PARTIAL（DK 在线不建行 → TASK-06） |
| Operator Audit | operator_audit_logs（actor 恒填充） | unified/aud-status | 接近 CLOSED（离线双路径债） |
| Governance Registry | governance_entities + authorizations | entities/authorizations API | PARTIAL（Authorize* 零持久化 → TASK-09） |
| Blockchain Registry | 链上合约（15 合约部署, RM2-DEPLOY15） | trust-view/registry | CLOSED（governance 授权链路待 TASK-09） |

## Authority 规则（Wave-1 冻结）
1. KERI 真值只能来自已验收 KEL 链（B CLOSED）
2. control_states 是派生读模型，不得反向写 KEL
3. projection 是下游折叠，不得覆盖 authority
4. SETTLED 只能建立在真实 ANCHORED evidence 上（up79 触发器）
5. /digital-key/status 不得继续冒充 DK 真值（TASK-10）
6. 新状态必须声明 producer/consumer/transition/read-back（治理规则 19）
