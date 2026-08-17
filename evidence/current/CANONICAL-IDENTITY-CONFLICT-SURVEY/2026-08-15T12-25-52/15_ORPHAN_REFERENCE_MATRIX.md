# 15_ORPHAN_REFERENCE_MATRIX

> Survey: CANONICAL-IDENTITY-CONFLICT-SURVEY / X-CROSS-CUTTING (15)
> Date: 2026-08-15T12:25:52 | Mode: STRICT READ-ONLY
> 检查 registry/baseline/AGENTS/protocol/ADR/CR/manifest 是否引用不存在的 file/schema/CSV/registry/profile/contract/migration。
> 已知征兆复核: api_interface_registry 过期（确认）、capabilities.yaml 路径漂移（确认，见下）。

## 1. 矩阵

| REFERENCE | SOURCE_DOC / SOURCE_CODE | TARGET_EXPECTED | TARGET_ACTUAL | CLASSIFICATION | SEVERITY |
|---|---|---|---|---|---|
| registry/error-codes.csv | packages/canonical/errorcodes.go:4（注释 “mirrors one row of registry/error-codes.csv (frozen)”） | 仓库存在 error-codes.csv | **不存在**：git ls-tree -r 全树无 error-codes/error_codes 文件；registry/ 目录本身缺失；12 条码硬编码在 Go 中 | ORPHAN_CANONICAL_REFERENCE | MAJOR（canonical 注册表声称镜像 CSV，实际无 CSV；治理/provenance 层面） |
| registry/schema-registry.yaml | packages/canonical/schema.go（CanonicalEncodingProfile/TypeLegitimacyProfile 等注释 “Registered object types from registry/schema-registry.yaml (version 1)”） | 仓库存在 schema-registry.yaml | **不存在**（全树无匹配） | ORPHAN_CANONICAL_REFERENCE | MAJOR |
| registry/crypto-registry.yaml | packages/canonical/schema.go（“Envelope hash algorithm id (registry/crypto-registry.yaml)”） | 仓库存在 crypto-registry.yaml | **不存在**（全树无匹配） | ORPHAN_CANONICAL_REFERENCE | MAJOR |
| cockpit-runtime/gateway-cpp/src/gateway_identity_manager.cpp | docs/project-management/capabilities.yaml（identity-authz.gateway-identity.implementation_paths） | 该路径存在 | **不存在**：实际路径 apps/gateway-cpp/src/gateway_identity_manager.cpp；cockpit-runtime/ 目录不存在（digital-key 的 implementation_paths 同样引用 cockpit-runtime/gateway-cpp/src/digital_key_policy.cpp） | REGISTRY_DRIFT（路径漂移） | MAJOR |
| ADR-010（V2X 物理观测根与位置完整性） | docs/governance/decisions/README.md:24（注册表补录条目，状态 RATIFIED） | 物理文档 docs/governance/decisions/ADR-010-*.md | **不存在**：README 备注自认 “ADR-010 物理文档文件缺失列为治理后续项”（CR-008 GAP-4 / docs/audit/AUDIT_KERI_WITNESS_LEDGER.md GAP-4） | ORPHAN_CANONICAL_REFERENCE | MAJOR（已被治理记录，属已知缺口） |
| CR-003（根目录工作树分类） | docs/governance/change-requests/README.md:25（SUBMITTED | TASK-002） | 物理文件 change-requests/CR-003-*.md | **不存在**（change-requests/ 仅有 CR-001/002/004-008 + README） | ORPHAN_CANONICAL_REFERENCE | MAJOR（已被 audit 记录） |
| API 注册表（124 接口 / Cloud API 96 条） | docs/api_interface_registry.md（v1.0, 2026-06-27） | 与当前路由一致 | **过期**：router.go 实测 162 处路由注册（含子组）；注册表自 2026-06-27 未更新，全 27 分支同内容同 hash（2ba33993ed66） | REGISTRY_DRIFT | MAJOR |
| deploy/contracts/deployment-manifest.json rpc_url | deploy/contracts/deployment-manifest.json:12（http://127.0.0.1:8555, 2026-08-09） | 该 RPC 可用 | **不可达**：127.0.0.1:8555/8545 均连接拒绝（无本地 besu 容器）；RM2-DEPLOY15 证据（2026-08-14）已记录 “原 8555 已废弃” 改用 8545；当前唯一可达链节点 192.168.93.62:8545 | RUNTIME_SOURCE_DRIFT | HIGH |
| 15 合约地址（contract_addresses.besu.json） | configs/chain/contract_addresses.besu.json（2026-08-14 部署记录，deployedAt 2026-08-14T02:13:36Z, blocks 51-79） | 链上存在合约代码 | **链上不存在**：192.168.93.62:8545 eth_getCode(0xf1de2e80…/0x024c0c12…/0x864a4b17…/0x3a92f19a…) 全部返回 0x；manifest 部署 tx receipt=null（tx 不存在于该链） | RUNTIME_SOURCE_DRIFT | CRITICAL（链状态真值漂移；若 Cloud API fail-closed 启动校验 genesis_hash+contract code 将失败——deploy/README.md:23,67） |
| genesis_hash | deploy/README.md:37 / deployment-manifest.json:7（0xd39b74dc6d5a6041c9afd68a213194c4edaf2b223e23bb01055bc03eb5740ddf） | 链 block 0 hash == 记录 | **不符**：live 链（192.168.93.62:8545）block 0 hash=0xc4c2fff100bb95475545e34fdfd27d0fa910f1d46c14cb5c6b16d9f9275ec70a；live 链 genesis 时间 2026-08-15T08:14:44Z（今天重建，block 51 亦为今天） | RUNTIME_SOURCE_DRIFT | CRITICAL |
| evidence/current/RM2-DEPLOY15/20260814-101707 | evidence（2026-08-14 15/15 部署验收 PASS） | 部署仍有效 | 记录的是 127.0.0.1:8545 本地 qbft 链；该链当前不存在（无容器），live 链为新 genesis 且无合约 → 历史证据指向已消失的链实例 | RUNTIME_SOURCE_DRIFT | HIGH（历史证据保留正确，但当前真值已变；无新部署证据（无 RM2-DEPLOY16 等）） |
| AGENTS.md 权威事实源 | AGENTS.md（docs/governance/policies/operating-policies.md、boundary-contract.md、docs/baseline/README.md、docs/architecture/system_architecture.md、docs/api_interface_registry.md、docs/API_REFERENCE.md、docs/project-management/capabilities.yaml、PROJECT.yaml、STATUS.md、docs/PROJECT_STRUCTURE.md、docs/verification/release_gate_checklist.md、tools/governance、RUNBOOK.md） | 全部存在 | 全部 **存在**（逐一 ls-tree 验证） | IDENTICAL（无孤儿） | — |
| docs/protocols/*（7 文件）与 docs/architecture/aegisdrive_protocol_contract_v1.md | internal/protocol 注释引用 | 存在 | 均 **存在** | IDENTICAL | — |

## 2. Q10 相关计数（本领域）

ORPHAN_REFERENCE_COUNT（本领域，指向不存在目标）: 7
1. registry/error-codes.csv 2. registry/schema-registry.yaml 3. registry/crypto-registry.yaml 4. cockpit-runtime/ 路径 5. ADR-010 物理文档 6. CR-003 物理文件 7. live 链上的 15 合约地址（manifest 目标不存在于 reachable 链）
（genesis_hash 与 deployment-manifest rpc_url 归类 RUNTIME_SOURCE_DRIFT，不重复计入 orphan count；api_interface_registry 归类 REGISTRY_DRIFT。）

## 3. 证据（PATH + REF + SHA256 前缀）

- packages/canonical/errorcodes.go @ 67e8ef23: b28bdaf73f48（:4 引用 error-codes.csv）；packages/canonical/schema.go: 1e399f158c1e（引用 schema-registry.yaml / crypto-registry.yaml）
- 全树搜索: git -C C:/Users/29170/Desktop/AegisDrive ls-tree -r --name-only 67e8ef23 | Select-String 'error-codes|schema-registry|crypto-registry' → 无 registry/ 匹配
- capabilities.yaml @ 67e8ef23: 9603bdefe042（cockpit-runtime/... 引用）；实际文件 apps/gateway-cpp/src/gateway_identity_manager.cpp 存在
- docs/governance/decisions/README.md @ 67e8ef23: 2ba33993ed66（ADR-010 补录备注，自认物理文件缺失）；docs/governance/change-requests/README.md:25（CR-003 注册无文件）
- docs/api_interface_registry.md @ 67e8ef23: 2ba33993ed66；apps/cloud-api-go/internal/http/router.go: 5890577c179a（162 路由注册）
- deploy/contracts/deployment-manifest.json @ 67e8ef23（rpc 8555, genesis d39b74dc…）；configs/chain/contract_addresses.besu.json: 7d1b77c42579
- live 链: 192.168.93.62:8545 eth_chainId=0x1352959(20261209), block0=0xc4c2fff1…, block1 ts=2026-08-15T08:14:44Z, eth_getCode(manifest 4 地址)=0x, receipt(0x489b79d8…)=null
- evidence/current/RM2-DEPLOY15/20260814-101707/final-acceptance-report.md（TARGET_RPC=http://127.0.0.1:8545, “原 8555 已废弃”）