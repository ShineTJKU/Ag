# AegisTrust V2.9.2 — Authentication Protocol Contract

**Task:** AUTH-PROTOCOL-01（backend-dev）
**Date:** 2026-08-08
**Status:** CONTRACT — 以代码为事实源，逐字段对照实现；与既有 BINDING 文档不一致处如实标注
**Sources of truth:**
- `apps/cloud-api-go/internal/http/middleware/auth.go`
- `apps/cloud-api-go/internal/http/middleware/gateway_signature.go`
- `apps/cloud-api-go/internal/http/middleware/token_revocation.go`
- `apps/cloud-api-go/internal/application/authsvc/service.go`
- `apps/cloud-api-go/internal/http/handlers/auth.go`
- `apps/cloud-api-go/internal/infrastructure/crypto/gateway_signature.go` / `public_key.go`
- `apps/cloud-api-go/internal/protocol/signature.go`
- `apps/cloud-api-go/internal/http/router.go`
- `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go`（up18/up20/up50/up51）
- 对照 BINDING 文档：`docs/protocols/gateway_signed_request_contract.md`（下文称「BINDING 文档」）

---

## 0. 背景：为什么需要这份契约

独立架构审计指出：既有文档只写「有签名」，**没有回答「攻击者 replay 一次合法请求，挡不挡得住」**。
本契约把 JWT 与 GatewaySignature 两套认证协议的**实现契约**完整写出，并配套可重跑的
replay 防护契约测试（`internal/http/middleware/auth_protocol_integration_test.go`），
用真实 MySQL 验证。

本仓库存在**两套并行的认证平面**，必须严格分开：

| 平面 | 使用者 | 机制 | 覆盖 |
|---|---|---|---|
| Operator JWT | 运维控制台 / 管理 API | HS256 Bearer token | `/auth/*`、`/fleet/*`、`/ota/*`(admin)、`/governance/*` 等 |
| GatewaySignature | C++ Gateway（车端） | ECDSA P-256 over canonical base | `/gateways/heartbeat`、`/evidence/events`、`/ota/.../key-grant`、`/ota/.../chunks/{i}` |

两份平面互不通用、互不替代。

---

## 1. Operator JWT 契约（实现事实）

### 1.1 签发（`authsvc.generateToken`，`service.go:105`）

签发仅发生在 `POST /api/v1/auth/login`（`handlers/auth.go`）。载荷是 `jwt.MapClaims`：

| 字段 | 类型 | 值 | 备注 |
|---|---|---|---|
| `sub` | string | `user.ID` 格式化为十进制字符串 | **不是**标准 `sub` 语义（用户 id） |
| `username` | string | 登录用户名 | 自定义 |
| `permissions` | []string | RBAC 权限码（`users→user_roles→role_permissions→permissions` 联表查出（authsvc.GetPermissions）） | 自定义 |
| `iat` | int64 | 签发 Unix 秒 | |
| `exp` | int64 | `iat + 24h` | 固定 24h，无配置 |

**签名字段 / header：**
- 算法：**HS256**（`jwt.SigningMethodHS256`）。不是 ES256。
- header：库默认 `{"alg":"HS256","typ":"JWT"}`；**无 `kid`**。
- 秘密：`Config.JWTSecret`（对称 HMAC 秘密，HTTP middleware 侧传入）。

### 1.2 缺失的标准字段（签发侧）

| 标准字段 | 是否存在 | 影响 |
|---|---|---|
| `iss` (issuer) | **否** | 校验侧无法约束签发者 |
| `aud` (audience) | **否** | 无法用 audience 隔离平面 |
| `nbf` | **否** | 无「生效前」窗口 |
| `jti` | **否** | 见 1.4 撤销语义：签发时不设 jti，但 `Logout` 有 fallback |
| `roles` | **否** | 权限承载在 `permissions` |
| `scopes` | **否** | 无 OAuth-style scopes |
| `key_id` | **否** | HS256 单秘密，无 kid |

### 1.3 校验（`middleware.Auth`，`auth.go`）

顺序（短路）：

1. 取 `Authorization` 头；缺失 → 401 `UNAUTHORIZED` "missing authorization header"。
2. 解析 `<scheme> <token>`；非 `Bearer`（大小写不敏感）→ 401 `UNAUTHORIZED` "invalid authorization header format"。
3. `jwt.ParseWithClaims(..., &AuthClaims{}, keyfunc)`：
   - **算法 allowlist**：keyfunc 中校验 `t.Method.(*jwt.SigningMethodHMAC)` — 仅接受 HMAC 家族。非 HMAC → 返回 `jwt.ErrSignatureInvalid`。**注意**：allowlist 是「HMAC 家族」而非精确 `HS256`；HS384/HS512 也会通过类型断言。实际签发只用 HS256，攻击者若能拿同一个 `JWTSecret` 换成 HS384/HS512 仍可通过。对对称秘密场景这是无实际差异的降级风险（已记录为 FIND-JWT-01）。
   - 库默认校验 `exp`（过期拒绝）、`iat`/`nbf`（默认宽松）。
   - **未配置 leeway**：`jwt.ParseWithClaims` 用默认 verifier，默认 leeway = 0（golang-jwt/v5 默认：`exp` 必须在 now 之前视为过期，`iat` 不可在未来）。
   - **未校验 `iss`/`aud`**。
4. `token.Valid` 为真才继续。
5. **撤销检查**：`IsTokenRevoked(claims.ID)`（in-memory map）。见 1.4。
6. 把 `claims` 写入 context（`ClaimsKey`）；下游 handler `GetClaims` 读取。

### 1.4 撤销语义（`token_revocation.go`，`handlers/auth.go Logout`）

- 撤销只在 `POST /api/v1/auth/logout` 触发：取 `claims.ID`（jti），为空时 fallback 为
  `username + ":" + ExpiresAt 格式化` 复合键，写入 `RevokeToken(jti, expiresAt)`。
- **存储是进程内存 `map[string]time.Time`，非持久化**。重启即丢；多副本 API 不共享。
- `IsTokenRevoked` 在 `exp` 自然过期后自动失效（不再需要列入撤销表）。
- **实际效果**：因签发不设 `jti`，logout 走 `username:expiry` 复合键——撤销的是
  「同一用户名 + 同一精确到期时间」的所有 token。若同一用户在到期前重新登录拿到新 token
  （新 `exp`），logout 只撤销旧的那一个；语义上可接受，但不是按 jti 的精确撤销。
  记录为 **FIND-JWT-02（撤销粒度 = username+expiry 复合，非 jti；内存态非持久）**。

### 1.5 JWT 平面不存在的防护

- **无 JWT nonce / one-time token**：JWT 本身可被 replay（复用 cookie/token），防护依赖
  `exp` 限时 + 内存撤销表。**JWT 平面没有 timestamp-freshness 之外的重放防护**——这是设计
  决定（Bearer token 语义），与 GatewaySignature 的逐请求 nonce 不同。

---

## 2. GatewaySignature 契约（实现事实）

### 2.1 头字段（`middleware/gateway_signature.go:25`）

| 头 | 是否必填 | 说明 |
|---|---|---|
| `X-Aegis-Vehicle-Id` | 必填 | 绑定车辆 id |
| `X-Aegis-Gateway-Id` | 必填 | gateway id（**身份查询键**） |
| `X-Aegis-Identity-Id` | **非必填** | 未在必填集合中；可为空串 |
| `X-Aegis-Timestamp` | 必填 | Unix 秒，ASCII 十进制 |
| `X-Aegis-Nonce` | 必填 | 任意字符串（**实现不校验格式/长度**）；仅做 `sha256_hex(nonce)` 后查重 |
| `X-Aegis-Signature` | 必填 | **hex 编码的 ASN.1 DER ECDSA 签名**（`hex.DecodeString`） |
| `X-Aegis-Signature-Algorithm` | **可选** | 仅当非空时校验 == `ECDSA-P256-SHA256` |

> **与 BINDING 文档差异**（见 §4 差异矩阵）：BINDING 说签名是 base64 DER、头名 `GatewaySignature`/
> `X-Aegis-Signature`、算法头必填、nonce 为 32 字符 hex 16 字节。**实现为 hex DER + 单头
> `X-Aegis-Signature` + 算法头可选 + nonce 任意字符串全局查重。**

### 2.2 算法与签名格式（`infrastructure/crypto/gateway_signature.go`）

- 曲线：**P-256（secp256r1）**。`VerifyGatewaySignature` 显式校验 `pub.Curve == elliptic.P256()`。
- 哈希：**SHA-256** over canonical signing base 的 ASCII 字节。
- 编码：签名是 **hex 小写编码的 ASN.1 DER**（`SEQUENCE {r, s}`），由 `ecdsa.VerifyASN1` 消费。
- **low-S 未归一化**：`ecdsa.VerifyASN1` 接受 high-S 签名。攻击者把合法签名的高-S twin
  （`S' = n - S`）传入，同一签名基仍能验过。**实现未做 low-S 强制**。记录为 **FIND-SIG-01**。

### 2.3 Canonical signing base（`protocol.RequestSigningBase`，`signature.go:29`）

```
method|path|body_hash|vehicle_id|gateway_id|identity_id|timestamp|nonce
```

`|` 分隔、无尾部分隔符。八字段：
- `method` = HTTP 方法（如 `POST`）
- `path` = 请求路径（含前导 `/`，不含 query）
- `body_hash` = `sha256_hex(request_body_bytes)`（**实现里对空 body 也算 `sha256_hex("")`**）
- `vehicle_id` / `gateway_id` / `identity_id` 来自对应头
- `timestamp` = `X-Aegis-Timestamp` 头原值
- `nonce` = `X-Aegis-Nonce` 头原值

> **KEY-1**：`method` 与 `path` 取 `r.Method` / `r.URL.Path`。**query 字符串不在签名内**（篡改
> query 不影响签名验证）——若某个受保护端点依赖 query 参数，这是未签名输入。当前受保护端点
> （heartbeat/evidence/events/key-grant/chunks）均以 path 参数为主，无敏感 query，故风险可控，
> 记录为 **FIND-SIG-03**。
>
> **KEY-2**：`body_hash` 基于 middleware 实际读到的 `r.Body` 字节。middleware 先读 full body
> 再恢复（`r.Body = io.NopCloser(...)`），可保证下游 handler 读到同一份 body。

### 2.4 校验门顺序（`middleware.GatewaySignature`，`gateway_signature.go:64`）

失败短路，返回 401 + 错误码：

1. 必填头存在性（gateway_id/vehicle_id/timestamp/nonce/signature 非空）→ `GATEWAY_SIGNATURE_MISSING`
2. 算法头若非空须 == `ECDSA-P256-SHA256` → `GATEWAY_SIGNATURE_ALGORITHM_UNSUPPORTED`
3. timestamp 可解析为 int64 → `GATEWAY_SIGNATURE_TIMESTAMP_INVALID`
4. `|server_now - timestamp| <= 5min` → `GATEWAY_SIGNATURE_TIMESTAMP_STALE`
5. **nonce replay**：`claimNonce(db, gatewayID, sha256_hex(nonce))` 插入 `nonce_records`
   （全局唯一 `nonce_hash`）；重复 → `GATEWAY_SIGNATURE_NONCE_REPLAY`
6. 查询 `gateway_identities` by `gateway_id`：无行 → `GATEWAY_SIGNATURE_UNKNOWN_GATEWAY`；
   查询失败 → `GATEWAY_SIGNATURE_LOOKUP_FAILED`
7. `public_key_pem` 非空 → `GATEWAY_SIGNATURE_KEY_UNAVAILABLE`
8. `key_status != REVOKED` → `GATEWAY_SIGNATURE_KEY_REVOKED`
9. `status == ACTIVE` → `GATEWAY_SIGNATURE_IDENTITY_NOT_ACTIVE`
10. `binding_status == ACTIVE` → `GATEWAY_SIGNATURE_BINDING_NOT_ACTIVE`
11. `trust_status == VERIFIED` → `GATEWAY_SIGNATURE_TRUST_NOT_VERIFIED`
12. `revoked_at IS NULL` → `GATEWAY_SIGNATURE_REVOKED`
13. `expires_at` 为空或未来 → `GATEWAY_SIGNATURE_EXPIRED`
14. `fingerprint` 非空时重算比对 → `GATEWAY_SIGNATURE_FINGERPRINT_MISMATCH`（防换钥）
15. `ParseGatewayPublicKey`（P-256 曲线/点在曲线上）→ `GATEWAY_SIGNATURE_KEY_INVALID`
16. body read + `body_hash` → `GATEWAY_SIGNATURE_BODY_READ_FAILED`
17. `VerifyGatewaySignature(pub, signingBase, hex(sig))` → `GATEWAY_SIGNATURE_INVALID`

> **顺序语义**：生命周期门（状态/绑定/信任/过期/吊销）在**签名验证之前**执行。这意味
> 攻击者无需先通过签名即可触发这些 DB 查询（DoS 面：恶意请求会先打到 DB）。BINDING 文档
> 主张「签名验证先于授权」，**实现相反**。见差异矩阵 §4。

### 2.5 Replay 防护（nonce）

- 存储：`nonce_records` 表（migration up20）：
  `id, nonce_hash VARCHAR(128) UNIQUE NOT NULL, gateway_id, action, status, expires_at, used_at, created_at`。
- `claimNonce`：`INSERT ... VALUES (sha256_hex(nonce), gateway_id, 'request_signature', 'USED', now + 5min*2, NOW())`。
  - 插入成功（此前未见）→ 接受。
  - **唯一约束冲突（`nonce_hash` 已存在）→ 判定 replay**，拒绝 `GATEWAY_SIGNATURE_NONCE_REPLAY`。
- **作用域是全局 `nonce_hash`（SHA256(nonce) 全局唯一），而非 per-gateway**。
  即不同 gateway 用了同一 nonce 也会互相冲突 → 拒绝。与 BINDING 文档的 per-gateway 语义
  不一致（见 FIND-SIG-02）。
- `expires_at = now + 600s`（`2 × freshness`）。无清理任务（无定时清过期行），行会累积；
  但 `nonce_hash` 全局唯一意味着过期后同一 nonce 也无法复用（**保守但正确**：永不接受旧 nonce）。
  记录为 **FIND-SIG-04（无过期清理，靠全局唯一硬性失效）**。
- **DB 为 nil 时跳过 replay 检查**（`if db == nil { return true }`）——仅测试/降级路径。

### 2.6 生命周期键状态（`gateway_identities`，up18+up50）

`up18` 建基表（gateway_id/key_algorithm/key_status/rotated_at）；`up50` 补
`status/binding_status/trust_status/revoked_at/expires_at/fingerprint`。middleware 依赖
up50 的列，未运行 up50 的数据集会查询失败（middleware 里有 SCHEMA NOTE）。

---

## 3. 服务端校验语义汇总

| 校验点 | JWT 平面 | GatewaySignature 平面 |
|---|---|---|
| 算法 allowlist | HMAC 家族类型断言（HS256 实际签发） | X-Aegis-Signature-Algorithm 头可选；crypto 层强制 P-256 |
| clock skew | 默认 leeway = 0 | ±300s（`gatewaySignatureFreshness = 5min`） |
| nonce replay window | 无 | nonce 全局唯一 + `expires_at = now+600s`；过期后仍因唯一约束失效 |
| nonce 持久化 | — | `nonce_records` 表（up20），真实 DB |
| key status | HS256 单秘密，无 key_id | `key_status != REVOKED` |
| identity epoch | — | 不在中间件（`status` 近似替代） |
| binding status | — | `binding_status == ACTIVE` |
| capability status | — | 不在中间件（无 capability 维） |

---

## 4. 与 BINDING 文档（`gateway_signed_request_contract.md`）差异矩阵

| # | 主题 | BINDING 文档 | 实现（事实） | 结论 |
|---|---|---|---|---|
| D1 | 签名头 | `GatewaySignature` / `X-Aegis-Signature`（base64 DER），可二选一 | 仅 `X-Aegis-Signature`；**hex DER**（`hex.DecodeString`），非 base64 | **DIVERGES** |
| D2 | 算法头必填 | 必填且必须 == `ECDSA-P256-SHA256` | 可选（仅非空时校验） | **DIVERGES** |
| D3 | nonce 格式 | 32 字符 hex（16 字节） | 任意字符串；只算 sha256 | **DIVERGES**（宽松） |
| D4 | nonce 作用域 | per-gateway（(gateway_id, nonce) 唯一） | 全局 `nonce_hash` 唯一 | **DIVERGES**（更严格但跨 gateway 冲突） |
| D5 | replay 表 | `gateway_nonces` 表 (gateway_id, nonce) | `nonce_records` 表 (nonce_hash 全局唯一) | **DIVERGES**（表名/键不同） |
| D6 | 错误码 | `GATEWAY_SIGNATURE_INVALID/EXPIRED`、`GATEWAY_NONCE_REPLAY`、`GATEWAY_NOT_REGISTERED` | `GATEWAY_SIGNATURE_MISSING/ALGORITHM_UNSUPPORTED/TIMESTAMP_INVALID/TIMESTAMP_STALE/NONCE_REPLAY/UNKNOWN_GATEWAY/KEY_*` 等 16 个细分码 | **DIVERGES**（更细分） |
| D7 | 校验顺序 | 签名先、授权后 | 生命周期门在签名前 | **DIVERGES** |
| D8 | 时间窗 ±300s | 一致 | 一致 | MATCH |
| D9 | low-S 归一化 | 未声明 | 未实现（`ecdsa.VerifyASN1` 接受 high-S） | **GAP（FIND-SIG-01）** |
| D10 | `X-Aegis-Key-Id` / rotation | 头存在（protocol/signature.go 定义） | middleware 未读取/未校验；key 以 gateway_id 定位 | **NOT WIRED** |
| D11 | `operation_id` 进签名 | AUTH 审计意见期望 | **不在签名基**（8 字段无 operation_id），middleware 不读取 | **NOT IMPLEMENTED** |

---

## 5. 安全缺口登记（fail-closed，不粉饰）

| 编号 | 严重度 | 描述 |
|---|---|---|
| FIND-JWT-01 | INFO | JWT 算法 allowlist 是「HMAC 家族」而非精确 HS256；对称秘密场景无实际利用面 |
| FIND-JWT-02 | MINOR | JWT 撤销 = 进程内存 map，非持久、多副本不共享；logout 用 username+expiry 复合键（签发不设 jti） |
| FIND-SIG-01 | **MAJOR** | GatewaySignature `ecdsa.VerifyASN1` **接受 high-S 签名**——未做 low-S 强制。对同一签名基，high-S twin（`S' = n - S`）仍能验证通过。**本会话已用探针实测确认**（DER 解析 `(r,s)` → `S←n−S` 重编码 → `VerifyGatewaySignature` 返回 nil），非仅依赖标准库语义推断。见 §6 如实边界。 |
| FIND-SIG-02 | MINOR | nonce 全局唯一而非 per-gateway；不同 gateway 撞 nonce 会被误拒（正确性方向正确，可用性略有损失） |
| FIND-SIG-03 | MINOR | signing base 不含 query 字符串；query 输入未被签名绑定 |
| FIND-SIG-04 | MINOR | `nonce_records` 无过期行清理任务；行持续累积（靠全局唯一硬性失效，无安全漏洞但会增长） |
| FIND-SIG-05 | INFO | `identity_id` 头非必填、且不参与身份定位（仅 gateway_id）；identity 维度未真正实施 |

**下一步责任主体**：这些缺口由 backend-dev 登记，修复需单独任务卡授权（本卡只做文档+契约测试，
不改生产行为）。auditor 在 G-COMMS 核对本矩阵真实性。

---

## 6. 契约测试（replay 防护）

新增：`apps/cloud-api-go/internal/http/middleware/auth_protocol_integration_test.go`
（`//go:build integration`，真实 MySQL `nonce_records` + `gateway_identities` 表）。

| 测试 | 断言 | 覆盖的审计要求 |
|---|---|---|
| `TestAuthProto_GatewaySignature_NormalPath_Accepted` | 合法签名 + 新 nonce → 200，下游 handler 执行 | 正常路径 |
| `TestAuthProto_GatewaySignature_NonceReplay_Rejected` | 同一请求（同一 nonce）重放 → 401 `GATEWAY_SIGNATURE_NONCE_REPLAY` | **replay nonce → 拒绝** |
| `TestAuthProto_GatewaySignature_StaleTimestamp_Rejected` | 换成一个 10 分钟前的 timestamp → 401 `GATEWAY_SIGNATURE_TIMESTAMP_STALE` | **改时间戳 → 拒绝** |
| `TestAuthProto_GatewaySignature_BodyTamper_Rejected` | 签名基的 body 被篡改（签名与篡改后的 body 不符） → 401 `GATEWAY_SIGNATURE_INVALID` | **body digest 篡改 → 拒绝** |
| `TestAuthProto_GatewaySignature_ExpiredIdentity_Rejected` | `gateway_identities.expires_at` 在过去 → 401 `GATEWAY_SIGNATURE_EXPIRED` | **过期 key → 拒绝** |
| `TestAuthProto_GatewaySignature_RevokedIdentity_Rejected` | `key_status=REVOKED` → 401 `GATEWAY_SIGNATURE_KEY_REVOKED` | 吊销 → 拒绝 |
| `TestAuthProto_JWT_ExpiredToken_Rejected` | 签发 `exp` 已过的 HS256 token → 401 `UNAUTHORIZED` | JWT 过期 → 拒绝 |
| `TestAuthProto_JWT_BadAlgorithm_Rejected` | 用非 HMAC（RS256 伪造）算法签的 token 打 Auth middleware → 401（allowlist 拒绝非 HMAC） | JWT 算法 allowlist |

> **如实边界**：high-S 拒绝（FIND-SIG-01 的修复性断言）**未实现**，故无对应「通过」测试；
> 契约文档单独记录该缺口，不在测试里伪造「已拒绝」。

**运行命令**（正式、fresh）：
```powershell
$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
cd apps/cloud-api-go
go test -tags=integration -run 'TestAuthProto' ./internal/http/middleware/ -v
```

依赖：真实 MySQL 容器 `aegisdrive-rm2-mysql`（127.0.0.1:33308）；测试自行 RunMigrations + seed。

---

## 7. 版本化与治理

- **JWT claims schema**：`AuthClaims`（RegisteredClaims + username + permissions）为 V1。新增字段
  需向后兼容（Go struct 加 omitempty）。
- **signing base**：`AEGIS-SIGN-V1`（8 字段）。任何字段增删/次序改动必须升级 V2 并双端同步。
- **错误码**：细分为 16 个 `GATEWAY_SIGNATURE_*`，属 API 契约一部分；新增须登记，不得复用码。
- **nonce_records / gateway_identities schema**：migration 登记制；修改需治理批准 + 新迁移号。

---

## 8. 本卡完成范围声明

本卡（AUTH-PROTOCOL-01）交付：
1. 本契约文档（代码为事实源，逐字段对照，如实标 DIVERGES / NOT IMPLEMENTED）。
2. replay 防护契约测试（真实 DB），覆盖审计要求的 replay/改时间戳/body 篡改/过期 key。
3. 证据七件套 `evidence/v29/v292-auth-proto/<ts>/`。

本卡**不修改**任何生产认证行为（middleware/crypto/authsvc）。所有 FIND-* 缺口由本卡登记，
修复待单独授权任务卡。


