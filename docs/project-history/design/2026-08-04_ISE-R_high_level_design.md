# AegisDrive ISE-R 概要设计（High-Level Design）v0.3.1

> 版本：v0.3.1（2026-08-04）| 上游：RA v0.3.1 | 范围：云端改造（车端契约先行）
> v0.3 修订要点（RM1.1）：合约方案 B 强制/A 后置；两次纪元承诺；纪元级快照；三值决策+隔离区；
> A2 更名+Result 绑定；Uptane 二维模型；时间可信度；迁移拆分 up55–62；RM2 独立 worktree 基线。
> v0.3.1 修订要点（RM1.1 FINAL FREEZE）：D2 增加 keyset_commitment（key_count 绑定）与 inclusion proof；
> D3 隔离区 12 项提升条件 + 6 状态；D7 时间可信度 T0–T3 强度递增命名枚举（禁数值比较）；
> 接口表增补 activation-challenge / activation-proof；数据模型同步 F9/F11/F12 字段。

---

## 1. 设计目标与原则（同 v0.2，补充）

- 三值决策：ACCEPT_TRUSTED / ACCEPT_QUARANTINED / BLOCKED（非二元放行/阻断）。
- 事件时间可信度显式建模（T0–T3），历史结论条件化。
- 保证等级为项目自定义（AegisDrive Project Assurance Grade），非 RFC 9334 官方等级。

## 2. 总体架构（同 v0.2；隔离区加入）

```
                     ┌──────────────────────────────────┐
                     │ Versioned Evidence Compiler      │  R-E（双人审批）
                     │ （Assurance Case / Recall Dossier）│
                     └───────────────▲──────────────────┘
                                     │ 证据查询（代码侧注册表）+ 判定
┌─────────────────┐        ┌─────────┴──────────────────┐
│ Vehicle/GW      │        │ Cloud Control Plane         │
│ （契约先行）      │        │ ┌────────────────────────┐ │
│ Attester(Evidence)│◄─签名─►│ │ Attestation Verifier   │ │← R-C：Ref Values/Endorsements/Policy → Result(9 绑定)
│ OTA Agent       │        │ │ Policy Engine           │ │← 三值决策矩阵
│ Offline Chain   │        │ │ Identity Verifier       │ │← 纪元级快照 + keyset_root 校验
│ (JCS + T0-T3)   │        │ │ Uptane Metadata Check   │ │← repository×role 二维
│                 │        │ │ OTA / KeyGrant          │ │
│                 │        │ │ Evidence Ingest         │ │← 补证验证器 + 隔离区
│                 │        │ └────────────────────────┘ │
└──────┬──────────┘        └──────┬──────────┬───────────┘
       │                  MySQL Truth   MinIO Evidence
       │                  （key/rotation/epoch/快照/attestation/隔离区表）
       └─ Attestation / Checkpoint ──┘
                                 Merkle Aggregation（现有）
                                        ▼
                  Besu：现有 EvidenceAnchorRegistry（方案 B 锚定纪元承诺）
                        IdentityEpochRegistry（方案 A，增强阶段）
```

## 3. 关键技术决策（v0.3 修订）

### D1 Authority Ownership Matrix（不变，见 RA §1.1）

### D2 Identity Epoch and KeySet Commitment（修订 v0.3.1）
- 身份纪元 + **两次承诺**：进入双钥纪元 E+1（dual commit）与完成纪元 E+2（final commit）分别为
  独立证据对象 + 独立 inclusion proof（evidence_id/batch_id/leaf_hash/merkle_proof/anchor_tx_hash/block）。
- **KeySet 叶子绑定用途、指纹算法与有效期**（F6 定案）：
  ```
  leaf = SHA-256("AegisDrive.IdentityKeyLeaf.v1" || JCS(key_record))
  key_record = {key_id, purpose, fingerprint, fingerprint_algorithm, credential_profile,
                algorithm_profile, key_version, not_before, not_after}
  keyset_commitment = SHA-256("AegisDrive.IdentityKeySet.v1" || uint32_be(key_count) || merkle_root)
  ```
  排序按 purpose 注册编号再 key_id UTF-8 字节；空树/单叶/奇数(duplicate-last)/内部节点域分离/
  64-hex 小写全部冻结；golden vectors（RM2：Go 生成器+独立 Go 验证器；C++/Solidity 后续补齐）。
- **方案定案**：B 为当前强制实施基线（纪元承诺→IDENTITY_EPOCH_COMMIT 证据→现有 Merkle/Besu 锚定，
  认证校验 inclusion proof，commitment_source=EVIDENCE_ANCHOR）；A（IdentityEpochRegistry，
  `mapping(bytes32 => mapping(uint64 => EpochCommitment)) + currentEpoch`）为增强阶段；不采用 C。

### D3 Operation-Specific Failure Policy（修订：三值 + 隔离区）

| 操作类 | 链可用+快照有效 | 链不可用+快照有效(TTL) | 链不可用+快照过期 | 分叉 |
|---|---|---|---|---|
| 激活新身份/新密钥 | ACCEPT_TRUSTED（链上确认） | BLOCKED | BLOCKED | BLOCKED |
| OTA 解密授权 | ACCEPT_TRUSTED | ACCEPT_TRUSTED（快照） | BLOCKED | BLOCKED |
| 紧急撤销/暂停 | ACCEPT_TRUSTED（本地即时+链后补锚定） | ACCEPT_TRUSTED（本地即时） | ACCEPT_TRUSTED（本地即时） | ACCEPT_TRUSTED+告警 |
| 遥测/证据上报 | ACCEPT_TRUSTED | ACCEPT_TRUSTED | **ACCEPT_QUARANTINED**（隔离区） | **ACCEPT_QUARANTINED** |
| 安全关键命令（RA §6 清单） | ACCEPT_TRUSTED（链上确认） | 审批降级或 BLOCKED | BLOCKED | BLOCKED |

隔离区（F8 定案）：status ∈ {IDENTITY_UNVERIFIED, REEVALUATION_PENDING, PROMOTED_OPERATIONAL,
PROMOTED_TRUSTED, DISCARDED, EXPIRED_UNRESOLVED}；提升必须通过 **12 项条件**（DD §3.5）；
PROMOTED_OPERATIONAL 不进法规证据；隔离数据不锚定为可信事件（仅锚定"收到/处置"审计事件并标记 quarantine）。

### D4 Uptane-Aligned（修订：二维模型）
- repository_type ∈ {IMAGE, DIRECTOR} × role_type ∈ {ROOT, TARGETS, SNAPSHOT, TIMESTAMP}。
- Director Repository Targets：车辆定制分配；Image Repository Targets：镜像描述。
- 字段：expires_at / metadata_length / consistent_snapshot / threshold / signing_key_ids /
  delegation_version / repository_type；prev_meta_hash 为 AegisDrive 审计扩展（不替代 Uptane 自身
  Snapshot/Timestamp 版本哈希关联）。

### D5 RATS-Based Execution Appraisal（修订）
- 架构同 v0.2；保证等级明确为 **AegisDrive Project Assurance Grade**；A2 更名
  **TEST-ENVIRONMENT INDEPENDENT WITNESS**；Attestation Result 绑定 9 字段：
  evidence_digest / freshness_nonce / reference_values_digest / endorsement_set_digest /
  appraisal_policy_digest / verifier_version / verifier_identity / appraised_at / result。

### D6 Assurance-Graded Evidence（不变，见 v0.2；等级命名按 D5）

### D7 Offline Event-Time Verification（修订 v0.3.1）
- JCS 编码 + **签名格式定案**：固定宽度 P1363 r‖s（P-256=64 字节）Base64URL 无填充 + 强制 low-S；
  现有 DER 请求签名保留为 Legacy Profile。
- **时间可信度（F7 定案：强度递增命名枚举，禁数值比较）**：
  T0_UNTRUSTED（UNTRUSTED_WALL_CLOCK）/ T1_ORDER_ONLY（TRUSTED_MONOTONIC）/
  T2_BOUNDED_INTERVAL（LAST_ONLINE_ANCHOR）/ T3_TRUSTED_ABSOLUTE（SECURE_CLOCK）。
  撤销判断规则见 DD §6.4；**撤销不追溯为条件性**，否则 TEMPORAL_ASSURANCE_INSUFFICIENT。

### D8 Versioned Compliance Query Registry（修订）
- 同 v0.2；**Assessor 审批定案**：普通草稿单人；法规确认/例外放行/召回有效性结论双人审批+职责分离。

### D9 On-Chain Schema Allowlist（不变）

## 4. 合约层决策（RM1.1 定案）

| 方案 | 决策 | 说明 |
|---|---|---|
| **B 分层承诺** | ✅ **当前强制实施基线** | 纪元承诺（epoch/keyset_root/policy_hash）作为证据进入现有 EVIDENCE_BATCH/Merkle/Besu 锚定；认证权威在 MySQL 状态机；零部署、不阻塞开发 |
| **A IdentityEpochRegistry** | 🔜 增强阶段 | 等密钥状态机/keyset root/离线历史验证/全栈测试稳定后部署；合约草案改为 `mapping(bytes32 => mapping(uint64 => EpochCommitment)) + currentEpoch`（历史纪元不覆盖），字段定类型 bytes32/uint64，撤销原因只存摘要 |
| C 升级现有合约 | ❌ 不采用 | 破坏公共接口 |

## 5. 接口总览（v0.3.1 增补激活接口）

| 方法 | 路径 | 模块 | 认证 | 备注 |
|---|---|---|---|---|
| POST | /api/v1/gateways/{id}/keys/rotate | R-A | K1 签名+治理审批（可配） | RotationTransaction 入口 |
| POST | /api/v1/gateways/{id}/keys/rotations/{rotation_id}/activation-challenge | R-A | **K1 签名（冻结）**：K1 状态必须 RETIRING、rotation 必须 DUAL_VALID、请求绑定 rotation_id/gateway_id/new_key_id | K2 显式激活挑战（server_nonce，F10）：旧身份授权发起 |
| POST | /api/v1/gateways/{id}/keys/rotations/{rotation_id}/activation-proof | R-A | **K2 签名**（P1363 r‖s，服务端 nonce） | K2 激活证明 → K2_ACTIVATION_PROVEN：新密钥证明接管 |
| POST | /api/v1/gateways/{id}/keys/{key_id}/revoke | R-A | 治理 | 紧急撤销（本地即时） |
| GET | /api/v1/gateways/{id}/keys / epochs | R-A/R-I | 治理/签名 | KeyState/纪元历史 |
| GET | /api/v1/consistency/snapshot / report | R-B | 治理 | 纪元级快照/分叉 |
| POST | /api/v1/evidence/attestations | R-C | Gateway 签名（attestation 钥） | RATS Evidence 入口 |
| GET | /api/v1/attestation/results | R-C | 治理 | Appraisal 结果 |
| POST | /api/v1/vehicles/{id}/evidence/offline/checkpoint | R-D | Gateway 签名 | JCS 补证入口 |
| GET | /api/v1/compliance/matrix / packages / recalls/{id}/report | R-E | 治理 | 矩阵/证据包/召回报告 |
| POST | /api/v1/uptane/metadata/{repository}/{role} | R-H | 发布者角色签名 | 元数据上报 |

## 6. 数据模型总览（修订 v0.3.1）

- 密钥域：gateway_keys（**UNIQUE(fingerprint_algorithm, fingerprint)** + public_key_format）、
  key_rotation_transactions（**分阶段状态 + dual/final inclusion proof 字段 + k2 激活字段**）、
  identity_epochs（**key_count/merkle_profile/merkle_root/keyset_commitment/commitment_source/evidence 引用**）、
  identity_epoch_chain_snapshots（**纪元级 + commitment_source/evidence_id/batch_id/merkle_proof_digest**）
- 见证域：attestation_evidence / reference_values / endorsements / policies / results（Result 含 9 绑定字段）
- 补证域：offline_checkpoints（+time_source/time_assurance T0_UNTRUSTED…T3_TRUSTED_ABSOLUTE/last_online_anchor_at/server_receive_at）
- 隔离区：quarantine_events（6 状态）+ quarantine_promotion_decisions（F8）
- 供应链域：uptane_metadata（repository_type × role_type）
- 合规域：compliance_standards/requirements/controls/verifications、recall_campaigns
- 扩展：gateway_identities(+algorithm_profile、+identity_epoch)

## 7. 配置与部署（修订）

- 新增配置：AEGIS_IDENTITY_SNAPSHOT_TTL / AEGIS_RECONCILER_INTERVAL / AEGIS_OPERATION_FAILURE_POLICY /
  AEGIS_OFFLINE_CHECKPOINT_LIMIT / AEGIS_ASSURANCE_MIN_GRADE（默认 A2）/ AEGIS_UPTANE_ROLE_KEYS /
  AEGIS_SECURITY_CRITICAL_ROUTES（§6 清单白名单，可配）
- 新增 worker：reconciler-worker、compliance-worker（可选）、quarantine-promoter（隔离区提升，可选）
- **开发基线（定案）**：RM2 起在独立干净分支/worktree 实施，先冻结可构建基线；不在 9586 条历史变更上直接堆码

## 8. 与现有系统集成点（同 v0.2；补充）

| 现有组件 | 集成方式 | 风险 |
|---|---|---|
| evidence worker | 隔离区数据不进入批处理（LOCAL_ONLY 分流）；CONSISTENCY_DIVERGENCE/ERASURE_PROOF 类型 | 中 |
| anchor worker | 方案 B：纪元承诺作为 EVIDENCE_BATCH 锚定（复用）；隔离区不锚定 | 低 |

---

**RM1.1 冻结结论（v0.3.1）：** F1–F12 已全部定案并落入文档（见 DD §0/§0.1）。
方案 A 启动、A2 模拟器适配命名、安全关键路由白名单初始清单均属 RM2 实施期配置项，不构成本阶段阻断项。

```text
RM1.1 FINAL FREEZE = PASS
READY_FOR_RM2 = YES
```
