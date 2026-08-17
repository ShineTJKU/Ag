# CANONICAL-IDENTITY CONFLICT SURVEY — 03_ERROR_CODE_IDENTITY_MATRIX (AREA C)

**Survey:** CANONICAL-IDENTITY-CONFLICT-SURVEY / B-C-PROTOCOL-ERROR-HASH
**Timestamp:** 2026-08-15T12:25:52
**Mode:** STRICT READ-ONLY — 只调查，不修复，不自动合并
**Reference commits:** main HEAD = 67e8ef23eaaf677e0de11481db22a884f4d8d135；kb10 = df85ffe3；rm2-gc01 = c5e34c4b；bugfix = 7cba8c91
**Scope scanned:** 全仓 .go / .cpp / .hpp / .md 中 DENY_*、*_INVALID、*_FAILED、*_REVOKED、*_EXPIRED、*_REPLAY* 等 error/reason code
**Special question Q4:** 有。同一 error code 在不同模块语义不同（典型：AUTH_REVOKED / AUTH_EXPIRED 同时用于 Digital Key grant 与 Gateway binding，见 C-04）；同一 canonical reason 存在 4-7 种拼写（见 C-05/C-06/C-07）。

---

## 0. 已识别的错误码"三套 + N"体系

| 体系 | 位置 | 码数 | 状态 |
|---|---|---|---|
| ① Protocol v1（§12） | apps/cloud-api-go/internal/protocol/errors.go | 17 基码 + 10 P2-1 = 27 | 自述 canonical，但仅 cloud-api 持有全集 |
| ② Protocol v1（workers 副本） | apps/cloud-workers-go/internal/protocol/errors.go | 17 | 缺 10 个 P2-1 码 |
| ③ packages/canonical | packages/canonical/errorcodes.go | 12 | 自称镜像 registry/error-codes.csv（文件不存在，见 B-06） |
| ④ Gateway Signed Request | apps/cloud-api-go/internal/http/middleware/gateway_signature.go + docs/protocols/gateway_signed_request_contract.md | GATEWAY_SIGNATURE_INVALID / GATEWAY_SIGNATURE_NONCE_REPLAY / GATEWAY_NOT_REGISTERED / AUTH_* | 生产中间件实际发出；不在 ① 注册表 |
| ⑤ vehicle-ingress | apps/vehicle-ingress-go/internal/protocol/protocol.go:22-28 | UNAUTHORIZED / FORBIDDEN / REVOKED / REPLAY_DETECTED / INVALID_PAYLOAD_HASH / INVALID_SIGNATURE | 独立最小集 |
| ⑥ C++ 网关 | apps/gateway-cpp/src/**（字符串字面量） | REPLAY_DETECTED / BINDING_REVOKED / WRAPPER_AUDIT_UPLOAD_FAILED / internal_error / AUTH_EXPIRED / AUTH_REVOKED 等 | 无注册表归属 |
| ⑦ 文档注册表 | docs/architecture/aegisdrive_protocol_contract_v1.md:339-344；docs/protocols/gateway_profile_identity_contract.md:369-374；docs/protocols/gateway_signed_request_contract.md:314-322 | 与代码部分不一致 | 多份文档各写各的 |

---

## 1. 冲突明细

### C-01 ① vs ②：同一 errors.go 双副本，码集分叉

| 字段 | 值 |
|---|---|
| CODE 集合 | cloud-api errors.go 27 码（含 IDENTITY_MISMATCH / VEHICLE_ID_MISMATCH / GATEWAY_ID_MISMATCH / CLIENT_SELF_REPORTED_AUTHORIZATION / OTA_GRANT_NOT_FOUND / OTA_GRANT_EXPIRED / OTA_GRANT_REVOKED / BINDING_REVOKED / RATE_LIMITED / COMMAND_PLANNED）；cloud-workers errors.go 17 码（无 P2-1 组） |
| SOURCE | apps/cloud-api-go/internal/protocol/errors.go:10-40 (396C0210...) vs apps/cloud-workers-go/internal/protocol/errors.go:10-26 (8B4F4769...) |
| DOMAIN | 通用协议错误 / 两服务共用 |
| CONFLICT | SAME_ID_DIFFERENT_CONTENT（同一"canonical error codes"文件身份，码集不同）；BINDING_REVOKED 在 workers 不存在但 gateway-cpp gateway_identity_manager.cpp:571 实际发出（见 C-09） |
| SEVERITY | HIGH（跨服务错误分支不一致） |
| OWNER | 平台协议 owner |

### C-02 ③ packages/canonical errorcodes.go：独立 12 码 + 孤儿注册表引用

| 字段 | 值 |
|---|---|
| CODE | LEGITIMACY_REVOKED(403) / TRUST_DECISION_INCOMPLETE(409) / TRUST_SNAPSHOT_MISMATCH(409) / NONCE_REPLAY_DETECTED(409) / SEQUENCE_ROLLBACK(409) / DIGITAL_KEY_SLOT_REUSED(409) / KEY_UNWRAP_AUTH_FAILED(422) / PACKAGE_AUTH_TAG_FAILED(422) / V2X_MESSAGE_REPLAY(409) / V2X_EVENT_INSUFFICIENT_SUPPORT(422) / CHAIN_QUORUM_LOST(503) / EVIDENCE_INCOMPLETE(409) |
| SOURCE | packages/canonical/errorcodes.go:22-44 (319CA8AF...) |
| DOMAIN | GOVERNANCE / COMMON / OTA / V2X / DIGITAL_KEY / PLATFORM / EVIDENCE |
| 与 ① 的重叠语义 | NONCE_REPLAY_DETECTED vs NONCE_REPLAY vs GATEWAY_NONCE_REPLAY vs GATEWAY_SIGNATURE_NONCE_REPLAY（同因多码）；LEGITIMACY_REVOKED vs VEHICLE_REVOKED vs AUTH_REVOKED（撤销语义族） |
| 引用问题 | 注释称镜像 "registry/error-codes.csv (frozen)"，文件不存在（B-06）→ UNKNOWN_PROVENANCE |
| SEVERITY | MAJOR |
| OWNER | governance/registry owner |

### C-03 ④ Gateway Signed Request：文档码 vs 生产码 vs 注册表码

| 字段 | 值 |
|---|---|
| 同一逻辑 | "签名无效"：注册表 ①=SIGNATURE_INVALID；signed_request_contract.md:302,314=GATEWAY_SIGNATURE_INVALID；middleware gateway_signature.go:225=GATEWAY_SIGNATURE_INVALID（生产实际）→ 生产与注册表不一致（REGISTRY_DRIFT） |
| 同一逻辑 | "nonce 重放"：注册表 ①=NONCE_REPLAY；signed_request_contract.md:155=GATEWAY_NONCE_REPLAY；middleware gateway_signature.go:108=GATEWAY_SIGNATURE_NONCE_REPLAY（生产实际）；project-history 2026-08-08_auth-protocol-contract.md=GATEWAY_SIGNATURE_NONCE_REPLAY → **同一文档体系内 GATEWAY_NONCE_REPLAY 与 GATEWAY_SIGNATURE_NONCE_REPLAY 并存，生产用后者** |
| SOURCE | middleware gateway_signature.go:108,225 (81BE5734...)；docs/protocols/gateway_signed_request_contract.md:155,302,314-322 (3D6D5F1F...)；docs/project-history/2026-08-08_auth-protocol-contract.md:160,185,226 |
| HTTP STATUS | 401（middleware 测试 auth_protocol_integration_test.go:248,305 断言 401） |
| SECURITY CLASS | 认证失败 / 重放防护 |
| CONFLICT | SAME_ID_DIFFERENT_CONTENT（同因三拼写）+ REGISTRY_DRIFT（注册表不含生产码） |
| SEVERITY | HIGH |
| OWNER | cloud-api owner + 协议文档 owner |

### C-04 AUTH_REVOKED / AUTH_EXPIRED：同码双域语义（Q4 直接证据）

| 字段 | 值 |
|---|---|
| 域 1 Digital Key | protocol/states.go:70-71 DigitalKeyEventExpired="AUTH_EXPIRED" / DigitalKeyEventRevoked="AUTH_REVOKED"；gateway-cpp protocol_contract.hpp:142-143 kDigitalKeyEventExpired/Revoked 同值 |
| 域 2 Gateway binding | docs/protocols/gateway_profile_identity_contract.md:369-374：binding_status==EXPIRED→AUTH_EXPIRED，==REVOKED→AUTH_REVOKED；docs/reports/business_state_machine_completion_report.md:81 access_result ∈ {AUTH_REVOKED, AUTH_EXPIRED, AUTH_VEHICLE_MISMATCH, AUTH_GATEWAY_MISMATCH} |
| 后果 | 前端/审计无法仅凭 code 区分"数字钥匙被吊销"与"网关绑定被吊销"——同码不同业务结果与补救路径 |
| CLASSIFICATION | SAME_ID_DIFFERENT_CONTENT（同码不同语义） |
| SEVERITY | HIGH |
| OWNER | digital-key owner + gateway identity owner（governance 决定是否拆分码） |

### C-05 replay 语义族（7 种拼写）

| CODE | SOURCE |
|---|---|
| NONCE_REPLAY | protocol/errors.go:16（①注册表） |
| GATEWAY_NONCE_REPLAY | gateway_signed_request_contract.md:155（文档） |
| GATEWAY_SIGNATURE_NONCE_REPLAY | middleware gateway_signature.go:108（生产）；project-history |
| NONCE_REPLAY_DETECTED | packages/canonical/errorcodes.go:26 |
| REPLAY_DETECTED | V2X reason_code（protocol/states.go:59,82；gateway-cpp v2x_policy.cpp:164；ingress protocol.go:25） |
| DIGITAL_KEY_REPLAY_DETECTED | protocol/states.go:72（DK event） |
| V2X_MESSAGE_REPLAY | packages/canonical/errorcodes.go:29 |
| CLASSIFICATION | SAME_ID_DIFFERENT_CONTENT（同一 canonical reason 多码并存，各自有注册位置） |
| SEVERITY | MAJOR（无统一 registry，无法做跨层映射） |
| OWNER | 协议 owner + governance（统一 replay 码与映射表） |

### C-06 签名无效语义族（4 种拼写）

| CODE | SOURCE |
|---|---|
| SIGNATURE_INVALID | protocol/errors.go:15 |
| GATEWAY_SIGNATURE_INVALID | middleware gateway_signature.go:225（生产）；signed_request_contract.md:302 |
| INVALID_SIGNATURE | ingress protocol.go:28 |
| AUTH_SIGNATURE_INVALID | RM2 authority（docs/project-history/2026-08-09_RM2_D2...:283；pre_cpdl_keri02_integration_test.go:231） |
| CLASSIFICATION | SAME_ID_DIFFERENT_CONTENT（同因多码） | 
| SEVERITY | MAJOR |

### C-07 mismatch / 撤销语义族（重叠）

| CODE | SOURCE | 语义 |
|---|---|---|
| GATEWAY_PUBLIC_KEY_MISMATCH | protocol/errors.go:13 | enrollment 公钥不符 |
| GATEWAY_ID_MISMATCH / VEHICLE_ID_MISMATCH / IDENTITY_MISMATCH | protocol/errors.go:31-33 (P2-1) | 请求身份不符 |
| AUTH_VEHICLE_MISMATCH / AUTH_GATEWAY_MISMATCH | gateway_profile_identity_contract.md:322,374 | DK/gateway 授权不符 |
| VEHICLE_REVOKED | protocol/errors.go:17 | 车辆被吊销 |
| BINDING_REVOKED | protocol/errors.go:37；gateway-cpp gateway_identity_manager.cpp:571 | 绑定被吊销 |
| LEGITIMACY_REVOKED | canonical errorcodes.go:22 | 主体不合资格 |
| CLASSIFICATION | SAME_ID_DIFFERENT_CONTENT（语义重叠、拼写分裂、无映射表） |
| SEVERITY | MAJOR |

### C-08 ⑤ vehicle-ingress 独立错误码集

| 字段 | 值 |
|---|---|
| CODE | UNAUTHORIZED / FORBIDDEN / REVOKED / REPLAY_DETECTED / INVALID_PAYLOAD_HASH / INVALID_SIGNATURE（apps/vehicle-ingress-go/internal/protocol/protocol.go:22-28, 0AA57DEF...） |
| 与 ①/③ 的关系 | REPLAY_DETECTED 与 V2X reason 同值同义但域不同（ingress 协议层 vs V2X 声誉层）；INVALID_SIGNATURE/INVALID_PAYLOAD_HASH 在 ① 中无对应（① 用 SIGNATURE_INVALID）；REVOKED 裸码无域前缀 |
| CLASSIFICATION | NAMESPACE_SAFE_REUSE（域独立）但语义重叠未登记 → 建议登记映射 |
| SEVERITY | MAJOR |

### C-09 ⑥ C++ 网关字符串字面量码（无注册表归属）

| CODE | SOURCE（apps/gateway-cpp/src/） | 冲突 |
|---|---|---|
| REPLAY_DETECTED | v2x_policy.cpp:164；gateway_api_routes.cpp:842 | 与 V2X reason 同值（域不同）；未在 ① 注册 |
| BINDING_REVOKED | gateway_identity_manager.cpp:571 | 在 ① cloud-api 有，workers 副本无（C-01） |
| WRAPPER_AUDIT_UPLOAD_FAILED | gateway_api_routes.cpp:811 | 仅 C++，未注册 |
| internal_error | gateway_api_routes.cpp:135,138 | 非协议码，无注册表 |
| AUTH_EXPIRED / AUTH_REVOKED | digital_key_policy.cpp:16（decision DENY）等 | 同 C-04 双域 |
| CLASSIFICATION | REGISTRY_DRIFT（生产发出未注册码） |
| SEVERITY | MAJOR |

### C-10 状态/错误码命名空间混用

| 现象 | SOURCE |
|---|---|
| EvidenceBatchStatus 类型含 CHAIN_UNAVAILABLE（错误码当状态用） | console-web/src/types/api/evidence.ts:12；docs/API_REFERENCE.md:373,1777 将 CHAIN_UNAVAILABLE 列为 503 错误码 |
| access_result 存 AUTH_* 码 | docs/reports/business_state_machine_completion_report.md:81 |
| CLASSIFICATION | NAMESPACE_SAFE_REUSE 争议（状态列 vs 错误码列共用字符串集合） |
| SEVERITY | MINOR |

---

## 2. 汇总

| ID | identity_type | logical_id | classification | severity | 需要治理决策 |
|---|---|---|---|---|---|
| C-01 | error_code_set | protocol errors.go (api vs workers) | SAME_ID_DIFFERENT_CONTENT | HIGH | 合并码集/抽公共包 |
| C-02 | error_code_registry | canonical errorcodes.go 12 码 | ORPHAN_CANONICAL_REFERENCE / UNKNOWN_PROVENANCE | MAJOR | registry 文件补建或引用删除 |
| C-03 | error_code | GATEWAY_* vs SIGNATURE_INVALID/NONCE_REPLAY | SAME_ID_DIFFERENT_CONTENT + REGISTRY_DRIFT | HIGH | 统一注册表并回填生产码 |
| C-04 | error_code | AUTH_REVOKED/AUTH_EXPIRED 双域 | SAME_ID_DIFFERENT_CONTENT | HIGH | 拆分或显式域前缀 |
| C-05 | error_code_family | replay 7 拼写 | SAME_ID_DIFFERENT_CONTENT | MAJOR | 统一 replay 码+映射表 |
| C-06 | error_code_family | signature invalid 4 拼写 | SAME_ID_DIFFERENT_CONTENT | MAJOR | 统一签名码 |
| C-07 | error_code_family | mismatch/revoked 重叠族 | SAME_ID_DIFFERENT_CONTENT | MAJOR | 语义去重+映射表 |
| C-08 | error_code_set | ingress 6 码 | NAMESPACE_SAFE_REUSE（未登记） | MAJOR | 登记映射 |
| C-09 | error_code | C++ 字面量码 | REGISTRY_DRIFT | MAJOR | C++ 码入注册表 |
| C-10 | status_vs_code | CHAIN_UNAVAILABLE 状态/错误码混用 | NAMESPACE_SAFE_REUSE（争议） | MINOR | 命名空间裁定 |

**计数（Area C）：10 条；CRITICAL=0, HIGH=3, MAJOR=6, MINOR=1**
