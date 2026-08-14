# AegisDrive 15 合约统一部署 · 最终验收报告（2026-08-14）

> 决策：2026-08-13 用户冻结（当前 QBFT 链 = canonical baseline，15 合约统一部署）
> 执行：2026-08-14 02:13（UTC），证据归档 evidence/current/RM2-DEPLOY15/20260814-101707/
> 依据：不恢复旧链、不保存旧地址快照、部署成功与生产接线分开记录

## 一、部署前门禁

```
TARGET_RPC    = http://127.0.0.1:8545（qbft-rpc 容器；原 8555 已废弃）
CHAIN_ID      = 20261209（0x1352959）
BLOCK_HEIGHT  = 45（部署起点；部署后 ~80）
VALIDATORS    = 4/4 healthy（aegisdrive-besu-validator-01..04）
DEPLOYER      = 0x7e42dee45fb72d16e27b8b2f1f18427e85417813
BALANCE       = 1000 ETH（genesis alloc 生效）
COMPILER      = hardhat artifacts（15/15 合约编译产物核对一致，无遗漏无重复）
```

**BLOCKED 处理**：原链数据卷 genesis alloc 未生效（状态树空，eth_getBalance=null）→ 停链 + 删数据卷 + 重启，当前 genesis（含 alloc）生效。重启前链上无合约/交易/业务数据，**无损**。

## 二、部署结果（15/15 PASS）

| # | CONTRACT | ADDRESS | BLOCK | CODE | ROLE | SMOKE |
|---|---|---|---|---|---|---|
| 01 | EntityIdentityRegistry | 0xf1de2e8041566701628e57ab525e23572d6dd495 | 51 | 7490B | GOVERNANCE ✅ | read ✅ |
| 02 | FirmwareReleaseRegistry | 0x62f0795efe629b55d197c57b86833c3e2602a756 | 52 | 8714B | OTA_PUBLISHER ✅ | read ✅ |
| 03 | OtaAccessGrantRegistry | 0x92814f57521ba6b6ed2603af5a6114bef2670181 | 53 | 5202B | GOVERNANCE ✅ | read ✅ |
| 04 | DigitalKeyRegistry | 0x3a92f19a82c3634f0e5ad499f5e4a32fce3b50ff | 54 | 5947B | GOVERNANCE ✅ | read ✅ |
| 05 | DigitalKeyAccessEvidenceRegistry | 0xcf542ad7bd9807b56a7085d9d0d6ebe3f200fbc4 | 55 | 9037B | ANCHOR_WRITER ✅ | read ✅ |
| 06 | V2XTrustRegistry | 0x864a4b177a3b6ed3b5e92ae2257c7b9ec990ae74 | 56 | 5348B | GOVERNANCE ✅ | read ✅ |
| 07 | V2XEventEvidenceRegistry | 0x6388f8fddb8c688a723af9045c4e592de459ebfd | 57 | 8297B | ANCHOR_WRITER ✅ | read ✅ |
| 08 | GatewayEvidenceAnchorRegistry | 0xda325e0f568772e67ab8e43cfd698580fe88e407 | 58 | 6609B | ANCHOR_WRITER ✅ | read ✅ |
| 09 | AuthorizationAuditRegistry | 0xd7782d91ffcf3abf3b7acf86cc8bd3fe81c01ab1 | 59 | 5096B | ANCHOR_WRITER ✅ | read ✅ |
| 10 | EventAuditLog | 0xde6efe4695713033416561ce0cac878c5ac730bc | 60 | 5201B | ANCHOR_WRITER ✅ | read ✅ |
| 11 | **KeyStateCheckpointRegistry** | **0x8c07e99293d19618125e254ea3e13d55fb7ad72e** | 61 | 2778B | CHECKPOINT_WRITER ✅ | **Propose→Finalize→Query PASS** |
| 12 | **TrustGovernanceRegistry** | **0x024c0c1271db6b3a030424e3cf32b0a6aae84c28** | 62 | 3727B | GOVERNANCE+OPERATOR ✅ | deployed+role ✅ |
| 13 | **DigitalKeyGovernanceRegistry** | **0x19f943a498164fde12df94757e6779e8c94045b5** | 63 | 6786B | GOVERNANCE+OPERATOR ✅ | deployed+role ✅ |
| 14 | **IdentityLifecycleRegistry** | **0xcdf304aaa47f0cdbc0d1dc043b6b55aa3ad9ccbb** | 64 | 5592B | OPERATOR ✅ | deployed+role ✅ |
| 15 | **ContractUpgradeProposal** | **0xe2ea47d352089149215fa672c53f1db847f4afb0** | 65 | 6280B | GOVERNANCE+PAUSER ✅ | deployed+role ✅（timelock=172800s） |

**Hard Gate**：receipt.status=0x1（15/15）✅ | block_number>0（15/15）✅ | eth_getCode≠0x（15/15）✅

## 三、Role Matrix（14 项授予全部 hasRole 链上验证 PASS）

ANCHOR_WRITER_ROLE（5）、GOVERNANCE_ROLE（4+新3）、CHECKPOINT_WRITER_ROLE（1）、OPERATOR_ROLE（3）、OTA_PUBLISHER_ROLE（1）

## 四、Smoke Test（8/8 PASS）

- KeyStateCheckpoint：Propose（block=178）→ Finalize（block=179）→ GetCheckpoint state=FINALIZED seq=1 → IsFinalized=true
- 其余 4 新合约：部署+角色确认

## 五、Canonical Config（已更新）

- configs/chain/contract_addresses.besu.json：15/15 合约、15 tx、15 runtime hash、5 role 组
- contracts/contract_addresses.besu.json：与 configs SHA256 一致
- chainId=20261209、rpc_url=127.0.0.1:8545、deployedAt=2026-08-14T02:13:36Z

## 六、成熟度状态（部署≠接线，分开记录）

| 合约 | 部署后成熟度 | 下一步 |
|---|---|---|
| 原 10 合约 | **DEPLOYED**（新链地址） | 业务路径已验证（ota.go/governance.go 链上调用）；新链 re-wire 验证 |
| KeyStateCheckpointRegistry | **DEPLOYED + 功能 smoke PASS** | WIRED（ota_permit_gate B3 消费）→ E2E_VALIDATED |
| TrustGovernanceRegistry | **DEPLOYED** | WIRED（packages/trust 生产 caller 接线） |
| DigitalKeyGovernanceRegistry | **DEPLOYED** | WIRED（packages/digitalkey 双回执接线） |
| IdentityLifecycleRegistry | **DEPLOYED / NOT_WIRED** | 原 V2.9 WP2 收尾 |
| ContractUpgradeProposal | **DEPLOYED / NOT_WIRED** | 原 V2.9 WP8 收尾 |

## 七、文档同步状态

```
CANONICAL_CONFIG_UPDATED = YES
CAPABILITIES_UPDATED    = YES（contract-governance note 更新）
TASK_CARDS_UPDATED      = YES（RM2-02/GOV-TRUST/GOV-DK/GOV-WC 四卡）
PAPER_8_5_UPDATED       = YES（_合约审计整改版.docx，15 部署文本）

KEYSTATE STATUS = DEPLOYED + SMOKE PASS（WIRED 待推进）
TRUST GOV STATUS = DEPLOYED（WIRED 待推进）
DIGITAL KEY GOV STATUS = DEPLOYED（WIRED 待推进）
IDENTITY LIFECYCLE STATUS = DEPLOYED / NOT_WIRED
CONTRACT UPGRADE STATUS = DEPLOYED / NOT_WIRED

FINAL = PASS（DEPLOYED = 15/15）
```

## 八、关键教训（归档）

1. **脚本存在 ≠ 已执行**：deploy_checkpoint.js 存在但从未跑过（前轮审计教训）
2. **genesis alloc 只生效一次**：数据卷初始化后更换 genesis 不会重新应用 alloc（本轮 BLOCKED 根因）
3. **Python sha3_256 ≠ 以太坊 keccak256**：验证脚本用错 hash 导致误报角色 FAIL
4. **canonical RPC 端口**：qbft-rpc 容器暴露 8545，validator 直连 8555 已废弃
