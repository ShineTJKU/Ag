# Gateway Profile Fingerprint Protocol Specification

- **文档日期**: 2026-07-03
- **文档性质**: Gateway profile fingerprint 协议规范与当前实现缺口记录
- **关联文档**: `docs/architecture/aegisdrive_protocol_contract_v1.md` §3
- **状态**: PARTIAL（DB schema 缺 `fingerprint_algorithm` 列，Cloud 读路径按 shape 路由重算）

---

## 1. 协议定义

### 1.1 Fingerprint 计算对象

**仅公钥字符串参与 fingerprint 计算。** 不存在"整个 profile JSON 的 fingerprint"。

尽管 C++ Gateway 的错误名为 `PROFILE_FINGERPRINT_MISMATCH`，实际比较的是 `public_key_fingerprint` 字段（公钥指纹），不是整个 profile 的指纹。

### 1.2 支持的算法

| 算法标识 | 输入格式 | 计算方式 | 使用方 |
|----------|----------|----------|--------|
| `SHA256_AEGIS_ECDH_P256_SEC1` | `AEGIS-ECDH-P256:{base64(0x04\|X\|Y)}` | `SHA256(aegis_string_bytes)` | C++ Gateway（始终使用）、Cloud API（AEGIS 输入时） |
| `SHA256_SPKI_DER` | PEM `PUBLIC KEY` block | `SHA256(SPKI_DER_bytes)` | Cloud API（PEM 输入时） |
| ~~`SHA256(PEM_body)`~~ | PEM body (无 header/footer) | `SHA256(pem_body_string)` | **FORBIDDEN** — 非规范，旧脚本误用 |

### 1.3 算法选择规则

**当前实现（PARTIAL）**: Cloud API 按 `public_key_pem` 列存储值的 shape 路由：

| 存储值 shape | Cloud 读路径算法 | Gateway 本地算法 | 是否一致 |
|--------------|------------------|------------------|----------|
| `AEGIS-ECDH-P256:...` | `SHA256(AEGIS_string)` | `SHA256(AEGIS_string)` | ✅ 一致 |
| `-----BEGIN PUBLIC KEY-----...` | `SHA256(SPKI_DER)` | `SHA256(AEGIS_string)` | ❌ **不一致** |
| 64 字符 hex | 透传（legacy） | `SHA256(AEGIS_string)` | ❌ **不一致** |

**目标实现（FULL）**: DB 增加 `fingerprint_algorithm` 列，Cloud 和 Gateway 比较时使用 `(algorithm, fingerprint)` pair。

---

## 2. 当前实现缺口

### 2.1 DB Schema 缺口

**当前 schema** (`gateway_identities` 表):

```sql
public_key_pem TEXT,                          -- 存储 PEM 或 AEGIS string（无约束）
public_key_fingerprint VARCHAR(128),          -- 存储 fingerprint（无算法标识）
key_algorithm VARCHAR(32) DEFAULT 'ECDSA_P256', -- 这是密钥算法，不是 fingerprint 算法
```

**缺失**: `fingerprint_algorithm VARCHAR(64)` 列（protocol contract §3.3 要求）。

### 2.2 Cloud API 写路径（Enrollment）

- **位置**: `apps/cloud-api-go/internal/http/handlers/vehicle.go:524-527`
- **行为**: 写入 `payload.PublicKeyFingerprint`（客户端发送值），**不重算，不存储算法标识**。
- **问题**: 客户端可以用任何算法计算 fingerprint 发送，Cloud 无法知道用了哪个算法。

### 2.3 Cloud API 读路径（Profile）

- **位置**: `apps/cloud-api-go/internal/http/handlers/vehicle.go:850, 893-918`
- **行为**: **不读 DB 的 `public_key_fingerprint` 列**，从 `public_key_pem` 列值按 shape 重算。
- **问题**: shape 路由导致 PEM 存储时用 SPKI_DER 算法，AEGIS 存储时用 AEGIS 算法。如果 enrollment 时存了 PEM，但 Gateway 用 AEGIS 算法，必然 mismatch。

### 2.4 C++ Gateway 本地计算

- **位置**: `apps/gateway-cpp/src/gateway_identity_manager.cpp:306,323`
- **行为**: 始终用 `FingerprintFromAegisString(profile_.public_key)` = `SHA256(AEGIS_string)`。
- **问题**: 永远用 AEGIS 算法，不管 Cloud 返回什么算法。如果 Cloud 返回 SPKI_DER 算法的 fingerprint，必然 mismatch。

### 2.5 比较逻辑

- **位置**: `apps/gateway-cpp/src/gateway_identity_manager.cpp:499-504`
- **行为**: 纯字符串比较 `cloud_fingerprint != profile_.public_key_fingerprint`。
- **问题**: 不比较算法标识（因为 DB 和 profile 都没有 `fingerprint_algorithm` 字段）。如果两边用了不同算法，同一把 key 也会 mismatch。

---

## 3. 正确的 Enrollment 流程

**必须使用 AEGIS string 格式 enroll**，确保 DB 存储 AEGIS string，Cloud 读路径走 AEGIS 算法，与 Gateway 一致。

### 3.1 Enrollment 请求体

```json
{
  "vehicle_id": "VEH-OTA-RC2",
  "gateway_id": "GW-OTA-RC2",
  "public_key_pem": "AEGIS-ECDH-P256:BLj3GGTeF93P1AOvjt+eLjrS5cwhlQ5N4W/lZSIP5oW5rqZEEgt39fMi0vWkYWJ/ROu9xH8AqvXYZDThwgX0Ksc=",
  "public_key_fingerprint": "63dc9af5cc3e5bffbed29ed33e15f2fcc1756bc1617d0b5fdf3858c25a5ce72d",
  "enrollment_token": "...",
  "nonce": "nonce-ota-...",
  "proof_of_possession_signature": "..."
}
```

> 注意: `public_key_pem` 字段名虽为 PEM，但实际存储 AEGIS string。这是历史命名，不改列名以保持兼容。

### 3.2 三方一致性验证

| 方 | public_key 值 | fingerprint 算法 | fingerprint 值 |
|----|---------------|------------------|-----------------|
| Enrollment 脚本 | `AEGIS-ECDH-P256:...` | `SHA256(AEGIS_string)` | `63dc9af5...` |
| Cloud DB (写入) | `AEGIS-ECDH-P256:...` | (存储客户端值) `63dc9af5...` | `63dc9af5...` |
| Cloud Profile (重算) | (读 DB) `AEGIS-ECDH-P256:...` | `SHA256(AEGIS_string)` | `63dc9af5...` |
| Gateway (本地) | `AEGIS-ECDH-P256:...` | `SHA256(AEGIS_string)` | `63dc9af5...` |

**全部一致 → 无 mismatch。**

### 3.3 错误的 Enrollment（导致 mismatch）

```json
{
  "public_key_pem": "-----BEGIN PUBLIC KEY-----\nMFkwEwYH...\n-----END PUBLIC KEY-----\n",
  "public_key_fingerprint": "e5f9a8bd...（SHA256 of PEM body，非规范）"
}
```

- Cloud DB 存 PEM → Cloud Profile 读路径用 `SHA256(SPKI_DER)` → `cd3b6ee4...`
- Gateway 本地用 `SHA256(AEGIS_string)` → `63dc9af5...`
- `cd3b6ee4...` ≠ `63dc9af5...` → **MISMATCH**

---

## 4. 不参与 Fingerprint 的字段

以下字段**永远不参与** fingerprint 计算：

- `profile_fingerprint` / `public_key_fingerprint` 本身（自指）
- `private_key_path`（本地 runtime 路径）
- `cloud_base_url`（运行时配置）
- `binding_status` / `cloud_verified_binding_status`（运行时状态）
- `profile_sync_status` / `last_profile_sync_at` / `profile_fresh_until`（运行时状态）
- `last_profile_error`（运行时状态）
- `gateway_id` / `vehicle_id`（标识符，不参与公钥指纹）
- `contract address` / `chainId` / `endpoint`（链配置，不参与公钥指纹）

**参与 fingerprint 的字段**: 仅 `public_key`（公钥字符串）。

---

## 5. 修复原则

1. **`public_key_fingerprint` 字段永远不参与 fingerprint 计算** — 它是结果，不是输入。
2. **本地 runtime 字段不参与 fingerprint** — `private_key_path`、`cloud_base_url` 等。
3. **contract address / chainId / gateway_id / vehicle_id / grants / identity 不参与公钥 fingerprint** — 这些是业务字段，不是公钥材料。
4. **deploy_all 不触碰 profile.json 或 gateway_identities** — 它只写 `contract_addresses.besu.json`。
5. **Cloud 和 Gateway 必须用同一份 fixture 测试**: Go 计算 fingerprint，C++ 计算 fingerprint，两者必须完全相等。
6. **如果只是旧 profile.json，重新生成 profile 并说明原因** — 不是手动编辑 profile.json 糊过去，而是用正确的 AEGIS string 格式重新 enroll。
7. **协议规范缺失部分**: 本文档补齐。

---

## 6. 升级到 FULL 的路径

### 6.1 DB Schema 升级

```sql
ALTER TABLE gateway_identities ADD COLUMN fingerprint_algorithm VARCHAR(64) DEFAULT 'SHA256_AEGIS_ECDH_P256_SEC1';
```

### 6.2 Cloud API 升级

- Enrollment: 存储 `fingerprint_algorithm`（从客户端接收或按 shape 推断）
- Profile 读路径: 优先读 DB 的 `public_key_fingerprint` + `fingerprint_algorithm`，不重算
- 比较时: 比较 `(algorithm, fingerprint)` pair

### 6.3 Gateway 升级

- profile.json 增加 `fingerprint_algorithm` 字段
- 比较时: 比较 `(algorithm, fingerprint)` pair
- 如果算法不一致，明确报错 `FINGERPRINT_ALGORITHM_MISMATCH`（而非模糊的 `PROFILE_FINGERPRINT_MISMATCH`）

### 6.4 验证 fixture

```
Go:     FingerprintFromAegisString("AEGIS-ECDH-P256:{known_sec1}")  → {expected_fp}
C++:    FingerprintFromAegisString("AEGIS-ECDH-P256:{known_sec1}")  → {expected_fp}
Assert: Go == C++
```

---

## 7. 已知受影响实例

| 实例 | 原因 | 修复方式 |
|------|------|----------|
| GW-OTA-RC1 | 旧脚本用真实 PEM enroll，DB 存 PEM | 用 RC2 + AEGIS string 重新 enroll（不修改 RC1 历史数据） |
| GW-OTA-GW | 同上，DB 存 PEM | 同上 |

---

*本协议规范由 profile fingerprint mismatch 根因分析生成，作为 `aegisdrive_protocol_contract_v1.md` §3 的补充。*
