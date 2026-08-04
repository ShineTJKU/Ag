# AegisDrive ISE-R 详细设计（Detailed Design）v0.3.1

> 版本：v0.3.1（2026-08-04）| 上游：RA v0.3.1、HLD v0.3.1 | 范围：云端改造（车端仅契约）
> v0.3 修订要点（RM1.1 语义冻结）：① 合约方案 B 强制/A 后置（含草案修正）；② 两次纪元承诺；
> ③ KeySet 叶子绑定用途/有效期 + Merkle 规则冻结 + golden vectors；④ 纪元级快照 + 四步认证；
> ⑤ 三值决策 + 隔离区；⑥ 时间可信度模型 + TEMPORAL_ASSURANCE_INSUFFICIENT；⑦ A2 更名 + Result 9 绑定；
> ⑧ Uptane 二维模型；⑨ 迁移拆分 up55–62；⑩ PROVISIONAL 性能目标。
> v0.3.1 修订要点（RM1.1 FINAL FREEZE，F1–F12 全部定案，见 §0）：
> ⑪ F9 轮换状态机含 FINAL_COMMIT 阶段与分阶段失败态；⑫ F10 K2 显式激活证明（activation-challenge/proof）；
> ⑬ F11 方案 B = 证据 inclusion proof（非单项 tx 回执）；⑭ F12 fingerprint_algorithm + public_key_format；
> ⑮ F6 keyset_commitment（key_count 绑定）+ golden vectors 分阶段（RM2 Go 双端，C++/Solidity 后置）；
> ⑯ F7 时间可信度 T0_UNTRUSTED…T3_TRUSTED_ABSOLUTE（禁数值比较）；⑰ F8 隔离区 12 项条件 + 6 状态 +
> quarantine_promotion_decisions。冻结验收见 §0.1。

---

## 0. RM1.1 语义冻结清单（v0.3.1 全部定案）

```
F1 合约方案：B 强制基线 / A 增强后置 / 不采用 C                      ✅ 定案
F2 安全关键命令清单（7 类）                                          ✅ 定案
F3 JCS 签名格式：固定宽度 P1363 r‖s（P-256=64B）Base64URL 无填充 low-S；
   现有 DER 请求签名=Legacy Profile                                  ✅ 定案
F4 Assessor 审批：普通草稿单人；法规确认/例外/召回结论双人+职责分离    ✅ 定案
F5 开发基线：RM2 起独立干净分支/worktree，先冻结可构建基线            ✅ 定案
F6 KeySet Merkle 规则 + keyset_commitment（key_count+profile 绑定）   ✅ 定案（§2.2，CONDITIONAL 条件满足）
F7 时间可信度 T0–T3（强度递增命名枚举）+ 撤销判断规则                 ✅ 定案（§6.4）
F8 隔离区提升 12 项条件 + 6 状态 + promotion decisions               ✅ 定案（§3.5）
F9 RotationTransaction 含 FINAL_COMMIT 阶段与分阶段失败               ✅ 定案（§1.2/§1.3）
F10 K2 激活证明：显式 activation-challenge / activation-proof       ✅ 定案（§1.3）
F11 方案 B 纪元承诺 = 证据 inclusion proof（evidence/batch/leaf/proof/tx）
    而非单项 tx_hash 回执                                            ✅ 定案（§1.1/§2.3/§3.1）
F12 fingerprint 绑定 fingerprint_algorithm + public_key_format      ✅ 定案（§1.1/§2.2）
```

## 0.1 冻结验收（RM2 入口）

- 轮换状态机含 DUAL_COMMIT_PENDING / K2_ACTIVATION_PROVEN / FINAL_COMMIT_PENDING 与分阶段失败态；
- K2 激活仅由显式 activation-proof 触发（普通业务请求不得隐式完成旧钥退出）；
- 方案 B 承诺记录 evidence_id/batch_id/leaf_hash/merkle_proof/anchor_tx_hash/block（inclusion proof），
  不得虚假宣称"一项承诺=一个独立 receipt"；
- gateway_keys 唯一约束为 UNIQUE(fingerprint_algorithm, fingerprint)；KeySet 叶子含 fingerprint_algorithm；
- 隔离区 12 项提升条件 + 6 状态 + quarantine_promotion_decisions 落库。

```text
RM1.1 FINAL FREEZE = PASS
READY_FOR_RM2 = YES
```

## 1. 密钥生命周期（R-A）

### 1.1 表结构（迁移拆分：up55 gateway_keys / up56 key_rotation_transactions）

```sql
-- up55
CREATE TABLE IF NOT EXISTS gateway_keys (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  key_id VARCHAR(128) NOT NULL,
  gateway_id VARCHAR(128) NOT NULL,
  purpose VARCHAR(32) NOT NULL,               -- identity_signing | ota_key_agreement | attestation_signing | transport_authentication
  credential_profile VARCHAR(64) NOT NULL DEFAULT 'RAW_PUBLIC_KEY_V1',
  algorithm_profile VARCHAR(64) NOT NULL DEFAULT 'INTERNATIONAL_V1',
  public_key TEXT NOT NULL,                   -- 完整公钥存 DB（链上不存）
  public_key_format VARCHAR(32) NOT NULL,     -- AEGIS_STR | SPKI_PEM | DER_SPKI | RAW_SEC1
  fingerprint VARCHAR(64) NOT NULL,
  fingerprint_algorithm VARCHAR(32) NOT NULL, -- SHA256 | SM3（未来）——禁止按长度猜算法（F12）
  key_version INT NOT NULL DEFAULT 1,
  status VARCHAR(32) NOT NULL DEFAULT 'PENDING_PROVISION',
  identity_epoch INT NOT NULL DEFAULT 1,
  not_before DATETIME NULL,
  not_after DATETIME NULL,
  previous_key_id VARCHAR(128) NULL,
  replacement_key_id VARCHAR(128) NULL,
  revocation_reason VARCHAR(255) NULL,
  revocation_effective_at DATETIME NULL,
  compromise_effective_at DATETIME NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uq_gateway_keys (gateway_id, key_id),
  UNIQUE KEY uq_global_fingerprint (fingerprint_algorithm, fingerprint), -- 指纹算法+值全局唯一（F12）
  KEY idx_gateway_keys_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- up56（两次承诺 + inclusion proof 字段；F9/F11）
CREATE TABLE IF NOT EXISTS key_rotation_transactions (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  rotation_id VARCHAR(128) NOT NULL,
  gateway_id VARCHAR(128) NOT NULL,
  old_key_id VARCHAR(128) NOT NULL,
  new_key_id VARCHAR(128) NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'REQUESTED',
  commit_phase VARCHAR(8) NULL,               -- DUAL | FINAL（状态机冗余视图，审计清晰度）
  transition_window_secs INT NOT NULL DEFAULT 259200,
  source_epoch INT NOT NULL,                  -- 原纪元 E（{K1}）
  dual_valid_epoch INT NULL,                  -- 双钥纪元 E+1（{K1,K2}）
  final_epoch INT NULL,                       -- 完成纪元 E+2（{K2}）
  -- dual commit（方案 B：inclusion proof，非单项 tx 回执）
  dual_commit_evidence_id VARCHAR(128) NULL,
  dual_commit_batch_id VARCHAR(128) NULL,
  dual_commit_leaf_hash VARCHAR(64) NULL,
  dual_commit_merkle_proof TEXT NULL,         -- JCS 序列化 sibling path
  dual_anchor_tx_hash VARCHAR(128) NULL,
  dual_anchor_block_number BIGINT NULL,
  -- final commit（同上）
  final_commit_evidence_id VARCHAR(128) NULL,
  final_commit_batch_id VARCHAR(128) NULL,
  final_commit_leaf_hash VARCHAR(64) NULL,
  final_commit_merkle_proof TEXT NULL,
  final_anchor_tx_hash VARCHAR(128) NULL,
  final_anchor_block_number BIGINT NULL,
  k2_activation_challenge_id VARCHAR(128) NULL,  -- F10：显式激活证明
  k2_activation_proven_at DATETIME NULL,
  started_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  completed_at DATETIME NULL,
  last_error TEXT NULL,
  UNIQUE KEY uq_rotation (gateway_id, rotation_id),
  KEY idx_rotation_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

### 1.2 状态机

**KeyState**（同 v0.2，不变）：
```
PENDING_PROVISION → PENDING_ACTIVATION → ACTIVE → RETIRING → SUPERSEDED → REVOKED
                        ↘ EXPIRED                ↘ REVOKED（紧急）↘ DESTROYED
```

**RotationTransaction（v0.3.1 修订：含 FINAL 阶段与分阶段失败，F9）**：
```
REQUESTED
 → K2_PROOF_VERIFIED
 → DUAL_COMMIT_PENDING
 → DUAL_VALID
 → K2_ACTIVATION_PROVEN          ← 仅由显式 activation-proof 达成（F10）
 → FINAL_COMMIT_PENDING
 → COMPLETED

失败态（分阶段，审计清晰）：
 → DUAL_COMMIT_RETRYABLE_FAILED / DUAL_COMMIT_PERMANENT_FAILED
 → FINAL_COMMIT_RETRYABLE_FAILED / FINAL_COMMIT_PERMANENT_FAILED
 → CANCELLED
```
转换表（注册 StateMachineRegistry）：
- REQUESTED → K2_PROOF_VERIFIED | CANCELLED
- K2_PROOF_VERIFIED → DUAL_COMMIT_PENDING | CANCELLED
- DUAL_COMMIT_PENDING → DUAL_VALID | DUAL_COMMIT_RETRYABLE_FAILED | DUAL_COMMIT_PERMANENT_FAILED
- DUAL_COMMIT_RETRYABLE_FAILED → DUAL_COMMIT_PENDING（重试）| DUAL_COMMIT_PERMANENT_FAILED
- DUAL_VALID → K2_ACTIVATION_PROVEN | CANCELLED（过渡超时）
- K2_ACTIVATION_PROVEN → FINAL_COMMIT_PENDING
- FINAL_COMMIT_PENDING → COMPLETED | FINAL_COMMIT_RETRYABLE_FAILED | FINAL_COMMIT_PERMANENT_FAILED
- FINAL_COMMIT_RETRYABLE_FAILED → FINAL_COMMIT_PENDING（重试）| FINAL_COMMIT_PERMANENT_FAILED
- 终态：COMPLETED / DUAL_COMMIT_PERMANENT_FAILED / FINAL_COMMIT_PERMANENT_FAILED / CANCELLED

联动（事务内原子）：见 §1.3。

### 1.3 轮换流程（v0.3.1：显式 K2 激活证明，F10）

```
1. 验 K1 签名；K2 提交（public_key/public_key_format/fingerprint/fingerprint_algorithm/PoP）；
   K2 校验（规范化、指纹、占用、purpose、profile）
2. 事务：rotation=REQUESTED→K2_PROOF_VERIFIED；K2 插入(PENDING_ACTIVATION, epoch=E+1 占位)；
   key_rotation_events 落账；outbox#1 入队 EPOCH_DUAL_COMMIT{gateway, source_epoch=E, keyset={K1,K2}}
3. 异步 dual commit（方案 B：证据锚定，inclusion proof 回写）：
   identity_epochs 插入 E+1（keyset_commitment({K1,K2})）；
   rotation=DUAL_VALID（dual_commit_* 字段回写）；K1=RETIRING、K2=ACTIVE
4. **K2 显式激活证明（F10，唯一触发 final 的前置）**：
   a. Gateway 请求 POST /api/v1/gateways/{id}/keys/rotations/{rotation_id}/activation-challenge
      —— **必须由 K1 签名（冻结）**：K1 状态必须为 RETIRING；rotation 必须为 DUAL_VALID；
         请求必须绑定 rotation_id / gateway_id / new_key_id（防仅持有 K2 的一方自行推进旧钥退出）
      → 服务器返回 {challenge_id, rotation_id, gateway_id, new_key_id, dual_valid_epoch,
                      server_nonce, expires_at}
   b. Gateway 用 K2 签署基串：
      "AegisDrive.KeyActivation.v1" || challenge_id || rotation_id || gateway_id
      || new_key_id || dual_valid_epoch || server_nonce || expires_at
   c. Gateway 提交 POST .../activation-proof（含签名与证据）—— 必须由 K2 签名
   d. 服务器验证：challenge 未过期/未使用（nonce_records 复用）、K2 验签、基串字段一致
      → rotation=K2_ACTIVATION_PROVEN（k2_activation_proven_at 记录）
   —— 普通业务请求、遥测、后台测试请求均不得触发此状态迁移
   语义：**旧身份（K1）授权发起 + 新密钥（K2）证明接管**
5. K2_ACTIVATION_PROVEN → outbox#2 入队 EPOCH_FINAL_COMMIT{keyset={K2}}
6. 异步 final commit（inclusion proof 回写）：identity_epochs 插入 E+2（keyset_commitment({K2})）；
   E+1 标记 SUPERSEDED；K1=SUPERSEDED；rotation=COMPLETED；final_commit_* 字段回写
7. K1.not_after 到期 → K1=REVOKED
```

**承诺语义（F11）**：dual/final 是两个独立证据对象 + 两个独立 inclusion proof
（evidence_id/batch_id/leaf_hash/merkle_proof/anchor_tx_hash/block）。它们可能被纳入同一或不同
锚定批次——**不得宣称"一项承诺=一个独立链交易回执"**；系统证明的是「该纪元承诺证据被包含于
某已锚定 Merkle 批次」，而非「该承诺有一笔专属交易」。

### 1.4 失败场景矩阵（v0.3.1 按分阶段失败细化）

| 场景 | 处置 |
|---|---|
| K1 过渡期内冒用 | K1 RETIRING 期内有效；SUPERSEDED 后拒绝 |
| dual commit 证据失败（DB 写回/锚定失败） | DUAL_COMMIT_RETRYABLE_FAILED→重试；超限 DUAL_COMMIT_PERMANENT_FAILED；K2 不升 ACTIVE |
| final commit 证据失败 | FINAL_COMMIT_RETRYABLE_FAILED→重试；超限 FINAL_COMMIT_PERMANENT_FAILED；K1 保持 RETIRING（不静默转 SUPERSEDED），告警 |
| K2 激活挑战过期/未激活 | rotation 滞留 DUAL_VALID；告警；K2 仍可重发挑战 |
| 过渡超时（K1.not_after） | K1→REVOKED；K2 未激活→EXPIRED；重新轮换 |
| 离线期间 K1 过期 | K1→REVOKED；离线事件按 epoch+时间+time_assurance 验证 |
| 新钥注册后旧钥冒用 | 认证按有效 key 集校验 |
| 并发双 worker / 双轮换 | 唯一键+CAS+幂等；不产生双链证据 |

### 1.5 合约决策（RM1.1 定案）

- **方案 B（强制基线）**：纪元承诺作为证据（event_type=IDENTITY_EPOCH_COMMIT）进入现有
  EVIDENCE_BATCH/Merkle/Besu 锚定；认证权威 = MySQL KeyState/RotationTransaction；零部署。
- **方案 A（增强阶段）**：IdentityEpochRegistry 草案修正为：

```solidity
struct EpochCommitment {
    bytes32 entityPseudonym;        // 定类型；不可直接关联 VIN 的化名哈希
    uint64  identityEpoch;
    bytes32 activeKeysetRoot;       // 32B
    bytes32 credentialPolicyHash;   // 32B
    bool    revoked;
    uint64  effectiveFrom;
    uint64  effectiveUntil;
    bytes32 revocationCommitment;   // 撤销原因摘要（不存明文）
}
mapping(bytes32 => mapping(uint64 => EpochCommitment)) epochs;  // 历史纪元不覆盖
mapping(bytes32 => uint64) currentEpoch;
function commitEpoch(bytes32 entityPseudonym, uint64 epoch, bytes32 keysetRoot,
                     bytes32 policyHash, uint64 effectiveFrom, uint64 effectiveUntil)
    external onlyRole(GOVERNANCE_ROLE);
function revokeEpoch(bytes32 entityPseudonym, uint64 epoch, bytes32 reasonDigest)
    external onlyRole(GOVERNANCE_ROLE);
function resolveEpoch(bytes32 entityPseudonym, uint64 epoch)
    external view returns (EpochCommitment memory);
```
- **不采用 C**；不改现有 EntityIdentityRegistry。
- 审计结论维持：现合约单钥覆盖（EntityIdentityRegistry.sol:124-140），不能表达双钥有效。

## 2. 身份纪元与 KeySet 承诺（R-I）

### 2.1 identity_epochs（up57，v0.3.1 增加承诺字段）

```sql
CREATE TABLE IF NOT EXISTS identity_epochs (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  gateway_id VARCHAR(128) NOT NULL,
  identity_epoch INT NOT NULL,
  key_count INT NOT NULL,                          -- F6：绑定叶子数量（防 {K1,K2,K3} vs {K1,K2,K3,K3} 歧义）
  merkle_profile VARCHAR(32) NOT NULL DEFAULT 'AEGIS_KEYSET_MERKLE_V1',
  merkle_root VARCHAR(64) NOT NULL,                -- 用于 membership proof
  keyset_commitment VARCHAR(64) NOT NULL,          -- SHA-256("AegisDrive.IdentityKeySet.v1" || uint32_be(key_count) || merkle_root)
  keyset_json JSON NOT NULL,                        -- [ {key_id, purpose, fingerprint, fingerprint_algorithm, ...} ]
  credential_policy_hash VARCHAR(64) NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',     -- ACTIVE | SUPERSEDED
  commitment_source VARCHAR(32) NOT NULL,           -- EVIDENCE_ANCHOR（方案 B）| IDENTITY_EPOCH_REGISTRY（方案 A）
  evidence_id VARCHAR(128) NULL,                    -- 方案 B：承诺证据
  batch_id VARCHAR(128) NULL,
  merkle_proof_digest VARCHAR(64) NULL,
  effective_from DATETIME NOT NULL,
  effective_until DATETIME NULL,
  chain_tx_hash VARCHAR(128) NULL,
  chain_block_number BIGINT NULL,
  UNIQUE KEY uq_epoch (gateway_id, identity_epoch)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

### 2.2 KeySet 叶子与 Merkle 规则冻结（F6 定案）

```
leaf = SHA-256("AegisDrive.IdentityKeyLeaf.v1" || JCS(key_record))
key_record = { key_id, purpose, fingerprint, fingerprint_algorithm, credential_profile,
               algorithm_profile, key_version, not_before, not_after }
keyset_commitment = SHA-256("AegisDrive.IdentityKeySet.v1"
                            || uint32_be(key_count)
                            || merkle_root)
排序：按 purpose 的注册编号（identity_signing=1, ota_key_agreement=2, attestation_signing=3,
      transport_authentication=4）升序，再按 key_id 的 UTF-8 字节序升序
树规则：
  空集 merkle_root = SHA-256("AegisDrive.EmptyKeyset.v1")
  单叶 merkle_root = leaf
  奇数节点：复制最后一个叶子（与现有 merkle.go duplicate-last 一致）
  内部节点：inner = SHA-256("AegisDrive.IdentityKeyInner.v1" || left || right)
  哈希表示：原始字节拼接，输出 64 hex 小写
字符集冻结：
  key_id/purpose：ASCII 安全字符集 [a-zA-Z0-9._-]（注册枚举，禁 Unicode 空白/控制符）
  not_before/not_after：UTC RFC3339 固定毫秒；不存在时 JSON null
  fingerprint：小写 hex，禁止 0x 前缀；绑定 fingerprint_algorithm（SHA256/SM3）
golden vectors（F6 条件）：RM2 必须完成 Go 生成器 + 独立 Go 验证器；
  C++ 在车端阶段补齐；Solidity 在方案 A 启动时补齐
```

### 2.3 两次承诺落库（F11）

identity_epochs 每纪元一行（E+1、E+2 各自行）；outbox 事件 EPOCH_DUAL_COMMIT / EPOCH_FINAL_COMMIT
独立入队、各自生成 evidence 对象与 inclusion proof（evidence_id/batch_id/leaf_hash/merkle_proof/
anchor_tx_hash/block 回写，见 §1.1 up56 字段）。

## 3. 双域一致性（R-B）

### 3.1 纪元级快照 identity_epoch_chain_snapshots（up58，修订：不再 key 级）

```sql
CREATE TABLE IF NOT EXISTS identity_epoch_chain_snapshots (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  gateway_id VARCHAR(128) NOT NULL,
  entity_pseudonym VARCHAR(128) NOT NULL,
  identity_epoch INT NOT NULL,
  keyset_root VARCHAR(64) NOT NULL,
  keyset_commitment VARCHAR(64) NOT NULL,           -- F6：承诺（含 key_count）
  credential_policy_hash VARCHAR(64) NOT NULL,
  chain_status VARCHAR(32) NOT NULL,                -- ACTIVE | REVOKED | SUPERSEDED
  commitment_source VARCHAR(32) NOT NULL,           -- EVIDENCE_ANCHOR | IDENTITY_EPOCH_REGISTRY（F11）
  evidence_id VARCHAR(128) NULL,                    -- 方案 B：承诺证据引用
  batch_id VARCHAR(128) NULL,
  merkle_proof_digest VARCHAR(64) NULL,             -- membership proof 摘要
  chain_id VARCHAR(64) NOT NULL,
  contract_address VARCHAR(64) NOT NULL,
  block_number BIGINT NOT NULL,
  block_hash VARCHAR(64) NOT NULL,
  refreshed_at DATETIME NOT NULL,
  expires_at DATETIME NOT NULL,
  last_refresh_error TEXT NULL,
  UNIQUE KEY uq_epoch_snap (gateway_id, identity_epoch)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

### 3.2 认证四步校验（v0.3.1：按 commitment_source 分支）

```
1. DB KeyState 有效（gateway_keys.status ∈ {ACTIVE, RETIRING}）
2. key 属于当前/目标 epoch（identity_epochs.keyset_json 含该 key_id）
3. 本地重算 keyset_commitment（§2.2 冻结规则）
4a. commitment_source = EVIDENCE_ANCHOR（方案 B）：
    keyset_commitment 匹配快照且快照未过期，且校验 evidence inclusion proof
    （evidence_id/batch_id/leaf_hash/merkle_proof/anchor_tx_hash/block）
4b. commitment_source = IDENTITY_EPOCH_REGISTRY（方案 A）：
    keyset_commitment 匹配链上 resolveEpoch 返回
单钥审计：保存 Merkle membership proof（leaf + sibling path），不复制纪元状态到每把 key
```

### 3.3 Reconciler（同 v0.2 修正语义；按纪元遍历）

### 3.4 三值决策矩阵（F 定案，同 HLD D3 表；遥测/证据→ACCEPT_QUARANTINED）

### 3.5 隔离区（F8 定案）

```sql
quarantine_events(id, event_id, vehicle_id, gateway_id, reason,
                  source_payload_hash, received_at,
                  status /*IDENTITY_UNVERIFIED|REEVALUATION_PENDING|PROMOTED_OPERATIONAL|
                         PROMOTED_TRUSTED|DISCARDED|EXPIRED_UNRESOLVED*/,
                  key_id, identity_epoch, promoted_at, promoted_by)

quarantine_promotion_decisions(id, event_id, decision, identity_epoch, key_id,
                               snapshot_digest, policy_digest, time_assurance,
                               verifier_version, decision_evidence_id, decided_at)
```
**提升必须同时通过 12 项条件（全部满足才可提升）：**
1. 原始请求字节或 canonical payload 保持不变（source_payload_hash 复核）
2. 原始签名有效（按事件时 key 验签）
3. 原始 key_id 属于事件对应 Identity Epoch
4. KeySet membership proof 有效（§2.2 冻结规则）
5. 事件发生时密钥有效（epoch + not_before/not_after）
6. compromise_effective_at / revocation_effective_at 判断通过
7. time assurance 足以支持该结论（§6.4）
8. nonce、counter、boot session、重放检查通过
9. payload schema 与业务策略重新验证通过
10. 无重复提升、无重复消费（幂等唯一键）
11. 提升所用快照、策略、验证器版本全部记录（quarantine_promotion_decisions）
12. CAS 保证只有一个 promoter 能完成决策（`WHERE status IN (...)` 原子更新）

**状态语义：**
- PROMOTED_OPERATIONAL：可用于低风险运营分析，**不进入法规证据**
- PROMOTED_TRUSTED：历史身份/时间/签名/策略均得到证明，可进入可信证据管道
- EXPIRED_UNRESOLVED：超过保留窗口仍无法验证——不得静默删除或提升

**锚定规则：** 隔离数据本身不得作为可信事件锚定；可锚定「收到隔离数据」与「最终处置」两类
审计事件，二者必须显式标记为 quarantine evidence，不得与业务真值混淆。

## 4. RATS 执行见证（R-C）

### 4.1 五对象（up59；Result 绑定 9 字段）

```sql
attestation_results(
  id, evidence_id, result,                       -- CONFIRM | BLOCK | ESCALATE
  grade,                                         -- A0..A3（AegisDrive Project Assurance Grade）
  evidence_digest, freshness_nonce,
  reference_values_digest, endorsement_set_digest,
  appraisal_policy_digest,
  verifier_version, verifier_identity, appraised_at,
  appraisal_log JSON, generated_at)
```

### 4.2 保证等级（修订命名）

| 等级 | 定义 | 环境可达 |
|---|---|---|
| A0 | SELF_REPORTED（无签名自报） | ✅ |
| A1 | SIGNED_SOFTWARE_EVIDENCE | ✅ 现行 |
| A2 | **TEST-ENVIRONMENT INDEPENDENT WITNESS**（独立于 Gateway 进程的测试环境见证；可能同平台信任域） | ✅ 模拟器适配后 |
| A3 | HARDWARE-BACKED（TPM/HSM/TEE 或可信测量环境） | ❌ 仅模型占位 |

### 4.3 Appraisal 与任务状态（同 v0.2；等级命名按 4.2；Result 含 9 绑定字段）

## 5. Uptane-Aligned 元数据（R-H）

### 5.1 二维模型（up61）

```sql
uptane_metadata(
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  repository_type VARCHAR(16) NOT NULL,     -- IMAGE | DIRECTOR
  role_type VARCHAR(16) NOT NULL,           -- ROOT | TARGETS | SNAPSHOT | TIMESTAMP
  version INT NOT NULL,
  signed_json JSON NOT NULL,
  signatures JSON NOT NULL,
  expires_at DATETIME NOT NULL,
  metadata_length INT NOT NULL,
  consistent_snapshot BOOL NOT NULL DEFAULT FALSE,
  threshold INT NOT NULL,
  signing_key_ids JSON NOT NULL,
  delegation_version INT NULL,
  prev_meta_hash VARCHAR(64) NULL,          -- AegisDrive 审计扩展（不替代 Snapshot/Timestamp 版本哈希）
  published_at DATETIME NOT NULL,
  UNIQUE KEY uq_uptane (repository_type, role_type, version))
```
角色职责：IMAGE/TARGETS=镜像描述；DIRECTOR/TARGETS=车辆定制分配；ROOT=角色密钥与撤销；
SNAPSHOT/TIMESTAMP=版本与哈希关联（防 mix-and-match / 防冻结）。

### 5.2 验证器（同 v0.2；按 repository×role 验签 + 版本单调 + 阈值）

## 6. 离线补证（R-D）

### 6.1 JCS 编码（同 v0.2 冻结项）

### 6.2 签名格式定案（F3）

```
固定宽度 IEEE P1363 r‖s，P-256 → 64 字节；Base64URL 无填充；强制 low-S
现有 DER 请求签名（gateway_signature.go 现有格式）保留为 Legacy Profile（不迁移存量）
golden vectors（分阶段，与实施范围一致）：
  RM2：Go 签名编码器 + 独立 Go 验证器 golden vectors
  车端阶段：C++ P1363 r‖s 编解码 parity（当前车端仅契约，不列入 RM2 出口条件）
  现有 DER：Legacy Profile 回归测试
```

### 6.3 checkpoint 结构（v0.3 增补时间字段）

```json
{"domain":"AegisDrive.OfflineCheckpoint.v1","chain_tail_hash":"...","counter":"42",
 "boot_session_id":"...","key_id":"...","time_source":"TRUSTED_MONOTONIC",
 "last_online_anchor_at":"2026-08-03T12:00:00.000Z","server_receive_at":"2026-08-04T01:00:00.000Z",
 "created_at":"2026-08-04T00:00:00.000Z","signature":"..."}
```

### 6.4 时间可信度模型（F7 定案：强度递增编号，命名枚举）

| time_source | time_assurance（命名枚举，禁数值比较） | 可支持结论 |
|---|---|---|
| UNTRUSTED_WALL_CLOCK（普通系统时间） | **T0_UNTRUSTED** | 仅记录，不支持历史有效性判断 |
| TRUSTED_MONOTONIC（单调计数器） | **T1_ORDER_ONLY** | 证明同一 boot/session 内事件顺序（counter），不能直接比较 UTC 撤销时间 |
| LAST_ONLINE_ANCHOR（最近在线锚定） | **T2_BOUNDED_INTERVAL** | 证明事件发生在 [last_online_anchor_at, server_receive_at] 区间 |
| SECURE_CLOCK（可信安全时钟） | **T3_TRUSTED_ABSOLUTE** | 在时钟信任策略有效时，可直接比较 UTC 生效时间 |

业务逻辑必须使用命名枚举（T0_UNTRUSTED … T3_TRUSTED_ABSOLUTE），**禁止数值比较**
（如 `assurance >= T2`）以避免方向歧义。

**撤销历史判断规则（F7 定案）：**
```
T3：event_time < revocation_effective_at → 可证明发生于撤销前
T2：interval.upper < revocation_effective_at → 可证明发生于撤销前
    interval.lower >= revocation_effective_at → 发生于撤销后
    区间跨越撤销时间 → TEMPORAL_ASSURANCE_INSUFFICIENT
T1：仅当撤销事件也进入同一 monotonic chain 且可比较 counter 顺序时才能判断；否则不足
T0：始终不足
```
**必须额外检查：** boot session 变化、计数器回退、计数器溢出、最近在线锚点的签名、
服务器接收时间自身可信度、时钟策略版本。任一异常 → 降级到更弱等级或 TEMPORAL_ASSURANCE_INSUFFICIENT。

**撤销不追溯（条件性表述）：**
- 事件时间被可信约束（T2/T3 依场景）且证明事件先于 revocation_effective_at → 不追溯；
- 否则 → **TEMPORAL_ASSURANCE_INSUFFICIENT**（结果降级，不得宣称"撤销不追溯历史"）。

## 7. 法规证据编译器（R-E）

### 7.1 代码侧 Query Registry（up62，同 v0.2：禁 DB 存 SQL、禁 LIKE）

### 7.2 判定术语（同 v0.2 七枚举）

### 7.3 Assessor 审批（F4 定案）

```
普通草稿 verification → 单人审批（Assessor）
法规确认（SUPPORTED_BY_EVIDENCE 用于正式报告）、例外放行（exception）、召回有效性结论
  → 双人审批 + 职责分离（Assessor A 判定、Assessor B 复核，均记录 approver）
```

### 7.4 召回有效性报告（同 v0.2；结论需双人审批）

## 8. 链上 Schema 白名单（R-F，同 v0.2；隔离区锚定限制）

- 三类白名单 Schema 不变；隔离区数据不得进入 EVIDENCE_BATCH 锚定（§3.5）。

## 9. 测试设计（v0.3.1 增补）

| 模块 | 测试 |
|---|---|
| KeySet/Merkle | **Go 生成器 + 独立 Go 验证器 golden vectors**（F6：空集/单叶/三叶/奇数/排序稳定性）；keyset_commitment（key_count 绑定，{K1,K2,K3} vs {K1,K2,K3,K3} 可区分）；字符集/时间格式/fingerprint 大小写与 0x 拒绝 |
| 两次承诺/inclusion proof | dual/final 独立证据对象+独立 proof；**同一批次 vs 不同批次两种锚定路径**；proof 校验失败拒绝认证 |
| 轮换状态机 | **分阶段失败**：DUAL_COMMIT_*/FINAL_COMMIT_* 各自重试与终止；K2 激活挑战（过期/重放/错误 key 拒绝）；普通业务请求不得触发 final |
| 纪元快照 | 四步认证（4a/4b 分支）；membership proof 生成/验证；快照自然过期 vs 立即失效 |
| 三值决策/隔离区 | 矩阵逐格；**12 项提升条件逐项**（含"当前 Gateway 有效但事件时 K1 已泄露"拒绝用例）；6 状态流转；PROMOTED_OPERATIONAL 不进法规证据 |
| 时间可信度 | **T0–T3 命名枚举**（禁数值比较断言）；撤销判断四规则；boot/计数器异常降级 |
| JCS 签名 | r‖s Base64URL low-S golden；DER Legacy 共存回归 |
| Uptane 二维 | repository×role 验签；阈值；Snapshot/Timestamp 防混装/冻结 |
| Assessor | 单人/双人审批路径；职责分离断言 |
| 迁移 | up55-62 各自独立测试（新库逐迁移验证） |

## 10. 实施顺序（RM1.1 后；F5 开发基线定案）

```
F0  定案冻结（F1-F12 全部 ✅，v0.3.1）       → 出口：本文档评审通过（§0.1 冻结验收项全绿）
RM2 独立干净分支/worktree + 冻结可构建基线（不在 9586 条历史变更上堆码）
RM3 迁移 up55-62 分批（每批独立测试）+ StateMachineRegistry 接线
RM4 密钥轮换闭环（两次承诺；方案 B 锚定）
RM5 纪元快照 + Reconciler + 三值矩阵 + 隔离区
RM6 RATS 见证（五对象 + 9 绑定 Result + 保证等级接入 OTA 判定）
RM7 离线补证（JCS + r‖s + 时间可信度）
RM8 Uptane 元数据（二维 + 验证器）
RM9 法规编译器（Query Registry + 双人审批 + 报告）
RM10 全栈实证（攻击实验 + PROVISIONAL 性能测量；等级上限 A2 如实标注）
```

---

*DD 评审项（待闭环）：F6 KeySet Merkle 规则冻结确认；F7 time_source→T0-T3 映射表确认；F8 隔离区提升流程确认；§1.3 轮换流程中 K2 首次成功认证的判定点（谁观察、什么事件）。*
