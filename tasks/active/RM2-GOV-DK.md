# TASK: RM2-GOV-DK Digital Key Governance Settlement（Wave B · P1）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（2026-08-13 用户三档方案 Wave B） |
| implementation_status | COMPLETED（合约 + packages/digitalkey 已实现） |
| validation_status | **DEPLOYED + ROLE GRANTED（2026-08-14 统一部署）** |
| integration_status | COMMITTED（部署到 canonical chainId=20261209） |
| acceptance_status | NOT_REVIEWED |
| final_status | **DEPLOYED（0x19f943a498164fde12df94757e6779e8c94045b5, block=63）；WIRED 待生产 DK 路径接线** |
| 能力切片 | digital-key/governance-anchor |

## 2026-08-14 部署结果

- DigitalKeyGovernanceRegistry 已部署：0x19f943a498164fde12df94757e6779e8c94045b5（block=63）
- GOVERNANCE_ROLE + OPERATOR_ROLE 已授予 deployer（hasRole 链上验证 PASS）
- 证据：evidence/current/RM2-DEPLOY15/
- **下一步（WIRED）**：packages/digitalkey 生产路径（grant/lease/use-slot/receipt → governance digest → 链上 anchor）接线 + E2E（双回执规则验证）

## 2026-08-13 用户裁决（Wave B · P1）

DigitalKeyGovernanceRegistry 值得做，**不与 RM2-02 混任务**。部署时机：论文提交前时间允许则做。

## 设计边界（用户裁决，防"区块链控制车门"）

**Digital Key 引擎仍在链下，链上只做治理结算锚**：

```text
Digital Key grant
→ lease
→ use slot
→ execution receipt
→ settlement receipt
→ governance digest（packages/digitalkey，生产已引用×3）
→ chain anchor（DigitalKeyGovernanceRegistry）
```

- 配套包：packages/digitalkey（8 文件，生产引用 3 处）——**非空壳**
- 合约：DigitalKeyGovernanceRegistry.sol（205 行，AnchorRecord GRANT/LEASE/USESLOT/RECEIPT + **双回执规则上链强制**）

## 与论文 5.2 的对应

该合约特别强化论文已强调的**双回执**故事：
```text
Authorization/Grant + Execution Receipt + Settlement
```
同 slot 至多一个 START_RECEIPT + 一个 END_RECEIPT；单端回执永不结算 slot；重复拒绝。

## 验收核对表

```text
1. 同一输入 → 同一 governance digest（确定性）
2. 真实链上 anchor（receipt.success + block_number）
3. 双回执规则：单端回执不得 SETTLED；双端齐全才结算
4. 重复回执 rejected（幂等）
5. tx/block evidence 归档 + 查询回读
6. 生产 DK 路径有真实 caller（非 test-only）
```

## 允许修改

```text
contracts/contracts/DigitalKeyGovernanceRegistry.sol + 部署脚本
apps/cloud-workers-go / apps/cloud-api-go（DK 生产接线）
tools/（新增 e2e）
evidence/rm2/rm2-gov-dk/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
RM2-02 / RM2-GOV-TRUST 范围（不同任务）
```

## 停止条件

max_remediation_rounds = 2。
