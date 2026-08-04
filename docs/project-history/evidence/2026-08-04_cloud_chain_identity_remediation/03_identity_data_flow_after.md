# 03_identity_data_flow_after.md — 修复后身份数据流

## Enrollment（vehicle.go EnrollGateway）
1. 公钥必填：public_key/public_key_pem 缺失 → 400 PUBLIC_KEY_REQUIRED（FINGERPRINT_ONLY 兜底已删除）。
2. 服务端规范化：crypto.NormalizePublicKey 解析（AEGIS-ECDH-P256 / PEM / raw hex SEC1，强制 P-256）。
3. fingerprint 服务端重算：AEGIS 格式→sha256(AEGIS 字符串)（与 C++ 一致）；PEM→sha256(SPKI DER)。
4. 声明 fingerprint 校验：FingerprintMatches（大小写不敏感），不一致 → 422 FINGERPRINT_MISMATCH。
5. PoP 验签（原有，公钥=持久化公钥，天然一致）。
6. 事务内原子写入：gateways / gateway_identities / vehicle_gateway_bindings / vehicles /
   链上 outbox 事件（EnqueueWithPayloadTx，同一事务）。
7. gateway_identities 显式写 up50 生命周期列（status/binding_status= bindingStatus，
   trust_status=VERIFIED|UNVERIFIED，fingerprint=已校验声明值，chain_registration_status=
   PENDING_CHAIN_REGISTRATION|CHAIN_UNAVAILABLE），不再依赖 ACTIVE 默认值。
8. 无任何伪造 tx：无合约时 bindingStatus=CHAIN_UNAVAILABLE（不写假 tx）；
   有 chain registry 时 outbox 入队，bindingStatus=PENDING_RECEIPT。
9. gateways 状态：仅 bindingStatus=ACTIVE 才 BOUND/ONLINE（当前 enrollment 不可能直接 ACTIVE）。
10. ACTIVE 只由 outbox writeback（真实 receipt）达成。

## Outbox（outbox.go submitTx / writebackBusinessState）
1. submitTx 对 GATEWAY_IDENTITY/VEHICLE_BINDING：
   - loadGatewayIdentity（按 subject_id 查 gateway_identities，含 revoked_at/chain_registration_status）
   - buildIdentityRegistration 校验：revoked 拒绝；非真实公钥（FINGERPRINT_ONLY/裸 64-hex/空）拒绝；
     存储 fingerprint 与公钥重算结果不一致拒绝（fail-closed，无上链）。
   - RegisterEntity(entityID=gateway_id, "gateway", publicKeyHash=重算 fingerprint（64 hex 无 0x）,
     publicKeyPem=规范化 SPKI PEM, "gateway:vehicle_binding", ...)。
   - 事件 PayloadHash 只作完整性摘要，绝不当公钥。
2. 提交成功（真实 raw tx + receipt）→ outbox TX_SUBMITTED + identity chain_registration_status=TX_SUBMITTED + chain_tx_hash。
3. pollReceipt：receipt 0x0 → FAILED + writeback（identity PERMANENT_FAILED + 同步 status/binding_status）；
   receipt 成功且 block>0 → ANCHORED + writeback：
   gateway_identities key_status/status/binding_status='ACTIVE'、trust_status='VERIFIED'、
   chain_registration_status='ACTIVE'、chain_tx_hash/block_number/registered_at。
4. 失败/重试 → chain_registration_status=RETRYABLE_FAILED|PERMANENT_FAILED + chain_last_error，同步生命周期列。

## Governance 手动注册（governance.go RegisterEntity）
- PublicKey 空 → onChainStatus="skipped"（不再 sha256("") 上链）。
- PublicKey 非空 → NormalizePublicKey → publicKeyHash=重算 fingerprint（去 0x 前缀，64 hex 合约通过）、
  publicKeyPem=规范化 SPKI PEM。与 enrollment/outbox 同语义。

## 链上 EntityIdentityRegistry 数据（注册后）
- publicKeyHash = fingerprint（64 hex，可审计）
- publicKeyPem = 真实公钥的 SPKI PEM（可解析、可验签）
- 不再出现 PayloadHash 冒充公钥。
