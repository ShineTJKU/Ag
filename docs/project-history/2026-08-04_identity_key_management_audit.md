# AegisDrive 身份注册/认证/密钥管理专项审计报告

> 任务：Identity_Authentication_KeyManagement_Reality_Audit
> 日期：2026-08-04 | 模式：独立、证据驱动、严格只读
> 原则：结论全部来自代码/迁移/接口/测试/运行证据，**不以 README、设计文档、注释、历史报告推断实现**。
> 标注：EXISTING = 当前实现（附 FILE:FUNCTION:LINE）；PROPOSED = 建议方案（未实现）。

---

## 0. 审计范围与检查文件

范围：身份注册（enrollment）、请求认证（middleware）、区块链身份角色、密码算法、密钥管理生命周期、OTA 密钥体系（KeyGrant）、身份数据库模型。

检查文件清单：
- `apps/cloud-api-go/internal/http/handlers/vehicle.go`（EnrollGateway）
- `apps/cloud-api-go/internal/http/middleware/gateway_signature.go`（请求签名认证）
- `apps/cloud-api-go/internal/protocol/signature.go`（签名基串构造）
- `apps/cloud-api-go/internal/infrastructure/crypto/gateway_signature.go`（公钥解析/验签）
- `apps/cloud-api-go/internal/infrastructure/crypto/gateway_wrap.go`（OTA CEK 信封）
- `apps/cloud-api-go/internal/infrastructure/crypto/aes_gcm.go`（包加密）
- `apps/cloud-api-go/internal/infrastructure/crypto/public_key.go`（公钥规范化，R2 修复新增）
- `apps/cloud-api-go/internal/infrastructure/outbox/outbox.go`（链上身份登记 worker）
- `apps/cloud-api-go/internal/infrastructure/besu/registry.go`、`contracts.go`（链客户端）
- `apps/cloud-api-go/internal/http/handlers/governance.go`（治理注册/撤销）
- `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go`（up18/up20/up21/up36/up50/up53/up54）
- `cockpit-runtime/gateway-cpp/src/gateway_identity_manager.cpp`（车端密钥生成/存储/签名）
- `contracts/contracts/EntityIdentityRegistry.sol`

## 1. 身份注册 Identity Enrollment 审计

### 1.1 注册入口与真实流程

```
Client (C++ Gateway)
  ├─ 请求 POST /api/v1/vehicles/{vehicleId}/gateways/enroll
  │   字段: enrollment_token, gateway_id, public_key / public_key_pem,
  │         public_key_fingerprint, nonce, proof_of_possession_signature, software_version
  │   EXISTING: vehicle.go:280-290 EnrollGatewayPayload
  │
  ├─ 校验 enrollment token（一对一预置 code_hash，used 标记）
  │   EXISTING: vehicle.go:341-380（token 查询/used 检查）
  │
  ├─ 公钥必填 + 服务端规范化（AEGIS-ECDH-P256 / PEM / raw SEC1，强制 P-256）
  │   EXISTING: vehicle.go:330-356（R2 修复：FINGERPRINT_ONLY 兜底已删除）
  │
  ├─ fingerprint 服务端重算 + 声明比对（大小写不敏感）
  │   EXISTING: vehicle.go:338-355 FINGERPRINT_MISMATCH 门禁
  │
  ├─ 私钥持有证明 PoP 验签（ECDSA P-256，基串 = vehicle_id|gateway_id|fingerprint|pairing_token|nonce）
  │   EXISTING: vehicle.go:387-447 → crypto.VerifyProofOfPossession（gateway_signature.go:147+）
  │
  ├─ 事务内原子写入: gateways / gateway_identities(真实公钥+显式生命周期列) /
  │   vehicle_gateway_bindings(PENDING_RECEIPT) / outbox 链上登记事件(同一事务)
  │   EXISTING: vehicle.go:499-607（R2 修复：无伪造 tx，ACTIVE 仅由链上 receipt 写回）
  │
  ├─ 链上登记（异步 outbox worker → EntityIdentityRegistry.registerEntity）
  │   EXISTING: outbox.go submitTx:360-410 + buildIdentityRegistration:408-455
  │   （publicKeyHash=重算 fingerprint 64hex、publicKeyPem=规范化 SPKI PEM）
  │
  └─ 状态更新: PENDING_RECEIPT → TX_SUBMITTED → ACTIVE（需真实 eth 交易 receipt）
        EXISTING: outbox.go writebackBusinessState:577-616
```

### 1.2 注册使用的凭证形式（回答 A–G 清单）

| 形式 | 是否使用 | 证据 |
|---|---|---|
| A. 账号密码 | ❌ | 无 |
| B. token | ✅ enrollment_token（一次性配对令牌） | vehicle.go:341-380 |
| C. API key | ❌ | 无静态 API key |
| D. ECDSA 签名 | ✅ ECDSA P-256（PoP 证明 + 后续请求签名） | vehicle.go:387-447；gateway_signature.go:147+ |
| E. 证书 | ❌ | 全仓无证书注册路径（R2 首轮审计证书搜索 0 结果） |
| F. mTLS | ❌ | cloud-api 监听纯 HTTP：main.go:191-220 `http.Server{Addr: ":Port"}` + `ListenAndServe()`，无 TLS 配置 |
| G. 其他 | nonce（客户端生成）+ 时间戳 | protocol/signature.go:18,35 |

**结论**：当前注册 = **B（一次性 token）+ D（ECDSA P-256 PoP 签名）+ 真实公钥上传**。
无证书、无 mTLS、无账号密码。**不存在 challenge-response**（nonce 由 Gateway 客户端生成，
云端仅做一次性记录，见 §2.2）——这是与"随机挑战签名"设计的差异点。

## 2. 身份认证 Authentication 审计

### 2.1 真实认证流程

```
Gateway 请求（受保护路由）
  Header: X-Aegis-Gateway-ID, X-Aegis-Signature, X-Aegis-Timestamp,
          X-Aegis-Nonce, X-Aegis-Identity-ID, X-Aegis-Signature-Algorithm
  EXISTING: gateway_signature.go:20-40
  │
  ├─ 签名验签（ECDSA P-256，SHA-256）
  │   基串 = method|path|body_hash|vehicle_id|gateway_id|identity_id|timestamp|nonce
  │   EXISTING: protocol/signature.go:35-49；gateway_signature.go:60-85
  │
  ├─ 时间戳新鲜度（±gatewaySignatureFreshness）
  │   EXISTING: gateway_signature.go:89-102
  │
  ├─ nonce 一次性（nonce_records 唯一约束，重放拒绝）
  │   EXISTING: gateway_signature.go:104-110 + claimNonce（up20 建表）
  │
  ├─ MySQL 身份 8 门禁（gateway_identities 单表查询）
  │   public_key_pem 存在 / key_status≠REVOKED / status=ACTIVE /
  │   binding_status=ACTIVE / trust_status=VERIFIED / revoked_at IS NULL /
  │   expires_at 未过期 / fingerprint 与公钥重算一致
  │   EXISTING: gateway_signature.go:128-195
  │
  └─ Decision（放行 / 拒绝）
```

### 2.2 认证依据来源

```
[x] MySQL identity 表（gateway_identities）    ← 唯一决策来源
[ ] Blockchain Registry（链上仅写入，认证路径零链上读取）
[x] Public Key Signature（ECDSA P-256）
[ ] Certificate
[ ] JWT / session
[x] nonce 记录（nonce_records，防重放）
```

**BLOCKCHAIN = AUDIT ONLY**。证据：
- 链上写入：outbox.go:379 `RegisterEntity`、governance.go:238/330/411/452（register/revoke）。
- 认证中间件 gateway_signature.go 全文 **无任何 besu/registry/GetEntity 调用**（128-195 行仅单条 MySQL SELECT）。
- 链上 `EntityIdentityRegistry` 的 identity 状态（SUSPENDED/REVOKED）与认证决策无因果关系；
  链上撤销后若不手动更新 DB，认证仍放行（revoked_at 由治理 handler 写 DB，governance.go:277-350）。

### 2.3 nonce 语义核查（对照"随机挑战"设计）

| 设计要求 | 现状 | 判定 |
|---|---|---|
| nonce 随机 | Gateway 客户端生成（C++ 侧随机） | ✅ |
| nonce 一次性 | nonce_records 唯一约束防重放 | ✅ |
| 绑定主体 | 基串含 gateway_id/identity_id | ✅ |
| 绑定请求内容 | 基串含 method/path/body_hash | ✅ |
| 服务端随机挑战（server-issued nonce） | **不存在**——nonce 由签名者自造，云端只记录 | ❌ NOT_IMPLEMENTED |
| 签名验证用链上登记公钥 | 用 MySQL 存储公钥 | ❌（链上公钥不参与） |

## 3. 密码算法审计（代码确认）

```
Public Key  : ECDSA/ECDH P-256（secp256r1）
              证据: gateway_identity_manager.cpp:140 BCRYPT_ECDH_P256_ALGORITHM、
              :218 BCRYPT_ECDSA_P256_ALGORITHM；gateway_signature.go:42-90
Signature   : ECDSA P-256，SHA-256 摘要，DER 编码（C++ 侧 IEEE P1363 r||s → 云端 DER 转换）
              证据: gateway_identity_manager.cpp:230-244；gateway_signature.go:60-85
Hash        : SHA-256（fingerprint、PayloadHash、nonce hash、Merkle、证据哈希）
Key Exchange: ECDH P-256（临时密钥对 + gateway 公钥）
              证据: gateway_wrap.go:50 ephemeralPrivate.ECDH(gatewayPublic)
KDF         : SHA-256(sharedSecret ‖ "AegisDrive OTA Gateway Key Wrap v1|gatewayID|releaseID")
              证据: gateway_wrap.go:70-77 deriveGatewayWrapKey（简化 KDF，非 HKDF）
Encryption  : AES-256-GCM（CEK 封装 + OTA 包加密）
              证据: gateway_wrap.go:56-66；aes_gcm.go:19,51
```

**无 RSA、无 Ed25519、无 ChaCha20、无 HKDF、无 secp256k1**（合约签名为 Go ecdsa 标准库，Besu 交易侧使用项目 signer 的 ECDSA）。

## 4. 密钥管理 Key Management 审计

### 4.1 密钥生成与存储

| 密钥 | 生成方 | 生成机制 | 存储 |
|---|---|---|---|
| Gateway 身份密钥对 | 车端 C++ Gateway | Windows BCrypt 生成 P-256（gateway_identity_manager.cpp:137-186） | **明文 JSON 文件** `runtime/gateway/identity/private_key.json`，含 `d_b64` 私钥（:400-416 write_file；:176-185 明文 JSON）——无加密、无 HSM/TPM/DPAPI |
| Besu 交易签名私钥 | 部署配置 | 配置/环境提供（main.go:137 signer_addr） | 环境变量/配置文件（.env） |
| OTA CEK | 云端 | 每次 KeyGrant 随机生成（ota.go:474-687） | 不落明文：仅 ECDH 信封封装后存 ota_key_grants（gateway_wrap.go:61-67） |
| nonce | Gateway | 随机 | 云端存 nonce_records（hash） |

### 4.2 生命周期状态

```
Generate:   YES（Gateway BCrypt；云端 CEK）
Provision:  YES（enrollment PoP + KeyGrant ECDH 信封）
Rotation:   NO —— key_rotation_events 表存在（up21，migrations.go:1715）但全仓无 INSERT 写入点、
            无 HTTP handler；合约有 rotateKey 签名（contracts.go:196）但 Go 侧无调用。
            security_regression_test.go:92 明确 "heartbeat 不是密钥轮换接口" → 轮换= DEAD_SCHEMA
Revocation: YES（治理 RevokeEntity：DB key_status=REVOKED+revoked_at + 链上 RevokeEntity）
            governance.go:277-350；认证门禁 gateway_signature.go:115-121
Expire:     PARTIAL（expires_at 列存在且被认证门禁检查，但无自动过期任务、无续期/重登记流程）
Recovery:   NO（私钥丢失=身份丢失，无恢复机制）
```

## 5. OTA 密钥体系审计（KeyGrant）

```
Cloud
  ├─ 包加密: AES-256-GCM（aes_gcm.go:19,51）
  ├─ CEK 生成: 云端随机（ota.go KeyGrant 474-687）
  ├─ CEK 传输: ECDH-P256 临时密钥对 + Gateway 公钥 → sharedSecret →
  │           SHA-256(sharedSecret‖context) → AES-256-GCM 封装 CEK
  │           （gateway_wrap.go:31-77；封装结果 base64 落 ota_key_grants）
  ├─ 授权门禁: release published / vehicle、gateway 非 revoked / binding 存在 /
  │           ota_access_grants KEY_DECRYPT 未撤销未过期
  │           EXISTING: ota.go:474-687
  ↓
Gateway
  ├─ 解密 CEK: ECDH-P256 私钥解封装（gateway_wrap 逆过程，C++ 侧实现）
  ├─ 解密包: AES-256-GCM
  └─ Install → 结果上报（签名）→ Evidence
```

**身份与密钥授权关联**：✅ 存在。KeyGrant 校验 gateway 身份状态（非 revoked、binding 存在）
且授予依赖 ota_access_grants 的 KEY_DECRYPT 授权记录（ota.go:474-687）。
**关联强度受 §2 限制**：此处的"gateway 身份"来自 MySQL 状态，不是链上身份。

## 6. 数据库身份模型审计

```
gateway_identities（up18 建表 + up36 fingerprint + up50 生命周期列 + up53 identity_id + up54 链上登记列）
  id, gateway_id, public_key_pem, public_key_fingerprint, key_algorithm,
  key_status, status, binding_status, trust_status, fingerprint,
  revoked_at, expires_at, identity_id,
  chain_registration_status, chain_tx_hash, chain_block_number,
  chain_registered_at, chain_last_error, created_at, updated_at

配套表: gateway_enrollment_tokens(up19)、nonce_records(up20)、
        key_rotation_events(up21，空表)、governance_anchor_outbox(up30+up54 payload_json)
```

| 能力 | 支持 | 证据 |
|---|---|---|
| 多密钥 | ❌ gateway_id 唯一一行，无多密钥并行 | migrations.go up18（无唯一键多行设计） |
| 密钥历史 | ❌ key_rotation_events 空表（无写入路径） | §4.2 Rotation=NO |
| 撤销 | ✅ key_status=REVOKED + revoked_at + 认证门禁 | gateway_signature.go:115-121 |
| 轮换 | ❌ | §4.2 |
| 过期 | ⚠️ expires_at 门禁存在，无自动流程 | gateway_signature.go:120 |
| 证书绑定 | ❌ 无证书字段 | — |

## 7. 安全闭环判断

```
Identity Creation   ✅ enrollment（token+PoP+公钥）       vehicle.go:280-607
  ↓
Identity Proof      ✅ ECDSA P-256 PoP 签名               vehicle.go:387-447
  ↓
Identity Authentication ✅ 请求签名 + 8 门禁               gateway_signature.go:60-195
  ↓
Authorization       ✅ binding/KeyGrant/KEY_DECRYPT 门禁  ota.go:474-687
  ↓
Key Distribution    ✅ ECDH-P256 信封（AES-256-GCM CEK）   gateway_wrap.go:31-77
  ↓
Secure Operation    ✅ 签名上报 + Evidence 哈希链/锚定      evidence 链路（首轮审计）
  ↓
Revocation          ✅ 治理撤销（DB+链）                   governance.go:277-350
```

**CLOSED_LOOP = YES（功能链路存在）**，但存在以下断点：

| # | 断点 | 风险 |
|---|---|---|
| 1 | Gateway 私钥明文落盘（无 HSM/TPM/加密） | HIGH——车端被攻陷即身份冒充 |
| 2 | 链上身份不参与认证（AUDIT ONLY） | HIGH——DB 篡改/删除后链上无法兜底 |
| 3 | 无密钥轮换（rotation 死表） | MEDIUM——长期单密钥暴露面 |
| 4 | 无 mTLS/传输层 TLS（cloud-api 纯 HTTP） | MEDIUM——传输层依赖外部反代 |
| 5 | 无 server-issued challenge（nonce 自造） | LOW/MEDIUM——重放已防，但无法防"预先签好的恶意请求" |
| 6 | 无自动过期/recovery | LOW |

## 8. 补充方案（PROPOSED，未实现；按车联网工程实践）

### P1 Gateway 私钥保护（优先级 HIGH）
- 缺失：私钥明文 JSON 文件。
- 依据：ISO/SAE 21434 密钥存储要求；AUTOSAR Crypto Stack 概念（Crypto Driver + Key Storage）。
- 架构：`BCrypt/DPAPI 加密（Windows）→ PKCS#11/TPM（Linux 车机）`，私钥不出安全边界，签名/解密走句柄。
- 涉及：gateway_identity_manager.cpp 密钥读写、签名/解封装路径。
- 数据库/接口变化：无（纯车端）。
- 注意：**即使实现，仍属于"软件态安全"**，无法与 HSM 硬件根等量齐观。

### P2 认证引入链上身份校验（优先级 HIGH）
- 缺失：认证决策零链上读取。
- 架构：中间件在 MySQL 门禁后增加 `resolveEntity` 缓存校验（区块高度 + TTL 缓存，fail-closed），
  链上 REVOKED/SUSPENDED 立即拒绝；链不可用时降级策略需显式定义（默认 DENY 或 TTL 内放行）。
- 涉及：gateway_signature.go、besu registry 只读方法、缓存层。
- 数据库变化：可复用 gateway_identities.chain_* 列记录缓存水位。

### P3 密钥轮换闭环（优先级 MEDIUM）
- 架构：`POST /gateways/{id}/keys/rotate` → 新公钥 PoP 验签 → 双密钥过渡窗口 →
  链上 rotateKey（EntityIdentityRegistry 已有签名）→ key_rotation_events 落账 → 旧 key 过期。
- 涉及：handlers、outbox 新 subject 类型、key_rotation_events 写入、C++ 侧轮换命令。
- 数据库：key_rotation_events 现有表启用 + gateway_identities 支持 key_version 多行（或过渡列）。

### P4 传输层 mTLS（优先级 MEDIUM）
```
Gateway Certificate Provisioning（enrollment 顺带 CSR/证书签发）
  ↓ Cloud Trust Store
  ↓ mTLS Handshake
  ↓（可选）Blockchain Identity Verification
  ↓ Authorization Policy
```
- 说明：这是**增量加固**，不替代现有签名认证（应用层签名应保留为纵深防御）。

### P5 server-issued challenge（优先级 LOW/MEDIUM）
- `POST /auth/challenge` 下发随机 challenge（绑定 gateway_id+TTL+一次性）→ 签名时纳入基串。
- 消除"客户端自造 nonce"的语义缺口。

## 9. 风险等级汇总

| 风险 | 等级 | 依据 |
|---|---|---|
| 车端私钥明文落盘 | HIGH | gateway_identity_manager.cpp:176-185,400-416 |
| 链上身份不参与认证 | HIGH | gateway_signature.go 无链上调用 |
| 无密钥轮换 | MEDIUM | key_rotation_events 无写入 |
| 无传输层 TLS/mTLS | MEDIUM | main.go:191-220 |
| 无 server challenge | LOW-MEDIUM | protocol/signature.go nonce 客户端生成 |
| 无自动过期/恢复 | LOW | 无过期任务/恢复流程 |

## 10. 下一阶段开发任务（按优先级）

1. P1 车端私钥加密存储（DPAPI/PKCS#11）——评审 + 车端实现
2. P2 认证中间件接入链上身份校验（只读 + 缓存）——Cloud + 测试
3. P3 密钥轮换接口 + key_rotation_events 写入 + C++ 轮换命令
4. P4 mTLS 或反代 TLS 终止策略确认
5. P5 challenge 接口（若决赛需要展示"随机挑战签名"）

---

## 最终结论

```
IDENTITY_REGISTRATION    = PARTIAL（token+PoP+真实公钥 ✅；无证书/mTLS/server-challenge）
IDENTITY_AUTHENTICATION  = PARTIAL（ECDSA P-256 请求签名+nonce+8 门禁 ✅；决策仅 MySQL、无链上校验）
BLOCKCHAIN_ROLE          = AUDIT ONLY（链上仅写入/治理；认证路径零链上读取）
KEY_MANAGEMENT           = PARTIAL（生成/分发/撤销 ✅；轮换/恢复 ❌；私钥明文落盘 HIGH 风险）
OTA_KEY_PROTECTION       = PASS（AES-256-GCM 包加密 + ECDH-P256 信封 + KEY_DECRYPT 授权门禁闭环）

CLOSED_LOOP              = YES（功能链路存在：Creation→Proof→Auth→Authz→KeyDist→Operation→Revocation）

MAIN_GAPS                = ①车端私钥明文落盘无安全边界 ②链上身份 AUDIT ONLY 不参与认证
                           ③无密钥轮换 ④无传输层 mTLS ⑤无 server-issued challenge ⑥无自动过期/恢复

RECOMMENDED_NEXT_STEP    = P1 车端私钥保护（DPAPI/PKCS#11）与 P2 认证链上身份校验，二者并行评审；
                           二者均不改变现有协议，可在现有 enrollment/签名/KeyGrant 链路上增量落地
```

**禁止乐观结论声明**：本报告所有"已实现"结论均可在上述 FILE:FUNCTION:LINE 复现；
"区块链认证/证书体系/mTLS/HSM/轮换"等未实现项已如实标记 NOT_IMPLEMENTED / DEAD_SCHEMA，
不以项目定位或设计文档背书。
