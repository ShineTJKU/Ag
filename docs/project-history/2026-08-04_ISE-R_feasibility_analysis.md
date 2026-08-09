# AegisDrive ISE-R 法规可计算可信闭环 —— 体系架构改造可行性分析

> 日期：2026-08-04 | 性质：只读可行性分析（未修改任何代码）
> 定位：面向 GB 44495—2024 / GB 44496—2024 / GB/T 45493—2025 与 ISO/SAE 21434、UN R155/R156、ISO 24089 的
> 智能网联汽车「身份—状态—执行—证据」一体化可信闭环平台（ISE-R）
> 原则：可行性结论全部锚定当前仓库真实代码（EXISTING 附 FILE:FUNCTION:LINE）；未实现项一律标注 PROPOSED，
> 不因项目定位背书。

---

## 0. 执行摘要

| 模块 | 现状基础 | 可行性判定 | 核心风险 |
|---|---|---|---|
| M1 密钥安全基础（KeyProvider/DPAPI/密钥分离/KDF） | 明文 JSON 私钥、BCrypt 生成、简化 KDF | **FEASIBLE**（软件态；DPAPI 可增量落地） | 密钥分离需 DB 多密钥模型 |
| M2 身份生命周期闭环（mTLS/链快照/双域一致性/轮换） | 请求签名+nonce+8 门禁；链上登记 ACTIVE 需真实 receipt | **PARTIAL**（轮换/双域一致性可行；mTLS 全新建） | 双域一致性必须 fail-closed，风险高 |
| M3 状态与执行见证（领域状态机/安装证明/独立见证） | 中央状态机死代码；版本真值 Gateway 单写 | **PARTIAL**（独立见证需模拟器改造） | 执行真值归属重构，破坏面大 |
| M4 离线补证（分层离线证据链） | offline_outbox 仅 ingress 数据；证据哈希链工具已有 | **FEASIBLE**（增量闭环；是最大研究增量） | 车端时钟/会话连续性语义需严谨 |
| M5 法规可计算证据（合规编译器/四维追踪） | 证据表+锚定链完备；零合规代码 | **FEASIBLE**（纯应用层，数据源齐备） | 条款矩阵人工录入量大 |
| M6 数据合规（链上最小化） | 链上已只存哈希/根，无 VIN/个人数据 | **FEASIBLE**（现状已基本满足，需固化校验+删除证明） | 删除证明语义需设计 |
| M7 密码敏捷双 Profile（国际/国密） | P-256/SHA-256/AES-256-GCM，简化 KDF | **CONDITIONAL**（Profile 机制可行；SM2/SM3/SM4 为长周期工作） | 国密库与 C++ 双端实现量大 |

**总体判定：ISE-R 主线在现有代码基上整体 FEASIBLE（6/7 模块可行或部分可行），
其中 M4 离线补证 + M5 法规编译器是投入产出比最高、且与现有"诚实锚定"资产最互补的两项。**

---

## 1. 现状基线盘点（代码事实，非设计文档）

### 1.1 已实现能力（可作为 ISE-R 地基）

| 能力 | 证据 |
|---|---|
| 身份注册：一次性 token + ECDSA P-256 PoP + 真实公钥 + 服务端 fingerprint 重算 | vehicle.go:280-607 |
| 链上身份登记（真实公钥、64-hex 指纹、SPKI PEM；ACTIVE 需真实 receipt） | outbox.go:360-455, 577-616；up54 |
| 请求签名认证：ECDSA P-256 + 时间戳 + nonce 一次性 + 8 项 MySQL 门禁 | gateway_signature.go:60-195 |
| 治理注册/撤销（DB+链双写） | governance.go:144-350 |
| OTA：MinIO 分块存储、Manifest/checksums、Campaign/任务、KeyGrant ECDH 信封 | otasvc/service.go；ota.go:474-687；gateway_wrap.go:31-77 |
| 证据：签名上报、哈希链、Merkle 聚合、崩溃安全锚定、verify-integrity/onchain-merkle | evidence worker/anchor worker；verify-onchain-merkle |
| 车端：BCrypt 生成 P-256、ECDSA 签名、OTA 安装上报、ingress HMAC + offline_outbox | gateway_identity_manager.cpp:137-244；ingress_client.cpp:24-73 |

### 1.2 与 ISE-R 目标直接相关的现状缺口（逐项有代码证据）

| 缺口 | 代码证据 | 影响 |
|---|---|---|
| 私钥明文 JSON 落盘（无加密/HSM/TPM） | gateway_identity_manager.cpp:176-185（d_b64 明文）、:400-416 | M1 首要修复 |
| 同一 P-256 密钥对用于 ECDH（生成）与 ECDSA（签名） | gateway_identity_manager.cpp:140（ECDH_P256 生成）、:218（ECDSA_P256 签名同一 d 值） | 密钥用途未分离 |
| CEK 封装 KDF 为 SHA-256(sharedSecret‖context) | gateway_wrap.go:70-77 | 非标准 KDF |
| 无 mTLS / 传输层 TLS（cloud-api 纯 HTTP） | main.go:191-220 ListenAndServe 无 TLS | M2 |
| 认证决策零链上读取（BLOCKCHAIN=AUDIT ONLY） | gateway_signature.go 无链上调用 | M2 双域一致性 |
| 密钥轮换死表（key_rotation_events 无写入、无 handler） | migrations.go:1715；security_regression_test.go:92 | M2 |
| 中央状态机死代码（IsValidTransition 无生产调用） | statemachine.go（仅自测引用） | M3 |
| 版本真值由 Gateway 自报单写（simulator_result 单源） | evidence.go:136-158 | M3 |
| 车端离线仅 ingress 数据队列，无证据哈希链/签名 checkpoint | ingress_client.cpp:24-73；offline_recovery.cpp（占位符） | M4 |
| 零合规/法规代码（无 GB/标准条款映射） | 全仓搜索 compliance/44495 无实现 | M5 |

---

## 2. ISE-R 总体架构与数据域划分

```
                     ┌───────────────────────────┐
                     │ Compliance Evidence      │  ← M5 新增
                     │ Compiler / Recall Dossier │
                     └──────────────▲────────────┘
                                    │ Evidence & Traceability
┌──────────────┐          ┌─────────┴──────────┐
│ Vehicle/GW   │          │ Cloud Control Plane │
│ KeyProvider  │◄─mTLS─►  │ Identity Verifier  │  ← M2 双域一致性
│ Request Sign │          │ Policy Engine      │
│ OTA Agent    │          │ Domain StateMachine│  ← M3（现为死代码）
│ Attestation  │          │ OTA/KeyGrant       │
│ Offline Log  │          │ Evidence Ingest    │  ← M4 补证
└──────┬───────┘          └───────┬──────┬─────┘
       │                   MySQL Truth  MinIO Evidence
       │                   （业务真值）  （原始证据，境内）
       └── Signed Evidence ──┘          │
                                 Merkle Aggregation
                                        ▼
                          Besu Consortium Chain（跨主体信任根，最小化承诺）
```

**数据域原则（可立即写入架构文档，无需改代码）**：
- MySQL = 业务真值（身份/绑定/授权/任务/证据元数据）
- 车端 = 执行真值（安装结果、测量值——需 M3 加固其独立性）
- MinIO = 原始证据（分级分类、加密、保留期、可删除）
- Besu = 跨主体信任根（身份/策略/证据批次根的不可抵赖承诺）
- 法规编译器 = 合规可验证性（M5）

---

## 3. 逐模块可行性分析

### M1 密钥安全基础（R3，优先级最高）

**现状**：车端私钥明文 JSON；密钥对同时用于 ECDH 生成与 ECDSA 签名；KDF 简化。

**改造目标**：
```
KeyProvider
 ├─ SoftwareEncryptedProvider（DPAPI / 加密 keystore）
 ├─ TPM2Provider / PKCS11HSMProvider（可插拔，不伪称已具备）
 └─ AUTOSARCryptoAdapter
```

| 子项 | 可行性 | 分析 |
|---|---|---|
| DPAPI 私钥加密 | **FEASIBLE** | Windows 端已有 BCrypt 上下文（gateway_identity_manager.cpp:137-244），DPAPI（CryptProtectData）为系统 API；改造集中在密钥读写两处（:316-330, :393-416），可保留现有 JSON 结构、加密 d_b64 字段。Linux 端用加密 keystore（AES-GCM 包裹，口令/密钥文件）。纯软件态，如实标注 |
| KeyProvider 抽象 | **FEASIBLE** | C++ 接口层新建；现有 `generate_gateway_keypair_json`/`sign_ecdsa_p256_sha256` 可重构为 provider 方法，行为测试可覆盖（现有 identity 测试资产可复用） |
| 密钥用途分离 | **PARTIAL** | 需要四把密钥：身份签名(ECDSA)/OTA协商(ECDH)/安装见证(Attestation)/mTLS(证书)。DB 侧 gateway_identities 单行模型不支持多密钥 → 需要密钥子表（见 §4）。C++ profile.json 结构需扩展（key_bundle）。属中等规模重构，但各用途密钥生成均为现成 BCrypt 调用 |
| 标准 KDF（HKDF-SHA-256） | **FEASIBLE** | gateway_wrap.go:70-77 替换为 HKDF；**关键约束**：C++ 解封装端需同步实现（双端 golden vector 测试，复用现有跨语言 parity 测试模式）。建议与算法 Profile（M7）绑定版本化，兼容旧封装 |
| 敏感日志清理 | **FEASIBLE** | 全仓搜索 private key/密钥打印点，审计后清除 |

**复杂度**：中 | **风险**：低-中（DPAPI 仅 Windows，Linux 需软件 keystore；不改变网络协议）
**依赖**：无外部依赖 | **对现有功能影响**：低（仅车端密钥读写路径 + KeyGrant 解封装）

### M2 身份生命周期闭环（R4）

| 子项 | 可行性 | 分析 |
|---|---|---|
| mTLS | **PARTIAL** | cloud-api 现为纯 HTTP（main.go:191-220）；需证书体系（CA/签发/信任库）全新建 + Gateway 证书密钥。建议**先做反代 TLS（网关侧）+ 应用层签名保留**，mTLS 作为纵深加固第二阶段（证书签发可与 enrollment 合并：enrollment 返回证书，但注意"证书"与"签名身份"双轨一致性设计） |
| 链身份快照 + 本地验证缓存 | **FEASIBLE** | Besu registry 已具备只读查询基础（registry.go 读方法可扩展 resolveEntity）；缓存层新建（快照 + 区块高度 + TTL）。**设计要点**：普通请求走缓存快照，高风险请求强制链上确认（"双域信任一致性验证"） |
| 双域一致性检查（MySQL vs 链） | **PARTIAL→FEASIBLE** | up54 已提供 chain_registration_status/tx/block 列作为水位；新增 Reconciler worker（模式可复用 anchor/outbox worker 的轮询+状态机框架）比对 DB 状态与链上实体状态；不一致 → 普通请求 DENY/降级、高风险 BLOCKED + 告警证据。**这是最有研究价值且工程量可控的一项** |
| 密钥轮换（双钥过渡） | **PARTIAL** | 现有资产：key_rotation_events 空表（up21）、合约 rotateKey 签名（contracts.go:196）、outbox 通用机制、PoP 验签工具。需新建：轮换 handler（K1 签名请求 + K2 PoP）、outbox 新 subject、双钥过渡状态（DUAL_VALID）与 DB 多密钥模型、C++ 轮换命令。覆盖 8 类失败场景（§设计文）需状态机支撑（M3） |
| 紧急撤销/恢复 | **PARTIAL** | 撤销已有（governance.go:277-350）；恢复/找回机制全新建（设备离线期间过期、重新绑定流程） |

**复杂度**：高（含 mTLS 与轮换） | **风险**：中-高（双域一致性 fail-closed 策略若实现不当会造成可用性事故；轮换中断场景多）
**依赖**：M1（密钥分离）、M3（状态机）| **对现有功能影响**：中（认证中间件增加缓存与一致性门禁，需充分回归）

### M3 状态与执行见证（R5）

| 子项 | 可行性 | 分析 |
|---|---|---|
| 领域状态机落地 | **PARTIAL** | 现有 statemachine.go 为死代码（无生产调用）。两条路径：① 接入现有 IsValidTransition（复用其转换表）；② 重构为领域状态机（Identity/Key/OTA Release/Campaign/Task/Evidence/Anchor/Recall 各域独立）。建议**按域拆分重建**，先接 OTA 域（状态转换已由 SQL 门控，迁移风险可控），再扩展 Recall 域 |
| InstallationAttestation | **PARTIAL** | gateway_ota_runtime.cpp 上报链可扩展字段（previous/target version、manifest_hash、installed_image_hash、boot_measurement、result）；Attestation 密钥（M1）签名；**注意**：当前版本真值由 simulator_result 单写（evidence.go:136-158），需先建立独立版本源（M3 下一条） |
| 独立执行见证 | **PARTIAL** | vehicle-simulator 无认证（首轮审计确认：明文 JSON 状态、无认证）→ 需：模拟器加认证（复用 gateway_signature 模式）+ 版本/槽位真值独立于 Gateway 上报；云端仅当"Gateway 声明 + 独立观察"一致时才确认成功（EVIDENCE_CONFLICT 状态）。**风险**：模拟器与 Gateway 同进程/同库问题需先分离（当前 vehicle-simulator 为独立进程，是加分项） |
| 升级后健康验证/回滚证明 | **NOT_IMPLEMENTED**（全新） | 车端健康检查命令 + 回滚记录上报；可复用现有 Evidence 上报管道 |

**复杂度**：高 | **风险**：高（执行真值归属重构 = 现有 OTA 验收链路的行为变化，需与 08-02 修复基线协同回归）
**依赖**：M1（Attestation 密钥）、模拟器改造 | **对现有功能影响**：高（OTA 成功判定语义变化，前端/验收测试需同步）

### M4 离线补证（核心创新点，优先级高）

**现状**：ingress_client.cpp:24-73 的 offline_outbox 只是"上报失败→追加 ndjson"，无哈希链、无签名、无补发。

**改造目标（分层离线证据链）**：
```
车端: Event → Canonical Encoding → Hash Chain → Signed Checkpoint → 加密本地证据库
恢复网络: Signed Checkpoint → Cloud 验证签名与连续性 → Merkle Batch → Besu Anchor → receipt
```

| 子项 | 可行性 | 分析 |
|---|---|---|
| 车端哈希链 + 签名 checkpoint | **FEASIBLE** | C++ 侧 evidence_policy.cpp 已有哈希/签名工具；新建 offline_evidence_chain 模块（previous_hash/event_hash/monotonic_counter/logical_time/boot_session_id/key_id/signature）。签名用 M1 Attestation 密钥 |
| 云端补证验证 | **FEASIBLE** | 验证器新建（连续性/计数器单调/会话切换合法/密钥当时有效/撤销不追溯历史）；可复用 evidence ingest worker 框架 + Merkle 批处理 + anchor（全链路现成） |
| 本地加密证据库 | **FEASIBLE** | 文件格式新建；加密用 AES-GCM（现成工具）；与 offline_outbox 分离或升级 |
| 与身份有效期结合 | **FEASIBLE** | checkpoint 的 key_id → gateway_identities 有效期查询（认证门禁逻辑可复用） |

**研究价值**：这是"日志哈希上链"的实质性升级——**身份绑定 + 状态连续性 + 延迟锚定补证**三者结合。
**复杂度**：中 | **风险**：中（车端时钟/逻辑时间语义、补证去重与幂等——可复用 outbox 幂等模式）
**依赖**：M1（Attestation 密钥）、部分 M3（事件模型规范）| **对现有功能影响**：低（新增模块，不触碰现有 OTA 链路）

### M5 法规可计算证据（Compliance Evidence Compiler，核心创新点，优先级高）

| 子项 | 可行性 | 分析 |
|---|---|---|
| 证据查询层 | **FEASIBLE** | 全部输入源已在 MySQL：身份/轮换（gateway_identities、key_rotation_events）、OTA（releases/campaigns/tasks）、KeyGrant（ota_key_grants）、证据（evidence_events/batches/anchors）、撤销（operator_audit_logs/governance）——**数据齐全，纯应用层聚合** |
| 条款矩阵（GB 44495/44496、GB/T 45493、21434、R155/R156） | **FEASIBLE** | requirement_id/applicable/control/test_case/evidence_query/verification_result/exception/approver 表结构新建（迁移）+ 人工录入首批条款（建议每标准 20-40 条核心条款） |
| 判定语义 | **FEASIBLE** | SATISFIED_BY_EVIDENCE / PARTIALLY_SUPPORTED / NOT_IMPLEMENTED / NOT_TESTED / BLOCKED / NOT_APPLICABLE——直接复用"不得伪造 PASS"原则（与项目既有审计文化一致），判定由证据查询结果驱动，非人工勾选 |
| 报告生成 | **FEASIBLE** | 按标准输出证据包（Markdown/JSON）；可导出为交付物 |
| OTA 召回有效性报告（GB/T 45493） | **PARTIAL** | 依赖 M3 的 InstallationAttestation/覆盖率数据；召回台账（范围/分批/未成功清单/线下召回）需新建 Recall 域状态机（M3） |

**复杂度**：中（数据层低、条款录入工作量大）| **风险**：低（纯新增应用层，不触碰业务链路）
**依赖**：M3（召回/安装证据成熟后报告才有意义）；但**矩阵与追踪骨架可先行**（用现有证据）
**对现有功能影响**：低 | **研究价值**：高——"法规条款—安全控制—测试用例—运行证据四维追踪"，把合规从"附录对照表"变为"可执行状态机+自动判定"

### M6 数据合规（链上最小化）

**现状核查（好消息）**：链上 EntityIdentityRegistry 只存 entity_id/哈希/角色/有效期，无 VIN、无车主身份、无轨迹；
证据锚定只存 merkle_root/批次元数据（up44/up45 迁移即为此设计）。**现状已基本满足"个人和重要汽车数据不上链"。**

| 子项 | 可行性 | 分析 |
|---|---|---|
| 提交前脱敏校验（守卫） | **FEASIBLE** | 在 outbox/anchor 提交链上前增加字段白名单校验（VIN/轨迹/密钥模式正则拒绝）——增量守卫测试 |
| MinIO 证据分级分类/保留期/删除 | **FEASIBLE** | MinIO 生命周期策略 + 元数据分级字段（新建）；保留期/删除由 retention worker 实现（框架已有 retention 服务：cloud-workers-go/internal/retention） |
| 删除证明 | **FEASIBLE** | 删除后链上追加"删除承诺"事件（不可逆摘要 + 删除时间戳）——新增证据类型，锚定管道现成 |
| 数据合规报告 | **FEASIBLE** | 并入 M5 编译器输出 |

**复杂度**：低-中 | **风险**：低 | **依赖**：无 | **对现有功能影响**：低

### M7 密码敏捷双 Profile（国际/国密）

| 子项 | 可行性 | 分析 |
|---|---|---|
| Profile 元数据与版本化（Manifest/身份记录声明 profile+版本，禁字符串猜算法） | **FEASIBLE** | manifest schema 扩展（ota_encryption_metadata）、gateway_identities 加 profile 列；**不改变现有算法**，先立规范 |
| HKDF 化（Profile A 完善） | **FEASIBLE** | 见 M1；与 C++ 双端同步 + golden vector |
| SM2/SM3/SM4（Profile B） | **CONDITIONAL** | 需国密库（Go: 第三方或自研；C++: OpenSSL 3.x 已含 SM2/SM3/SM4，Windows BCrypt 无国密 → 双端实现不对称）。建议：**演示性实现**（SM2 签名+SM3 摘要用于证据签名，网关 profile 声明），完整双 Profile 迁移列为长周期工作；国密与国际密钥不复用 |
| 退役日期/迁移证据 | **FEASIBLE** | profile 生命周期字段 + 审计事件（可并入 M2 轮换状态机） |

**复杂度**：高（完整实现）/ 中（演示性）| **风险**：中（双端算法一致性；国密库供应链）
**依赖**：M1 | **对现有功能影响**：低（新 profile 并行，不影响 P-256 存量）

---

## 4. 数据模型 / 接口 / 合约改造清单（可行性映射）

### 4.1 数据库迁移（均为增量 add-column/new-table，与现有 up* 风格一致）

| 表 | 新增内容 | 对应模块 | 影响 |
|---|---|---|---|
| gateway_keys（新表） | key_id、gateway_id、purpose(identity/ota/attestation)、algorithm_profile、public_key、fingerprint、version、status、not_before、not_after、previous_key_id、replacement_key_id、revocation_reason | M1/M2 | 多密钥模型；gateway_identities 保留为主记录 |
| gateway_identities | +algorithm_profile、+key_version（或并入新表） | M1/M7 | 增量 |
| key_rotation_events | 启用写入（表已存在，补 status 双钥过渡字段） | M2 | 启用空表 |
| evidence_events | +attestation 字段（previous/target version、installed_image_hash、boot_measurement）或新表 installation_attestations | M3 | 增量 |
| evidence_conflicts（新表） | task_id、gateway_claim、vehicle_observation、status | M3 | 冲突证据 |
| offline_checkpoints（新表） | vehicle_id、chain_tail_hash、counter、boot_session、key_id、signature、锚定状态 | M4 | 新增 |
| compliance_requirements / compliance_controls / compliance_verifications（新表） | 条款矩阵 + 判定 + 例外 + 审批人 | M5 | 新增 |
| recall_campaigns（新表） | 召回范围、分批、覆盖率、未成功清单、有效性结论 | M3/M5 | 新增 |
| data_classification（新表或 MinIO 元数据） | 分级、保留期 | M6 | 新增 |

### 4.2 接口（新增 REST，均走现有签名/治理认证）

| 接口 | 模块 | 备注 |
|---|---|---|
| POST /gateways/{id}/keys/rotate（K1 签名 + K2 PoP） | M2 | 复用 PoP 验签 |
| POST /gateways/{id}/challenge（server-issued nonce） | M2 | 消除客户端自造 nonce 缺口 |
| POST /vehicles/{id}/evidence/offline/checkpoint | M4 | 补证入口，验证器驱动 |
| GET /compliance/packages/{standard}/{id}、GET /compliance/matrix | M5 | 编译器输出 |
| POST /recalls（创建/分批/有效性报告） | M3/M5 | Recall 域 |

### 4.3 智能合约（评估：**尽量不修改公共接口**）

| 现状 | 可行性 |
|---|---|
| EntityIdentityRegistry：registerEntity/revokeEntity/rotateKey 签名已存在（contracts.go:196） | rotateKey **无需新部署**即可被新 handler 调用（链上已有签名方法）——重大加分项 |
| GatewayEvidenceAnchorRegistry：锚定已存在 | 无需改动 |
| 新增"删除证明/合规承诺"锚定 | 可用现有锚定管道（merkle root 上链），**不需要新合约方法**（增加证据类型即可） |
| **结论**：合约层无需公共接口变更；若需"身份快照根"链上承诺，可复用锚定管道或新增只读 view（低风险） | 与现有部署兼容 |

### 4.4 前端/验收影响
- OTA 成功语义变化（M3 独立见证）会触发 console-web 状态显示与验收测试更新——需在 R5 阶段同步。
- 其余模块（M1/M2/M4/M5/M6）为增量，不影响现有演示链路。

---

## 5. 实施路线图（映射现有代码模块）

| 阶段 | 内容 | 主要落点 | 工作量 | 前置 |
|---|---|---|---|---|
| **R3 密钥安全基础** | DPAPI/keystore、KeyProvider 抽象、密钥分离（DB 多密钥）、HKDF 化+Profile 元数据、日志清理 | gateway-cpp 密钥模块；crypto/gateway_wrap.go；migration；golden parity 测试 | 2-3 周 | 无 |
| **R4 身份生命周期** | 轮换接口+双钥过渡、紧急撤销、链快照缓存、双域一致性 Reconciler、mTLS（先反代 TLS） | handlers、outbox、besu registry 只读、中间件、key_rotation_events 启用 | 3-4 周 | R3 |
| **R5 状态与执行见证** | 领域状态机重建（先 OTA 域）、InstallationAttestation、模拟器认证+独立版本真值、EVIDENCE_CONFLICT、Recall 域 | statemachine、gateway_ota_runtime、vehicle-simulator、evidence worker、前端 | 4-5 周 | R3 |
| **R6 法规可计算证据** | 条款矩阵、四维追踪、GB/21434/R155/R156 证据包、召回有效性报告 | compliance 新服务（可并入 cloud-api）、migration、报告生成 | 2-3 周（骨架先行） | R5（数据成熟） |
| **R7 全栈实证** | 明文私钥窃取对比、库链分叉、轮换中断、包篡改、CEK 越权、安装伪造、离线删除/重排、召回覆盖率 | 攻击测试套件（复用现有 acceptance 框架）+ 测量脚本 | 2-3 周 | R3-R6 |

**建议里程碑**：决赛前主推 R3（安全基础闭环）+ R4 的轮换与双域一致性（演示"链—库分叉检测"）+ R6 骨架（合规矩阵演示）；R5 独立见证与 R7 实测视时间推进。M4 离线补证如能完成车端哈希链+云端补证闭环，即为最亮眼的演示点。

---

## 6. 实验与评估设计（对应 R7，映射现有测试资产）

| 攻击/故障实验 | 现有资产 | 新增 | 测量指标 |
|---|---|---|---|
| 明文私钥窃取（修复前后） | gateway identity 测试 | 密钥文件加密验证 | 私钥不可导出 |
| 身份数据库篡改 | 无 | 篡改后认证门禁测试 | 篡改检出率 |
| 链—库状态分叉 | anchor/outbox worker 测试框架 | Reconciler 一致性测试 | 分叉检出时间 |
| 密钥轮换中断（8 场景） | outbox 崩溃安全测试模式 | 轮换状态机测试 | 恢复时间 |
| OTA 包篡改/降级攻击 | verify-integrity 测试 | 签名/摘要验证扩展 | 篡改检出率 |
| CEK 越权请求 | KeyGrant handler 测试 | 授权边界测试 | 拒绝率 |
| 安装结果伪造 | 无（现单源） | 独立见证冲突测试 | 伪造检出 |
| 离线日志删除/重排/补造 | offline_outbox 文件 | 哈希链连续性测试 | 检出率 |
| 召回覆盖率/失败车辆识别 | 无 | Recall 报告断言 | 闭环识别率 |

**性能测量**：认证延迟（缓存命中/未命中）、链查询延迟、每车证据存储开销、Merkle 批量压缩比、离线补证吞吐、轮换恢复时间。

---

## 7. 风险与宣传边界

### 可以声称（有代码证据支持）
- 可信身份注册（token+PoP+真实公钥）、请求签名认证（ECDSA P-256+nonce+门禁）、链上身份登记（真实 receipt 才 ACTIVE）
- OTA KeyGrant（ECDH-P256 信封 + AES-256-GCM + KEY_DECRYPT 门禁）
- 证据哈希链 + Merkle 聚合 + Besu 崩溃安全锚定 + verify-integrity/onchain-merkle
- **（R3-R6 完成后）** 双域一致性验证、离线补证、法规证据编译器（均以实测为准）

### 明确不能说
- 车规级私钥保护/TPM/HSM（当前为明文 JSON，M1 为软件态加密，TPM 为可插拔 Provider 而非已具备）
- "通过 GB/21434/R155/R156 认证"（只提供技术控制/证据管理能力）
- 完整 PKI/mTLS 体系（M2 未完成前）
- 真实量产 ECU 独立见证（当前为模拟器/软件态）
- 国密完整支持（M7 为 Profile 机制 + 演示性实现）
- 区块链认证（认证决策仍以 MySQL 为主，链为信任锚/状态承诺——这正是 ISE-R 定位：**区块链不替代数据库、PKI、访问控制或执行真值**）

---

## 8. 对外定位建议

**标题**：
> AegisDrive：面向 GB 44495/44496 与 R155/R156 的智能网联汽车身份—状态—执行—证据可信闭环平台

**四项创新表述**（每一项对应可验证的代码/实验）：
1. **法规可计算**：标准条款 → 控制 → 状态机 → 测试 → 证据查询的自动判定（M5）
2. **双域一致性**：DB 业务状态与链上信任状态分叉检测 + fail-closed（M2）
3. **独立执行见证**：不只证明包可信，还证明目标车辆真实升级并消除缺陷（M3）
4. **离线连续补证**：弱网/离线环境下车端哈希链 + 身份有效期 + 延迟 Merkle 锚定（M4）

**差异化声明（与既有文献的边界）**：现有工作多聚焦"区块链+身份认证"或"区块链 OTA 完整性"单一环节；
ISE-R 的增量在于把**身份—状态—执行—证据**串成面向法规验收的闭环，并用"离线补证"与"法规证据编译器"
覆盖弱网与合规两个现实痛点。该判断为比较性推断，正式表述前建议做一次专利/论文新颖性检索。

---

## 9. 结论

```text
OVERALL FEASIBILITY  = FEASIBLE（6/7 模块可行或部分可行；M7 国密完整实现为 CONDITIONAL 长周期）

PRIORITY ORDER       = M1（密钥基础）→ M2（身份闭环+双域一致性）→ M4（离线补证）
                       → M5（法规编译器骨架）→ M3（独立见证）→ M6（数据合规）→ M7（国密）

BEST RESEARCH ROI    = M4 离线补证 + M5 法规编译器（投入中等、与现有诚实锚定资产互补、差异化最强）

HIGHEST RISK         = M3 执行真值归属重构（行为变化面大，需与 08-02 修复基线协同回归）

NO NEW CONTRACT      = 合约层无需公共接口变更（rotateKey 签名已存在，锚定管道可复用）

EXISTING FOUNDATION  = enrollment/请求签名/链上登记/KeyGrant/证据哈希链+Merkle+锚定/治理撤销

NEXT STEP            = ① 本报告确认后，从 R3 密钥安全基础开工（不涉及协议变更）；
                       ② 同步产出 ISE-R 架构图与五层映射文档；
                       ③ 专利/新颖性检索后固化四项创新表述
```

---

*本报告为只读可行性分析，未修改任何源代码、配置、合约、迁移或测试。*
