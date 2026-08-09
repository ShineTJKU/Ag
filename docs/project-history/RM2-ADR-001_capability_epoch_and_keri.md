# RM2-ADR-001 — CapabilityEpoch Persistence & KERI Implementation Selection

> 状态: **ACCEPTED**（2026-08-09，甲方技术负责人拍板，非 Agent 自主选择）
> 基线: docs/project-history/2026-08-09_RM2_D2_design_and_implementation_baseline.md (RM2-D2)
> 关联: §19 CapabilityEpoch / §7 KERI Verifier / §92 CAS / §48 Transition 幂等 / RM2-G2 / E2E-01
> 性质: 本 ADR 为 RM2 实现阶段的**冻结决策**，不再作为开放问题

---

## DECISION-01 — CapabilityEpoch Persistence（版本化 + 当前头指针）

### 背景
原 §19 唯一约束 `UNIQUE(subject_id, domain, capability_type)` 意味着同一主体/域/能力永远只能有一行，
最终只能不断 `UPDATE` 当前记录，丢失真正 epoch 历史。这与 RM2 确定的
"CapabilityEpoch 是版本化、可追溯、Settlement 驱动演化的权威状态"矛盾。

### 决策（ACCEPTED）
采用 **历史记录 + 当前头指针** 双表模型：

```sql
-- 历史表：每条 epoch 一行，不可覆盖
capability_epoch_records
UNIQUE (subject_id, domain, capability_type, epoch)

-- 当前头指针：每主体/域/能力一行，指向当前 epoch
capability_heads
UNIQUE (subject_id, domain, capability_type)
-- 字段至少: subject_id / domain / capability_type / current_epoch / current_status / current_record_id / updated_at
```

例（三行必须同时保留）：
```text
vehicle-001 | OTA | OTA_INSTALL | 17 | ACTIVE
vehicle-001 | OTA | OTA_INSTALL | 18 | SUSPENDED
vehicle-001 | OTA | OTA_INSTALL | 19 | ACTIVE
```

### Transition 必须原子执行
```sql
BEGIN
SELECT capability_heads FOR UPDATE          -- 锁当前头
current_epoch = 17
检查: expected_previous_epoch == 17        -- CAS（§92），否则 CONFLICT
INSERT capability_epoch_records (epoch=18, status=SUSPENDED, source_settlement_id=xxx)
UPDATE capability_heads (current_epoch=18, current_status=SUSPENDED, current_record_id=...)
INSERT transition_record
COMMIT
```

### 下一次 Authorization
```text
CapabilityPort.Resolve()
  → capability_heads (current_epoch=18)
  → capability_epoch_records(epoch=18)
  → SUSPENDED
  → DENY
```

### 不可变约束（重复消费保护）
```sql
UNIQUE(source_settlement_id, subject_id, domain, capability_type)
```
一个 Settlement 对同一 capability 只能产生一次 transition：
- Settlement #100 → epoch 17→18 → worker crash → Settlement #100 重放 → **ALREADY_APPLIED**（不得 18→19）

### 禁止
- 禁止仅靠覆盖 UPDATE 保存当前状态
- 禁止历史 epoch 被改写
- 禁止重复 Settlement 推进 epoch 两次

---

## DECISION-02 — KERI Implementation（OPTION A：keripy 独立 verifier）

### 背景
RM2 需要真实连续密钥控制。选项：
- A = `keripy` 独立 verifier/service，Go 主系统通过稳定接口消费 VerifiedControlState
- B = 自己用 Go 重写 KERI
- C = Rust KERI / keriox 或其他替代路线

### 决策（ACCEPTED）
**KERI = OPTION A（keripy）**，且 **B 明确不作为 RM2 主路线**。

原因：选 B 会把 RM2 变成"KERI 协议重实现项目"（Inception/Rotation/Interaction/KEL/sequence/prior digest/
next commitment/threshold/witness/fork/recovery/canonical serialization/identifier derivation/signature
semantics 全要自己写并证明与 KERI 语义一致），歪曲 AegisTrust 研究重点：
"连续控制状态 + 联盟链治理 + 多域授权 + Settlement Feedback"。

### 架构边界（必须写死）
```text
Gateway / Controller
       │  KERI Event
       ▼
┌────────────────────────┐
│ KERI Verifier Service  │
│ Python + keripy        │
│ Verify Inception/Rotation/KEL/Next Commitment │
│ Detect Fork / Recovery │
└───────────┬────────────┘
            │ VerifiedControlState
            ▼
┌────────────────────────┐
│ AegisTrust Go          │
│ AuthorityRuntime       │
│ Identity/Binding/Eligibility/Capability/Trust/Risk/TypedAuthorization │
│ Evidence → Besu → Settlement → Transition │
└────────────────────────┘
```

**keripy 只负责**：KERI protocol truth（KEL 验证、inception/rotation 语义、key-state 解析、
next commitment 验证、fork 检测、recovery 验证）。

**Go 负责**：OTA permission / Digital Key lease / V2X reputation / Capability / Eligibility / Trust /
Risk / Settlement / Transition / OTA/DK/V2X governance。

### 硬规则
```text
KERI VALID ≠ BUSINESS ALLOW
```

正式流程：
```text
KERI VerifiedControlState = ACTIVE
  → Identity = ACTIVE
  → Binding = CURRENT
  → Eligibility = ACTIVE
  → Capability = ACTIVE/current epoch
  → Trust
  → ContextualRisk
  → Domain Policy
  → TypedAuthorization
```

任何硬门禁失败都不能被 KERI 有效覆盖。以下两个测试必须进入 **RM2-G2**：
- `KERI ACTIVE + Eligibility REVOKED → DENY`
- `KERI FORKED + Eligibility ACTIVE + Capability ACTIVE + Trust 100 → FREEZE`

### Future（不改变 RM2 范围）
- RM2 内 = OPTION A（keripy 为 protocol reference + production verifier）
- Future = OPTION B2（Go-native KERI）允许替换 A，但必须通过 Differential Conformance：
  AID derivation / event digest / sequence / current key state / next commitment / rotation /
  fork detection / recovery / invalid-event rejection 全部与 keripy 参考一致
- **Native Go KERI 明确 OUT OF SCOPE for RM2**

---

## 影响与落地清单
1. 迁移: capability_epoch_records + capability_heads（替换/对齐现有 domain_capability_epochs，见 RM2 迁移策略 §95）
2. transitionexec 重构: 原子 CAS 事务（SELECT FOR UPDATE → expected_epoch 校验 → append record → advance head）
3. statefeedback.CapabilityAllowed → 改为读 capability_heads.current_epoch + records(epoch)（生产接线）
4. 新增 services/keri-verifier（Python + keripy），提供 /v1/events/verify、/v1/aids/{aid}/state、/v1/aids/{aid}/recover
5. Go ControlStatePort adapter 消费 VerifiedControlState（稳定接口，不依赖 keripy 内部）
6. RM2-G2 加入两条 KERI 边界测试
7. E2E-01 Control Conflict 基于 keripy 真实验证

— 记录: Hermes Agent（team-lead）| 决策: 甲方技术负责人 | 2026-08-09
