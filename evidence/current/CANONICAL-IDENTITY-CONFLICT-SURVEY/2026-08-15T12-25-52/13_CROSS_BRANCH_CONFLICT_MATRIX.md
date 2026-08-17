# 13_CROSS_BRANCH_CONFLICT_MATRIX

> Survey: CANONICAL-IDENTITY-CONFLICT-SURVEY / X-CROSS-CUTTING (13)
> Date: 2026-08-15T12:25:52 | Mode: STRICT READ-ONLY
> Method: CONTENT_SHA256 (UTF-8 of file at ref) + SEMANTIC_FINGERPRINT (migration registry Name; route semantics; constant vocabulary). 比对 ref 对: main=67e8ef23 (feature/rm2-01b-keri-go), BUGFIX=7cba8c91, kb01=940024dc, kb05=c96e67c9, kb10=df85ffe3, GC01=c5e34c4b (rm2-gc-01-r0), RM2-12C-CANON=bd63d82a, RM2-WT=590b640a.
> 注释/格式变化不算语义变化；语义指纹=注册名/枚举值/路由语义。

## 0. 迁移文件存在性总览（apps/cloud-api-go/internal/infrastructure/migrations/）

| ref | 分支 | up100-102 | up103 | up104 | up105 | up106 | up107 | up108 | up109 |
|---|---|---|---|---|---|---|---|---|---|
| 67e8ef23 | main (feature/rm2-01b-keri-go) | ✓ | – | – | – | – | – | – | – |
| 7cba8c91 | BUGFIX-WAVE-A | ✓ | – | – | – | – | – | – | ✓ |
| 940024dc..d6f4a894 | kb01-kb04 | ✓ | ✓ | ✓ | – | – | – | – | – |
| c96e67c9 | kb05 | ✓ | ✓ | ✓ | ✓ | ✓ | – | – | – |
| 8daafb5d/76b102fb | kb06/kb07 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | – |
| 7aadfa58..df85ffe3 | kb08-kb10 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – |
| c5e34c4b | GC01 (rm2-gc-01-r0) | ✓(内容不同) | ✓(内容不同) | ✓(内容不同) | – | – | – | – | – |
| bd63d82a / 590b640a / 30d499e5 | RM2-12C-CANON / RM2-WT / MAIN-WIP | 无 up1xx（不同路径/旧线） | | | | | | | |

## 1. CONTENT_SHA256 与语义指纹

SHA256 前缀 = 文件内容（UTF-8）在指定 ref 的 sha256 前 10-12 位。语义指纹 = migrations.go 注册的 Version Name。

### 1.1 迁移对象

| IDENTITY (Version ID) | REF_A | REF_B | CONTENT_EQUAL? | SEMANTIC_EQUAL? | 语义指纹 A vs B | CLASSIFICATION | RUNTIME_RISK | BLOCKS_INTEGRATION? |
|---|---|---|---|---|---|---|---|---|
| v100 up100.go | main 67e8ef23 (9a86268e45) | GC01 c5e34c4b (2d55800796) | NO | NO | add_operator_audit_actor_columns vs gc04_trust_epoch_foundation | SAME_VERSION_DIFFERENT_SEMANTICS | CRITICAL: 同一 version id 100 在两个分支执行完全不同的 DDL；GC01 若并入共享 DB，迁移器按 version 跳过，schema 与预期不符 | YES (GC01↔main 合并/部署) |
| v101 up101.go | main 67e8ef23 (2e34866b51) | GC01 c5e34c4b (ff5e63b7a8) | NO | NO | thread_operation_id_dk_v2x vs gc04_policy_rules | SAME_VERSION_DIFFERENT_SEMANTICS | CRITICAL (同上) | YES |
| v102 up102.go | main 67e8ef23 (b97eaa2514) | GC01 c5e34c4b (99badbdcae) | NO | NO | create_governance_authorization_grants vs gc04_reputation_policy_v01 | SAME_VERSION_DIFFERENT_SEMANTICS | CRITICAL (同上) | YES |
| v103 up103.go | kb01..kb10 (faf62ed034, 全一致) | GC01 c5e34c4b (9b415fb999) | NO | NO | control_state_provenance vs gc04_reputation_events_classification | SAME_VERSION_DIFFERENT_SEMANTICS | CRITICAL: 已知案例独立复核结果——103/104 在 kb 线内部内容一致，但与 GC01 线语义不同 | YES |
| v104 up104.go | kb01..kb10 (ef2a84dc2e) | GC01 c5e34c4b (592507935e) | NO | NO | control_state_quarantine vs tgr_anchor_outbox | SAME_VERSION_DIFFERENT_SEMANTICS | CRITICAL (同上) | YES |
| v105 up105.go | kb05..kb10 (3ec56061eb, 全一致) | (main/BUGFIX/GC01 无此文件) | — | — | keri_control_bridge（kb 线独占） | REGISTRY_DRIFT | HIGH: main 源码缺失 105-108，无法复现 live schema（live 已应用） | YES (main 部署) |
| v106 up106.go | kb05..kb10 (b3c5a56324) | (其余分支无) | — | — | control_state_chain_binding | REGISTRY_DRIFT | HIGH (同上) | YES |
| v107 up107.go | kb06..kb10 (357e46734e) | (其余分支无) | — | — | keri_governance_projection | REGISTRY_DRIFT | HIGH (同上) | YES |
| v108 up108.go | kb08..kb10 (39379cf1dd) | (其余分支无) | — | — | control_remediation_requirements | REGISTRY_DRIFT | HIGH (同上) | YES |
| v109 up109.go | BUGFIX 7cba8c91 (958eea0ef2) | (main/kb 无) | — | — | create_revoked_tokens_persistence（BUGFIX 独占，文件内显式声明 ownership: BACKEND-BUGFIX-WAVE-A / A06；103-108 保留给 KERI workline） | REGISTRY_DRIFT + INTENTIONAL_COMPAT_ALIAS（ownership 已声明） | HIGH: main 的迁移注册表（止于 102）不含 109；live DB 已应用 109；main 单独跑迁移无法得到 live schema | YES (main 部署到已应用 103-109 的 DB 前需合并注册表) |
| v95 up95.go | main==GC01==kb01 (45e096b29614) | — | YES | YES | create_v2x_physical_roots（三线一致） | IDENTICAL_COPY | none | NO |
| v98 up98.go | main 67e8ef23 (329c0c45032d) | GC01 c5e34c4b (65ed0acf179e) | NO | NO | seed_identity_control_permission vs gc02_epoch_foundation | SAME_VERSION_DIFFERENT_SEMANTICS | CRITICAL: GC01 从 v98 起与 main 分叉（GC01 的 v98-104 命名 gc0x/tgr_） | YES |
| v99 up99.go | main 67e8ef23 (1e5babc1036c) | GC01 c5e34c4b (1836b187656d) | NO | NO | seed_pre_cpdl_rbac_permissions vs gc03_offline_lease_v2_epochs | SAME_VERSION_DIFFERENT_SEMANTICS | CRITICAL (同上) | YES |

### 1.2 非迁移对象（canonical/protocol/route/config 等）

| IDENTITY | REF_A | REF_B | CONTENT_EQUAL? | SEMANTIC_EQUAL? | 语义指纹 | CLASSIFICATION | RUNTIME_RISK | BLOCKS_INTEGRATION? |
|---|---|---|---|---|---|---|---|---|
| packages/canonical/errorcodes.go | main b28bdaf73f48 | BUGFIX/kb10/GC01/RM2-12C 全同 | YES | YES | 12 条 ErrorCode 注册表（frozen） | IDENTICAL_COPY | LOW（但引用 registry/error-codes.csv 不存在 → 见 M15-01） | NO |
| packages/canonical/envelope.go / cbor.go / schema.go | main 1410f1c5b0a1 / 9db7532015c8 / 1e399f158c1e | BUGFIX/kb10/GC01/RM2-12C 全同 | YES | YES | CBOR envelope 规范 | IDENTICAL_COPY | LOW | NO |
| packages/canonical/keriwire.go | main 5da8576fada5 | BUGFIX/kb10 同；GC01/RM2-12C **缺文件** | NO | — | KERI wire 编解码 | STALE_COPY（GC01/RM2-12C 为旧线，缺新文件） | MAJOR: 跨线合并时 canonical 包不完整 | YES (GC01/RM2-12C 合并到 main 需先取 canonical 新文件) |
| packages/canonical/operationstate/operationstate.go | main f1f9ea6d63f8 | BUGFIX/kb10 同；GC01/RM2-12C **缺文件** | NO | — | 16 态操作生命周期（frozen 2026-08-15） | STALE_COPY | MAJOR (同上) | YES |
| packages/authorityprotocol/protocol.go | main ca44dbb80818 | BUGFIX/kb10/GC01/RM2-12C 全同 | YES | YES | RM2 协议常量 | IDENTICAL_COPY | LOW | NO |
| apps/cloud-api-go/internal/protocol/errors.go | main 4eca2b2e0b40 | kb10/BUGFIX 同 | YES | YES | 28 条错误常量（含 P2-1 扩展） | IDENTICAL_COPY（app 内跨分支一致） | LOW（但见 M14-02 双注册表） | NO |
| apps/cloud-workers-go/internal/protocol/errors.go | main 1d58ae5c9651 | kb10/BUGFIX 同 | YES | YES | 17 条错误常量（api 版子集，缺 P2-1 扩展） | SAME_ID_DIFFERENT_CONTENT（与 api 版不同：workers 缺 11 条 P2-1 码） | HIGH: api/worker 错误码集合不一致，跨服务分支代码不同 | YES (统一错误契约时) |
| apps/cloud-api-go/internal/protocol/canonical_json.go | main a9fc11b7db6e | workers 版同 hash | YES | YES | RFC8785 JCS 子集 | IDENTICAL_COPY | LOW | NO |
| apps/cloud-api-go/internal/protocol/states.go | main 08f0edafb959 | workers 版 46a9c1d1c015 | NO | NO | Evidence/OTA/V2X/DK/Command 状态常量集合不同 | SAME_ID_DIFFERENT_CONTENT | HIGH: 双 app 状态词汇分叉 | YES |
| apps/cloud-api-go/internal/protocol/merkle.go | main 2ce3edfbf796 | workers 版 c915007ea5af | NO | NO | merkle 实现不同 | SAME_ID_DIFFERENT_CONTENT | HIGH: 证据 merkle 两实现，跨节点哈希可能不一致 | YES (审计) |
| apps/cloud-workers-go/vendor/aegisdrive/canonical/* | main 与 packages/canonical 同 hash（envelope 1410f1c5b0a1, errorcodes b28bdaf73f48） | — | YES | YES | vendor 快照 = canonical 子集（缺 keriwire/operationstate） | IDENTICAL_COPY（构建实际走 modules.txt replace → ../../packages/*） | MINOR: vendor 副本是陈旧残留，构建不读取（见 M14-04） | NO |
| configs/chain/contract_addresses.besu.json | main 7d1b77c42579 (2026-08-14 部署地址 0xd7782d91…) | kb10 196bb68c3a92（另一套地址 0x738a3f95…）；GC01 470413fdca31；RM2-12C 0644423f8666 | NO | NO | 同一逻辑合约清单，4 个变体，地址互不相同 | MULTI_CANONICAL / SAME_ID_DIFFERENT_CONTENT | CRITICAL: 生产链真值不明；live 链无任何清单地址（见 M16） | YES |
| deploy/contracts/deployment-manifest.json | main genesis_hash 0xd39b74dc… rpc 127.0.0.1:8555 | RM2-DEPLOY15 证据 rpc 127.0.0.1:8545（“原 8555 已废弃”） | NO | NO | 同 manifest 身份、RPC 端口/地址记录冲突 | SAME_ID_DIFFERENT_CONTENT | CRITICAL: 与 live 链（192.168.93.62:8545, genesis c4c2fff1…）全部不符 | YES |
| apps/cloud-api-go/internal/http/router.go | main==kb01==kb10 (5890577c179a) | BUGFIX 08d7a7037702 | NO | NO | BUGFIX: /auth/roles、/auth/users、/auth/permissions、/fleet/vehicles、/fleet/gateways 增加 RequirePermission("user:manage")；移除 /ota/ecus/bind-target、/ota/ecus/execute-sim | SAME_VERSION_DIFFERENT_SEMANTICS（授权语义） | HIGH: main 缺 RBAC 中间件加固，生产 API 未按 BUGFIX 语义鉴权 | YES (BUGFIX→main 收敛) |
| router.go | main 5890577c179a | GC01 763730f875f9 / RM2-12C 4dfeeb1eedf4 | NO | NO | 路由表三线变体 | SAME_ID_DIFFERENT_CONTENT | MAJOR | YES (跨线合并) |
| docs/project-management/capabilities.yaml | main==BUGFIX==kb==GC01 (9603bdefe042) | RM2-12C 3885e5684bce | NO | NO | RM2-12C 将 contract-governance 的 evidence_paths/note（RM2-DEPLOY15 15/15 部署）删除并降级 status | SAME_ID_DIFFERENT_CONTENT | MAJOR: 能力状态两线分叉 | NO |
| docs/api_interface_registry.md | main 2ba33993ed66 | BUGFIX/kb10/GC01/RM2-12C 全同 | YES | YES | v1.0 / 2026-06-27；宣称 Cloud API 96 条；router.go 实测 162 处路由注册 | REGISTRY_DRIFT（全分支同内容但过期） | MAJOR: API 注册表未随路由演进 | NO |
| docs/governance/decisions/ADR-011/012 | main 存在 | — | — | — | ADR-010 注册无物理文件（见 M15-05） | ORPHAN_CANONICAL_REFERENCE | MAJOR | NO |

## 2. 已知案例独立复核结论（不抄）

1. “migration 103–108 同 Version ID 在不同分支内容不同（checksum 变体）”——**部分成立，机制不同**：kb01..kb10 内 103-108 内容完全一致（sha256 全同），不存在 kb 线内 checksum 变体；真正的同 Version ID 不同内容是 **GC01 线（rm2-gc-01-r0）v98-104 与 main/kb 线语义完全不同**（gc0x/tgr_ 命名），以及 live schema_migrations 表**无 checksum 列**（id/version/name/applied_at），不存在 checksum 记录。
2. “live DB 已应用 kb 变体 103-108 + 109”——**成立**：schema_migrations 版本 103=control_state_provenance…108=control_remediation_requirements（与 kb 注册名逐字一致），109=create_revoked_tokens_persistence（与 BUGFIX 注册名一致），applied_at 2026-08-15 10:17-10:20。
3. “main 源码止于 102”——**成立**：main migrations.go 注册表止于 {Version:102}，无 up103-109 文件。

## 3. 结论

- 最大跨分支冲突：**GC01 线在 version 98-104 与 main/kb 线复用同一整数 version id 但语义完全不同**（SAME_VERSION_DIFFERENT_SEMANTICS，CRITICAL）。若 GC01 的 schema 演进并入共享 DB，迁移器按 version 跳过会导致 schema 分叉。
- 第二大冲突：**contract manifest 四变体**（main/kb10/GC01/RM2-12C 地址互异）且与 live 链全部不符（见 M16）——链状态真值悬空。
- main 单一分支无法复现 live schema（缺 103-109），需要把 kb 线 103-108 + BUGFIX 109 的注册表合并进 main（归属见 M17）。
