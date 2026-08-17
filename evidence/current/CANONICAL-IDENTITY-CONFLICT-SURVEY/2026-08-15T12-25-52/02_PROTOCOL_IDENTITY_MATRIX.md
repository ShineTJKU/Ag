# CANONICAL-IDENTITY CONFLICT SURVEY — 02_PROTOCOL_IDENTITY_MATRIX (AREA B)

**Survey:** CANONICAL-IDENTITY-CONFLICT-SURVEY / B-C-PROTOCOL-ERROR-HASH
**Timestamp:** 2026-08-15T12:25:52
**Mode:** STRICT READ-ONLY — 只调查，不修复，不选 canonical
**Scope scanned:** docs/protocols/**、docs/architecture/**、docs/security/**、packages/canonical/**、packages/protocol/**（实际为 packages/authorityprotocol、packages/v2xlight 等）、apps/*/internal/protocol/**（cloud-api-go、cloud-workers-go、vehicle-ingress-go、gateway-cpp）
**Reference commits:** main HEAD = 67e8ef23eaaf677e0de11481db22a884f4d8d135 (feature/rm2-01b-keri-go)；kb10 = df85ffe3；rm2-gc01 = c5e34c4b；bugfix = 7cba8c91
**Method:** 全量 grep 协议名/版本/Profile ID/magic string + 跨实现逐文件 SHA256 比对 + 跨分支 git ls-tree/rev-parse blob 比对 + live DB 只读核对
**Special question Q3:** 有。同一协议版本号/身份在不同位置内容不同（详见 B-01/B-02/B-05/B-08）。

---

## 1. 协议版本身份清单（Protocol Version Identities）

### B-01 AEGIS-PROTOCOL-V1 六常量族（umbrella / SIGN / EVIDENCE / OTA / V2X-TRUST / DIGITAL-KEY）

| 字段 | 值 |
|---|---|
| LOGICAL_NAME | AEGIS-PROTOCOL-V1, AEGIS-SIGN-V1, AEGIS-EVIDENCE-V1, AEGIS-OTA-V1, AEGIS-V2X-TRUST-V1, AEGIS-DIGITAL-KEY-V1, ECDSA-P256-SHA256 |
| 定义点 1 | apps/cloud-api-go/internal/protocol/canonical_json.go:28-34 |
| 定义点 2 | apps/cloud-workers-go/internal/protocol/canonical_json.go（SHA256 与定义点 1 完全一致，见下） |
| 定义点 3 | apps/gateway-cpp/include/aegisdrive_gateway/protocol/protocol_contract.hpp:31-37（kProtocolVersion 等） |
| 定义点 4 | docs/architecture/aegisdrive_protocol_contract_v1.md:33-38（注册表） |
| 比对结果 | 三处 Go/C++ 常量值逐一相同（AEGIS-PROTOCOL-V1 / AEGIS-SIGN-V1 / AEGIS-EVIDENCE-V1 / AEGIS-OTA-V1 / AEGIS-V2X-TRUST-V1 / AEGIS-DIGITAL-KEY-V1 / ECDSA-P256-SHA256）；文档注册表一致 |
| CLASSIFICATION | IDENTICAL_COPY（跨语言镜像，有 parity 测试：apps/cloud-api-go/internal/protocol/protocol_test.go:56-153） |
| SEVERITY | MINOR（当前一致，但以"复制粘贴 + 注释互指"方式维护，见 B-02 的漂移证据） |
| EVIDENCE | 见下表 SHA256：canonical_json.go 6A3AB0DE...；protocol_contract.hpp C0091A44...；aegisdrive_protocol_contract_v1.md A5FF9502... |

### B-02 "两份 internal/protocol"：cloud-api vs cloud-workers 协议库分叉（核心发现）

| 字段 | 值 |
|---|---|
| LOGICAL_NAME | AEGIS-PROTOCOL-V1 共享原语库（CanonicalJSON / Fingerprint / Signature / EvidenceHash / Errors / States） |
| 位置 A | apps/cloud-api-go/internal/protocol/（10 个 .go 文件） |
| 位置 B | apps/cloud-workers-go/internal/protocol/（11 个 .go 文件） |
| 字节级比对 | 相同 SHA256：canonical_json.go(6A3AB0DE)、evidence_hash.go(D8A6FAE2)、fingerprint.go(A2353337)、signature.go(9971F425)、merkle_test.go(03131863) —— 5 文件 IDENTICAL_COPY |
| 内容不同 | errors.go（A=396C0210 27 个码 / B=8B4F4769 17 个码，B 缺 10 个 P2-1 码）；states.go（A=52F48755 / B=BBE9F195，B 独有 MapOTAPhaseLegacyAlias + 5 个 legacy OTA 别名）；merkle.go（A=4A71993D / B=779C7C85，仅注释互指文字不同，逻辑同）；protocol_test.go（A=E3B8456B / B=7AFD8A4E，68 行差异）；B 独有 verify.go(CF1B8EA9)+verify_lows_test.go；A 独有 merkle_golden_test.go |
| 语义后果 | 同一 AEGIS-PROTOCOL-V1 身份下：cloud-api 与 cloud-workers 的错误码集合不同（B 无法识别 IDENTITY_MISMATCH / OTA_GRANT_EXPIRED / BINDING_REVOKED 等 10 码）；OTA 阶段归一化只在 workers 存在；workers 独有签名/公钥校验实现（verify.go 注释自述"mirrors cloud-api-go/internal/infrastructure/crypto...以免 import cycle"） |
| CLASSIFICATION | RUNTIME_SOURCE_DRIFT（同名同版本协议库双副本，语义分叉）+ SHADOW_AUTHORITY（workers 以自建副本为运行时真值） |
| SEVERITY | HIGH（跨服务行为不一致：错误码分支、OTA 阶段归一化、签名校验路径在不同服务不同） |
| EVIDENCE | SHA256 见上；FILE:LINE 见 apps/cloud-api-go/internal/protocol/errors.go:10-40 vs apps/cloud-workers-go/internal/protocol/errors.go:10-26；workers verify.go:14-20 |
| OWNER | 平台协议 owner + cloud-workers owner（governance 决定：是否抽公共包消除副本） |

### B-03 AEGIS-SIGN-V1 签名基 / 请求头身份

| 字段 | 值 |
|---|---|
| LOGICAL_NAME | AEGIS-SIGN-V1 signing base = method|path|body_hash|vehicle_id|gateway_id|identity_id|timestamp|nonce |
| 实现 | apps/cloud-api-go/internal/protocol/signature.go:48-63（Go 权威）；C++ gateway_identity_manager.cpp:550-560（注释声明的 parity）；gateway-cpp include/protocol_contract.hpp:217；middleware gateway_signature.go:214 委托 crypto.RequestSigningBase |
| 请求头 | X-Aegis-Protocol-Version / X-Aegis-Vehicle-Id / X-Aegis-Gateway-Id / X-Aegis-Identity-Id / X-Aegis-Key-Id / X-Aegis-Timestamp / X-Aegis-Nonce / X-Aegis-Body-Hash / X-Aegis-Signature / X-Aegis-Signature-Algorithm —— Go protocol/signature.go:26-35 与 C++ protocol_contract.hpp:54-63 完全一致；middleware gateway_signature.go:25-31 覆盖 8 个（无 Protocol-Version/Key-Id 读取） |
| 比对结果 | 签名基格式、header 名一致（IDENTICAL_COPY）；**异常**：错误码身份不一致——doc gateway_signed_request_contract.md:155 规定 replay 拒绝用 `GATEWAY_NONCE_REPLAY`，而 middleware gateway_signature.go:108 实际发出 `GATEWAY_SIGNATURE_NONCE_REPLAY`（见 C-03）；签名基本身无版本字段，AEGIS-SIGN-V1 只在注释/常量中 |
| CLASSIFICATION | IDENTICAL_COPY（主体）/ REGISTRY_DRIFT（错误码，见 Area C） |
| SEVERITY | HIGH（错误码漂移影响客户端分支） |
| EVIDENCE | signature.go 9971F425...；gateway_signature.go 81BE5734...；gateway_signed_request_contract.md 3D6D5F1F...:155 |

### B-04 Runtime status contract（7 状态枚举）身份

| 字段 | 值 |
|---|---|
| LOGICAL_NAME | runtime status：PENDING_CHAIN / PENDING_RECEIPT / ANCHORING / ANCHORED / ACTIVE / FAILED / RETRYABLE_FAILED（禁止 SUCCESS/DONE/OK/COMPLETED/CONFIRMED/PROCESSING/WAITING） |
| 权威文档 | docs/protocols/runtime_status_contract.md:26-60（3A4D67C2...） |
| Go 实现 | 分散：cloud-api domain/evidence/status.go:49 (BindingStatusPendingChain="PENDING_CHAIN", 0A5AA604...)；protocol/states.go BatchState 无 PENDING_CHAIN/ACTIVE；outbox.go:651 grantState:="PENDING_CHAIN"（字符串字面量） |
| 前端 | console-web/src/types/api/evidence.ts:12 EvidenceBatchStatus 含 `TX_SUBMITTED` 与 `CHAIN_UNAVAILABLE` —— **不在** Go BatchState 集合（BATCHED/ANCHORING/PENDING_RECEIPT/ANCHORED/RETRYABLE_FAILED/FAILED）也不在 contract 7 状态 |
| C++ | gateway-ota-runtime.cpp:699,1372 写 ota_progress 用 "DONE"；741,951,1370 等 audit 用 "SUCCESS"；974,1022 用 "COMPLETED"（decrypt/status 字段）—— 均为 contract 明令禁止的字符串（虽然部分属 audit/进度字段非 lifecycle status，但 "DONE" 作为 phase 由 workers MapOTAPhaseLegacyAlias 无法归一，unknown 原样透传） |
| 额外 | migrations.go:2241 chain_registration_status 默认 'PENDING_CHAIN_REGISTRATION' —— contract 7 状态之外的第 8 个变体字符串（不同列，语义不同） |
| CLASSIFICATION | REGISTRY_DRIFT（前端类型/DB 默认/C++ 进度与 contract 枚举不一致）+ INTENTIONAL_COMPAT_ALIAS（C++ legacy 阶段名，workers 做归一，但 "DONE" 不在别名表） |
| SEVERITY | MAJOR |
| OWNER | console-web owner + gateway-cpp owner（governance 决定：TX_SUBMITTED 是否合法状态；"DONE" 别名是否补录） |

### B-05 packages/canonical（RM2/KERI canonical 层）协议身份

| 字段 | 值 |
|---|---|
| LOGICAL_NAME | CanonicalEncodingProfile = "AEGIS-DETERMINISTIC-CBOR-V1"（packages/canonical/schema.go:10, 06517F76...）；envelope 域：AEGIS:TRUST:EVENT:v1（envelope.go:52）、AEGIS:OPERATION:v1 / AEGIS:SIGNED-OPERATION:v1（signed_operation.go:62-64, D992697F...）；OperationProtocolVersion = "v1"（signed_operation.go:28）；AlgoSHA256=1 |
| 冲突点 1 | packages/v2xlight/types.go:34 重复声明 SchemaProfile="AEGIS-DETERMINISTIC-CBOR-V1" 并重复实现 SchemaIDDerivation（9C9E05F9...:33-57）——与 canonical.SchemaIDDerivation 公式相同但为独立副本，无 import（注释"mirrors canonical"）→ RUNTIME_SOURCE_DRIFT 风险（当前字符串一致） |
| 冲突点 2 | packages/authorityprotocol/protocol.go:26 ProtocolVersion = "gateway-v2"（36E7FCF1...）—— 与 AEGIS-PROTOCOL-V1 / OperationProtocolVersion="v1" 完全不同的版本命名空间，属 RM2 authority 模型身份；三者并存且互不引用 |
| 冲突点 3 | keriwire.go 声明"Package keriwire is defined here (not duplicated) because both cloud-api-go and cloud-workers-go already depend on aegisdrive/canonical"（CE2E90E5...）—— 但见 B-06 的 vendor 快照缺失 keriwire.go |
| CLASSIFICATION | MULTI_CANONICAL（"gateway-v2" / "v1" / "AEGIS-PROTOCOL-V1" 三个版本命名空间）+ RUNTIME_SOURCE_DRIFT（v2xlight 副本） |
| SEVERITY | MAJOR |
| OWNER | governance/registry owner（决定协议版本命名空间统一策略） |

### B-06 registry 引用孤儿（ORPHAN_CANONICAL_REFERENCE）

| 字段 | 值 |
|---|---|
| 引用 | packages/canonical/errorcodes.go:5 "registry/error-codes.csv (frozen)"；schema.go:9 "registry/schema-registry.yaml"；schema.go:19 "registry/crypto-registry.yaml"；migrations.go:2275 记录 "frozen AEGIS-DETERMINISTIC-CBOR-V1" |
| 实况 | 仓库无 registry/ 目录（Test-Path False；git ls-files registry 为空；git log --all -- registry/error-codes.csv 无记录）—— 三个被引用的"frozen"注册表均不存在，canonical 的 ErrorCode/SchemaRegistry 以 Go 硬编码 map 为运行时真值 |
| CLASSIFICATION | ORPHAN_CANONICAL_REFERENCE + UNKNOWN_PROVENANCE（硬编码 catalog 无来源文档） |
| SEVERITY | MAJOR |
| OWNER | governance/registry owner（需补 registry 文件或删除引用，二者择一） |

### B-07 cloud-workers-go vendor 快照（STALE_COPY）

| 字段 | 值 |
|---|---|
| 位置 | apps/cloud-workers-go/vendor/aegisdrive/canonical/（cbor.go 4490B / envelope.go 2326B / errorcodes.go 3069B / schema.go 4923B / trustevent.go 4585B） |
| 比对 | 5 个文件与 packages/canonical 对应文件 SHA256 完全一致（0591EC95 / 49D90C1B / 319CA8AF / 06517F76 / 79F303EC） |
| 缺失 | 源包另有 keriwire.go(CE2E90E5)、signed_operation.go(D992697F)、cmd/、cpp/、operationstate/、testdata/ —— vendor 快照为**不完整子集**；若构建走 -mod=vendor，cloud-workers-go 将编译不到 keriwire/signed_operation（KERI 中继线缺件） |
| CLASSIFICATION | STALE_COPY（当前存在文件字节一致，集合不完整） |
| SEVERITY | MAJOR（构建模式相关；go.mod replace 指向 ../../packages/canonical，见 cloud-workers-go/go.mod:31-39，默认路径正确，但 vendor 目录残留误导） |
| OWNER | cloud-workers owner |

### B-08 迁移版本身份（跨分支 Version ID 冲突 — 已知案例独立复核）

| 字段 | 值 |
|---|---|
| 现象 | 同一 `Version: N` 在不同分支映射到**不同 Name + 不同迁移内容** |
| Version 103 | kb01..kb10 = Name "control_state_provenance"（KEL provenance 列，blob afb25cbbb2，全部 kb 分支一致）；rm2-gc-01-r0 = Name "gc04_reputation_events_classification"（reputation_events event_family/event_type/domain 列，blob 61f02d780f，内容完全不同，36+/23- 行差异）；main HEAD 无 103（止于 102） |
| Version 104 | kb 线 = "control_state_quarantine" (c5fa1f8372)；rm2-gc01 = "tgr_anchor_outbox" (09921a9723) |
| Version 105-108 | 仅 kb 线存在（kb05 起 105/106，kb06 起 107，kb08 起 108），kb01..kb10 内 blob 各自一致（7e762b7cf3 / c26279f886 / 52ff6a01cd / 415f71b129）；main 无 |
| Version 109 | 仅 feature/backend-bugfix-wave-a = "create_revoked_tokens_persistence" (54a1f95779)，main/kb 均无 |
| Version 100-102 | main HEAD 与 kb 线同名同序（add_operator_audit_actor_columns / thread_operation_id_dk_v2x / create_governance_authorization_grants）；rm2-gc01 完全不同（gc04_trust_epoch_foundation / gc04_policy_rules / gc04_reputation_policy_v01） |
| live DB | aegisdrive_rm2_test.schema_migrations（docker aegisdrive-rm2-mysql:33308，只读）实际记录：95-108 按 **kb 线名称**（...control_state_provenance, control_state_quarantine, keri_control_bridge, control_state_chain_binding, keri_governance_projection, control_remediation_requirements），applied_at 2026-08-15 10:17:22-26；109 create_revoked_tokens_persistence 10:20:35 —— 即"kb 变体 103-108 + 109"得到独立复核确认；rm2-gc01 的 103/104 变体未应用 |
| CLASSIFICATION | SAME_ID_DIFFERENT_CONTENT + SAME_VERSION_DIFFERENT_SEMANTICS + ORDERING_CONFLICT（100-102 在 rm2-gc01 被重新语义化）+ CHECKSUM_CONFLICT（blob 61f02d78 vs afb25cbb） |
| SEVERITY | CRITICAL（schema 分叉：同一版本号可指代两个互斥的 DDL；任何基于版本号的对账/回滚/镜像都会错位） |
| EVIDENCE | git ls-tree/rev-parse 各 ref:apps/cloud-api-go/internal/infrastructure/migrations/up10{3..9}.go（blob 见上）；注册表：feature/kb10-full-security-e2e:migrations.go Version:103-108；rm2-gc-01-r0:migrations.go Version:103-104；HEAD:migrations.go 止于 102；DB schema_migrations SELECT |
| OWNER | DB/platform owner + 各分支 owner（governance 决定：版本号唯一归属哪个语义；是否重编号 rm2-gc01 或 kb 线） |

### B-09 其他协议身份（无冲突或单点）

| LOGICAL_NAME | 位置 | 结论 |
|---|---|---|
| AEGIS-OFFLINE-DK-LEASE 绑定摘要 | apps/cloud-api-go/internal/application/digitalkeyoffline/receipt.go:116；apps/gateway-cpp/src/offline_dk_verifier.cpp:153 | IDENTICAL_COPY（跨语言 parity 测试存在：receipt_test.go:74-88, protocol_vector_test.go:95） |
| AEGIS-GATEWAY-RECEIPT 规范头 | receipt.go:116,271；offline_dk_receipt.cpp:21,51 | IDENTICAL_COPY（parity 测试存在） |
| AEGIS-OTA-PROPOSE supplier gate 规范串 | apps/cloud-api-go/internal/authorityruntime/supplier_gate.go:78 | 单点实现，无跨语言副本（NAMESPACE_SAFE_REUSE 未知） |
| AEGIS-ECDH-P256 公钥前缀 + SHA256_AEGIS_ECDH_P256_SEC1 指纹 | protocol/fingerprint.go:30-50 (A2353337)；gateway-cpp protocol_contract.hpp:46,192；gateway_identity_manager.cpp:334,395 | IDENTICAL_COPY（fingerprint 公式 Go/C++ 一致，parity 测试 protocol_test.go:94-153） |

---

## 2. 汇总

| ID | identity_type | logical_id | classification | severity | 需要治理决策 |
|---|---|---|---|---|---|
| B-01 | protocol_version | AEGIS-PROTOCOL-V1 族 | IDENTICAL_COPY | MINOR | 无（保持 parity 测试） |
| B-02 | protocol_version | AEGIS-PROTOCOL-V1 库（api vs workers） | RUNTIME_SOURCE_DRIFT / SHADOW_AUTHORITY | HIGH | 是否合并为单一公共包 |
| B-03 | protocol_version | AEGIS-SIGN-V1 签名基 | IDENTICAL_COPY + REGISTRY_DRIFT(错误码) | HIGH | 统一 replay 错误码（见 C-03） |
| B-04 | runtime_status | runtime status 7 状态 | REGISTRY_DRIFT / INTENTIONAL_COMPAT_ALIAS | MAJOR | TX_SUBMITTED 合法性；DONE 别名 |
| B-05 | profile_id | AEGIS-DETERMINISTIC-CBOR-V1 / gateway-v2 / v1 | MULTI_CANONICAL / RUNTIME_SOURCE_DRIFT | MAJOR | 版本命名空间统一策略 |
| B-06 | canonical_reference | registry/*.csv/yaml | ORPHAN_CANONICAL_REFERENCE | MAJOR | 补 registry 或删引用 |
| B-07 | canonical_copy | vendor/aegisdrive/canonical | STALE_COPY | MAJOR | vendor 策略 |
| B-08 | migration_version | Migration Version 100-109 | SAME_ID_DIFFERENT_CONTENT / SAME_VERSION_DIFFERENT_SEMANTICS / ORDERING_CONFLICT / CHECKSUM_CONFLICT | CRITICAL | 版本号重编号 / 唯一归属 |
| B-09 | magic_string | AEGIS-OFFLINE-DK-LEASE 等 | IDENTICAL_COPY | MINOR | 无 |

**计数（Area B）：9 条；CRITICAL=1, HIGH=2, MAJOR=4, MINOR=2**
