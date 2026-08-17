# 18 — CANONICAL IDENTITY CONFLICT REGISTER（合并注册表）

**Survey**: CANONICAL-IDENTITY-CONFLICT-SURVEY | **Mode**: STRICT READ-ONLY（只调查，不修复，不选 canonical）
**AUDIT_HEAD**: 67e8ef23eaaf677e0de11481db22a884f4d8d135（feature/rm2-01b-keri-go；会话期间被并发推进至 fdf9dc3a，均为 governance docs）
**Worktrees**: 27 | **Local branches**: 26 | **Remote refs**: 2 | **Evidence dir**: 2026-08-15T12-25-52
**来源矩阵**: 01..17（本目录）；本注册表为跨领域合并索引，逐项详细证据见对应矩阵。

> 说明：migration 冲突由 AREA A（01 矩阵，权威）以及 B-08 / g-1 / cc-13-01..09 等多领域重复观测；注册表保留各领域行，但最终计数以 AREA A 为准（ID_COLLISION=27 / CHECKSUM_CONFLICT=18 / ORPHAN=1 / UNKNOWN_OWNER=0）。owner 均为按现有事实的 best-effort 推断，正式归属需治理裁决。

## A. MIGRATIONS（AREA A，权威：01 矩阵；跨 27 refs 全量比对）

| 冲突版本 | 线间差异 | 分类 | 严重度 | BLOCKS_MERGE | 证据 |
|---|---|---|---|---|---|
| v28 | ORG 初版含 batch_root 列+唯一索引 vs 主线已移除（对齐 v45 drop） | SAME_ID_DIFFERENT_CONTENT | CRITICAL | YES（ORG 线） | 01:75-76 |
| v44 | 同上批语义分叉 | SAME_ID_DIFFERENT_CONTENT | CRITICAL | YES | 01 |
| v55–59 | ISE 线 vs 主线 DDL 不同（ISE 遗留语义） | SAME_VERSION_DIFFERENT_SEMANTICS | CRITICAL | YES（ISE 线） | 01:31 |
| v64–67 | ISE 线 vs 主线 DDL 不同 | SAME_VERSION_DIFFERENT_SEMANTICS | CRITICAL | YES（ISE 线） | 01 |
| v80 / v85 | wip 线仅 BOM/EOF 差异，DDL 一致 | SEMANTICALLY_EQUIVALENT | MINOR | 无 | 01:A-11 |
| v98–102 | **GC01 线（rm2-gc-01-r0）vs main/kb 线完全不同语义**（gc02_epoch_foundation/gc03/gc04_* vs seed_identity_control_permission/seed_pre_cpdl_rbac/add_operator_audit/thread_operation_id/create_gov_authz；v102 名称亦不同） | SAME_VERSION_DIFFERENT_SEMANTICS | CRITICAL | YES（GC 线） | 01:A-04; cc-13-01..05; g-1 |
| v103/v104 | **KB 线 9dfbb708 原位重写 vs GC 线原版**：KB=control_state_provenance/quarantine（18ed627a/8b201ff2）vs GC=gc04_reputation_events_classification/tgr_anchor_outbox（99ddd3ca/7d156e5e）——全历史各恰好 2 个 blob | SAME_ID_DIFFERENT_CONTENT | CRITICAL | YES | 01:A-05/06; cc-13-06/07; g-1 |
| v105–108 | **全历史单一 blob，无任何变体** | IDENTICAL_COPY（kb 线内） | MINOR | 无 | 01:A-05 复核 |
| v103–108 注册 | main 止于 102/97，live DB 已应用 kb 名 103-108 + bfx 109 → 单一分支无法复现 live schema | REGISTRY_DRIFT | HIGH | YES | cc-16-01; 01:A-13 |
| v109 | 仅 backend-bugfix-wave-a 注册（revoked_tokens）；**注册链断裂：registry 102→109，fresh DB 得 109 而无 103–108** | REGISTRY_DRIFT/ORDERING_CONFLICT | HIGH | YES（待治理裁定 109 合法前置链） | 01:A-07; cc-13-09 |
| v60–63 | 主线声明永久保留；v63 仅 ISE 注册（create_key_rotation_challenges，占用保留槽） | ORPHAN_MIGRATION | MAJOR | 待裁定 | 01:A-02 |
| v55–59 / v64–67 | **ISE 线同 ID 完全不同 DDL**（gateway_keys/identity_epochs/attestation/quarantine/fencing vs 主线 governance/identity/trust/ota 表） | SAME_VERSION_DIFFERENT_SEMANTICS | CRITICAL | YES（ISE 线） | 01:A-01/03 |
| v28 / v44 | ORG 初版与主线 SQL 语义差异（batch_root 保留 vs 移除；merkle 回填条件不同） | SAME_ID_DIFFERENT_CONTENT | HIGH | YES（ORG 线） | 01:A-08/09 |
| v23/24/26/37/38/43/44(ORG/ISE)/45(ISE)/59(GC) | 注释/乱码/空白级差异，DDL_SEMANTIC_DIGEST 相同 | SEMANTICALLY_EQUIVALENT | MINOR | 无 | 01:A-10 |
| schema_migrations 表结构 | **无 checksum 列** → 运行期无法检测同 Version 不同内容 | CHECKSUM_CONFLICT | MAJOR | — | 01:A-12 |

**AREA A 计数**: MIGRATION_ID_COLLISION_COUNT=27 ｜ CHECKSUM_CONFLICT_COUNT=18（真实 DDL 分叉）｜ ORPHAN_MIGRATION_COUNT=1 ｜ UNKNOWN_OWNER_COUNT=0（8 行 UNKNOWN_PROVENANCE 分类，owner 有血统归属）
**Q1 回答**: **NO** —— 103–108 不是仓库唯一 SAME_ID_DIFFERENT_CONTENT；冲突横跨 ORG/ISE 遗留线、GC 线、KB 线（v28/44/55-59/64-67/80/85/98-104 同样实锤）。

## B. PROTOCOL IDENTITIES（AREA B，02 矩阵；25 项中 9 项属 B）

| ID | LOGICAL_ID | CLASSIFICATION | SEVERITY | OWNER | BLOCKS_* | REQUIRED_DECISION |
|---|---|---|---|---|---|---|
| B-02 | AEGIS-PROTOCOL-V1 原语库（cloud-api vs cloud-workers internal/protocol） | RUNTIME_SOURCE_DRIFT / SHADOW_AUTHORITY | HIGH | platform-protocol+cloud-workers | MERGE | 合并单一公共协议包 |
| B-03 | AEGIS-SIGN-V1 签名基+header（实现 vs 文档 replay 码） | IDENTICAL_COPY(base)/REGISTRY_DRIFT | HIGH | cloud-api+doc | RELEASE | 统一 replay 码（C-03） |
| B-04 | runtime status 7 态枚举（前端/C++/DB 变体） | REGISTRY_DRIFT / INTENTIONAL_COMPAT_ALIAS | MAJOR | console-web+gateway-cpp | — | TX_SUBMITTED/DONE 合法性裁定 |
| B-05 | AEGIS-DETERMINISTIC-CBOR-V1 profile（canonical/v2xlight/authorityprotocol 三命名空间） | MULTI_CANONICAL | MAJOR | governance-registry | MERGE | 命名空间统一+副本消除 |
| B-06 | registry/error-codes.csv+schema-registry.yaml+crypto-registry.yaml 被引用但全仓不存在 | ORPHAN_CANONICAL_REFERENCE | MAJOR | governance-registry | — | 补建 registry 或删引用 |
| B-07 | cloud-workers vendor/aegisdrive/canonical 不完整快照（缺 keriwire.go/signed_operation.go） | STALE_COPY | MAJOR | cloud-workers | — | vendor 策略 |
| B-08 | 迁移 Version 100-109（=AREA A 跨域行） | SAME_ID_DIFFERENT_CONTENT 等 | CRITICAL | db-platform+各分支 | MERGE | 版本号唯一归属 |
| B-01/B-09 | 协议常量/magic string 跨语言 parity | IDENTICAL_COPY | MINOR | — | — | 无 |

## C. ERROR CODE IDENTITIES（AREA C，03 矩阵；10 项）

| ID | LOGICAL_ID | CLASSIFICATION | SEVERITY | OWNER | REQUIRED_DECISION |
|---|---|---|---|---|---|
| C-01 | protocol errors.go cloud-api 27 码 vs workers 17 码 | SAME_ID_DIFFERENT_CONTENT | HIGH | platform-protocol | 合并码集/抽公共包 |
| C-02 | canonical errorcodes.go 12 条自称 frozen 但 registry 文件不存在 | ORPHAN_CANONICAL_REFERENCE | MAJOR | governance-registry | 补建/删引用 |
| C-03 | GATEWAY_SIGNATURE_INVALID/NONCE_REPLAY 生产码不在注册表 | SAME_ID_DIFFERENT_CONTENT+REGISTRY_DRIFT | HIGH | cloud-api+doc | 注册表回填生产码 |
| C-04 | AUTH_REVOKED/AUTH_EXPIRED 同码双域（DK grant vs gateway binding） | SAME_ID_DIFFERENT_CONTENT | HIGH | digital-key+gateway-identity | 拆分码/加域前缀 |
| C-05 | replay 语义 7 拼写（NONCE_REPLAY/GATEWAY_*/REPLAY_DETECTED/DIGITAL_KEY_*/V2X_MESSAGE_REPLAY） | SAME_ID_DIFFERENT_CONTENT | MAJOR | protocol+governance | 统一 replay 码+映射表 |
| C-06 | 签名无效 4 拼写（SIGNATURE_INVALID/GATEWAY_*/INVALID_SIGNATURE/AUTH_*） | SAME_ID_DIFFERENT_CONTENT | MAJOR | protocol | 统一签名码 |
| C-07 | mismatch/revoked 语义重叠族 | SAME_ID_DIFFERENT_CONTENT | MAJOR | protocol | 语义去重+映射表 |
| C-08 | vehicle-ingress 6 码与云层同值不同域（未登记） | NAMESPACE_SAFE_REUSE(unregistered) | MAJOR | vehicle-ingress | 登记跨层映射 |
| C-09 | C++ 字面码未注册（v2x_policy.cpp:164 等；BINDING_REVOKED workers 缺） | REGISTRY_DRIFT | MAJOR | gateway-cpp | C++ 码入注册表 |
| C-10 | CHAIN_UNAVAILABLE 状态列 vs 错误码共用字符串集合 | NAMESPACE_SAFE_REUSE(disputed) | MINOR | console-web | 命名空间裁定 |

## D. STATE TOKEN IDENTITIES（AREA D，04 矩阵；12 项）

| ID | LOGICAL_ID | CLASSIFICATION | SEVERITY | OWNER | REQUIRED_DECISION |
|---|---|---|---|---|---|
| d-01 | ota_campaigns.status 双写者（STARTED/STARTED_WITH_ERRORS vs RUNNING/PAUSED/CLOSED），DB 无 CHECK，keygrantsvc 白名单致死锁 | SAME_ID_DIFFERENT_CONTENT | HIGH | ota+authorization (CR-009/14) | 词表收敛+CHECK |
| d-02 | operations.status 三套权威（operationstate 16 态=DB vs authorityprotocol 22 态 vs aegistrust SQLite） | MULTI_CANONICAL | HIGH | RM2-00B | 唯一权威裁定 |
| d-03 | gateway binding pending 4 token（PENDING_CHAIN/PENDING_RECEIPT/PENDING_CHAIN_REGISTRATION/CHAIN_UNAVAILABLE），冲突检查永不命中 | SAME_ID_DIFFERENT_CONTENT | HIGH | gateway enrollment | 按 runtime_status_contract 收敛两词 |
| d-08 | offline_dk_leases/use_slots/v2x_allocations MySQL(有CHECK) vs aegistrust SQLite(无约束) 双实现 | SHADOW_AUTHORITY | HIGH | digital-key offline+aegistrust | 唯一权威库裁定 |
| d-11 | gateway_identities.key_status 被写绑定状态，PENDING_CHAIN 检查永不命中 | SAME_ID_DIFFERENT_CONTENT | HIGH | gateway enrollment | key_status 恢复钥匙语义 |
| d-04 | gateways.trust_status 后端 VERIFIED vs 前端 TRUSTED/UNTRUSTED | SAME_ID_DIFFERENT_CONTENT | MAJOR | console-web+gateway | 前后端词表统一 |
| d-05 | vehicles.status REVOKED 写者 vs 前端无 REVOKED；ota_status 词汇分叉 | SAME_ID_DIFFERENT_CONTENT | MAJOR | vehicle/fleet | 词表统一 |
| d-06 | evidence_events.status+anchor_status 双列双生命周期，入口词分裂（PENDING/UPLOADED/LOCAL_ONLY/PENDING_RECEIPT） | SAME_ID_DIFFERENT_CONTENT | MAJOR | evidence/anchor worker | anchor_status 单一化 |
| d-07 | firmware_releases.status 双生命周期（ANCHORED 覆盖 PUBLISHED 不可恢复） | SAME_ID_DIFFERENT_CONTENT | MAJOR | ota | 生命周期单化 |
| d-09 | control_states 影子 DDL（worker sql_store 缺 KB 溯源列；rebuild 直写绕过） | RUNTIME_SOURCE_DRIFT | MAJOR | keri worker | 影子 DDL 移除/同步 |
| d-10 | settlement_record.state/result/decision 三列重叠，无 CHECK | NAMESPACE_SAFE_REUSE | MAJOR | settlement | 词表+列职责单化 |
| d-12 | BLOCKED token 跨域三义（operations 终态/kct 中间态/authorityprotocol 中段退出） | SAME_VERSION_DIFFERENT_SEMANTICS | MAJOR | 各域联合 | 跨域 token registry |

## E. DB SEMANTIC IDENTITIES（AREA E，05 矩阵；8 项）

| ID | LOGICAL_ID | CLASSIFICATION | SEVERITY | OWNER | REQUIRED_DECISION |
|---|---|---|---|---|---|
| e-01 | otaprechecksvc 读 vehicle_gateway_bindings.binding_status（列不存在 → 1054 吞错 → 门禁静默 NOT_CHECKED） | RUNTIME_SOURCE_DRIFT | HIGH | ota precheck | SQL 改 status 或补列 |
| e-02 | otaprechecksvc 读 gateway_identities.identity_status/revoked（列不存在） | RUNTIME_SOURCE_DRIFT | HIGH | ota precheck | 对齐真列 |
| e-03 | operations.status 9 态→16 态原位替换，残余 9 态词汇仅注释/测试 | SAME_ID_DIFFERENT_CONTENT | HIGH | RM2-00B | 9 态退役声明 |
| e-04 | evidence_batches.status TX_SUBMITTED 只读不写；前端 CHAIN_UNAVAILABLE/MOCK_ONLY | SAME_ID_DIFFERENT_CONTENT | MAJOR | evidence worker | 词表+写者补齐 |
| e-05 | evidence_anchor_receipt.status NOT NULL 无默认无 CHECK，无写者证据 | UNKNOWN_PROVENANCE | MAJOR | settlement | 确认写者/补默认 |
| e-06 | ota_access_grants.status 只生不灭（无 revoke 写者） | STALE_COPY | MAJOR | ota authorization | revoke 写者落地 |
| e-07 | status vs state 列名跨库分叉（operations.status vs SQLite .state；settlement .state；gov authz .state） | ORDERING_CONFLICT | MAJOR | data-model | 列命名规范 |
| e-08 | verified/trusted/finalized/epoch 等根词两义 | NAMESPACE_SAFE_REUSE | MAJOR | data-model | 通用字段语义 registry |

## F. CONTRACT / CHAIN IDENTITIES（AREA F，06 矩阵；9 项）

| ID | LOGICAL_ID | CLASSIFICATION | SEVERITY | OWNER | BLOCKS_* | REQUIRED_DECISION |
|---|---|---|---|---|---|---|
| f-1 | 全部 15 合约 4–6 个地址家族（A/B/C/D/E），EntityIdentityRegistry 即 4 地址 | MULTI_CANONICAL/SAME_ID_DIFFERENT_CONTENT | CRITICAL | chain/contract 治理 | MERGE+RELEASE | 唯一地址权威 manifest |
| f-2 | contracts.go 编译回退 Family A vs 地址文件 Family C vs manifest Family B；AEGIS_REQUIRE_CONTRACT_ADDRESSES 缺省静默回退 | SHADOW_AUTHORITY | CRITICAL | backend/chain | MERGE+RELEASE | 单一地址权威+删静默回退 |
| f-3 | CHAIN_ID 20261209 被 4 份不同 genesis 复用（clique×2/qbft×2） | CHECKSUM_CONFLICT/SAME_CHAIN_ID_DIFFERENT_GENESIS | CRITICAL | chain | RELEASE | 唯一化 genesis+核验 genesis_hash |
| f-4 | chain reset（2026-08-15）后旧 manifest 未作废 | ORPHAN_CANONICAL_REFERENCE | HIGH | KERI+main 线 | RELEASE | manifest 作废流程 |
| f-5 | deployment-manifest ABI 一致性不可验证（GAP-O2；tag manifest 证明缺失） | CHECKSUM_CONFLICT | HIGH | contract tooling | RELEASE | 补齐 abi_hash/部署证明 |
| f-6 | KeriControlRegistry 代码访问但地址文件未登记 | SHADOW_AUTHORITY | HIGH | KERI 线 | MERGE | 统一登记位置 |
| f-7 | 已提交 8.9MB deploy exe + validator 私钥（无构建证明） | UNKNOWN_PROVENANCE | HIGH | release | RELEASE | provenance 处置 |
| f-8 | deploy_all/deploy_all_15 部署集随分支漂移 | MULTI_CANONICAL | HIGH | deploy tooling | — | 统一部署入口 |
| f-9 | Go/Python/前端对同合约名解析到不同地址 | RUNTIME_SOURCE_DRIFT | MAJOR | platform | — | 单一注册表+生成式消费 |

## G. CONFIG KEY IDENTITIES（AREA G，07 矩阵；8 项）

| ID | LOGICAL_ID | CLASSIFICATION | SEVERITY | OWNER | REQUIRED_DECISION |
|---|---|---|---|---|---|
| g-1 | 迁移 Version 100-109（=AREA A 跨域行；RM2_MIGRATION_LINE_DECISION 声明 main 唯一权威 vs 实况库已应用 kb+bfx） | SAME_VERSION_DIFFERENT_SEMANTICS/SHADOW_AUTHORITY | CRITICAL | DB/迁移治理 | 版本命名空间+归属 |
| g-2 | KERI_VERIFIER_URL 跨分支单 key/KERI_URL fallback/无 key | SEMANTIC_CONFLICT | HIGH | backend | 统一 key 集与 fallback |
| g-3 | AEGIS_REQUIRE_CONTRACT_ADDRESSES/CHAIN_MANIFEST 缺省 fail-OPEN | DANGEROUS_DEFAULT | HIGH | backend/部署 | 默认 fail-closed |
| g-4 | V2X_AUTHENTICITY_REQUIRED HEAD=true vs r11 线删键 | SEMANTIC_CONFLICT | HIGH | V2X/worker | 恢复或显式降级 |
| g-5 | DATABASE_URL 默认明文 root:root@3307 vs compose 3306 vs 实况 33308 | SEMANTIC_CONFLICT | HIGH | backend/部署 | 统一语义与默认 |
| g-6 | JWT_SECRET/OTA_KEY_WRAP/ANCHOR_SIGNER/MINIO 空或示例默认；cloud.yml 硬编码示例口令 | DANGEROUS_DEFAULT | MAJOR | security | secret 必填校验 |
| g-7 | ci.yml 无 manifest/genesis/migration 身份 gate；develop 分支不存在 | UNKNOWN | MAJOR | CI | 身份一致性 gate |
| g-8 | .env.example vs configs/env 权威歧义 | DIFFERENT_SCOPE_OK | MINOR | platform | env 权威层级 |

## H. API ROUTE IDENTITIES（AREA H，08 矩阵；19 项）

| ID | LOGICAL_ID | CLASSIFICATION | SEVERITY | OWNER | REQUIRED_DECISION |
|---|---|---|---|---|---|
| H-01 | api_interface_registry 124/0 PLANNED vs router 162 | REGISTRY_DRIFT | MAJOR | API contract | 重建统计 |
| H-02 | 前端 apiRegistry 129 vs router 162（缺 v2/ops 系，+9 phantom /gateway/*） | REGISTRY_DRIFT | MAJOR | console-web | 覆盖裁定 |
| H-03 | API_REFERENCE 37 节 vs 162 路由（~23% 覆盖） | DOC_DRIFT | MAJOR | API doc | 覆盖目标 |
| H-04 | 旧 docs/api 后端参考（20260622）陈旧 | STALE_COPY | MAJOR | API doc | 归档/取代 |
| H-05..07 | evidence/events、key-grant、chunks 实现 GatewaySignature vs 文档"无需鉴权" | AUTH_DRIFT | HIGH | cloud-api+doc | 统一 auth 表述 |
| H-08 | gateways/enroll 实现无中间件（handler PoP）vs 文档 Yes | AUTH_DRIFT | HIGH | cloud-api+doc | 统一表述 |
| H-09 | profile OptionalSignature 匿名 vs registry 'Gateway 鉴权' | AUTH_DRIFT | MAJOR | cloud-api+console | 安全契约裁定 |
| H-10/H-11 | heartbeat/manifest 文档 JWT vs 实现签名/公开 | AUTH_DRIFT/DOC_DRIFT | MAJOR | cloud-api+doc | 统一表述 |
| H-12/H-13 | /api/v1/gateway/* 9 条在 C++ runtime 无鉴权；profile 3 路径身份 | MULTI_CANONICAL | HIGH | Gateway/security | 暴露边界裁定 |
| H-14 | 5 gateway POST 路由注释声称签名但无中间件 | HANDLER_DRIFT | MAJOR | cloud-api | 中间件+文档 |
| H-15..H-18 | governance/audit 文档过期、PLANNED 路径命名、fleet/vehicles DEPRECATED、/health 多 runtime | DOC_DRIFT/ORDERING_CONFLICT/REGISTRY_DRIFT/MULTI_CANONICAL | MINOR/MAJOR | 各 owner | 逐项裁定 |
| H-19 | 无独立 test router mirror（162v124 为注册表漂移） | TEST_MIRROR_DRIFT | MINOR | test | 是否需要 mirror |

## I. GOVERNANCE IDENTITIES（AREA I，09 矩阵；15 项）

| ID | LOGICAL_ID | CLASSIFICATION | SEVERITY | OWNER | REQUIRED_DECISION |
|---|---|---|---|---|---|
| I-01/I-02 | TASK-026/027 双卡（blocked vs authorized 两份，title/status/scope 全不同） | DUPLICATE_GOVERNANCE_ID | HIGH | convergence+PO | 单一卡裁定 |
| I-13 | KB-02..10 卡只在分支空间（main 无） | MULTI_CANONICAL | HIGH | KB 线 | 合并/收敛 |
| I-14 | KB-01 卡主/分支内容分叉 | SAME_ID_DIFFERENT_CONTENT | HIGH | KB 线 | 变体归属 |
| I-03 | CR-10..15 文件名 vs 正文 padded 拼写（CR-11 vs CR-011） | ALIAS | MAJOR | governance | padded 约定 |
| I-04 | CR-002 注册表 AUTHORIZED vs 文件 APPLIED | STATUS_CONFLICT | MAJOR | governance | 刷新机制 |
| I-05 | CR-008 状态引用 SUBMITTED vs AUTHORIZED | STATUS_CONFLICT | MAJOR | governance | 同步 |
| I-06..I-10 | ADR-013/ADR-001..010 注册表有文件无；CR-003 无正文；双注册表（decisions/README vs DECISION_LOG） | REGISTRY_DRIFT/ORPHAN | MAJOR | governance | 单一权威+补齐 |
| I-11/I-12 | DECISION_LOG/STATUS.md 与卡状态过期 | STATUS_CONFLICT | MAJOR | governance | 刷新 |
| I-15 | CR-2026-0814-RM2-GOVERNANCE-CLOSURE 放错目录 | NAMESPACE_SAFE_REUSE | MINOR | governance | 归档约定 |

## J. CAPABILITY IDENTITIES（AREA J，10 矩阵；10 项）

| ID | LOGICAL_ID | CLASSIFICATION | SEVERITY | OWNER | REQUIRED_DECISION |
|---|---|---|---|---|---|
| J-05 | gateway-cpp 双源码（apps/ tracked vs cockpit-runtime/ 全 .gitignore 未跟踪、内容分叉；两份 compose 从不同副本构建 → 生产镜像源取决于 compose） | RUNTIME_SOURCE_DRIFT | HIGH（边界 CRITICAL） | deployment+gateway-cpp | 单一构建源 |
| J-01 | capabilities.yaml 自相矛盾（27!=26, 0!=1） | STATUS_AUTHORITY_CONFLICT | MAJOR | governance | 重算 summary |
| J-02 | PROJECT.yaml 指向不存在 commit/branch | REGISTRY_DRIFT | MAJOR | governance | 刷新 |
| J-03 | 顶层 0/27 vs gateway-v2 子项目 ACCEPTED | STATUS_AUTHORITY_CONFLICT | HIGH | convergence+gwv2 | 对账 |
| J-04 | KB 状态权威越出 capabilities.yaml（docs/keri-besu 台账） | STATUS_AUTHORITY_CONFLICT | HIGH | KB+governance | 台账并入 |
| J-06 | capabilities.yaml implementation_paths 指向未跟踪路径 | ORPHAN_CANONICAL_REFERENCE | HIGH | governance+impl | 修路径+provenance |
| J-07 | 任务卡引用树中不存在的能力切片 | ORPHAN_CANONICAL_REFERENCE | MAJOR | convergence | 补切片/修引用 |
| J-08..J-10 | contract-governance 状态矛盾、runtime 矩阵两轴未映射、gateway 双 runtime | STATUS_CONFLICT/REGISTRY_DRIFT/MULTI_CANONICAL | MINOR/MAJOR/HIGH | 各 owner | 逐项裁定 |

## K. HASH PROFILE IDENTITIES（AREA K，11 矩阵；6 项）

| ID | LOGICAL_ID | CLASSIFICATION | SEVERITY | OWNER | BLOCKS_* | REQUIRED_DECISION |
|---|---|---|---|---|---|---|
| K-01 | **event_hash 三套不兼容公式**（internal/protocol vs evidencev29 vs aegistrust-gateway）→ 三链路算不出相同摘要 | SAME_ID_DIFFERENT_CONTENT/SHADOW_AUTHORITY | CRITICAL | platform-protocol+evidencev29+vehicle | RELEASE | 唯一 event_hash+版本映射 |
| K-03 | merkle_root/batch_root C++ 保留 legacy 拼接根接受路径，Go/DB 拒绝 | SAME_ID_DIFFERENT_CONTENT | HIGH | gateway-cpp+protocol | RELEASE | C++ BatchRoot/IsLegacyBatch 处置 |
| K-02 | payload_hash canonical JSON 前提仅云层强制 | SEMANTICALLY_EQUIVALENT/UNKNOWN | MAJOR | protocol | — | 端到端强制点 |
| K-04 | schema_id/SchemaProfile 双实现（canonical vs v2xlight）无 import 约束 | RUNTIME_SOURCE_DRIFT | MAJOR | governance-registry | — | 消除双实现 |
| K-05 | SHA256_SPKI_DER vs SHA256_AEGIS_ECDH_P256_SEC1 双 profile 转换期未结 | IDENTICAL_COPY(transition open) | MINOR | platform-protocol | — | 转换期结束裁定 |
| K-06 | kel_event_said_ref=keccak256(said_qb64) profile 仅存在于 KERI 分支，回归 main 前未登记 | UNKNOWN_PROVENANCE | MAJOR | KERI+authorityruntime | MERGE | KERI 线 profile 登记 |

## L. DEPLOYMENT / SERVICE IDENTITIES（AREA L，12 矩阵；8 项）

| ID | LOGICAL_ID | CLASSIFICATION | SEVERITY | OWNER | BLOCKS_* | REQUIRED_DECISION |
|---|---|---|---|---|---|---|
| l-1 | 双 final compose：qbft-final（4v QBFT 自定义镜像，initial upload 后未改）vs aegisdrive-final（单 besu 24.12.0） | MULTI_PRODUCTION_AUTHORITY | CRITICAL | 部署/运维 | RELEASE | 单一生产拓扑权威+STALE 标注 |
| l-2 | 同 service 名 besu/qbft-rpc 4 镜像 6 container 名 | SAME_SERVICE_NAME_DIFFERENT_RUNTIME | HIGH | 部署 | — | 命名约定 |
| l-3 | keri-verifier 同逻辑名 Python(旧)/Go(新) 双实现；r11 默认端口自相矛盾 | RUNTIME_SOURCE_DRIFT | HIGH | KERI 线 | MERGE | 原子收敛+删旧路径 |
| l-4 | platform-production.yml（5 服务无 besu/workers）自称 production | MULTI_CANONICAL | HIGH | 部署 | — | 重命名/分层 |
| l-5 | qbft-final 栈 STALE（last commit initial upload；无 keri-verifier/fail-closed env） | STALE_TOPOLOGY | HIGH | 部署 | — | 标注 STALE/重建 |
| l-6 | origin/main/ise 老栈（gateway-cpp 从 cockpit-runtime 构建） | STALE_TOPOLOGY | MAJOR | 分支 | — | 处置裁定 |
| l-7 | 部署文档互相矛盾（3 份文档各指定不同 final/canonical） | OWNER_CONFLICT | MAJOR | 文档 | — | 文档权威单一化 |
| l-8 | chain==console==edge-gateway compose 同名同 blob | NAMESPACE_SAFE_REUSE | MINOR | 部署 | — | 语义复核 |

## X. CROSS-CUTTING（13–17 矩阵；36 项核心：13=16, 14=6, 15=10, 16=3, 17=1）

**关键行（其余见 13–17 矩阵）**：
- cc-13-01..07（CRITICAL）：GC01 线 v98–104 与 main/kb 同版本号不同语义（=AREA A 跨域行，合并见 A 节）。
- cc-13-10（CRITICAL）：contract_addresses.besu.json 四分支四套互异地址且与 live 链全部不符（=f-1 跨域行）。
- cc-15-09/10 + cc-16-03（CRITICAL）：**live 链为 2026-08-15 重建全新实例**（block0=0xc4c2fff1… vs 记录 d39b74dc…；高度 6634；peerCount 3；15 合约 eth_getCode 全 0x、部署 tx receipt=null）→ 链真值与仓库完全漂移，fail-closed 启动校验将失败。
- cc-15-08/cc-16-02（HIGH）：运行配置 RPC 指向已下线 127.0.0.1:8545/8555；唯一可达 192.168.93.62:8545（chainId 20261209 ✓）。
- cc-14-01..04（HIGH，SHADOW_AUTHORITY=4）：canonical errorcodes 被 bypass（0 调用者）；operationstate 影子（e2e_opid.go 硬编码 16 态）；JCS vs CBOR 双权威；merkle/evidence_hash 三实现。
- cc-15-01..03（MAJOR）：3 个 registry 文件（error-codes.csv/schema-registry.yaml/crypto-registry.yaml）被引用但全仓不存在（ORPHAN_REFERENCE_COUNT=7 含 ADR-010/CR-003 无物理文件、live 链 15 合约缺失）。
- cc-16-01（HIGH）：live schema_migrations = main(98–102) + kb(103–108) + bfx(109) 混合体，任何单一分支无法复现。
- cc-17-01（CRITICAL）：GC01 v98–104 命名空间所有权 UNKNOWN_OWNER（UNKNOWN_OWNER_COUNT=1）。

## 汇总计数

| 指标 | 值 |
|---|---|
| 详细 FINDINGS（S2–S6 交付） | 25+20+25+44+36 = **150** |
| AREA A 迁移（权威） | ID_COLLISION=27 / CHECKSUM_CONFLICT=18 / ORPHAN=1 / UNKNOWN_OWNER=0 |
| CRITICAL（明细口径，S2–S6 含迁移跨域行） | 2+0+5+0+12 = **19** |
| CRITICAL（去重后唯一根因） | **14** = 迁移簇 5（ISE 55-67 / GC 98-104 / KB 103-104）+ event_hash 1 + 链/合约 7 + GC 所有权 1（与 FINAL 报告 §3 一致） |
| HIGH / MAJOR / MINOR | 54 / 70 / 16（含迁移映射；跨域行去重后以 A 节为准） |
| SHADOW_AUTHORITY_COUNT | 4（cc-14-01..04）+ f-2/f-6/d-08/d-09/g-1/e-0x 等单域实例 → 系统级 ≥10 |
| ORPHAN_REFERENCE_COUNT | 7（cc-15 口径）+ B-06/C-02/J-06/I-09 等 → 系统级 ≥12 |
| UNKNOWN_OWNER_COUNT | 1（GC01 v98–104 命名空间）；另 8 迁移行 UNKNOWN_PROVENANCE 分类 |
| 103_108_UNIQUE_PROBLEM | **NO**（v28/44/55-59/64-67/80/85/98-104 同型） |
| CANONICAL_GOVERNANCE_READY | **NO**（被引用的 3 个 registry 文件不存在；无工作中的 canonical registry） |
| FINAL VERDICT | **SYSTEMIC_CANONICALIZATION_FAILURE**（冲突遍布全部 12 领域；canonical 注册机制缺失/被 bypass） |
