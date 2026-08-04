# AegisDrive ISE-R 需求分析（Requirements Analysis）v0.3.1

> 版本：v0.3.1（2026-08-04）| 状态：RM1.1 FINAL FREEZE 定稿 | 范围：云端改造（车端仅契约）
> v0.3 修订要点（RM1.1 语义冻结）：
> 1. 合约方案定案：**B（分层承诺）为当前强制实施基线，A（IdentityEpochRegistry）为后续增强，不采用 C**；
> 2. Identity Epoch 完整**两次承诺**（进入双钥纪元 + 完成旧钥退出），单次提交不足以闭环；
> 3. **KeySet Root 叶子绑定用途与有效期**（JCS 叶子 + 冻结 Merkle 规则），并绑定 golden vectors；
> 4. 快照改为**纪元级** identity_epoch_chain_snapshots（不再 key 级伪装链状态）；
> 5. 操作决策引入三值 **ACCEPT_TRUSTED / ACCEPT_QUARANTINED / BLOCKED**，遥测/证据隔离接收；
> 6. 离线事件引入**时间可信度模型**（time_source / time_assurance），撤销不追溯改为条件性结论；
> 7. 保证等级明确为 **AegisDrive Project Assurance Grade**（非 RFC 9334 官方等级），A2 更名；
> 8. Uptane 模型区分 **repository_type × role_type** 二维；
> 9. 迁移拆分 **up55–up62**，每迁移独立测试；
> 10. 性能指标改为 **PROVISIONAL PERFORMANCE TARGET**（含测量条件）。
> v0.3.1 修订要点（RM1.1 FINAL FREEZE，F1–F12 全部定案）：
> 11. **F9** 轮换状态机含 FINAL_COMMIT 阶段与分阶段失败态（DUAL_COMMIT_*/FINAL_COMMIT_*）；
> 12. **F10** K2 显式激活证明（activation-challenge / activation-proof，challenge-response，普通业务请求不得触发）；
> 13. **F11** 方案 B 承诺 = 证据 inclusion proof（evidence/batch/leaf/merkle_proof/anchor），非单项 tx 回执；
> 14. **F12** fingerprint 绑定 fingerprint_algorithm + public_key_format，UNIQUE(fingerprint_algorithm, fingerprint)；
> 15. **F6** keyset_commitment（key_count 绑定，防 {K1,K2,K3} vs {K1,K2,K3,K3} 歧义）；
> 16. **F7** 时间可信度 T0–T3 强度递增命名枚举（T0_UNTRUSTED…T3_TRUSTED_ABSOLUTE，禁数值比较）；
> 17. **F8** 隔离区 12 项提升条件 + 6 状态 + quarantine_promotion_decisions。

---

## 1. 背景与核心定位

**ISE-R：面向车辆长生命周期的软件、身份和执行状态的法规可计算安全保证架构。**
（定位、六要素、单一权威来源原则同 v0.2；Authority Ownership Matrix 见 v0.2 §1.1，保持不变。）

## 2. 术语与角色（v0.3 增补）

| 术语 | 定义 |
|---|---|
| 两次承诺 | 轮换产生两次纪元变化：进入双钥纪元 E+1（dual commit）与完成纪元 E+2（final commit） |
| KeySet Root | 有效密钥集合叶子（JCS 绑定用途/有效期）的 Merkle 根；规则冻结含 golden vectors |
| ACCEPT_QUARANTINED | 接收但不信任：身份未验证数据进入隔离区，不参与业务决策/法规报告/可信锚定 |
| time_assurance | 事件时间可信等级 T0–T3（依 time_source 判定） |
| TEMPORAL_ASSURANCE_INSUFFICIENT | 事件时间无法被可信约束到撤销生效前时的判定结果 |
| AegisDrive Project Assurance Grade | 项目自定义保证等级（非 RFC 9334 官方等级） |
| repository_type × role_type | Uptane 仓库维度（IMAGE/DIRECTOR）与角色维度（ROOT/TARGETS/SNAPSHOT/TIMESTAMP） |

## 3. 范围界定

同 v0.2；**补充**：方案 A（IdentityEpochRegistry 合约）不在本阶段实施范围（增强阶段）；
本阶段链上纪元承诺以现有 EVIDENCE_BATCH 锚定方式表达（方案 B）。

## 4. 功能需求（v0.3 修订处标注）

### R-A 密钥生命周期

| ID | 需求（修订） | 优先级 |
|---|---|---|
| FR-A1 | KeyState 状态机（同 v0.2） | M |
| FR-A2 | RotationTransaction 状态机（v0.3.1：含 **FINAL_COMMIT 阶段与分阶段失败**）：REQUESTED→K2_PROOF_VERIFIED→DUAL_COMMIT_PENDING→DUAL_VALID→**K2_ACTIVATION_PROVEN**→FINAL_COMMIT_PENDING→COMPLETED；失败态 DUAL_COMMIT_*/FINAL_COMMIT_* 分阶段；**K2 激活仅由显式 activation-proof 达成（challenge-response），普通业务请求不得触发** | M |
| FR-A3 | 轮换接口：K1 签名请求 + K2 公钥/PoP；**激活挑战接口（activation-challenge/activation-proof）**；K1/K2 双钥过渡窗口 | M |
| FR-A4 | **链上承诺（修订）**：当前强制基线=方案 B（纪元承诺以证据进入现有 Merkle/Besu 锚定）；方案 A=后续增强（新 IdentityEpochRegistry）；不采用 C，不改 EntityIdentityRegistry | M |
| FR-A5 | 紧急撤销本地即时生效（同 v0.2） | M |
| FR-A6 | 密钥用途分离（同 v0.2） | M |
| FR-A7 | HKDF 化（同 v0.2） | M |
| FR-A8（新） | **身份签名密钥不得跨 Gateway 复用**：gateway_keys **UNIQUE(fingerprint_algorithm, fingerprint)** + public_key_format 字段（v0.3.1：指纹绑定摘要算法，防国密/国际共存时按长度猜算法） | M |

### R-B 双域一致性

| ID | 需求（修订） | 优先级 |
|---|---|---|
| FR-B1 | **纪元级快照**（修订 v0.3.1）：identity_epoch_chain_snapshots（含 keyset_commitment/commitment_source/evidence_id/batch_id/merkle_proof_digest）；认证四步（DB KeyState + key 属 epoch + 本地重算 keyset_commitment + **方案 B 校验证据 inclusion proof** / 方案 A 校验 resolveEpoch）；单钥审计用 Merkle membership proof | M |
| FR-B2 | **三值决策**（修订 v0.3.1）：ACCEPT_TRUSTED / ACCEPT_QUARANTINED / BLOCKED；隔离区 6 状态 + **12 项提升条件**（事件时身份/密钥/时间/签名/策略全验证，非仅"当前有效"）；PROMOTED_OPERATIONAL 不进法规证据；隔离数据不锚定（仅锚定"收到/处置"审计事件） | M |
| FR-B3 | Reconciler（同 v0.2 修正：链查询失败不立即失效快照，保留自然过期+CHAIN_REFRESH_FAILED；明确分叉才失效） | M |
| FR-B4 | 分叉告警证据（同 v0.2） | M |

### R-C 执行见证

| ID | 需求（修订） | 优先级 |
|---|---|---|
| FR-C1 | RATS 角色分离（同 v0.2） | M |
| FR-C2 | Appraisal 按 Reference Values 精确匹配（同 v0.2） | M |
| FR-C3 | **保证等级（修订）**：明确为 **AegisDrive Project Assurance Grade**（非 RFC 9334 官方等级）；A2 更名 **TEST-ENVIRONMENT INDEPENDENT WITNESS**（独立于 Gateway 进程，但可能同平台信任域）；软件环境上限 A2 | M |
| FR-C4 | **Attestation Result 绑定**（新增）：evidence_digest / freshness_nonce / reference_values_digest / endorsement_set_digest / appraisal_policy_digest / verifier_version / verifier_identity / appraised_at —— 保证可复现 | M |
| FR-C5 | 无观察源=PENDING_ASSURANCE；成功语义分级（同 v0.2） | M |
| FR-C6 | 冲突检测（同 v0.2） | M |

### R-D 离线补证

| ID | 需求（修订） | 优先级 |
|---|---|---|
| FR-D1 | JCS 编码（同 v0.2）；**签名格式定案（新增）**：固定宽度 P1363 r‖s（P-256=64 字节）Base64URL 无填充 + 强制 low-S；现有 DER 请求签名保留为 Legacy Profile | M |
| FR-D2 | 云端验证（连续性/counter/会话/密钥当时有效，同 v0.2） | M |
| FR-D3 | **时间可信度模型（v0.3.1：强度递增命名枚举，禁数值比较）**：T0_UNTRUSTED（普通系统时间）/ T1_ORDER_ONLY（单调计数器）/ T2_BOUNDED_INTERVAL（最近在线锚定）/ T3_TRUSTED_ABSOLUTE（可信安全时钟）；事件记录 last_online_anchor_at/server_receive_at/monotonic_counter/boot_session_id | M |
| FR-D4 | **撤销不追溯改为条件性（修订）**：T3 直接比较、T2 区间判定（区间跨越撤销时间→TEMPORAL_ASSURANCE_INSUFFICIENT）、T1 仅当撤销同链可比较 counter、T0 始终不足 | M |
| FR-D5 | 补证幂等+延迟锚定（同 v0.2）；隔离区数据不得锚定为可信事件 | M |

### R-E 法规证据编译器

| ID | 需求（修订） | 优先级 |
|---|---|---|
| FR-E1 | 代码侧 Query Registry（同 v0.2） | M |
| FR-E2 | 执行记录（同 v0.2） | M |
| FR-E3 | 判定术语 7 枚举（同 v0.2） | M |
| FR-E4 | 标准注册表（同 v0.2） | M |
| FR-E5 | **Assessor 审批（定案）**：普通草稿单人；**法规确认、例外放行、召回有效性结论必须双人审批且职责分离** | M |
| FR-E6 | 证据包+召回报告（同 v0.2） | S |

### R-F 数据合规 / R-G 算法 Profile / R-H Uptane / R-I 身份纪元 / R-J 法规版本

| ID | 需求（修订） | 优先级 |
|---|---|---|
| FR-F1 | 链上 Schema 白名单（同 v0.2） | M |
| FR-F2 | MinIO 分级/删除证明（同 v0.2） | M |
| FR-G1 | 凭证 Profile（同 v0.2：RAW_PUBLIC_KEY_V1 现行；其余模型+替身） | M |
| FR-G2 | 算法 Profile 版本化/退役（同 v0.2） | M |
| FR-H1 | **Uptane 模型（修订）**：repository_type（IMAGE/DIRECTOR）× role_type（ROOT/TARGETS/SNAPSHOT/TIMESTAMP）二维；Director Repository 的 Targets 负责车辆定制分配，Image Repository 的 Targets 负责镜像描述；字段含 expires_at/metadata_length/consistent_snapshot/threshold/signing_key_ids/delegation_version/repository_type | M |
| FR-H2 | 发布/分发角色分离（同 v0.2） | M |
| FR-H3 | Uptane-Aligned 声明（同 v0.2） | M |
| FR-I1 | identity_epoch/credential_generation/compromise_effective_at/revocation_effective_at（同 v0.2） | M |
| FR-I2 | 事件时间语义按 T0-T3 分级（见 FR-D4） | M |
| FR-I3 | 链上最小化承诺字段（同 v0.2） | M |
| FR-J1/J2 | 法规版本化 + Assurance Case（同 v0.2） | M |

## 5. 非功能需求（修订）

| NFR | 要求 |
|---|---|
| 性能 | **PROVISIONAL PERFORMANCE TARGET**（非承诺指标）：认证缓存命中 <2ms（p50，热缓存）、Reconciler 60s、补证 ≥200 events/s；**必须注明测量条件**：分位数（p50/p95/p99）、并发量、单事件体积、MySQL 数据规模、Besu 部署距离、测试机器配置、冷/热缓存——形成可复现验收前不得作为硬指标 |
| 安全 | 撤销本地即时；签发 fail-secure；安全关键命令（见 §6 清单）在快照失效时禁止降级执行 |
| 可用性 | 三值决策（ACCEPT_TRUSTED/QUARANTINED/BLOCKED）；隔离区不参与业务决策 |
| 可审计 | Result 绑定 9 字段；判定可复现（implementation_commit + result_hash） |
| 算法敏捷 | Profile 版本化；JCS 签名 P1363 r‖s 定案；DER 保留 Legacy |
| 事件时间 | T0-T3 分级；TEMPORAL_ASSURANCE_INSUFFICIENT |
| 兼容 | 现有合约不改；方案 B 零部署；不破坏现有链路 |

## 6. 安全关键命令清单（评审决定 2，定案）

以下操作**在身份快照失效时一律禁止降级执行**（BLOCKED 或审批降级模式）：
1. 远程车控（解锁/启动/限速等）
2. 诊断写入（ECU 诊断服务写操作）
3. 标定/配置写入（标定参数、VIN 写等）
4. OTA 安装与回滚（含召回升级）
5. 密钥与凭证变更（轮换/撤销除外——撤销见 fail-safe 条款）
6. 数字钥匙授权（含续期/吊销后的重新授权）
7. 信任策略变更（策略版本、Profile、评审参数）

## 7. 数据需求（修订：迁移拆分）

| 迁移 | 内容 |
|---|---|
| up55 | gateway_keys（含 fingerprint 全局唯一约束） |
| up56 | key_rotation_transactions（含两次承诺字段） |
| up57 | identity_epochs |
| up58 | identity_epoch_chain_snapshots（纪元级） |
| up59 | attestation core（evidence/reference_values/endorsements/policies/results） |
| up60 | offline evidence（offline_checkpoints + time_assurance 字段） |
| up61 | uptane metadata（repository×role 二维） |
| up62 | compliance registry（standards/requirements/controls/verifications/recall_campaigns） |

每迁移独立测试；不与 08-02 基线混叠。

## 8. 约束与假设

1. 车端 C++ 暂不改（契约先行：JCS 事件、密钥用途、HKDF、P1363 r‖s）。
2. **合约（定案）**：方案 B 为当前强制实施基线（纪元承诺→证据→Merkle/Besu 锚定）；方案 A（IdentityEpochRegistry，bytes32/uint64 + 历史纪元不覆盖）为增强阶段；不改 EntityIdentityRegistry；不采用 C。
3. 软件环境保证等级上限 A2（TEST-ENVIRONMENT INDEPENDENT WITNESS）；A3 仅模型占位。
4. 不引入新外部依赖（JCS/HKDF 实现需评审，golden vectors 先行）。
5. RM2 起在**独立干净分支/worktree** 上实施（评审决定 5），先冻结可构建基线。

## 9. 需求追踪矩阵（同 v0.2 结构，条目按本节修订号更新）

| 需求组 | 上游 | 主要落点 |
|---|---|---|
| FR-A（含 A8） | GB 44495 密钥保护；NIST SP 800-56C | gateway_keys/rotation_transactions/outbox |
| FR-B（三值） | GB 44495；R155 | 中间件/reconciler/隔离区 |
| FR-C（等级+Result） | GB 44496；RATS RFC 9334（架构参考） | attestation 对象/ota worker |
| FR-D（时间可信度） | GB 44496 事件记录 | JCS 编码/验证器 |
| FR-E（双人审批） | GB 44495/44496、GB/T 45493、21434、R155/R156 | query registry/报告 |
| FR-F | 汽车数据安全管理规定 | schema 白名单/MinIO |
| FR-G/H/I/J | 国标；Uptane 2.1.0 | profile/uptane 元数据/epoch |

---

**RM1.1 冻结结论（v0.3.1）：** F1–F12 已全部定案并落入文档（见 DD §0/§0.1）。
方案 A（IdentityEpochRegistry）的启动属于后续增强里程碑决策，不构成本阶段 RM2 实施阻断项。
本阶段以方案 B（证据 inclusion proof 锚定）为强制基线。

```text
RM1.1 FINAL FREEZE = PASS
READY_FOR_RM2 = YES
```
