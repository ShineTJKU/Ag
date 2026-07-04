# AegisDrive OTA 端到端交互协议与契约架构规范

版本：v1.0  
状态：CURRENT + TARGET + RESERVED 混合契约  
适用范围：Cloud API、C++ Gateway、Vehicle Simulator、Qt OTA 面板、Console Web、Evidence Service、Besu Anchor，以及后续 Vehicle Ingress / MessageBus 接入边界。

本文是 AegisDrive OTA 端到端交互协议与契约架构规范，不是普通功能说明书。后续接口对齐、UI 展示、状态机验收、端到端测试和交付材料均应以本文为基准。本文只描述当前已经验证的真实链路、明确的目标契约和预留边界；未落地能力必须标注为 TARGET 或 RESERVED，不得写成 CURRENT。

## 1. 文档定位与适用范围

本文约束以下模块的交互语义：

| 模块 | 职责边界 |
| --- | --- |
| Cloud API | 固件上传、发布、campaign、授权、key-grant、evidence 接收、anchor 触发、管理端查询。 |
| C++ Gateway | profile 拉取、manifest/chunk 下载、key-grant 请求、Gateway private key unwrap、AES-GCM 解密、hash 校验、simulator install、runtime evidence 创建。 |
| Vehicle Simulator | 虚拟车辆安装、版本变更、latest install、reset、events clear、door action 等车端仿真动作。 |
| Qt OTA 面板 | 车机侧交互展示，只展示 Gateway/Simulator/Evidence 返回的真实状态。 |
| Console Web | 云端管理、OTA 发布、日志、Evidence、Besu Anchor 审计展示。 |
| Evidence Service | canonical evidence 入库、hash chain、anchor status 管理。 |
| Besu Anchor | 链上锚定摘要和回执查询，不承载固件包或普通遥测。 |
| Vehicle Ingress / MessageBus | RESERVED，后续高并发车辆侧入口和异步 worker 边界。 |

## 2. 当前已验证真实闭环

CURRENT：当前已经跑通的 OTA 主链路为：

```text
Cloud upload
-> publish
-> campaign authorization
-> Gateway profile
-> manifest/chunk download
-> key-grant
-> ECDH-P256 wrapped CEK delivery
-> Gateway private key unwrap
-> AES-256-GCM decrypt
-> reassembled hash verify
-> simulator install
-> canonical evidence
-> Besu anchor
```

已验证关键状态：

| 状态/字段 | 当前验证结果 |
| --- | --- |
| key_delivery_mode | gateway_public_key_wrapped |
| gateway_key_algorithm | ECDH_P256 |
| Gateway unwrap | GATEWAY_KEY_UNWRAP_COMPLETED |
| AES-GCM tag | AES_GCM_AUTH_TAG_VERIFIED |
| reassembled hash | REASSEMBLED_HASH_VERIFIED |
| install result | INSTALL_SUCCESS |

CURRENT 代码事实：

| 能力 | 位置 |
| --- | --- |
| Cloud 上传生成 CEK，AES-256-GCM 加密固件，release_default 静态包裹保存 | `apps/cloud-api-go/internal/application/otasvc/service.go` |
| Cloud key-grant 校验 scoped authorization，再解 release_default | `apps/cloud-api-go/internal/application/keygrantsvc/service.go` |
| Cloud 使用 Gateway public key envelope wrap CEK | `apps/cloud-api-go/internal/infrastructure/crypto/gateway_wrap.go` |
| key-grant 返回 gateway_public_key_wrapped 字段组 | `apps/cloud-api-go/internal/http/handlers/ota.go` |
| Gateway 生成/保存 ECDH_P256 identity keypair | `apps/gateway-cpp/src/gateway_identity_manager.cpp` |
| Gateway unwrap wrapped CEK，再 AES-GCM 解包 | `apps/gateway-cpp/src/gateway_ota_runtime.cpp` |
| Vehicle Simulator 暴露 `/install` 和 `/simulator/cockpit/state` | `apps/vehicle-simulator/src/main.py` |
| Console 对无 block_number 的 ANCHORED 做降级展示 | `apps/console-web/src/api/evidence.ts`, `apps/console-web/src/utils/statusMapper.ts` |
| Qt OTA 面板展示 key/package decrypt、evidence、latest install | `apps/qt-cockpit/qml/OtaProcessPanel.qml` |

## 3. 总体架构边界

Cloud API 是 OTA 管理与可信裁决中心。它负责上传、发布、campaign 授权、key-grant、Evidence 接收和锚定入口。Cloud API 不应把固件内容、CEK 或 Gateway private key 写入链上。

C++ Gateway 是车辆侧执行代理。它必须从 Cloud 拉取 profile，下载 manifest/chunk，请求 key-grant，用本地 private key unwrap CEK，验证 AES-GCM tag，校验 plaintext/reassembled hash，然后调用 Vehicle Simulator 完成安装。

Vehicle Simulator 是虚拟车辆执行面。它只负责安装动作、车端状态、版本、A/B 分区、latest install 和 cockpit state，不负责 Cloud 授权判断。

Qt OTA 面板和 Console Web 都是展示与操作层。它们必须展示协议状态，不得自行推断 INSTALL_SUCCESS、ANCHORED、解密完成或授权通过。

Evidence Service 是可信证据流水账。它负责 canonical evidence 入库、previous/current hash chain、anchor_status、tx_hash、block_number 等状态，不负责 UI 成功态推断。

Besu Anchor 只锚定摘要和审计回执。只有真实 tx_hash 与 block_number 同时存在时，才能展示 ANCHORED。

## 4. 证书替代信任模型

CURRENT：AegisDrive 当前采用“链上身份 + Gateway Identity + Gateway public key enrollment + scoped authorization + evidence hash chain + chain anchored audit”的信任模型。

核心规则：

| 规则 | 说明 |
| --- | --- |
| Gateway Identity | Cloud 维护 gateway_id、public_key、key_algorithm、key_status。 |
| Gateway public key enrollment | Gateway enrollment 或 fingerprint-only 迁移路径登记 ECDH_P256 public key。 |
| Gateway 本地 private key | 仅保存在 Gateway 本地 identity key 文件中，不上传 Cloud。 |
| release_default 静态保护 | CEK 在 Cloud DB 中仍由 OTAKeyWrapSecret 派生 KEK 静态包裹。 |
| scoped authorization | campaign/model/vehicle grant 只表达授权，不承载 key material。 |
| Gateway public key wrapping | key-grant 时 Cloud 用 Gateway public key envelope wrap CEK。 |
| revocation | gateway、vehicle、grant、identity key 被 revoked 后不得继续发放 key-grant。 |
| 请求级签名/HMAC | RESERVED，后续加入 request signature、nonce、seq、timestamp 防重放。 |
| evidence hash chain | Evidence Service 维护 prev/current hash 链。 |
| chain anchored audit | Besu Anchor 只锚定摘要回执。 |

Cloud 不能直接把 CEK 返回给 Gateway。Cloud 只能返回面向 Gateway public key 封装后的 `wrapped_for_gateway_key_b64`。Gateway private key 不出本地。Gateway unwrap 成功后才能获得 CEK。CEK 只用于 AES-256-GCM 解密固件包。

## 5. OTA 端到端阶段定义

| 阶段 | 输入 | 输出 | 约束 |
| --- | --- | --- | --- |
| 1. Cloud Upload | 固件文件、publisher_id、version、model/vehicle scope、encryption_mode | release_id、package_hash、plaintext_hash、manifest_hash、release_default key record | publisher_id 必须使用 `OTA_PUBLISHER_` 前缀；旧 publisher 必须拒绝。 |
| 2. Release Publish | release_id | RELEASE_PUBLISHED | 必须经过发布权限和 publisher 校验。 |
| 3. Campaign Authorization | campaign_id、release_id、vehicle/model/campaign scope | grant_id / authorization record | 授权 grant 和 key material 不得混用。 |
| 4. Gateway Profile | gateway_id | gateway profile、gateway_key_algorithm、public key status、active_grants | profile 必须能表达 `ECDH_P256` 和 fingerprint-only 迁移状态。 |
| 5. Manifest / Chunk Download | release_id、vehicle_id、gateway_id | manifest、chunks、chunk hash status | 缺失 chunk 返回 CHUNK_MISSING；hash 不一致返回 CHUNK_HASH_MISMATCH。 |
| 6. Key Grant | release_id、vehicle_id、gateway_id、public_key | gateway_public_key_wrapped key grant | 不返回 `key_material_b64`；缺 public key 或算法不支持必须拒绝。 |
| 7. Gateway Key Unwrap | wrapped_for_gateway_key_b64、ephemeral_public_key_b64、Gateway local private key | CEK | unwrap 失败不能继续解密，不能 INSTALL_SUCCESS。 |
| 8. Package Decrypt | CEK、encrypted package/chunks、iv、auth tag | plaintext package | AES-GCM tag 必须验证。 |
| 9. Reassembled Hash Verify | plaintext package/chunks、expected_plaintext_hash | REASSEMBLED_HASH_VERIFIED / REASSEMBLED_HASH_MISMATCH | mismatch 必须拒绝安装。 |
| 10. Simulator Install | 绝对 package path、version、release_id、vehicle_id | SIMULATOR_INSTALL_SUCCESS / SIMULATOR_INSTALL_FAILED | package path 必须是绝对路径，不允许静默失败。 |
| 11. Canonical Evidence | runtime install result | canonical_evidence_id | canonical evidence 是 latest install 默认展示的可信安装证据。 |
| 12. Besu Anchor | canonical evidence hash / batch root | anchor_tx_hash、anchor_block_number、anchor_status | ANCHORED 必须同时有 tx_hash 和 block_number。 |

## 6. 统一字段命名规范

后端、Gateway、Simulator 的协议字段统一使用 snake_case。前端如需 camelCase，只能在 API client 边界转换。禁止同一语义出现 `releaseId/release_id`、`publisher/publisher_id` 混用。

| 字段 | 语义 | 状态 |
| --- | --- | --- |
| flow_id | 一次 OTA 闭环全局流程 ID | TARGET |
| request_id | 单次请求 ID | CURRENT 部分接口已有，TARGET 全链路强制 |
| correlation_id | 跨服务关联 ID | RESERVED |
| vehicle_id | 车辆 ID | CURRENT |
| gateway_id | Gateway ID | CURRENT |
| release_id | 固件 release ID | CURRENT |
| campaign_id | OTA campaign ID | CURRENT |
| grant_id | scoped authorization grant ID | CURRENT |
| key_grant_id | key-grant 使用的授权 ID | CURRENT |
| publisher_id | 发布者 ID，必须 `OTA_PUBLISHER_...` | CURRENT 部分接口为 `publisher`，TARGET 统一 |
| algorithm | 当前内容加密算法；现有返回 `AES-256-GCM` | CURRENT |
| content_key_algorithm | CEK 对固件内容使用的算法，建议 `AES_256_GCM` | TARGET |
| key_delivery_mode | key delivery 模式，当前为 `gateway_public_key_wrapped` | CURRENT |
| gateway_key_algorithm | Gateway Identity public key 算法，当前为 `ECDH_P256` | CURRENT |
| wrap_algorithm | 规范字段，建议 `ECDH_P256_AES_256_GCM` | TARGET |
| gateway_wrap_algorithm | 当前 Cloud 实现字段，值为 `ECDH-P256+AES-256-GCM` | CURRENT |
| wrapped_for_gateway_key_b64 | 面向 Gateway public key 封装后的 CEK | CURRENT |
| ephemeral_public_key_b64 | Cloud 临时 ECDH public key | CURRENT |
| wrap_nonce_b64 | 规范字段，wrap nonce 的 base64 表示 | TARGET |
| wrap_tag_b64 | 规范字段，wrap auth tag 的 base64 表示 | TARGET |
| gateway_wrap_nonce_hex | 当前实现字段，wrap nonce 的 hex 表示 | CURRENT |
| gateway_wrap_auth_tag_hex | 当前实现字段，wrap auth tag 的 hex 表示 | CURRENT |
| package_hash | 密文包或 manifest 中 package hash；文档/接口必须注明语义 | CURRENT |
| plaintext_hash | 解密后的明文包 hash | CURRENT 部分字段为 plaintext_package_sha256 |
| reassembled_hash | chunk 重组后的 hash | TARGET，CURRENT 为 reassembled_firmware_sha256 |
| manifest_hash | manifest hash | CURRENT |
| evidence_id | Evidence event ID | CURRENT |
| canonical_evidence_id | canonical OTA runtime evidence ID | TARGET 命名，CURRENT 存在 evidence_id |
| wrapper_audit_status | 外层 `/gateway/ota/install` wrapper audit 上传状态 | TARGET 命名，CURRENT 为 evidence_upload_status |
| anchor_tx_hash | 链上锚定 tx hash | TARGET 命名，CURRENT 常见为 tx_hash |
| anchor_block_number | 链上锚定 block number | TARGET 命名，CURRENT 常见为 block_number |
| anchor_status | 锚定状态 | CURRENT |
| install_status | 安装状态 | CURRENT |
| reject_reason | 拒绝原因 | TARGET，CURRENT 常见为 failure_reason/reason_code |
| policy_version | 策略版本 | RESERVED |
| created_at | 创建时间 | CURRENT |
| updated_at | 更新时间 | CURRENT |

## 7. 统一响应结构

TARGET：面向 Qt、Console、Gateway、Simulator、Evidence 的交互接口应逐步统一为以下 envelope。

成功响应：

```json
{
  "ok": true,
  "code": "OK",
  "data": {},
  "flow_id": "flow-...",
  "request_id": "req-...",
  "correlation_id": "flow-...",
  "timestamp": 1782720000
}
```

失败响应：

```json
{
  "ok": false,
  "code": "KEY_GRANT_DENIED",
  "message": "human readable message",
  "detail": {},
  "flow_id": "flow-...",
  "request_id": "req-...",
  "correlation_id": "flow-...",
  "timestamp": 1782720000
}
```

CURRENT：Cloud API 现有 envelope 使用 `success/code/message/data/request_id/timestamp`，Gateway 和 Simulator 仍存在 `success/status/decision/reason_code/failure_reason` 等历史结构。迁移时不得破坏现有 OTA 主链路。

## 8. Key Grant 契约

### 8.1 Request

CURRENT 最小请求：

```json
{
  "vehicle_id": "VH-FLEET-001",
  "gateway_id": "GW-FLEET-001",
  "public_key": "AEGIS-ECDH-P256:...",
  "previous_public_key_fingerprint": "..."
}
```

TARGET 完整请求：

```json
{
  "release_id": "FW-OTA-001",
  "campaign_id": "CAMP-...",
  "vehicle_id": "VH-FLEET-001",
  "gateway_id": "GW-FLEET-001",
  "flow_id": "flow-...",
  "request_id": "req-...",
  "correlation_id": "flow-...",
  "gateway_profile_version": "p0-profile-v1",
  "public_key": "AEGIS-ECDH-P256:..."
}
```

### 8.2 Response

CURRENT 响应字段：

```json
{
  "key_delivery_mode": "gateway_public_key_wrapped",
  "gateway_key_algorithm": "ECDH_P256",
  "gateway_wrap_algorithm": "ECDH-P256+AES-256-GCM",
  "algorithm": "AES-256-GCM",
  "wrapped_for_gateway_key_b64": "...",
  "ephemeral_public_key_b64": "...",
  "gateway_wrap_nonce_hex": "...",
  "gateway_wrap_auth_tag_hex": "...",
  "key_grant_id": "AG-...",
  "key_grant_status": "KEY_GRANT_ALLOWED",
  "iv_hex": "...",
  "auth_tag_hex": "..."
}
```

TARGET 规范字段：

```json
{
  "key_delivery_mode": "gateway_public_key_wrapped",
  "gateway_key_algorithm": "ECDH_P256",
  "content_key_algorithm": "AES_256_GCM",
  "wrap_algorithm": "ECDH_P256_AES_256_GCM",
  "wrapped_for_gateway_key_b64": "...",
  "ephemeral_public_key_b64": "...",
  "wrap_nonce_b64": "...",
  "wrap_tag_b64": "...",
  "key_version": "v1",
  "expires_at": "2026-06-30T12:30:00Z",
  "flow_id": "flow-...",
  "request_id": "req-...",
  "correlation_id": "flow-..."
}
```

禁止返回字段：

| 字段 | 结论 |
| --- | --- |
| key_material_b64 | 禁止作为新 key-grant 响应字段。旧文档/测试残留必须迁移。 |
| release_data_key | 禁止返回。 |
| cek | 禁止返回。 |
| raw_key | 禁止返回。 |
| plaintext_key | 禁止返回。 |

## 9. OTA 状态机

| 状态 | 进入条件 | 下一步 |
| --- | --- | --- |
| UPLOAD_RECEIVED | Cloud 收到上传请求 | UPLOAD_VALIDATED / INSTALL_REJECTED |
| UPLOAD_VALIDATED | 文件、publisher、size、suffix 校验通过 | PUBLISHER_VERIFIED |
| PUBLISHER_VERIFIED | publisher_id 使用 `OTA_PUBLISHER_` 前缀 | RELEASE_PUBLISHED |
| RELEASE_PUBLISHED | release 发布成功 | CAMPAIGN_CREATED |
| CAMPAIGN_CREATED | campaign 创建成功 | CAMPAIGN_AUTHORIZED |
| CAMPAIGN_AUTHORIZED | campaign/model/vehicle scoped grant 生效 | GATEWAY_PROFILE_LOADED |
| GATEWAY_PROFILE_LOADED | Gateway profile active 且 identity active | MANIFEST_DOWNLOADED |
| MANIFEST_DOWNLOADED | manifest 下载成功 | MANIFEST_VERIFIED |
| MANIFEST_VERIFIED | release_id/version/package_hash/merkle_root 匹配 | CHUNKS_DOWNLOADING |
| CHUNKS_DOWNLOADING | 开始下载 chunks | CHUNKS_DOWNLOADED / CHUNK_MISSING / CHUNK_HASH_MISMATCH |
| CHUNKS_DOWNLOADED | chunk 数量和 hash 校验通过 | KEY_GRANT_REQUESTED |
| KEY_GRANT_REQUESTED | Gateway 请求 key-grant | KEY_GRANT_ALLOWED / KEY_GRANT_DENIED |
| KEY_GRANT_ALLOWED | Cloud 校验授权并返回 wrapped CEK | GATEWAY_KEY_UNWRAP_STARTED |
| KEY_GRANT_DENIED | 授权、身份、公钥、release 状态不满足 | INSTALL_REJECTED |
| GATEWAY_KEY_UNWRAP_STARTED | Gateway 开始本地 unwrap | GATEWAY_KEY_UNWRAP_COMPLETED / GATEWAY_KEY_UNWRAP_FAILED |
| GATEWAY_KEY_UNWRAP_COMPLETED | 得到 CEK | PACKAGE_DECRYPTION_STARTED |
| GATEWAY_KEY_UNWRAP_FAILED | unwrap 或 wrap auth 失败 | INSTALL_FAILED |
| PACKAGE_DECRYPTION_STARTED | 开始 AES-256-GCM decrypt | AES_GCM_AUTH_TAG_VERIFIED / INSTALL_FAILED |
| AES_GCM_AUTH_TAG_VERIFIED | GCM tag 校验通过 | PACKAGE_DECRYPTION_COMPLETED |
| PACKAGE_DECRYPTION_COMPLETED | 得到 plaintext package | REASSEMBLED_HASH_VERIFIED / REASSEMBLED_HASH_MISMATCH |
| REASSEMBLED_HASH_VERIFIED | 明文 hash 与 expected_plaintext_hash 一致 | SIMULATOR_INSTALL_REQUESTED |
| REASSEMBLED_HASH_MISMATCH | 明文 hash 不一致 | INSTALL_FAILED |
| SIMULATOR_INSTALL_REQUESTED | Gateway 调 simulator install | SIMULATOR_INSTALL_SUCCESS / SIMULATOR_INSTALL_FAILED |
| SIMULATOR_INSTALL_SUCCESS | simulator 版本/slot 更新成功 | EVIDENCE_CREATED |
| SIMULATOR_INSTALL_FAILED | simulator 拒绝或不可达 | INSTALL_FAILED |
| EVIDENCE_CREATED | Gateway runtime 生成 canonical evidence payload | EVIDENCE_STORED / INSTALL_FAILED |
| EVIDENCE_STORED | Cloud Evidence Service 入库成功 | ANCHOR_PENDING / ANCHORED |
| ANCHOR_PENDING | tx_hash 缺失，或 tx_hash 存在但 block_number 缺失 | ANCHORED / ANCHOR_FAILED |
| ANCHORED | tx_hash 与 block_number 同时存在 | INSTALL_SUCCESS |
| ANCHOR_FAILED | 锚定失败或链不可用 | INSTALL_SUCCESS / ANCHOR_FAILED，按业务展示组合态 |
| INSTALL_SUCCESS | install 成功且 canonical evidence 已记录；anchor 可为 pending | 终态 |
| INSTALL_FAILED | install、decrypt、hash、simulator、canonical evidence 失败 | 终态 |
| INSTALL_REJECTED | policy/auth/profile/publisher 拒绝 | 终态 |

注意：INSTALL_SUCCESS 与 ANCHOR_PENDING 可以并存。Anchor pending 不应回滚真实安装成功，但 UI 必须显示锚定仍 pending。

## 10. Evidence 语义规范

### 10.1 Canonical Evidence

canonical evidence 是 Gateway runtime 内部在真实 OTA install 完成后生成的 `OTA_INSTALL_RESULT` / `OTA_INSTALL_RUNTIME_RESULT` 语义证据，是 latest install 默认展示的可信安装证据。它来自 Gateway runtime 的真实 install result，包含 release_id、vehicle_id、gateway_id、hash、decrypt status、slot、simulator result 等事实。

CURRENT：Gateway runtime 在 `apps/gateway-cpp/src/gateway_ota_runtime.cpp` 中调用 `/api/v1/evidence/events`，成功后把 `evidence_id` 写入 `runtime/gateway/ota/latest_install.json`。

### 10.2 Wrapper Audit

wrapper audit 是 `/gateway/ota/install` 外层请求包装层产生的请求审计记录。如果保留，它只能作为 `OTA_INSTALL_REQUEST_WRAPPER` 或调试审计使用，不参与 install success 主判断。

CURRENT：外层 Gateway API 会尝试上传 `evidence_event`，返回 `evidence_upload_status`。该字段可能失败，但 Gateway runtime 内部 canonical evidence 已成功。UI 不得用 wrapper audit failed 覆盖 canonical evidence success。

### 10.3 展示规则

| 情况 | 主状态 | 详情区 |
| --- | --- | --- |
| canonical evidence success，wrapper audit failed | INSTALL_SUCCESS | wrapper_audit_status=FAILED |
| canonical evidence failed，wrapper audit success | INSTALL_FAILED / EVIDENCE failure | wrapper audit 仅作参考 |
| tx_hash 存在但 block_number 为空 | ANCHOR_PENDING / PENDING_RECEIPT | 展示 tx_hash 和 pending reason |
| tx_hash 与 block_number 同时存在 | ANCHORED | 展示 tx_hash、block_number |
| 无 canonical evidence_id | CANONICAL_EVIDENCE_MISSING | 不得展示最终可信成功 |

## 11. 错误码规范

### 通用错误

OK、BAD_REQUEST、SCHEMA_ERROR、UNAUTHORIZED、FORBIDDEN、NOT_FOUND、CONFLICT、INTERNAL_ERROR

### Publisher / Campaign

PUBLISHER_REJECTED、OLD_PUBLISHER_REJECTED、CAMPAIGN_NOT_AUTHORIZED、MODEL_SCOPE_MISMATCH、VEHICLE_SCOPE_MISMATCH

### Key Grant / Key Wrapping

GATEWAY_PUBLIC_KEY_MISSING、GATEWAY_PUBLIC_KEY_INVALID、GATEWAY_KEY_ALGORITHM_UNSUPPORTED、KEY_DELIVERY_MODE_UNSUPPORTED、KEY_GRANT_NOT_FOUND、KEY_GRANT_DENIED、KEY_GRANT_EXPIRED、KEY_GRANT_REVOKED、KEY_WRAP_FAILED、KEY_UNWRAP_FAILED、WRAPPED_KEY_MISSING、WRAPPED_KEY_FORMAT_INVALID、ECDH_SHARED_SECRET_FAILED、AES_KEY_WRAP_AUTH_FAILED、KEY_MATERIAL_LEAK_BLOCKED

CURRENT 代码中相近错误包括：GATEWAY_PUBLIC_KEY_REQUIRED、GATEWAY_PUBLIC_KEY_MISMATCH、GATEWAY_KEY_WRAP_FAILED、gateway_key_unwrap_failed。TARGET：统一映射到上表。

### Crypto / Chunk / Hash

UNSUPPORTED_CRYPTO_ALGORITHM、LEGACY_CRYPTO_REJECTED、AES_GCM_DECRYPT_FAILED、AES_GCM_AUTH_TAG_FAILED、CHUNK_MISSING、CHUNK_HASH_MISMATCH、REASSEMBLED_HASH_MISMATCH

### Simulator

SIMULATOR_INSTALL_FAILED、SIMULATOR_PATH_INVALID、SIMULATOR_UNAVAILABLE

### Evidence / Anchor

CANONICAL_EVIDENCE_MISSING、CANONICAL_EVIDENCE_UPLOAD_FAILED、WRAPPER_EVIDENCE_UPLOAD_FAILED、EVIDENCE_DUPLICATE_SUPPRESSED、EVIDENCE_SEMANTIC_CONFLICT、LATEST_INSTALL_EVIDENCE_AMBIGUOUS、EVIDENCE_STORE_FAILED、ANCHOR_PENDING、ANCHOR_FAILED、BESU_GAS_PRICE_UNAVAILABLE、BESU_RECEIPT_PENDING

## 12. UI 交互契约

Qt OTA 面板和 Console Web 至少展示以下字段：

| 字段 | 展示要求 |
| --- | --- |
| vehicle_id / gateway_id | 当前车辆和 Gateway |
| current_version / target_version | 当前版本和目标版本 |
| publisher_id | 必须展示 `OTA_PUBLISHER_...` |
| campaign_id / release_id / grant_scope | 授权来源和 release |
| key_delivery_mode | 必须展示 `gateway_public_key_wrapped` |
| gateway_key_algorithm | 必须展示 `ECDH_P256` |
| gateway_key_unwrap_status | GATEWAY_KEY_UNWRAP_COMPLETED / FAILED |
| key_decryption_status | Gateway latest install 真实字段 |
| package_decryption_status | Gateway latest install 真实字段 |
| aes_gcm_auth_tag_status | AES_GCM_AUTH_TAG_VERIFIED / FAILED |
| chunk_total / chunk_downloaded | manifest/chunk 真实数量 |
| chunk_hash_status | chunk hash verify 状态 |
| reassembled_hash_status | REASSEMBLED_HASH_VERIFIED / MISMATCH |
| manifest_verify_status | manifest match 结果 |
| simulator_install_status | simulator install result |
| install_status | Gateway/Simulator 返回，不得前端推断 |
| canonical_evidence_id | latest install 默认 evidence_id |
| canonical_evidence_status | Evidence Service 返回 |
| anchor_status | Evidence/Besu 状态 |
| anchor_tx_hash / anchor_block_number | 只有真实值才展示 ANCHORED |
| wrapper_audit_status | wrapper audit 仅详情展示 |
| reject_reason | 统一错误码和可读原因 |
| flow_id | TARGET，全链路追踪 |
| last_update_time | 最近状态更新时间 |

UI 禁止事项：

| 禁止项 | 说明 |
| --- | --- |
| 自己推断 INSTALL_SUCCESS | 必须来自 Gateway/Simulator/Evidence。 |
| 显示假 ANCHORED | tx_hash 和 block_number 缺一不可。 |
| wrapper audit failed 覆盖主状态 | canonical evidence success 时主状态仍可 INSTALL_SUCCESS。 |
| canonical evidence failed 被 wrapper success 掩盖 | canonical evidence 是主证据。 |
| 隐藏 key delivery 模式 | 必须展示 gateway_public_key_wrapped。 |
| 隐藏 Gateway key algorithm | 必须展示 ECDH_P256。 |

CURRENT：Qt OTA 面板已展示 key/package decrypt、Evidence、latest install。Console Evidence API 和 status mapper 已有“ANCHORED 缺 block_number 降级为 PENDING_RECEIPT”的保护。TARGET：两端 UI 统一增加 key_delivery_mode、gateway_key_algorithm、gateway_key_unwrap_status、wrapper_audit_status。

## 13. 安全约束

| 约束 | 状态 |
| --- | --- |
| 不返回裸 CEK | CURRENT |
| 不返回 key_material_b64 | CURRENT key-grant 已满足；旧文档和旧测试仍需迁移 |
| Gateway private key 不离开本地 | CURRENT |
| Cloud 使用 Gateway public key wrap CEK | CURRENT |
| AES-GCM tag 必须验证 | CURRENT |
| legacy decrypt 不得被误触发 | CURRENT 保留 canonicalize，TARGET 增加契约测试 |
| aes-256-gcm 必须 canonicalize | CURRENT |
| publisher 必须是 `OTA_PUBLISHER_` | CURRENT |
| 旧 publisher 必须拒绝 | CURRENT |
| Cloud 不接受客户端伪造 anchor_tx_hash / anchor_block_number | CURRENT |
| 普通遥测不直接上链 | TARGET/RESERVED，按 Evidence 分类治理 |
| 关键 evidence 才锚定摘要 | CURRENT/TARGET |

## 14. 高并发与 Vehicle Ingress 边界

CURRENT：当前已跑通 OTA 主链路仍保留 Gateway 调 Cloud API、Vehicle Simulator、Evidence API 的兼容路径。

CURRENT/PARTIAL：`apps/vehicle-ingress-go` 已新增第一版 Vehicle Ingress，支持 `aegisdrive.vehicle.v1` envelope、Gateway/Vehicle 绑定校验、HMAC、nonce、seq、payload_hash、幂等、限流和 Redis Streams MessageBus 适配。

TARGET：正式车辆侧高并发接入路径继续演进为：

```text
Gateway
-> Vehicle Ingress
-> MessageBus
-> Workers
-> MySQL / MinIO / Besu
```

PARTIAL：Gateway C++ 已把 `OTA_INSTALL_RESULT` 发布到 Vehicle Ingress signed envelope，`ota-worker` 已独立消费 `vehicle.ota.result` 并持久化 Gateway 上报事实，`evidence-worker` 已把 canonical evidence 分批落入 `evidence_batches`，`anchor-worker` 已独立负责 Besu 提交与回执对账；但 Gateway 尚未把所有域完全切流到 signed envelope，telemetry/command/digital-key/v2x workers 也尚未全部独立服务化，因此整体高并发链路不能标记 PASS。

## 15. 契约测试与验收标准

后续契约测试必须覆盖：

| 测试 | PASS 条件 |
| --- | --- |
| key-grant no raw key test | 响应无 key_material_b64、release_data_key、cek、raw_key、plaintext_key。 |
| gateway unwrap success test | Gateway 日志出现 GATEWAY_KEY_UNWRAP_COMPLETED。 |
| gateway public key missing test | Cloud 返回 GATEWAY_PUBLIC_KEY_MISSING / equivalent，不发 key。 |
| key unwrap failure test | unwrap 失败不能进入 AES-GCM decrypt，不能 INSTALL_SUCCESS。 |
| publisher rejection test | 旧 publisher 被拒绝，`OTA_PUBLISHER_` 合法。 |
| authorization scope test | campaign/model/vehicle scoped authorization 通过，未授权 vehicle 拒绝。 |
| chunk/hash test | 缺 chunk、chunk hash mismatch、reassembled mismatch 均拒绝。 |
| simulator install contract test | 绝对路径安装成功；无效路径返回 SIMULATOR_PATH_INVALID。 |
| canonical evidence test | runtime install success 后 canonical evidence_id 存在。 |
| wrapper audit semantics test | wrapper audit failed 不污染 canonical install success。 |
| anchor status test | ANCHORED 必须有 tx_hash + block_number；tx only 为 pending。 |
| UI contract test | Qt/Console 展示真实 key delivery、decrypt、evidence、anchor、flow 字段。 |
| end-to-end real install regression | Cloud upload 到 INSTALL_SUCCESS / evidence anchor 真实跑通。 |

总体验收 PASS 条件：

1. OTA install 仍真实成功。
2. key-grant 不返回 key_material_b64。
3. key_delivery_mode=gateway_public_key_wrapped。
4. gateway_key_algorithm=ECDH_P256。
5. Gateway unwrap 成功。
6. AES_GCM_AUTH_TAG_VERIFIED。
7. REASSEMBLED_HASH_VERIFIED。
8. simulator install success。
9. canonical evidence id 存在。
10. ANCHORED 必须有真实 tx_hash + block_number。
11. wrapper audit failed 不污染主状态。
12. UI 展示真实字段。
13. 构建测试通过。

## 16. 当前不一致与后续修复项

| 项目 | 当前事实 | 后续修复 |
| --- | --- | --- |
| 统一 envelope | Cloud 使用 `success`，目标契约使用 `ok` | 增加兼容 adapter 或 v1 envelope mapper。 |
| flow_id/correlation_id | 当前仅部分请求有 request_id/trace_id | 全链路补 flow_id/correlation_id。 |
| key grant 字段命名 | 当前有 `gateway_wrap_algorithm`、nonce/tag 为 hex | TARGET 增加 `wrap_algorithm`、`wrap_nonce_b64`、`wrap_tag_b64`。 |
| wrapper audit | 外层 `/gateway/ota/install` 可能 evidence_upload_status failed | 统一为 wrapper_audit_status，并限制在详情区展示。 |
| canonical evidence 命名 | 当前 latest install 使用 `evidence_id` | TARGET 增加 `canonical_evidence_id` 显式语义。 |
| 旧 API 文档 | `docs/API_REFERENCE.md` 仍有 key_material_b64 示例 | 更新旧 API 文档或标记 deprecated。 |
| 旧测试 | 部分 testbench 仍查 key_material_b64 | 更新为 wrapped_for_gateway_key_b64。 |
| UI 字段 | Qt/Console 尚未完整展示 key_delivery_mode 和 gateway_key_algorithm | 下一轮 UI contract 改造。 |
| Vehicle Ingress | 已有第一版独立服务和 Redis Streams adapter | Gateway signed envelope 全域切流仍为 PARTIAL。 |
| Cloud ota-worker | 已有第一版独立服务，消费 `vehicle.ota.result` 并落 `ota_worker_results` | 仅覆盖 OTA 结果事实记录。 |
| Cloud evidence-worker | 已有第一版独立服务，批处理 `evidence_events` -> `evidence_batches` | 当前仍依赖 canonical evidence rows，尚未覆盖全域 ingress raw evidence 消费。 |
| Cloud anchor-worker | 已有第一版独立服务，负责 evidence batch Besu 提交与 receipt 对账 | telemetry/command/digital-key/v2x 仍未全部独立 worker 化。 |

## 17. 交付基线

CURRENT 交付基线：

| 项 | 事实 |
| --- | --- |
| release | FW-OTA-001 |
| vehicle | VH-FLEET-001 |
| gateway | GW-FLEET-001 |
| install result | INSTALL_SUCCESS |
| key delivery | gateway_public_key_wrapped |
| gateway key algorithm | ECDH_P256 |
| unwrap | GATEWAY_KEY_UNWRAP_COMPLETED |
| decrypt | AES_GCM_AUTH_TAG_VERIFIED |
| hash | REASSEMBLED_HASH_VERIFIED |
| latest canonical evidence | latest_install.json 中的 evidence_id |
| anchor 规则 | ANCHORED 必须同时具备 tx_hash 与 block_number |

本文后续版本应由契约测试结果驱动更新，不得用 UI 展示或 mock 数据替代真实运行证据。
