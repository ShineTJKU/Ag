# 16_RUNTIME_PROVENANCE_MATRIX

> Survey: CANONICAL-IDENTITY-CONFLICT-SURVEY / X-CROSS-CUTTING (16)
> Date: 2026-08-15T12:25:52 | Mode: STRICT READ-ONLY（仅 SELECT/SHOW + JSON-RPC 只读探测，未做任何写/迁移/重启/部署）
> 比较: repo canonical（git ref）vs live DB（docker aegisdrive-rm2-mysql, aegisdrive_rm2_test）vs live chain（192.168.93.62:8545 / 127.0.0.1:8555）vs running config（configs/**）。

## 1. 迁移应用状态: schema_migrations vs repo 注册表

live schema_migrations（aegisdrive_rm2_test）: 列 = id(ai) / version(UNI) / name / applied_at；**无 checksum 列**；共 105 行，version 1..109。

| version | live name | main 67e8ef23 注册 | kb10 df85ffe3 注册 | BUGFIX 7cba8c91 注册 | 一致性 |
|---|---|---|---|---|---|
| 103 | control_state_provenance | 无（main 止于 102） | ✓ 同名 | 无 | live=kb（main 缺失 103-108） |
| 104 | control_state_quarantine | 无 | ✓ 同名 | 无 | live=kb |
| 105 | keri_control_bridge | 无 | ✓ 同名 | 无 | live=kb |
| 106 | control_state_chain_binding | 无 | ✓ 同名 | 无 | live=kb |
| 107 | keri_governance_projection | 无 | ✓ 同名 | 无 | live=kb |
| 108 | control_remediation_requirements | 无 | ✓ 同名 | 无 | live=kb |
| 109 | create_revoked_tokens_persistence | 无 | 无 | ✓ 同名（且 up109.go 注释声明 109=BUGFIX 所有, 103-108 保留给 KERI 线） | live=BUGFIX |
| 98-102 | seed_identity_control_permission … create_governance_authorization_grants | ✓ 同名 | ✓ 同名 | ✓ 同名 | live=main 系（非 GC01: GC01 v98-102 为 gc0x 名） |

结论: live DB = main 1-102 基线 + kb 线 103-108 + BUGFIX 109。**任何单一分支的 migrations.go 注册表都无法完整复现 live schema**（main 缺 103-109；kb 缺 109；BUGFIX 缺 103-108）→ REGISTRY_DRIFT (HIGH)。

## 2. 关键表结构 vs 迁移预期（live DB）

| 表 | 预期来源 | live 结构核对 | 结论 |
|---|---|---|---|
| control_states | up103（kb）+ up106（kb） | 含 kel_sequence/kel_event_said/kel_event_said_ref(varchar 64→char 64)/kel_head_digest/verification_bundle_digest/source_verifier_instance/projection_version（up103）+ chain_transition_id/chain_control_epoch/chain_status（up106） | 一致（SEMANTICALLY_EQUIVALENT） |
| control_states_quarantine | up104 | 含 quarantined_at/quarantine_reason/source_classification/quarantine_evidence_ref + up103 溯源列 | 一致 |
| keri_control_transitions / keri_control_outbox | up105 | 存在 | 一致 |
| keri_governance_projection / keri_key_state_refs | up107 | 存在 | 一致 |
| control_remediation_requirements | up108 | 存在（CHECK: chk_crr_status/chk_crr_action） | 一致 |
| revoked_tokens | up109（BUGFIX） | jti varchar(128) PK / expires_at datetime / created_at datetime + idx_rt_expires；live 已有 2 行（up109 正在使用） | 一致 |
| operations CHECK | up83（16 态） | chk_operations_status_16 存在（16 态枚举与 up83 逐字一致）；旧 chk_operations_status 已删 | 一致 |
| migration_authority_ledger / migration_shadow_view | main migrations.go 内定义（≤102） | 存在 | 一致（非孤儿） |

## 3. 链状态: repo canonical vs live chain

| 对象 | repo canonical（记录） | live 实测（2026-08-15T12:3x） | 结论 |
|---|---|---|---|
| chain_id | 20261209（configs/chain/chain_profile.besu.json、.env.example、全部 deployment/*.json、deployment-manifest.json network_id） | 192.168.93.62:8545 eth_chainId=0x1352959=20261209 ✓；127.0.0.1:8555 **连接拒绝**（NOT_AVAILABLE）；127.0.0.1:8545 **连接拒绝**（NOT_AVAILABLE，无本地 besu 容器） | chain_id 一致；本地 RPC 不可达 |
| genesis_hash | 0xd39b74dc6d5a6041c9afd68a213194c4edaf2b223e23bb01055bc03eb5740ddf（deploy/README.md:37, deployment-manifest.json:7） | live block0 hash=0xc4c2fff100bb95475545e34fdfd27d0fa910f1d46c14cb5c6b16d9f9275ec70a；block1 ts=2026-08-15T08:14:44Z（今天新建链） | **不符**（RUNTIME_SOURCE_DRIFT, CRITICAL） |
| 15 合约地址 | contract_addresses.besu.json（deployedAt 2026-08-14T02:13:36Z, blocks 51-79, rpc 127.0.0.1:8545） | eth_getCode: 0xf1de2e80…(EntityIdentityRegistry)/0x024c0c12…(TrustGovernanceRegistry)/0x864a4b17…(V2XTrustRegistry)/0x3a92f19a…(DigitalKeyRegistry)/0x7e42dee4…(anchor_signer) 全部 = 0x；部署 tx 0x489b79d8… receipt=null | **链上无合约**（RUNTIME_SOURCE_DRIFT, CRITICAL） |
| 部署块 | manifest: EntityIdentityRegistry@block51 等 | live block 0x33(=51)/0x4f(=79) 存在但块内 tx 与 manifest 不符（block51 仅 1 tx: 0x04dd598b…），block 高度 live=0x19ea(6634) | 链已重建，历史部署不存在 |
| 本地节点 | deploy/besu genesis/validators（aegisdrive-besu-validator-01..04, qbft-rpc） | docker ps: 无 besu 容器（仅 keri-verifier/minio/mysql） | 本地链下线（NOT_AVAILABLE） |
| KERI 权威服务 | apps/cloud-workers-go/cmd/keri-verifier-go（:8600, Go authority, G9） | 127.0.0.1:8600 存活（POST /v1/events/verify 空体 → 400 {"valid":false,"reason":"INVALID_AID"}）；DB 中 control_states/keri 表当前 0 行（无已注册 aid） | 服务在线；无业务数据 |

## 4. 汇总（repo canonical vs live）

| 层面 | 状态 | 分类 | 严重度 |
|---|---|---|---|
| DB schema_migrations | main 注册表(止102) ≠ live(1-109=main+kb+BUGFIX)；kb/BUGFIX 各自也不完整 | REGISTRY_DRIFT | HIGH |
| DB 表结构 | 与 kb 103-108 + 109 预期逐列一致 | SEMANTICALLY_EQUIVALENT | —（一致项） |
| chain_id | 一致 (20261209) | IDENTICAL | — |
| genesis / 合约 | 记录(2026-08-14 链) ≠ live(2026-08-15 新链, 无合约) | RUNTIME_SOURCE_DRIFT | CRITICAL |
| 本地 RPC | 127.0.0.1:8545/8555 均拒绝（部署/运行配置指向的 RPC 不存在） | NOT_AVAILABLE | HIGH |
| KERI verifier | :8600 在线，Go authority | 一致 | — |

## 5. 证据

- docker exec aegisdrive-rm2-mysql mysql -u aegis_rm2_test -prm2_test_pw_2026 -N -e "SELECT * FROM aegisdrive_rm2_test.schema_migrations ORDER BY version DESC LIMIT 25" → 103-109 行（name/applied_at 见上）
- DESCRIBE schema_migrations → id/version/name/applied_at（无 checksum）；COUNT=105, MIN=1, MAX=109
- information_schema.COLUMNS control_states/control_states_quarantine；CHECK_CONSTRAINTS chk_operations_status_16（16 态）
- SHOW CREATE TABLE revoked_tokens（jti PK, expires_at, created_at, idx_rt_expires）
- JSON-RPC (Invoke-RestMethod): eth_chainId / eth_blockNumber / eth_getBlockByNumber(0x0,0x33,0x4f,latest) / eth_getCode / eth_getTransactionReceipt / net_peerCount(0x3) @ 192.168.93.62:8545
- docker ps → aegisdrive-keri-verifier (127.0.0.1:8600), aegisdrive-minio, aegisdrive-rm2-mysql（无 besu）
- repo: deploy/README.md:11,23,37,67（fail-closed 校验 chain_id+genesis_hash+contract code）；configs/chain/chain_profile.besu.json（chain_id 20261209）