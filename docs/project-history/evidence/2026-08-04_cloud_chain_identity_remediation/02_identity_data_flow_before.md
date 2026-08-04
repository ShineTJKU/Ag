# 02_identity_data_flow_before.md — 修复前身份数据流（复核结论）

复核基于当前仓库代码（HEAD 0347eb8，main），非上一轮报告。以下每项附文件+行号。

## 1. enrollment 请求接收什么
`EnrollGatewayPayload`（apps/cloud-api-go/internal/http/handlers/vehicle.go:280-290）：
enrollment_token, gateway_id, public_key_fingerprint, public_key(可选), public_key_pem(可选),
nonce, proof_of_possession_signature, software_version。
公钥形式：C++ Gateway 发送 "AEGIS-ECDH-P256:"+base64(SEC1) 字符串（同时填入 public_key 与 public_key_pem，
见 cockpit-runtime/gateway-cpp/src/gateway_identity_manager.cpp:442-448）；也接受 PEM。

## 2. enrollment 验签使用的公钥来源
请求体中的 identityPublicKey（vehicle.go:326-335：PublicKeyPEM 优先→PublicKey→fingerprint 兜底 FINGERPRINT_ONLY），
crypto.VerifyProofOfPossession（apps/cloud-api-go/internal/infrastructure/crypto/gateway_signature.go:147+）。

## 3. 真实公钥是否持久化
是：INSERT INTO gateway_identities (public_key_pem, public_key_fingerprint, key_algorithm, key_status...)
（vehicle.go:546-548）。但 FINGERPRINT_ONLY 路径持久化的是哈希字符串而非公钥。

## 4. DB 保存什么
public_key_pem = 原始公钥字符串（AEGIS-ECDH-P256:... 或 PEM）；public_key_fingerprint = **请求方声明值**，
**服务端未在 enrollment 时重算校验**（一致性校验仅存在于后续请求中间件 computeFingerprintFromPublicKeyString，
gateway_signature.go:256-273）。

## 5. outbox payload 身份字段
governance_anchor_outbox 表（migrations.go:123-138）：subject_type, subject_id, payload_hash 三列。
Enqueue（outbox.go:62-75）只写这三个。无结构化身份字段、无 payload JSON。

## 6. PayloadHash 计算
outbox.go:78-84：sha256(拼接 parts) 的 hex。Enrollment 调用处 vehicle.go:507：
HashPayload(gateway_id, "gateway", public_key_fingerprint, "gateway:vehicle_binding")。
它是对"身份元数据拼接串"的哈希，不是公钥、不是公钥哈希、不是 fingerprint 本身。

## 7. RegisterEntity 合约参数语义（EntityIdentityRegistry.sol:53-97）
registerEntity(entityId, entityType, publicKeyHash(require==64 hex), publicKeyPem(require 1..2048),
permissions, validFrom, validUntil, trustScore, keyVersion)。publicKeyHash 必须是恰好 64 字符 hex。

## 8. 治理手动注册传什么
governance.go:217-236：publicKeyHash = "0x"+sha256(公钥)（66 字符 → **合约 require 64 必然 revert**）；
publicKeyPem = payload.PublicKey 真实公钥。onChainStatus 会如实记录 "reverted"/"failed"（governance.go:237-247），
DB 注册不阻塞——但链上登记从未成功。

## 9. 链上身份参与认证决策
不参与。GatewaySignature 中间件（gateway_signature.go:128-195）只查 MySQL gateway_identities。

## 10. DB 与链上不一致的可能（多处确认）
a) outbox.go:311-315：RegisterEntity 用 e.PayloadHash 同时填入 publicKeyHash 与 publicKeyPem——链上公钥=占位哈希；
b) governance.go:218 "0x" 前缀 66 字符必 revert；
c) up50（migrations.go:1169-1197）status/binding_status/trust_status 默认 'ACTIVE'/'ACTIVE'/'VERIFIED'，
   enrollment INSERT 不设置这些列（vehicle.go:546-548）→ 链上未确认时认证状态已是 ACTIVE；
d) writebackBusinessState 失败分支只更新 key_status（outbox.go:420-427），status/binding_status 保持默认 ACTIVE。

## 11. 伪造 tx_hash 路径触发条件
vehicle.go:479-516：h.ChainRegistry != nil 且 VerifyContracts 全部 missing（allMissing && !anyDeployed）→
伪造 tx = "0x"+sha256(gateway_id:vehicle_id:now)（vehicle.go:499-500），block=1，bindingStatus="ACTIVE"。

## 12. 该路径把哪些状态更新为成功
bindingStatus=ACTIVE → INSERT gateways.status=bindingStatus（541）、gateway_identities.key_status=bindingStatus（548）、
vehicle_gateway_bindings.status=ACTIVE（556）、vehicles.status='ACTIVE'（560）、
gateways.status='BOUND'+trust_status='VERIFIED'+online_status='ONLINE'（564，无条件执行）。

## 复核修正（相对上一轮报告）
上一轮结论基本准确；新增确认：
- up50 默认 ACTIVE 列导致"链上未确认即认证 ACTIVE"（c）；
- writeback 失败路径不同步（d）；
- 治理路径 0x 前缀必然 revert（b）。
