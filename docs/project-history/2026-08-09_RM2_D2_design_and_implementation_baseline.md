# AegisTrust RM2 详细设计与实施基线
## Design Closure / Continuous Control / Multi-Domain Governance / Production Feedback

> 版本：RM2-D2 | 性质：受控开发基线 | 来源：甲方验收负责人 2026-08-09 提供
> 落盘：2026-08-09 17:xx (+08:00) | HEAD=2c2f6b9
> 目标：将后期设计收敛后的 AegisTrust 从"Evidence/Anchor/Settlement 中段真实，但前后治理链不完整"的状态，
> 推进到可独立证明的生产级多域可信治理闭环。

---

# 1. RM2 最终必须实现什么

RM2 完成以后，系统必须能够真实运行下面这条链，而不是只存在类、接口或测试：

```text
Control Identity / Key State
        │
        ▼
Identity
        │
        ▼
Binding
        │
        ▼
Legitimacy / Eligibility
        │
        ▼
CapabilityEpoch
        │
        ▼
Trust State
        │
        ▼
Contextual Risk
        │
        ▼
TypedAuthorization
        │
        ▼
Execution
        │
        ▼
Evidence
        │
        ▼
Merkle Batch
        │
        ▼
4-Validator QBFT Anchor
        │
        ▼
Settlement
        │
        ▼
Transition
        │
        ├── Key State
        ├── Binding
        ├── Eligibility
        ├── CapabilityEpoch
        ├── Trust
        └── Digital-Key Lease
                │
                ▼
        NEXT AUTHORIZATION
```

闭环的最终证明不是：

```text
tx_hash 存在
```

也不是：

```text
Settlement 表有一行
```

而必须是：

```text
Operation #100
→ 产生安全事实
→ Settlement
→ Transition 修改权威状态
→ Operation #101
→ TypedAuthorization 读取新状态
→ 得到预期不同的 Decision
```

# 2. RM2 不允许再出现的"伪完成"

以下全部禁止标 CLOSED：

### 情况 A
struct 已定义 / unit test PASS / production caller = NONE → `IMPLEMENTED_NOT_WIRED`

### 情况 B
E2E test → internal orchestrator 完整跑通，但正式 HTTP/worker 不可达 → `TEST_ONLY`

### 情况 C
测试脚本 `UPDATE digital_key_lease SET status='FROZEN';` 然后下一请求 DENY → 不得称 `Settlement Feedback PASS`

### 情况 D
业务写 CapabilityEpoch=SUSPENDED 但下一次授权根本不读 → 不得称 `Capability Governance CLOSED`

### 情况 E
区块链有记录但链上事实没有参与下一次决策 → 不得称 `Blockchain Governance CLOSED`

# 3. RM2 系统分层

## Layer A — Control Plane
谁现在真正控制这个身份？对象：ControlIdentity / KERI AID / KEL / KeyState / KeyStateCheckpoint / ControlStatus

## Layer B — Governance Authority Plane
即使你控制身份，你现在有没有资格和业务权能？对象：Identity / Binding / Eligibility / CapabilityEpoch / TrustState / RiskSnapshot / Policy

## Layer C — Typed Authorization Plane
针对这个具体动作，现在到底允许不允许？对象：TypedAuthorizationRequest / TypedAuthorizationDecision / EffectiveAuthoritySnapshot

## Layer D — Business Execution Plane
OTA / Digital Key / V2X

## Layer E — Evidence / Settlement Plane
Evidence / Merkle / Anchor / Settlement

## Layer F — Feedback Plane
Transition → next authority state

# 4. 推荐仓库结构（见正文 §4：先现有路径实现，ADR 决定重构，不整体搬文件）

# 5. 权威状态必须先定死（AUTHORITY_MODEL.md）
| State | Authority | Persistence | Projection |
|---|---|---|---|
| KERI Control State | verified KEL | KERI store/control_state | MySQL snapshot |
| Identity | Governance service | MySQL + governance evidence | Console read model |
| Binding | Governance authority | MySQL versioned binding | Projection |
| Eligibility | Governance authority | MySQL versioned profile | Projection |
| Capability | Capability authority | MySQL epoch | Projection |
| Trust | Trust authority | versioned trust state | Projection |
| Context Risk | Runtime calculated | immutable snapshot | optional projection |
| Evidence | Evidence DB | MySQL | — |
| Anchor | Besu final state | Besu + receipt record | MySQL |
| Settlement | Settlement authority | MySQL append-only | Projection |
| Transition | Transition authority | versioned authoritative state | Projection |

Besu ≠ 所有业务状态的在线数据库。Projection 永远不是 Authority。

# 6. Continuous Key Control（KERI 路径：INCEPTION/ROTATION/INTERACTION/RECOVERY/FORK DETECTION/CURRENT KEY STATE）
```go
type ControlStatePort interface {
    Resolve(ctx context.Context, subjectID string) (ControlState, error)
    VerifyEvent(ctx context.Context, event ControlEvent) (VerifiedControlEvent, error)
}
```

# 7. KERI Verifier 服务（services/keri-verifier — RM2-ADR-001 DECISION-02：OPTION A = keripy）
RM2 正式选择 **OPTION A**：Python + keripy 独立 verifier 服务，Go 主系统通过稳定接口消费 VerifiedControlState。

keripy 只负责: KEL 验证 / inception / rotation 语义 / key-state 解析 / next commitment 验证 / fork 检测 / recovery 验证
Go 负责: Identity / Binding / Eligibility / Capability / Trust / Risk / TypedAuthorization / Evidence / Settlement / Transition / OTA/DK/V2X governance

硬规则: **KERI VALID ≠ BUSINESS ALLOW**。任何硬门禁失败不能被 KERI 有效覆盖。
RM2-G2 必须含: `KERI ACTIVE + Eligibility REVOKED → DENY`；`KERI FORKED + 其余全绿 + Trust 100 → FREEZE`。
Native Go KERI 明确 OUT OF SCOPE for RM2（Future B2 需与 keripy differential conformance 后才可替换）。

API1 POST /v1/events/verify | API2 GET /v1/aids/{aid}/state | API3 POST /v1/aids/{aid}/recover

# 8. KERI 与 Gateway 业务签名不混为一套
KERI Control Identity → authorizes/binds → Gateway Operation Key (P-256) → OTA/DK/V2X/Evidence signatures
业务授权 = Operation signature valid AND Operation key binding current AND Control identity healthy

# 9. ControlState 数据模型（control_states）
subject_id PK / aid / sequence_number / latest_event_digest / previous_event_digest / current_key_digest /
next_key_commitment / witness_state_digest / status / verified_at / verification_source / version / timestamps
status: ACTIVE / ROTATING / DISPUTED / FORKED / RECOVERY_REQUIRED / REVOKED / CLOSED
索引: UNIQUE(aid) / INDEX(status) / INDEX(sequence_number)

# 10. Control Event 历史（control_events，append-only）
UNIQUE(aid, sequence_number, event_digest)；same aid+seq 不同 digest → CONTROL_FORK + status=FORKED

# 11. KeyStateCheckpoint（key_state_checkpoints）
checkpoint_id BINARY(32) / subject_id / aid / sequence_number / event_digest / previous_event_digest /
current_control_key_hash / next_control_key_commitment / identity_epoch / approval_evidence_root /
policy_version / state_digest / status / chain_id / tx_hash / block_number / timestamps
status: PROPOSED / VERIFIED / FINALIZED / DISPUTED / SUPERSEDED

# 12. KeyStateCheckpoint state_digest（canonical SHA256，统一 canonical encoding）

# 13. KeyStateCheckpoint 合约（KeyStateCheckpointRegistry）
链上只保存 checkpointId/subjectHash/sequenceNumber/stateDigest/evidenceRoot/policyVersionHash/status
事件: CheckpointProposed / CheckpointFinalized / CheckpointDisputed / CheckpointSuperseded。完整 KEL 不上链。

# 14. 控制状态授权规则
TypedAuthorization 必须执行 ControlState.ACTIVE 才正常继续；FORKED/DISPUTED/RECOVERY_REQUIRED 默认 FREEZE。

# 15. Eligibility / Legitimacy 统一服务
```go
type EligibilityPort interface {
    Resolve(ctx context.Context, subject Subject, domain Domain) (EligibilityProfile, error)
}
```

# 16. EligibilityProfile（eligibility_profiles）
profile_id / subject_id / subject_type / domain / status / valid_from / valid_until / restriction_set_json /
reason_codes_json / policy_version / source_evidence_root / version / previous_digest / profile_digest / timestamps
status: ACTIVE / RESTRICTED / PROBATION / SUSPENDED / REVOKED / EXPIRED

# 17. Eligibility 与 Identity 区分（Supplier Identity ACTIVE 但 OTA Eligibility REVOKED → DENY）

# 18. Binding 模型（bindings，统一）
binding_id / binding_type / subject_a_type/id / subject_b_type/id / status / epoch / valid_from / valid_until /
source / policy_version / previous_binding_digest / binding_digest / timestamps
类型: VEHICLE_GATEWAY / VEHICLE_OWNER / VEHICLE_DEVICE / IDENTITY_OPERATION_KEY / SUPPLIER_RELEASE / RELEASE_TARGET_ECU / PSEUDONYM_VEHICLE

# 19. CapabilityEpoch（生产化 — RM2-ADR-001 DECISION-01：版本化 + 当前头指针）
采用 **历史记录 + 当前头指针** 双表模型（ADR-001 冻结）：

```sql
capability_epoch_records
  UNIQUE(subject_id, domain, capability_type, epoch)   -- 历史行不可覆盖
capability_heads
  UNIQUE(subject_id, domain, capability_type)          -- 当前头指针
  (subject_id/domain/capability_type/current_epoch/current_status/current_record_id/updated_at)
```

字段（records）: subject_id / domain / capability_type / epoch / status / scope_json / valid_from /
valid_until / source_settlement_id / policy_version / created_at / updated_at
status: ACTIVE / RESTRICTED / SUSPENDED / REVOKED / EXPIRED

Transition 原子执行: BEGIN → SELECT capability_heads FOR UPDATE → expected_previous_epoch CAS（§92）→
INSERT records(epoch=N+1) → UPDATE heads → INSERT transition_record → COMMIT

不可变约束: UNIQUE(source_settlement_id, subject_id, domain, capability_type) —— 一个 Settlement
对同一 capability 只能产生一次 transition；重复消费 → ALREADY_APPLIED（不得 epoch 18→19）

禁止: 仅覆盖 UPDATE 保存当前状态 / 改写历史 epoch / 重复 Settlement 推进两次

# 20. Capability Port
```go
type CapabilityPort interface {
    Resolve(ctx, subject, capability, resource) (CapabilityState, error)
}
```
任何 OTA/DK/V2X 正式授权都必须调用它。不能 OTA 查一个表、DK 判断 lease、V2X 不看 capability。

# 21. Trust 模型（trust_states）
subject_id / domain / epoch / score / level / status / evidence_root / source_settlement_id / policy_version / updated_at
domain: GLOBAL / OTA / DIGITAL_KEY / V2X / GATEWAY

# 22. Trust 不是 Authorization（Trust=100 Capability=REVOKED → DENY_CAPABILITY_REVOKED）

# 23. ContextualRisk（RiskPort.Evaluate）

# 24. RiskSnapshot（risk_snapshots，append-only）
risk_snapshot_id / operation_id / domain / action_type / score / level / factors_json / restrictions_json /
observed_at / expires_at / policy_version / snapshot_digest
level: LOW / MEDIUM / HIGH / CRITICAL

# 25. Risk 不使用万能公式（OTA/DK/V2X RiskPolicy 共享引擎框架，不共享业务语义）

# 26. OTA Risk Input: vehicle state/battery/preconditions/Gateway trust/release risk/recent settlement/control state
# 27. DK Risk Input: device trust/binding age/offline duration/recent replay/location/context/failed attempts
# 28. V2X Risk Input: sender trust/message rate/observation conflict/candidate confidence/position/time/allocation state

# 29. TypedAuthorizationRequest（RM2 核心协议对象）
OperationID [32]byte / ActionType / Actor / Resource / Target / Envelope SignedOperationEnvelope / RequestedAt
不要求 caller 自填 Trust/Capability——由 AuthorityRuntime 解析。

# 30. ActionType
OTA_RELEASE_PROPOSE / OTA_RELEASE_APPROVE / OTA_PERMIT_ISSUE / OTA_GATEWAY_ACCEPT / OTA_FIRST_IRREVERSIBLE_STEP / OTA_KEY_GRANT
DK_ISSUE / DK_UNLOCK / DK_CONTROL / DK_OFFLINE_USE / DK_RECONCILE
V2X_ALLOCATE / V2X_PUBLISH / V2X_CONFIRM / V2X_REPUTATION_TRANSITION

# 31. TypedAuthorizationDecision
decision_id / operation_id / action_type / decision / reason_codes[] / restrictions[] / control_state_ref /
identity_ref / binding_refs[] / eligibility_ref / capability_ref / trust_ref / risk_ref / policy_version /
authority_snapshot_digest / created_at
Decision: ALLOW / ALLOW_RESTRICTED / DENY / FREEZE / BLOCKED

# 32. ReasonCode 标准化
AUTH_SIGNATURE_INVALID / AUTH_NONCE_REPLAY / CONTROL_FORKED / CONTROL_STALE / IDENTITY_REVOKED /
BINDING_INVALID / BINDING_STALE / ELIGIBILITY_REVOKED / CAPABILITY_SUSPENDED / CAPABILITY_EPOCH_STALE /
TRUST_BELOW_POLICY / RISK_TOO_HIGH / POLICY_DENY / DEPENDENCY_UNAVAILABLE

# 33. AuthorityRuntime 新核心
```go
type AuthorityRuntime struct {
    Control/Identity/Binding/Eligibility/Capability/Trust/Risk/Policy ports + DecisionStore
}
```

# 34. AuthorizeTyped() 真正执行顺序
1 Envelope/signature/replay → 2 Continuous control → 3 Identity → 4 Binding → 5 Eligibility →
6 Capability → 7 Trust → 8 Contextual risk → 9 Typed policy → 10 snapshot → 11 persist decision

# 35. 不允许 Hard Failure 被后面覆盖（CONTROL/IDENTITY/BINDING/ELIGIBILITY/CAPABILITY 硬门禁；Trust/Risk 不反向覆盖）

# 36. EffectiveAuthoritySnapshot（authority_snapshots）
snapshot_id / operation_id / control_digest / identity_digest / binding_root / eligibility_digest /
capability_digest / trust_digest / risk_digest / policy_version / decision / reason_root / snapshot_digest / created_at

# 37. SignedOperationEnvelope RM2（protocol_version/operation_id/actor_identity_id/operation_key_id/vehicle_id/
gateway_id/action_type/resource_id/issued_at/expires_at/nonce/key_state_sequence/capability_epoch/payload_digest/
signature_algorithm/signature）

# 38. Envelope Canonicalization（统一 canonical CBOR；签名覆盖全部字段除 signature）

# 39. operation_id 统一 32-byte，生成点在 HTTP ingress 或首个 trusted non-HTTP ingress，worker 不得重生成

# 40. Operation 表扩展（operation_id/domain/action_type/actor_id/resource_id/status/authorization_decision_id/
authority_snapshot_id/execution_result_ref/evidence_root/anchor_tx_hash/settlement_id/transition_id/timestamps）

# 41. Operation 状态
RECEIVED / AUTHORIZING / AUTHORIZED / DENIED / EXECUTING / EXECUTED / EVIDENCED / ANCHOR_PENDING / ANCHORED /
SETTLEMENT_PENDING / SETTLED / TRANSITION_PENDING / TRANSITIONED / COMPLETED / BLOCKED / FAILED

# 42. Settlement Feedback Worker（继续使用公共 daemon，内部 domain adapter）

# 43. Anchor → Settlement 事件（anchor_receipt + outbox_event 同 DB transaction；event_type=ANCHOR_FINALIZED）

# 44. Settlement Worker 处理顺序（Claim→Load Op→Load Evidence→独立 Anchor 验证→Domain Policy→Build→Persist→
TransitionRequirements→Apply Transition→Write Transition Evidence→Mark TRANSITIONED→ACK）

# 45. Settlement 重新验链（receipt.status/block>0/chain_id/contract/event/root/QBFT finality；任一失败 SETTLEMENT_BLOCKED）

# 46. Settlement 表（settlements）
settlement_id / operation_id / domain / settlement_type / authorization_snapshot_digest / execution_result_digest /
evidence_root / chain_id / contract_address / tx_hash / block_number / decision / reason_codes_json /
transition_root / policy_version / created_at

# 47. TransitionRequirement（transition_requirements）
requirement_id / settlement_id / target_subject / target_domain / transition_type / expected_previous_epoch /
payload_json / status / timestamps
类型: SUSPEND_CAPABILITY / RESTORE_CAPABILITY / FREEZE_DK_LEASE / REVOKE_DK_LEASE / LOWER_TRUST / RESTORE_TRUST /
SUSPEND_ELIGIBILITY / RESTORE_ELIGIBILITY / REQUIRE_KEY_ROTATION / MARK_CONTROL_DISPUTED / ROTATE_V2X_ALLOCATION

# 48. Transition 幂等性（UNIQUE(settlement_id, target_domain, transition_type)；重复 delivery ALREADY_APPLIED）

# 49. OTA RM2 全模型（Supplier→Release Proposal→OEM Approval→Target Vehicle/ECU→Pre-State→Permit→
Gateway Accept Recheck→Key Grant→Download/Verify→First Irreversible Step Recheck→Install→Result→Evidence→
Anchor→Settlement→Capability/Eligibility Feedback）

# 50. ota_suppliers（supplier_id/identity_id/status/eligibility_profile_id/organization_digest/created_at）
# 51. ota_release_approvals（approval_id/release_id/oem_identity_id/approver_identity_id/decision/release_digest/
policy_version/signed_at/signature）；仅 APPROVED 可进 Permit
# 52. ota_release_targets（target_id/release_id/vehicle_id/ecu_id/hardware_profile/software_from/to/
compatibility_digest/status）
# 53. ota_pre_state_snapshots（snapshot_id/operation_id/vehicle_id/gateway_id/ecu_id/battery/motion/current_sw/
security_state_digest/observed_at/expires_at）
# 54. ota_permits（permit_id/operation_id/supplier_id/release_id/approval_id/vehicle_id/gateway_id/ecu_id/
pre_state_snapshot_id/capability_epoch/eligibility_version/authority_snapshot_id/issued_at/expires_at/status/permit_digest）

# 55. OTA 三次 Gate（Gate A Permit issuance / Gate B Gateway Accept→RecheckOnAccept / Gate C First irreversible
step→VerifyPreFirstIrreversibleStep；不能三次都用旧 AuthorizationDecision）

# 56. OTA Attack Case（T0 permit / T1 capability revoked / T2 accept → DENY；T0/T1 accept passed / T2 revoked /
T3 first step → DENY）

# 57. OTA Feedback E2E（INSTALL_INTEGRITY_FAILURE→Evidence→Anchor→Settlement→SUSPEND_CAPABILITY→epoch 42→43→
next OTA_KEY_GRANT→DENY；无手工 SQL）

# 58. Digital Key 在线模型（Owner→Device Binding→Eligibility→Capability→Lease→TypedAuthorization→Gateway→
Action→Evidence→Settlement→Lease/Binding/Capability Transition）

# 59. digital_key_leases（lease_id/vehicle_id/owner_id/device_id/gateway_id/capability_epoch/allowed_actions/status/
valid_from/valid_until/max_uses/remaining_uses/offline_allowed/authority_checkpoint_ref/issued_at）
status: ACTIVE / FROZEN / REVOKED / EXPIRED / EXHAUSTED

# 60. 离线 DK 边界（time/uses/actions/vehicle/device/gateway/authority checkpoint 受限）

# 61. dk_use_slots（lease_id/slot_index/action_scope/valid_from/valid_until/slot_commitment/status）
status: UNUSED / CONSUMED / RECONCILED / INVALID

# 62. Gateway 端离线状态（lease digest/authority checkpoint/highest consumed slot/counter/revocation epoch snapshot）

# 63. Offline request 绑定（lease_id/slot_index/device_id/vehicle_id/gateway_id/action/nonce/counter/
authority_checkpoint/payload_digest/signature）

# 64. Replay 防护（same slot replay / lower slot rollback / same counter-diff payload / expired lease /
wrong device / wrong gateway / checkpoint mismatch → DENY）

# 65. 双回执（DeviceReceipt + GatewayReceipt；重联 reconciliation worker 比较；冲突 DISPUTED 不自动 SETTLED_SUCCESS）

# 66. DK Settlement Feedback（Repeated replay→Evidence→Settlement→FREEZE_DK_LEASE→ACTIVE→FROZEN→next unlock→DENY；
不能测试脚本 UPDATE）

# 67. V2X 身份分离（Vehicle/Gateway/Pseudonym/Transport Submitter/Message Originator；sender_id==vehicle_id
可继续 LEGACY_PROFILE，新 RM2 profile 不这么设计）

# 68. v2x_allocations（allocation_id/vehicle_id/pseudonym_id/epoch/valid_from/valid_until/counter_floor/
counter_ceiling/message_quota/capability_epoch/trust_epoch/status）

# 69. 广播消息（pseudonym_id/allocation_epoch/counter/timestamp/location/message_type/payload_digest/signature；
默认不放长期 vehicle_id）

# 70. V2X Ingress（HTTPAdapter/ReplayAdapter/FuturePC5Adapter → CanonicalV2XIngressMessage）

# 71. Candidate Pool（v2x_candidates + v2x_candidate_observations；单源/多源明确区分）

# 72. V2X Trust Decision（source count/weighted confidence/trust/message consistency/location/time/rate）
状态: OBSERVED / MONITORING / CONFIRMED / DISPUTED / REJECTED；单源 MONITORING 不能为全绿改 CONFIRMED

# 73. V2X Settlement（domain=V2X；malicious legitimate sender→Evidence→Anchor→V2X Settlement→LOWER_TRUST→
TrustEpoch N→N+1→next evaluation weight lower）

# 74. 有界跨域传播（risk_propagation_rules：rule_id/source_domain/source_event/target_domain/effect/threshold/
ttl/required_settlement_type/policy_version/status）

# 75. 传播不直接修改状态（Settlement→Propagation Engine→TransitionRequirement→TransitionCoordinator）

# 76. 默认传播矩阵（Gateway control fork→OTA/DK/V2X new allocation FREEZE；Device compromise→DK only；
V2X malicious→V2X trust only）

# 77. Projection 正式部署（docker compose 正式 service）

# 78. governance_subject_projection（READ MODEL ONLY）
subject_id/control_status/identity_status/binding_epoch/eligibility_status/ota|dk|v2x_capability_epoch/
ota|dk|v2x_trust/latest_settlement_id/updated_block/updated_at

# 79. API v2（不破坏 v1；新增 /api/v2/*）
# 80. Control APIs：POST /api/v2/control/events | GET /api/v2/control/subjects/{id} | GET /api/v2/control/aids/{aid}
# 81. Checkpoint APIs：GET /api/v2/key-state-checkpoints/{id} | GET /api/v2/subjects/{id}/key-state-checkpoint
# 82. Governance APIs：GET /api/v2/subjects/{id}/eligibility|capabilities|trust|governance
# 83. Authorization API：POST /api/v2/authorizations/evaluate（调试/运营）；业务服务内部调用 AuthorityRuntime
# 84. Operation API：GET /api/v2/operations/{operation_id}（operation/authorization/execution/evidence/anchor/settlement/transition）
# 85. AuditBundle：GET /api/v2/operations/{operation_id}/audit-bundle（WHO/KEY/BINDING/CAPABILITY/ELIGIBILITY/TRUST/RISK/POLICY/WHY/EXECUTED/EVIDENCE/FINALITY/SETTLEMENT/TRANSITION）

# 86. UI：统一 Entity Panorama（CONTROL/IDENTITY/BINDINGS/ELIGIBILITY/CAPABILITY/TRUST/RISK/RECENT AUTH/SETTLEMENT/TRANSITION）
# 87. UI 真值颜色必须来自状态（FINALIZED/PENDING/DISPUTED/BLOCKED/NOT_IMPLEMENTED；不得 UI 猜 tx_hash→green）

# 88. RM2-00A 安全前置（默认 JWT secret/默认 OTA wrapping secret/默认管理员密码必须先解决）

# 89. Chain Identity（所有服务启动校验 chain_id/genesis_hash/contract runtime code hash；错误 readiness=false 不能 warning 继续）

# 90. KERI verifier 不可用时 BLOCKED（不得 fallback cached valid forever；可配短 TTL，超 TTL BLOCKED）

# 91. MySQL 事务（Transition apply：BEGIN→SELECT FOR UPDATE→validate expected epoch→apply N→N+1→insert transition→
insert outbox/evidence→COMMIT）

# 92. CAS / Epoch（expected_epoch=17 实际 18 → CONFLICT 不能直接 19）

# 93. Crash Safety（DB state changed→worker dies before ACK→重新消费不得再次改变 epoch）

# 94. Redis 语义（producer/stream/consumer group/message ID/ACK point/retry/dead letter/dedupe key 明确）

# 95. RM2 Migration 策略（开工先读 migration registry 找当前最大编号→从下一号开始；按域拆 M1 control state /
M2 checkpoint / M3 eligibility / M4 authorization snapshots / M5 risk / M6 transition / M7 OTA governance /
M8 DK offline / M9 V2X allocation / M10 propagation；不要一个 migration 建 40 张表）

# 96. 工作包拆分
RM2-00A Security prerequisites（JWT/Secrets/Chain identity）
RM2-00B Controlled design baseline（AUTHORITY_MODEL/PROTOCOL/STATE MACHINES/RTM）
RM2-01A KERI verifier service skeleton | 01B Inception/Rotation/Recovery/Fork validation | 01C Go ControlState adapter
RM2-02A ControlState DB | 02B KeyStateCheckpoint DB+canonical digest | 02C Checkpoint contract | 02D Live QBFT checkpoint E2E
RM2-03A Eligibility model | 03B Eligibility transition
RM2-04A Typed Authorization schema/contracts | 04B AuthorityRuntime AuthorizeTyped | 04C EffectiveAuthoritySnapshot
RM2-05A Risk engine framework | 05B OTA/DK/V2X risk policies
RM2-06A CapabilityPort production read | 06B Settlement transition engine | 06C OTA Feedback E2E | 06D DK Feedback E2E | 06E V2X Feedback E2E
  → RM2-G3 FEEDBACK GATE：三条未全 PASS 不得宣称"完整反馈闭环"
RM2-07A..G OTA governance（Supplier/Eligibility/OEM Approval/Target ECU/PreState/Permit/Accept Recheck/First-Step Recheck/Full E2E）
RM2-08A..G DK（Online lease normalization/Offline lease/UseSlot/Gateway offline verifier/Dual receipt/Reconciliation/Offline security E2E）
RM2-09A..G V2X（Identity/pseudonym separation/AllocationEpoch/Counter+replay/Candidate trust/V2X Settlement/Trust feedback/E2E）
RM2-10A..C Propagation（Rule model/Engine/Blast-radius tests）
RM2-11A..E Projection/UI（deployment/governance read model/replay rebuild/API/UI）

# 102-107. 强制 E2E
E2E-01 Control Conflict（KERI Inception→Checkpoint Finalized→Eligibility ACTIVE→Capability ACTIVE→TypedAuth ALLOW→
Governance Revoke→DENY→Restore→Control Fork→FREEZE→Recovery→ALLOW）
E2E-02 OTA Feedback（Op A ALLOW→integrity failure→Evidence→QBFT→Settlement→SUSPEND→epoch 7→8→Op B DENY）
E2E-03 DK Feedback（unlock→replay violation→Settlement→Lease FROZEN→next unlock DENY）
E2E-04 V2X Feedback（malicious valid sender→Evidence→Settlement→Trust 9→10→new candidate lower weight）
E2E-05 Offline DK（2-use offline lease→disconnect→slot1 ALLOW→slot1 replay DENY→slot2 ALLOW→slot3 DENY→reconnect→reconcile→Settlement）
E2E-06 Blast Radius（V2X malicious→V2X trust down, OTA Supplier/DK owner unaffected；Gateway fork→OTA/DK/V2X new FREEZE）

# 108-109. 每个工作包函数证据 + 负向测试（Happy/Invalid/Stale/Revoked/Duplicate/Dependency Failure/Crash-Retry）

# 110-116. Gates
G0 Design/authority/protocol freeze | G1 Control/KERI（Inception/Rotation/Old key DENY/Fork/Recovery PASS）
G2 Typed Governance（Eligibility/Capability/Risk/TypedAuthorization real）| G3 Feedback（OTA/DK/V2X 全 PASS Settlement→Transition→Next Auth）
G4 Domain Governance（OTA advanced/Offline DK/V2X pseudonym）| G5 Platform（Projection/UI/fresh clone/deployment/recovery）
G6 Security（KERI fork/stale key/stale capability/revoked eligibility/binding clone/nonce replay/high-S/offline slot replay/
fake receipt/wrong chain/wrong root/duplicate settlement/race condition）

# 117. Research Experiment（unauthorized success rate/repeat attack count/auth latency/settlement latency/feedback latency/
blast radius/false restriction rate/audit reconstruction rate）

# 118. Evidence 目录（evidence/rm2/<task>/<run-id>/：baseline/git/build/tests/production-callers/db/api/chain/
negative-tests/e2e/final-report/manifest.sha256）

# 119. 提交纪律（BASE→IMPLEMENTATION COMMIT→EVIDENCE COMMIT；禁止 status-only/fake authorization）

# 120. RM2 最终验收 20 问（KERI 真实？Control/Governance 独立约束？Checkpoint 生产可达？Binding 版本化？Eligibility 参与？
Capability 读写闭环？Trust 只是输入？Risk production-wired？TypedAuthorization 三域共同入口？OTA 三次门禁？
DK 离线有界？V2X pseudonym/allocation？Evidence 证明 AuthoritySnapshot？Settlement 真实 QBFT finality？
OTA/DK/V2X Feedback 生产闭环？Cross-domain blast-radius？Projection 只是派生态？exact HEAD fresh deploy PASS？
15~17 任一 NO → 不得宣称 MULTI-DOMAIN CLOSED LOOP；1~9 重大缺失 → 不得宣称 FULL AEGISTRUST DESIGN IMPLEMENTED）
