# RM2 AUTHORITY MODEL & PROTOCOL & STATE MACHINES
> 版本: RM2-00B-v1 | 2026-08-09 | 基线: RM2-D2 + RM2-ADR-001
> 性质: 受控技术设计文档（RM2-00B 交付物）。实现前必须先冻结本文件。
> 关联: docs/project-history/2026-08-09_RM2_D2_design_and_implementation_baseline.md
>        docs/project-history/RM2-ADR-001_capability_epoch_and_keri.md

---

# 1. AUTHORITY MODEL（权威状态模型 — 全系统唯一裁决表）

原则（RM2-D2 §5）：
- **Projection 永远不是 Authority**
- **Besu 不等于所有业务状态的在线数据库**
- 每个状态有**唯一权威源 + 明确 Writer + 明确 Reader**，冲突有裁决规则

| State | Authority（唯一裁决） | Persistence | Writer | Reader | Projection | Chain role |
|---|---|---|---|---|---|---|
| KERI Control State | keripy verifier（KEL 验证） | control_states（Go 快照） | keri-verifier→ControlStatePort | AuthorizeTyped #2 | governance_subject_projection | 仅 checkpoint 摘要 |
| Identity | Governance authority（cloud-api） | users / gateway_identities | enroll/rotate handlers | AuthorizeTyped #3 | governance_subject_projection | EntityIdentityRegistry 审计锚 |
| Binding | Governance authority | bindings（versioned） | governance handlers | AuthorizeTyped #4 | governance_subject_projection | 审计锚 |
| Eligibility | Governance authority | eligibility_profiles | eligibility worker | AuthorizeTyped #5 | governance_subject_projection | 审计锚 |
| Capability | Capability authority（transitionexec） | capability_epoch_records + capability_heads | settlement→transition | CapabilityPort（AuthorizeTyped #6） | governance_subject_projection | 无（epoch 不上链，settlement 链上） |
| Trust | Trust authority（settlement/worker） | trust_states | settlement→transition | AuthorizeTyped #7 | governance_subject_projection | 审计锚 |
| Context Risk | Runtime calculated | risk_snapshots（append-only） | RiskPort.Evaluate | AuthorizeTyped #8 | 无 | 无 |
| Evidence | Evidence DB | evidence_events / evidence_batches | evidence-worker | settlement verify | — | Merkle root 锚定 |
| Anchor | Besu final state | Besu + anchor_receipt | anchor-worker | settlement verify | chain_event_inbox | **真链权威** |
| Settlement | Settlement authority | settlements（append-only） | settlement-feedback-worker | GET /operations audit | governance_subject_projection | 链上证据根 |
| Transition | Transition authority | 版本化权威状态（epochs/heads/lease/trust） | settlement→transition engine | 下一次 Authorization | governance_subject_projection | 无直接链上 |

**冲突裁决规则**：
1. 业务状态冲突：以 **Transition 后写入的权威状态**为准（epoch/head 版本号最大者）。
2. 链与 DB 冲突（settlement 域）：以**链上 receipt + event root** 为准；DB 标记 BLOCKED 等待 reconcile。
3. KERI 与 Go 快照冲突：以 keripy 实时验证为准；Go 快照仅缓存（TTL 内有效）。
4. 任何两处状态不一致：**fail-closed 优先**——相关授权返回 BLOCKED/FREEZE，不 ALLOW。

---

# 2. PROTOCOL — TypedAuthorization 统一协议

## 2.1 TypedAuthorizationRequest（RM2-D2 §29/§37/§38）

```go
type TypedAuthorizationRequest struct {
    OperationID [32]byte
    ActionType  ActionType
    Actor       SubjectRef   // actor_identity_id + operation_key_id
    Resource    ResourceRef  // resource_id
    Target      *SubjectRef  // optional
    Envelope    SignedOperationEnvelope
    RequestedAt time.Time
}
```

## 2.2 SignedOperationEnvelope（canonical）

签名覆盖（canonical CBOR，不签 signature 自身）：
```
protocol_version, operation_id, actor_identity_id, operation_key_id, vehicle_id,
gateway_id, action_type, resource_id, issued_at, expires_at, nonce,
key_state_sequence, capability_epoch, payload_digest
```
签名算法: ECDSA P-256，**low-S 强制**（复用 packages/canonical + go-jws 现有实现）。

## 2.3 ActionType 全集（RM2-D2 §30）

```
OTA_RELEASE_PROPOSE / OTA_RELEASE_APPROVE / OTA_PERMIT_ISSUE / OTA_GATEWAY_ACCEPT /
OTA_FIRST_IRREVERSIBLE_STEP / OTA_KEY_GRANT
DK_ISSUE / DK_UNLOCK / DK_CONTROL / DK_OFFLINE_USE / DK_RECONCILE
V2X_ALLOCATE / V2X_PUBLISH / V2X_CONFIRM / V2X_REPUTATION_TRANSITION
```

## 2.4 TypedAuthorizationDecision（RM2-D2 §31）

```
decision_id, operation_id, action_type, decision{ALLOW|ALLOW_RESTRICTED|DENY|FREEZE|BLOCKED},
reason_codes[], restrictions[], control_state_ref, identity_ref, binding_refs[], eligibility_ref,
capability_ref, trust_ref, risk_ref, policy_version, authority_snapshot_digest, created_at
```

## 2.5 ReasonCode 标准集（RM2-D2 §32，UI 只展示这些）

```
AUTH_SIGNATURE_INVALID / AUTH_NONCE_REPLAY
CONTROL_FORKED / CONTROL_STALE
IDENTITY_REVOKED
BINDING_INVALID / BINDING_STALE
ELIGIBILITY_REVOKED
CAPABILITY_SUSPENDED / CAPABILITY_EPOCH_STALE
TRUST_BELOW_POLICY
RISK_TOO_HIGH
POLICY_DENY
DEPENDENCY_UNAVAILABLE
```

---

# 3. STATE MACHINES（实现必须从代码恢复，禁止文档/代码不一致）

## 3.1 Control State（control_states.status）
```
ACTIVE → ROTATING → ACTIVE
ACTIVE → DISPUTED / FORKED → RECOVERY_REQUIRED → ACTIVE（recovery 后）
ACTIVE → REVOKED（terminal）
任何状态 → CLOSED（terminal）
```
fork 检测: control_events UNIQUE(aid, sequence_number, event_digest)；
same aid+seq 不同 digest → CONTROL_FORK → status=FORKED。

## 3.2 KeyStateCheckpoint
```
PROPOSED → VERIFIED → FINALIZED（链上 CheckpointFinalized）
VERIFIED → DISPUTED（治理/双签冲突）
FINALIZED → SUPERSEDED（新 checkpoint 取代）
```

## 3.3 Eligibility Profile
```
ACTIVE → RESTRICTED → ACTIVE
ACTIVE → PROBATION → ACTIVE | SUSPENDED
SUSPENDED → ACTIVE（恢复）
ACTIVE|RESTRICTED|PROBATION|SUSPENDED → REVOKED（terminal）
任何 → EXPIRED（时间到期）
```

## 3.4 Capability（epoch + head）
```
records: ACTIVE / RESTRICTED / SUSPENDED / REVOKED / EXPIRED（每 epoch 一行）
heads:   current_epoch + current_status（唯一 per subject/domain/capability）
transition: epoch N → N+1（append + advance head，CAS expected_previous_epoch）
禁止: 覆盖历史 epoch / 重复 settlement 推进两次（UNIQUE(source_settlement_id, subject, domain, capability)）
```

## 3.5 Trust
```
trust_states: score + level（GLOBAL/OTA/DIGITAL_KEY/V2X/GATEWAY）
LOWER_TRUST / RESTORE_TRUST 由 settlement→transition 驱动，epoch N → N+1
Trust 是输入之一，不覆盖硬门禁（§35）
```

## 3.6 Operation（RM2-D2 §41）
```
RECEIVED → AUTHORIZING → AUTHORIZED | DENIED
AUTHORIZED → EXECUTING → EXECUTED
EXECUTED → EVIDENCED → ANCHOR_PENDING → ANCHORED
ANCHORED → SETTLEMENT_PENDING → SETTLED
SETTLED → TRANSITION_PENDING → TRANSITIONED → COMPLETED
任何状态 → BLOCKED | FAILED（异常终局）
```
非法跳转（REQUESTED→COMPLETED 等绕过 AUTH/EXEC/EVIDENCE）必须被 DB CHECK 拒绝。

## 3.7 Settlement
```
PENDING → VERIFYING → SETTLED | SETTLEMENT_BLOCKED
SETTLED（terminal，append-only）
失败（receipt 非 success / block=0 / chain_id 错 / contract 错 / root 不匹配 / 无终局）→ SETTLEMENT_BLOCKED
```

## 3.8 Transition Requirement
```
PENDING → APPLIED | ALREADY_APPLIED（幂等，UNIQUE(settlement_id, target_domain, transition_type)）
APPLIED → 权威状态已推进（epoch/head/lease/trust）
```

---

# 4. 核心调用链（实现目标，RM2-D2 §34）

```
AuthorizeTyped(ctx, req):
 1  Envelope verify（signature + nonce replay + 时间窗口）        → deny AUTH_*
 2  ControlState.Resolve（keripy）                              → freeze CONTROL_*
 3  Identity.Snapshot（active?）                                → deny IDENTITY_REVOKED
 4  Binding.ResolveRequiredBindings（current?）                 → deny BINDING_*
 5  Eligibility.Resolve（domain allows action?）                → deny ELIGIBILITY_REVOKED
 6  CapabilityPort.Resolve（heads→records current epoch）       → deny CAPABILITY_*
 7  Trust.Resolve（输入，非覆盖）                                → 记录 ref
 8  Risk.Evaluate（domain policy）                              → 记录 ref
 9  Policy.Evaluate（typed policy）                             → ALLOW/DENY/ALLOW_RESTRICTED
 10 Build EffectiveAuthoritySnapshot                            → persist authority_snapshots
 11 Persist TypedAuthorizationDecision                          → decision_id 回写 operation
```

**硬门禁顺序固定**: CONTROL → IDENTITY → BINDING → ELIGIBILITY → CAPABILITY。
**Trust/Risk 不反向覆盖**: 任何硬门禁失败 → DENY/FREEZE，即使 Trust=100/Risk=LOW。

---

# 5. 数据表清单（RM2 新增/变更，migration 编号待任务卡冻结）

| 域 | 表 | 备注 |
|---|---|---|
| Control | control_states / control_events | ADR-001 冻结 |
| Control | key_state_checkpoints | + KeyStateCheckpointRegistry.sol |
| Governance | eligibility_profiles | |
| Governance | bindings（统一） | 替代/对齐 vehicle_gateway_bindings |
| Capability | capability_epoch_records / capability_heads | **ADR-001 冻结（替换 domain_capability_epochs）** |
| Trust | trust_states | |
| Risk | risk_snapshots | append-only |
| Auth | authority_snapshots / authorization_decisions | |
| Operation | operations（扩展列 + 新状态） | |
| Settlement | settlements / transition_requirements | 对齐现有 settlement_record/state_transition_requirement |
| OTA | ota_suppliers / ota_release_approvals / ota_release_targets / ota_pre_state_snapshots / ota_permits | |
| DK | digital_key_leases / dk_use_slots | 对齐现有 digital_key_lease |
| V2X | v2x_allocations / v2x_candidate_observations | |
| Propagation | risk_propagation_rules | |
| Projection | governance_subject_projection | READ MODEL ONLY |

---

# 6. RM2 Gate 定义（G0..G6）

- **G0** 设计/权威/协议冻结（本文档 + ADR-001 + 任务卡批准）
- **G1** Control/KERI: Inception PASS / Rotation PASS / Old key DENY / Fork detected / Recovery PASS
- **G2** Typed Governance: Eligibility real / Capability real / Risk real / TypedAuthorization real + 两条 KERI 边界测试
- **G3** Feedback: OTA / DK / V2X 全 PASS（Settlement→Transition→Next Auth 生产闭环，无手工 SQL）
- **G4** Domain Governance: OTA advanced / Offline DK / V2X pseudonym
- **G5** Platform: Projection / UI / fresh clone / deployment / recovery
- **G6** Security: KERI fork / stale key / stale capability / revoked eligibility / binding clone / nonce replay /
  high-S / offline slot replay / fake receipt / wrong chain / wrong root / duplicate settlement / race condition

— 冻结者: Hermes Agent（team-lead）| 2026-08-09
