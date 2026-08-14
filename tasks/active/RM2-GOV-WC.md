# TASK: RM2-GOV-WC Wave C Governance Contracts（PLANNED · P2 保留）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（2026-08-13 用户三档方案 Wave C） |
| implementation_status | COMPLETED（合约 + 配套包已实现） |
| validation_status | **DEPLOYED + ROLE GRANTED（2026-08-14 统一部署）** |
| integration_status | COMMITTED（部署到 canonical chainId=20261209） |
| acceptance_status | NOT_REVIEWED |
| final_status | **DEPLOYED / NOT_WIRED（IdentityLifecycle 0xcdf304aaa47f0cdbc0d1dc043b6b55aa3ad9ccbb block=64；ContractUpgradeProposal 0xe2ea47d352089149215fa672c53f1db847f4afb0 block=65，timelock=172800s）；生产接线为原 V2.9 WP2/WP8 后续工作** |
| cr | 原 V2.9 WBS WP2（Identity Lifecycle）+ WP8（Contract Migration / Upgrade Governance）+ 2026-08-14 统一部署 |

## 2026-08-14 部署结果（Wave C 从 PLANNED → DEPLOYED/NOT_WIRED）

- IdentityLifecycleRegistry 已部署：0xcdf304aaa47f0cdbc0d1dc043b6b55aa3ad9ccbb（block=64），OPERATOR_ROLE 已授予
- ContractUpgradeProposal 已部署：0xe2ea47d352089149215fa672c53f1db847f4afb0（block=65），GOVERNANCE_ROLE + PAUSER_ROLE 已授予，constructor delaySeconds=172800（2 天 timelock）
- **链上基础设施完成，业务接线 NOT_WIRED**（packages/lifecycle + contractmigration 仍无生产调用者）
- 证据：evidence/current/RM2-DEPLOY15/
- 后续：原 V2.9 WP2/WP8 收尾时接线（不急于答辩）

## 2026-08-13 用户裁决（Wave C · P2）

**不要删，不要为"补全 15 合约"硬做**。保留为原定计划内的未完成治理能力，论文/比赛结束后再考虑。

## 两个合约的原定计划定位

### IdentityLifecycleRegistry（原 V2.9 WBS WP2）
```text
vehicle registration
→ ownership transfer
→ key destruction
→ decommission receipt
→ append-only lifecycle finality anchor
```
配套：packages/lifecycle（8 文件：binding/decommission/device/organization/ownership/vehicle）。
未来若做：REGISTER / OWNERSHIP_TRANSFER / KEY_DESTROY / DECOMMISSION 至少 1-2 个真实生命周期事件有生产调用方。

### ContractUpgradeProposal（原 V2.9 WBS WP8 / §72 V-CONTRACT-MIGRATION）
```text
old contract → upgrade proposal → storage-layout hash → migration root
→ timelock → replace-and-migrate → shadow read → old writer disabled
```
配套：packages/contractmigration（6 文件：ComputeMigrationRoot / ShadowRead / govproposal）。
定位：未来"区块链合约自身治理"，与论文 KERI/DK/OTA/V2X 主贡献关系较远。

## 状态标签

```text
ROADMAP / PLANNED GOVERNANCE INFRASTRUCTURE（CODE_EXISTENCE / NOT WIRED）
```

## 停止条件

max_remediation_rounds = 2。（本卡为保留卡，不启动部署工作。）
