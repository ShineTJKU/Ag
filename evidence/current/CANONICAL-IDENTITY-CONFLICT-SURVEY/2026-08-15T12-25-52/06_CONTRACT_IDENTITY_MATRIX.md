# 06 — CONTRACT / CHAIN IDENTITY MATRIX (AREA F)

调查范围: contract manifests、deployment outputs、Go contract address constants、compose env、chain config、前后端 metadata。
模式: STRICT READ-ONLY 调查; 不修复、不选 canonical; canonical 归属由 owner 治理决定。

调查环境:
- 主仓库: C:/Users/29170/Desktop/AegisDrive, HEAD 67e8ef23 (feature/rm2-01b-keri-go), 42 dirty (仅 console-web UI + untracked evidence/outputs; 无 contract/config/compose 文件 dirty)
- worktrees: 27 个共享同一 .git (git worktree list 复核)
- ref → commit: HEAD=67e8ef23, main(本地)=cdfd5ce9(==g10-closeout), origin/main=0347eb8e, bfx=7cba8c91, k01=940024dc, k02=c31fafd4, k03=9ddb1543, k04=d6f4a894, k05=c96e67c9, k06=8daafb5d, k07=76b102fb, k08=7aadfa58, k09=7d50e6d6, k10=df85ffe3, r11=31cbb37e, r12a=59b1eb81, r12b=2f2d8d9c, r12c=bd63d82a, r12cc=5e49d9c7, ise=590b640a, gc01=c5e34c4b, pa=14b612b5, pkt=d8549983, prb=66a7e4a7, wip=30d499e5, tag(keri-besu-final-review-r2)=7af718a6, g2m13=16b20d0f
- 方法: 全 ref × 关键路径 blob 矩阵 (git ls-tree --long) + git diff <ref1>:<path> <ref2>:<path> + git show; SHA256 = Get-FileHash(git cat-file blob)。

## 0. 顶层结论 (TL;DR)

1. **同一逻辑合约名存在 4~6 个不同的 runtime 地址家族**（A/B/C/D/E，见 §2），分布在 contracts/contract_addresses.besu.json (4 变体)、configs/chain/contract_addresses.besu.json (6 变体)、contracts/deployed.besu.json (2 变体)、deploy/contracts/deployment-manifest.json (2 变体) 之中。
2. **HEAD 单提交内部即有三个相互矛盾的地址权威**：编译回退常量 (contracts.go, Family A) ≠ contract_addresses.besu.json (Family C) ≠ deployment-manifest.json (Family B)。→ SHADOW_AUTHORITY / RUNTIME_SOURCE_DRIFT (CRITICAL)。
3. **chainId 20261209 被 4 份不同 genesis 复用**（clique×2 + qbft-final×1 + qbft-stub×1），共识引擎不同 → block-0/链身份不同但链 ID 相同 (CRITICAL)。
4. **KERI 线 (k02-k10/tag) 在 2026-08-15 做过 chain reset**（deployed.besu.json@tag 明确记录 "Fresh dev chain reset 2026-08-15 (owner-approved environment reset); old chain anchors are historical only"），但 main/HEAD 的旧 manifest 未作废 → 旧 manifest 仍被视为有效 (HIGH)。
5. 已提交 8.9MB Windows 二进制 apps/cloud-workers-go/bin/deploy_anchor_registry.exe（blob 10aa5aad，全部 28 ref 相同）→ UNKNOWN_PROVENANCE；deploy/besu/validators/*-key 私钥文件已入库。

## 1. 身份源清单 (Manifest / Config Source 一览)

| # | MANIFEST / CONFIG_SOURCE | 路径 | 变体数 | 变体 (blob 前8) 与 ref 分布 | SOURCE_COMMIT(HEAD 处) |
|---|---|---|---|---|---|
| M1 | contracts/contract_addresses.besu.json | contracts/ | 4 | 6003a8b1[HEAD,bfx,k01,pa,pkt,prb] \| a3accfd5[main,om,g10,g2m13,r11,r12a,r12b,r12c,r12cc,ise,wip] \| f332e8fe[gc01] \| e145f549[k02..k10,tag] | 67e8ef23 |
| M2 | configs/chain/contract_addresses.besu.json | configs/chain/ | 6 | 6003a8b1[HEAD,bfx,k01,pa,pkt,prb] \| b2322e89[main,g10,g2m13,r11,r12a,r12b,r12c,r12cc,wip] \| e145f549[k02..k08] \| a3accfd5[om,ise] \| f332e8fe[gc01] \| 5e78e5b0[k09,k10,tag] | 67e8ef23 |
| M3 | contracts/deployed.besu.json | contracts/ | 2 | 9a70685e[HEAD,main,om,g10,bfx,g2m13,k01,r11,r12a,r12b,r12c,r12cc,ise,gc01,pa,pkt,prb,wip] \| fb18c784[k02..k10,tag] | 67e8ef23 |
| M4 | deploy/contracts/deployment-manifest.json | deploy/contracts/ | 2 | 170e9cdc[HEAD,main,g10,bfx,g2m13,k01..k09,r11,r12a,r12b,r12c,r12cc,gc01,pa,pkt,prb,wip] \| 40e1b1c4[k10,tag] | 67e8ef23 |
| M5 | contracts/deployment_manifest.v4qbft.json | contracts/ | 1 | 2987d7b2[除 om/ise 外全部] (om/ise MISSING) | 67e8ef23 |
| M6 | apps/cloud-api-go/internal/infrastructure/besu/contracts.go (编译回退常量) | apps/cloud-api-go/ | 3 | bcf36ed2[HEAD,main,g10,bfx,g2m13,k01..k10,r11,r12a,r12b,r12c,r12cc,pa,pkt,prb,wip,tag] \| b157e7c1[om,ise] \| a766ff34[gc01] | 67e8ef23 |
| M7 | apps/cloud-api-go/internal/infrastructure/besu/deployment_manifest.go (fail-closed 校验逻辑) | apps/cloud-api-go/ | 1 | 9797b453[除 om/ise 外全部; om/ise MISSING] | 67e8ef23 |
| M8 | infra/besu/genesis.json | infra/besu/ | 2 | 886b77d2[除 om,ise 外全部] \| e3e0aeda[om,ise] | 67e8ef23 |
| M9 | infra/besu/qbft-final/genesis.json == deploy/besu/genesis.json | 两处 | 1 | c002a6ae[全部 28 ref] | 67e8ef23 |
| M10 | infra/besu/qbft/genesis.json | infra/besu/qbft/ | 1 | cacbb231[全部 28 ref] | 67e8ef23 |
| M11 | configs/chain/chain_profile.besu.json | configs/chain/ | 1 | 29ecb2bb[全部] ({"provider":"besu","chain_id":20261209}) | 67e8ef23 |
| M12 | packages/chain/aegisdrive_chain/contract_addresses.py + contract_registry.py | packages/chain/ | 1 | 3fcc92de / ed463b51[全部 28 ref] | 67e8ef23 |
| M13 | apps/cloud-workers-go/bin/deploy_anchor_registry.exe | 二进制 | 1 | 10aa5aad[全部 28 ref] (SHA256 7b5dac52...) | 67e8ef23 |
| M14 | apps/cloud-workers-go/cmd/deploy_all/main.go (+deploy_all_15) | 部署工具 | 2 | a57ec179[全部除 om,ise] \| 42ce34ea[om,ise] | 67e8ef23 |
| M15 | evidence/current/RM2-DEPLOY15/20260814-101707/canonical-config.json | evidence(已提交) | 1 | == M1 的 6003a8b1 内容 (15 合约 Family C) | 67e8ef23 |

## 2. 地址家族 (同 logical name → 不同 runtime address)

全部 CHAIN_ID=20261209（所有 manifest、chain_profile、genesis、.env 一致）。

| 逻辑名 | Family A (10合约, deployer 0xb415faf4, 2026-07-03, blocks 1525-1544) | Family B (10合约, deployer 0x7e42dee4, 2026-08-08, blocks 260-281) | Family C (15合约, deployer 0x7e42dee4, 2026-08-14T02:13:36Z, blocks 51-79) | Family D (15合约+deployer 0x068b8248, 2026-08-15T04:34:50Z, blocks 258-286) | Family E (15合约, deployer 0x9db6b0cf, 2026-08-15T08:17:07Z, blocks 44-72, rpc 192.168.93.62:8545) |
|---|---|---|---|---|---|
| EntityIdentityRegistry | 0xcc918b885bc108f83a80ddcc0265d52974e62535 | 0xf1de2e8041566701628e57ab525e23572d6dd495 | 0xf1de2e8041566701628e57ab525e23572d6dd495 | 0xe0da53c550abc33719c8bb645c906d1aec1a58d5 | 0x55768b748cd331d4f702f8290bf1489e1efe0fd4 |
| FirmwareReleaseRegistry | 0x05df8153f504d987bdd527b0c9ba30a9c581dc93 | 0x62f0795efe629b55d197c57b86833c3e2602a756 | 0x62f0795efe629b55d197c57b86833c3e2602a756 | 0x9f87e9c838f3fa14df1d403fe606d4d8723659c1 | 0x602a3ce211fddd9c78fba8261ba3cdd21dc78dab |
| OtaAccessGrantRegistry | 0xb564c1492ced5101f52c03a2a3c3b013b85eddc2 | 0x92814f57521ba6b6ed2603af5a6114bef2670181 | 0x92814f57521ba6b6ed2603af5a6114bef2670181 | 0x7f88944f7c072c0536c7c5ab025e87987a9bc3ea | 0x36520d913be7236e4df9841c56004e36e087a687 |
| DigitalKeyRegistry | 0x820f75900d4a14bb76faaa01e492c18fead4e65e | 0x3a92f19a82c3634f0e5ad499f5e4a32fce3b50ff | 0x3a92f19a82c3634f0e5ad499f5e4a32fce3b50ff | 0xc6b9f8626333279b0c0a3d8c1b64f508e48484d1 | 0x44a14d924a781845c770a711551146c77f05e00b |
| DigitalKeyAccessEvidenceRegistry | 0x9c464df3e765d07df8c8643857fe429e70bb19cb | 0xcf542ad7bd9807b56a7085d9d0d6ebe3f200fbc4 | 0xcf542ad7bd9807b56a7085d9d0d6ebe3f200fbc4 | 0xd28ea9ed4819f099046d283bc10c758da1df8436 | 0x49891b13d1b22e26327cb21ffdf95e167c956394 |
| V2XTrustRegistry | 0xf497fea54514840ea775c3189b22d7562528d7c4 | 0x864a4b177a3b6ed3b5e92ae2257c7b9ec990ae74 | 0x864a4b177a3b6ed3b5e92ae2257c7b9ec990ae74 | 0xeb246e77bee8d96b4dea33f84f9f41c82f11e712 | 0xc6be839d4c6bb7c3ff6ce3fd747383bcdd96f874 |
| V2XEventEvidenceRegistry | 0x2ee8d9e6be484ff4dec21bae6d3c37d8d09b5bf8 | 0x6388f8fddb8c688a723af9045c4e592de459ebfd | 0x6388f8fddb8c688a723af9045c4e592de459ebfd | 0xe05f35a023a71ddeeb4c1a204c4158b8efb1ec6e | 0xb5f57cfc6b47d3c46d430520540f09e3d9997ad2 |
| GatewayEvidenceAnchorRegistry | 0x23c294a664e79e9024a5a89d7282757225d4d221 | 0xda325e0f568772e67ab8e43cfd698580fe88e407 | 0xda325e0f568772e67ab8e43cfd698580fe88e407 | 0xda3ac04a3ba4f69d61d6e5666cbcb1560762e807 | 0x80caa29310e7296dae33198548718733f35ece37 |
| AuthorizationAuditRegistry | 0x5a9b35ce7e9281ec919e68845596d703c246f117 | 0xd7782d91ffcf3abf3b7acf86cc8bd3fe81c01ab1 | 0xd7782d91ffcf3abf3b7acf86cc8bd3fe81c01ab1 | 0x61f1408365857a58c8013e78e3ba20121c89536f | 0x738a3f95328eb96c86fc3f3c87d2c5efa30093c3 |
| EventAuditLog | 0xb642068114916da4fb151e48d9cd0dce07f983d1 | 0xde6efe4695713033416561ce0cac878c5ac730bc | 0xde6efe4695713033416561ce0cac878c5ac730bc | 0xb2c3f30a953602a81dc0cd12268451e65d713b98 | 0xab89a06121bb1f8048ee63858ddb687b9c9a6ed6 |
| ContractUpgradeProposal | (不存在于 Go 常量) | 0xe2ea47d352089149215fa672c53f1db847f4afb0 | 0xe2ea47d352089149215fa672c53f1db847f4afb0 | 0x21afdf8923ab746ddd7cbaa7ead0c072ac6e4505 | 0x4187d15b0bc42221a710e536b04dbd098d3ee553 |
| DigitalKeyGovernanceRegistry | (不存在) | 0x19f943a498164fde12df94757e6779e8c94045b5 | 0x19f943a498164fde12df94757e6779e8c94045b5 | 0x5f9240b0c93be77d16d68fdcc11c1598477d78cb | 0x9b4d7cc07cd2613cd04c32b584f0ec1dcf81c274 |
| IdentityLifecycleRegistry | (不存在) | 0xcdf304aaa47f0cdbc0d1dc043b6b55aa3ad9ccbb | 0xcdf304aaa47f0cdbc0d1dc043b6b55aa3ad9ccbb | 0x89d6f9e71031af812a88b35cadefcb3e22b094fe | 0xcadb65f208c400dd6f6f8f7abc1d7cc05d6dbad9 |
| KeyStateCheckpointRegistry | (不存在) | 0x8c07e99293d19618125e254ea3e13d55fb7ad72e | 0x8c07e99293d19618125e254ea3e13d55fb7ad72e | 0x27659caa5b97623cb1f3bf2b73a800ca765a7ea7 | 0x07857460f8052dd5696792c2882483ffd0f27a09 |
| TrustGovernanceRegistry | (不存在) | 0x024c0c1271db6b3a030424e3cf32b0a6aae84c28 | HEAD: 0x024c0c12... / gc01(M1 f332e8fe): 0x4100a4272dc8708a04577b71e2a51e48c6ea1b22 | 0x940ba91ff2eff61d5f0197fc346946b3cf88a5be | 0xb36fb84ced50e6f8d9040d3940bcf3f33491dc8c |
| KeriControlRegistry | (不存在) | (不存在) | (不存在) | 仅 deployed.besu.json@tag: 0x0a379869Ec5Ae6aF8377f55addD4496d1f555Cd6 (未列入 contract_addresses.besu.json@tag) | (不在 configs/chain@tag 5e78e5b0) |

家族 → 出现位置:
- Family A (0xcc918b88...): M6 contracts.go fallback (bcf36ed2), M1@main a3accfd5, M3@HEAD 9a70685e
- Family B (0xf1de2e80...): M2@main b2322e89 (10 合约, deployedAt 2026-08-08T15:10:54Z), M4@HEAD 170e9cdc, M5 v4qbft (2987d7b2, genesis_hash 0xd39b74dc...)
- Family C (0xf1de2e80...+15合约, 2026-08-14): M1@HEAD 6003a8b1, M2@HEAD 6003a8b1, M1@gc01 f332e8fe (TrustGovernanceRegistry 差异), M15 canonical-config.json
- Family D (0x068b8248...): M1@k02-k10/tag e145f549, M3@tag fb18c784 (含 KeriControlRegistry + reset note)
- Family E (0x9db6b0cf...): M2@k09/k10/tag 5e78e5b0, M4@tag 40e1b1c4 (rpc 192.168.93.62:8545)

## 3. FINDINGS (每项含证据)

### F-1 CRITICAL — 同 logical name 跨 manifest 映射到 4~5 个不同 runtime address (MULTI_CANONICAL / SAME_ID_DIFFERENT_CONTENT)
- refs/证据: M1 4变体、M2 6变体、M3 2变体、M4 2变体 (§1 表)
- blob sha256: M1 6003a8b1=a3fd787344ac..., a3accfd5=1956212acb93..., e145f549=ded39b291fdf..., f332e8fe=9269a807302a...; M2 b2322e89=3ec37b81e07e..., 5e78e5b0=9d3ba9d67249...; M3 9a70685e=683b4cefd54b..., fb18c784=bedee9dd45a4...; M4 170e9cdc=aca74e29462c..., 40e1b1c4=1d4ea5cd1521...
- runtime_impact: 用哪份 manifest 启动 cloud-api 就锚到哪套地址；链上证据写入的目标合约随部署分支变化 → 跨节点/跨分支行为不同。
- required_decision: owner 需裁决哪份 manifest 是权威 (M1/M2/M3/M4 之间), 并统一运行时加载优先级。

### F-2 CRITICAL — HEAD 单提交内三个地址权威互相矛盾 (SHADOW_AUTHORITY)
- 同一 commit 67e8ef23 内: contracts.go 常量 = Family A (0xcc918b88, 注释称 "Re-deployed 2026-07-03", contracts.go:21-31) ≠ M1/M2 文件 = Family C (0xf1de2e80, deployedAt 2026-08-14T02:13:36Z) ≠ M4 deployment-manifest = Family B (0xf1de2e80 10合约 + genesis_hash 0xd39b74dc, generated_at 2026-08-09T02:16:37Z)。
- contracts.go blob bcf36ed2 (SHA256 141615ca02fc...), M1 HEAD 6003a8b1 (a3fd7873...), M4 HEAD 170e9cdc (aca74e29...)
- runtime_impact: 运行时加载顺序 main.go:136 LoadContractAddresses → main.go:145 LoadDeploymentManifest(其地址覆盖 ContractNames) → 兜底编译常量。若地址文件缺失且 AEGIS_REQUIRE_CONTRACT_ADDRESSES≠true → 静默使用 Family A 而仓库内 "canonical" 文件声称 Family C → 对错误合约读/写。
- required_decision: 统一单一地址权威并删除静默回退 (或强制 fail-closed)。

### F-3 CRITICAL — chainId 20261209 复用 4 份不同 genesis (SAME_CHAIN_ID_DIFFERENT_GENESIS / CHECKSUM_CONFLICT)
- infra/besu/genesis.json@HEAD 886b77d2 (SHA256 000d35acdd..., clique, signer 0x7e42dee4) vs @om e3e0aeda (dd6c02c57d..., clique, signer 0x9d06c557) vs qbft-final c002a6ae (4b30684abe..., qbft, 4 validators 0x068b8248/0xba94b1a2/0x254501a4/0x9a35e311) vs qbft-stub cacbb231 (2609ccda49..., qbft 无 validators)。
- chain_profile.besu.json (29ecb2bb) 与所有 genesis 都声明 chain_id 20261209。
- deployment-manifest.json@HEAD 声称 genesis_hash 0xd39b74dc... (170e9cdc), 与 c002a6ae 的 block-0 是否一致本环境无法计算 keccak 验证 — 需 owner 上链核对。
- runtime_impact: 同一 chainId 下 block-0 hash 不同 → 一条链上验证通过的证据在另一条链上不成立; fail-closed 校验 (deployment_manifest.go) 依赖 genesis_hash 与 runtime_code_hash, 若 manifest 指向的 genesis 不是实际运行链 → 启动即 BLOCKED 或 (未配置 manifest 时) 静默接受错误链。
- required_decision: owner 确认运行中的链是哪份 genesis + 对应 genesis_hash; 废弃其余 genesis。

### F-4 HIGH — chain reset 后旧 manifest 未作废 (RUNTIME_SOURCE_DRIFT / ORPHAN_CANONICAL_REFERENCE)
- deployed.besu.json@tag (fb18c784, SHA256 bedee9dd...) note: "Fresh dev chain reset 2026-08-15 (owner-approved environment reset); old chain anchors are historical only. KeriControlRegistry deployed separately (KB-02)." deployer 0x068b8248。
- 但 main/HEAD/origin-main 的 M1/M2/M4 (Family A/B/C) 仍引用 reset 前地址, 且 contracts.go 注释仍写 "immutable on-chain addresses"。
- runtime_impact: 用 main 线源码启动并加载 M4@main (Family B) 时, 链上已无这些合约 (或已被 reset 后新部署替代) → 校验失败或写错链。
- required_decision: 定义 chain reset 的 manifest 生命周期/作废流程 (谁负责更新、如何标注 superseded)。

### F-5 HIGH — 同一合约名的 ABI/bytecode 一致性无统一校验 (BYTECODE_HASH_IF_AVAILABLE 缺口)
- M4@HEAD (170e9cdc) 自带 runtime_code_hash + abi_hash 且注明 "9/10 deployedBytecode artifacts match on-chain. OtaAccessGrantRegistry artifact was recompiled after deploy (recorded GAP-O2); its runtime_code_hash is the authoritative on-chain value." → 已知 abi_artifact_mismatch。
- M4@tag (40e1b1c4): abi_hash 全空、deploy_tx_hash 全空、deploy_block_number=0, 仅有 runtime_code_hash → 部署证明缺失。
- runtime_impact: abi_hash 缺失 → 无法验证前端/工具链 ABI 与链上合约一致; OtaAccessGrantRegistry 的 ABI 与 artifact 不一致已知存在。
- required_decision: owner 补齐 tag manifest 的 abi_hash/deploy 证明或明确标注不可验证。

### F-6 HIGH — KeriControlRegistry 身份漂移 (同合约名在 manifest 内部不一致)
- deployed.besu.json@tag (fb18c784) 列出 KeriControlRegistry 0x0a379869... (16 项), 但同 tag 的 contract_addresses.besu.json (e145f549) 不含该名 (15 项); configs/chain@tag (5e78e5b0) 也不含。
- kb02+ 新增 Go 客户端 apps/cloud-api-go/internal/infrastructure/besu/keri_control_registry.go (blob 43600b51, k02..k10,tag) → 代码按该名访问, 但地址文件未登记 → 加载时无法获得地址。
- runtime_impact: KeriControlRegistry 只能硬编码或从 deployed.besu.json 读取; 两 manifest 对 "已部署合约集合" 的定义不同。
- required_decision: 统一 KeriControlRegistry 的登记位置。

### F-7 HIGH — 已提交二进制与私钥 (UNKNOWN_PROVENANCE)
- apps/cloud-workers-go/bin/deploy_anchor_registry.exe: blob 10aa5aad, 8,935,424 字节, SHA256 7b5dac52ffb4d3af..., 全部 28 ref 相同; 源码 apps/cloud-workers-go/cmd/deploy_anchor_registry/main.go (6140af89) 存在但无构建证明/构建元数据。
- deploy/besu/validators/validator-{1..4}-key 与 rpc-node-key 私钥已提交入库 (HEAD)。
- runtime_impact: 无法证明二进制与当前源码对应; 私钥入库 = 若用于生产则权限风险。
- required_decision: owner 判定二进制来源 (可否从源码复现) 与私钥是否 testnet-only。

### F-8 HIGH — 部署工具 deploy_all 与 deploy_all_15 双入口 (MULTI_CANONICAL)
- cmd/deploy_all/main.go: a57ec179 (除 om/ise) vs 42ce34ea (om,ise); cmd/deploy_all_15/main.go 仅存在于 HEAD,bfx,k01..k10,gc01,pa,pkt,prb,tag (main/g10/om/r11/r12a/r12b/r12c/r12cc/ise/g2m13/wip MISSING) → 同 logical tool 不同分支不同部署集。
- runtime_impact: 部署脚本集合随分支漂移, 部署产出 (地址) 因此漂移。
- required_decision: 统一部署工具入口与产物校验。

### F-9 MAJOR — 跨语言暴露的 contract metadata 单一版本
- apps/console-web/src/api/besu.ts / stores/besu.store.ts、apps/cloud-api-go/internal/http/handlers/besu.go 均以当前进程加载的地址为准, 无版本化; packages/chain (M12) 固定一份地址且 28 ref 相同 → Python 侧地址与 Go 侧 Family 漂移 (需 owner 复核其内容归属哪个家族)。
- runtime_impact: 跨语言 (Go/Python/前端) 对同一逻辑名可能解析到不同地址。
- required_decision: 单一声明式地址注册表 + 生成式消费。

## 4. Q6 回答

Q6: 有没有同 contract name 不同 runtime identity? —— 有, 且是系统性的。
- 例: EntityIdentityRegistry 在 HEAD 同一 commit 内即存在 0xcc918b88 (编译回退) vs 0xf1de2e80 (地址文件/manifest) 两个 runtime identity; 跨分支还存在 0xe0da53c5 (k02-k10/tag) 与 0x55768b74 (tag configs/chain)。
- 全部 15 个逻辑合约名在 Family A/B/C/D/E 之间均有至少 2 个不同地址; TrustGovernanceRegistry 在 gc01 (0x4100a427) 与 HEAD (0x024c0c12) 同属 2026-08-14T02:13:36Z 部署却地址不同。
- 链身份: chainId 相同 (20261209) 但 block-0 不同 (clique vs qbft, signer 不同) → 同一 CHAIN_ID 实为多条链。

## 5. 计数汇总 (AREA F)

- 冲突数: 9 (F-1..F-9)
- CRITICAL: 3 (F-1, F-2, F-3) / HIGH: 5 (F-4, F-5, F-6, F-7, F-8) / MAJOR: 1 (F-9) / MINOR: 0
- 是否阻塞: 是 — F-1/F-2/F-3 直接影响锚定真值 (hash/finality/schema 分叉面), 在 owner 裁决前不应依据任何单一 manifest 判定链状态。
- 需要的 governance decision: ① 地址权威 manifest 唯一化 (M1/M2/M3/M4 选一或分层); ② chain reset 生命周期与旧 manifest 作废; ③ genesis 唯一化; ④ KeriControlRegistry 登记; ⑤ 二进制/私钥 provenance 处置; ⑥ abi_hash 补齐义务。
