# TASK: RM2-GOV-TRUST Trust Decision Finality Anchor（Wave B · P1）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（2026-08-13 用户三档方案 Wave B） |
| implementation_status | COMPLETED（合约 + packages/trust 已实现） |
| validation_status | **DEPLOYED + ROLE GRANTED（2026-08-14 统一部署）** |
| integration_status | COMMITTED（部署到 canonical chainId=20261209） |
| acceptance_status | NOT_REVIEWED |
| final_status | **DEPLOYED（0x024c0c1271db6b3a030424e3cf32b0a6aae84c28, block=62）；WIRED 待生产 Trust 路径接线** |
| 能力切片 | trust/finality-anchor |

## 2026-08-14 部署结果

- TrustGovernanceRegistry 已部署：0x024c0c1271db6b3a030424e3cf32b0a6aae84c28（block=62）
- GOVERNANCE_ROLE + OPERATOR_ROLE 已授予 deployer（hasRole 链上验证 PASS）
- 证据：evidence/current/RM2-DEPLOY15/
- **下一步（WIRED）**：packages/trust 生产路径（MakeTrustDecision → digest → 链上 anchor）接线 + E2E

## 2026-08-13 用户裁决（Wave B · P1）

TrustGovernanceRegistry 值得做，但**不与 RM2-02 混在一个任务**。部署时机：论文提交前时间允许则做。

## 设计边界（用户裁决，防"区块链做信誉判断"）

**Trust 算法仍在链下，链上负责不可抵赖的治理快照与最终锚定**：

```text
Trust engine（packages/trust，生产已引用×4）
→ deterministic TrustDecisionSnapshot（MakeTrustDecision/AnchorPayload）
→ digest
→ TrustGovernanceRegistry
→ finality / audit anchor
```

- 配套包：packages/trust（11 文件，生产引用 4 处）——**非空壳**
- 合约：TrustGovernanceRegistry.sol（186 行，DecisionRecord + EventAnchorRecord，append-only）

## 验收核对表

```text
1. 同一输入 → 同一 trust snapshot digest（确定性）
2. 真实链上 anchor（receipt.success + block_number）
3. tx/block evidence 归档
4. 查询回读（getDecision/getEventAnchor）
5. tampered digest rejected（负向）
6. 生产 Trust 路径有真实 caller（非 test-only）
```

## 允许修改

```text
contracts/contracts/TrustGovernanceRegistry.sol + 部署脚本
apps/cloud-workers-go（trust 生产接线）
tools/（新增 e2e）
evidence/rm2/rm2-gov-trust/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
RM2-02 范围（不同任务）
```

## 停止条件

max_remediation_rounds = 2。
